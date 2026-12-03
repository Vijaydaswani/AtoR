package model_test

import (
	"ator/internal/model"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExplicitCloudConsent(t *testing.T) {
	if _, err := model.NewHTTP("https://example.com/v1", "", "test", false, nil); err == nil {
		t.Fatal("remote endpoint without consent")
	}
	if _, err := model.NewHTTP("http://example.com/v1", "", "test", true, nil); err == nil {
		t.Fatal("remote HTTP accepted")
	}
}

func TestChatTruncationAndAgentJSONMode(t *testing.T) {
	var jsonMode bool
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		json.NewDecoder(r.Body).Decode(&req)
		if (req["response_format"] != nil) != jsonMode {
			t.Error("JSON mode must be per request")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"partial"},"finish_reason":"length"}]}`))
	}))
	defer s.Close()
	p, _ := model.NewHTTP(s.URL, "", "test", false, []string{"json-output"})
	resp, err := p.Generate(context.Background(), model.Request{AllowTruncated: true})
	if err != nil || !resp.Truncated || resp.Message.Content != "partial" {
		t.Fatal("chat discarded partial output")
	}
	jsonMode = true
	if _, err = p.Generate(context.Background(), model.Request{JSONOutput: true}); err == nil {
		t.Fatal("agent accepted truncated structured output")
	}
}

func TestNativeSchemaFormatAndToolCompatibility(t *testing.T) {
	schema := json.RawMessage(`{"type":"object","required":["reply"],"additionalProperties":false,"properties":{"reply":{"type":"string"}}}`)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req["tools"] != nil {
			if req["response_format"] != nil {
				t.Error("native tools cannot be combined with response_format")
			}
		} else if req["messages"] != nil {
			format, ok := req["response_format"].(map[string]any)
			if !ok || format["type"] != "json_schema" {
				t.Error("missing structured output format")
			} else {
				wrapper := format["json_schema"].(map[string]any)
				if wrapper["strict"] != true {
					t.Error("schema not strict")
				}
				got := wrapper["schema"].(map[string]any)
				if got["additionalProperties"] != false || got["required"].([]any)[0] != "reply" {
					t.Error("agent schema not forwarded")
				}
			}
		} else if req["response_format"] != nil {
			t.Error("plain chat constrained unexpectedly")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{}"},"finish_reason":"stop"}]}`))
	}))
	defer s.Close()
	p, _ := model.NewHTTP(s.URL, "", "native-test", false, []string{"json-output", "tool-calling"})
	p.SchemaConstrained = true
	for _, r := range []model.Request{
		{Messages: []model.Message{{Role: "user", Content: "Explain an AI runtime"}}, JSONOutput: true, OutputSchema: schema},
		{JSONOutput: true, OutputSchema: schema, Tools: []model.Tool{{Type: "function", Function: model.Function{Name: "read_file"}}}},
		{OutputSchema: schema},
	} {
		if _, err := p.Generate(context.Background(), r); err != nil {
			t.Fatal(err)
		}
	}
}
func TestHTTPProviderContract(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("wrong endpoint/auth")
		}
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		if req["model"] != "test-model" || req["max_tokens"] != float64(100) {
			t.Error("bad request")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{}"},"finish_reason":"stop"}],"usage":{"prompt_tokens":20,"completion_tokens":3}}`))
	}))
	defer s.Close()
	p, err := model.NewHTTP(s.URL+"/v1", "secret", "test-model", false, []string{"json-output"})
	if err != nil {
		t.Fatal(err)
	}
	r, err := p.Generate(context.Background(), model.Request{Messages: []model.Message{{Role: "user", Content: "test"}}, MaxOutputTokens: 100})
	if err != nil {
		t.Fatal(err)
	}
	if !r.UsageKnown || r.InputTokens != 20 || r.OutputTokens != 3 {
		t.Fatal("usage lost")
	}
}
