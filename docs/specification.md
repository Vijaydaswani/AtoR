# AToR specification

Adapted from the supplied AgentShip specification (2 December 2026). AToR is the project name; `ator` is the CLI. The user has additionally directed that AToR own the engine, CLI, and registry and support Hugging Face. The architecture and implementation status in `architecture.md` and the root README describe the active milestone. The roadmap below is a design baseline, not a claim that the system is implemented.

Subsequent user direction also requires an interactive UI, real model loading and chat, and `exec`-style agent interaction. These requirements supersede the original roadmap's suggestion to defer the UI. The current development slice implements these locally, with llama.cpp as the low-level inference backend and AToR managing the runtime and conversations.

## Confirmed scope amendments

- Build AToR’s own agent engine and model engine interface; no Ollama dependency.
- Provide an AToR registry service using OCI-compatible distribution.
- Pull compatible model artifacts from Hugging Face, pinned to immutable revisions.
- Native model inference and production registry capabilities are separate implementation milestones.

AToR

## Build. Ship. Run.

Product requirements, runtime architecture, packaging protocol, security model and implementation roadmap

Version 0.1 | 2 December 2026 | Working name, not cleared for public use

## Executive decision

Build a local-first agent runtime that treats an agent as a versioned, portable artifact: instructions, tools, model requirements, permissions and optional executable code. Use OCI registries for distribution and existing container isolation for untrusted execution. The runtime owns the agent loop, policy enforcement, budgets and lifecycle for declarative agents. Custom agents use a separate, explicitly trusted execution contract.

## North star

```text
ator pull registry.example/agents/doc-analyzer:1.0
ator run registry.example/agents/doc-analyzer:1.0 \
  --mount ./docs:/input:ro --task "Summarize the reports"
```

## Document map

01 Product scope • 02 Architecture • 03 Package format • 04 Registry • 05 CLI • 06 Execution • 07 Models • 08 Tools • 09 Security • 10 State and API • 11 Reference agents • 12 Engineering • 13 Testing • 14 Roadmap • 15 Business • 16 Decisions and launch gates

Status: proposed specification, not implemented or benchmarked. All targets, costs and schedules are planning assumptions.

## 01  Product requirements

## Users and jobs

Individual developers: run useful agents without installing their dependencies. Agent authors: publish reproducible packages. Platform teams: approve and distribute agents with predictable permissions. Enterprise operators: audit model and tool usage without giving agents unrestricted access.

## MVP requirements

FR-01 Build and validate a declarative agent from a local directory. FR-02 Push/pull immutable OCI artifacts with registry authentication. FR-03 Execute locally with explicit model selection, task input and read-only mounts. FR-04 Discover and invoke approved tools through MCP or built-in adapters. FR-05 Enforce time, turn, token and tool-call limits. FR-06 Inspect artifact metadata and permissions before execution. FR-07 Stream logs, produce structured results and cancel runs. FR-08 Support offline execution with cached artifacts and a compatible local model.

## Non-goals

No model training, custom container engine, public marketplace, distributed scheduling, autonomous self-modification, unrestricted shell, browser automation or multi-agent orchestration in v0.1. No guarantee of deterministic model output or universal framework compatibility.

## Acceptance

A new user can install the CLI, pull a reference agent, choose a model and complete a task in under five minutes excluding model downloads. An author can publish a package and reproduce its digest on another host. Unauthorized tool calls fail closed.

## 02  System architecture

```text
CLI (Go/Cobra)
  |-- artifact manager --> OCI registry (ORAS)
  |-- local run supervisor --> SQLite + event stream
       |-- policy engine / budget controller
       |-- agent loop --> model gateway --> local/cloud LLM
       |-- tool broker --> MCP servers / sandbox workers
       |-- output validator --> result + audit log
```

## Control and data planes

The CLI and supervisor are trusted host processes. The model gateway handles credentials and model traffic; the tool broker mediates every tool call. Untrusted executable tools run in isolated containers without host credentials, Docker socket or direct model access. The supervisor owns cancellation and cleanup. The registry stores artifacts, not user conversations.

## Implementation choices

Go for CLI and runtime; Cobra for commands; ORAS Go library for OCI; SQLite for local metadata; JSON Schema for validation; OpenTelemetry for optional traces; Docker Engine as initial sandbox backend. macOS and Windows use a Linux container VM; Linux is the primary CI target. No daemon is required for foreground MVP runs.

## Trust boundaries

Treat prompts, model output, documents, package contents and tool responses as untrusted data. Only user-approved policy grants capabilities. A model suggestion never directly executes a command. Host credentials stay outside the sandbox.

## 03  Agent package specification

```yaml
apiVersion: ator.dev/v1alpha1
kind: Agent
metadata:
  name: doc-analyzer
  version: 1.0.0
spec:
  mode: declarative
  instructions: prompts/system.md
  model:
    capabilities: [tool-calling]
  tools:
    - name: read_document
      source: builtin:document-reader
  permissions:
    mounts: [{path: /input, access: ro}]
    network: deny
  limits:
    timeoutSeconds: 180
    maxTurns: 12
    maxToolCalls: 20
    maxTokens: 16000
  outputSchema: schemas/result.json
```

## Package layout and validation

```text
Agentfile.yaml
prompts/system.md
schemas/result.json
tools/                  # optional definitions
README.md
LICENSE
agent.lock.json         # pinned dependencies
```

Require unique tool names, valid semantic version, relative internal paths and known schema version. Reject traversal, symlinks escaping the root, unknown security fields, oversized files and unpinned executable dependencies. Never package .env files or credentials. Canonicalize manifest and archive metadata for reproducible builds.

## 04  OCI distribution protocol

## Artifact contract

Use OCI image manifests with artifactType application/vnd.ator.agent.v1. Config media type application/vnd.ator.config.v1+json; package layer application/vnd.ator.bundle.v1.tar+gzip. These are proposed vendor media types, not registered standards. Config contains schema version, metadata and capability summary. Layer contains the validated package. Verify every descriptor digest and size.

## Build / push / pull

Build normalizes paths, timestamps and ownership, produces a deterministic compressed archive, computes digests and writes to local content-addressed storage. Push uploads blobs then manifest using OCI Distribution. Pull resolves a tag once to a digest, verifies manifest and blobs, checks trust policy and installs atomically. Never execute on pull. Tags are mutable; production runs should use digests.

```text
ghcr.io/example/doc-analyzer:1.0.0
ghcr.io/example/doc-analyzer@sha256:<digest>
~/.ator/blobs/sha256/<digest>
```

## Compatibility and trust

Start with GHCR and a local OCI registry; test ACR and Harbor before claiming support. Use registry credential helpers or OS keychain; no plaintext passwords in logs. Support private repositories and TLS by default. Add signature verification with Cosign in the security milestone; enterprise mode requires trusted signer and digest. Garbage collection must preserve blobs referenced by active runs.

## 05  CLI contract

```text
ator init <name>
ator build -t <ref> <directory>
ator login <registry>
ator push <ref>
ator pull <ref>
ator list [--json]
ator inspect <ref> [--json]
ator run <ref> --task <text> --model <provider/model>
  [--mount <host>:<guest>:ro] [--allow-tool <name>]
  [--timeout 180s] [--max-tokens 16000] [--json]
ator ps [--all]
ator logs <run-id>
ator stop <run-id>
ator rm <ref>
```

## Behavior

Use stderr for progress and diagnostic events; stdout for final result or JSON event stream when requested. Exit codes: 0 success, 1 execution failure, 2 invalid input, 3 policy denial, 4 budget exhausted, 5 provider/registry failure, 130 interrupted. Inspect shows digest, signer status, model requirements and requested permissions. Non-interactive runs fail when approval is needed.

## Configuration

Precedence: enforced admin policy > explicit user grants and restrictive CLI overrides > project settings > user settings > package defaults. Effective permissions are the intersection of policy, package requests and user grants. A package cannot expand host permissions. Detached execution and compose are post-MVP features.

## 06  Runtime execution contract

## Lifecycle

```text
CREATED -> VALIDATING -> READY -> RUNNING
RUNNING <-> WAITING_APPROVAL
RUNNING -> SUCCEEDED | FAILED | CANCELLED | EXHAUSTED
```

Resolve immutable artifact, validate schema and trust, calculate effective policy, select compatible model, prepare workspace and tool sessions, then execute. Each turn: check limits, send messages and allowed tool schemas, validate returned tool arguments, authorize invocation, execute with timeout, append bounded result, repeat or validate final output. Always finalize audit state and destroy temporary workers.

## Failure and concurrency

Retry transient model requests with bounded exponential backoff only before a response is accepted. Never automatically retry a side-effecting tool without a verified idempotency key. On interruption cancel provider requests and terminate workers; record uncertain external side effects. Use one run ID per invocation and unique workspaces. Limit concurrent runs per host.

## Custom agent mode (later)

Define an explicit worker protocol over stdin/stdout JSON-RPC or local socket: initialize, execute, cancel, result and events. Custom code is sandboxed and uses broker-mediated tools and models. Existing LangChain/CrewAI agents need adapters; arbitrary framework code is not automatically portable.

## 07  Model gateway and budgets

## Provider interface

```text
Capabilities(ctx, model) -> capability set
Generate(ctx, request) -> stream of events
EstimateTokens(request) -> estimate
Usage(response) -> input/output token counts
```

Implement OpenAI-compatible and AToR native inference adapters first, then native Anthropic and other providers. Normalize messages, tool calls, streaming deltas, finish reasons and errors. Preserve provider-specific features only behind capability flags. Reject incompatible models before running. Model override must satisfy required capabilities.

## Budget policy

Reserve estimated input and maximum output tokens before each request. Reconcile actual usage when reported; use conservative estimates otherwise. Enforce wall-clock, turn, tool-call and output-size limits independently. Monetary limits require a configured price table and conservative estimates; refuse strict monetary budgets when pricing is unknown. Cloud billing may differ from estimates.

## Privacy and secrets

Local-only mode denies cloud endpoints and remote tools. Cloud mode requires explicit consent to send task data and selected tool results to the provider. Keep API keys in host keychain or injected environment, never in agent bundles, prompts or worker environments. Redact sensitive telemetry by default.

## 08  Tool integration

## MCP and built-in tools

MCP client supports initialization, tools/list and tools/call. Start with stdio servers launched inside a sandbox; add authenticated Streamable HTTP with explicit endpoint allowlists later. Pin server image digests and approved tool schemas. Treat server descriptions and responses as untrusted. Do not automatically enable discovered tools.

```text
ToolRequest {runId, callId, name, arguments}
ToolResult  {callId, status, content, durationMs}
PolicyDecision {allowed, reason, approvalRequired}
```

## Tool execution rules

Validate arguments against JSON Schema and enforce path boundaries, allowed commands, network destinations and output limits. Reject shell interpolation; use fixed executable and argument vectors. Mount only approved directories. Classify operations as read, write or destructive; require explicit approval for side effects and deny unsupported operations.

## Approval workflow

Show exact tool, arguments, destination and expected side effects. Approval is scoped to one call or a narrowly defined session grant; never inferred from model output. Expire approvals and audit decisions. Remote services must enforce their own authorization; MCP itself is not a security boundary.

## 09  Security and threat model

## Threats and mitigations

Malicious artifact: digest verification, size limits, schema validation, trusted signatures. Prompt injection: separate instructions from data, tool broker enforcement and human approval. Data exfiltration: deny network by default, allowlisted model endpoints, explicit cloud consent. Sandbox escape: non-root containers, dropped capabilities, read-only root, no privileged mode, no host socket, resource limits and patched runtime. Credential theft: host-only secrets and scoped tokens. Supply-chain compromise: pinned dependencies, SBOM and signed releases.

## Isolation requirements

Use dedicated temporary workspace, CPU/memory/PID limits, restricted mounts and no network for local executable tools. Do not rely on Docker alone as a strong hostile multi-tenant boundary; consider gVisor or microVMs for managed execution. Prevent symlink traversal and time-of-check/time-of-use path attacks using safe file APIs.

## Audit and retention

Record artifact digest, model identity, policy decisions, tool names, timestamps, usage and result status. Redact arguments and content unless explicitly enabled. Default retention proposal: 30 days for metadata, no persisted raw prompts unless opted in. Provide purge command before public beta. Security tests must prove denial paths, not merely configuration presence.

## 10  State, API and observability

## Local storage

```text
artifacts(digest PK, ref, manifest, created_at)
runs(id PK, digest, status, model, started_at, ended_at)
events(run_id, seq, type, timestamp, redacted_payload)
usage(run_id, input_tokens, output_tokens, estimated_cost)
approvals(run_id, call_id, decision, expires_at)
```

Use SQLite WAL, transactional state transitions, schema migrations and monotonic per-run event sequence. Keep raw artifacts in content-addressed storage and results in per-run directories. On restart mark abandoned foreground runs interrupted; never silently replay tools.

## Future daemon API

```text
POST /v1/runs          GET /v1/runs/{id}
GET /v1/runs/{id}/events  # SSE, resume by sequence
POST /v1/runs/{id}/cancel
POST /v1/runs/{id}/approvals
```

Daemon is post-MVP; bind Unix socket or authenticated local endpoint only. Remote API requires TLS, identity and per-run authorization. Use idempotency keys for run creation.

## Observability

Metrics: run duration, completion rate, tool denial rate, token usage, provider errors and sandbox startup time. Trace model/tool calls with run IDs; never export prompt bodies by default. Provide JSON logs and opt-in OTLP export.

## 11  Reference agents and workflows

## Document analyzer (first vertical slice)

Inputs: mounted PDF/text files and question. Tools: bounded text extraction and file listing. Output: summary, findings and file/page references. No network tools. Test with known documents and malicious embedded instructions; require source references to exist.

## Python scripter

Inputs: task and optional read-only data. Generate code into temporary workspace, run in network-disabled Python container with pinned dependencies and time/memory limits. Export script and test result only after validation. No automatic pip install or host execution.

## Terraform reviewer

Read Terraform source and pre-generated plan JSON. Identify destructive changes, security issues and cost considerations with evidence. Never run apply; plan generation is excluded initially because it can require cloud credentials and execute providers.

## Kubernetes doctor and code reviewer

Kubernetes doctor initially consumes exported manifests/events; live read-only API access is a later scoped connector. Code reviewer reads a mounted repository and returns file/line findings; no commits or PR writes by default.

## Example result

```json
{"status":"succeeded","findings":[{"severity":"high",
 "source":"main.tf:12","message":"Review public access"}],
 "usage":{"inputTokens":1200,"outputTokens":300}}
```

## 12  Repository and engineering plan

```text
ator/
  cmd/ator/          # CLI entrypoint
  internal/artifact/      # OCI + cache
  internal/spec/          # schema validation
  internal/runtime/       # agent loop + lifecycle
  internal/model/         # provider adapters
  internal/tools/         # MCP + broker
  internal/policy/        # authorization + budgets
  internal/sandbox/       # container backend
  internal/store/         # SQLite + migrations
  schemas/                # public versioned contracts
  agents/                 # reference packages
  tests/integration/      # registry + model fixtures
  docs/                   # ADRs, threat model, tutorials
```

## Engineering workflow

Use Go modules, gofmt, go vet, race detector, lint and vulnerability scanning. CI runs unit tests, fake-provider integration tests and registry round-trip tests on pull requests. Release via GoReleaser for Linux/macOS/Windows binaries, checksums, SBOM and signed provenance. Test Windows/ARM before declaring support.

## Architecture decisions

ADR-001 OCI over custom registry. ADR-002 Go control plane over Python-only runtime. ADR-003 brokered tools over direct agent execution. ADR-004 foreground supervisor before daemon. ADR-005 declarative agents before custom code. Each ADR records alternatives, tradeoffs and reversal conditions.

## 13  Verification and release gates

## Test matrix

Unit: manifest parsing, policy intersection, budget accounting, path safety, state transitions. Integration: local registry push/pull, digest corruption, private auth, fake model tool calls, MCP timeout, cancellation and cleanup. End-to-end: reference agent with local model and one cloud model. Security: archive traversal, symlink escape, prompt injection, unauthorized network, secret leakage, resource exhaustion and destructive tool denial.

## Proposed measurable targets

CLI startup under 500 ms excluding runtime initialization; cached package inspection under 1 second; sandbox startup under 5 seconds on reference hardware; 100% denial of explicitly forbidden operations in test suite; no leaked workers after cancellation. Measure agent task quality separately from runtime correctness using fixed fixtures and repeated runs. Targets are not measured results.

## Release checklist

All critical acceptance tests pass; no unresolved critical/high exploitable security defects; installation and uninstall documented; supported platform matrix published; license and third-party notices reviewed; registry compatibility tested; reference agents pinned; migration and rollback tested; known limitations published.

## 14  Delivery roadmap

## Weeks 1–2 | Vertical slice

Create repository, ADRs, schema, CLI init/validate/run, fake model and one real provider. Implement document analyzer with brokered read-only tool. Exit: one task completes with structured result and enforced timeout.

## Weeks 3–4 | Distribution

Implement deterministic build, OCI push/pull, cache, inspect, registry auth and digest validation. Exit: identical package runs on two hosts.

## Weeks 5–6 | Isolation and tools

Implement container worker, MCP stdio, approvals, token limits, cancellation and audit. Add Python scripter and Terraform reviewer. Exit: negative security tests pass.

## Weeks 7–8 | Developer preview

Add local model adapter, documentation, CI release pipeline, install scripts and example packages. Exit: external developer can reproduce quickstart.

## Weeks 9–12 | Public beta hardening

Signatures, compatibility tests, retention/purge, performance benchmarks, threat model review, contributor feedback and naming clearance. Later: daemon, compose, registry UI, Kubernetes operator and managed execution. Estimate assumes a focused solo engineer or small team; security hardening and platform support may extend schedule.

## 15  Product and business strategy

## Positioning

The distribution and execution layer for AI agents, not another framework. Compete on portability, secure tool integration, simple CLI and reproducible packaging. Validate against existing agent runtimes, MCP registries, OCI agent packaging and workflow products before claiming novelty.

## Open-source strategy

Proposed Apache-2.0 for CLI, runtime and specification, subject to legal review. Publish reference agents, contribution guide, governance and security disclosure policy. Use existing registries initially; build discovery UI only after demand is demonstrated.

## Commercial options

Managed private registry, organization policy, signed catalog, audit exports, enterprise connectors, remote execution and fleet management. Keep local runtime useful without paid services. Pricing is unvalidated; interview platform teams before committing.

## Planning costs and metrics

Prototype infrastructure assumption: USD 0–100/month for CI/registry/test hosting plus variable model API usage; excludes labor, legal and paid security review. Track time-to-first-run, successful runs, repeat users, published packages, external contributors and policy denial rates. First milestone: 10 external developers completing quickstart and 3 independent agent authors publishing packages.

## 16  Decisions, risks and next steps

## Open decisions

Name: AToR is provisional due to existing related projects. Confirm trademark, domain and package availability. License: Apache-2.0 proposed. Registry: GHCR first. Runtime: Docker-backed workers initially. Model: OpenAI-compatible and AToR native inference first. Scope: declarative foreground agents only. All are recommendations, not user-approved commitments.

## Top risks

Existing competitors: validate differentiation with interviews and a competitive review. Tool security: fail closed and commission independent review before hosted multi-tenancy. Model variability: capability negotiation and fixture-based evaluation. OCI compatibility: test media types across target registries. Scope creep: defer UI, marketplace and orchestration until vertical slice succeeds.

## First implementation backlog

P0: scaffold Go module and CLI; define schema and fixtures; implement policy evaluator; build fake model adapter; implement bounded file tool; implement loop and result schema; add integration tests; add OCI cache and registry round trip. P1: sandbox worker, MCP, local model, signing and release automation. P2: daemon, compose and remote execution.

## Technical references for implementation

OCI Image and Distribution specifications: opencontainers.org • ORAS: oras.land • MCP: modelcontextprotocol.io • Sigstore: sigstore.dev • OpenTelemetry: opentelemetry.io. Verify current versions and compatibility during implementation; this document is a proposed design, not a live standards audit.
