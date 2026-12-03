# AToR by buildNautomate — website

A standalone product and documentation website in its own folder. It reuses the existing AToR logo, mascot, and favicon. It is separate from the Go runtime's embedded `web/` console.

## Run locally

Use Node.js 20 or newer. The site has no npm dependencies.

```sh
npm run build
npm run check
npm run dev
```

Open http://127.0.0.1:4321. Set `PORT` to use a different port. Re-run the build after editing source files, then reload the page.

## Structure

- `src/pages.mjs`: product, examples, roadmap, release notes, about, privacy, and documentation landing pages.
- `src/docs.mjs`: the documentation content and navigation order.
- `src/components.mjs`: shared layout, installation selector, and code blocks.
- `src/app.js`: search, copy, theme, tabs, mobile menus, and table-of-contents behavior.
- `src/styles.css`: responsive styling, themes, focus states, and print styles.
- `src/assets/`: existing brand assets and local fonts.
- `src/examples/`: source snapshot of the starter packages and manifest schema.
- `src/config.mjs`: site origin, displayed version, and package-channel release status.
- `scripts/`: dependency-free static build, preview server, and link/content validation.
- `dist/`: deployable static output, including search index, sitemap, and starter ZIP downloads.
- `.openai/hosting.json`: registered Sites identity and static hosting configuration.

## Content and release status

Documentation is based on the local AToR source and supplied documentation, reconciled against CLI commands and manifest schema. The current runtime is `0.1.0-dev`, a local development preview. This site does not claim production readiness, an assigned open-source license, a public repository, or published package-manager installers.

pip and npm are planned distribution channels. Their installer tabs intentionally show placeholders, not an unverified third-party package name. Before promoting them to available, confirm ownership and publication, test platform installs, and update the installation component, browser snippets, release notes, roadmap, and package status configuration together.

The hero terminal is labeled as an illustrative workflow. It is not a connection to the user's local runtime. Search is local, theme preference uses browser local storage, and there is no site analytics or form backend.

## Verification

`npm run check` validates every generated internal link, asset reference, fragment target, unique page ID, main heading, metadata, search record, browser script syntax, and ZIP envelope. Starter archives should also be extracted and validated with `ator validate` when the runtime binary is available. Browser QA covers navigation, search, tab behavior, clipboard, themes, and responsive layouts.

## Deployment

Serve `dist/` on a static host supporting directory index pages and a custom `404.html`. Update the canonical origin in `src/config.mjs` for a new hostname, then rebuild. Sites publication uses the project ID in `.openai/hosting.json`; reuse it rather than registering another site.

The visual organization takes cues from the installation, guide, and reference structure of Terraform, Argo CD, and Docker documentation. Product language, layout, examples, and assets are specific to AToR.
