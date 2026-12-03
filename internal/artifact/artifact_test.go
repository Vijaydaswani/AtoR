package artifact_test

import (
	"archive/tar"
	"ator/internal/artifact"
	"ator/internal/testutil"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
	"os"
	"path/filepath"
	"testing"
)

func TestReproducibleAndVerified(t *testing.T) {
	ctx := context.Background()
	home := t.TempDir()
	s, err := artifact.Open(home)
	if err != nil {
		t.Fatal(err)
	}
	p := testutil.Package(t)
	a, err := artifact.Build(ctx, s, p, "first:1")
	if err != nil {
		t.Fatal(err)
	}
	b, err := artifact.Build(ctx, s, p, "second:1")
	if err != nil {
		t.Fatal(err)
	}
	if a.Digest != b.Digest {
		t.Fatal("non-reproducible build")
	}
	if _, err := artifact.Read(ctx, s, a); err != nil {
		t.Fatal(err)
	}
	manifest, err := artifact.Fetch(ctx, s, a, artifact.MaxManifestBytes)
	if err != nil {
		t.Fatal(err)
	}
	var m v1.Manifest
	if err = json.Unmarshal(manifest, &m); err != nil {
		t.Fatal(err)
	}
	blobPath := filepath.Join(home, "artifacts", "blobs", "sha256", m.Layers[0].Digest.Encoded())
	if err = os.Chmod(blobPath, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(blobPath, bytes.Repeat([]byte("x"), int(m.Layers[0].Size)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = artifact.Read(ctx, s, a); err == nil {
		t.Fatal("corrupt artifact accepted")
	}
}
func TestRejectMaliciousArchive(t *testing.T) {
	for _, name := range []string{"../escape", "/absolute", ".env", "nested/../../escape"} {
		t.Run(name, func(t *testing.T) {
			var b bytes.Buffer
			g := gzip.NewWriter(&b)
			w := tar.NewWriter(g)
			if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0644, Typeflag: tar.TypeReg, Size: 1}); err != nil {
				t.Fatal(err)
			}
			_, _ = w.Write([]byte("x"))
			_ = w.Close()
			_ = g.Close()
			if _, err := artifact.Unpack(b.Bytes()); err == nil {
				t.Fatal("unsafe archive accepted")
			}
		})
	}
}
