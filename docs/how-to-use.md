# AToR user guide

AToR (Agent-to-Runtime) runs local models and packaged agents inside isolated project workspaces. The root AToR service provides one console; each project keeps its own models, agents, tools, services, and run history.

## Create a workspace

```bash
mkdir my-agent-project
cd my-agent-project
ator workspace init
ator serve
```

Open `http://127.0.0.1:8787`. A project stores all AToR components under `.ator/`:

```text
.ator/
├── ator.workspace.yaml
├── agents/   data/   runs/
├── models/   mcp/    registry/
```

The root service is shared by all workspaces. Do not start one console per project.

## Switch projects

Register another project from its directory:

```bash
cd ../another-project
ator workspace init
ator workspace list
ator workspace use another-project
```

You can also use the workspace switcher in the console header. Switching reloads that project’s agents, models, MCP connections, services, and run history.

Remove a project from the catalog without deleting files:

```bash
ator workspace delete another-project
```

Add `--purge` only when you also want to delete the project directory.

## Install and load a model

AToR installs its verified local inference backend automatically on first console start. Pull a GGUF model from Hugging Face:

```bash
ator model pull hf://Qwen/Qwen2.5-0.5B-Instruct-GGUF \
  --revision 9217f5db79a29953eb74d5343926648285ec7e67 \
  --file qwen2.5-0.5b-instruct-q4_k_m.gguf
```

In the UI, open **Models**, choose **Load model**, then open **Model chat**. Unload a `READY` model before replacing it. Private repositories require `HF_TOKEN`. AToR verifies every downloaded file before execution.

## Build and use an agent

The project-root `agent.yaml` is the user-facing team definition. It lists every service and its permissions. Each `build` path points to a package directory in the project (for example `agents/reviewer`); `.ator/` is reserved for AToR-managed runtime state and caches.

```bash
ator build agents/assistant
```

### Write an Agentfile

Create one directory for each reusable agent under the project root. Users do not place source packages under `.ator/`; AToR uses `.ator/` only for generated state and cached artifacts. Paths in `Agentfile.yaml` are relative to that directory:

```text
agents/reviewer/
├── Agentfile.yaml
├── prompts/
│   └── system.md
└── schemas/
    └── result.json
```

Use this as a starting point:

```yaml
apiVersion: ator.dev/v1alpha1
kind: Agent
metadata:
  name: reviewer
  version: 0.1.0
spec:
  mode: declarative
  instructions: prompts/system.md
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

Declare the agent intent in the manifest so the runtime gives every run the same contract alongside the system prompt:

```yaml
spec:
  intent:
    role: "Task planner"
    purpose: "Create an actionable implementation plan for this project."
    inputs:
      - "/workspace project files"
    outputs:
      - "/workspace/tasks/implementation-plan.md"
    completion: "The plan reflects the files that were actually inspected and includes verification commands."
```

`role` and `purpose` explain why the agent exists. `inputs` and `outputs` describe the handoff between agents. `completion` defines what a finished run must establish. AToR injects this intent into the run’s system context; mounts and tool grants still enforce what the agent can actually access. Keep the intent factual and project-specific.

The main fields are:

- `metadata.name` and `metadata.version` identify the package. Increase the version when you change its behavior or permissions.
- `spec.instructions` points to the system prompt that defines the agent’s role and workflow.
- `spec.model.capabilities` declares required model features such as `tool-calling` and `json-output`.
- `spec.tools` is an allowlist. Use built-ins such as `builtin:list-files`, `builtin:read-file`, and `builtin:write-file`, or an explicitly configured MCP tool such as `mcp:github/search-repositories`.
- `spec.permissions.mounts` controls which guest paths the agent can read or write. Use `ro` for review agents and `rw` only when the agent must create files.
- `spec.permissions.network` is `deny` unless the package is designed to use an approved remote integration.
- `spec.mode: developer` opts into full project development workflows. Add `builtin:exec-command`, use a writable workspace mount, and enable the matching global policy switches before running it.
- `spec.limits` prevents runaway turns, tool calls, tokens, or execution time.
- `spec.outputSchema` points to a JSON Schema. The model must return exactly that shape; set `additionalProperties: false` when you want strict validation.

Keep the prompt focused on the task and require file-backed evidence for reviews. For example:

```md
# Reviewer

Review files under `/workspace`. Use `list_files` before reading files, then use
`read_file` for every source you cite. Return only the JSON shape required by
the output schema. Every finding must include its severity, a `/workspace/...`
source path, and a concise explanation.
```

Build and verify the package before using it:

```bash
ator build agents/reviewer
ator inspect reviewer:0.1.0
ator run reviewer:0.1.0 --task "Review the project for correctness and missing tests"
```

If an output cites a file, the agent must have called `read_file` for that path during the same run. This keeps results auditable and prevents unsupported file references.

### Developer mode and global policy

Developer agents can write source files, install dependencies, run tests, and build projects in any language through the mediated `exec_command` tool. They still need an explicit writable mount and declared tools in the package. The installation-wide guardrail is disabled by default:

```bash
ator policy status
ator policy enable-developer
ator policy allow-exec
```

Enable `ator policy allow-network` only for agents that declare `permissions.network: allow`. The browser console exposes the same controls under **Policy**. These switches never grant access that the package and operator mount grants do not already allow.

Use **Inspect** to review its tools, mounts, capabilities, and output schema. **Model chat** is a normal LLM conversation. **Run an agent** executes one task and validates its result. **Agent sessions** keep an interactive conversation while enforcing the package permissions and budgets.

## Run multiple services

Declare independent services in `agent.yaml`:

```yaml
services:
  tester:
    build: agents/dev-tester
    model: native
  reviewer:
    build: agents/pr-reviewer
    model: connector/openai-main
```

Operate them like containerized services:

```bash
ator up -f agent.yaml
ator ps
ator logs -f reviewer
ator exec tester --task "Review the test coverage"
ator stop reviewer
```

Services share one loaded local model process when `model: native` is used. A service can instead use a configured cloud connector by setting `model: connector/<connector-name>`; the root service resolves the named Secret Manager credential at runtime and never puts the secret in `agent.yaml`. For example, `connector/openai-main` uses the connector created with `ator connector add`. Each service still keeps separate permissions, budgets, status, task history, and logs.

## Connect MCP servers

Configure remote MCP servers in **MCP → Add server**, or use the CLI:

The MCP page also provides 50 curated integration profiles with logos and starter tool names. Provider-published remote MCP URLs are pre-filled where available; providers without a stable public endpoint remain editable and require an endpoint from the operator. A profile is a configuration shortcut, not a bundled third-party service: you still provide consent and a Secret Manager reference.

```bash
ator mcp add github \
  --url https://api.githubcopilot.com/mcp/ \
  --transport streamable-http \
  --secret-ref github-token
```

Create `github-token` first in the console's **Secret Manager**. AToR encrypts the value in its vault and never returns it to the UI. Connectors and MCP integrations use the named reference, while agent packages must explicitly declare each MCP tool they may call. AToR records tool activity and enforces grants. The legacy `--auth-env` option remains available for existing configurations.

## Manage secrets and cloud connectors from the CLI

The console actions are also available as commands. Set `ATOR_VAULT_PASSWORD` for non-interactive use:

```bash
export ATOR_VAULT_PASSWORD='a-long-workspace-password'
ator secret set openai-main-key 'sk-...'
ator secret list
ator connector add openai-main --provider openai --model gpt-4o-mini --base-url https://api.openai.com/v1 --secret-ref openai-main-key
ator connector list
ator connector health
```

Secret values are encrypted in the workspace vault. `secret list` only returns names.

Browse and configure approved model profiles without opening the console:

```bash
ator marketplace list
ator marketplace configure openai-gpt-4o-mini --secret-ref openai-main-key
ator workflow history
```

## Status, runs, and logs

Use **Runs**, **Services**, and **Agent sessions** in the console, or:

```bash
ator ps
ator logs service-name
ator logs -f service-name
```

`READY`, `BUSY`, `STOPPED`, and `FAILED` describe service lifecycle state. Results include structured output, validation errors, and a redacted execution timeline.

## Safety and troubleshooting

Agents cannot access arbitrary host files or shells. File access requires an explicit mount, and writable mounts are limited by package tools. Treat remote MCP responses and files as untrusted input.

If the console is already running, use its existing browser tab. If a model cannot load, check **Models → Local inference**, confirm the GGUF file was pulled by AToR, and unload any model already marked **READY**.

## Run evidence

Every agent result includes an evidence ledger. It records the tools that succeeded and the mounted files read and written during the run. A writer result is accepted only after a successful `write_file` call and validation of its declared outputs. Treat the result as verified only when the run status is `SUCCEEDED` and its evidence lists the expected files.

## Agent pipelines

Declare ordered stages in the workspace `workflow.yaml`. Keep agent definitions and capabilities in `agent.yaml`:

```yaml
pipeline:
  - agent: task-planner
    task: Create /workspace/tasks/implementation-plan.md.
  - agent: code-writer
    task: Implement the next approved task.
  - agent: tester
    task: Run checks and write /workspace/reports/test-report.md.
  - agent: code-reviewer
    task: Review the implementation and cite evidence.
```

Deploy the services, then run the pipeline:

```bash
ator up -f agent.yaml
ator pipeline run -f workflow.yaml
```

Stages execute against the same workspace. AToR emits a supervisor event stream for each dispatch, completion, failure, and dependency handoff. Output from a successful stage is passed as bounded context to stages that depend on it. The pipeline stops at the first failed stage unless `continueOnError` is enabled.

## Visual workflows

The console Workflows page edits the workspace `workflow.yaml` directly. Drag stages to reorder them, add dependencies in **Needs**, set retries, conditions, parallel groups, and the continue-on-error policy, then choose **Save workflow.yaml**. The same file can be run from the CLI:

```sh
ator pipeline run -f workflow.yaml
```

A workflow uses `apiVersion: ator.dev/v1alpha1`, `kind: Workflow`, and `spec.stages`. Each stage has an `id`, `agent`, and `task`; `needs` creates a dependency graph, so independent branches do not have to be listed as one ordered chain. `retry`, `parallelGroup`, `condition`, and `continueOnError` control execution behavior.

The Workflows page is also the agent-mesh monitor. Expand **Agent mesh monitor** on a run to see structured supervisor events and agent-to-agent handoffs. The same stream is available through the console API at `GET /api/workflow/runs/{id}/events`.

Use **Monitor** in the top-right of the console for live root-service telemetry. It shows workspace agents, services, MCP servers, connectors, accounted tokens, process memory, goroutines, and uptime. CPU and network byte counters are reported as unavailable until an optional host metrics collector is enabled; AToR does not estimate those values.
