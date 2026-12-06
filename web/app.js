"use strict";

const icons = {
  chat: '<path d="M21 11a9 9 0 0 1-9 9H4l-3 2 1-6a9 9 0 1 1 19-5Z"/><path d="M7 10h10M7 14h6"/>',
  grid: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>',
  box: '<path d="m12 3 9 5-9 5-9-5 9-5Z"/><path d="M3 8v9l9 5 9-5V8M12 13v9M7.5 5.5l9 5"/>',
  play: '<path d="m9 5 11 7-11 7V5Z"/>',
  cpu: '<rect x="5" y="5" width="14" height="14" rx="3"/><rect x="9" y="9" width="6" height="6" rx="1"/><path d="M9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3M19 9h3m-3 6h3"/>',
  server:
    '<rect x="3" y="3" width="18" height="7" rx="2"/><rect x="3" y="14" width="18" height="7" rx="2"/><path d="M7 6.5h.01M7 17.5h.01M12 6.5h5M12 17.5h5"/>',
  terminal:
    '<path d="m5 7 4 5-4 5m7 0h7"/><rect x="2" y="3" width="20" height="18" rx="3"/>',
  info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v6m0-10h.01"/>',
  monitor:
    '<rect x="3" y="3" width="18" height="13" rx="2"/><path d="M8 21h8m-4-5v5"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  download: '<path d="M12 3v12m-5-5 5 5 5-5M4 16v4h16v-4"/>',
  upload: '<path d="M12 15V3m-5 5 5-5 5 5M4 16v4h16v-4"/>',
  check: '<path d="m5 12 4 4L19 6"/>',
  clock: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  shield:
    '<path d="m12 3 8 3v6c0 5-8 9-8 9s-8-4-8-9V6l8-3Z"/><path d="m8 12 3 3 5-6"/>',
  search: '<circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 5 5"/>',
  activity: '<path d="M2 12h5l3-8 4 16 3-8h5"/>',
  folder: '<path d="M3 6a2 2 0 0 1 2-2h5l2 3h7a2 2 0 0 1 2 2v10H3V6Z"/>',
  close: '<path d="m6 6 12 12M6 18 18 6"/>',
  copy: '<rect x="8" y="8" width="12" height="13" rx="2"/><path d="M16 8V3H3v13h5"/>',
  stop: '<rect x="5" y="5" width="14" height="14" rx="2"/>',
  refresh:
    '<path d="M20 7v5h-5M4 17v-5h5"/><path d="M6 7a7 7 0 0 1 12-2l2 7M4 12l2 7a7 7 0 0 0 12-2"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/>',
  plug: '<path d="M9 7V3m6 4V3M7 7h10v4a5 5 0 0 1-10 0V7Zm5 9v5"/>',
  sliders: '<path d="M4 6h16M4 12h16M4 18h16"/><circle cx="8" cy="6" r="2"/><circle cx="15" cy="12" r="2"/><circle cx="10" cy="18" r="2"/>',
};
const icon = (name) =>
  `<svg viewBox="0 0 24 24" aria-hidden="true">${icons[name] || icons.box}</svg>`;
const marketplaceCatalog = [
  { logo: "Q", tone: "qwen", name: "Qwen2.5 Coder 7B", provider: "native", type: "Local", model: "qwen2.5-coder-7b-instruct-q4_k_m.gguf", description: "Code-focused local model for development and review.", tags: ["Local", "Coding", "Tool calling"] },
  { logo: "Q", tone: "qwen", name: "Qwen2.5 3B Instruct", provider: "native", type: "Local", model: "qwen2.5-3b-instruct-q4_k_m.gguf", description: "Compact instruction model for CPU-friendly chat and agents.", tags: ["Local", "CPU", "Chat"] },
  { logo: "◎", tone: "openai", name: "GPT-4o mini", provider: "openai", type: "Cloud connector", model: "gpt-4o-mini", baseURL: "https://api.openai.com/v1", description: "Fast general-purpose model for everyday agent tasks.", tags: ["Cloud", "Fast", "Tool calling"] },
  { logo: "A", tone: "anthropic", name: "Claude Sonnet", provider: "anthropic", type: "Cloud connector", model: "claude-sonnet", description: "Reasoning and writing model for careful multi-step work.", tags: ["Cloud", "Reasoning", "Long context"] },
  { logo: "✦", tone: "google", name: "Gemini Flash", provider: "gcp-vertex", type: "Cloud connector", model: "gemini-flash", description: "Low-latency model for high-volume assistant workflows.", tags: ["Cloud", "Fast", "Multimodal"] },
  { logo: "L", tone: "meta", name: "Llama 3.1 8B", provider: "custom", type: "Custom endpoint", model: "llama-3.1-8b-instruct", description: "Open model profile for a self-hosted compatible endpoint.", tags: ["Self-hosted", "Open model", "Custom"] },
];
// Curated MCP profiles. These are safe configuration presets, not bundled
// credentials or hosted proxies; the operator still supplies an endpoint and
// Secret Manager reference before a server can connect.
const mcpCatalog = [
  ["github", "GitHub", "GH", "search_repositories"], ["gitlab", "GitLab", "GL", "search_projects"], ["bitbucket", "Bitbucket", "BB", "search_code"], ["jira", "Jira", "J", "search_issues"], ["confluence", "Confluence", "C", "search_pages"], ["linear", "Linear", "L", "list_issues"], ["asana", "Asana", "A", "search_tasks"], ["trello", "Trello", "T", "list_cards"], ["monday", "monday.com", "M", "list_items"], ["clickup", "ClickUp", "CU", "search_tasks"],
  ["slack", "Slack", "S", "search_messages"], ["discord", "Discord", "D", "search_messages"], ["teams", "Microsoft Teams", "MS", "search_messages"], ["gmail", "Gmail", "G", "search_emails"], ["google-calendar", "Google Calendar", "GC", "list_events"], ["google-drive", "Google Drive", "GD", "search_files"], ["google-sheets", "Google Sheets", "GS", "read_sheet"], ["dropbox", "Dropbox", "DB", "search_files"], ["onedrive", "OneDrive", "OD", "search_files"], ["box", "Box", "B", "search_files"],
  ["notion", "Notion", "N", "search_pages"], ["readwise", "Readwise", "RW", "search_highlights"], ["obsidian", "Obsidian", "O", "search_vault"], ["evernote", "Evernote", "E", "search_notes"], ["docusign", "DocuSign", "DS", "search_envelopes"], ["intercom", "Intercom", "I", "search_conversations"], ["zendesk", "Zendesk", "Z", "search_tickets"], ["hubspot", "HubSpot", "H", "search_contacts"], ["salesforce", "Salesforce", "SF", "query_records"], ["pipelines", "Pipedrive", "PD", "search_deals"],
  ["stripe", "Stripe", "ST", "search_customers"], ["shopify", "Shopify", "SH", "search_orders"], ["square", "Square", "SQ", "search_payments"], ["plaid", "Plaid", "P", "search_transactions"], ["quickbooks", "QuickBooks", "QB", "search_invoices"], ["snowflake", "Snowflake", "SN", "run_query"], ["databricks", "Databricks", "DBX", "run_query"], ["postgres", "PostgreSQL", "PG", "run_query"], ["mysql", "MySQL", "MY", "run_query"], ["redis", "Redis", "R", "get_key"],
  ["sentry", "Sentry", "SE", "search_issues"], ["datadog", "Datadog", "DD", "query_metrics"], ["pagerduty", "PagerDuty", "PD", "list_incidents"], ["opsgenie", "Opsgenie", "OG", "list_alerts"], ["grafana", "Grafana", "GF", "query_dashboards"], ["cloudflare", "Cloudflare", "CF", "list_zones"], ["aws", "AWS", "AWS", "describe_resources"], ["azure", "Microsoft Azure", "AZ", "list_resources"], ["gcp", "Google Cloud", "GCP", "list_resources"], ["kubernetes", "Kubernetes", "K8s", "list_resources"],
];
// Provider-published remote MCP endpoints. Integrations without a stable
// public endpoint stay blank so we never pretend an ordinary REST URL is MCP.
const mcpEndpoints = {
  github: "https://api.githubcopilot.com/mcp/",
  gitlab: "https://gitlab.com/api/v4/mcp",
  jira: "https://mcp.atlassian.com/v1/mcp",
  confluence: "https://mcp.atlassian.com/v1/mcp",
  linear: "https://mcp.linear.app/mcp",
  notion: "https://mcp.notion.com/mcp",
  cloudflare: "https://mcp.cloudflare.com/mcp",
};
const mcpProfiles = mcpCatalog.map(([id, name, logo, tool]) => ({ id, name, logo, tool, url: mcpEndpoints[id] || "" }));
const esc = (value) =>
  String(value ?? "").replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );
const $ = (id) => document.getElementById(id);
const app = {
  data: null,
  token: "",
  page: "overview",
  filter: "",
  marketplaceFilter: "",
  detail: null,
  refreshing: false,
  seen: new Map(),
  connected: false,
  workflow: { exists: false, yaml: "", stages: [] },
  workflowRuns: [],
  connectors: [],
  connectorHealth: {},
  connectorHealthAt: 0,
  vault: { unlocked: false, names: [] },
  policy: { developerMode: false, allowCommandExec: false, allowNetwork: false },
  metricsTimer: null,
};
const savedTheme = localStorage.getItem("ator-theme-v2") || "light";
document.documentElement.dataset.theme = savedTheme;
const dialog = $("dialog");
document
  .querySelectorAll("[data-icon]")
  .forEach((el) => (el.innerHTML = icon(el.dataset.icon)));

function toast(message, error = false) {
  const el = document.createElement("div");
  el.className = `toast${error ? " error" : ""}`;
  el.innerHTML =
    icon(error ? "info" : "check") + `<span>${esc(message)}</span>`;
  $("toasts").append(el);
  setTimeout(() => el.remove(), 6500);
}
async function api(path, body, method) {
  const headers = { "X-AToR-Session": app.token };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(path, {
    method: method || (body === undefined ? "GET" : "POST"),
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || `Request failed (${res.status})`);
  return data;
}
function ago(value) {
  const sec = Math.max(0, Math.floor((Date.now() - new Date(value)) / 1000));
  if (sec < 60) return "Just now";
  if (sec < 3600) return `${Math.floor(sec / 60)} min ago`;
  if (sec < 86400) return `${Math.floor(sec / 3600)} hr ago`;
  return new Date(value).toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
  });
}
function bytes(n) {
  if (n < 1024) return `${n} B`;
  if (n < 1048576) return `${(n / 1024).toFixed(1)} KB`;
  if (n < 1073741824) return `${(n / 1048576).toFixed(1)} MB`;
  return `${(n / 1073741824).toFixed(2)} GB`;
}
function short(value, n = 12) {
  return value?.length > n ? value.slice(0, n) + "…" : value || "—";
}
function status(value) {
  const type =
    value === "SUCCEEDED"
      ? "success"
      : ["RUNNING", "READY", "VALIDATING", "CREATED"].includes(value)
        ? "running"
        : value === "FAILED"
          ? "failed"
          : "warning";
  const glyph = value === "RUNNING"
    ? '<img class="status-motion" src="/ator-walking.gif" alt="" aria-hidden="true">'
    : icon(type === "success" ? "check" : type === "running" ? "activity" : type === "failed" ? "close" : "clock");
  return `<span class="badge ${type}">${glyph}${esc(value.toLowerCase().replace("_", " "))}</span>`;
}
function button(label, action, kind = "", extra = "") {
  return `<button class="btn ${kind}" data-action="${action}" ${extra}>${label}</button>`;
}
function empty(title, description, action = "", label = "", glyph = "box") {
  return `<div class="empty"><div class="empty-icon">${icon(glyph)}</div><h3>${title}</h3><p>${description}</p>${action ? button(label, action, "small") : ""}</div>`;
}
function heading(title, subtitle, actions = "", eyebrow = "") {
  return `<section class="page-head"><div>${eyebrow ? `<div class="eyebrow">${eyebrow}</div>` : ""}<h1>${title}</h1><p>${subtitle}</p></div><div class="actions">${actions}</div></section>`;
}
function panel(title, body, action = "") {
  return `<section class="panel"><div class="panel-head"><h2>${title}</h2>${action}</div>${body}</section>`;
}
function models() {
  const map = new Map();
  for (const item of app.data.models) {
    const key = item.repository + "@" + item.revision;
    if (!map.has(key)) map.set(key, { ...item, files: [] });
    const entry = map.get(key);
    for (const file of item.files)
      if (!entry.files.some((f) => f.name === file.name))
        entry.files.push(file);
  }
  return [...map.values()];
}
function agentForRun(run) {
  return app.data.agents.find((a) => a.digest === run.digest);
}
function runRows(runs) {
  return `<div class="table-wrap"><table><thead><tr><th>Agent / run</th><th>Status</th><th>Model</th><th>Started</th><th></th></tr></thead><tbody>${runs.map((r) => `<tr><td><button class="table-button" data-action="run-detail" data-id="${esc(r.id)}">${esc(agentForRun(r)?.manifest.metadata?.name || short(r.id, 10))}</button><div class="secondary mono">${esc(short(r.id, 10))}</div></td><td>${status(r.status)}</td><td><span>${r.model === "fixture/document-reader" ? "Offline fixture" : esc(r.model)}</span></td><td class="muted">${ago(r.startedAt)}</td><td>${button("View", "run-detail", "ghost small", `data-id="${esc(r.id)}"`)}</td></tr>`).join("")}</tbody></table></div>`;
}
function serviceRows(items) {
  return items
    .map(
      (s) =>
        `<article class="agent-card"><div class="agent-card-head"><div class="agent-emblem">${icon("server")}</div>${status(s.status)}</div><h2>${esc(s.name)}</h2><div class="reference mono">${esc(s.reference)}</div><div class="details"><span class="badge">${esc(s.modelId || s.model)}</span><span class="badge">${s.completed} completed</span><span class="badge">${s.failed} failed</span></div><p class="muted">Last task: ${esc(s.lastStatus || "none")} · ${s.lastRunId ? esc(short(s.lastRunId, 12)) : "no run yet"}</p>${s.model === "native" && app.data.inference.status !== "READY" && (app.connectors || []).length ? `<p class="job-error">This service uses the local model. Choose a connected model below, or load the local model.</p>` : ""}<div class="card-actions">${["READY", "BUSY", "QUEUED"].includes(s.status) ? button(icon("stop") + " Stop", "service-stop", "small danger", `data-name="${esc(s.name)}"`) : button(icon("play") + " Start", "service-start", "small", `data-name="${esc(s.name)}"`)}${button(icon("sliders") + " Configure model", "service-model", "small", `data-name="${esc(s.name)}"`)}${button(icon("terminal") + " Logs", "service-logs", "small", `data-name="${esc(s.name)}"`)}</div></article>`,
    )
    .join("");
}
function showServiceModel(name) {
  const service = (app.data.services || []).find(s => s.name === name);
  if (!service) return;
  const connectors = app.connectors || [];
  const options = `<option value="native" ${service.model === "native" ? "selected" : ""}>Loaded local model</option>` + connectors.map(c => `<option value="connector/${esc(c.name)}" ${service.model === `connector/${c.name}` ? "selected" : ""}>Connected · ${esc(c.name)} · ${esc(c.model)}</option>`).join("");
  modal("Configure service model", "Choose the inference provider for this service. Stop the service before changing it.", `<input type="hidden" name="name" value="${esc(name)}"><div class="field"><label class="field-label" for="f-model">Model provider</label><select id="f-model" name="model">${options}</select><small class="muted">Connected models use their stored Secret Manager credential.</small></div>`, "Save model", "service-model");
}
function servicesPage() {
  const items = app.data.services || [];
  const body = items.length
    ? `<div class="agent-grid">${serviceRows(items)}</div>`
    : empty(
        "No services deployed",
        "Define named agents in agent.yaml, then run ator up. Each service shares the loaded model and keeps its own status and logs.",
        "service-help",
        "See the workflow",
        "server",
      );
  return (
    heading(
      "Agent services",
      "Run several specialized agents side by side, with Docker-like status and logs.",
      button(icon("info") + " How it works", "service-help"),
    ) +
    body +
    panel(
      "Service workflow",
      `<pre class="terminal"><span class="terminal-label">TERMINAL</span>ator up -f agent.yaml\nator ps\nator logs -f writer</pre><p class="muted">Use <code>model: native</code> for a loaded local GGUF model, or <code>model: connector/openai-main</code> for a configured cloud connector. Services are pinned to the agent package digest. A runtime restart marks active work interrupted; it is never replayed automatically.</p>`,
    )
  );
}
function jobRows(jobs) {
  return jobs
    .map(
      (j) =>
        `<div class="job-row">${icon(j.kind === "run" ? "play" : j.kind === "model-pull" ? "download" : "box")}<div class="job-text"><strong>${esc(j.kind === "model-pull" ? "Download model" : j.kind === "run" ? "Agent run" : j.kind.charAt(0).toUpperCase() + j.kind.slice(1))} <span class="muted">· ${esc(j.label)}</span></strong><small class="${j.error ? "job-error" : ""}">${j.error ? esc(j.error) : ago(j.createdAt)}</small></div>${status(j.status)}${j.status === "RUNNING" ? button("Cancel", "cancel-job", "ghost small", `data-id="${j.id}"`) : j.runId ? button("View", "run-detail", "ghost small", `data-id="${esc(j.runId)}"`) : ""}</div>`,
    )
    .join("");
}

function overview() {
  const d = app.data;
  const running = d.runs.filter((r) =>
    ["RUNNING", "READY", "CREATED", "VALIDATING"].includes(r.status),
  ).length;
  const completed = d.runs.filter((r) => r.status === "SUCCEEDED").length;
  const modelCount = models().length;
  return (
    heading(
      "Workspace overview",
      "Build, inspect, and run agents from one local workspace.",
      button(icon("plus") + " Build agent", "build") +
        button(icon("play") + " Run an agent", "run", "primary"),
    ) +
    `<section class="stats" aria-label="Workspace statistics">${[
      ["Agents", d.agents.length, "Packages in your local cache", "box"],
      ["Active runs", running, "Across the latest 100 runs", "activity"],
      ["Completed runs", completed, "Successful in the latest 100", "check"],
      ["Model snapshots", modelCount, "Verified Hugging Face downloads", "cpu"],
    ]
      .map(
        ([label, count, desc, glyph]) =>
          `<div class="stat"><div class="stat-head">${label}${icon(glyph)}</div><div class="stat-value">${count}</div><div class="stat-bottom">${desc}</div></div>`,
      )
      .join("")}</section>` +
    `<div class="content-grid"><div>${panel("Recent runs", d.runs.length ? runRows(d.runs.slice(0, 5)) : empty("Your first run starts here", "Choose an agent, grant its tools, and follow execution from start to finish.", "run", "Run an agent", "play"), '<a class="text-link" href="#runs">View all runs</a>')}
<div class="section-title"><h2>Agent library</h2><a class="text-link" href="#agents">View library</a></div><section class="panel">${
      d.agents.length
        ? d.agents
            .slice(0, 3)
            .map(
              (a) =>
                `<div class="agent-mini"><div class="agent-emblem">${icon("box")}</div><div class="agent-mini-content"><strong>${esc(a.manifest.metadata?.name || a.reference)}</strong><small>${esc(a.manifest.metadata?.version || "Invalid package")} <span>·</span> ${a.manifest.spec?.tools?.length || 0} tools <span>·</span> Local package</small></div>${button("Run", "run", "small", `data-ref="${esc(a.reference)}" ${a.error ? "disabled" : ""}`)}</div>`,
            )
            .join("")
        : empty(
            "A home for your agents",
            "Build a package from a local Agentfile directory, or pull one from your registry.",
            "build",
            "Build your first agent",
          )
    }</section>
${d.jobs.length ? panel("Workspace activity", jobRows(d.jobs.slice(0, 4)), `<span class="pill">THIS SESSION</span>`) : ""}</div>
<aside><section class="runtime-card"><div class="runtime-icon"><span>${icon("terminal")}</span><span class="badge success">Local engine</span></div><h2>From package to execution.</h2><p>Start with the document reader to explore AToR’s tools, permissions, and run history.</p>${button(icon("box") + " Build the starter agent", "build")}<small>Runs locally with an explicit test fixture</small></section>
<section class="panel capabilities"><h2>Runtime capabilities</h2><div class="capability">${icon("shield")}<span>Tool permissions</span><small>Enforced</small></div><div class="capability">${icon("clock")}<span>Execution budgets</span><small>Enforced</small></div><div class="capability">${icon("server")}<span>AToR registry</span><small>${d.registry.running ? "Running" : "Stopped"}</small></div><div class="capability">${icon("cpu")}<span>Local inference</span><small>${esc(d.inference.status.toLowerCase())}</small></div></section></aside></div>`
  );
}
function agentsPage() {
  const items = app.data.agents.filter((a) =>
    (a.reference + " " + a.manifest.metadata?.name)
      .toLowerCase()
      .includes(app.filter.toLowerCase()),
  );
  return (
    heading(
      "Agent library",
      "Versioned packages, ready for your runtime.",
      button(icon("download") + " Pull agent", "pull") +
        button(icon("plus") + " Build agent", "build", "primary"),
    ) +
    `<div class="toolbar"><label class="search">${icon("search")}<input id="filter" type="search" placeholder="Find an agent…" value="${esc(app.filter)}" aria-label="Find an agent"></label><span class="muted">${app.data.agents.length} packages</span></div>` +
    (items.length
      ? `<div class="agent-grid">${items.map((a) => `<article class="agent-card"><div class="agent-card-head"><div class="agent-emblem">${icon("box")}</div><span class="pill">v${esc(a.manifest.metadata?.version || "?")}</span></div><h2>${esc(a.manifest.metadata?.name || "Invalid package")}</h2><div class="reference mono">${esc(a.reference)}</div><div class="details"><span class="badge">${a.manifest.spec?.tools?.length || 0} tools</span><span class="badge">${a.manifest.spec?.limits?.timeoutSeconds || 0}s budget</span><span class="badge">Read-only files</span></div>${a.error ? `<p class="job-error">${esc(a.error)}</p>` : ""}<div class="card-actions">${button("Interact", "agent-session", "small", `data-ref="${esc(a.reference)}"`)}${button("Inspect", "inspect", "small", `data-ref="${esc(a.reference)}"`)}${button(icon("play") + " Run", "run", "primary small", `data-ref="${esc(a.reference)}" ${a.error ? "disabled" : ""}`)}</div></article>`).join("")}</div>`
      : `<section class="panel">${empty(app.filter ? "No matching agents" : "Your agent library is empty", app.filter ? "Try a different name or reference." : "Turn an Agentfile directory into a portable, verified package.", app.filter ? "" : "build", "Build an agent")}</section>`)
  );
}
function runsPage() {
  const items = app.data.runs.filter((r) =>
    (
      r.id +
      " " +
      r.status +
      " " +
      (agentForRun(r)?.manifest.metadata?.name || "")
    )
      .toLowerCase()
      .includes(app.filter.toLowerCase()),
  );
  return (
    heading(
      "Runs",
      "Follow execution, inspect results, and review the audit trail.",
      button(icon("play") + " Run an agent", "run", "primary"),
    ) +
    `<div class="toolbar"><label class="search">${icon("search")}<input id="filter" type="search" placeholder="Filter by agent, ID, or status…" value="${esc(app.filter)}" aria-label="Filter runs"></label><span class="muted">Latest ${app.data.runs.length} runs</span></div>` +
    panel(
      "Execution history",
      items.length
        ? runRows(items)
        : empty(
            "No runs to show",
            "Start an agent to see its execution timeline and result here.",
            "run",
            "Run an agent",
            "activity",
          ),
    ) +
    (app.data.jobs.length
      ? panel("Session operations", jobRows(app.data.jobs))
      : "")
  );
}
function modelsPage() {
  return modelRuntimePage();
}
function registryPage() {
  const r = app.data.registry;
  return (
    heading(
      "Registry",
      "Distribute agent packages through your own AToR registry.",
      button(icon("download") + " Pull agent", "pull") +
        button(icon("upload") + " Push agent", "push", "primary"),
    ) +
    `<div class="two-column">${panel("Local registry", `<div class="panel-body"><div class="status-card"><div class="agent-emblem">${icon("server")}</div><div><h3>AToR development registry</h3><p>${r.running ? "Listening on " + esc(r.address) : "Ready to serve your local packages"}</p></div></div><div class="key-value"><span>Status</span>${r.running ? '<span class="badge success">Running</span>' : '<span class="badge">Stopped</span>'}</div><div class="key-value"><span>Access</span><span>Local machine only</span></div><div class="key-value"><span>Distribution</span><span>OCI-compatible agents</span></div><div class="key-value"><span>Authentication</span><span>Development mode</span></div>${r.error ? `<p class="job-error">${esc(r.error)}</p>` : ""}<div class="section-title">${r.running ? button(icon("stop") + " Stop registry", "registry-stop", "danger") : button(icon("play") + " Start registry", "registry-start", "primary")}</div></div>`)}${panel("Publish a package", `<div class="panel-body"><p class="muted">Build your agent with a registry reference, then push the same reference.</p><pre class="terminal"><span class="terminal-label">EXAMPLE REFERENCE</span>${esc(r.address || "127.0.0.1:5000")}/team/doc-analyzer:0.1.0</pre><div class="stack">${button(icon("box") + " Build a registry-tagged agent", "build-registry")}${button(icon("upload") + " Push a cached reference", "push")}</div></div>`)}</div><div class="notice warning section-title">${icon("info")}<p>This registry is for local development. Production authentication, signing, and model-sized uploads are upcoming.</p></div>`
  );
}
function mcpPage() {
  const servers = app.data.mcp || [];
  const body = servers.length
    ? servers.map((s) => `<div class="status-card"><div class="agent-emblem">${icon("plug")}</div><div><h3>${esc(s.name)}</h3><p>${esc(s.url)}</p><small>${esc(s.transport || "streamable-http")} · secret: ${esc(s.secretRef || "not configured")}</small><div class="chips">${(s.allowedTools || []).map((t) => `<span class="badge">${esc(t)}</span>`).join(" ")}</div></div></div>`).join("")
    : '<p class="muted">No MCP servers configured.</p>';
  const query = (app.mcpFilter || "").toLowerCase();
  const profiles = mcpProfiles.filter((m) => !query || `${m.name} ${m.id} ${m.tool}`.toLowerCase().includes(query));
  const catalog = profiles.map((m) => `<article class="catalog-card mcp-catalog-card"><div class="catalog-card-head"><div class="catalog-logo mcp-logo">${esc(m.logo)}</div><span class="badge">MCP profile</span></div><h2>${esc(m.name)}</h2><p>Configure an MCP endpoint and select a Secret Manager reference for ${esc(m.name)}.</p><div class="chips"><span class="badge">${esc(m.tool)}</span><span class="badge">${m.url ? "Endpoint ready" : "Endpoint required"}</span></div><div class="catalog-card-foot"><span class="muted">${m.url ? "URL pre-filled" : "Credential required"}</span>${button(icon("plus") + " Configure", "mcp-catalog-configure", "small primary", `data-mcp-id="${esc(m.id)}"`)}</div></article>`).join("");
  return heading("MCP integrations", "Connect approved remote tools to your agent services.", button(icon("plus") + " Configure MCP server", "mcp-add", "primary")) + `<div class="two-column">${panel("Configured servers", `<div class="panel-body">${body}</div>`)}${panel("CLI workflow", '<div class="panel-body"><p class="muted">Store the token in Secret Manager, then reference it from the MCP server:</p><pre class="terminal">ator mcp add github \\\n  --url https://api.githubcopilot.com/mcp/ \\\n  --secret-ref github-token \\\n  --allow-tools search_repositories</pre><p class="muted">Agent manifests request named tools; the server allowlist and runtime policy must both permit each call.</p></div>')}</div><section class="connector-catalog mcp-catalog"><div class="section-title"><div><h2>MCP catalog</h2><p class="muted">50 configuration profiles with logos and starter tool names. Profiles never contain credentials or silently connect to a provider.</p></div><span class="muted">${profiles.length} profiles</span></div><div class="catalog-toolbar"><div class="search">${icon("search")}<input id="mcp-filter" placeholder="Search integrations…" value="${esc(app.mcpFilter || "")}"></div></div><div class="catalog-grid">${catalog || '<p class="muted">No integrations match your search.</p>'}</div></section>`;
}
function connectorsPage() {
  const items=app.connectors||[];
  const health = app.connectorHealth || {};
  const healthBadge = (name) => { const h = health[name]; return h?.healthy ? '<span class="badge success">Connected</span>' : h?.status === "error" ? '<span class="badge failed">Health check failed</span>' : '<span class="badge warning">Not checked</span>'; };
  return heading("Service connectors","Connect approved cloud models using named credentials from Secret Manager.",button(icon("plus")+" Add connector","connector-add","primary")+button(icon("activity")+" Check health","connector-health")+button(icon("shield")+" Open Secret Manager","navigate-secrets"))+panel("Configured providers",items.length?items.map(c=>`<div class="status-card"><div class="agent-emblem">${icon("plug")}</div><div><h3>${esc(c.name)} ${healthBadge(c.name)}</h3><p>${esc(c.provider)} · ${esc(c.model)}</p><small class="muted">Secret reference: ${esc(c.secretRef)} · ${c.enabled?'Enabled':'Disabled'}${health[c.name]?.latencyMs ? ` · ${health[c.name].latencyMs} ms` : ""}</small>${health[c.name]?.error ? `<small class="job-error">${esc(health[c.name].error)}</small>` : ""}</div>${button("Remove","connector-remove","danger small",`data-name="${esc(c.name)}"`)}</div>`).join(""):'<div class="panel-body"><p class="muted">No connectors configured. Add one for OpenAI, Anthropic, Azure OpenAI, Google Vertex, AWS Bedrock, or a custom endpoint.</p></div>')+marketplaceSection()+panel("Credential policy",`<div class="panel-body"><p class="muted">Connectors resolve credentials only through named references in the encrypted Secret Manager. Secret values never live in connector configuration.</p></div>`);
}
function showMcpForm(preset = {}) {
  modal("Configure MCP server", "Use a named credential from Secret Manager; the secret value never enters this form.", field("Server name", "name", preset.name || "github", "github") + field("Remote MCP endpoint", "url", preset.url || "", "https://...") + (preset.url ? '<p class="field-hint">A provider MCP endpoint was pre-filled. Verify it against the provider documentation before saving.</p>' : '<p class="field-hint">This provider has no stable public MCP endpoint in the catalog yet. Paste the endpoint supplied by your provider.</p>') + field("Secret reference (optional)", "secretRef", preset.secretRef || `${preset.id || "mcp"}-token`, "Name from Secret Manager") + field("Allowed tools", "allowedTools", preset.tool || "search", "search, list"), "Save MCP server", "mcp-add");
}
function showConnectorForm(preset = {}) {
  modal("Add service connector", "Choose a stored secret reference; the credential value never enters this form.", field("Name", "name", preset.name || `${preset.provider || "model"}-main`, "connector name") + `<div class="field"><label class="field-label" for="f-provider">Provider</label><select id="f-provider" name="provider"><option ${preset.provider === "openai" ? "selected" : ""}>openai</option><option ${preset.provider === "anthropic" ? "selected" : ""}>anthropic</option><option ${preset.provider === "azure-openai" ? "selected" : ""}>azure-openai</option><option ${preset.provider === "gcp-vertex" ? "selected" : ""}>gcp-vertex</option><option ${preset.provider === "aws-bedrock" ? "selected" : ""}>aws-bedrock</option><option ${preset.provider === "custom" ? "selected" : ""}>custom</option></select></div>` + field("Model", "model", preset.model || "gpt-4o-mini", "model id") + field("Base URL (optional)", "baseURL", preset.baseURL || "https://api.openai.com/v1", "https://...") + field("Stored secret reference", "secretRef", preset.secretRef || `${preset.provider || "model"}-key`, "secret name"), "Save connector", "connector");
}
function marketplaceSection() {
  const query = (app.marketplaceFilter || "").toLowerCase();
  const items = marketplaceCatalog.filter(m => !query || [m.name, m.provider, m.type, m.description, ...m.tags].join(" ").toLowerCase().includes(query));
  const cards = items.length ? items.map(m => `<article class="catalog-card"><div class="catalog-card-head"><div class="catalog-logo ${esc(m.tone)}">${esc(m.logo)}</div><span class="badge">${esc(m.type)}</span></div><h2>${esc(m.name)}</h2><p>${esc(m.description)}</p><div class="chips">${m.tags.map(t => `<span class="badge">${esc(t)}</span>`).join(" ")}</div><div class="catalog-card-foot">${m.provider === "native" ? `<span class="muted">${app.data?.inference?.status === "READY" ? "Local engine ready" : "Load from Models"}</span>` : `<span class="muted">${esc(m.provider)}</span>${button(icon("plus") + " Configure", "marketplace-configure", "small primary", `data-provider="${esc(m.provider)}" data-model="${esc(m.model)}" data-base-url="${esc(m.baseURL || "")}"`)}`}</div></article>`).join("") : '<p class="muted">No models match your search.</p>';
  return `<section class="connector-catalog"><div class="section-title"><div><h2>Service/Model Connectors</h2><p class="muted">Browse approved local and cloud model profiles, then configure them for this workspace.</p></div><span class="muted">${items.length} model profiles</span></div><div class="catalog-toolbar"><div class="search">${icon("search")}<input id="marketplace-filter" placeholder="Search models and providers…" value="${esc(app.marketplaceFilter || "")}"></div></div><div class="catalog-grid">${cards}</div><div class="notice section-title">${icon("info")}<p>Marketplace profiles provide safe defaults. Credentials stay in Secret Manager, and model traffic only starts after you configure and health-check a connector.</p></div></section>`;
}
function marketplacePage() { return connectorsPage(); }
function secretsPage() {
  const vault = app.vault || { unlocked: false, names: [] };
  const names = vault.names || [];
  const body = names.length
    ? names.map(name => `<div class="status-card"><div class="agent-emblem">${icon("shield")}</div><div><h3>${esc(name)}</h3><p class="muted">Encrypted reference available to connectors and MCP servers.</p></div>${button("Remove", "secret-remove", "danger small", `data-name="${esc(name)}"`)}</div>`).join("")
    : '<div class="panel-body"><p class="muted">No secrets stored yet. Add credentials here, then reference them by name from connectors and MCP integrations.</p></div>';
  const actions = vault.unlocked
    ? button(icon("plus") + " Store secret", "secret-add", "primary") + button(icon("stop") + " Lock vault", "secret-lock", "ghost")
    : button(icon("shield") + " Unlock vault", "secret-unlock", "primary");
  return heading("Secret Manager", "Store credentials once and let approved connectors and MCP integrations use named references.", actions) +
    `<div class="notice ${vault.unlocked ? "success" : "warning"} section-title">${icon(vault.unlocked ? "check" : "shield")}<p><strong>AToR encrypted vault · ${vault.unlocked ? "Unlocked" : "Locked"}</strong><br><span class="muted">Secret values are never displayed or returned to the browser. The root service keeps decrypted values only while the vault is unlocked.</span></p></div>` +
    panel("Stored secrets", body) +
    `<div class="two-column"><section class="panel"><div class="panel-head"><h2>How references work</h2></div><div class="panel-body"><p class="muted">Create a secret such as <code>openai-production</code>. When configuring a connector or MCP server, select or enter that reference. Agents receive the credential only through the approved runtime integration.</p></div></section><section class="panel"><div class="panel-head"><h2>Workspace scope</h2></div><div class="panel-body"><p class="muted">This vault belongs to the current AToR root service and can be used by every workspace component connected to it.</p></div></section></div>`;
}
function policyPage() {
  const p = app.policy || {};
  const toggle = (key, title, text, danger = false) => `<label class="policy-toggle ${danger ? "policy-danger" : ""}"><input type="checkbox" data-policy-field="${key}" ${p[key] ? "checked" : ""}><span><strong>${title}</strong><small>${text}</small></span></label>`;
  return heading("Global policy", "Control what developer agents may do across this AToR installation.", button(icon("check") + " Save policy", "policy-save", "primary")) +
    panel("Developer capabilities", `<div class="panel-body"><div class="notice warning section-title">${icon("shield")}<p>These controls apply globally. Agent files still need to request the matching mode, tools, mounts, and network permissions.</p></div><div class="policy-list">${toggle("developerMode", "Enable developer mode", "Allow agent packages with mode: developer to run.")}${toggle("allowCommandExec", "Allow command execution", "Permit exec_command for developer agents. Commands run without a shell inside granted mounts.", true)}${toggle("allowNetwork", "Allow network access", "Permit developer agents that explicitly request permissions.network: allow to reach the network.", true)}</div><p class="muted">Safe mode remains the default. Turn these off at any time to enforce a stricter global policy.</p></div>`);
}
function workflowYaml(stages) {
  const q = (v) => JSON.stringify(String(v || ""));
  return `apiVersion: ator.dev/v1alpha1\nkind: Workflow\nmetadata:\n  name: workspace-pipeline\nspec:\n  stages:\n${stages.map((s) => `    - id: ${q(s.id || "stage")}\n      agent: ${q(s.agent)}\n      task: ${q(s.task)}${s.needs?.length ? `\n      needs: [${s.needs.map(q).join(", ")}]` : ""}${s.retry ? `\n      retry: ${Number(s.retry)}` : ""}${s.condition ? `\n      condition: ${q(s.condition)}` : ""}${s.parallelGroup ? `\n      parallelGroup: ${q(s.parallelGroup)}` : ""}${s.continueOnError ? "\n      continueOnError: true" : ""}`).join("\n")}`;
}
function workflowEvents(events) {
  if (!events?.length) return '<p class="muted workflow-empty">No supervisor events yet.</p>';
  return `<div class="workflow-events">${events.slice(-20).map(e => `<div class="workflow-event"><span class="workflow-event-dot"></span><div><strong>${esc(e.type.replaceAll('.', ' · '))}</strong><span class="muted">${e.from ? ` · ${esc(e.from)}` : ''}${e.to ? ` → ${esc(e.to)}` : ''}</span><p>${esc(e.message)}</p></div><time class="muted">${ago(e.time)}</time></div>`).join('')}</div>`;
}
function workflowPage() {
  const stages = app.workflow.stages || [];
  const agents = (app.data?.services || []).map(s => s.name).concat((app.data?.agents || []).map(a => a.manifest?.metadata?.name || a.reference)).filter((v,i,a)=>v&&a.indexOf(v)===i);
  const runDisabled = !stages.length || !app.workflow.exists;
  return heading("Workflow builder", "Connect your agents into one repeatable run.", button(icon("plus") + " Add stage", "workflow-add-stage", "primary") + button(icon("download") + " Save workflow", "workflow-save") + button(icon("play") + " Save & run", "workflow-run", "primary", runDisabled ? "disabled" : "")) +
    `<section class="workflow-steps"><div class="workflow-step"><b>1</b><strong>Build</strong><span>Add the agents that should work together.</span></div><div class="workflow-step"><b>2</b><strong>Save</strong><span>Save this design as workflow.yaml.</span></div><div class="workflow-step"><b>3</b><strong>Run</strong><span>AToR starts each agent and follows the flow.</span></div></section>${!stages.length ? `<div class="notice warning workflow-help">${icon("info")}<p>Start with <strong>Add stage</strong>. A simple workflow can have one stage per agent. Advanced dependencies are optional.</p></div>` : !app.workflow.exists ? `<div class="notice warning workflow-help">${icon("info")}<p>Save the workflow once before running it.</p></div>` : ""}` +
    `<div class="workflow-layout"><section class="panel workflow-editor"><div class="panel-head"><h2>Stages and flow</h2><span class="muted">Drag to reorder · dependencies control execution</span></div><div class="workflow-stages" id="workflow-stages">${stages.length ? stages.map((s,i)=>`<article class="workflow-stage" draggable="true" data-stage-index="${i}"><span class="drag-handle">⠿</span><div class="workflow-stage-main"><input data-workflow-field="id" value="${esc(s.id)}" placeholder="stage id"><select data-workflow-field="agent">${agents.map(a=>`<option ${a===s.agent?'selected':''}>${esc(a)}</option>`).join("")}<option ${!agents.includes(s.agent)?'selected':''}>${esc(s.agent)}</option></select><input data-workflow-field="task" value="${esc(s.task)}" placeholder="Task for this agent"><div class="workflow-meta"><input data-workflow-field="needs" value="${esc((s.needs||[]).join(', '))}" placeholder="Needs: stage ids"><input type="number" min="0" max="10" data-workflow-field="retry" value="${Number(s.retry||0)}" title="Retries"><input data-workflow-field="parallelGroup" value="${esc(s.parallelGroup||'')}" placeholder="Parallel group (optional)"><label><input type="checkbox" data-workflow-field="continueOnError" ${s.continueOnError?'checked':''}> continue on error</label></div></div><button class="btn ghost small danger" data-action="workflow-remove" data-stage-index="${i}">Remove</button></article>`).join("") : `<p class="muted workflow-empty">Add a stage to start building your workflow.</p>`}</div></section><section class="panel workflow-yaml"><div class="panel-head"><h2>workflow.yaml</h2><span class="muted">Saved in this workspace</span></div><textarea id="workflow-yaml" spellcheck="false">${esc(app.workflow.yaml || workflowYaml(stages))}</textarea><p class="muted">Edit YAML directly or use the stage cards. Dependencies enable branching; stages sharing a parallel group can run concurrently.</p></section></div><section class="panel workflow-history"><div class="panel-head"><h2>Workflow activity</h2><span class="muted">Live stage status, agent handoffs, and supervisor events</span></div>${app.workflowRuns.length ? app.workflowRuns.map(r=>`<div class="workflow-run"><div class="workflow-run-row"><strong>${esc(r.id)}</strong>${status(r.status)}<span class="muted">${new Date(r.startedAt).toLocaleString()}</span><span class="muted">${r.stages.filter(s=>s.status==='SUCCEEDED').length}/${r.stages.length} stages</span></div><div class="workflow-run-stages">${r.stages.map(s=>`<div class="workflow-live-stage"><span class="workflow-stage-dot ${s.status.toLowerCase()}"></span><strong>${esc(s.id)}</strong><span class="muted">${esc(s.agent)}</span>${status(s.status)}${s.taskId?`<code>${esc(s.taskId.slice(0,10))}…</code>`:''}${s.error?`<small class="job-error">${esc(s.error)}</small>`:''}<button class="btn ghost small" data-action="workflow-logs" data-agent="${esc(s.agent)}">Logs</button></div>`).join('')}</div>${r.error?`<div class="job-error workflow-error">${esc(r.error)}</div>`:''}<details class="workflow-monitor" ${r.status === 'RUNNING' ? 'open' : ''}><summary>Agent mesh monitor · ${r.events?.length || 0} events</summary>${workflowEvents(r.events)}</details></div>`).join('') : '<p class="muted workflow-empty">No workflow runs yet. Save and run a workflow to see live activity here.</p>'}</section>`;
}

function render() {
  if (!app.data) return;
  const focused = document.activeElement;
  const cursor = focused?.id === "filter" ? focused.selectionStart : null;
  const pages = {
    overview,
    agents: agentsPage,
    runs: runsPage,
    models: modelsPage,
    registry: registryPage,
    mcp: mcpPage,
    chat: chatPage,
    sessions: chatPage,
    services: servicesPage,
    guide: guidePage,
    workflows: workflowPage,
    connectors: connectorsPage,
    secrets: secretsPage,
    policy: policyPage,
  };
  if (["chat", "sessions"].includes(app.page)) {
    renderChatPage();
  } else if (
    !(
      app.page === "guide" &&
      document.querySelector('.usage-guide[data-loaded="true"]')
    )
  ) {
    $("main").innerHTML = pages[app.page]();
  }
  $("breadcrumb").textContent =
    app.page.charAt(0).toUpperCase() + app.page.slice(1);
  document.querySelectorAll("[data-nav]").forEach((a) => {
    a.classList.toggle("active", a.dataset.nav === app.page);
    if (a.dataset.nav === app.page) a.setAttribute("aria-current", "page");
    else a.removeAttribute("aria-current");
  });
  $("agent-count").textContent = app.data.agents.length;
  $("run-count").textContent = app.data.runs.length;
  $("service-count").textContent = (app.data.services || []).length;
  const workspacePath = app.data.workspace || "";
  const workspaceName = workspacePath.split(/[\\/]/).filter(Boolean).pop() || "Local workspace";
  if ($("workspace-name")) $("workspace-name").textContent = workspaceName;
  if ($("workspace-path")) $("workspace-path").textContent = "Project workspace";
  $("version").textContent = "v" + app.data.version;
  $("footer-status").textContent = "Local workspace · " + app.data.version;
  if (cursor !== null && $("filter")) {
    $("filter").focus();
    try {
      $("filter").setSelectionRange(cursor, cursor);
    } catch {}
  }
}
function navigate() {
  const page = location.hash.slice(1) || "overview";
  app.page = [
    "overview",
    "agents",
    "runs",
    "models",
    "registry",
    "mcp",
    "chat",
    "sessions",
    "services",
    "guide",
    "workflows",
    "connectors",
    "secrets",
    "policy",
  ].includes(page)
    ? page
    : "overview";
  if (page === "marketplace") app.page = "connectors";
  app.filter = "";
  app.marketplaceFilter = "";
  render();
}
async function refresh() {
  if (app.refreshing) return;
  app.refreshing = true;
  try {
    const data = await api("/api/state");
    data.mcp = await api("/api/mcp");
    try { app.workflow = await api("/api/workflow"); } catch (e) { if (app.connected) toast(e.message, true); }
    try { app.workflowRuns = await api("/api/workflow/runs"); } catch (e) { if (app.connected) toast(e.message, true); }
    try {
      app.connectors = await api("/api/connectors");
      app.vault = await api("/api/secrets");
      app.policy = await api("/api/policy");
      if (!app.connectorHealthAt || Date.now() - app.connectorHealthAt > 15000) {
        app.connectorHealth = await api("/api/connectors/health");
        app.connectorHealthAt = Date.now();
      }
    } catch (e) { if (app.connected) toast(e.message, true); }
    for (const j of data.jobs) {
      if (
        j.kind !== "message" &&
        app.seen.get(j.id) === "RUNNING" &&
        j.status !== "RUNNING"
      )
        toast(
          j.status === "SUCCEEDED"
            ? `${j.kind === "run" ? "Agent run" : "Operation"} completed`
            : j.error || "Operation cancelled",
          j.status === "FAILED",
        );
      app.seen.set(j.id, j.status);
    }
    if (data.cacheError && app.data) data.agents = app.data.agents;
    app.data = data;
    app.connected = true;
    $("connection").classList.remove("offline");
    $("connection").innerHTML =
      '<span class="status-dot"></span>Engine connected';
    if (
      ["chat", "sessions"].includes(app.page) ||
      !["INPUT", "TEXTAREA", "SELECT"].includes(
        document.activeElement?.tagName,
      ) ||
      !$("main").contains(document.activeElement)
    )
      render();
    if (app.detail) await updateRunDetail();
  } catch (err) {
    $("connection").classList.add("offline");
    $("connection").innerHTML = '<span class="status-dot"></span>Disconnected';
    if (app.connected) toast(err.message, true);
    app.connected = false;
    if (!app.data)
      $("main").innerHTML = empty(
        "Cannot connect to AToR",
        esc(err.message),
        "reconnect",
        "Reconnect",
        "server",
      );
  } finally {
    app.refreshing = false;
  }
}
function closeDialog() {
  app.detail = null;
  clearInterval(app.metricsTimer);
  app.metricsTimer = null;
  dialog.close();
}
function modal(title, subtitle, body, submit = "", kind = "") {
  app.detail = null;
  $("dialog-content").innerHTML =
    `${submit ? `<form id="action-form" data-kind="${kind}">` : ""}<div class="dialog-head"><div><h2>${title}</h2><p>${subtitle}</p></div><button class="close" type="button" data-action="close" aria-label="Close dialog">${icon("close")}</button></div><div class="dialog-body">${body}</div><div class="form-error" role="alert" id="form-error"></div><div class="dialog-footer">${button(submit ? "Cancel" : "Close", "close", "ghost", 'type="button"')}${submit ? `<button class="btn primary" type="submit">${submit}</button>` : ""}</div>${submit ? "</form>" : ""}`;
  if (!dialog.open) dialog.showModal();
}
function runtimeMetricsBody(m) {
  const card = (label, value, hint = "") => `<div class="metric-card"><span class="muted">${label}</span><strong>${value}</strong>${hint ? `<small class="muted">${hint}</small>` : ""}</div>`;
  const fmtBytes = (n) => n > 1073741824 ? `${(n / 1073741824).toFixed(1)} GB` : n > 1048576 ? `${(n / 1048576).toFixed(1)} MB` : `${Math.round(n / 1024)} KB`;
  const uptime = m.uptimeSeconds < 3600 ? `${Math.floor(m.uptimeSeconds / 60)}m` : `${Math.floor(m.uptimeSeconds / 3600)}h ${Math.floor(m.uptimeSeconds / 60) % 60}m`;
  return `<div class="metrics-grid">${card("Agents", m.agents.total, `${m.agents.activeRuns} active runs`)}${card("Services", m.services.total, `${m.services.running} running`)}${card("MCP servers", m.mcp.total)}${card("Connectors", m.connectors.total)}${card("Accounted tokens", Number(m.tokens.accounted).toLocaleString(), `${m.agents.completedRuns} completed · ${m.agents.failedRuns} failed`)}${card("Memory", fmtBytes(m.memory.heapBytes), `${m.memory.goroutines} goroutines`)}${card("Uptime", uptime, "root service")}<div class="metric-card metric-unavailable"><span class="muted">CPU / network</span><strong>Unavailable</strong><small class="muted">Add the optional host collector for CPU and byte counters.</small></div></div><p class="metrics-note">Metrics are scoped to this AToR root service and workspace. Token totals reflect completed model calls recorded by the console.</p>`;
}
async function showRuntimeMonitor() {
  clearInterval(app.metricsTimer);
  modal("AToR runtime monitor", "Live workspace telemetry from the root service.", '<div class="loading"><span class="spinner"></span>Loading metrics…</div>');
  const update = async () => {
    try {
      const m = await api("/api/metrics");
      if (dialog.open) $("dialog-content").querySelector(".dialog-body").innerHTML = runtimeMetricsBody(m);
    } catch (err) {
      if (dialog.open) $("dialog-content").querySelector(".dialog-body").textContent = err.message;
    }
  };
  await update();
  app.metricsTimer = setInterval(update, 2000);
}
function field(
  label,
  name,
  value = "",
  placeholder = "",
  type = "text",
  hint = "",
) {
  return `<div class="field"><label class="field-label" for="f-${name}">${label}</label><input id="f-${name}" name="${name}" type="${type}" value="${esc(value)}" placeholder="${esc(placeholder)}" ${type === "number" ? 'min="1"' : ""}>${hint ? `<small>${hint}</small>` : ""}</div>`;
}
function showBuild(registryTagged = false) {
  const reference = registryTagged
    ? `${app.data.registry.address || "127.0.0.1:5000"}/team/doc-analyzer:0.1.0`
    : "";
  modal(
    "Build an agent",
    "Package a local Agentfile directory into a verified artifact.",
    field(
      "Package directory",
      "directory",
      app.data.workspace + "/agents/doc-analyzer",
      "/path/to/agent",
    ) +
      field(
        "Reference",
        "reference",
        reference,
        "doc-analyzer:0.1.0",
        "text",
        "Leave blank to use the name and version in Agentfile.yaml.",
      ),
    "Build package",
    "build",
  );
}
function runFields(ref) {
  const a = app.data.agents.find((a) => a.reference === ref);
  if (!a?.manifest.spec) return "";
  const spec = a.manifest.spec;
  return `<div class="permissions-label">RUN PERMISSIONS</div>${spec.tools.map((t) => `<div class="check-box"><label class="check"><input type="checkbox" name="grant" value="${esc(t.name)}" checked><span>Allow <code>${esc(t.name)}</code><small class="muted"> · Read-only tool</small></span></label></div>`).join("")}${spec.permissions.mounts.map((m, i) => `<div class="check-box"><label class="check"><input type="checkbox" name="mount-enable" value="${i}" checked><span>Allow access to <code>${esc(m.path)}</code></span></label><div class="field"><label class="field-label" for="mount-${i}">Local folder (read-only)</label><input id="mount-${i}" name="mount-${i}" data-guest="${esc(m.path)}" value="${esc(app.data.workspace)}" placeholder="/path/to/documents"></div></div>`).join("")}<div class="form-row">${field("Timeout (seconds)", "timeoutSeconds", spec.limits.timeoutSeconds, "", "number")}${field("Token budget", "maxTokens", spec.limits.maxTokens, "", "number")}</div>`;
}
function showRun(ref) {
  showRunDialog(ref);
}
function showModelPull() {
  modal(
    "Pull from Hugging Face",
    "Download selected files at a verified repository revision.",
    field(
      "Repository",
      "reference",
      "hf://Qwen/Qwen2.5-0.5B-Instruct-GGUF",
      "hf://owner/repository",
    ) +
      field("Revision", "revision", "main", "Branch, tag, or commit") +
      `<div class="field"><label class="field-label" for="f-files">Files</label><textarea id="f-files" name="files" placeholder="One exact filename per line">qwen2.5-0.5b-instruct-q4_k_m.gguf</textarea><small>This example is a 491 MB model for local chat and the assistant agent. For agents with tools, choose a model trained for tool calling.</small></div>` +
      field("Maximum download size (MiB)", "maxMiB", 512, "", "number") +
      `<small>Private and gated repository access uses HF_TOKEN from the server environment.</small>`,
    "Download files",
    "model-pull",
  );
}
function showTransfer(operation) {
  modal(
    operation === "push" ? "Push an agent" : "Pull an agent",
    operation === "push"
      ? "Publish an existing cached reference to its registry."
      : "Download and verify an agent from an OCI registry.",
    field(
      "Registry reference",
      "reference",
      "",
      `${app.data.registry.address || "127.0.0.1:5000"}/team/doc-analyzer:0.1.0`,
    ) +
      `<div class="check-box"><label class="check"><input type="checkbox" name="plainHTTP"><span>Use HTTP for a local development registry.</span></label></div><small>Remote registries use HTTPS. Private access uses ATOR_REGISTRY_TOKEN.</small>`,
    operation === "push" ? "Push agent" : "Pull agent",
    operation,
  );
}
async function inspect(ref) {
  try {
    const d = await api(
      "/api/agents/inspect?reference=" + encodeURIComponent(ref),
    );
    modal(
      "Inspect agent",
      ref,
      `<div class="detail-summary"><span class="badge">Signature unverified</span><code>${esc(short(d.digest, 28))}</code></div><pre>${esc(JSON.stringify(d.manifest, null, 2))}</pre>`,
    );
  } catch (err) {
    toast(err.message, true);
  }
}
async function showRunDetail(id) {
  modal(
    "Run details",
    short(id, 24),
    '<div id="run-detail"><div class="loading"><span class="spinner"></span>Loading run…</div></div>',
  );
  app.detail = id;
  await updateRunDetail();
}
async function updateRunDetail() {
  const id = app.detail;
  if (!id || !$("run-detail")) return;
  try {
    const events = await api("/api/runs/" + encodeURIComponent(id) + "/events");
    if (app.detail !== id) return;
    const run = app.data.runs.find((r) => r.id === id);
    const job = app.data.jobs.find((j) => j.runId === id);
    $("run-detail").innerHTML =
      `<div class="detail-summary">${status(run?.status || job?.status || "CREATED")}<code>${esc(short(run?.digest, 24))}</code>${job?.status === "RUNNING" ? button("Cancel run", "cancel-job", "danger small", `data-id="${job.id}"`) : ""}</div>${job?.error ? `<div class="notice warning">${icon("info")}<p>${esc(job.error)}</p></div>` : ""}<div class="detail-tabs"><h3>Result</h3>${job?.result?.status === "SUCCEEDED" ? button(icon("copy") + " Copy JSON", "copy-result", "ghost small", `data-id="${job.id}"`) : ""}</div>${job?.result?.status === "SUCCEEDED" ? `<pre>${esc(JSON.stringify(job.result.output, null, 2))}</pre><div class="muted">${job.result.turns} turns · ${job.result.toolCalls} tool calls · ${job.result.accountedTokens.toLocaleString()} accounted tokens</div>` : job?.result?.rawOutput ? `<p class="job-error">Unvalidated model response — this run failed.</p><pre>${esc(job.result.rawOutput)}</pre>` : `<p class="result-empty">${job?.status === "RUNNING" ? "Execution in progress. This view updates automatically." : "No response is retained for this run. Results remain available only in the console process that produced them; audit events survive restarts."}</p>`}<div class="detail-tabs"><h3>Execution timeline</h3><span class="pill">CONTENT REDACTED</span></div><ol class="timeline">${events.map((e) => `<li><span>${e.type === "state" ? esc(e.payload.status.toLowerCase()) : e.type === "tool" ? `<code>${esc(e.payload.name)}</code> · ${esc(e.payload.decision)}` : `Model turn ${esc(e.payload.turn)} · ${esc(e.payload.accountedTokens)} accounted tokens`}</span><small>${new Date(e.time).toLocaleTimeString()}</small></li>`).join("")}</ol>`;
  } catch (err) {
    if ($("run-detail")) $("run-detail").textContent = err.message;
  }
}

document.addEventListener("click", async (event) => {
  const target = event.target.closest("[data-action]");
  if (!target || target.disabled) return;
  const action = target.dataset.action;
  try {
    switch (action) {
      case "close":
        closeDialog();
        break;
      case "reconnect":
        await connect();
        break;
      case "runtime-monitor":
        await showRuntimeMonitor();
        break;
      case "workspace-switch": {
        const items = (app.data.workspaces || []).map((w) => `<div class="workspace-option${w.active ? " active" : ""}"><div class="workspace-option-info"><strong>${esc(w.name)}</strong><small>${w.active ? "Current workspace" : esc(w.path)}</small></div>${w.active ? '<span class="badge success">Active</span>' : `<div class="workspace-actions">${button("Switch", "workspace-select", "small", `data-path="${esc(w.path)}"`)}${button("Remove", "workspace-delete", "danger small", `data-path="${esc(w.path)}"`)}</div>`}</div>`).join("");
        modal("Switch workspace", "Each project has its own agents, models, services, MCP connections, and run history.", `<div class="workspace-options">${items || '<p class="muted">No other workspaces found.</p>'}</div><p class="muted">To open another workspace, start its AToR console with the command shown, then open the printed local URL.</p>`);
        break;
      }
      case "workspace-select":
        closeDialog();
        await api("/api/workspace/switch", { path: target.dataset.path });
        await connect();
        toast("Workspace switched");
        break;
      case "workspace-delete":
        if (!window.confirm(`Remove ${target.dataset.path} from AToR workspaces? Project files will remain on disk.`)) break;
        await api("/api/workspace/delete", { path: target.dataset.path });
        await connect();
        toast("Workspace removed");
        break;
      case "workflow-add-stage":
        app.workflow.stages = [...(app.workflow.stages || []), { id: `stage-${(app.workflow.stages || []).length + 1}`, agent: "", task: "", needs: [], retry: 0 }];
        app.workflow.yaml = workflowYaml(app.workflow.stages); render(); break;
      case "workflow-remove":
        app.workflow.stages.splice(Number(target.dataset.stageIndex), 1); app.workflow.yaml = workflowYaml(app.workflow.stages); render(); break;
      case "workflow-save": {
        const yaml = $("workflow-yaml")?.value || workflowYaml(app.workflow.stages || []);
        const saved = await api("/api/workflow", { yaml }, "PUT"); app.workflow = saved; toast("workflow.yaml saved in this workspace"); render(); break;
      }
      case "workflow-run": {
        const yaml = $("workflow-yaml")?.value || workflowYaml(app.workflow.stages || []);
        if (yaml !== app.workflow.yaml) app.workflow = await api("/api/workflow", { yaml }, "PUT");
        await api("/api/workflow/run", {}); toast("Workflow started"); await refresh(); render(); break;
      }
      case "theme-toggle": {
        const next = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
        document.documentElement.dataset.theme = next;
        localStorage.setItem("ator-theme-v2", next);
        const label = document.querySelector(".theme-label");
        if (label) label.textContent = next === "dark" ? "Light" : "Dark";
        break;
      }
      case "mcp-add":
        showMcpForm();
        break;
      case "mcp-remove":
        await api(`/api/mcp/${encodeURIComponent(target.dataset.name)}`, undefined, "DELETE");
        toast("MCP server removed");
        await refresh();
        break;
      case "build":
        showBuild();
        break;
      case "build-registry":
        showBuild(true);
        break;
      case "run":
        showRun(target.dataset.ref);
        break;
      case "agent-session":
        showSession("agent", target.dataset.ref);
        break;
      case "model-pull":
        showModelPull();
        break;
      case "pull":
      case "push":
        showTransfer(action);
        break;
      case "inspect":
        await inspect(target.dataset.ref);
        break;
      case "run-detail":
        await showRunDetail(target.dataset.id);
        break;
      case "cancel-job":
        await api("/api/jobs/" + target.dataset.id + "/cancel", {});
        toast("Cancellation requested");
        await refresh();
        break;
      case "service-start":
      case "service-stop": {
        await api(
          `/api/services/${encodeURIComponent(target.dataset.name)}/${action === "service-start" ? "start" : "stop"}`,
          {},
        );
        toast(`Service ${action === "service-start" ? "started" : "stopped"}`);
        await refresh();
        break;
      }
      case "service-logs": {
        const logs = await api(
          `/api/services/${encodeURIComponent(target.dataset.name)}/logs?tail=100`,
        );
        modal(
          `Logs · ${target.dataset.name}`,
          "Content-redacted service lifecycle and task events.",
          `<pre class="service-log">${esc(logs.map((e) => `${e.time} ${e.type} ${JSON.stringify(e.payload)}`).join("\n") || "No log entries yet.")}</pre>`,
        );
        break;
      }
      case "service-model":
        showServiceModel(target.dataset.name);
        break;
      case "workflow-logs": {
        const logs = await api(`/api/services/${encodeURIComponent(target.dataset.agent)}/logs?tail=100`);
        modal(`Logs · ${target.dataset.agent}`, "Live service events for this workflow stage.", `<pre class="service-log">${esc(logs.map((e) => `${e.time} ${e.type} ${JSON.stringify(e.payload)}`).join("\n") || "No log entries yet.")}</pre>`);
        break;
      }
      case "connector-add":
        showConnectorForm();
        break;
      case "marketplace-configure":
        showConnectorForm({ provider: target.dataset.provider, model: target.dataset.model, baseURL: target.dataset.baseUrl });
        break;
      case "mcp-catalog-configure": {
        const profile = mcpProfiles.find((m) => m.id === target.dataset.mcpId);
        if (profile) showMcpForm(profile);
        break;
      }
      case "navigate-connectors":
        location.hash = "connectors";
        break;
      case "secret-add":
        modal("Store secret", "The value is encrypted in the AToR vault and never returned to the UI.", field("Secret name", "name", "openai-main-key", "reference name") + `<div class="field"><label class="field-label" for="f-value">Secret value</label><input id="f-value" type="password" name="value" required autocomplete="new-password" placeholder="Paste the credential value"></div>`, "Store secret", "secret"); break;
      case "secret-unlock":
        modal("Unlock AToR vault", "The master password unlocks this workspace vault in the root service memory.", field("Master password", "password", "", "Enter your vault password", "password"), "Unlock vault", "secret-unlock"); break;
      case "navigate-secrets":
        location.hash = "secrets";
        break;
      case "connector-health":
        app.connectorHealth = await api("/api/connectors/health");
        app.connectorHealthAt = Date.now();
        toast("Connector health checked");
        render();
        break;
      case "policy-save": {
        const next = {};
        document.querySelectorAll("[data-policy-field]").forEach((input) => { next[input.dataset.policyField] = input.checked; });
        app.policy = await api("/api/policy", next, "PUT");
        toast("Global policy saved");
        render();
        break;
      }
      case "secret-lock":
        await api("/api/secrets/lock", {}); toast("Secret vault locked"); await refresh(); break;
      case "secret-remove":
        if (!window.confirm(`Remove secret ${target.dataset.name}? Connectors or MCP servers using it will stop authenticating.`)) break;
        await api(`/api/secrets/${encodeURIComponent(target.dataset.name)}`, undefined, "DELETE"); toast("Secret removed"); await refresh(); break;
      case "connector-remove":
        if (!window.confirm(`Remove connector ${target.dataset.name}?`)) break;
        await api(`/api/connectors/${encodeURIComponent(target.dataset.name)}`, undefined, "DELETE"); toast("Connector removed"); await refresh(); break;
      case "service-help":
        modal(
          "Agent services",
          "A named service is a long-lived agent definition.",
          `<p>Put multiple services in <code>agent.yaml</code>, then run <code>ator up</code>. Use <code>ator ps</code> to see READY, BUSY, STOPPED, and FAILED services. Use <code>ator logs -f service-name</code> to follow durable lifecycle and task events. Services share the loaded model process, while agent package permissions and output schemas remain separate.</p>`,
        );
        break;
      case "registry-start":
        modal(
          "Start the registry",
          "Serve agent packages on this machine.",
          field("Listen address", "listen", "127.0.0.1:5000", "127.0.0.1:5000"),
          "Start registry",
          "registry-start",
        );
        break;
      case "mcp-add":
        route = "/api/mcp";
        body = { name: get("name"), url: get("url"), transport: "streamable-http", secretRef: get("secretRef"), allowedTools: get("allowedTools").split(",").map((s) => s.trim()).filter(Boolean) };
        break;
      case "registry-stop":
        await api("/api/registry/stop", {});
        toast("Registry stopped");
        await refresh();
        break;
      case "model-detail": {
        const m = models()[Number(target.dataset.index)];
        modal(
          "Model snapshot",
          m.repository,
          `<div class="key-value"><span>Commit</span><code>${esc(m.revision)}</code></div><div class="key-value"><span>Local path</span><code>${esc(m.path)}</code></div><div class="section-title"><h2>Verified files</h2></div>${m.files.map((f) => `<div class="key-value"><div><code>${esc(f.name)}</code><small class="muted"> · ${bytes(f.size)}</small></div><code title="${esc(f.sha256)}">${esc(short(f.sha256, 14))}</code></div>`).join("")}`,
        );
        break;
      }
      case "workspace":
        modal(
          "Local workspace",
          "This console shares data with the ator CLI.",
          `<div class="key-value"><span>Version</span><code>${esc(app.data.version)}</code></div><div class="key-value"><span>Workspace</span><code>${esc(app.data.workspace)}</code></div><div class="key-value"><span>Cache and state</span><code>${esc(app.data.home)}</code></div><div class="key-value"><span>Connection</span><code>${esc(location.origin)}</code></div>`,
        );
        break;
      case "copy-result": {
        const j = app.data.jobs.find((j) => j.id === target.dataset.id);
        await navigator.clipboard.writeText(
          JSON.stringify(j.result.output, null, 2),
        );
        toast("Result copied");
        break;
      }
    }
  } catch (err) {
    toast(err.message, true);
  }
});
document.addEventListener("input", (event) => {
  if (event.target.id === "filter") {
    app.filter = event.target.value;
    render();
  }
  if (event.target.id === "marketplace-filter") {
    app.marketplaceFilter = event.target.value;
    render();
    const input = $("marketplace-filter");
    if (input) { input.focus(); input.setSelectionRange(app.marketplaceFilter.length, app.marketplaceFilter.length); }
  }
  if (event.target.id === "mcp-filter") {
    app.mcpFilter = event.target.value;
    render();
    const input = $("#mcp-filter");
    if (input) { input.focus(); input.setSelectionRange(app.mcpFilter.length, app.mcpFilter.length); }
  }
  const field = event.target.closest?.("[data-workflow-field]");
  if (field) { const card = field.closest("[data-stage-index]"); const s = app.workflow.stages[Number(card.dataset.stageIndex)]; const key = field.dataset.workflowField; s[key] = key === "needs" ? field.value.split(",").map(v=>v.trim()).filter(Boolean) : key === "retry" ? Number(field.value || 0) : field.value; app.workflow.yaml = workflowYaml(app.workflow.stages); }
});
document.addEventListener("change", (event) => {
  const field = event.target.closest?.("[data-workflow-field]");
  if (field) { const card=field.closest("[data-stage-index]"); const s=app.workflow.stages[Number(card.dataset.stageIndex)]; const key=field.dataset.workflowField; s[key]=field.type === "checkbox" ? field.checked : key === "needs" ? field.value.split(",").map(v=>v.trim()).filter(Boolean) : key === "retry" ? Number(field.value||0) : field.value; app.workflow.yaml=workflowYaml(app.workflow.stages); }
});
let workflowDragIndex = null;
document.addEventListener("dragstart", (event) => { const card=event.target.closest?.(".workflow-stage"); if(card) workflowDragIndex=Number(card.dataset.stageIndex); });
document.addEventListener("dragover", (event) => { if(event.target.closest?.(".workflow-stage")) event.preventDefault(); });
document.addEventListener("drop", (event) => { const card=event.target.closest?.(".workflow-stage"); if(!card || workflowDragIndex===null) return; event.preventDefault(); const to=Number(card.dataset.stageIndex); const [moved]=app.workflow.stages.splice(workflowDragIndex,1); app.workflow.stages.splice(to,0,moved); workflowDragIndex=null; app.workflow.yaml=workflowYaml(app.workflow.stages); render(); });
document.addEventListener("change", (event) => {
  if (event.target.id === "f-provider") {
    $("http-fields").classList.toggle("hidden", event.target.value !== "http");
    $("provider-hint").textContent =
      event.target.value === "http"
        ? "Use your configured model endpoint."
        : event.target.value.startsWith("connector/")
          ? "Use this connector with its stored Secret Manager credential."
        : event.target.value === "native"
          ? "Run with the model currently loaded by AToR."
          : "The fixture tests execution; it does not perform AI inference.";
  }
  if (event.target.id === "f-reference" && $("run-permissions"))
    $("run-permissions").innerHTML = runFields(event.target.value);
});
document.addEventListener("submit", async (event) => {
  if (
    event.target.id !== "action-form" ||
    event.target.dataset.kind.startsWith("interactive-")
  )
    return;
  event.preventDefault();
  const form = event.target;
  const data = new FormData(form);
  const get = (name) => String(data.get(name) || "").trim();
  const kind = form.dataset.kind;
  const submit = form.querySelector("[type=submit]");
  submit.disabled = true;
  $("form-error").textContent = "";
  try {
    let route, body;
    switch (kind) {
      case "build":
        route = "/api/agents/build";
        body = { directory: get("directory"), reference: get("reference") };
        break;
      case "pull":
      case "push":
        route = "/api/agents/transfer";
        body = {
          reference: get("reference"),
          operation: kind,
          plainHTTP: data.has("plainHTTP"),
        };
        break;
      case "model-pull":
        route = "/api/models/pull";
        body = {
          reference: get("reference"),
          revision: get("revision"),
          files: get("files")
            .split("\n")
            .map((s) => s.trim())
            .filter(Boolean),
          maxBytes: Number(get("maxMiB")) * 1048576,
        };
        break;
      case "registry-start":
        route = "/api/registry/start";
        body = { listen: get("listen") };
        break;
      case "connector":
        route = "/api/connectors";
        body = { name: get("name"), provider: get("provider"), model: get("model"), baseURL: get("baseURL"), secretRef: get("secretRef"), enabled: true, capabilities: ["tool-calling", "json-output"] };
        break;
      case "service-model":
        route = `/api/services/${encodeURIComponent(get("name"))}/model`;
        body = { model: get("model") };
        break;
      case "secret":
        route = "/api/secrets";
        body = { name: get("name"), value: get("value") };
        break;
      case "secret-unlock":
        route = "/api/secrets/unlock";
        body = { password: get("password") };
        break;
      case "run": {
        const remote = get("provider") === "http";
        const connector = get("provider").startsWith("connector/");
        if (remote && !data.has("capabilities"))
          throw new Error(
            "Confirm that the endpoint supports tool calling and JSON output.",
          );
        if (remote && !get("modelName"))
          throw new Error("Enter the model name.");
        route = "/api/runs";
        body = {
          reference: get("reference"),
          task: get("task"),
          model: connector
            ? get("provider")
            : remote
            ? "openai/" + get("modelName")
            : get("provider") === "native"
              ? "native"
              : "fixture/document-reader",
          baseURL: get("baseURL"),
          allowCloud: remote && data.has("allowCloud"),
          capabilities: remote ? ["tool-calling", "json-output"] : [],
          mounts: data.getAll("mount-enable").map((i) => ({
            host: get("mount-" + i),
            guest: form.querySelector("#mount-" + i).dataset.guest,
          })),
          grants: data.getAll("grant"),
          timeoutSeconds: Number(get("timeoutSeconds")),
          maxTokens: Number(get("maxTokens")),
        };
        break;
      }
    }
    const result = await api(route, body);
    closeDialog();
    toast(
      kind === "registry-start"
        ? "Registry started"
        : kind === "run"
          ? "Agent run started"
          : "Operation started",
    );
    await refresh();
    if (kind === "run") {
      const job = app.data.jobs.find((j) => j.id === result.id);
      location.hash = "runs";
      if (job?.runId) await showRunDetail(job.runId);
    } else if (kind === "model-pull") location.hash = "models";
    else if (kind === "build" || kind === "pull") location.hash = "agents";
  } catch (err) {
    if ($("form-error")) $("form-error").textContent = err.message;
    submit.disabled = false;
  }
});
dialog.addEventListener("close", () => {
  app.detail = null;
  clearInterval(app.metricsTimer);
  app.metricsTimer = null;
});
dialog.addEventListener("click", (event) => {
  if (event.target === dialog) {
    const r = dialog.getBoundingClientRect();
    if (
      event.clientX < r.left ||
      event.clientX > r.right ||
      event.clientY < r.top ||
      event.clientY > r.bottom
    )
      closeDialog();
  }
});
window.addEventListener("hashchange", navigate);
async function connect() {
  try {
    const session = await fetch("/api/session").then((r) => r.json());
    app.token = session.token;
    await refresh();
  } catch (err) {
    toast(err.message, true);
  }
}
window.addEventListener("DOMContentLoaded", () => {
  navigate();
  connect();
  setInterval(refresh, 2000);
});
