// Package registry implements AToR's loopback development OCI registry.
package registry

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"ator/internal/artifact"
	"ator/internal/spec"
	digest "github.com/opencontainers/go-digest"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/content/oci"
)

type upload struct {
	repo    string
	created time.Time
}
type Server struct {
	dir     string
	mu      sync.Mutex
	repos   map[string]*oci.Store
	uploads map[string]upload
}

func New(dir string) *Server {
	return &Server{dir: dir, repos: map[string]*oci.Store{}, uploads: map[string]upload{}}
}

var repoPattern = regexp.MustCompile(`^[a-z0-9]+([._-][a-z0-9]+)*(/[a-z0-9]+([._-][a-z0-9]+)*)*$`)
var tagPattern = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`)

func fail(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"errors": []any{map[string]string{"code": "UNKNOWN", "message": msg}}})
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Docker-Distribution-API-Version", "registry/2.0")
	if r.URL.Path == "/v2/" && (r.Method == "GET" || r.Method == "HEAD") {
		w.WriteHeader(200)
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/v2/") {
		fail(w, 404, "not found")
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/v2/")
	var repo, kind, key string
	for _, k := range []string{"/blobs/uploads/", "/manifests/", "/blobs/"} {
		if i := strings.Index(p, k); i >= 0 {
			repo, kind, key = p[:i], k, p[i+len(k):]
			break
		}
	}
	if !repoPattern.MatchString(repo) || len(repo) > 200 {
		fail(w, 400, "invalid repository")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.repos[repo]
	if st == nil {
		h := sha256.Sum256([]byte(repo))
		var err error
		st, err = oci.New(filepath.Join(s.dir, hex.EncodeToString(h[:])))
		if err != nil {
			fail(w, 500, "storage unavailable")
			return
		}
		s.repos[repo] = st
	}
	if kind == "/blobs/uploads/" {
		if r.Method == "POST" && key == "" {
			for id, u := range s.uploads {
				if time.Since(u.created) > 5*time.Minute {
					delete(s.uploads, id)
				}
			}
			if len(s.uploads) >= 128 {
				fail(w, 429, "too many uploads")
				return
			}
			id := make([]byte, 16)
			_, _ = rand.Read(id)
			k := hex.EncodeToString(id)
			s.uploads[k] = upload{repo, time.Now()}
			w.Header().Set("Location", "/v2/"+repo+"/blobs/uploads/"+k)
			w.Header().Set("Docker-Upload-UUID", k)
			w.Header().Set("Range", "0-0")
			w.WriteHeader(202)
			return
		}
		if r.Method == "PUT" && s.uploads[key].repo == repo {
			delete(s.uploads, key)
			d := digest.Digest(r.URL.Query().Get("digest"))
			if d.Validate() != nil || d.Algorithm() != digest.SHA256 {
				fail(w, 400, "invalid digest")
				return
			}
			b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, spec.MaxBundleBytes+(1<<20)))
			if err != nil {
				fail(w, 413, "blob too large")
				return
			}
			desc := artifact.Descriptor("application/octet-stream", b)
			if desc.Digest != d {
				fail(w, 400, "digest mismatch")
				return
			}
			if err = artifact.Put(r.Context(), st, desc, b); err != nil {
				fail(w, 500, "storage failure")
				return
			}
			w.Header().Set("Location", "/v2/"+repo+"/blobs/"+d.String())
			w.Header().Set("Docker-Content-Digest", d.String())
			w.WriteHeader(201)
			return
		}
		fail(w, 404, "upload not found")
		return
	}
	var desc v1.Descriptor
	if kind == "/manifests/" && r.Method == "PUT" {
		if !tagPattern.MatchString(key) && !validDigest(key) {
			fail(w, 400, "invalid reference")
			return
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, artifact.MaxManifestBytes))
		if err != nil {
			fail(w, 413, "manifest too large")
			return
		}
		m, err := artifact.ParseManifest(b)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		for _, child := range append([]v1.Descriptor{m.Config}, m.Layers...) {
			if _, err = artifact.Fetch(r.Context(), st, child, spec.MaxBundleBytes+(1<<20)); err != nil {
				fail(w, 400, "referenced blob missing or invalid")
				return
			}
		}
		desc = artifact.Descriptor(v1.MediaTypeImageManifest, b)
		if validDigest(key) && key != desc.Digest.String() {
			fail(w, 400, "digest mismatch")
			return
		}
		if err = artifact.Put(r.Context(), st, desc, b); err != nil {
			fail(w, 500, "storage failure")
			return
		}
		if _, err = artifact.Read(r.Context(), st, desc); err != nil {
			fail(w, 400, "invalid agent package")
			return
		}
		if !validDigest(key) {
			if err = st.Tag(r.Context(), desc, key); err != nil {
				fail(w, 500, "tag failed")
				return
			}
		}
		w.Header().Set("Docker-Content-Digest", desc.Digest.String())
		w.Header().Set("Location", "/v2/"+repo+"/manifests/"+desc.Digest.String())
		w.WriteHeader(201)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		fail(w, 405, "method not supported")
		return
	}
	if kind == "/manifests/" {
		var err error
		desc, err = st.Resolve(r.Context(), key)
		if err != nil {
			fail(w, 404, "manifest not found")
			return
		}
	} else if kind == "/blobs/" && validDigest(key) {
		var err error
		desc, err = st.Resolve(r.Context(), key)
		if err != nil {
			fail(w, 404, "blob not found")
			return
		}
		desc.MediaType = "application/octet-stream"
	} else {
		fail(w, 404, "not found")
		return
	}
	b, err := artifact.Fetch(r.Context(), st, desc, spec.MaxBundleBytes+(1<<20))
	if err != nil {
		fail(w, 404, "content not found")
		return
	}
	w.Header().Set("Content-Type", desc.MediaType)
	w.Header().Set("Content-Length", fmt.Sprint(len(b)))
	w.Header().Set("Docker-Content-Digest", desc.Digest.String())
	w.WriteHeader(200)
	if r.Method == "GET" {
		_, _ = w.Write(b)
	}
}
func validDigest(s string) bool {
	d := digest.Digest(s)
	return d.Validate() == nil && d.Algorithm() == digest.SHA256
}
