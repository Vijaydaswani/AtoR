package inference

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ator/internal/hub"
	"ator/internal/model"
)

type State struct {
	Installed   bool   `json:"installed"`
	Backend     string `json:"backend"`
	Version     string `json:"version"`
	Status      string `json:"status"`
	Path        string `json:"path,omitempty"`
	Error       string `json:"error,omitempty"`
	ToolCalling bool   `json:"toolCalling"`
}
type Manager struct {
	home      string
	parent    context.Context
	mu        sync.Mutex
	state     State
	cancel    context.CancelFunc
	done      chan struct{}
	base, key string
}

func New(ctx context.Context, home string) *Manager {
	return &Manager{home: home, parent: ctx, state: State{Backend: "llama.cpp", Version: BackendVersion, Status: "STOPPED"}}
}
func (m *Manager) State() State {
	m.mu.Lock()
	s := m.state
	m.mu.Unlock()
	_, err := Binary(m.home)
	s.Installed = err == nil
	return s
}

// VerifyModel only accepts a GGUF file from a pinned download receipt, and
// verifies the bytes again before handing them to the inference process.
func VerifyModel(ctx context.Context, home, path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if strings.ToLower(filepath.Ext(abs)) != ".gguf" {
		return "", fmt.Errorf("choose a downloaded GGUF model file")
	}
	records, err := hub.List(home)
	if err != nil {
		return "", err
	}
	for _, r := range records {
		for _, f := range r.Files {
			candidate, _ := filepath.Abs(filepath.Join(r.Path, f.Name))
			if candidate != abs {
				continue
			}
			root, err := os.OpenRoot(r.Path)
			if err != nil {
				return "", err
			}
			defer root.Close()
			file, err := root.Open(f.Name)
			if err != nil {
				return "", err
			}
			defer file.Close()
			st, err := file.Stat()
			if err != nil {
				return "", err
			}
			if !st.Mode().IsRegular() || st.Size() != f.Size {
				return "", fmt.Errorf("model file size changed since download")
			}
			h := sha256.New()
			buf := make([]byte, 1<<20)
			for {
				if err = ctx.Err(); err != nil {
					return "", err
				}
				n, e := file.Read(buf)
				h.Write(buf[:n])
				if e == io.EOF {
					break
				}
				if e != nil {
					return "", e
				}
			}
			if hex.EncodeToString(h.Sum(nil)) != f.SHA256 {
				return "", fmt.Errorf("model checksum changed since download")
			}
			return abs, nil
		}
	}
	return "", fmt.Errorf("model is not in the Hugging Face download receipts; use ator model pull first")
}

func (m *Manager) Start(ctx context.Context, path string, toolCalling bool) (err error) {
	m.mu.Lock()
	if m.cancel != nil {
		m.mu.Unlock()
		return fmt.Errorf("a model is already loading or running; stop it first")
	}
	life, cancel := context.WithCancel(m.parent)
	done := make(chan struct{})
	m.cancel = cancel
	m.done = done
	m.state.Status = "LOADING"
	m.state.Path = path
	m.state.Error = ""
	m.state.ToolCalling = toolCalling
	m.mu.Unlock()
	started := false
	finish := func(e error) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.cancel = nil
		m.base = ""
		m.key = ""
		m.state.Status = "STOPPED"
		if e != nil && life.Err() == nil {
			m.state.Status = "FAILED"
			m.state.Error = e.Error()
		}
		close(done)
	}
	defer func() {
		if !started {
			finish(err)
			cancel()
		}
	}()
	loadCtx, loadCancel := context.WithCancel(life)
	defer loadCancel()
	stopWatch := context.AfterFunc(ctx, loadCancel)
	defer stopWatch()
	path, err = VerifyModel(loadCtx, m.home, path)
	if err != nil {
		return err
	}
	binary, err := Binary(m.home)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	keyBytes := make([]byte, 32)
	if _, err = rand.Read(keyBytes); err != nil {
		return err
	}
	key := hex.EncodeToString(keyBytes)
	cmd := exec.CommandContext(life, binary, "--model", path, "--host", "127.0.0.1", "--port", fmt.Sprint(port), "--alias", "ator-local", "--ctx-size", "4096", "--parallel", "1", "--n-gpu-layers", "0", "--threads", "4", "--no-webui", "--offline", "--jinja")
	// Do not pass HF/registry/cloud credentials to the backend. This key stays
	// off argv and is unique to this process. The public console proxies requests.
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LLAMA_API_KEY=" + key}
	log := &tailBuffer{}
	cmd.Stdout = log
	cmd.Stderr = log
	if err = cmd.Start(); err != nil {
		return err
	}
	started = true
	go func() { e := cmd.Wait(); finish(e); cancel() }()
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	client := &http.Client{Timeout: time.Second}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	timeout := time.NewTimer(2 * time.Minute)
	defer timeout.Stop()
	for {
		select {
		case <-loadCtx.Done():
			cancel()
			<-done
			return loadCtx.Err()
		case <-done:
			return fmt.Errorf("inference backend exited during loading: %s", log.String())
		case <-timeout.C:
			cancel()
			<-done
			return fmt.Errorf("model loading timed out: %s", log.String())
		case <-ticker.C:
			req, e := http.NewRequestWithContext(loadCtx, "GET", base+"/health", nil)
			if e != nil {
				continue
			}
			req.Header.Set("Authorization", "Bearer "+key)
			resp, e := client.Do(req)
			if e != nil {
				continue
			}
			resp.Body.Close()
			if resp.StatusCode != 200 {
				continue
			}
			m.mu.Lock()
			if m.cancel == nil {
				m.mu.Unlock()
				return fmt.Errorf("inference backend stopped")
			}
			m.base = base + "/v1"
			m.key = key
			m.state.Status = "READY"
			m.state.Path = path
			m.mu.Unlock()
			return nil
		}
	}
}
func (m *Manager) Stop() {
	m.mu.Lock()
	cancel, done := m.cancel, m.done
	m.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}
func (m *Manager) Provider() (model.Provider, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.Status != "READY" {
		return nil, fmt.Errorf("load a model in Models before starting a conversation")
	}
	caps := []string{"json-output"}
	if m.state.ToolCalling {
		caps = append(caps, "tool-calling")
	}
	p, err := model.NewHTTP(m.base, m.key, "ator-local", false, caps)
	if err != nil {
		return nil, err
	}
	p.SchemaConstrained = true
	p.Caps["schema-output"] = true
	return nativeProvider{HTTP: p, name: filepath.Base(m.state.Path)}, nil
}

type nativeProvider struct {
	*model.HTTP
	name string
}

func (p nativeProvider) ID() string { return "native/" + p.name }

type tailBuffer struct {
	mu sync.Mutex
	b  []byte
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.b = append(b.b, p...)
	if len(b.b) > 4096 {
		b.b = append([]byte{}, b.b[len(b.b)-4096:]...)
	}
	return len(p), nil
}
func (b *tailBuffer) String() string { b.mu.Lock(); defer b.mu.Unlock(); return string(b.b) }
