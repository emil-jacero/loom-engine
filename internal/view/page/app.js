// The page of loom view. It only draws: the server folds the journal into
// the view document, and the page shows it. Every text from the store goes
// in as text, never as markup. The raw request and reply of a call load
// from api/bodies/{digest} only when a person asks for them. The run list
// reads api/runs again every two seconds; the run screen of a run that has
// not ended follows api/runs/{id}/stream until the event end.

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

// --- Times and numbers ---

// ms gives the milliseconds of a journal time. The kernel writes RFC 3339
// times with up to nine digits of a second; Date takes three.
function ms(t) {
  if (!t) return NaN;
  return Date.parse(t.replace(/(\.\d{3})\d+/, "$1"));
}

// clock gives a time since the start of a run. Within a run shorter than a
// minute it counts tenths of a second, else minutes and seconds.
function clock(d, span) {
  if (!Number.isFinite(d) || d < 0) d = 0;
  if (span < 2000) return `${(d / 1000).toFixed(2)}s`;
  if (span < 60000) return `${(d / 1000).toFixed(1)}s`;
  const s = Math.floor(d / 1000);
  const m = Math.floor(s / 60);
  return `${m}:${String(s % 60).padStart(2, "0")}`;
}

function duration(d) {
  if (!Number.isFinite(d) || d < 0) return "";
  if (d < 1000) return `${Math.round(d)} ms`;
  const s = d / 1000;
  if (s < 60) return `${s.toFixed(1)} s`;
  const m = Math.floor(s / 60);
  return `${m}m ${String(Math.floor(s % 60)).padStart(2, "0")}s`;
}

function count(n) {
  if (n >= 1e6) return `${(n / 1e6).toFixed(2)} M`;
  if (n >= 1e4) return `${(n / 1e3).toFixed(0)}k`;
  if (n >= 1e3) return `${(n / 1e3).toFixed(1)}k`;
  return String(n);
}

// usageTotal gives all the tokens of a usage as the model API gives it.
function usageTotal(u) {
  if (!u) return 0;
  return (u.input_tokens || 0) + (u.output_tokens || 0) + (u.cache_read_input_tokens || 0) + (u.cache_creation_input_tokens || 0);
}

function usageLine(u) {
  if (!u) return "";
  const parts = [];
  if (u.input_tokens !== undefined) parts.push(`in ${u.input_tokens}`);
  if (u.output_tokens !== undefined) parts.push(`out ${u.output_tokens}`);
  if (u.cache_read_input_tokens !== undefined) parts.push(`cache read ${u.cache_read_input_tokens}`);
  if (u.cache_creation_input_tokens !== undefined) parts.push(`cache write ${u.cache_creation_input_tokens}`);
  return parts.join(" · ");
}

function visitTokens(s) {
  let n = 0;
  for (const l of s.launches) for (const c of l.calls) n += usageTotal(c.usage);
  return n;
}

function visitCalls(s) {
  return s.launches.reduce((n, l) => n + l.calls.length, 0);
}

// --- The run list ---

// listEvery is how often the run list reads the store again.
const listEvery = 2000;

// list is the state of the run list screen: its timer, and the ids it
// showed last, so that a new run stands out once.
const list = { timer: 0, reading: false, seen: null };

// day gives a time of the store in UTC, as 21 Dec 10:39:05.
function day(t) {
  const d = new Date(ms(t));
  if (Number.isNaN(d.getTime())) return "";
  const mon = d.toLocaleString("en-GB", { month: "short", timeZone: "UTC" });
  const hms = [d.getUTCHours(), d.getUTCMinutes(), d.getUTCSeconds()].map((n) => String(n).padStart(2, "0")).join(":");
  return `${d.getUTCDate()} ${mon} ${hms}`;
}

// nowCell says where a run is: its current step, and what it waits for.
function nowCell(r) {
  const td = el("td", "now");
  switch (r.status) {
    case "ready":
      td.append(el("b", "", r.state), el("small", "", "waits for loom serve"));
      break;
    case "running":
      td.append(el("b", "", r.state), el("small", "", "running"));
      break;
    case "waiting": {
      td.append(el("b", "", r.state));
      const ask = el("span", "ask", "waits for you");
      ask.title = `loom answer ${r.id} <answer>, or loom open ${r.id}`;
      td.append(ask);
      break;
    }
    case "abandoned":
      td.append(el("span", "why", `ended at ${r.state}`));
      break;
    default:
      td.append(el("small", "", `last step ${r.state}`));
  }
  return td;
}

// runTime gives how long a run took, or has run so far: none for a run
// that waits for its first launch.
function runTime(r) {
  if (r.status === "ready") return "";
  return duration((ended(r.status) ? ms(r.updated) : Date.now()) - ms(r.started));
}

function runRow(r, fresh) {
  const href = "#run=" + encodeURIComponent(r.id);
  const tr = el("tr", fresh ? "fresh" : "");
  const id = el("a", "id", r.id);
  id.href = href;
  const cell = (cls, child) => {
    const td = el("td", cls);
    td.append(child);
    return td;
  };
  const started = cell("time", day(r.started));
  started.title = r.started;
  const updated = cell("time", day(r.updated));
  updated.title = r.updated;
  const st = el("span", "st " + r.status, r.status);
  tr.append(
    cell("", id),
    cell("wfcell", r.workflow),
    cell("", st),
    nowCell(r),
    started,
    updated,
    cell("num", runTime(r)),
  );
  tr.addEventListener("click", (ev) => {
    if (ev.target.closest("a")) return;
    location.hash = href;
  });
  return tr;
}

async function drawRuns() {
  const runs = await getJSON("api/runs");
  const body = $("runs");
  body.replaceChildren(...runs.map((r) => runRow(r, list.seen !== null && !list.seen.has(r.id))));
  list.seen = new Set(runs.map((r) => r.id));
  $("runs-empty").hidden = runs.length > 0;
  $("runtable").hidden = runs.length === 0;
}

// readRuns reads the run list once, and shows an error of the read until
// the next read works.
async function readRuns() {
  if (list.reading) return;
  list.reading = true;
  try {
    await drawRuns();
    $("error").hidden = true;
    $("runs-read").classList.remove("off");
  } catch (err) {
    showError(err);
    $("runs-read").classList.add("off");
  } finally {
    list.reading = false;
  }
}

function followList() {
  if (list.timer) return;
  list.timer = setInterval(readRuns, listEvery);
}

function stopList() {
  clearInterval(list.timer);
  list.timer = 0;
  list.seen = null;
}

// --- The run screen ---

// view is what the run screen shows: the document, the step visit and the
// call that a person picked, the tab of the detail panel, the bodies that
// a person has opened, and the stream of a run that has not ended.
const view = { doc: null, visit: -1, call: null, tab: "step", raw: "", bodies: new Map(), stream: null };

// stepState gives the state of a step visit for its dot: done, failed,
// waiting, running or none.
function stepState(s, run) {
  if (s.status === "waiting") return "waiting";
  if (s.kind === "gate" && s.answer) return "done";
  if (s.outcome === "done") return "done";
  if (s.outcome) return "failed";
  if (!s.ended) return run.status === "running" ? "running" : "";
  return "";
}

// visitNames gives each step visit its name in the lanes: the step id, and
// its visit number when the step ran more than once.
function visitNames(steps) {
  const total = {};
  for (const s of steps) total[s.id] = (total[s.id] || 0) + 1;
  const seen = {};
  return steps.map((s) => {
    seen[s.id] = (seen[s.id] || 0) + 1;
    return { name: total[s.id] > 1 ? `${s.id} ${seen[s.id]}` : s.id, visit: seen[s.id] };
  });
}

function findCall(at) {
  if (!at || !view.doc) return null;
  const s = view.doc.steps[at.visit];
  const l = s && s.launches[at.launch];
  return l ? l.calls[at.call] : null;
}

function drawHead(doc) {
  const r = doc.run;
  $("run-id").textContent = r.id;
  $("run-workflow").textContent = r.workflow;
  $("run-status").textContent = r.status;
  $("run-status").className = "st " + r.status;
  $("run-question").textContent = (r.input && r.input.question) || "";
  $("run-duration").textContent = duration(ms(r.updated) - ms(r.started)) || "0 ms";
  let tokens = 0;
  let calls = 0;
  for (const s of doc.steps) {
    tokens += visitTokens(s);
    calls += visitCalls(s);
  }
  $("run-tokens").textContent = count(tokens);
  $("run-calls").textContent = String(calls);
}

// drawLanes draws one lane per step visit, by time: a bar per launch, red
// for a failed launch, a hatched bar for a gate, and a tick per model call.
function drawLanes(doc) {
  const t0 = ms(doc.run.started);
  const t1 = Math.max(ms(doc.run.updated), t0);
  const span = t1 - t0;
  const at = (t) => (span > 0 && Number.isFinite(ms(t)) ? ((ms(t) - t0) / span) * 100 : 0);
  const bar = (track, cls, from, to) => {
    const b = el("i", "lb" + (cls ? " " + cls : ""));
    const left = at(from);
    const right = to ? at(to) : 100;
    // A bar with no end runs to the end of the lanes, and stays in sight
    // when it starts at the end.
    b.style.left = to ? `${left}%` : `min(${left}%, calc(100% - 8px))`;
    b.style.width = to ? `${Math.max(right - left, 0)}%` : "";
    if (!to) b.style.right = "0";
    track.append(b);
    return b;
  };

  const axis = $("axis");
  axis.replaceChildren();
  for (let i = 0; i <= 4; i++) {
    const s = el("span", "", clock((span * i) / 4, span));
    s.style.left = `${i * 25}%`;
    if (i === 4) s.style.transform = "translateX(-100%)";
    axis.append(s);
  }

  const rows = $("lanerows");
  rows.replaceChildren();
  const names = visitNames(doc.steps);
  doc.steps.forEach((s, i) => {
    const lane = el("div", "lane");
    lane.dataset.visit = String(i);
    lane.addEventListener("click", () => pickVisit(i, true));
    const track = el("div", "track");
    if (s.kind === "gate") {
      const b = bar(track, "gate", s.started, s.ended);
      b.title = s.status === "waiting" ? `${s.id} waits for an answer` : `${s.id} answered ${s.answer}`;
    } else {
      for (const l of s.launches) {
        const b = bar(track, l.status === "failed" ? "fail" : l.ended ? "" : "open", l.started, l.ended);
        b.title = `launch ${l.launch}${l.status ? ": " + l.status : ""}`;
        for (const c of l.calls) {
          const tick = el("i", "tick");
          tick.style.left = `${at(c.started)}%`;
          track.append(tick);
        }
      }
    }
    lane.append(el("span", "ln", names[i].name), track);
    rows.append(lane);
  });
  if (doc.steps.length === 0) rows.append(el("p", "note", "No step has started yet."));
}

// drawTree draws the steps tree: a row per step visit, and under an agent
// step a row per launch.
function drawTree(doc) {
  const rows = $("treerows");
  rows.replaceChildren();
  const names = visitNames(doc.steps);
  doc.steps.forEach((s, i) => {
    const row = el("button", "nrow");
    row.type = "button";
    row.dataset.visit = String(i);
    row.append(el("span", "dot " + stepState(s, doc.run)), el("span", "nm", s.id));
    row.append(el("span", "kd", names[i].visit > 1 ? `${s.kind} visit ${names[i].visit}` : s.kind));
    if (s.kind === "gate") {
      if (s.answer) row.append(el("span", "ans", s.answer));
      else if (s.status === "waiting") row.append(el("span", "ans waiting", "waiting"));
    } else if (s.outcome && s.outcome !== "done") {
      row.append(el("span", "bad", s.outcome));
    }
    const right = [];
    const d = s.status === "waiting" ? "" : duration(ms(s.ended || doc.run.updated) - ms(s.started));
    if (d) right.push(d);
    const tk = visitTokens(s);
    if (tk) right.push(count(tk));
    row.append(el("span", "rt", right.join(" · ")));
    row.addEventListener("click", () => pickVisit(i, true));
    rows.append(row);
    if (s.kind === "gate") return;
    s.launches.forEach((l, li) => {
      const lr = el("button", "nrow l1");
      lr.type = "button";
      lr.append(el("span", "dot " + (l.status === "failed" ? "failed" : l.status === "done" ? "done" : l.ended ? "" : stepState(s, doc.run))));
      lr.append(el("span", "", `launch ${l.launch}`));
      if (l.status === "failed") lr.append(el("span", "bad", "failed, retried"));
      else if (l.status && l.status !== "done") lr.append(el("span", "bad", l.status));
      lr.append(el("span", "rt", l.calls.length === 1 ? "1 call" : `${l.calls.length} calls`));
      lr.addEventListener("click", () => {
        pickVisit(i, false);
        const target = document.getElementById(`launch-${i}-${li}`);
        if (target) target.scrollIntoView({ block: "start" });
      });
      rows.append(lr);
    });
  });
}

// --- The feed ---

function offset(doc, t) {
  return "+" + clock(ms(t) - ms(doc.run.started), ms(doc.run.updated) - ms(doc.run.started));
}

function row(cls, time, doc) {
  const r = el("div", "row " + cls);
  r.append(el("span", "tm", time ? offset(doc, time) : ""));
  return r;
}

function drawCall(doc, s, l, c, at) {
  const r = row("call " + (c.status || ""), c.started, doc);
  r.dataset.call = `${at.visit}-${at.launch}-${at.call}`;
  const hd = el("div", "hd");
  hd.append(el("b", "", `call ${at.call + 1}`), el("span", "pth", `${s.id} · launch ${l.launch} · ${c.id}`));
  if (c.status) hd.append(el("span", "stop " + c.status, c.status));
  if (c.stop_reason) hd.append(el("span", "stop " + c.stop_reason, c.stop_reason));
  const raw = el("button", "btn rawbtn", "Raw");
  raw.type = "button";
  raw.addEventListener("click", (ev) => {
    ev.stopPropagation();
    pickCall(at, "request");
  });
  hd.append(raw);
  r.append(hd);

  const nums = [c.model];
  if (c.duration_ms) nums.push(duration(c.duration_ms));
  const u = usageLine(c.usage);
  if (u) nums.push(u);
  if (c.http_status) nums.push(`HTTP ${c.http_status}`);
  const line = el("div", "nums", nums.join(" · "));
  if (c.request_id) line.append(document.createTextNode(" · "), el("span", "rid", c.request_id));
  r.append(line);

  if (c.status === "open") r.append(el("div", "blk note", "Open: the call waits for its reply."));
  if (c.status === "cut") r.append(el("div", "blk err", "Cut off: the call got no reply that the kernel recorded."));
  if (c.thinking.length > 0) {
    const d = el("details", "blk think");
    const words = c.thinking.reduce((n, th) => n + (th.text ? th.text.split(/\s+/).filter(Boolean).length : 0), 0);
    d.append(el("summary", "", `Thinking · ${c.thinking.length} block${c.thinking.length === 1 ? "" : "s"}, ${words} words`));
    for (const th of c.thinking) d.append(el("p", "", th.redacted ? "(redacted)" : th.text));
    d.addEventListener("click", (ev) => ev.stopPropagation());
    r.append(d);
  }
  for (const text of c.text) r.append(el("p", "blk txt", text));
  for (const tc of c.tool_calls) {
    const box = el("div", "blk tool");
    box.append(el("div", "lab", `Tool call: ${tc.name}`), el("pre", "", JSON.stringify(tc.input, null, 2)));
    r.append(box);
  }
  r.addEventListener("click", () => pickCall(at, ""));
  return r;
}

function drawFeed(doc) {
  const feed = $("feed");
  feed.replaceChildren();
  const names = visitNames(doc.steps);
  doc.steps.forEach((s, i) => {
    const sec = el("section", "visit");
    sec.id = `visit-${i}`;
    if (s.kind === "gate") {
      const r = row("gate", s.ended || s.started, doc);
      const hd = el("div", "hd");
      hd.append(el("b", "", names[i].name), el("span", "pth", "gate"));
      if (s.answer) {
        hd.append(el("span", "ans", s.answer));
        hd.append(el("span", "pth", s.method ? `answered by ${s.method}` : "answered"));
      } else if (s.status === "waiting") {
        hd.append(el("span", "ans waiting", "waiting"));
        hd.append(el("span", "pth", `answers: ${(s.answers || []).join(", ")}`));
      }
      r.append(hd);
      r.addEventListener("click", () => pickVisit(i, false));
      sec.append(r);
      feed.append(sec);
      return;
    }
    s.launches.forEach((l, li) => {
      const at = { visit: i };
      const head = row("flow", l.started, doc);
      head.id = `launch-${i}-${li}`;
      head.dataset.visit = String(i);
      const hd = el("div", "hd");
      hd.append(el("b", "", names[i].name), el("span", "pth", `${s.kind} · launch ${l.launch} started`));
      head.append(hd);
      head.addEventListener("click", () => pickVisit(i, false));
      sec.append(head);
      l.calls.forEach((c, ci) => sec.append(drawCall(doc, s, l, c, { ...at, launch: li, call: ci })));
      if (l.status === "failed") {
        const r = row("retry", l.ended, doc);
        const hd2 = el("div", "hd");
        hd2.append(el("b", "", `launch ${l.launch} failed`), el("span", "pth", "loom.retry"));
        r.append(hd2, el("div", "blk err", l.reason || "no reason recorded"));
        sec.append(r);
      }
    });
    if (s.ended) {
      const r = row(s.outcome === "done" ? "flow" : "retry", s.ended, doc);
      const hd = el("div", "hd");
      hd.append(el("b", "", names[i].name), el("span", "pth", `ended ${s.outcome || ""}`));
      r.append(hd);
      if (s.error) r.append(el("div", "blk err", s.error));
      sec.append(r);
    }
    feed.append(sec);
  });
  const end = doc.events.length > 0 ? doc.events[doc.events.length - 1] : null;
  if (end && end.event === "loom.run.end") {
    const r = row(doc.run.status === "delivered" ? "flow" : "retry", end.time, doc);
    const hd = el("div", "hd");
    hd.append(el("b", "", end.label));
    r.append(hd);
    feed.append(r);
  }
  if (doc.steps.length === 0) feed.append(el("p", "note", "The journal holds no step yet."));
}

// --- The detail panel ---

function kv(pairs) {
  const dl = el("dl", "kv");
  for (const [k, v] of pairs) {
    if (v === undefined || v === null || v === "") continue;
    dl.append(el("dt", "", k), el("dd", "", v));
  }
  return dl;
}

function drawStepDetail(body, doc) {
  const s = doc.steps[view.visit];
  if (!s) {
    body.append(el("h2", "", doc.run.id));
    body.append(kv([
      ["Workflow", doc.run.workflow],
      ["Status", doc.run.status],
      ["Current step", doc.run.state],
      ["Started", doc.run.started],
      ["Last entry", doc.run.updated],
      ["Question", doc.run.input && doc.run.input.question],
    ]));
    body.append(el("p", "note", "Pick a step in the tree or the lanes, or a model call in the feed."));
    return;
  }
  const names = visitNames(doc.steps);
  body.append(el("h2", "", names[view.visit].name));
  body.append(kv([
    ["Kind", s.kind],
    ["Visit", String(names[view.visit].visit)],
    ["Status", s.status],
    ["Outcome", s.outcome],
    ["Error", s.error],
    ["Answers", s.answers && s.answers.join(", ")],
    ["Answer", s.answer],
    ["Method", s.method],
    ["Started", s.started],
    ["Ended", s.ended],
    ["Duration", s.ended ? duration(ms(s.ended) - ms(s.started)) : ""],
    ["Tokens", visitTokens(s) ? count(visitTokens(s)) : ""],
  ]));
  if (s.kind === "gate") return;
  body.append(el("h3", "", "Launches"));
  const ul = el("ul", "launches");
  for (const l of s.launches) {
    const li = el("li");
    li.append(el("b", "", `launch ${l.launch}`), document.createTextNode(` · ${l.status || "open"} · ${l.calls.length} calls`));
    if (l.reason) li.append(el("small", "bad", l.reason));
    li.append(el("small", "", `${l.started}${l.ended ? " to " + l.ended : ""}`));
    ul.append(li);
  }
  body.append(ul);
}

// body loads a raw body once, by its digest.
function loadBody(digest) {
  if (!view.bodies.has(digest)) {
    const p = fetch("api/bodies/" + encodeURIComponent(digest)).then(async (resp) => {
      if (!resp.ok) throw new Error(`${resp.status} ${(await resp.text()).trim()}`);
      return resp.text();
    });
    view.bodies.set(digest, p);
    p.catch(() => view.bodies.delete(digest));
  }
  return view.bodies.get(digest);
}

function drawCallDetail(body, doc) {
  const c = findCall(view.call);
  if (!c) {
    body.append(el("p", "note", "Pick a model call in the feed, or press Raw on one, to see its raw request and reply."));
    return;
  }
  const s = doc.steps[view.call.visit];
  const l = s.launches[view.call.launch];
  body.append(el("h2", "", `${s.id}, launch ${l.launch}, call ${view.call.call + 1}`));
  body.append(kv([
    ["Call", c.id],
    ["Status", c.status],
    ["Model", c.model],
    ["Stream", c.stream ? "yes" : "no"],
    ["Started", c.started],
    ["Duration", c.duration_ms ? duration(c.duration_ms) : ""],
    ["HTTP status", c.http_status ? String(c.http_status) : ""],
    ["Request id", c.request_id],
    ["Stop reason", c.stop_reason],
    ["Usage", usageLine(c.usage)],
  ]));

  const sub = el("div", "sub");
  const pane = el("div", "");
  const parts = [
    ["request", "Request body", c.request],
    ["reply", "Reply", c.reply],
  ];
  for (const [key, label, ref] of parts) {
    const b = el("button", "btn", label);
    b.type = "button";
    b.setAttribute("aria-pressed", String(view.raw === key));
    b.disabled = !ref;
    b.addEventListener("click", () => {
      view.raw = key;
      drawDetail();
    });
    sub.append(b);
  }
  body.append(el("h3", "", "Raw call"), sub, pane);

  const shown = parts.find((p) => p[0] === view.raw);
  if (!shown) {
    if (!c.reply) pane.append(el("p", "note", c.status === "open" ? "The reply has not come yet." : "No reply body was stored."));
    pane.append(el("p", "note", "The raw bodies load only when you open them."));
    return;
  }
  const ref = shown[2];
  if (!ref) {
    pane.append(el("p", "note", "No body was stored."));
    return;
  }
  pane.append(el("p", "meta", `${shown[1]} as the kernel's model proxy passed it on, byte for byte. ${ref.size} bytes, stored as sha256:${ref.digest}.`));
  const pre = el("pre", "code", "Loading...");
  pane.append(pre);
  loadBody(ref.digest).then(
    (text) => { pre.textContent = text; },
    (err) => { pre.textContent = `The body did not load: ${err.message}`; pre.classList.add("err"); },
  );
}

function drawDetail() {
  const doc = view.doc;
  if (!doc) return;
  $("tab-step").setAttribute("aria-selected", String(view.tab === "step"));
  $("tab-call").setAttribute("aria-selected", String(view.tab === "call"));
  const body = $("dbody");
  body.replaceChildren();
  if (view.tab === "call") drawCallDetail(body, doc);
  else drawStepDetail(body, doc);
}

// --- Picking ---

function redraw() {
  drawLanes(view.doc);
  drawTree(view.doc);
  drawFeed(view.doc);
  mark();
  drawDetail();
}

// mark shows what a person picked in the lanes, the tree and the feed,
// with no new drawing, so that an opened fold stays open.
function mark() {
  const visit = view.call === null ? view.visit : -1;
  for (const e of document.querySelectorAll(".lane[data-visit]")) e.classList.toggle("sel", Number(e.dataset.visit) === view.visit);
  for (const e of document.querySelectorAll(".nrow[data-visit], .row.flow[data-visit]")) e.classList.toggle("sel", Number(e.dataset.visit) === visit);
  const call = view.call ? `${view.call.visit}-${view.call.launch}-${view.call.call}` : "";
  for (const e of document.querySelectorAll(".row.call[data-call]")) e.classList.toggle("picked", e.dataset.call === call);
}

function pickVisit(i, scroll) {
  view.visit = i;
  view.call = null;
  view.raw = "";
  view.tab = "step";
  mark();
  drawDetail();
  if (scroll) {
    const target = document.getElementById(`visit-${i}`);
    if (target) target.scrollIntoView({ block: "start" });
  }
}

// pickCall shows a call in the detail panel. raw names the body to open
// at once, when the person pressed Raw.
function pickCall(at, raw) {
  view.visit = at.visit;
  view.call = at;
  view.raw = raw;
  view.tab = "call";
  mark();
  drawDetail();
}

$("tab-step").addEventListener("click", () => {
  view.tab = "step";
  drawDetail();
});
$("tab-call").addEventListener("click", () => {
  view.tab = "call";
  drawDetail();
});

// --- Following a live run ---

// ended reports whether a run of the status has ended.
function ended(status) {
  return status === "delivered" || status === "abandoned";
}

// show draws a document of the run on the screen. A later document of the
// same run keeps what a person picked, the folds they opened and where
// each column was scrolled; a column scrolled to its end stays at its end,
// so that a new call comes into sight.
function show(doc) {
  const same = view.doc && view.doc.run.id === doc.run.id;
  if (!same) Object.assign(view, { visit: -1, call: null, tab: "step", raw: "" });
  const cols = ["feed", "tree", "lanes", "detail"].map((id) => {
    const e = $(id);
    return { e, top: e.scrollTop, end: e.scrollTop + e.clientHeight >= e.scrollHeight - 4 };
  });
  const open = new Set();
  if (same) for (const d of document.querySelectorAll("#feed .row.call[data-call] details[open]")) open.add(d.closest(".row").dataset.call);
  view.doc = doc;
  drawHead(doc);
  redraw();
  for (const d of document.querySelectorAll("#feed .row.call[data-call] details")) {
    if (open.has(d.closest(".row").dataset.call)) d.open = true;
  }
  if (same) for (const c of cols) c.e.scrollTop = c.end && c.e.id === "feed" ? c.e.scrollHeight : c.top;
  $("run-live").hidden = !view.stream;
}

// follow opens the stream of a run that has not ended. Each event doc
// draws the run again; the event end closes the stream, and the page
// follows the run no more.
function follow(id) {
  unfollow();
  const es = new EventSource("api/runs/" + encodeURIComponent(id) + "/stream");
  view.stream = es;
  $("run-live").hidden = false;
  $("run-live").classList.remove("off");
  es.addEventListener("doc", (ev) => {
    if (view.stream !== es) return;
    try {
      show(JSON.parse(ev.data));
    } catch (err) {
      showError(err);
    }
  });
  es.addEventListener("end", () => {
    if (view.stream !== es) return;
    unfollow();
  });
  // The browser opens a stream that broke again by itself; until it
  // does, the mark shows that the page does not follow.
  es.addEventListener("error", () => {
    if (view.stream !== es) return;
    if (es.readyState === EventSource.CLOSED) unfollow();
    else $("run-live").classList.add("off");
  });
  es.addEventListener("open", () => {
    if (view.stream === es) $("run-live").classList.remove("off");
  });
}

function unfollow() {
  if (view.stream) view.stream.close();
  view.stream = null;
  $("run-live").hidden = true;
}

async function route() {
  const id = selected();
  $("error").hidden = true;
  $("list").hidden = id !== "";
  $("run").hidden = id === "";
  unfollow();
  if (!id) {
    view.doc = null;
    followList();
    await readRuns();
    return;
  }
  stopList();
  const doc = await getJSON("api/runs/" + encodeURIComponent(id));
  if (selected() !== id) return; // the person went elsewhere meanwhile
  show(doc);
  if (!ended(doc.run.status)) follow(id);
}

window.addEventListener("hashchange", () => route().catch(showError));
route().catch(showError);
