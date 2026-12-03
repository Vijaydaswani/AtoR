package console

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"ator/internal/connector"
	"ator/internal/conversation"
	"ator/internal/engine"
	"ator/internal/model"
	"ator/internal/spec"
)

type providerOptions struct {
	Model        string   `json:"model"`
	BaseURL      string   `json:"baseURL"`
	AllowCloud   bool     `json:"allowCloud"`
	Capabilities []string `json:"capabilities"`
}

func (s *Server) provider(in providerOptions) (model.Provider, error) {
	switch {
	case in.Model == "native":
		return s.inference.Provider()
	case in.Model == "fixture/document-reader":
		return model.Fixture{}, nil
	case strings.HasPrefix(in.Model, "openai/"):
		return model.NewHTTP(in.BaseURL, os.Getenv("ATOR_MODEL_API_KEY"), strings.TrimPrefix(in.Model, "openai/"), in.AllowCloud, in.Capabilities)
	case strings.HasPrefix(in.Model, "connector/"):
		name := strings.TrimPrefix(in.Model, "connector/")
		configs, err := connector.List(s.home)
		if err != nil {
			return nil, err
		}
		for _, c := range configs {
			if c.Name == name {
				if !c.Enabled {
					return nil, fmt.Errorf("connector %q is disabled", name)
				}
				base := c.BaseURL
				if base == "" {
					base = in.BaseURL
				}
				secret, secretErr := s.vault.Get(c.SecretRef)
				if secretErr != nil {
					return nil, secretErr
				}
				return model.NewHTTP(base, secret, c.Model, true, c.Capabilities)
			}
		}
		return nil, fmt.Errorf("connector %q not found", name)
	default:
		return nil, fmt.Errorf("choose native, fixture/document-reader, or openai/<model>")
	}
}
func (s *Server) installEngine(w http.ResponseWriter, r *http.Request) {
	s.begin(w, "engine-install", "Local inference backend", func(ctx context.Context, id string) (any, error) { return s.installBackend(ctx, s.home) })
}
func (s *Server) startModel(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Path        string `json:"path"`
		ToolCalling bool   `json:"toolCalling"`
	}
	if err := decode(w, r, &in); err != nil {
		problem(w, 400, err)
		return
	}
	s.begin(w, "model-load", in.Path, func(ctx context.Context, id string) (any, error) {
		err := s.inference.Start(ctx, in.Path, in.ToolCalling)
		return s.inference.State(), err
	})
}
func (s *Server) newConversation(w http.ResponseWriter, r *http.Request) {
	var in struct {
		providerOptions
		Kind      string         `json:"kind"`
		Reference string         `json:"reference"`
		Mounts    []engine.Mount `json:"mounts"`
		Grants    []string       `json:"grants"`
	}
	if err := decode(w, r, &in); err != nil {
		problem(w, 400, err)
		return
	}
	if in.Kind != "chat" && in.Kind != "agent" {
		problem(w, 400, fmt.Errorf("session kind must be chat or agent"))
		return
	}
	if in.Kind == "chat" && in.Model == "fixture/document-reader" {
		problem(w, 400, fmt.Errorf("chat needs an inference model; the fixture only tests agent execution"))
		return
	}
	p, err := s.provider(in.providerOptions)
	if err != nil {
		problem(w, 400, err)
		return
	}
	var pkg *spec.Package
	o := engine.Options{Mounts: in.Mounts, Grants: in.Grants}
	title := "Model chat"
	if in.Kind == "agent" {
		pkg, o.Digest, err = s.loadAgent(r.Context(), in.Reference)
		if err != nil {
			problem(w, 400, err)
			return
		}
		for _, cap := range pkg.Manifest.Spec.Model.Capabilities {
			if !p.Capabilities()[cap] {
				problem(w, 400, fmt.Errorf("model must support %s for this agent", cap))
				return
			}
		}
		broker, err := engine.NewBroker(pkg, in.Mounts, in.Grants)
		if err != nil {
			problem(w, 400, err)
			return
		}
		broker.Close()
		title = in.Reference
	}
	b := make([]byte, 16)
	if _, err = rand.Read(b); err != nil {
		problem(w, 500, err)
		return
	}
	id := hex.EncodeToString(b)
	c := conversation.New(id, title, p, &engine.Engine{Store: s.store}, pkg, o)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closing || len(s.conversations) >= 10 {
		problem(w, 409, fmt.Errorf("close an existing session before creating another (maximum 10)"))
		return
	}
	s.conversations[id] = c
	respond(w, 201, c.Snapshot())
}
func (s *Server) message(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Message string `json:"message"`
	}
	if err := decode(w, r, &in); err != nil {
		problem(w, 400, err)
		return
	}
	s.mu.Lock()
	c := s.conversations[r.PathValue("id")]
	s.mu.Unlock()
	if c == nil {
		problem(w, 404, fmt.Errorf("session not found"))
		return
	}
	s.begin(w, "message", c.Snapshot().ID, func(ctx context.Context, id string) (any, error) {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		defer cancel()
		entry, err := c.Send(ctx, in.Message)
		if entry.Result != nil {
			s.mu.Lock()
			s.jobs[id].RunID = entry.RunID
			s.mu.Unlock()
			return entry.Result, err
		}
		return entry, err
	})
}
func (s *Server) deleteConversation(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.conversations[r.PathValue("id")]
	if c == nil {
		problem(w, 404, fmt.Errorf("session not found"))
		return
	}
	if c.Snapshot().Busy {
		problem(w, 409, fmt.Errorf("stop the response before closing this session"))
		return
	}
	// Include accepted jobs that have not reached Send yet.
	for _, j := range s.jobs {
		if j.Kind == "message" && j.Label == r.PathValue("id") && j.Status == "RUNNING" {
			problem(w, 409, fmt.Errorf("session has a pending message"))
			return
		}
	}
	delete(s.conversations, r.PathValue("id"))
	respond(w, 200, map[string]bool{"closed": true})
}
