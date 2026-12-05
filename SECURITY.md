# Security policy

AToR is an early-stage local-first runtime. It handles agent permissions, workspace mounts, model connectors, MCP tools, encrypted secrets, and runtime history, so security reports are welcome.

## Reporting a vulnerability

Please report suspected vulnerabilities privately through [GitHub Security Advisories](https://github.com/Vijaydaswani/AToR/security/advisories/new). Do not open a public issue for an unpatched vulnerability.

Include:

- the affected version or commit;
- a concise description of the impact;
- reproducible steps or a minimal proof of concept;
- any required configuration, model, connector, or platform details.

Please do not include real API keys, passwords, private workspace files, or other sensitive data. If a private advisory cannot be opened, contact the repository maintainers through the GitHub organization account before disclosing details publicly.

## Scope

Reports involving permission bypasses, unsafe filesystem or network access, secret exposure, connector credential handling, MCP isolation, package verification, or console request validation are especially important. General bugs and feature requests belong in regular GitHub issues.
