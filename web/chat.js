"use strict";

const selectedSessions = { chat: null, agent: null };
const drafts = new Map();
let submitting = false;
function currentKind() {
  return app.page === "sessions" ? "agent" : "chat";
}
function currentSession() {
  const kind = currentKind();
  const list = app.data.conversations.filter((s) => s.kind === kind);
  return list.find((s) => s.id === selectedSessions[kind]) || list[0];
}
function sessionBusy(s) {
  return (
    s.busy ||
    app.data.jobs.some(
      (j) => j.kind === "message" && j.label === s.id && j.status === "RUNNING",
    )
  );
}
function ggufFiles() {
  return models().flatMap((m) =>
    m.files
      .filter((f) => f.name.toLowerCase().endsWith(".gguf"))
      .map((f) => ({
        ...f,
        path: m.path + "/" + f.name,
        repository: m.repository,
      })),
  );
}
function modelRuntimePage() {
  const state = app.data.inference;
  const files = ggufFiles();
  const busy = state.status === "LOADING";
  const controls = !state.installed
    ? button(
        icon("download") + " Install local engine",
        "engine-install",
        "primary",
      )
    : state.status === "READY" || busy
      ? button(icon("stop") + " Unload model", "model-stop", "danger")
      : "";
  const connectorPanel = (app.connectors || []).length ? panel("Connected models for chat and agents", (app.connectors || []).map(c => {
    const h = (app.connectorHealth || {})[c.name];
    const badge = h?.healthy ? '<span class="badge success">Connected</span>' : h?.status === "error" ? '<span class="badge failed">Unavailable</span>' : '<span class="badge warning">Not checked</span>';
    return `<div class="model-file"><div><strong>${esc(c.name)} ${badge}</strong><small>${esc(c.provider)} · ${esc(c.model)} · agent.yaml: <code>connector/${esc(c.name)}</code>${h?.latencyMs ? ` · ${h.latencyMs} ms` : ""}</small></div>${button(icon("chat") + " Open chat", "connector-chat", "small primary", `data-name="${esc(c.name)}"`)}</div>`;
  }).join("")) : "";
  return (
    heading(
      "Models",
      "Pull weights, load a model, and run inference on your machine.",
      button(
        icon("download") + " Pull from Hugging Face",
        "model-pull",
        "primary",
      ),
    ) +
    panel(
      "Local inference",
      `<div class="panel-body"><div class="model-runtime"><div class="agent-emblem">${icon("cpu")}</div><div class="model-runtime-text"><h3>${state.status === "READY" ? esc(state.path.split("/").pop()) : busy ? "Loading model…" : state.installed ? "Ready to load a model" : "Set up local inference"}</h3><p>${state.installed ? "CPU · 4,096-token context · one model at a time" : "Install the verified inference backend, then load downloaded GGUF weights."}</p></div>${status(state.status)}${controls}</div>${state.error ? `<p class="job-error">${esc(state.error)}</p>` : ""}${state.status === "READY" ? `<div class="model-ready-actions"><a class="btn primary" href="#chat">${icon("chat")} Open model chat</a><a class="btn" href="#sessions">${icon("terminal")} Agent sessions</a><span class="muted">Tool calling ${state.toolCalling ? "enabled" : "not enabled"}</span></div>` : ""}<small>AToR manages the process and sessions. Inference backend: ${esc(state.backend)} ${esc(state.version)}.</small></div>`,
    ) + connectorPanel +
    (files.length
      ? panel(
          "Runnable model files",
          files
            .map(
              (f) =>
                `<div class="model-file"><div><strong>${esc(f.name)}</strong><small>${esc(f.repository)} · ${bytes(f.size)}${state.status === "READY" && state.path === f.path ? " · Loaded in runtime" : ""}</small></div>${button(state.status === "READY" && state.path === f.path ? icon("check") + " Loaded" : icon("play") + " Load model", "model-load", "small", `data-path="${esc(f.path)}" ${!state.installed || busy || state.status === "READY" ? "disabled" : ""}`)}</div>`,
            )
            .join(""),
        )
      : "") +
    panel(
      "Downloaded snapshots",
      models().length
        ? models()
            .map(
              (m, i) =>
                `<div class="model-file"><div><strong>${esc(m.repository)}</strong><small>${short(m.revision)} · ${m.files.length} files · ${bytes(m.files.reduce((n, f) => n + f.size, 0))}</small></div>${button("View files", "model-detail", "ghost small", `data-index="${i}"`)}</div>`,
            )
            .join("")
        : empty(
            "Bring your first model",
            "Download a small GGUF instruction model to try local chat.",
            "model-pull",
            "Pull model files",
            "cpu",
          ),
    ) +
    (app.data.jobs.some((j) =>
      ["model-pull", "model-load", "engine-install"].includes(j.kind),
    )
      ? panel(
          "Model activity",
          jobRows(
            app.data.jobs
              .filter((j) =>
                ["model-pull", "model-load", "engine-install"].includes(j.kind),
              )
              .slice(0, 5),
          ),
        )
      : "")
  );
}

function providerFields(agent, ref, selectedProvider = "") {
  const needsTools =
    agent &&
    app.data.agents
      .find((a) => a.reference === ref)
      ?.manifest.spec.model.capabilities.includes("tool-calling");
  const ready = app.data.inference.status === "READY";
  const nativeOK = ready && (!needsTools || app.data.inference.toolCalling);
  const connectors = app.connectors || [];
  const connectorSelected = selectedProvider.startsWith("connector/") || (!ready && !agent && connectors.length > 0);
  const connectorOptions = connectors.map(c => `<option value="connector/${esc(c.name)}" ${selectedProvider === `connector/${c.name}` || (!selectedProvider && connectorSelected && c === connectors[0]) ? "selected" : ""}>Cloud connector · ${esc(c.name)} · ${esc(c.model)}</option>`).join("");
  const httpSelected = !selectedProvider && !ready && !connectorSelected;
  return `<div class="field"><label class="field-label" for="f-provider">Model</label><select id="f-provider" name="provider"><option value="native" ${nativeOK && !selectedProvider ? "selected" : ""} ${selectedProvider ? "" : (!nativeOK ? "disabled" : "")}>Loaded local model${ready ? " · " + esc(app.data.inference.path.split("/").pop()) : " · load in Models"}${ready && agent && !nativeOK ? " · tool calling required" : ""}</option>${connectorOptions}${agent ? `<option value="fixture" ${!nativeOK && !connectorSelected ? "selected" : ""}>Offline engine fixture · no AI inference</option>` : ""}<option value="http" ${httpSelected ? "selected" : ""}>HTTP model endpoint</option></select><small id="provider-hint">${nativeOK && !selectedProvider ? "Run with the model currently loaded by AToR." : connectorSelected ? "Use a configured connector with its stored Secret Manager credential." : agent ? "The fixture tests execution; it does not perform AI inference." : "Load a local model in Models, configure a connector, or use an endpoint."}</small></div><div id="http-fields" class="${httpSelected ? "" : "hidden"}">${field("Model name", "modelName", "", "provider-model-name")}${field("Base URL", "baseURL", "", "https://your-endpoint/v1")}${agent ? '<div class="check-box"><label class="check"><input type="checkbox" name="capabilities"><span>This endpoint supports tool calling and JSON output.</span></label></div>' : ""}<div class="check-box"><label class="check"><input type="checkbox" name="allowCloud"><span>Allow sending conversation and tool results to this remote endpoint.</span></label></div><small>Credentials use ATOR_MODEL_API_KEY from the server environment.</small></div>`;
}
function agentSelect(ref) {
  const available = app.data.agents.filter((a) => !a.error);
  const chosen = ref || available[0]?.reference;
  return {
    chosen,
    html: `<div class="field"><label class="field-label" for="f-reference">Agent</label><select name="reference" id="f-reference">${available.map((a) => `<option value="${esc(a.reference)}" ${a.reference === chosen ? "selected" : ""}>${esc(a.reference)}</option>`).join("")}</select></div>`,
  };
}
function intentTask(ref) {
  const entry = app.data.agents.find((a) => a.reference === ref);
  const intent = entry?.manifest?.spec?.intent;
  if (!intent) return "Describe the task for this agent.";
  const parts = [];
  if (intent.purpose) parts.push(intent.purpose);
  if (intent.outputs?.length) parts.push("Write or produce: " + intent.outputs.join(", ") + ".");
  if (intent.completion) parts.push("Done when: " + intent.completion);
  return parts.join(" ") || "Describe the task for this agent.";
}
function showRunDialog(ref) {
  if (!app.data.agents.some((a) => !a.error)) {
    showBuild();
    return;
  }
  const agent = agentSelect(ref);
  modal(
    "Run an agent",
    "Choose a model, describe the task, and grant access.",
    agent.html +
      `<div id="provider-fields">${providerFields(true, agent.chosen)}</div>` +
      `<div class="field"><label class="field-label" for="f-task">Task</label><textarea id="f-task" name="task" required>${esc(intentTask(agent.chosen))}</textarea><small class="muted">Prefilled from this agent’s intent. Edit it to add task-specific detail.</small></div><div id="run-permissions">${runFields(agent.chosen)}</div>`,
    "Start run",
    "run",
  );
}
function showSession(kind, ref, selectedProvider = "") {
  if (kind === "agent" && !app.data.agents.some((a) => !a.error)) {
    showBuild();
    return;
  }
  const agent = agentSelect(ref);
  const permissions =
    kind === "agent"
      ? `<div id="run-permissions">${runFields(agent.chosen)}</div><small>These grants stay fixed for this session. Each message starts a new run with the package budgets and schema.</small>`
      : "";
  modal(
    kind === "agent" ? "Interact with an agent" : "Start a model chat",
    kind === "agent"
      ? "Send tasks and follow-ups while AToR enforces the agent’s permissions."
      : "A conversation with your model. History stays in this console session.",
    (kind === "agent" ? agent.html : "") +
      `<div id="provider-fields">${providerFields(kind === "agent", agent.chosen, selectedProvider)}</div>` +
      permissions,
    "Open session",
    "interactive-" + kind,
  );
  // Sessions use package limits on every message; the single-run budget fields are not editable here.
  if (kind === "agent")
    $("run-permissions").querySelector(".form-row")?.remove();
}
function showLoad(path) {
  modal(
    "Load model",
    "AToR will verify the file and start local CPU inference.",
    field("GGUF file", "path", path) +
      `<div class="check-box"><label class="check"><input type="checkbox" name="toolCalling"><span>This model supports tool calling. Enable it for agent sessions.</span></label></div><small>Leave unchecked for small chat-only models. Tool use depends on the model’s training and chat template.</small>`,
    "Load model",
    "interactive-load",
  );
}

function chatPage() {
  const kind = currentKind();
  const agent = kind === "agent";
  const s = currentSession();
  return (
    heading(
      agent ? "Agent sessions" : "Model chat",
      agent
        ? "Work with an agent. Send tasks, follow up, and inspect tool activity."
        : "A direct conversation with your model, running in your workspace.",
      button(
        icon("plus") + " New " + (agent ? "agent session" : "chat"),
        "new-session",
        "primary",
      ),
    ) +
    `<div class="conversation-layout" data-session="${s?.id || ""}" data-kind="${kind}"><aside class="conversation-list" id="session-list"></aside><section class="conversation-panel">${s ? `<div class="conversation-header"><div><strong>${esc(s.title)}</strong><small>${esc(s.model)}</small></div>${button(icon("close") + " Close session", "close-session", "ghost small", `data-id="${s.id}"`)}</div><div class="transcript" id="transcript" role="log" aria-label="Conversation"></div>${agent ? '<details class="session-events"><summary>Execution activity</summary><div id="session-events"></div></details>' : ""}<form id="chat-form" class="composer" data-id="${s.id}"><label for="chat-message" class="field-label">${agent ? "Message your agent" : "Message your model"}</label><textarea id="chat-message" name="message" placeholder="${agent ? "Give the agent a task or ask a follow-up…" : "Ask a question…"}" maxlength="8000" rows="3" required>${esc(drafts.get(s.id) || "")}</textarea><div class="composer-footer"><small>Enter to send · Shift + Enter for a new line</small><div id="chat-controls"></div></div><p id="chat-error" class="job-error" role="alert"></p></form>` : empty(agent ? "Open an agent session" : "Start a conversation", agent ? "Choose an agent, grant its tools, and work through tasks together." : app.data.inference.status === "READY" ? "Your local model is ready. Open a chat to try it." : "Load a model from the Models page, or use a configured endpoint.", "new-session", agent ? "Choose an agent" : "New chat", agent ? "terminal" : "chat")}</section></div><p class="session-note">Conversation text stays in memory until you close the session or stop the console.${agent ? " Agent run metadata and redacted audit events are saved." : " Responses appear when generation finishes."}</p>`
  );
}
function renderChatPage() {
  const s = currentSession();
  const kind = currentKind();
  const holder = document.querySelector(".conversation-layout");
  if (
    !holder ||
    holder.dataset.session !== (s?.id || "") ||
    holder.dataset.kind !== kind
  )
    $("main").innerHTML = chatPage();
  const sessions = app.data.conversations.filter((x) => x.kind === kind);
  $("session-list").innerHTML =
    `<div class="session-list-label">${kind === "agent" ? "AGENT SESSIONS" : "CONVERSATIONS"} <span>${sessions.length}</span></div>` +
    (sessions.length
      ? sessions
          .map(
            (x) =>
              `<button class="session-item ${x.id === s?.id ? "active" : ""}" data-action="select-session" data-id="${x.id}"><span>${icon(kind === "agent" ? "terminal" : "chat")}</span><span><strong>${esc(x.title)}</strong><small>${sessionBusy(x) ? "Responding…" : esc(short(x.entries.find((e) => e.role === "user")?.content || "New conversation", 42))}</small></span></button>`,
          )
          .join("")
      : '<p class="muted session-empty">Your conversations will appear here.</p>');
  if (!s) return;
  const transcript = $("transcript");
  const nearBottom =
    transcript.scrollHeight - transcript.scrollTop - transcript.clientHeight <
    90;
  const content = s.entries.length
    ? s.entries
        .map(
          (e) =>
            `<article class="message ${e.role}"><div class="message-label">${e.role === "user" ? "You" : e.role === "error" ? "Request failed" : kind === "agent" ? "Agent" : "Model"}${e.runId ? `<button class="text-link" data-action="run-detail" data-id="${esc(e.runId)}">View run ${esc(short(e.runId, 8))}</button>` : ""}</div><div class="message-content">${esc(e.content)}</div>${e.truncated ? "<small>Response reached the 256-token limit. Send a follow-up to continue.</small>" : ""}</article>`,
        )
        .join("")
    : `<div class="chat-welcome"><div class="empty-icon">${icon(kind === "agent" ? "terminal" : "chat")}</div><h2>${kind === "agent" ? "Your agent is ready" : "What would you like to explore?"}</h2><p>${kind === "agent" ? "Send a task below. Follow-up messages include your previous successful exchanges." : "Ask a question to begin. Your model will remember this conversation."}</p></div>`;
  const busy = sessionBusy(s);
  const next =
    content +
    (busy
      ? `<div class="responding"><span class="spinner"></span>${kind === "agent" ? "Agent is working…" : "Model is generating…"}</div>`
      : "");
  if (transcript.innerHTML !== next) {
    transcript.innerHTML = next;
    if (nearBottom) transcript.scrollTop = transcript.scrollHeight;
  }
  const job = app.data.jobs.find(
    (j) => j.kind === "message" && j.label === s.id && j.status === "RUNNING",
  );
  $("chat-controls").innerHTML = busy
    ? job
      ? button(
          icon("stop") + " Stop",
          "cancel-job",
          "danger small",
          `type="button" data-id="${job.id}"`,
        )
      : '<span class="muted">Finishing…</span>'
    : `<button class="btn primary" type="submit" ${submitting ? "disabled" : ""}>Send ${icon("upload")}</button>`;
  if ($("session-events"))
    $("session-events").innerHTML = s.events.length
      ? s.events
          .map(
            (e) =>
              `<div class="session-event"><span class="badge">${esc(e.kind)}</span><span>${e.kind === "state" ? esc(e.value.status) : e.kind === "tool" ? `${esc(e.value.name)} · ${esc(e.value.decision)}` : `Model turn ${e.value.turn} · ${e.value.accountedTokens} tokens`}</span></div>`,
          )
          .join("")
      : '<p class="muted">Tool calls and run transitions appear here.</p>';
}

document.addEventListener("click", async (event) => {
  const target = event.target.closest("[data-action]");
  if (!target || target.disabled) return;
  try {
    switch (target.dataset.action) {
      case "engine-install":
        await api("/api/engine/install", {});
        toast("Installing the local inference backend");
        await refresh();
        break;
      case "model-load":
        showLoad(target.dataset.path);
        break;
      case "model-stop":
        target.disabled = true;
        await api("/api/models/stop", {});
        toast("Model unloaded");
        await refresh();
        break;
      case "new-session":
        showSession(currentKind());
        break;
      case "connector-chat":
        showSession("chat", "", "connector/" + target.dataset.name);
        break;
      case "select-session":
        selectedSessions[currentKind()] = target.dataset.id;
        render();
        break;
      case "close-session":
        await api(
          "/api/conversations/" + target.dataset.id,
          undefined,
          "DELETE",
        );
        drafts.delete(target.dataset.id);
        await refresh();
        break;
    }
  } catch (err) {
    toast(err.message, true);
    target.disabled = false;
  }
});
document.addEventListener("input", (event) => {
  if (event.target.id === "chat-message")
    drafts.set(event.target.form.dataset.id, event.target.value);
});
document.addEventListener("keydown", (event) => {
  if (
    event.target.id === "chat-message" &&
    event.key === "Enter" &&
    !event.shiftKey &&
    !event.isComposing
  ) {
    event.preventDefault();
    if (!sessionBusy(currentSession()) && !submitting)
      event.target.form.requestSubmit();
  }
});
document.addEventListener("change", (event) => {
  if (event.target.id === "f-reference") {
    if ($("action-form")?.dataset.kind === "interactive-agent")
      $("run-permissions").querySelector(".form-row")?.remove();
    if ($("provider-fields"))
      $("provider-fields").innerHTML = providerFields(true, event.target.value);
  }
});
document.addEventListener("submit", async (event) => {
  const form = event.target;
  if (form.id === "chat-form") {
    event.preventDefault();
    if (submitting || sessionBusy(currentSession())) return;
    const message = $("chat-message").value.trim();
    if (!message) return;
    submitting = true;
    renderChatPage();
    try {
      await api("/api/conversations/" + form.dataset.id + "/messages", {
        message,
      });
      drafts.set(form.dataset.id, "");
      $("chat-message").value = "";
      $("chat-error").textContent = "";
      await refresh();
    } catch (err) {
      $("chat-error").textContent = err.message;
    } finally {
      submitting = false;
      renderChatPage();
    }
    return;
  }
  if (
    form.id !== "action-form" ||
    !form.dataset.kind.startsWith("interactive-")
  )
    return;
  event.preventDefault();
  const data = new FormData(form);
  const get = (n) => String(data.get(n) || "").trim();
  const kind = form.dataset.kind.slice(12);
  const submit = form.querySelector("[type=submit]");
  submit.disabled = true;
  $("form-error").textContent = "";
  try {
    if (kind === "load") {
      await api("/api/models/start", {
        path: get("path"),
        toolCalling: data.has("toolCalling"),
      });
      closeDialog();
      toast("Loading model");
      await refresh();
      return;
    }
    const remote = get("provider") === "http";
    const connector = get("provider").startsWith("connector/");
    if (remote && !get("modelName")) throw new Error("Enter a model name.");
    if (remote && kind === "agent" && !data.has("capabilities"))
      throw new Error("Confirm the endpoint capabilities.");
    const body = {
      kind,
      reference: get("reference"),
      model: connector
        ? get("provider")
        : remote
        ? "openai/" + get("modelName")
        : get("provider") === "native"
          ? "native"
          : "fixture/document-reader",
      baseURL: get("baseURL"),
      allowCloud: remote && data.has("allowCloud"),
      capabilities:
        remote && kind === "agent" ? ["tool-calling", "json-output"] : [],
      mounts: data
        .getAll("mount-enable")
        .map((i) => ({
          host: get("mount-" + i),
          guest: form.querySelector("#mount-" + i).dataset.guest,
        })),
      grants: data.getAll("grant"),
    };
    const session = await api("/api/conversations", body);
    selectedSessions[kind] = session.id;
    closeDialog();
    location.hash = kind === "agent" ? "sessions" : "chat";
    await refresh();
    $("chat-message")?.focus();
  } catch (err) {
    $("form-error").textContent = err.message;
    submit.disabled = false;
  }
});
