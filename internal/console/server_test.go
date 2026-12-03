package console_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ator/internal/console"
	"ator/internal/conversation"
	"ator/internal/testutil"
)

type client struct {
	t      *testing.T
	server *httptest.Server
	token  string
}

func TestChatSessionAPIAndIsolation(t *testing.T) {
	c := setup(t)
	requests := make(chan map[string]any, 4)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		requests <- req
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"Hello Ada"},"finish_reason":"stop"}]}`)
	}))
	defer provider.Close()
	code, _ := c.request("POST", "/api/conversations", map[string]any{"kind": "chat", "model": "fixture/document-reader"})
	if code != 400 {
		t.Fatal("fixture accepted as chat model")
	}
	created := c.post("/api/conversations", map[string]any{"kind": "chat", "model": "openai/test", "baseURL": provider.URL + "/v1"})
	id := created["id"].(string)
	for _, text := range []string{"My name is Ada", "What is my name?"} {
		j := c.post("/api/conversations/"+id+"/messages", map[string]string{"message": text})
		if job := c.job(j["id"].(string)); job.Status != "SUCCEEDED" {
			t.Fatal(job.Error)
		}
	}
	first, second := <-requests, <-requests
	if first["response_format"] != nil || len(second["messages"].([]any)) != 4 {
		t.Fatal("chat format or followup history broken")
	}
	_, b := c.request("GET", "/api/state", nil)
	var state struct {
		Conversations []conversation.Snapshot
		Runs          []any
	}
	if err := json.Unmarshal(b, &state); err != nil {
		t.Fatal(err)
	}
	if len(state.Conversations) != 1 || len(state.Conversations[0].Entries) != 4 || len(state.Runs) != 0 {
		t.Fatal("chat session state incorrect")
	}
	code, _ = c.request("DELETE", "/api/conversations/"+id, nil)
	if code != 200 {
		t.Fatal("failed to close session")
	}
	code, _ = c.request("POST", "/api/conversations/"+id+"/messages", map[string]string{"message": "after close"})
	if code != 404 {
		t.Fatal("closed conversation accepted message")
	}
}

func setup(t *testing.T) *client {
	t.Helper()
	app, err := console.New(context.Background(), t.TempDir(), t.TempDir(), "test")
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(app.Handler())
	t.Cleanup(func() {
		s.Close()
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	c := &client{t: t, server: s}
	resp, err := http.Get(s.URL + "/api/session")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var session struct{ Token string }
	if err = json.NewDecoder(resp.Body).Decode(&session); err != nil {
		t.Fatal(err)
	}
	c.token = session.Token
	return c
}
func (c *client) request(method, path string, body any) (int, []byte) {
	c.t.Helper()
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req, err := http.NewRequest(method, c.server.URL+path, bytes.NewReader(b))
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("X-AToR-Session", c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.server.Client().Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return resp.StatusCode, out
}
func (c *client) post(path string, body any) map[string]any {
	c.t.Helper()
	code, b := c.request("POST", path, body)
	if code >= 300 {
		c.t.Fatalf("%s: %d %s", path, code, b)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		c.t.Fatal(err)
	}
	return out
}
func (c *client) job(id string) console.Job {
	c.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		code, b := c.request("GET", "/api/state", nil)
		if code != 200 {
			c.t.Fatalf("state: %d %s", code, b)
		}
		var state struct{ Jobs []console.Job }
		if err := json.Unmarshal(b, &state); err != nil {
			c.t.Fatal(err)
		}
		for _, job := range state.Jobs {
			if job.ID == id && job.Status != "RUNNING" {
				return job
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	c.t.Fatal("job did not complete")
	return console.Job{}
}
func TestLocalAccessBoundary(t *testing.T) {
	c := setup(t)
	for _, tc := range []struct{ name, path, host, origin, fetchSite, token string }{
		{name: "missing session", path: "/api/state"},
		{name: "DNS rebinding", path: "/api/session", host: "attacker.example:8787"},
		{name: "cross origin", path: "/api/session", origin: "https://attacker.example"},
		{name: "cross site", path: "/api/state", fetchSite: "cross-site", token: c.token},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", c.server.URL+tc.path, nil)
			if tc.host != "" {
				req.Host = tc.host
			}
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			req.Header.Set("X-AToR-Session", tc.token)
			resp, err := c.server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != 403 {
				t.Fatalf("got %d", resp.StatusCode)
			}
		})
	}
	code, _ := c.request("GET", "/", nil)
	if code != 200 {
		t.Fatalf("embedded UI missing: %d", code)
	}
	code, _ = c.request("POST", "/api/agents/build", map[string]any{"directory": "missing", "unexpected": true})
	if code != 400 {
		t.Fatal("unknown fields accepted")
	}
}
func TestConsoleBuildRunAndAudit(t *testing.T) {
	c := setup(t)
	dir := t.TempDir()
	for p, b := range testutil.Files(t) {
		target := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	build := c.post("/api/agents/build", map[string]any{"directory": dir, "reference": "reader:1"})
	if j := c.job(build["id"].(string)); j.Status != "SUCCEEDED" {
		t.Fatal(j.Error)
	}
	docs := t.TempDir()
	if err := os.WriteFile(filepath.Join(docs, "report.txt"), []byte("Console test evidence"), 0600); err != nil {
		t.Fatal(err)
	}
	request := map[string]any{"reference": "reader:1", "task": "Read the report", "model": "fixture/document-reader", "mounts": []any{map[string]string{"host": docs, "guest": "/input"}}, "grants": []string{"list_files", "read_file"}}
	run := c.post("/api/runs", request)
	job := c.job(run["id"].(string))
	if job.Status != "SUCCEEDED" || job.RunID == "" {
		t.Fatalf("%+v", job)
	}
	code, b := c.request("GET", "/api/runs/"+job.RunID+"/events", nil)
	if code != 200 || bytes.Contains(b, []byte("Console test evidence")) {
		t.Fatal("audit missing or content leaked")
	}
	session := c.post("/api/conversations", map[string]any{"kind": "agent", "reference": "reader:1", "model": "fixture/document-reader", "mounts": request["mounts"], "grants": request["grants"]})
	message := c.post("/api/conversations/"+session["id"].(string)+"/messages", map[string]string{"message": "Read the report"})
	messageJob := c.job(message["id"].(string))
	if messageJob.Status != "SUCCEEDED" || messageJob.RunID == "" {
		t.Fatalf("agent session failed: %+v", messageJob)
	}
	result, ok := messageJob.Result.(map[string]any)
	if !ok || result["output"] == nil || result["toolCalls"] != float64(2) {
		t.Fatal("agent session run detail lost structured result")
	}
	request["grants"] = []string{}
	run = c.post("/api/runs", request)
	if j := c.job(run["id"].(string)); j.Status != "FAILED" {
		t.Fatal("console bypassed tool grants")
	}
	reg := c.post("/api/registry/start", map[string]string{"listen": "127.0.0.1:0"})
	if reg["running"] != true {
		t.Fatal("registry did not start")
	}
	c.post("/api/registry/stop", map[string]any{})
}
func TestCancelRunThroughConsole(t *testing.T) {
	c := setup(t)
	dir := t.TempDir()
	for p, b := range testutil.Files(t) {
		target := filepath.Join(dir, p)
		os.MkdirAll(filepath.Dir(target), 0755)
		os.WriteFile(target, b, 0644)
	}
	build := c.post("/api/agents/build", map[string]any{"directory": dir, "reference": "reader:1"})
	if j := c.job(build["id"].(string)); j.Status != "SUCCEEDED" {
		t.Fatal(j.Error)
	}
	entered := make(chan struct{})
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		close(entered)
		<-r.Context().Done()
	}))
	defer provider.Close()
	run := c.post("/api/runs", map[string]any{"reference": "reader:1", "task": "Wait", "model": "openai/test", "baseURL": provider.URL + "/v1", "capabilities": []string{"tool-calling", "json-output"}})
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("provider was not called")
	}
	c.post("/api/jobs/"+run["id"].(string)+"/cancel", map[string]any{})
	if j := c.job(run["id"].(string)); j.Status != "CANCELLED" {
		t.Fatalf("cancel failed: %+v", j)
	}
}
