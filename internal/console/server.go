// Package console exposes the local AToR workspace through an embedded web UI.
package console

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"ator"
	"ator/internal/artifact"
	"ator/internal/connector"
	"ator/internal/conversation"
	"ator/internal/engine"
	"ator/internal/hub"
	"ator/internal/inference"
	"ator/internal/mcp"
	"ator/internal/model"
	"ator/internal/policy"
	"ator/internal/registry"
	"ator/internal/secrets"
	"ator/internal/service"
	"ator/internal/spec"
	"ator/internal/store"
	"ator/internal/workflow"
	workspacecatalog "ator/internal/workspace"
	"github.com/gofrs/flock"
	"oras.land/oras-go/v2/content/oci"
)

type Job struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Label     string `json:"label"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
	RunID     string `json:"runId,omitempty"`
	Result    any    `json:"result,omitempty"`
	Error     string `json:"error,omitempty"`
	cancel    context.CancelFunc
}
type Agent struct {
	Reference string        `json:"reference"`
	Digest    string        `json:"digest"`
	Manifest  spec.Manifest `json:"manifest"`
	Error     string        `json:"error,omitempty"`
}
type RegistryState struct {
	Running bool   `json:"running"`
	Address string `json:"address"`
	Error   string `json:"error,omitempty"`
}
type Server struct {
	home, workspace, version, token string
	ctx                             context.Context
	cancel                          context.CancelFunc
	store                           *store.Store
	mu                              sync.Mutex
	jobs                            map[string]*Job
	wg                              sync.WaitGroup
	registryState                   RegistryState
	registryServer                  *http.Server
	registryLock                    *flock.Flock
	closing                         bool
	inference                       *inference.Manager
	conversations                   map[string]*conversation.Session
	installBackend                  func(context.Context, string) (string, error)
	services                        *service.Manager
	workspaceMu                     sync.Mutex
	vault                           *secrets.Vault
	workflowRuns                    []WorkflowRun
	startedAt                       time.Time
}

// SwitchWorkspace rebinds the console's durable state to another registered
// project without starting another HTTP server.
func (s *Server) SwitchWorkspace(root string) error {
	s.workspaceMu.Lock()
	defer s.workspaceMu.Unlock()
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	home := filepath.Join(root, ".ator")
	if _, err := os.Stat(filepath.Join(root, "ator.workspace.yaml")); err != nil {
		if _, nestedErr := os.Stat(filepath.Join(root, ".ator", "ator.workspace.yaml")); nestedErr != nil {
			return fmt.Errorf("not an AToR workspace: %s", root)
		}
	}
	db, err := store.Open(home)
	if err != nil {
		return err
	}
	services, err := service.New(s.ctx, db, s.loadAgent, func(c service.Config) (model.Provider, error) {
		return s.provider(providerOptions{Model: c.Model, BaseURL: c.BaseURL, AllowCloud: c.AllowCloud, Capabilities: c.Capabilities})
	}, home)
	if err != nil {
		db.Close()
		return err
	}
	s.stopRegistry()
	s.services.Close()
	s.inference.Stop()
	s.store.Close()
	s.home, s.workspace, s.store, s.services, s.inference = home, root, db, services, inference.New(s.ctx, home)
	s.jobs = map[string]*Job{}
	s.conversations = map[string]*conversation.Session{}
	return nil
}

func (s *Server) workspaceList() []map[string]any {
	rows := []map[string]any{}
	seen := map[string]bool{}
	for _, entry := range workspacecatalog.List() {
		active := filepath.Clean(entry.Path) == filepath.Clean(s.workspace)
		rows = append(rows, map[string]any{"name": entry.Name, "path": entry.Path, "home": entry.Home, "active": active})
		seen[filepath.Clean(entry.Path)] = true
	}
	if !seen[filepath.Clean(s.workspace)] {
		rows = append(rows, map[string]any{"name": filepath.Base(s.workspace), "path": s.workspace, "home": s.home, "active": true})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i]["active"].(bool) != rows[j]["active"].(bool) {
			return rows[i]["active"].(bool)
		}
		return rows[i]["name"].(string) < rows[j]["name"].(string)
	})
	return rows
}

func New(parent context.Context, home, workspace, version string) (*Server, error) {
	var err error
	home, err = filepath.Abs(home)
	if err != nil {
		return nil, err
	}
	workspace, err = filepath.Abs(workspace)
	if err != nil {
		return nil, err
	}
	db, err := store.Open(home)
	if err != nil {
		return nil, err
	}
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		db.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	s := &Server{home: home, workspace: workspace, version: version, token: hex.EncodeToString(b), ctx: ctx, cancel: cancel, store: db, jobs: map[string]*Job{}, inference: inference.New(ctx, home), conversations: map[string]*conversation.Session{}, installBackend: inference.Install, vault: secrets.New(home), startedAt: time.Now()}
	s.services, err = service.New(ctx, db, s.loadAgent, func(c service.Config) (model.Provider, error) {
		return s.provider(providerOptions{Model: c.Model, BaseURL: c.BaseURL, AllowCloud: c.AllowCloud, Capabilities: c.Capabilities})
	}, s.home)
	if err != nil {
		cancel()
		db.Close()
		return nil, err
	}
	if b, readErr := os.ReadFile(filepath.Join(home, "workflow-runs.json")); readErr == nil {
		_ = json.Unmarshal(b, &s.workflowRuns)
	}
	return s, nil
}

// AutoInstallBackend provisions the pinned local inference backend on first
// console start. It runs in the background so the console is immediately
// usable while the download is in progress; the Models page reflects readiness
// as soon as the verified binary is available. The explicit install action
// remains available for retries after a failed download.
func (s *Server) AutoInstallBackend() {
	go func() {
		if _, err := inference.Binary(s.home); err != nil {
			if _, err = s.installBackend(s.ctx, s.home); err != nil {
				return
			}
		}
	}()
}
func (s *Server) Close() error {
	s.mu.Lock()
	s.closing = true
	s.mu.Unlock()
	s.cancel()
	s.services.Close()
	s.inference.Stop()
	_ = s.stopRegistry()
	s.wg.Wait()
	return s.store.Close()
}
func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func problem(w http.ResponseWriter, status int, err error) {
	respond(w, status, map[string]string{"error": err.Error()})
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	if r.Header.Get("Content-Type") != "application/json" {
		return fmt.Errorf("Content-Type must be application/json")
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return fmt.Errorf("expected one JSON object")
	}
	return nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	s.serviceRoutes(mux)
	mux.HandleFunc("GET /api/session", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"token": s.token}) })
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("GET /api/metrics", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, s.metrics()) })
	mux.HandleFunc("GET /api/policy", func(w http.ResponseWriter, r *http.Request) {
		p, err := policy.Load(s.home)
		if err != nil {
			problem(w, 500, err)
			return
		}
		respond(w, 200, p)
	})
	mux.HandleFunc("PUT /api/policy", func(w http.ResponseWriter, r *http.Request) {
		var p policy.Policy
		if err := decode(w, r, &p); err != nil {
			problem(w, 400, err)
			return
		}
		if err := policy.Save(s.home, p); err != nil {
			problem(w, 500, err)
			return
		}
		respond(w, 200, p)
	})
	mux.HandleFunc("GET /api/workflow", s.workflow)
	mux.HandleFunc("PUT /api/workflow", s.saveWorkflow)
	mux.HandleFunc("POST /api/workflow/run", s.runWorkflow)
	mux.HandleFunc("GET /api/workflow/runs", s.workflowRunList)
	mux.HandleFunc("GET /api/workflow/runs/{id}/events", s.workflowRunEvents)
	mux.HandleFunc("POST /api/workspace/switch", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path string `json:"path"`
		}
		if err := decode(w, r, &in); err != nil {
			problem(w, 400, err)
			return
		}
		if err := s.SwitchWorkspace(in.Path); err != nil {
			problem(w, 400, err)
			return
		}
		respond(w, 200, map[string]string{"workspace": s.workspace})
	})
	mux.HandleFunc("POST /api/workspace/delete", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path string `json:"path"`
		}
		if err := decode(w, r, &in); err != nil {
			problem(w, 400, err)
			return
		}
		if filepath.Clean(in.Path) == filepath.Clean(s.workspace) {
			problem(w, 409, fmt.Errorf("cannot remove the active workspace"))
			return
		}
		if err := workspacecatalog.Unregister(in.Path); err != nil {
			problem(w, 400, err)
			return
		}
		respond(w, 200, map[string]bool{"removed": true})
	})
	mux.HandleFunc("GET /api/mcp", func(w http.ResponseWriter, r *http.Request) {
		v, err := mcp.List(s.home)
		if err != nil {
			problem(w, 500, err)
			return
		}
		respond(w, 200, v)
	})
	mux.HandleFunc("GET /api/connectors", func(w http.ResponseWriter, r *http.Request) {
		v, e := connector.List(s.home)
		if e != nil {
			problem(w, 500, e)
			return
		}
		respond(w, 200, v)
	})
	mux.HandleFunc("POST /api/connectors", func(w http.ResponseWriter, r *http.Request) {
		var v connector.Config
		if e := decode(w, r, &v); e != nil {
			problem(w, 400, e)
			return
		}
		if e := connector.Upsert(s.home, v); e != nil {
			problem(w, 400, e)
			return
		}
		respond(w, 200, v)
	})
	mux.HandleFunc("DELETE /api/connectors/{name}", func(w http.ResponseWriter, r *http.Request) {
		if e := connector.Remove(s.home, r.PathValue("name")); e != nil {
			problem(w, 404, e)
			return
		}
		respond(w, 200, map[string]bool{"removed": true})
	})
	mux.HandleFunc("GET /api/connectors/health", func(w http.ResponseWriter, r *http.Request) {
		configs, err := connector.List(s.home)
		if err != nil {
			problem(w, 500, err)
			return
		}
		results := make(map[string]any, len(configs))
		for _, c := range configs {
			started := time.Now()
			result := map[string]any{"name": c.Name, "healthy": false, "status": "unavailable", "latencyMs": int64(0)}
			base := strings.TrimRight(c.BaseURL, "/")
			u, parseErr := url.Parse(base)
			if parseErr != nil || u.Host == "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"))) {
				result["error"] = "connector requires a valid HTTPS base URL"
				results[c.Name] = result
				continue
			}
			secret, secretErr := s.vault.Get(c.SecretRef)
			if secretErr != nil {
				result["error"] = secretErr.Error()
				results[c.Name] = result
				continue
			}
			req, reqErr := http.NewRequestWithContext(r.Context(), http.MethodGet, base+"/models", nil)
			if reqErr != nil {
				result["error"] = reqErr.Error()
				results[c.Name] = result
				continue
			}
			req.Header.Set("Authorization", "Bearer "+secret)
			client := &http.Client{Timeout: 8 * time.Second}
			resp, callErr := client.Do(req)
			result["latencyMs"] = time.Since(started).Milliseconds()
			if callErr != nil {
				result["error"] = callErr.Error()
				results[c.Name] = result
				continue
			}
			resp.Body.Close()
			result["httpStatus"] = resp.StatusCode
			result["healthy"] = resp.StatusCode >= 200 && resp.StatusCode < 300
			if result["healthy"].(bool) {
				result["status"] = "connected"
			} else {
				result["status"] = "error"
				result["error"] = fmt.Sprintf("provider returned HTTP %d", resp.StatusCode)
			}
			results[c.Name] = result
		}
		respond(w, 200, results)
	})
	mux.HandleFunc("GET /api/secrets", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]any{"unlocked": s.vault.Unlocked(), "names": s.vault.Names()})
	})
	mux.HandleFunc("POST /api/secrets/unlock", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Password string `json:"password"`
		}
		if e := decode(w, r, &in); e != nil {
			problem(w, 400, e)
			return
		}
		if e := s.vault.Unlock(in.Password); e != nil {
			problem(w, 403, e)
			return
		}
		respond(w, 200, map[string]bool{"unlocked": true})
	})
	mux.HandleFunc("POST /api/secrets/lock", func(w http.ResponseWriter, r *http.Request) {
		s.vault.Lock()
		respond(w, 200, map[string]bool{"unlocked": false})
	})
	mux.HandleFunc("POST /api/secrets", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		}
		if e := decode(w, r, &in); e != nil {
			problem(w, 400, e)
			return
		}
		if e := s.vault.Set(in.Name, in.Value); e != nil {
			problem(w, 400, e)
			return
		}
		respond(w, 200, map[string]any{"name": in.Name, "stored": true})
	})
	mux.HandleFunc("DELETE /api/secrets/{name}", func(w http.ResponseWriter, r *http.Request) {
		if e := s.vault.Delete(r.PathValue("name")); e != nil {
			problem(w, 404, e)
			return
		}
		respond(w, 200, map[string]bool{"removed": true})
	})
	mux.HandleFunc("POST /api/mcp", func(w http.ResponseWriter, r *http.Request) {
		var in mcp.Server
		if err := decode(w, r, &in); err != nil {
			problem(w, 400, err)
			return
		}
		if err := mcp.Add(s.home, in); err != nil {
			problem(w, 400, err)
			return
		}
		respond(w, 200, in)
	})
	mux.HandleFunc("DELETE /api/mcp/{name}", func(w http.ResponseWriter, r *http.Request) {
		if err := mcp.Remove(s.home, r.PathValue("name")); err != nil {
			problem(w, 404, err)
			return
		}
		respond(w, 200, map[string]string{"status": "removed"})
	})
	mux.HandleFunc("GET /api/guide", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]string{"markdown": ator.UsageGuide})
	})
	mux.HandleFunc("GET /api/runs/{id}/events", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.store.Events(r.PathValue("id"))
		if err != nil {
			problem(w, 500, err)
			return
		}
		respond(w, 200, v)
	})
	mux.HandleFunc("GET /api/agents/inspect", func(w http.ResponseWriter, r *http.Request) {
		p, d, err := s.loadAgent(r.Context(), r.URL.Query().Get("reference"))
		if err != nil {
			problem(w, 400, err)
			return
		}
		respond(w, 200, map[string]any{"digest": d, "manifest": p.Manifest, "signature": "unverified"})
	})
	mux.HandleFunc("POST /api/agents/build", s.build)
	mux.HandleFunc("POST /api/agents/transfer", s.transfer)
	mux.HandleFunc("POST /api/runs", s.run)
	mux.HandleFunc("POST /api/models/pull", s.pullModel)
	mux.HandleFunc("POST /api/engine/install", s.installEngine)
	mux.HandleFunc("POST /api/models/start", s.startModel)
	mux.HandleFunc("POST /api/models/stop", func(w http.ResponseWriter, r *http.Request) { s.inference.Stop(); respond(w, 200, s.inference.State()) })
	mux.HandleFunc("POST /api/conversations", s.newConversation)
	mux.HandleFunc("POST /api/conversations/{id}/messages", s.message)
	mux.HandleFunc("DELETE /api/conversations/{id}", s.deleteConversation)
	mux.HandleFunc("POST /api/jobs/{id}/cancel", s.cancelJob)
	mux.HandleFunc("POST /api/registry/start", s.startRegistry)
	mux.HandleFunc("POST /api/registry/stop", func(w http.ResponseWriter, r *http.Request) {
		if err := s.stopRegistry(); err != nil {
			problem(w, 500, err)
			return
		}
		respond(w, 200, map[string]bool{"stopped": true})
	})
	static, _ := fs.Sub(ator.Console, "web")
	mux.Handle("/", http.FileServer(http.FS(static)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			problem(w, 403, fmt.Errorf("invalid host"))
			return
		}
		ip := net.ParseIP(host)
		if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
			problem(w, 403, fmt.Errorf("console requires a loopback host"))
			return
		}
		origin := r.Header.Get("Origin")
		if origin != "" && origin != "http://"+r.Host {
			problem(w, 403, fmt.Errorf("cross-origin request denied"))
			return
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
			problem(w, 403, fmt.Errorf("cross-site request denied"))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/api/session" {
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-AToR-Session")), []byte(s.token)) != 1 {
				problem(w, 403, fmt.Errorf("console session required; reload this page"))
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) workflow(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(s.workspace, "workflow.yaml")
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		respond(w, 200, map[string]any{"exists": false, "yaml": "", "stages": []any{}})
		return
	}
	if err != nil {
		problem(w, 500, err)
		return
	}
	m, err := workflow.Parse(b)
	if err != nil {
		problem(w, 422, err)
		return
	}
	respond(w, 200, map[string]any{"exists": true, "path": path, "yaml": string(b), "manifest": m, "stages": m.Stages()})
}

func (s *Server) saveWorkflow(w http.ResponseWriter, r *http.Request) {
	var in struct {
		YAML string `json:"yaml"`
	}
	if err := decode(w, r, &in); err != nil {
		problem(w, 400, err)
		return
	}
	if len(in.YAML) == 0 {
		problem(w, 400, fmt.Errorf("workflow YAML is required"))
		return
	}
	m, err := workflow.Parse([]byte(in.YAML))
	if err != nil {
		problem(w, 422, err)
		return
	}
	b, err := workflow.Encode(m)
	if err != nil {
		problem(w, 422, err)
		return
	}
	path := filepath.Join(s.workspace, "workflow.yaml")
	tmp, err := os.CreateTemp(s.workspace, ".workflow-*.yaml")
	if err != nil {
		problem(w, 500, err)
		return
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err = tmp.Write(b); err == nil {
		err = tmp.Chmod(0600)
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmpName, path)
	}
	if err != nil {
		problem(w, 500, err)
		return
	}
	respond(w, 200, map[string]any{"saved": true, "path": path, "yaml": string(b), "manifest": m, "stages": m.Stages()})
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	agents := []Agent{}
	err := artifact.WithCache(s.home, func(st *oci.Store) error {
		return st.Tags(r.Context(), "", func(tags []string) error {
			for _, ref := range tags {
				a := Agent{Reference: ref}
				d, err := st.Resolve(r.Context(), ref)
				if err == nil {
					a.Digest = d.Digest.String()
					var b []byte
					b, err = artifact.Fetch(r.Context(), st, d, artifact.MaxManifestBytes)
					if err == nil {
						var mErr error
						m, mErr := artifact.ParseManifest(b)
						err = mErr
						if err == nil {
							b, err = artifact.Fetch(r.Context(), st, m.Config, artifact.MaxManifestBytes)
							if err == nil {
								err = json.Unmarshal(b, &a.Manifest)
							}
						}
					}
				}
				if err != nil {
					a.Error = err.Error()
				}
				agents = append(agents, a)
			}
			return nil
		})
	})
	cacheError := ""
	if err != nil {
		cacheError = err.Error()
	}
	runs, err := s.store.Runs()
	if err != nil {
		problem(w, 500, err)
		return
	}
	models, err := hub.List(s.home)
	if err != nil {
		problem(w, 500, err)
		return
	}
	s.mu.Lock()
	jobs := make([]Job, 0, len(s.jobs))
	for _, j := range s.jobs {
		jobs = append(jobs, *j)
	}
	reg := s.registryState
	sessions := []conversation.Snapshot{}
	for _, c := range s.conversations {
		sessions = append(sessions, c.Snapshot())
	}
	s.mu.Unlock()
	sort.Slice(sessions, func(i, j int) bool { return sessions[i].ID < sessions[j].ID })
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].CreatedAt > jobs[j].CreatedAt })
	respond(w, 200, map[string]any{"version": s.version, "workspace": s.workspace, "workspaces": s.workspaceList(), "home": s.home, "agents": agents, "cacheError": cacheError, "models": models, "runs": runs, "jobs": jobs, "registry": reg, "inference": s.inference.State(), "conversations": sessions, "services": s.services.List()})
}
func (s *Server) loadAgent(ctx context.Context, ref string) (p *spec.Package, digest string, err error) {
	err = artifact.WithCache(s.home, func(st *oci.Store) error {
		d, e := st.Resolve(ctx, ref)
		if e != nil {
			return e
		}
		digest = d.Digest.String()
		p, e = artifact.Read(ctx, st, d)
		return e
	})
	return
}
func (s *Server) begin(w http.ResponseWriter, kind, label string, work func(context.Context, string) (any, error)) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		problem(w, 500, err)
		return
	}
	id := hex.EncodeToString(b)
	s.mu.Lock()
	active := 0
	for _, j := range s.jobs {
		if j.Status == "RUNNING" {
			active++
		}
	}
	if s.closing || active >= 4 {
		s.mu.Unlock()
		problem(w, 429, fmt.Errorf("console is shutting down or four operations are already running"))
		return
	}
	if len(s.jobs) >= 100 {
		var oldest *Job
		for _, j := range s.jobs {
			if j.Status != "RUNNING" && (oldest == nil || j.CreatedAt < oldest.CreatedAt) {
				oldest = j
			}
		}
		if oldest != nil {
			delete(s.jobs, oldest.ID)
		}
	}
	ctx, cancel := context.WithCancel(s.ctx)
	s.jobs[id] = &Job{ID: id, Kind: kind, Label: label, Status: "RUNNING", CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), cancel: cancel}
	s.wg.Add(1)
	s.mu.Unlock()
	go func() {
		defer s.wg.Done()
		defer cancel()
		value, err := work(ctx, id)
		s.mu.Lock()
		defer s.mu.Unlock()
		j := s.jobs[id]
		j.Result = value
		j.Status = "SUCCEEDED"
		if err != nil {
			j.Error = err.Error()
			j.Status = "FAILED"
			if errors.Is(err, context.Canceled) {
				j.Status = "CANCELLED"
			}
		}
	}()
	respond(w, 202, map[string]string{"id": id})
}
func (s *Server) cancelJob(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j := s.jobs[r.PathValue("id")]
	if j == nil {
		problem(w, 404, fmt.Errorf("operation not found"))
		return
	}
	if j.Status != "RUNNING" {
		problem(w, 409, fmt.Errorf("operation has already finished"))
		return
	}
	j.cancel()
	respond(w, 202, map[string]bool{"cancelling": true})
}
func (s *Server) build(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Directory string `json:"directory"`
		Reference string `json:"reference"`
	}
	if err := decode(w, r, &in); err != nil {
		problem(w, 400, err)
		return
	}
	if strings.TrimSpace(in.Directory) == "" {
		problem(w, 400, fmt.Errorf("package directory is required"))
		return
	}
	s.begin(w, "build", in.Directory, func(ctx context.Context, id string) (any, error) {
		p, err := spec.Load(in.Directory)
		if err != nil {
			return nil, err
		}
		ref := in.Reference
		if ref == "" {
			ref = p.Manifest.Metadata.Name + ":" + p.Manifest.Metadata.Version
		}
		var value any
		err = artifact.WithCache(s.home, func(st *oci.Store) error {
			d, e := artifact.Build(ctx, st, p, ref)
			value = map[string]any{"reference": ref, "digest": d.Digest}
			return e
		})
		return value, err
	})
}
func (s *Server) transfer(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reference string `json:"reference"`
		Operation string `json:"operation"`
		PlainHTTP bool   `json:"plainHTTP"`
	}
	if err := decode(w, r, &in); err != nil {
		problem(w, 400, err)
		return
	}
	if in.Operation != "push" && in.Operation != "pull" {
		problem(w, 400, fmt.Errorf("operation must be push or pull"))
		return
	}
	s.begin(w, in.Operation, in.Reference, func(ctx context.Context, id string) (any, error) {
		var value any
		err := artifact.WithCache(s.home, func(st *oci.Store) error {
			if in.Operation == "push" {
				d, e := artifact.Push(ctx, st, in.Reference, in.PlainHTTP, os.Getenv("ATOR_REGISTRY_TOKEN"))
				value = d
				return e
			}
			d, e := artifact.Pull(ctx, st, in.Reference, in.PlainHTTP, os.Getenv("ATOR_REGISTRY_TOKEN"))
			value = d
			return e
		})
		return value, err
	})
}
func (s *Server) pullModel(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reference string   `json:"reference"`
		Revision  string   `json:"revision"`
		Files     []string `json:"files"`
		MaxBytes  int64    `json:"maxBytes"`
	}
	if err := decode(w, r, &in); err != nil {
		problem(w, 400, err)
		return
	}
	s.begin(w, "model-pull", in.Reference, func(ctx context.Context, id string) (any, error) {
		return hub.New(os.Getenv("HF_TOKEN")).Pull(ctx, s.home, in.Reference, in.Revision, in.Files, in.MaxBytes)
	})
}
func (s *Server) run(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reference    string   `json:"reference"`
		Task         string   `json:"task"`
		Model        string   `json:"model"`
		BaseURL      string   `json:"baseURL"`
		AllowCloud   bool     `json:"allowCloud"`
		Capabilities []string `json:"capabilities"`
		Mounts       []struct {
			Host  string `json:"host"`
			Guest string `json:"guest"`
		} `json:"mounts"`
		Grants         []string `json:"grants"`
		TimeoutSeconds int      `json:"timeoutSeconds"`
		MaxTokens      int      `json:"maxTokens"`
	}
	if err := decode(w, r, &in); err != nil {
		problem(w, 400, err)
		return
	}
	if in.Task == "" || in.Reference == "" {
		problem(w, 400, fmt.Errorf("agent and task are required"))
		return
	}
	provider, err := s.provider(providerOptions{Model: in.Model, BaseURL: in.BaseURL, AllowCloud: in.AllowCloud, Capabilities: in.Capabilities})
	if err != nil {
		problem(w, 400, err)
		return
	}
	s.begin(w, "run", in.Reference, func(ctx context.Context, id string) (any, error) {
		p, d, err := s.loadAgent(ctx, in.Reference)
		if err != nil {
			return nil, err
		}
		mounts := []engine.Mount{}
		for _, m := range in.Mounts {
			mounts = append(mounts, engine.Mount{Host: m.Host, Guest: m.Guest})
		}
		e := engine.Engine{Store: s.store}
		return e.Run(ctx, p, provider, engine.Options{Task: in.Task, Digest: d, Mounts: mounts, Grants: in.Grants, Timeout: time.Duration(in.TimeoutSeconds) * time.Second, MaxTokens: in.MaxTokens, PolicyHome: s.home, OnEvent: func(kind string, v any) {
			if state, ok := v.(map[string]string); ok && kind == "state" {
				s.mu.Lock()
				s.jobs[id].RunID = state["runId"]
				s.mu.Unlock()
			}
		}})
	})
}
func (s *Server) startRegistry(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Listen string `json:"listen"`
	}
	if err := decode(w, r, &in); err != nil {
		problem(w, 400, err)
		return
	}
	h, _, err := net.SplitHostPort(in.Listen)
	ip := net.ParseIP(h)
	if err != nil || ip == nil || !ip.IsLoopback() {
		problem(w, 400, fmt.Errorf("registry requires a numeric loopback address"))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closing || s.registryServer != nil {
		problem(w, 409, fmt.Errorf("registry is already running or the console is shutting down"))
		return
	}
	dir := filepath.Join(s.home, "registry")
	if err = os.MkdirAll(dir, 0700); err != nil {
		problem(w, 500, err)
		return
	}
	lock := flock.New(filepath.Join(dir, "registry.lock"))
	ok, err := lock.TryLock()
	if err != nil {
		problem(w, 500, err)
		return
	}
	if !ok {
		problem(w, 409, fmt.Errorf("registry directory is already used by another process"))
		return
	}
	ln, err := net.Listen("tcp", in.Listen)
	if err != nil {
		lock.Unlock()
		problem(w, 400, err)
		return
	}
	srv := &http.Server{Handler: registry.New(dir), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	s.registryServer = srv
	s.registryLock = lock
	s.registryState = RegistryState{Running: true, Address: ln.Addr().String()}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		err := srv.Serve(ln)
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.registryServer == srv {
			s.registryState.Running = false
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				s.registryState.Error = err.Error()
			}
			s.registryServer = nil
			s.registryLock = nil
			lock.Unlock()
		}
	}()
	respond(w, 200, s.registryState)
}
func (s *Server) stopRegistry() error {
	s.mu.Lock()
	srv := s.registryServer
	s.mu.Unlock()
	if srv == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := srv.Shutdown(ctx)
	if err != nil {
		_ = srv.Close()
	}
	return err
}
