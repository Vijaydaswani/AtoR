package hub_test

import (
	"ator/internal/hub"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPinnedDownloadAndIntegrity(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		t.Run(fmt.Sprint(corrupt), func(t *testing.T) {
			body := []byte(`{"model_type":"test"}`)
			h := sha1.New()
			fmt.Fprintf(h, "blob %d\x00", len(body))
			h.Write(body)
			commit := strings.Repeat("a", 40)
			downloads := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer token" {
					t.Error("missing authentication")
				}
				switch r.URL.Path {
				case "/api/models/org/model/revision/main":
					if r.URL.Query().Get("blobs") != "true" {
						t.Error("missing integrity metadata request")
					}
					json.NewEncoder(w).Encode(map[string]any{"sha": commit, "siblings": []any{map[string]any{"rfilename": "config.json", "size": len(body), "blobId": hex.EncodeToString(h.Sum(nil))}}})
				case "/org/model/resolve/" + commit + "/config.json":
					downloads++
					if corrupt {
						w.Write([]byte(strings.Repeat("x", len(body))))
					} else {
						w.Write(body)
					}
				default:
					t.Errorf("un-pinned or unexpected request: %s", r.URL.Path)
					w.WriteHeader(404)
				}
			}))
			defer s.Close()
			c := hub.New("token")
			c.BaseURL = s.URL
			c.HTTP = s.Client()
			home := t.TempDir()
			r, err := c.Pull(context.Background(), home, "hf://org/model", "main", []string{"config.json"}, 1000)
			if corrupt {
				if err == nil {
					t.Fatal("corrupt file accepted")
				}
				records, _ := hub.List(home)
				if len(records) != 0 {
					t.Fatal("failed pull published a receipt")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if r.Revision != commit || downloads != 1 {
				t.Fatal("unexpected download")
			}
			b, err := os.ReadFile(filepath.Join(r.Path, "config.json"))
			if err != nil || string(b) != string(body) {
				t.Fatal("missing cached content")
			}
			if _, err = c.Pull(context.Background(), home, "hf://org/model", "main", []string{"config.json"}, 1); err == nil {
				t.Fatal("size cap ignored")
			}
			if downloads != 1 {
				t.Fatal("download began before size check")
			}
			if _, err = c.Pull(context.Background(), home, "hf://org/model", "main", []string{"../outside"}, 1000); err == nil {
				t.Fatal("unsafe filename accepted")
			}
		})
	}
}
func TestHFTokenNotForwardedToCDN(t *testing.T) {
	c := hub.New("secret")
	origin, _ := http.NewRequest("GET", "https://huggingface.co/org/model", nil)
	dest, _ := http.NewRequest("GET", "https://cdn.example/file", nil)
	dest.Header.Set("Authorization", "Bearer secret")
	if err := c.HTTP.CheckRedirect(dest, []*http.Request{origin}); err != nil {
		t.Fatal(err)
	}
	if dest.Header.Get("Authorization") != "" {
		t.Fatal("token forwarded to CDN")
	}
	insecure, _ := http.NewRequest("GET", "http://cdn.example/file", nil)
	if err := c.HTTP.CheckRedirect(insecure, []*http.Request{origin}); err == nil {
		t.Fatal("HTTPS downgrade allowed")
	}
}

func TestLFSIntegrityAndReceiptSeparation(t *testing.T) {
	content := []byte("test model bytes")
	sum := sha256.Sum256(content)
	commit := strings.Repeat("b", 40)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/models/") {
			json.NewEncoder(w).Encode(map[string]any{"sha": commit, "siblings": []any{map[string]any{
				"rfilename": "receipt-untrusted.json", "size": len(content), "lfs": map[string]any{"sha256": hex.EncodeToString(sum[:]), "size": len(content)},
			}}})
			return
		}
		w.Write(content)
	}))
	defer server.Close()
	c := hub.New("")
	c.BaseURL = server.URL
	c.HTTP = server.Client()
	home := t.TempDir()
	if _, err := c.Pull(context.Background(), home, "hf://org/model", "main", []string{"receipt-untrusted.json"}, 1000); err != nil {
		t.Fatal(err)
	}
	records, err := hub.List(home)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Repository != "org/model" {
		t.Fatal("downloaded file was treated as a trusted receipt")
	}
}
