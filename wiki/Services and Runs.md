# Services and Runs

Deploy every agent in a full `agent.yaml`:

```bash
ator up -f agent.yaml
ator ps
ator start reviewer
ator exec reviewer --task "Inspect the implementation"
ator logs -f reviewer
ator stop reviewer
```

Each run records status, model, timing, tool calls, output validation, and failure details. The UI's Runs and Agent Sessions views provide the same information with live logs.
