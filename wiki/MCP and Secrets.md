# MCP and Secrets

Unlock the encrypted workspace vault, then store credentials by name:

```bash
export ATOR_VAULT_PASSWORD='use-a-local-secret-manager-in-production'
ator secret set openai-main-key 'sk-...'
ator connector add openai-main --provider openai --model gpt-4o-mini --secret-ref openai-main-key
ator mcp add github --url https://api.githubcopilot.com/mcp/ --transport streamable-http --secret-ref github-token
```

Secret values are resolved only by the root service. They are not written to YAML, logs, connector cards, or agent prompts.
