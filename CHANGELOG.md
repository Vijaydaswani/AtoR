# Changelog

## 0.1.4 — 6 December 2026

AToR 0.1.4 adds an opt-in developer runtime while keeping the existing explicit-permission model.

### Added

- Developer agent mode for complete project work across languages.
- Mediated `exec_command` tool for dependency installation, tests, builds, and other workspace commands.
- Installation-wide policy manager exposed through `ator policy` and the browser console’s **Policy** page.
- Global controls for developer mode, command execution, and network access.
- Policy documentation and a developer-agent example contract.
- Independently scrollable console navigation so every workspace menu item remains reachable on short screens.

### Changed

- `write_file` now supports UTF-8 source, configuration, documentation, and data files up to 1 MiB instead of limiting writes to a small extension allowlist.
- README, source documentation, static website, CLI reference, and release page now describe developer agents, global policy, connected models, workflows, and Secret Manager usage.
- PyPI launcher and CLI version metadata are aligned at `0.1.4`.

### Safety

- Developer mode and command execution remain disabled by default.
- Commands execute without a shell and stay inside explicitly granted mounts.
- Network access requires both a package request and the global network policy switch.

### Verification

- Rebuilt the CLI with Go 1.26.
- `node --check web/app.js` passes.
- `git diff --check` passes.
- Full Go tests should run in CI with the Go version declared by `go.mod`.
