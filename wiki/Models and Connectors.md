# Models and Connectors

AToR supports one manually loaded local model at a time and health-checked connected providers.

```bash
ator model list
ator model load qwen2.5-3b-instruct-q4_k_m.gguf
ator connector list
ator connector health
```

Agents can select either:

```yaml
model: native
# or
model: connector/openai-main
```

Configure providers from Marketplace or Connectors in the console. Credentials are selected by reference and never stored in an agent definition.
