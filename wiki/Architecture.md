# Architecture

AToR has four cooperating layers:

1. **CLI and console** — one control surface for local development and operations.
2. **Root service** — background lifecycle manager, policy boundary, vault, and runtime API.
3. **Agent services** — isolated OCI-packaged agents with explicit tools, mounts, budgets, and model selection.
4. **Inference and integrations** — a manually loaded local backend, cloud connectors, and MCP servers.

The root service owns model sessions, validates outputs, records run history, and streams logs to the console.
