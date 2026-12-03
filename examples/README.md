# AToR examples

These examples are intentionally small and are meant to be copied into a project workspace. Run commands from the directory that contains the referenced manifest so relative `build` and `mount` paths resolve predictably.

## Build one agent

From the repository root:

```bash
ator validate agents/pr-reviewer
ator build agents/pr-reviewer
ator inspect pr-reviewer:0.1.0
```

## Run a team of services

The team manifest deploys three read-only specialists against the example workspace:

```bash
cd examples
ator up -f team-agents.yaml
ator ps
ator exec pr-reviewer --task "Review the workspace for security and correctness"
ator logs -f pr-reviewer
```

The service names come from `team-agents.yaml`; the package definitions live in `../agents/`. To stop the group:

```bash
ator stop pr-reviewer
ator stop dev-tester
ator stop document-reviewer
```

## Run the workflow

With the team deployed, run the dependency graph. `test` and `docs` can proceed after `review`; `handoff` waits for all three:

```bash
ator pipeline run -f workflow.yaml
ator workflow history
```

The same `workflow.yaml` can be opened in the console's **Workflows** page, edited with the visual builder, saved, and run from the UI.

## Try the deterministic document reader

This example does not require a downloaded model. It uses AToR's fixture model and a read-only mount:

```bash
cd ..
ator build agents/doc-analyzer
ator run doc-analyzer:0.1.0 \
  --model fixture/document-reader \
  --mount "$PWD/examples/documents:/input:ro" \
  --allow-tool list_files,read_file \
  --task "Read the report and return the files you inspected"
```

## Try the MCP exporter

`github-repos-service.yaml` shows how a service can write only to `/exports`. Configure the GitHub MCP server and its secret first, then start the service:

```bash
ator up -f examples/github-repos-service.yaml
ator exec github-repos --task "Export public repositories matching the requested query"
```

Remote MCP output is untrusted input. Keep tool grants narrow and review generated files before using them.
