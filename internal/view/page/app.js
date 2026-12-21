// The page of loom view. It only draws: the server folds the journal into
// the view document, and the page shows it. Every text from the store goes
// in as text, never as markup.

const $ = (id) => document.getElementById(id);

// el makes an element with a class and a text.
function el(tag, cls, text) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text !== undefined && text !== null) e.textContent = String(text);
  return e;
}

async function getJSON(path) {
  const resp = await fetch(path, { headers: { Accept: "application/json" } });
  if (!resp.ok) throw new Error(`${path}: ${resp.status} ${(await resp.text()).trim()}`);
  return resp.json();
}

function showError(err) {
  $("error").textContent = String(err.message || err);
  $("error").hidden = false;
}

// selected gives the run id of the address, #run=<id>.
function selected() {
  const m = location.hash.match(/^#run=(.+)$/);
  return m ? decodeURIComponent(m[1]) : "";
}

async function drawRuns() {
  const runs = await getJSON("api/runs");
  const list = $("runs");
  list.replaceChildren();
  $("runs-empty").hidden = runs.length > 0;
  for (const r of runs) {
    const a = el("a");
    a.href = "#run=" + encodeURIComponent(r.id);
    if (r.id === selected()) a.setAttribute("aria-current", "true");
    a.append(el("span", "id", r.id), el("span", "st " + r.status, r.status), el("span", "meta", `${r.workflow} at ${r.state}`));
    const li = el("li");
    li.append(a);
    list.append(li);
  }
}

// tokens gives the input and output tokens of a usage as the model API gives it.
function tokens(usage) {
  if (!usage) return "";
  const parts = [];
  if (usage.input_tokens !== undefined) parts.push(`${usage.input_tokens} in`);
  if (usage.output_tokens !== undefined) parts.push(`${usage.output_tokens} out`);
  if (usage.cache_read_input_tokens) parts.push(`${usage.cache_read_input_tokens} cache read`);
  if (usage.cache_creation_input_tokens) parts.push(`${usage.cache_creation_input_tokens} cache write`);
  return parts.join(", ");
}

function drawCall(c) {
  const li = el("li", "call");
  const head = el("div", "head");
  head.append(el("span", "id", c.id), el("span", "", c.model));
  if (c.status) head.append(el("span", "", c.status));
  if (c.duration_ms) head.append(el("span", "", `${(c.duration_ms / 1000).toFixed(1)} s`));
  const t = tokens(c.usage);
  if (t) head.append(el("span", "", t));
  if (c.stop_reason) head.append(el("span", "", `stop: ${c.stop_reason}`));
  if (c.request_id) head.append(el("span", "mono", c.request_id));
  li.append(head);
  if (c.thinking.length > 0) {
    const d = el("details");
    d.append(el("summary", "", `Thinking (${c.thinking.length})`));
    for (const th of c.thinking) d.append(el("p", "thinking", th.text));
    li.append(d);
  }
  for (const text of c.text) li.append(el("p", "text", text));
  for (const tc of c.tool_calls) li.append(el("p", "tool", `${tc.name}(${JSON.stringify(tc.input)})  ${tc.id}`));
  return li;
}

function drawLaunch(l) {
  const div = el("div", "launch" + (l.status === "failed" ? " failed" : ""));
  const meta = el("div", "meta");
  meta.append(el("b", "", `launch ${l.launch}`), document.createTextNode(l.status ? `: ${l.status}` : ""));
  if (l.reason) meta.append(document.createTextNode(`, ${l.reason}`));
  div.append(meta);
  if (l.calls.length > 0) {
    const calls = el("ol", "calls");
    for (const c of l.calls) calls.append(drawCall(c));
    div.append(calls);
  }
  return div;
}

async function drawRun() {
  const id = selected();
  $("pick").hidden = id !== "";
  $("run").hidden = id === "";
  $("error").hidden = true;
  for (const a of $("runs").querySelectorAll("a")) {
    if (a.getAttribute("href") === "#run=" + encodeURIComponent(id)) a.setAttribute("aria-current", "true");
    else a.removeAttribute("aria-current");
  }
  if (!id) return;
  const doc = await getJSON("api/runs/" + encodeURIComponent(id));
  $("run-id").textContent = doc.run.id;
  $("run-status").textContent = doc.run.status;
  $("run-status").className = "st " + doc.run.status;
  $("run-workflow").textContent = doc.run.workflow;
  $("run-question").textContent = (doc.run.input && doc.run.input.question) || "";
  const steps = $("steps");
  steps.replaceChildren();
  for (const s of doc.steps) {
    const li = el("li", "step");
    const h = el("h3");
    h.append(el("span", "", s.id), el("span", "kind", s.kind));
    if (s.outcome) h.append(el("span", "meta", s.outcome));
    li.append(h);
    for (const l of s.launches) li.append(drawLaunch(l));
    steps.append(li);
  }
}

window.addEventListener("hashchange", () => drawRun().catch(showError));
drawRuns().then(drawRun).catch(showError);
