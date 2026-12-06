package engine

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"ator/internal/model"
	"ator/internal/policy"
	"ator/internal/spec"
	"ator/internal/store"
)

type Error struct {
	Code int
	Err  error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }
func Code(err error) int {
	if err == nil {
		return 0
	}
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	if errors.Is(err, context.Canceled) {
		return 130
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return 4
	}
	return 1
}

type Options struct {
	Task       string
	Digest     string
	Mounts     []Mount
	Grants     []string
	Timeout    time.Duration
	MaxTokens  int
	OnEvent    func(string, any)
	History    []model.Message
	PolicyHome string
}
type Evidence struct {
	FilesRead    []string `json:"filesRead,omitempty"`
	FilesWritten []string `json:"filesWritten,omitempty"`
	Tools        []string `json:"tools,omitempty"`
}
type Result struct {
	RunID     string   `json:"runId"`
	Status    string   `json:"status"`
	Output    any      `json:"output"`
	RawOutput string   `json:"rawOutput,omitempty"`
	Turns     int      `json:"turns"`
	ToolCalls int      `json:"toolCalls"`
	Tokens    int      `json:"accountedTokens"`
	Evidence  Evidence `json:"evidence"`
}
type Engine struct{ Store *store.Store }

func normalizeJSONOutput(content string) string {
	s := strings.TrimSpace(content)
	if strings.HasPrefix(s, "```") {
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		}
		if strings.HasSuffix(s, "```") {
			s = strings.TrimSpace(strings.TrimSuffix(s, "```"))
		}
	}
	return s
}

func (e *Engine) Run(parent context.Context, p *spec.Package, provider model.Provider, o Options) (result Result, err error) {
	if o.Task == "" {
		return result, &Error{2, fmt.Errorf("task is required")}
	}
	l := p.Manifest.Spec.Limits
	timeout := time.Duration(l.TimeoutSeconds) * time.Second
	if o.Timeout < 0 || o.MaxTokens < 0 {
		return result, &Error{2, fmt.Errorf("overrides must be positive")}
	}
	if o.Timeout > timeout || o.MaxTokens > l.MaxTokens {
		return result, &Error{2, fmt.Errorf("CLI limits may only restrict package limits")}
	}
	if o.Timeout > 0 {
		timeout = o.Timeout
	}
	if o.MaxTokens > 0 {
		l.MaxTokens = o.MaxTokens
	}
	if o.PolicyHome != "" {
		pol, policyErr := policy.Load(o.PolicyHome)
		if policyErr != nil {
			return result, &Error{3, policyErr}
		}
		if policyErr = pol.Check(p, o.Grants); policyErr != nil {
			return result, &Error{3, policyErr}
		}
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	id := make([]byte, 16)
	if _, err = rand.Read(id); err != nil {
		return result, err
	}
	result.RunID = hex.EncodeToString(id)
	result.Status = "CREATED"
	if err = e.Store.Create(store.Run{ID: result.RunID, Digest: o.Digest, Model: provider.ID()}); err != nil {
		return result, err
	}
	state := func(s string, terminal bool) error {
		result.Status = s
		if o.OnEvent != nil {
			o.OnEvent("state", map[string]string{"runId": result.RunID, "status": s})
		}
		return e.Store.Transition(result.RunID, s, terminal)
	}
	defer func() {
		s := "SUCCEEDED"
		if err != nil {
			s = "FAILED"
			switch Code(err) {
			case 4:
				s = "EXHAUSTED"
			case 130:
				s = "CANCELLED"
			}
		}
		if finishErr := state(s, true); finishErr != nil {
			err = errors.Join(err, fmt.Errorf("finalize run: %w", finishErr))
		}
	}()
	if err = state("VALIDATING", false); err != nil {
		return result, err
	}
	for _, cap := range p.Manifest.Spec.Model.Capabilities {
		if !provider.Capabilities()[cap] {
			return result, &Error{2, fmt.Errorf("model has not declared required capability %q", cap)}
		}
	}
	b, err := NewBroker(p, o.Mounts, o.Grants)
	if err != nil {
		return result, &Error{3, err}
	}
	defer b.Close()
	if err = state("READY", false); err != nil {
		return result, err
	}
	if err = state("RUNNING", false); err != nil {
		return result, err
	}
	system := string(p.Files[p.Manifest.Spec.Instructions])
	intent := p.Manifest.Spec.Intent
	if intent.Role != "" || intent.Purpose != "" || len(intent.Inputs) > 0 || len(intent.Outputs) > 0 || intent.Completion != "" {
		b, _ := json.MarshalIndent(intent, "", "  ")
		system += "\n\nAToR AGENT INTENT (follow this contract):\n" + string(b)
	}
	messages := []model.Message{{Role: "system", Content: system}}
	for _, previous := range o.History {
		if (previous.Role != "user" && previous.Role != "assistant") || len(previous.ToolCalls) > 0 || previous.ToolCallID != "" {
			return result, &Error{2, fmt.Errorf("conversation history must contain plain user and assistant messages")}
		}
		messages = append(messages, previous)
	}
	messages = append(messages, model.Message{Role: "user", Content: o.Task})
	ids := map[string]bool{}
	wroteFile := false
	intentNudge := false
	finalizing := false
	for result.Turns < l.MaxTurns {
		if err = ctx.Err(); err != nil {
			return result, err
		}
		req := model.Request{Messages: messages, Tools: b.Tools(), MaxOutputTokens: 512, JSONOutput: true, OutputSchema: json.RawMessage(p.Files[p.Manifest.Spec.OutputSchema])}
		// The corrective writer turn must be a tool-capable request. Keeping the
		// final JSON grammar here causes smaller models to repeat their claim
		// instead of issuing the required write_file call.
		if intentNudge && !wroteFile {
			req.JSONOutput = false
			req.OutputSchema = nil
		}
		if finalizing {
			req.Tools = nil
		}
		estimate := model.Estimate(req)
		remaining := l.MaxTokens - result.Tokens - estimate
		if remaining < 1 {
			return result, &Error{4, fmt.Errorf("token budget exhausted before model request")}
		}
		if remaining < req.MaxOutputTokens {
			req.MaxOutputTokens = remaining
		}
		resp, callErr := provider.Generate(ctx, req)
		result.Turns++
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		if callErr != nil {
			return result, &Error{5, callErr}
		}
		responseBytes, _ := json.Marshal(resp.Message)
		outputEstimate := max(req.MaxOutputTokens, len(responseBytes)+64)
		used := estimate + outputEstimate
		if resp.UsageKnown {
			used = resp.InputTokens + resp.OutputTokens
		}
		if used < 0 {
			return result, fmt.Errorf("invalid usage")
		}
		result.Tokens += used
		if err = e.Store.Event(result.RunID, "model", map[string]any{"turn": result.Turns, "accountedTokens": used}); err != nil {
			return result, err
		}
		if o.OnEvent != nil {
			o.OnEvent("model", map[string]any{"turn": result.Turns, "accountedTokens": used})
		}
		if result.Tokens > l.MaxTokens {
			return result, &Error{4, fmt.Errorf("token budget exceeded")}
		}
		if resp.Message.Role != "assistant" {
			return result, fmt.Errorf("invalid provider response role")
		}
		messages = append(messages, resp.Message)
		if finalizing && len(resp.Message.ToolCalls) > 0 {
			return result, fmt.Errorf("model attempted a tool call during final output formatting")
		}
		if len(resp.Message.ToolCalls) == 0 {
			if len(resp.Message.Content) > 64<<10 {
				return result, fmt.Errorf("output exceeds 64 KiB")
			}
			var output any
			result.RawOutput = resp.Message.Content
			shapeErr := json.Unmarshal([]byte(normalizeJSONOutput(resp.Message.Content)), &output)
			if shapeErr == nil {
				shapeErr = p.Output.Validate(output)
			}
			if shapeErr != nil {
				// llama.cpp cannot combine tools and a response grammar. When a
				// tool-capable turn finishes in prose, request one constrained
				// final answer, with tools disabled and the same run budgets.
				if provider.Capabilities()["schema-output"] && !finalizing && len(req.Tools) > 0 {
					finalizing = true
					messages = append(messages, model.Message{Role: "user", Content: "Format the final answer as JSON matching this schema. Use only information already obtained in this run. No further tools are available. Schema: " + string(req.OutputSchema)})
					continue
				}
				return result, fmt.Errorf("model output does not match schema: %w", shapeErr)
			}
			if err = b.ValidateSources(output); err != nil {
				return result, err
			}
			// A writer must perform a write before output validation. This lets a
			// model that only replied with a claim receive one corrective turn,
			// instead of failing on a missing output path first.
			if strings.Contains(strings.ToLower(intent.Role), "writer") && len(intent.Outputs) > 0 && !wroteFile {
				if !intentNudge && result.Turns < l.MaxTurns {
					intentNudge = true
					messages = append(messages, model.Message{Role: "user", Content: "Your response claims the change is complete, but no write_file call succeeded. You must make the requested change now using write_file before reporting completion. Use a path under the granted workspace mount."})
					continue
				}
				return result, &Error{Code: 3, Err: fmt.Errorf("agent intent requires a file change, but no write_file call succeeded")}
			}
			if err = b.ValidateIntentOutputs(intent); err != nil {
				return result, err
			}
			result.Output = output
			result.RawOutput = ""
			return result, nil
		}
		for _, call := range resp.Message.ToolCalls {
			if result.ToolCalls >= l.MaxToolCalls {
				return result, &Error{4, fmt.Errorf("tool call budget exhausted")}
			}
			if call.ID == "" || ids[call.ID] || call.Type != "function" {
				return result, fmt.Errorf("invalid or repeated tool call ID")
			}
			ids[call.ID] = true
			result.ToolCalls++
			out, toolErr := b.Call(ctx, call)
			if toolErr == nil && call.Function.Name == "write_file" {
				wroteFile = true
			}
			decision := "allowed"
			if toolErr == nil {
				result.Evidence.Tools = append(result.Evidence.Tools, call.Function.Name)
				if call.Function.Name == "read_file" || call.Function.Name == "write_file" {
					var args struct {
						Path string `json:"path"`
					}
					if json.Unmarshal([]byte(call.Function.Arguments), &args) == nil && args.Path != "" {
						if call.Function.Name == "read_file" {
							result.Evidence.FilesRead = append(result.Evidence.FilesRead, args.Path)
						} else {
							result.Evidence.FilesWritten = append(result.Evidence.FilesWritten, args.Path)
						}
					}
				}
			}
			if toolErr != nil {
				decision = "failed"
				if Code(toolErr) == 3 {
					decision = "denied"
				}
			}
			if err = e.Store.Event(result.RunID, "tool", map[string]string{"name": call.Function.Name, "decision": decision}); err != nil {
				return result, err
			}
			if o.OnEvent != nil {
				o.OnEvent("tool", map[string]string{"name": call.Function.Name, "decision": decision})
			}
			if toolErr != nil {
				return result, toolErr
			}
			messages = append(messages, model.Message{Role: "tool", Content: out, ToolCallID: call.ID})
		}
	}
	return result, &Error{4, fmt.Errorf("turn budget exhausted")}
}
