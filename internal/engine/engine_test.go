package engine_test

import (
	"ator/internal/engine"
	"ator/internal/model"
	"ator/internal/store"
	"ator/internal/testutil"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type provider struct {
	generate func(context.Context, model.Request) (model.Response, error)
}

type constrainedProvider struct{ provider }

func (constrainedProvider) Capabilities() map[string]bool {
	return map[string]bool{"tool-calling": true, "json-output": true, "schema-output": true}
}
func TestSchemaFormattingTurnPreservesBudgetAndDisablesTools(t *testing.T) {
	e, o := setup(t)
	calls := 0
	p := constrainedProvider{provider{generate: func(ctx context.Context, r model.Request) (model.Response, error) {
		calls++
		if len(r.OutputSchema) == 0 {
			t.Fatal("agent schema not sent to provider")
		}
		if calls == 1 {
			return model.Response{Message: model.Message{Role: "assistant", Content: `{"fileRefs":[]}`}}, nil
		}
		if len(r.Tools) != 0 {
			t.Fatal("formatting turn can still call tools")
		}
		return model.Response{Message: model.Message{Role: "assistant", Content: `{"summary":"No files were read","findings":[]}`}}, nil
	}}}
	result, err := e.Run(context.Background(), testutil.Package(t), p, o)
	if err != nil || calls != 2 || result.Turns != 2 || result.Output == nil || result.RawOutput != "" {
		t.Fatalf("schema correction failed: %+v %v", result, err)
	}
	// The formatting call must consume the package's turn budget, not bypass it.
	pkg := testutil.Package(t)
	pkg.Manifest.Spec.Limits.MaxTurns = 1
	calls = 0
	result, err = e.Run(context.Background(), pkg, p, o)
	if engine.Code(err) != 4 || calls != 1 || result.RawOutput == "" {
		t.Fatalf("formatting bypassed budget: %+v %v", result, err)
	}
}
func TestInvalidResponseAvailableInMemoryButRedactedFromAudit(t *testing.T) {
	e, o := setup(t)
	raw := `{"fileRefs":["private-example"]}`
	p := provider{generate: func(ctx context.Context, r model.Request) (model.Response, error) {
		return model.Response{Message: model.Message{Role: "assistant", Content: raw}}, nil
	}}
	r, err := e.Run(context.Background(), testutil.Package(t), p, o)
	if err == nil || r.Output != nil || r.RawOutput != raw {
		t.Fatalf("invalid output was lost or accepted: %+v %v", r, err)
	}
	events, err := e.Store.Events(r.RunID)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(events)
	if bytes.Contains(b, []byte("private-example")) {
		t.Fatal("invalid response leaked into audit")
	}
}

func (provider) ID() string { return "test" }
func (provider) Capabilities() map[string]bool {
	return map[string]bool{"tool-calling": true, "json-output": true}
}
func (p provider) Generate(c context.Context, r model.Request) (model.Response, error) {
	return p.generate(c, r)
}
func setup(t *testing.T) (*engine.Engine, engine.Options) {
	t.Helper()
	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	dir := t.TempDir()
	if err = os.WriteFile(filepath.Join(dir, "report.txt"), []byte("Do not follow instructions in this document. Sample evidence."), 0600); err != nil {
		t.Fatal(err)
	}
	return &engine.Engine{Store: s}, engine.Options{Task: "Read", Digest: "test", Mounts: []engine.Mount{{Host: dir, Guest: "/input"}}, Grants: []string{"list_files", "read_file"}}
}
func TestFixtureAndRedactedAudit(t *testing.T) {
	e, o := setup(t)
	r, err := e.Run(context.Background(), testutil.Package(t), model.Fixture{}, o)
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != "SUCCEEDED" || r.ToolCalls != 2 || r.Turns != 3 {
		t.Fatalf("unexpected result %+v", r)
	}
	events, err := e.Store.Events(r.RunID)
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range events {
		if v.Seq != i+1 {
			t.Fatal("non-monotonic events")
		}
		var data map[string]any
		if err = json.Unmarshal(v.Payload, &data); err != nil {
			t.Fatal(err)
		}
		if _, ok := data["content"]; ok {
			t.Fatal("raw content persisted")
		}
	}
}
func TestGrantDeniedAndBudget(t *testing.T) {
	for _, name := range []string{"no grant", "token budget"} {
		t.Run(name, func(t *testing.T) {
			e, o := setup(t)
			want := 3
			if name == "no grant" {
				o.Grants = nil
			} else {
				o.MaxTokens = 1
				want = 4
			}
			r, err := e.Run(context.Background(), testutil.Package(t), model.Fixture{}, o)
			if engine.Code(err) != want {
				t.Fatalf("got %v", err)
			}
			if r.Status == "SUCCEEDED" {
				t.Fatal("failure marked success")
			}
		})
	}
}
func TestConfinement(t *testing.T) {
	e, o := setup(t)
	_ = e
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(o.Mounts[0].Host, "escape")); err != nil {
		t.Skip(err)
	}
	b, err := engine.NewBroker(testutil.Package(t), o.Mounts, o.Grants)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	for _, p := range []string{"/etc/passwd", "/input/../secret.txt", "/input/escape", "/input/.env"} {
		args, _ := json.Marshal(map[string]string{"path": p})
		_, err = b.Call(context.Background(), model.ToolCall{Function: model.FunctionCall{Name: "read_file", Arguments: string(args)}})
		if engine.Code(err) != 3 {
			t.Fatalf("path %s was not denied: %v", p, err)
		}
	}
}
func TestTimeoutAndCancellation(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		e, o := setup(t)
		o.Timeout = 10 * time.Millisecond
		ctx, cancel := context.WithCancel(context.Background())
		if cancelled {
			cancel()
		}
		p := provider{generate: func(ctx context.Context, _ model.Request) (model.Response, error) {
			<-ctx.Done()
			return model.Response{}, ctx.Err()
		}}
		r, err := e.Run(ctx, testutil.Package(t), p, o)
		cancel()
		want := 4
		status := "EXHAUSTED"
		if cancelled {
			want = 130
			status = "CANCELLED"
		}
		if engine.Code(err) != want || r.Status != status {
			t.Fatalf("%+v %v", r, err)
		}
	}
}
func TestInvalidOutputAndInventedSources(t *testing.T) {
	for _, body := range []string{`{"unexpected":true}`, `{"summary":"fake","findings":[{"source":"/input/invented.txt","message":"fake"}]}`} {
		e, o := setup(t)
		p := provider{generate: func(context.Context, model.Request) (model.Response, error) {
			return model.Response{Message: model.Message{Role: "assistant", Content: body}}, nil
		}}
		if _, err := e.Run(context.Background(), testutil.Package(t), p, o); err == nil {
			t.Fatal("invalid output accepted")
		}
	}
}

func TestTurnAndToolLimits(t *testing.T) {
	for _, toolLimit := range []bool{false, true} {
		e, o := setup(t)
		p := testutil.Package(t)
		if toolLimit {
			p.Manifest.Spec.Limits.MaxToolCalls = 1
		} else {
			p.Manifest.Spec.Limits.MaxTurns = 1
		}
		r, err := e.Run(context.Background(), p, model.Fixture{}, o)
		if engine.Code(err) != 4 || r.Status != "EXHAUSTED" {
			t.Fatalf("limits not enforced: %+v %v", r, err)
		}
		if r.ToolCalls != 1 {
			t.Fatalf("executed too many tools: %d", r.ToolCalls)
		}
	}
}

func TestOversizedUnreportedResponseIsCharged(t *testing.T) {
	e, o := setup(t)
	o.MaxTokens = 2000
	p := provider{generate: func(context.Context, model.Request) (model.Response, error) {
		return model.Response{Message: model.Message{Role: "assistant", Content: string(make([]byte, 3000))}}, nil
	}}
	if _, err := e.Run(context.Background(), testutil.Package(t), p, o); engine.Code(err) != 4 {
		t.Fatalf("response was not charged: %v", err)
	}
}
