# Getting Started

## Create a workspace

```bash
mkdir weather-agents && cd weather-agents
ator workspace init
```

Create `agent.yaml` and build it:

```bash
ator validate -f agent.yaml
ator build -f agent.yaml
ator up -f agent.yaml
ator ps
```

Run an agent with a task and follow its logs:

```bash
ator exec reviewer --task "Review the current project and write findings to /workspace/reports/review.md"
ator logs -f reviewer
```

Open `ator` without a subcommand to launch the local console. The console mirrors services, runs, models, workflows, connectors, MCP, and Secret Manager state.
