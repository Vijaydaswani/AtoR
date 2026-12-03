package conversation_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"ator/internal/conversation"
	"ator/internal/engine"
	"ator/internal/model"
	"ator/internal/store"
	"ator/internal/testutil"
)

type provider struct {
	generate func(context.Context, model.Request) (model.Response, error)
}

func (provider) ID() string { return "test" }
func (provider) Capabilities() map[string]bool {
	return map[string]bool{"tool-calling": true, "json-output": true}
}
func (p provider) Generate(ctx context.Context, r model.Request) (model.Response, error) {
	return p.generate(ctx, r)
}
func TestChatFollowupAndFailedTurn(t *testing.T) {
	calls := 0
	p := provider{func(ctx context.Context, r model.Request) (model.Response, error) {
		calls++
		if r.JSONOutput || len(r.Tools) > 0 {
			t.Fatal("plain chat requested JSON or tools")
		}
		if calls == 2 {
			return model.Response{}, errors.New("retryable")
		}
		if calls == 3 {
			if len(r.Messages) != 4 || r.Messages[1].Content != "My name is Ada" || r.Messages[2].Content != "Hello Ada" {
				t.Fatalf("lost or polluted history: %+v", r.Messages)
			}
		}
		return model.Response{Message: model.Message{Role: "assistant", Content: "Hello Ada"}, Truncated: true}, nil
	}}
	s := conversation.New("id", "chat", p, nil, nil, engine.Options{})
	if _, err := s.Send(context.Background(), "My name is Ada"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Send(context.Background(), "failed request"); err == nil {
		t.Fatal("expected failure")
	}
	if _, err := s.Send(context.Background(), "What is my name?"); err != nil {
		t.Fatal(err)
	}
	v := s.Snapshot()
	if len(v.Entries) != 6 || !v.Entries[1].Truncated || v.Busy {
		t.Fatalf("bad transcript: %+v", v)
	}
}
func TestConcurrentMessageAndCancellation(t *testing.T) {
	entered := make(chan struct{})
	p := provider{func(ctx context.Context, r model.Request) (model.Response, error) {
		close(entered)
		<-ctx.Done()
		return model.Response{}, ctx.Err()
	}}
	s := conversation.New("id", "chat", p, nil, nil, engine.Options{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if _, err := s.Send(ctx, "wait"); !errors.Is(err, context.Canceled) {
			t.Errorf("got %v", err)
		}
	}()
	<-entered
	if _, err := s.Send(ctx, "duplicate"); err == nil {
		t.Fatal("overlapping message accepted")
	}
	cancel()
	wg.Wait()
	if s.Snapshot().Busy {
		t.Fatal("cancellation left session busy")
	}
}
func TestAgentFollowupRetainsPolicyAndEvents(t *testing.T) {
	db, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	docs := t.TempDir()
	os.WriteFile(filepath.Join(docs, "report.txt"), []byte("Evidence"), 0600)
	opts := engine.Options{Mounts: []engine.Mount{{Host: docs, Guest: "/input"}}, Grants: []string{"list_files", "read_file"}}
	seenHistory := false
	p := provider{func(ctx context.Context, r model.Request) (model.Response, error) {
		if !r.JSONOutput {
			t.Fatal("agent lost JSON contract")
		}
		if len(r.Messages) > 3 && r.Messages[2].Role == "assistant" && r.Messages[3].Content == "Follow up" {
			seenHistory = true
		}
		return (model.Fixture{}).Generate(ctx, r)
	}}
	s := conversation.New("agent", "reader", p, &engine.Engine{Store: db}, testutil.Package(t), opts)
	first, err := s.Send(context.Background(), "Read")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Send(context.Background(), "Follow up")
	if err != nil {
		t.Fatal(err)
	}
	if first.RunID == second.RunID || !seenHistory {
		t.Fatal("followup did not create a new contextual run")
	}
	tools := 0
	for _, e := range s.Snapshot().Events {
		if e.Kind == "tool" {
			tools++
		}
	}
	if tools != 2 {
		t.Fatal("tool activity missing")
	}
	opts.Grants = nil
	denied := conversation.New("denied", "reader", p, &engine.Engine{Store: db}, testutil.Package(t), opts)
	if _, err = denied.Send(context.Background(), "Read"); engine.Code(err) != 3 {
		t.Fatalf("session bypassed grants: %v", err)
	}
}
