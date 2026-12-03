package inference

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ator/internal/hub"
	"ator/internal/model"
)

// The test executable stands in for the backend; lifecycle/auth tests never
// download binaries or weights and never require a real inference service.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "--model" && os.Getenv("LLAMA_API_KEY") != "" {
		port := ""
		for i, a := range os.Args {
			if a == "--port" && i+1 < len(os.Args) {
				port = os.Args[i+1]
			}
		}
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+os.Getenv("LLAMA_API_KEY") {
				w.WriteHeader(401)
				return
			}
			if os.Getenv("HF_TOKEN") != "" || os.Getenv("ATOR_MODEL_API_KEY") != "" {
				w.WriteHeader(500)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Path == "/health" {
				fmt.Fprint(w, `{"status":"ok"}`)
				return
			}
			fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"local reply"},"finish_reason":"stop"}]}`)
		})
		if err := http.ListenAndServe("127.0.0.1:"+port, handler); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func TestBackendLifecycleAndCredentialIsolation(t *testing.T) {
	home := t.TempDir()
	path := modelReceipt(t, home)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(backendDir(home), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.Link(exe, filepath.Join(backendDir(home), "llama-server")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HF_TOKEN", "must-not-reach-backend")
	t.Setenv("ATOR_MODEL_API_KEY", "must-not-reach-backend")
	m := New(context.Background(), home)
	defer m.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = m.Start(ctx, path, false); err != nil {
		t.Fatal(err)
	}
	cancel() // Finishing the load operation must not kill the loaded process.
	p, err := m.Provider()
	if err != nil {
		t.Fatal(err)
	}
	if p.Capabilities()["tool-calling"] || !p.Capabilities()["json-output"] {
		t.Fatal("incorrect capabilities")
	}
	response, err := p.Generate(context.Background(), model.Request{Messages: []model.Message{{Role: "user", Content: "hello"}}, MaxOutputTokens: 10})
	if err != nil || response.Message.Content != "local reply" {
		t.Fatalf("authentication, credential isolation or lifecycle failed: %v", err)
	}
	if err = m.Start(context.Background(), path, false); err == nil {
		t.Fatal("second model accepted while running")
	}
	m.Stop()
	if m.State().Status != "STOPPED" {
		t.Fatal("backend not stopped")
	}
	if _, err = m.Provider(); err == nil {
		t.Fatal("stopped provider is available")
	}
}

func modelReceipt(t *testing.T, home string) string {
	t.Helper()
	dir := filepath.Join(home, "models", "test")
	os.MkdirAll(dir, 0700)
	data := []byte("GGUFtest")
	path := filepath.Join(dir, "model.gguf")
	os.WriteFile(path, data, 0600)
	h := sha256.Sum256(data)
	r := hub.Record{Path: dir, Files: []hub.File{{Name: "model.gguf", Size: int64(len(data)), SHA256: hex.EncodeToString(h[:])}}}
	b, _ := json.Marshal(r)
	os.MkdirAll(filepath.Join(home, "model-receipts"), 0700)
	os.WriteFile(filepath.Join(home, "model-receipts", "receipt-test.json"), b, 0600)
	return path
}
func TestModelVerificationAndMissingBackend(t *testing.T) {
	home := t.TempDir()
	path := modelReceipt(t, home)
	if _, err := VerifyModel(context.Background(), home, path); err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyModel(context.Background(), home, filepath.Join(home, "unknown.gguf")); err == nil {
		t.Fatal("unregistered weights accepted")
	}
	m := New(context.Background(), home)
	if err := m.Start(context.Background(), path, false); err == nil {
		t.Fatal("missing backend should fail")
	}
	m.Stop()
	if m.State().Status != "FAILED" {
		t.Fatal("load failure was not reported")
	}
	if _, err := m.Provider(); err == nil {
		t.Fatal("provider available without loaded model")
	}
	os.WriteFile(path, []byte("GGUFfake"), 0600)
	if _, err := VerifyModel(context.Background(), home, path); err == nil {
		t.Fatal("changed model bytes accepted")
	}
}
func TestExtractRejectsTraversalAndSymlinkDirectories(t *testing.T) {
	for _, entries := range [][]*tar.Header{
		{{Name: "../escape", Mode: 0600, Typeflag: tar.TypeReg}},
		{{Name: "alias", Typeflag: tar.TypeSymlink, Linkname: "../outside"}},
		{{Name: "directory", Typeflag: tar.TypeDir}, {Name: "alias", Typeflag: tar.TypeSymlink, Linkname: "directory"}, {Name: "alias/file", Typeflag: tar.TypeReg, Mode: 0600}},
	} {
		var b bytes.Buffer
		gz := gzip.NewWriter(&b)
		tw := tar.NewWriter(gz)
		for _, h := range entries {
			if err := tw.WriteHeader(h); err != nil {
				t.Fatal(err)
			}
		}
		tw.Close()
		gz.Close()
		if err := extract(&b, t.TempDir()); err == nil {
			t.Fatal("unsafe archive accepted")
		}
	}
}
