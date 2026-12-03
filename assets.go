package ator

import "embed"

//go:embed agents/doc-analyzer agents/assistant agents/github-repo-exporter
var Templates embed.FS

//go:embed schemas/agent-v1alpha1.schema.json
var ManifestSchema []byte

//go:embed web
var Console embed.FS

//go:embed docs/how-to-use.md
var UsageGuide string
