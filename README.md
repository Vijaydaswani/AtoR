# AToR — Agent-to-Runtime

**Website:** [ator.buildnautomate.com](https://ator.buildnautomate.com/) · [Documentation](https://ator.buildnautomate.com/docs/) · [PyPI](https://pypi.org/project/ator/)

[![CI](https://github.com/Vijaydaswani/AToR/actions/workflows/ci.yml/badge.svg)](https://github.com/Vijaydaswani/AToR/actions/workflows/ci.yml)
[![Release](https://github.com/Vijaydaswani/AToR/actions/workflows/release.yml/badge.svg)](https://github.com/Vijaydaswani/AToR/actions/workflows/release.yml)
[![License](https://img.shields.io/github/license/Vijaydaswani/AToR)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/Vijaydaswani/AToR)](go.mod)

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="web/ator-logo-dark.png">
    <img src="ator-dark.png" alt="AToR — Agent-to-Runtime" width="220">
  </picture>
</p>

<p align="center">
  <strong>Run useful agents locally, connect them to approved models, and keep every tool call auditable.</strong><br>
  One runtime for packaged agents, local inference, cloud connectors, MCP tools, services, and workflows.
</p>

<p align="center">
  <img src="web/ator-walking.gif" alt="AToR terminal robot" width="112">
</p>

AToR is a local-first runtime for running declarative agents inside project workspaces. An agent package describes its instructions, tools, permissions, limits, and output schema. A service manifest composes those packages into named workers, while a workflow manifest connects workers into a dependency graph.

AToR can use a verified local GGUF model or an explicitly configured OpenAI-compatible connector. The same agent package works with either model source. AToR owns the runtime process, mounts, grants, run history, evidence checks, and console; it does not require Ollama.

## Why AToR

- **Portable agent packages** — keep an `Agentfile.yaml`, prompt, schema, and examples in Git.
- **Explicit access** — agents receive only the files, tools, network access, and token/time budgets declared in the package.
- **Local or connected models** — use CPU inference for private work or a named cloud connector for larger models.
- **Composable services** — run several specialists side by side with `agent.yaml` and inspect each service like a small runtime.
- **Auditable results** — runs record tool activity, file evidence, validation, status transitions, and bounded output.
- **Workflows with handoffs** — use `workflow.yaml` for dependencies, retries, parallel groups, and agent-to-agent context.
- **One root console** — workspaces are switchable projects served by the background AToR service.

## Demo video

Watch the [AToR product demo](https://ator.buildnautomate.com/assets/ator-demo.mp4), covering the CLI, local console, multi-agent workflows, model connectors, and runtime observability. The video storyboard is documented in [`site/video_storyboard.md`](site/video_storyboard.md).

## Console preview

The console is embedded in the `ator` binary. It includes model management, agent sessions, service logs, workflows, MCP configuration, connectors, Secret Manager, and runtime monitoring.

![AToR models and connected model console](docs/assets/console-models.png)

![AToR model marketplace](docs/assets/console-marketplace.png)

## Install

### PyPI (recommended)

```bash
python -m pip install ator
ator
```

The `ator` package installs the command and downloads the matching native release binary on first use. macOS, Linux, and Windows releases are produced for amd64 and arm64. The console is served by the background root service; users do not need to run a workspace-local server for every project.

### From a release archive

Download the archive for your operating system from GitHub Releases, place `ator` on `PATH`, then install the background service:

```bash
ator service install
ator service status
```

### From source

```bash
./scripts/install.sh                 # macOS/Linux
.\\scripts\\install.ps1             # Windows PowerShell
make install                         # installs to ~/.local/bin/ator
```

Open the console at [http://127.0.0.1:8787](http://127.0.0.1:8787). The root service owns that listener and serves all registered workspaces.

## Five-minute quickstart

Create or enter a project directory and register it as a workspace:

```bash
mkdir weather-agent && cd weather-agent
ator workspace init
ator workspace list
```

Install the local inference backend, pull a small model, and load it from the **Models** page:

```bash
ator engine install
ator model pull hf://Qwen/Qwen2.5-0.5B-Instruct-GGUF \\
  --revision 9217f5db79a29953eb74d5343926648285ec7e67 \\
  --file qwen2.5-0.5b-instruct-q4_k_m.gguf \\
  --max-bytes 550000000
ator model list
```

Use **Model chat** for a direct conversation. Keep model loading manual; the inference backend is managed by AToR.

## Build an agent

An individual agent package lives in the project, never under `.ator/`:

```text
agents/reviewer/
├── Agentfile.yaml
├── prompts/system.md
└── schemas/result.json
```

Build and inspect it:

```bash
ator build agents/reviewer
ator inspect reviewer:0.1.0
```

The manifest is the agent’s contract:

```yaml
apiVersion: ator.dev/v1alpha1
kind: Agent
metadata:
  name: reviewer
  version: 0.1.0
spec:
  mode: declarative
  instructions: prompts/system.md
  intent:
    role: Code reviewer
    purpose: Find correctness, security, and test gaps.
    inputs: [/workspace project files]
    outputs: [/workspace/reports/review.json]
    completion: Every finding cites a file actually read during this run.
  model:
    capabilities: [tool-calling, json-output]
  tools:
    - name: list_files
      source: builtin:list-files
    - name: read_file
      source: builtin:read-file
  permissions:
    mounts:
      - path: /workspace
        access: ro
    network: deny
  limits:
    timeoutSeconds: 180
    maxTurns: 12
    maxToolCalls: 24
    maxTokens: 16000
  outputSchema: schemas/result.json
```

`intent` tells the model why the agent exists and what a complete result must contain. Tools and mounts still enforce the actual boundary. AToR rejects file citations that were not read during the same run and rejects write intents without a successful `write_file` call.

## Run several agents as services

Keep package definitions and service deployment separate. `agent.yaml` belongs in the project root and `.ator/` is reserved for runtime state, caches, models, and history.

```yaml
services:
  reviewer:
    build: ./agents/pr-reviewer
    model: native
    mounts:
      - host: .
        guest: /workspace
    grants: [list_files, read_file]
  tester:
    build: ./agents/dev-tester
    model: connector/openai-main
    mounts:
      - host: .
        guest: /workspace
    grants: [list_files, read_file]
```

Deploy and operate the group:

```bash
ator up -f agent.yaml
ator ps
ator exec reviewer --task "Review the current project for security and correctness"
ator logs -f reviewer
ator stop reviewer
ator restart tester
```

`model: native` uses the loaded local model. `model: connector/<name>` uses a health-checked connector selected from Secret Manager. The service manager keeps separate status, permissions, task history, and logs for every service.

## Developer agents and global policy

Use `mode: developer` when an agent must create or modify a complete project, install dependencies, run tests, or use another build tool. Request the capabilities explicitly in the package:

```yaml
spec:
  mode: developer
  tools:
    - name: list_files
      source: builtin:list-files
    - name: read_file
      source: builtin:read-file
    - name: write_file
      source: builtin:write-file
    - name: exec_command
      source: builtin:exec-command
  permissions:
    mounts:
      - path: /workspace
        access: rw
    network: deny
```

Developer mode is opt-in and remains disabled by default. The installation-wide policy is available in the console’s **Policy** page or through the CLI:

```bash
ator policy status
ator policy enable-developer
ator policy allow-exec
# Enable only when the agent explicitly needs network access:
ator policy allow-network
```

The policy is a second approval layer: it never expands an agent’s declared tools or mounts. Commands run without a shell and are confined to the granted workspace mount. Turn the global switches off again with `ator policy disable-developer`, `ator policy deny-exec`, and `ator policy deny-network`.

## Connect agents with a workflow

Save a dependency graph as `workflow.yaml`:

```yaml
apiVersion: ator.dev/v1alpha1
kind: Workflow
metadata:
  name: weather-app-delivery
spec:
  stages:
    - id: review
      agent: reviewer
      task: Inspect the project and list the highest-priority implementation risks.
      retry: 1
    - id: test
      agent: tester
      needs: [review]
      task: Run the available checks and report regressions, missing tests, and evidence.
    - id: release-notes
      agent: reviewer
      needs: [review, test]
      task: Summarize the review and test results for the release notes.
```

Run it from the CLI or the **Workflows** page:

```bash
ator pipeline run -f workflow.yaml
ator workflow history
```

The workflow monitor shows stage state, logs, retries, supervisor events, and bounded handoff context. Independent stages can use `parallelGroup`; `needs` controls dependencies; `continueOnError` allows a diagnostic branch to finish without stopping the whole run.

## Local models and cloud connectors

Local models are downloaded from Hugging Face with pinned revisions and verified file hashes. For a connected provider, store the credential once and reference it by name:

```bash
export ATOR_VAULT_PASSWORD='use-a-long-workspace-password'
ator secret set openai-main-key 'sk-...'
ator connector add openai-main \\
  --provider openai \\
  --model gpt-4o-mini \\
  --base-url https://api.openai.com/v1 \\
  --secret-ref openai-main-key
ator connector health
```

The secret value is encrypted in the workspace vault and is never returned to the UI or written into `agent.yaml`. The **Marketplace** provides approved model profiles; **Connectors** configures the provider; **Models** shows which local and connected models are ready for chat and agents.

## MCP integrations

Configure an MCP server in the console or CLI, then grant only the tools an agent needs:

The console includes a 50-profile MCP catalog covering project management, communication, documents, CRM, payments, data, observability, and cloud infrastructure. Profiles provide logos, starter tool names, and configuration defaults. Provider-published endpoints are pre-filled where available; credentials, consent, and allowed tools remain explicit and are never bundled.

```bash
ator secret set github-token 'ghp_...'
ator mcp add github \\
  --url https://api.githubcopilot.com/mcp/ \\
  --transport streamable-http \\
  --secret-ref github-token
```

The example [`examples/github-repos-service.yaml`](examples/github-repos-service.yaml) demonstrates a confined GitHub repository exporter with a writable `/exports` mount. Remote responses remain untrusted input and every MCP tool must be explicitly declared by the agent package.

## Included examples

| Example | What it demonstrates |
| --- | --- |
| [`agents/assistant`](agents/assistant) | Minimal structured agent with no tools |
| [`agents/doc-analyzer`](agents/doc-analyzer) | Read-only document analysis with evidence checks |
| [`agents/pr-reviewer`](agents/pr-reviewer) | Security and correctness review of a workspace |
| [`agents/dev-tester`](agents/dev-tester) | Test and diagnostics specialist |
| [`agents/document-reviewer`](agents/document-reviewer) | Documentation consistency review |
| [`examples/team-agents.yaml`](examples/team-agents.yaml) | Multiple specialist services sharing a workspace |
| [`examples/github-repos-service.yaml`](examples/github-repos-service.yaml) | MCP-backed service with confined CSV output |
| [`examples/multi-agent.yaml`](examples/multi-agent.yaml) | Independent local services using one model queue |
| [`examples/documents/report.txt`](examples/documents/report.txt) | Deterministic fixture input for offline checks |

## CLI reference

```text
ator workspace init|list|use|delete
ator engine install
ator model pull|list|load|unload
ator build|inspect|validate|list
ator up|ps|exec|start|stop|restart|rm|logs
ator pipeline run
ator workflow history
ator secret set|list|remove
ator connector add|list|health|remove
ator mcp add|list|remove
ator marketplace list|configure
ator policy status|enable-developer|disable-developer|allow-exec|deny-exec|allow-network|deny-network
ator service install|restart|status|stop
ator ui
```

Use `ator <command> --help` for flags and examples. The full user guide is in [`docs/how-to-use.md`](docs/how-to-use.md); architecture and security details are in [`docs/architecture.md`](docs/architecture.md) and [`docs/specification.md`](docs/specification.md).

## Security model

AToR is designed for a trusted local operator. Agents do not receive arbitrary host shells or unrestricted filesystem access. Access is limited by declared mounts, built-in or MCP tool grants, network policy, output schemas, and execution budgets. The console binds to loopback and validates its request origin. Remote MCP and model responses must be treated as untrusted input.

AToR is an early release. Local CPU inference, agent packages, services, workflows, connectors, MCP configuration, Secret Manager, registry operations, and the embedded console are implemented. GPU acceleration, production multi-tenant isolation, streaming, and a hardened remote deployment mode are not yet part of this release.

## Development

Go 1.26 or newer is required. A pinned toolchain is available in `.tools/go` on the development machine:

```bash
make GO="$PWD/.tools/go/bin/go" build
./.tools/go/bin/go test ./...
./.tools/go/bin/go vet ./...
```

The web console is embedded into the Go binary; no frontend dependency installation is required for the runtime. Contributions should include focused tests and update the relevant example or guide when behavior changes.

## Contributing

Contributions are welcome. Start with [`CONTRIBUTING.md`](CONTRIBUTING.md) for the development workflow, required checks, documentation conventions, and pull request expectations. For larger changes, open an issue first so the design and scope are clear.

## Security

AToR runs agents with explicit permissions, but it is still an early-stage runtime. Please report suspected vulnerabilities privately using the process in [`SECURITY.md`](SECURITY.md). Do not publish credentials, tokens, exploit details, or sensitive workspace data in a public issue or pull request.

## License

AToR is distributed under the license published with the repository. See [`LICENSE`](LICENSE).

## Product site and documentation

The public product site lives in [`site/`](site/), separate from the embedded runtime console in [`web/`](web/). It includes the full CLI reference, Agentfile and intent guidance, workspace and service setup, local and connected model configuration, Secret Manager, MCP, workflow builder and agent-mesh monitoring, runtime telemetry, examples, troubleshooting, and UI screenshots.

Build and validate the static site with Node.js 20+:

```bash
cd site
npm run build
npm run check
npm run dev
```
