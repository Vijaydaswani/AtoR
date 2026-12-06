# Agent Definitions

An agent file describes identity, intent, model selection, tools, mounts, and output expectations. Intent makes the agent's job explicit and is also used to prefill UI runs.

```yaml
apiVersion: ator.dev/v1alpha1
kind: Agent
metadata:
  name: reviewer
  version: 0.1.0
spec:
  mode: declarative
  instructions: prompts/reviewer.md
  intent:
    role: Code reviewer
    purpose: Find correctness, security, and test gaps.
    inputs: [/workspace project files]
    outputs: [/workspace/reports/review.md]
    completion: Every finding cites a file actually read during this run.
  model: native
  tools: [list_files, read_file, write_file]
  mounts:
    - host: .
      container: /workspace
      mode: rw
```

Use `model: native` for the loaded local model, or `model: connector/<name>` for a connected provider.
