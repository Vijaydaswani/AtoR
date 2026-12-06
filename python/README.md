# AToR — Agent-to-Runtime

[![Website](https://img.shields.io/badge/website-ator.buildnautomate.com-16c79a)](https://ator.buildnautomate.com/)
[![Documentation](https://img.shields.io/badge/docs-AToR-0b7285)](https://ator.buildnautomate.com/docs/)
[![License](https://img.shields.io/github/license/Vijaydaswani/AToR)](https://github.com/Vijaydaswani/AToR/blob/main/LICENSE)

The `ator` PyPI package is the cross-platform command-line launcher for **AToR (Agent-to-Runtime)**. It installs a small Python entry point, detects the current operating system and CPU architecture, and downloads the matching signed release archive from GitHub Releases on first use.

AToR lets you define agents in YAML, package their prompts and permissions, run local or connected models, compose agent services and workflows, and inspect the runtime through the CLI or local browser console.

## Install

```bash
python -m pip install ator
ator --version
```

The launcher supports Python 3.9+ on:

- macOS: Intel and Apple Silicon
- Linux: amd64 and arm64
- Windows: amd64

The native runtime is cached under `~/.ator/bin` by default. Set `ATOR_HOME` to choose another cache location.

## Start the console

```bash
ator
```

The root AToR service runs in the background and serves the local console at [http://127.0.0.1:8787](http://127.0.0.1:8787). Install the service once when you want it to start automatically with your operating system:

```bash
ator service install
ator service status
```

## Run an agent project

From a project containing `agent.yaml`:

```bash
ator validate agent.yaml
ator build -f agent.yaml
ator up -f agent.yaml
ator ps
ator logs -f <service>
```

Use `ator --help` for the complete command list. The full product documentation is available at [ator.buildnautomate.com/docs](https://ator.buildnautomate.com/docs/).

## Release downloads and mirrors

The launcher downloads the archive matching the installed package version. To use an internal mirror, set `ATOR_RELEASE_BASE_URL` to the directory containing the release archives:

```bash
ATOR_RELEASE_BASE_URL=https://releases.example.com/ator ator --version
```

The launcher validates archive paths before extraction and never stores credentials in the package. Model-provider and MCP credentials belong in AToR Secret Manager, not in `agent.yaml`.

## Source and support

- Source repository: [github.com/Vijaydaswani/AToR](https://github.com/Vijaydaswani/AToR)
- Documentation: [ator.buildnautomate.com](https://ator.buildnautomate.com/)
- Security reports: [SECURITY.md](https://github.com/Vijaydaswani/AToR/blob/main/SECURITY.md)

AToR is an early development preview. See the documentation and release notes for current capabilities and platform boundaries.
