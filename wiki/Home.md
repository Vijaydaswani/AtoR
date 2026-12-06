# AToR — Agent-to-Runtime

AToR is a local-first runtime for packaging, running, and observing AI agents. Define an agent once, choose a local or connected model, grant only the tools and mounts it needs, then run it from the CLI or the web console.

## What you can do

- Build versioned OCI agent artifacts from declarative YAML.
- Run multiple agents as isolated services with explicit permissions.
- Use a manually loaded local model or a health-checked cloud connector.
- Compose agents into dependency-aware workflows with parallel stages.
- Connect approved MCP tools through encrypted Secret Manager references.
- Inspect runs, logs, workflow history, token usage, and runtime health.

## Install

```bash
python -m pip install ator
ator --version
ator
```

The console opens at `http://127.0.0.1:8787`.

## Start here

1. Follow [[Getting Started]].
2. Define an agent with [[Agent Definitions]].
3. Load a local model or configure a connector using [[Models and Connectors]].
4. Run the service and inspect it with [[Services and Runs]].

The source repository and product documentation are available at [github.com/Vijaydaswani/AtoR](https://github.com/Vijaydaswani/AtoR) and [ator.buildnautomate.com](https://ator.buildnautomate.com/).
