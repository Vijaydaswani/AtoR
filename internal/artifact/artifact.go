package artifact

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ator/internal/spec"
	digest "github.com/opencontainers/go-digest"
	"github.com/opencontainers/image-spec/specs-go"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2"
	"oras.land/oras-go/v2/content"
	"oras.land/oras-go/v2/content/oci"
	"oras.land/oras-go/v2/errdef"
	"oras.land/oras-go/v2/registry"
	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras-go/v2/registry/remote/auth"
)

const AgentType = "application/vnd.ator.agent.v1"
const ConfigType = "application/vnd.ator.config.v1+json"
const BundleType = "application/vnd.ator.bundle.v1.tar+gzip"
const MaxManifestBytes = 1 << 20

func Open(home string) (*oci.Store, error) { return oci.New(filepath.Join(home, "artifacts")) }
func Descriptor(media string, b []byte) v1.Descriptor {
	return v1.Descriptor{MediaType: media, Digest: digest.FromBytes(b), Size: int64(len(b))}
}
func Verify(d v1.Descriptor, b []byte) error {
	if d.Digest.Validate() != nil || d.Digest.Algorithm() != digest.SHA256 || d.Size != int64(len(b)) || digest.FromBytes(b) != d.Digest {
		return fmt.Errorf("content digest or size mismatch")
	}
	return nil
}

// Put is idempotent, but an existing entry must still pass integrity checks.
func Put(ctx context.Context, s content.Storage, d v1.Descriptor, b []byte) error {
	if err := Verify(d, b); err != nil {
		return err
	}
	err := s.Push(ctx, d, bytes.NewReader(b))
	if errors.Is(err, errdef.ErrAlreadyExists) {
		_, err = Fetch(ctx, s, d, d.Size)
	}
	return err
}
func pushBytes(ctx context.Context, s content.Storage, media string, b []byte) (v1.Descriptor, error) {
	d := Descriptor(media, b)
	return d, Put(ctx, s, d, b)
}
func Fetch(ctx context.Context, s content.ReadOnlyStorage, d v1.Descriptor, max int64) ([]byte, error) {
	if d.Size < 0 || d.Size > max || d.Digest.Validate() != nil || d.Digest.Algorithm() != digest.SHA256 {
		return nil, fmt.Errorf("invalid or oversized descriptor")
	}
	r, err := s.Fetch(ctx, d)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, d.Size+1))
	if err != nil {
		return nil, err
	}
	if err = Verify(d, b); err != nil {
		return nil, err
	}
	return b, nil
}
func Build(ctx context.Context, s *oci.Store, p *spec.Package, ref string) (v1.Descriptor, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	gz.Header.ModTime = time.Unix(0, 0)
	gz.Header.OS = 255
	tw := tar.NewWriter(gz)
	names := make([]string, 0, len(p.Files))
	for n := range p.Files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		b := p.Files[n]
		if n == "Agentfile.yaml" {
			b, _ = json.Marshal(p.Manifest)
		}
		if err := tw.WriteHeader(&tar.Header{Name: n, Mode: 0644, Size: int64(len(b)), ModTime: time.Unix(0, 0), Typeflag: tar.TypeReg, Format: tar.FormatUSTAR}); err != nil {
			return v1.Descriptor{}, err
		}
		if _, err := tw.Write(b); err != nil {
			return v1.Descriptor{}, err
		}
	}
	if err := tw.Close(); err != nil {
		return v1.Descriptor{}, err
	}
	if err := gz.Close(); err != nil {
		return v1.Descriptor{}, err
	}
	layer, err := pushBytes(ctx, s, BundleType, buf.Bytes())
	if err != nil {
		return v1.Descriptor{}, err
	}
	conf, _ := json.Marshal(p.Manifest)
	cfg, err := pushBytes(ctx, s, ConfigType, conf)
	if err != nil {
		return v1.Descriptor{}, err
	}
	m := v1.Manifest{Versioned: specs.Versioned{SchemaVersion: 2}, MediaType: v1.MediaTypeImageManifest, ArtifactType: AgentType, Config: cfg, Layers: []v1.Descriptor{layer}}
	b, _ := json.Marshal(m)
	desc, err := pushBytes(ctx, s, v1.MediaTypeImageManifest, b)
	if err != nil {
		return desc, err
	}
	return desc, s.Tag(ctx, desc, ref)
}
func ParseManifest(b []byte) (v1.Manifest, error) {
	var m v1.Manifest
	if len(b) > MaxManifestBytes {
		return m, fmt.Errorf("manifest too large")
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, err
	}
	if m.SchemaVersion != 2 || m.MediaType != v1.MediaTypeImageManifest || m.ArtifactType != AgentType || m.Config.MediaType != ConfigType || len(m.Layers) != 1 || m.Layers[0].MediaType != BundleType {
		return m, fmt.Errorf("unsupported AToR artifact manifest")
	}
	for i, d := range []v1.Descriptor{m.Config, m.Layers[0]} {
		max := int64(spec.MaxBundleBytes + 1<<20)
		if i == 0 {
			max = MaxManifestBytes
		}
		if d.Size < 0 || d.Size > max || d.Digest.Validate() != nil || d.Digest.Algorithm() != digest.SHA256 || len(d.URLs) > 0 {
			return m, fmt.Errorf("invalid artifact descriptor")
		}
	}
	return m, nil
}
func Unpack(b []byte) (*spec.Package, error) {
	gz, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	tr := tar.NewReader(io.LimitReader(gz, spec.MaxBundleBytes+(2<<20)))
	files := map[string][]byte{}
	var total int64
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg || !spec.SafePath(h.Name) || spec.Forbidden(h.Name) || h.Size < 0 || h.Size > spec.MaxFileBytes {
			return nil, fmt.Errorf("unsafe bundle entry %q", h.Name)
		}
		if _, ok := files[h.Name]; ok {
			return nil, fmt.Errorf("duplicate bundle entry")
		}
		total += h.Size
		if total > spec.MaxBundleBytes || len(files) >= 2048 {
			return nil, fmt.Errorf("bundle limit exceeded")
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		files[h.Name] = data
	}
	return spec.Parse(files)
}
func Read(ctx context.Context, s content.ReadOnlyStorage, d v1.Descriptor) (*spec.Package, error) {
	b, err := Fetch(ctx, s, d, MaxManifestBytes)
	if err != nil {
		return nil, err
	}
	m, err := ParseManifest(b)
	if err != nil {
		return nil, err
	}
	conf, err := Fetch(ctx, s, m.Config, MaxManifestBytes)
	if err != nil {
		return nil, err
	}
	bundle, err := Fetch(ctx, s, m.Layers[0], spec.MaxBundleBytes+(1<<20))
	if err != nil {
		return nil, err
	}
	p, err := Unpack(bundle)
	if err != nil {
		return nil, err
	}
	want, _ := json.Marshal(p.Manifest)
	if !bytes.Equal(conf, want) {
		return nil, fmt.Errorf("config differs from bundled manifest")
	}
	return p, nil
}
func Remote(ref string, plain bool, token string) (*remote.Repository, string, error) {
	r, err := registry.ParseReference(strings.TrimPrefix(ref, "oci://"))
	if err != nil {
		return nil, "", err
	}
	repo, err := remote.NewRepository(r.Registry + "/" + r.Repository)
	if err != nil {
		return nil, "", err
	}
	if plain && r.Registry != "localhost:5000" && !strings.HasPrefix(r.Registry, "127.0.0.1:") && !strings.HasPrefix(r.Registry, "localhost:") {
		return nil, "", fmt.Errorf("plain HTTP is restricted to localhost")
	}
	repo.PlainHTTP = plain
	if token != "" {
		repo.Client = &auth.Client{Cache: auth.NewCache(), Credential: auth.StaticCredential(r.Registry, auth.Credential{AccessToken: token})}
	}
	tag := r.Reference
	if tag == "" {
		tag = "latest"
	}
	return repo, tag, nil
}
func Push(ctx context.Context, s *oci.Store, ref string, plain bool, token string) (v1.Descriptor, error) {
	r, t, err := Remote(ref, plain, token)
	if err != nil {
		return v1.Descriptor{}, err
	}
	d, err := s.Resolve(ctx, ref)
	if err != nil {
		return d, err
	}
	if _, err = Read(ctx, s, d); err != nil {
		return d, err
	}
	return oras.Copy(ctx, s, ref, r, t, oras.DefaultCopyOptions)
}
func Pull(ctx context.Context, s *oci.Store, ref string, plain bool, token string) (v1.Descriptor, error) {
	r, t, err := Remote(ref, plain, token)
	if err != nil {
		return v1.Descriptor{}, err
	}
	d, err := r.Resolve(ctx, t)
	if err != nil {
		return d, err
	}
	b, err := Fetch(ctx, r, d, MaxManifestBytes)
	if err != nil {
		return d, err
	}
	m, err := ParseManifest(b)
	if err != nil {
		return d, err
	}
	// Check and validate the entire package before exposing a local reference.
	if _, err = Read(ctx, r, d); err != nil {
		return d, err
	}
	for _, child := range []v1.Descriptor{m.Config, m.Layers[0]} {
		data, e := Fetch(ctx, r, child, spec.MaxBundleBytes+(1<<20))
		if e != nil {
			return d, e
		}
		if e = Put(ctx, s, child, data); e != nil {
			return d, e
		}
	}
	if err = Put(ctx, s, d, b); err != nil {
		return d, err
	}
	return d, s.Tag(ctx, d, ref)
}
