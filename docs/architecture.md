# AToR — Agent-to-Runtime

AToR owns the CLI, agent runtime, model engine interface, package cache, and registry service. Hugging Face is an additional model source. Ollama is not a dependency.

The starting design is the supplied AgentShip specification, renamed to AToR, with these user decisions: build our own engine and CLI; provide our own registry; support pulling from Hugging Face.

## Components

- `cmd/ator` and `internal/cli`: CLI and process lifecycle.
- `internal/spec`: strict versioned manifest validation.
- `internal/artifact`: deterministic OCI packaging and verified cache.
- `internal/engine`: AToR's agent loop, tool mediation, budgets, cancellation, output validation.
- `internal/model`: provider contract and explicit development fixture / HTTP adapters.
- `internal/inference`: pinned backend installation, model receipt verification, CPU model process management, private endpoint authentication, and shutdown.
- `internal/conversation`: bounded, in-memory model and agent sessions with follow-up context and activity events.
- `internal/console` and `web`: embedded local UI and authenticated same-origin APIs; asynchronous cancellable operations.
- `internal/registry`: AToR's own development registry implementing the subset of OCI Distribution needed for agent push/pull.
- `internal/hub`: Hugging Face revision resolution and bounded, verified downloads.
- `internal/store`: SQLite run and event metadata.

## First development milestone

Provide a runnable document-reader agent, a deterministic fixture for offline engine verification, an optional OpenAI-compatible HTTP provider, deterministic agent build/inspect, registry round trips, Hugging Face model file downloads, and negative permission tests. The fixture is explicitly selected and does not perform model inference.

The interactive slice adds CPU inference through a pinned llama.cpp process managed by AToR. The Go control plane owns model selection, verification, private endpoint credentials, readiness, cancellation, chat sessions, and policy. llama.cpp implements tensor execution, tokenization, and generation. This is not an implementation of new tensor kernels. There is no Ollama dependency or automatic cloud fallback.

Native final answers use the package JSON Schema as a generation constraint and are validated again by AToR. The pinned backend cannot combine tool definitions and response grammars in one request: tool turns omit the grammar, and a final answer with an invalid structure gets one schema-constrained formatting turn with tools disabled. That turn consumes the same time, token, and turn budgets. Malformed output remains available in console memory for diagnosis and is never written to the audit database.

Each console owns at most one loaded model. It currently uses 4,096 context tokens, one inference slot, and four CPU threads. Model weights must be a GGUF file recorded by the Hugging Face downloader; their SHA-256 is checked again before load. Tool support is operator-declared and remains model-dependent. GPU execution, memory quotas, automatic capability detection, and split GGUF loading remain future work.

`ator chat` runs a direct model conversation. `ator exec` runs a declarative agent conversation: each message gets a new audited run under the same package digest, fixed grants, package budgets, and output schema. Successful user/assistant exchanges carry forward as context, while read tracking and tool grants are evaluated afresh. Failed and cancelled turns are displayed but do not enter future model context. This command does not execute host shell commands.

The console stores conversations and results only in memory; SQLite retains redacted run metadata. Ten sessions, bounded transcripts, and four concurrent console jobs prevent unbounded activity. Model output is currently returned after generation rather than streamed. API access requires a process token plus loopback Host and same-origin checks; this is a local trusted-user interface, not a multi-user service.

## Contracts and boundaries

`apiVersion: ator.dev/v1alpha1` and `application/vnd.ator.*` are provisional identifiers, not claims of domain ownership or registered media types. The agent bundle remains distinct from model weights. OCI-compatible transport lets AToR operate its own registry without inventing a distribution protocol.

Package content, input documents, tool responses, and model output are untrusted. Runtime tool access requires both a package request and an explicit CLI grant. Developer mode adds a deliberately gated command vector for project work: `exec_command` runs without a shell, inside a granted writable mount, and requires the installation-wide developer and execution policy switches. Files are opened relative to Go's confined filesystem root; arbitrary host access, shell interpolation, and package-supplied permissions are not supported.

Registry service is a loopback-only development service. Production identity, tenant isolation, TLS deployment, signing, quotas, model-sized registry uploads, and garbage collection are later work. Hugging Face downloads are pinned to a resolved commit, capped by an explicit byte budget, and never execute repository code.

## Follow-on milestones

1. Model capability validation, streaming, resource controls, and broader native backend coverage.
2. Container worker isolation, approved MCP tools, and per-call approvals.
3. Production registry authentication, signatures, private repositories, and model distribution.
4. Hugging Face agent-package imports and resumable large model snapshots.
5. Streaming model output, retention/purge, release packaging, and platform compatibility.

## Protocol references

- [OCI Distribution](https://github.com/opencontainers/distribution-spec/blob/main/spec.md)
- [ORAS Go](https://oras.land/docs/1.3/client_libraries/go/)
- [Hugging Face downloads](https://huggingface.co/docs/huggingface_hub/en/guides/download)
- [Pinned llama.cpp server](https://github.com/ggml-org/llama.cpp/blob/b12927/tools/server/README.md)
