package model

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}
type Tool struct {
	Type     string   `json:"type"`
	Function Function `json:"function"`
}
type Function struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}
type Request struct {
	Messages        []Message
	Tools           []Tool
	MaxOutputTokens int
	JSONOutput      bool
	OutputSchema    json.RawMessage
	AllowTruncated  bool
}
type Response struct {
	Message      Message
	InputTokens  int
	OutputTokens int
	UsageKnown   bool
	Truncated    bool
}
type Provider interface {
	ID() string
	Capabilities() map[string]bool
	Generate(context.Context, Request) (Response, error)
}

// Estimate deliberately reserves one token per UTF-8 byte plus protocol overhead.
// This is conservative accounting, not a model-specific tokenizer.
func Estimate(r Request) int {
	b, _ := json.Marshal(r.Messages)
	t, _ := json.Marshal(r.Tools)
	return len(b) + len(t) + 256
}

type Fixture struct{}

func (Fixture) ID() string { return "fixture/document-reader" }
func (Fixture) Capabilities() map[string]bool {
	return map[string]bool{"tool-calling": true, "json-output": true}
}
func (Fixture) Generate(ctx context.Context, r Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}
	call := func(id, name string, args any) Response {
		b, _ := json.Marshal(args)
		return Response{Message: Message{Role: "assistant", ToolCalls: []ToolCall{{ID: id, Type: "function", Function: FunctionCall{Name: name, Arguments: string(b)}}}}}
	}
	last := r.Messages[len(r.Messages)-1]
	if last.Role != "tool" {
		return call("fixture-list", "list_files", map[string]string{"path": "/input"}), nil
	}
	if last.ToolCallID == "fixture-list" {
		var list struct {
			Files []string `json:"files"`
		}
		if err := json.Unmarshal([]byte(last.Content), &list); err != nil {
			return Response{}, err
		}
		if len(list.Files) == 0 {
			return Response{}, fmt.Errorf("fixture requires a text file in /input")
		}
		return call("fixture-read", "read_file", map[string]string{"path": list.Files[0]}), nil
	}
	var file struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(last.Content), &file); err != nil {
		return Response{}, err
	}
	content := file.Content
	if len(content) > 120 {
		content = content[:120]
	}
	b, _ := json.Marshal(map[string]any{"summary": "Development fixture completed; no model inference was performed.", "findings": []any{map[string]string{"source": file.Path, "message": content}}})
	return Response{Message: Message{Role: "assistant", Content: string(b)}}, nil
}

type HTTP struct {
	Endpoint          string
	Token             string
	Model             string
	Caps              map[string]bool
	Client            *http.Client
	SchemaConstrained bool
}

func NewHTTP(base, token, name string, allowCloud bool, caps []string) (*HTTP, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("invalid model base URL")
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	local := host == "localhost" || (ip != nil && ip.IsLoopback())
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return nil, fmt.Errorf("model endpoints require HTTPS, except loopback")
	}
	if !local && !allowCloud {
		return nil, fmt.Errorf("remote model requires --allow-cloud to send task and document content")
	}
	if name == "" {
		return nil, fmt.Errorf("model name is required")
	}
	c := map[string]bool{}
	for _, v := range caps {
		if v != "tool-calling" && v != "json-output" {
			return nil, fmt.Errorf("unknown capability %q", v)
		}
		c[v] = true
	}
	return &HTTP{Endpoint: strings.TrimRight(base, "/") + "/chat/completions", Token: token, Model: name, Caps: c, Client: &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return fmt.Errorf("model endpoint redirects are disabled") }}}, nil
}
func (p *HTTP) ID() string                    { return "openai/" + p.Model }
func (p *HTTP) Capabilities() map[string]bool { return p.Caps }
func (p *HTTP) Generate(ctx context.Context, r Request) (Response, error) {
	body := map[string]any{"model": p.Model, "messages": r.Messages, "max_tokens": r.MaxOutputTokens, "stream": false}
	if len(r.Tools) > 0 {
		body["tools"] = r.Tools
	}
	if p.Caps["json-output"] && r.JSONOutput && !(p.SchemaConstrained && len(r.Tools) > 0) {
		body["response_format"] = map[string]string{"type": "json_object"}
		if p.SchemaConstrained && len(r.OutputSchema) > 0 {
			body["response_format"] = map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "ator_result", "strict": true, "schema": r.OutputSchema}}
		}
	}
	b, err := json.Marshal(body)
	if err != nil {
		return Response{}, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", p.Endpoint, bytes.NewReader(b))
	if err != nil {
		return Response{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.Token != "" {
		req.Header.Set("Authorization", "Bearer "+p.Token)
	}
	resp, err := p.Client.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return Response{}, fmt.Errorf("model provider returned HTTP %d", resp.StatusCode)
	}
	b, err = io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
	if err != nil {
		return Response{}, err
	}
	if len(b) > 1<<20 {
		return Response{}, fmt.Errorf("model response exceeds 1 MiB")
	}
	var data struct {
		Choices []struct {
			Message Message `json:"message"`
			Finish  string  `json:"finish_reason"`
		} `json:"choices"`
		Usage *struct {
			Input  int `json:"prompt_tokens"`
			Output int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err = json.Unmarshal(b, &data); err != nil {
		return Response{}, fmt.Errorf("invalid model response: %w", err)
	}
	if len(data.Choices) != 1 {
		return Response{}, fmt.Errorf("expected one model choice")
	}
	if data.Choices[0].Finish == "length" && !r.AllowTruncated {
		return Response{}, fmt.Errorf("model output was truncated (finish_reason=length, max_output_tokens=%d); shorten the task or increase the agent token budget", r.MaxOutputTokens)
	}
	out := Response{Message: data.Choices[0].Message, Truncated: data.Choices[0].Finish == "length"}
	if out.Message.Role != "assistant" {
		return Response{}, fmt.Errorf("invalid model role")
	}
	if data.Usage != nil {
		if data.Usage.Input < 0 || data.Usage.Output < 0 {
			return out, fmt.Errorf("negative model usage")
		}
		out.InputTokens = data.Usage.Input
		out.OutputTokens = data.Usage.Output
		out.UsageKnown = true
	}
	return out, nil
}
