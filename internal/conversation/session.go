// Package conversation implements bounded, in-memory model and agent sessions.
package conversation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"ator/internal/engine"
	"ator/internal/model"
	"ator/internal/spec"
)

type Entry struct {
	Role      string         `json:"role"`
	Content   string         `json:"content"`
	RunID     string         `json:"runId,omitempty"`
	Truncated bool           `json:"truncated,omitempty"`
	Result    *engine.Result `json:"-"`
}
type Event struct {
	Kind  string `json:"kind"`
	Value any    `json:"value"`
}
type Snapshot struct {
	ID      string  `json:"id"`
	Kind    string  `json:"kind"`
	Title   string  `json:"title"`
	Model   string  `json:"model"`
	Busy    bool    `json:"busy"`
	Entries []Entry `json:"entries"`
	Events  []Event `json:"events"`
}
type Session struct {
	mu       sync.Mutex
	state    Snapshot
	history  []model.Message
	provider model.Provider
	agent    *spec.Package
	engine   *engine.Engine
	options  engine.Options
}

func New(id, title string, p model.Provider, e *engine.Engine, agent *spec.Package, o engine.Options) *Session {
	kind := "chat"
	if agent != nil {
		kind = "agent"
	}
	return &Session{state: Snapshot{ID: id, Title: title, Kind: kind, Model: p.ID(), Entries: []Entry{}, Events: []Event{}}, provider: p, engine: e, agent: agent, options: o}
}
func (s *Session) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.state
	v.Entries = append([]Entry{}, v.Entries...)
	v.Events = append([]Event{}, v.Events...)
	return v
}
func (s *Session) Send(ctx context.Context, text string) (entry Entry, err error) {
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 8000 {
		return entry, fmt.Errorf("message must contain 1–8000 bytes")
	}
	s.mu.Lock()
	if s.state.Busy {
		s.mu.Unlock()
		return entry, fmt.Errorf("this session is already responding")
	}
	count := len(text)
	for _, m := range s.history {
		count += len(m.Content)
	}
	if len(s.history) >= 40 || count > 32<<10 {
		s.mu.Unlock()
		return entry, fmt.Errorf("conversation limit reached; start a new session")
	}
	s.state.Busy = true
	s.state.Events = []Event{}
	s.state.Entries = append(s.state.Entries, Entry{Role: "user", Content: text})
	history := append([]model.Message{}, s.history...)
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.state.Busy = false
		if err != nil {
			s.state.Entries = append(s.state.Entries, Entry{Role: "error", Content: err.Error(), RunID: entry.RunID})
		} else {
			s.state.Entries = append(s.state.Entries, entry)
			s.history = append(s.history, model.Message{Role: "user", Content: text}, model.Message{Role: "assistant", Content: entry.Content})
		}
		if len(s.state.Entries) > 80 {
			s.state.Entries = append([]Entry{}, s.state.Entries[len(s.state.Entries)-80:]...)
		}
	}()
	entry.Role = "assistant"
	if s.agent != nil {
		o := s.options
		o.Task = text
		o.History = history
		o.OnEvent = func(kind string, value any) {
			s.mu.Lock()
			s.state.Events = append(s.state.Events, Event{Kind: kind, Value: value})
			if len(s.state.Events) > 100 {
				s.state.Events = s.state.Events[1:]
			}
			s.mu.Unlock()
			if s.options.OnEvent != nil {
				s.options.OnEvent(kind, value)
			}
		}
		result, e := s.engine.Run(ctx, s.agent, s.provider, o)
		entry.RunID = result.RunID
		entry.Result = &result
		if e != nil {
			return entry, e
		}
		b, e := json.MarshalIndent(result.Output, "", "  ")
		entry.Content = string(b)
		return entry, e
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	messages := []model.Message{{Role: "system", Content: "You are a helpful assistant running locally in AToR. Answer the user's request directly."}}
	messages = append(messages, history...)
	messages = append(messages, model.Message{Role: "user", Content: text})
	response, e := s.provider.Generate(ctx, model.Request{Messages: messages, MaxOutputTokens: 256, AllowTruncated: true})
	if e != nil {
		return entry, e
	}
	if e = ctx.Err(); e != nil {
		return entry, e
	}
	if response.Message.Role != "assistant" || len(response.Message.ToolCalls) > 0 || response.Message.Content == "" {
		return entry, fmt.Errorf("model returned no chat text")
	}
	if len(response.Message.Content) > 64<<10 {
		return entry, fmt.Errorf("chat response exceeds 64 KiB")
	}
	entry.Content = response.Message.Content
	entry.Truncated = response.Truncated
	return entry, nil
}
