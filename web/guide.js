"use strict";

// The embedded guide uses headings, flat lists, inline emphasis, and code.
// Escape text first; no raw HTML or executable markdown is accepted.
function guideMarkdown(source) {
  const inline = (text) =>
    esc(text)
      .replace(/`([^`]+)`/g, "<code>$1</code>")
      .replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>");
  const output = [];
  let paragraph = [],
    code = [],
    inCode = false,
    list = "";
  const flush = () => {
    if (paragraph.length) {
      output.push("<p>" + inline(paragraph.join(" ")) + "</p>");
      paragraph = [];
    }
  };
  const closeList = () => {
    if (list) {
      output.push("</" + list + ">");
      list = "";
    }
  };
  for (const line of source.split("\n")) {
    if (line.startsWith("```")) {
      flush();
      closeList();
      if (inCode) {
        output.push("<pre><code>" + esc(code.join("\n")) + "</code></pre>");
        code = [];
      }
      inCode = !inCode;
      continue;
    }
    if (inCode) {
      code.push(line);
      continue;
    }
    const heading = line.match(/^(#{1,3}) (.+)$/);
    const item = line.match(/^(-|\d+\.) (.+)$/);
    if (heading) {
      flush();
      closeList();
      const level = heading[1].length;
      if (level > 1)
        output.push(
          "<h" + level + ">" + inline(heading[2]) + "</h" + level + ">",
        );
    } else if (item) {
      flush();
      const kind = item[1] === "-" ? "ul" : "ol";
      if (list !== kind) {
        closeList();
        list = kind;
        output.push("<" + kind + ">");
      }
      output.push("<li>" + inline(item[2]) + "</li>");
    } else if (!line.trim()) {
      flush();
      closeList();
    } else {
      closeList();
      paragraph.push(line);
    }
  }
  flush();
  closeList();
  return output.join("");
}

function guidePage() {
  if (!app.guide && !app.guideError && !app.guideLoading) {
    app.guideLoading = true;
    api("/api/guide")
      .then((data) => {
        app.guide = data.markdown;
      })
      .catch((err) => {
        app.guideError = err.message;
      })
      .finally(() => {
        app.guideLoading = false;
        if (app.page === "guide") render();
      });
  }
  return (
    heading(
      "How to use AToR",
      "Models, chat, agent sessions, and CLI commands.",
    ) +
    `<article class="usage-guide" data-loaded="${Boolean(app.guide)}">` +
    (app.guide
      ? guideMarkdown(app.guide)
      : app.guideError
        ? '<p class="job-error">' + esc(app.guideError) + "</p>"
        : '<div class="loading"><span class="spinner"></span>Loading guide…</div>') +
    "</article>"
  );
}
