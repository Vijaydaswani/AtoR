# Security

AToR is local-first and explicit by design:

- Filesystem mounts, write access, tools, network, timeouts, and token budgets are granted per agent.
- Connector and MCP credentials live in the encrypted Secret Manager, not in YAML.
- The console binds to loopback by default.
- Remote model and MCP responses are untrusted input; validate outputs before using them.
- Keep `agent.yaml`, workflow files, and secrets under version-control and access controls appropriate to your environment.

Report vulnerabilities privately using the repository's `SECURITY.md` policy.
