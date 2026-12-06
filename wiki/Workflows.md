# Workflows

Keep agent definitions in `agent.yaml` and orchestration in a separate `workflow.yaml`:

```yaml
apiVersion: ator.dev/v1alpha1
kind: Workflow
metadata:
  name: delivery
spec:
  stages:
    - id: plan
      agent: task-planner
    - id: implement
      agent: code-writer
      needs: [plan]
    - id: test
      agent: tester
      needs: [implement]
```

Run and inspect it:

```bash
ator pipeline run -f workflow.yaml
ator workflow history
```

Dependencies control order; stages sharing a parallel group can run concurrently.
