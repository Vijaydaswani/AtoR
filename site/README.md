# AToR site

The standalone AToR product site and documentation. It is separate from the Go runtime console in `web/`.

## Run locally

Node.js 20 or newer is required. The site has no npm dependencies.

```sh
npm run build
npm run check
npm run dev
```

Open `http://127.0.0.1:4321`. Set `PORT` to use another port.

## Structure

- `src/pages.mjs` — product pages, examples, roadmap, release notes, and about page.
- `src/docs.mjs` — complete documentation content and navigation.
- `src/components.mjs` — shared layout, installation widget, code blocks, and feature cards.
- `src/assets/` — AToR logos, favicon, mascot, and console screenshots.
- `src/examples/` — starter agent packages and schemas.
- `dist/` — generated static site.

The documentation covers the current `ator==0.1.4` release: workspaces, Agentfiles, intent contracts, developer agents, global policy controls, local and connected models, Secret Manager, MCP, services, workflows, agent-to-agent handoffs, monitoring, CLI commands, and troubleshooting. The site is static and never connects to a local runtime.

## Verification and deployment

`npm run check` validates generated links, asset references, anchors, metadata, search records, browser script syntax, and starter ZIPs. Serve `dist/` on a static host with directory indexes and `404.html`.
