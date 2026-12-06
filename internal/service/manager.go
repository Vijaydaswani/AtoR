// Package service manages named agent instances with shared inference and durable logs.
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"ator/internal/engine"
	"ator/internal/model"
	"ator/internal/spec"
	"ator/internal/store"
)

type Config struct {
	Name           string         `json:"name" yaml:"-"`
	Reference      string         `json:"reference" yaml:"agent"`
	Model          string         `json:"model" yaml:"model"`
	BaseURL        string         `json:"baseURL,omitempty" yaml:"baseURL,omitempty"`
	AllowCloud     bool           `json:"allowCloud,omitempty" yaml:"allowCloud,omitempty"`
	Capabilities   []string       `json:"capabilities,omitempty" yaml:"capabilities,omitempty"`
	Mounts         []engine.Mount `json:"mounts,omitempty" yaml:"mounts,omitempty"`
	Grants         []string       `json:"grants,omitempty" yaml:"grants,omitempty"`
	TimeoutSeconds int            `json:"timeoutSeconds,omitempty" yaml:"timeoutSeconds,omitempty"`
	MaxTokens      int            `json:"maxTokens,omitempty" yaml:"maxTokens,omitempty"`
}
type Snapshot struct {
	Config
	ID          string `json:"id"`
	Digest      string `json:"digest"`
	Status      string `json:"status"`
	ModelID     string `json:"modelId"`
	CreatedAt   string `json:"createdAt"`
	StartedAt   string `json:"startedAt,omitempty"`
	Completed   int    `json:"completed"`
	Failed      int    `json:"failed"`
	LastRunID   string `json:"lastRunId,omitempty"`
	LastStatus  string `json:"lastStatus,omitempty"`
	ActiveRunID string `json:"activeRunId,omitempty"`
	LastTask    *Task  `json:"lastTask,omitempty"`
}
type Task struct {
	ID      string         `json:"id"`
	Service string         `json:"service"`
	Status  string         `json:"status"`
	Result  *engine.Result `json:"result,omitempty"`
	Error   string         `json:"error,omitempty"`
}
type Loader func(context.Context, string) (*spec.Package, string, error)
type Resolver func(Config) (model.Provider, error)
type instance struct {
	Snapshot
	pkg    *spec.Package
	cancel context.CancelFunc
	done   chan struct{}
}
type Manager struct {
	ops        sync.Mutex
	mu         sync.Mutex
	ctx        context.Context
	db         *store.Store
	load       Loader
	resolve    Resolver
	items      map[string]*instance
	tasks      map[string]*Task
	queue      chan struct{}
	wg         sync.WaitGroup
	closing    bool
	policyHome string
}

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }
func newID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	return hex.EncodeToString(b), err
}
func New(ctx context.Context, db *store.Store, load Loader, resolve Resolver, policyHome ...string) (*Manager, error) {
	if err := db.InitServices(); err != nil {
		return nil, err
	}
	ph := ""
	if len(policyHome) > 0 {
		ph = policyHome[0]
	}
	m := &Manager{ctx: ctx, db: db, load: load, resolve: resolve, policyHome: ph, items: map[string]*instance{}, tasks: map[string]*Task{}, queue: make(chan struct{}, 1)}
	records, err := db.ServiceRecords()
	if err != nil {
		return nil, err
	}
	for _, b := range records {
		var v Snapshot
		if err := json.Unmarshal(b, &v); err != nil {
			return nil, err
		}
		if v.ActiveRunID != "" {
			v.LastRunID = v.ActiveRunID
			if err := db.InterruptRun(v.ActiveRunID); err != nil {
				return nil, err
			}
		}
		if v.Status != "STOPPED" {
			if v.Status == "BUSY" || v.Status == "QUEUED" || v.Status == "STOPPING" {
				v.LastStatus = "INTERRUPTED"
				v.Failed++
			}
			v.Status = "STOPPED"
			v.ActiveRunID = ""
			if err := db.ServiceEvent(v.ID, "lifecycle", map[string]string{"status": "STOPPED", "reason": "runtime restarted; tasks are not replayed"}); err != nil {
				return nil, err
			}
			if err := db.SaveService(v.ID, v.Name, v); err != nil {
				return nil, err
			}
		}
		m.items[v.Name] = &instance{Snapshot: v}
	}
	return m, nil
}
func (m *Manager) persist(s *instance) error {
	v := s.Snapshot
	v.LastTask = nil
	return m.db.SaveService(v.ID, v.Name, v)
}
func validate(c Config, p *spec.Package, provider model.Provider) error {
	if !namePattern.MatchString(c.Name) {
		return fmt.Errorf("service name must be 1–63 lowercase letters, digits or hyphens, starting with a letter")
	}
	if c.TimeoutSeconds < 0 || c.TimeoutSeconds > p.Manifest.Spec.Limits.TimeoutSeconds || c.MaxTokens < 0 || c.MaxTokens > p.Manifest.Spec.Limits.MaxTokens {
		return fmt.Errorf("service budgets may only restrict package limits")
	}
	for _, cap := range p.Manifest.Spec.Model.Capabilities {
		if !provider.Capabilities()[cap] {
			return fmt.Errorf("model must support %s for this agent", cap)
		}
	}
	b, err := engine.NewBroker(p, c.Mounts, c.Grants)
	if err != nil {
		return err
	}
	b.Close()
	return nil
}
func (m *Manager) Create(ctx context.Context, c Config) (Snapshot, error) {
	m.ops.Lock()
	defer m.ops.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closing {
		return Snapshot{}, fmt.Errorf("runtime is stopping")
	}
	if _, ok := m.items[c.Name]; ok {
		return Snapshot{}, fmt.Errorf("service %q already exists", c.Name)
	}
	if len(m.items) >= 64 {
		return Snapshot{}, fmt.Errorf("maximum 64 services; remove unused services")
	}
	p, d, err := m.load(ctx, c.Reference)
	if err != nil {
		return Snapshot{}, err
	}
	provider, err := m.resolve(c)
	if err != nil {
		return Snapshot{}, err
	}
	if err = validate(c, p, provider); err != nil {
		return Snapshot{}, err
	}
	id, err := newID()
	if err != nil {
		return Snapshot{}, err
	}
	s := &instance{Snapshot: Snapshot{Config: c, ID: id, Digest: d, Status: "READY", ModelID: provider.ID(), CreatedAt: now(), StartedAt: now()}, pkg: p}
	if err = m.persist(s); err != nil {
		return Snapshot{}, err
	}
	if err = m.db.ServiceEvent(id, "lifecycle", map[string]string{"status": "READY", "reason": "service created", "digest": d}); err != nil {
		_ = m.db.DeleteService(id)
		return Snapshot{}, err
	}
	m.items[c.Name] = s
	return m.snapshot(s), nil
}

// State checks the current shared provider so unloaded/replaced models never look ready.
func (m *Manager) snapshot(s *instance) Snapshot {
	v := s.Snapshot
	if v.Status == "READY" {
		p, err := m.resolve(v.Config)
		if err != nil || p.ID() != v.ModelID {
			v.Status = "UNAVAILABLE"
		}
	}
	// Return owned copies; callers must not race later task updates.
	b, _ := json.Marshal(v)
	var copy Snapshot
	_ = json.Unmarshal(b, &copy)
	return copy
}
func (m *Manager) List() []Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Snapshot{}
	for _, s := range m.items {
		out = append(out, m.snapshot(s))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
func (m *Manager) find(name string) *instance {
	if s := m.items[name]; s != nil {
		return s
	}
	for _, s := range m.items {
		if s.ID == name {
			return s
		}
	}
	return nil
}
func (m *Manager) Get(name string) (Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.find(name)
	if s == nil {
		return Snapshot{}, fmt.Errorf("service not found")
	}
	return m.snapshot(s), nil
}
func (m *Manager) Start(ctx context.Context, name string) (Snapshot, error) {
	m.ops.Lock()
	defer m.ops.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.find(name)
	if s == nil {
		return Snapshot{}, fmt.Errorf("service not found")
	}
	if m.closing {
		return Snapshot{}, fmt.Errorf("runtime is stopping")
	}
	if s.Status != "STOPPED" {
		return Snapshot{}, fmt.Errorf("stop the service before starting it again")
	}
	p, d, err := m.load(ctx, s.Reference)
	if err != nil {
		return Snapshot{}, err
	}
	if d != s.Digest {
		return Snapshot{}, fmt.Errorf("agent digest changed")
	}
	provider, err := m.resolve(s.Config)
	if err != nil {
		return Snapshot{}, err
	}
	if err = validate(s.Config, p, provider); err != nil {
		return Snapshot{}, err
	}
	s.pkg = p
	s.Status = "READY"
	s.StartedAt = now()
	s.ModelID = provider.ID()
	if err = m.persist(s); err != nil {
		s.Status = "STOPPED"
		return Snapshot{}, err
	}
	if err = m.db.ServiceEvent(s.ID, "lifecycle", map[string]string{"status": "READY", "reason": "service started"}); err != nil {
		s.Status = "STOPPED"
		_ = m.persist(s)
		return Snapshot{}, err
	}
	return m.snapshot(s), nil
}

// UpdateModel changes the provider used by a stopped service without changing
// its package, permissions, mounts, or task history.
func (m *Manager) UpdateModel(ctx context.Context, name, selection, baseURL string, allowCloud bool, capabilities []string) (Snapshot, error) {
	m.ops.Lock()
	defer m.ops.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.find(name)
	if s == nil {
		return Snapshot{}, fmt.Errorf("service not found")
	}
	if s.Status != "STOPPED" {
		return Snapshot{}, fmt.Errorf("stop the service before changing its model")
	}
	p, _, err := m.load(ctx, s.Reference)
	if err != nil {
		return Snapshot{}, err
	}
	c := s.Config
	c.Model, c.BaseURL, c.AllowCloud, c.Capabilities = selection, baseURL, allowCloud, capabilities
	provider, err := m.resolve(c)
	if err != nil {
		return Snapshot{}, err
	}
	if err = validate(c, p, provider); err != nil {
		return Snapshot{}, err
	}
	s.Config = c
	s.ModelID = provider.ID()
	if err = m.persist(s); err != nil {
		return Snapshot{}, err
	}
	if err = m.db.ServiceEvent(s.ID, "lifecycle", map[string]string{"status": "STOPPED", "reason": "model configuration updated", "model": selection}); err != nil {
		return Snapshot{}, err
	}
	return m.snapshot(s), nil
}
func (m *Manager) Stop(name string) (Snapshot, error) {
	m.ops.Lock()
	defer m.ops.Unlock()
	m.mu.Lock()
	s := m.find(name)
	if s == nil {
		m.mu.Unlock()
		return Snapshot{}, fmt.Errorf("service not found")
	}
	if s.Status == "STOPPED" {
		v := m.snapshot(s)
		m.mu.Unlock()
		return v, nil
	}
	s.Status = "STOPPING"
	cancel, done := s.cancel, s.done
	if cancel != nil {
		cancel()
	}
	m.mu.Unlock()
	if done != nil {
		<-done
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s.Status = "STOPPED"
	s.ActiveRunID = ""
	err := m.persist(s)
	err = errors.Join(err, m.db.ServiceEvent(s.ID, "lifecycle", map[string]string{"status": "STOPPED", "reason": "service stopped"}))
	return m.snapshot(s), err
}
func (m *Manager) Remove(name string) error {
	m.ops.Lock()
	defer m.ops.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.find(name)
	if s == nil {
		return fmt.Errorf("service not found")
	}
	if s.Status != "STOPPED" || s.cancel != nil {
		return fmt.Errorf("stop the service before removing it")
	}
	if err := m.db.DeleteService(s.ID); err != nil {
		return err
	}
	delete(m.items, s.Name)
	return nil
}
func (m *Manager) Logs(name string, after, tail int) ([]store.Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.find(name)
	if s == nil {
		return nil, fmt.Errorf("service not found")
	}
	return m.db.ServiceEvents(s.ID, after, tail)
}
func (m *Manager) Submit(name, text string, history []model.Message) (Task, error) {
	text = strings.TrimSpace(text)
	size := len(text)
	for _, v := range history {
		if (v.Role != "user" && v.Role != "assistant") || len(v.ToolCalls) > 0 || v.ToolCallID != "" {
			return Task{}, fmt.Errorf("history must contain plain user and assistant messages")
		}
		size += len(v.Content)
	}
	if text == "" || len(text) > 8000 || len(history) > 40 || size > 32<<10 {
		return Task{}, fmt.Errorf("task must contain 1–8000 bytes, with at most 40 history messages and 32 KiB total")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.find(name)
	if s == nil {
		return Task{}, fmt.Errorf("service not found")
	}
	if m.closing || s.Status != "READY" {
		return Task{}, fmt.Errorf("service is %s; it must be ready to accept a task", s.Status)
	}
	provider, err := m.resolve(s.Config)
	if err != nil {
		return Task{}, err
	}
	if provider.ID() != s.ModelID {
		return Task{}, fmt.Errorf("model changed; restart the service to use the loaded model")
	}
	id, err := newID()
	if err != nil {
		return Task{}, err
	}
	if len(m.tasks) >= 100 {
		for k, t := range m.tasks {
			if t.Status != "QUEUED" && t.Status != "RUNNING" {
				delete(m.tasks, k)
				break
			}
		}
	}
	t := &Task{ID: id, Service: s.Name, Status: "QUEUED"}
	ctx, cancel := context.WithCancel(m.ctx)
	s.cancel = cancel
	s.done = make(chan struct{})
	s.Status = "QUEUED"
	s.LastTask = t
	if err = m.persist(s); err == nil {
		err = m.db.ServiceEvent(s.ID, "task", map[string]string{"taskId": id, "status": "QUEUED"})
	}
	if err != nil {
		cancel()
		s.cancel = nil
		s.done = nil
		s.Status = "READY"
		s.LastTask = nil
		_ = m.persist(s)
		return Task{}, err
	}
	m.tasks[id] = t
	m.wg.Add(1)
	go m.execute(ctx, s, t, provider, text, append([]model.Message{}, history...))
	return *t, nil
}
func (m *Manager) execute(ctx context.Context, s *instance, t *Task, p model.Provider, text string, history []model.Message) {
	defer m.wg.Done()
	var result engine.Result
	var runErr, errorLog error
	select {
	case m.queue <- struct{}{}:
		defer func() { <-m.queue }()
	case <-ctx.Done():
		runErr = ctx.Err()
	}
	if runErr == nil {
		runErr = ctx.Err()
	}
	if runErr == nil {
		m.mu.Lock()
		runErr = ctx.Err()
		if runErr == nil {
			s.Status = "BUSY"
			t.Status = "RUNNING"
			runErr = m.persist(s)
		}
		m.mu.Unlock()
		if runErr == nil {
			o := engine.Options{Task: text, History: history, Digest: s.Digest, Mounts: s.Mounts, Grants: s.Grants, Timeout: time.Duration(s.TimeoutSeconds) * time.Second, MaxTokens: s.MaxTokens, PolicyHome: m.policyHome}
			o.OnEvent = func(kind string, value any) {
				m.mu.Lock()
				defer m.mu.Unlock()
				if v, ok := value.(map[string]string); ok && v["runId"] != "" {
					s.ActiveRunID = v["runId"]
					if err := m.persist(s); err != nil {
						errorLog = err
						s.cancel()
					}
				}
				if err := m.db.ServiceEvent(s.ID, kind, value); err != nil {
					errorLog = err
					s.cancel()
				}
			}
			result, runErr = (&engine.Engine{Store: m.db}).Run(ctx, s.pkg, p, o)
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s.cancel()
	s.cancel = nil
	runErr = errors.Join(runErr, errorLog)
	t.Status = "SUCCEEDED"
	if runErr != nil {
		t.Status = "FAILED"
		t.Error = runErr.Error()
		if errors.Is(runErr, context.Canceled) {
			t.Status = "CANCELLED"
		}
		s.Failed++
	} else {
		s.Completed++
	}
	if result.RunID != "" {
		t.Result = &result
		s.LastRunID = result.RunID
	}
	s.LastStatus = t.Status
	s.ActiveRunID = ""
	if s.Status != "STOPPING" {
		s.Status = "READY"
	}
	err := m.db.ServiceEvent(s.ID, "task", map[string]string{"taskId": t.ID, "runId": result.RunID, "status": t.Status})
	err = errors.Join(err, m.persist(s))
	if err != nil {
		t.Status = "FAILED"
		t.Error = "could not persist service state: " + err.Error()
		s.Status = "UNAVAILABLE"
	}
	close(s.done)
	s.done = nil
}
func (m *Manager) Task(id string) (Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.tasks[id]
	if t == nil {
		return Task{}, fmt.Errorf("task not found; results are held in runtime memory")
	}
	return *t, nil
}
func (m *Manager) CancelTask(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.tasks[id]
	if t == nil {
		return fmt.Errorf("task not found")
	}
	s := m.items[t.Service]
	if s != nil && s.LastTask == t && s.cancel != nil {
		s.cancel()
	}
	return nil
}
func (m *Manager) Close() {
	m.mu.Lock()
	m.closing = true
	names := []string{}
	for name := range m.items {
		names = append(names, name)
	}
	m.mu.Unlock()
	for _, n := range names {
		_, _ = m.Stop(n)
	}
	m.wg.Wait()
}
