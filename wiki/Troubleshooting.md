# Troubleshooting

**No model available** — load a local model in Models, or configure and health-check a connector before starting a run.

**Runtime already running** — use `ator service status`; restart the background root service with `ator service restart`.

**Path is outside granted mounts** — add the path as a mount in the agent definition and redeploy.

**Output truncated or schema-invalid** — reduce task scope/token budget, use a stronger model, and require the declared output format in the agent intent.

**Service exists with a different configuration** — stop/remove the old service, then run `ator up -f agent.yaml` again.
