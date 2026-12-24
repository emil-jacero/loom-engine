// The page of loom view. It only draws: the server folds the journal into
// the view document, and the page shows it. Every text from the store or
// from a workflow manifest goes in as text, never as markup. The raw request and reply of a call load
// from api/bodies/{digest} only when a person asks for them. The run list
// reads api/runs again every two seconds; the run screen of a run that has
// not ended follows api/runs/{id}/stream until the event end. The replay
// asks api/runs/{id}?at=<seq> for the document after each entry, in the
// order of the journal; the page only times the steps. The sizes of the
// panels, the hidden panels and the view of the lanes live in memory only.
// A viewer on an address that is not loopback prints a URL with ?token=: the
// page keeps the token in the sessionStorage of its tab, takes it off the
// address bar, and sends it as Authorization: Bearer with each request to
// api/..., and as ?token= on the stream, which a browser opens with no header.
// The workflow list reads api/workflows, and the workflow drawing draws the
// shapes and lines that api/workflows/{name}/drawing has placed. The Start
// screen sends a start to POST api/runs, which queues the run as loom start
// does; the new run opens, and a refusal shows the message of loom start.
// The Abandon button in the header of a run that the run document gives as
// abandonable (a ready, running, waiting or inside run) opens
// a confirm dialog that names the run and takes an optional reason; only
// its confirm sends POST api/runs/{id}/abandon, which ends the run or gives
// a running run its stop request as loom abandon does, and a refusal shows
// its message in the dialog. A stopping run shows the note that loom serve
// ends it, and no Abandon button. The header of a run that a person ended
// shows who asked, cli or viewer, and the reason. A gate that the run
// waits at shows its gate kind, and, while the run as it is now still
// waits there, an input for each field of a form, a comment box and a button
// for each answer: a button opens a
// confirm dialog that names the answer, and only its confirm sends POST
// api/runs/{id}/answer, with the fields of a form, which answers the gate as
// loom answer does with the
// method viewer; a refusal shows its message in the dialog. A waiting
// review also shows the text of each artifact that it shows, as plain text
// in a scrollable block, and, when it has a page, a button that opens the
// review page in a new tab: it sends POST api/runs/{id}/page, which starts
// the page as loom open does (or gives the page that is open), and the tab
// goes to the address that the answer names, on the host of the viewer; a
// refusal shows its message by the button. A replay of a
// run that no longer waits shows no controls. Start again opens the
// Start screen filled with the run's workflow, question, prompt and memory,
// from the run document; it queues nothing until the person presses Start
// there. A run whose workflow folder is not in the workflow list cannot be
// started again from the viewer, and its button says so. The inner runs of a
// run stand below it in the run list, and below the step that started them on
// its run screen, each with a link; the header of an inner run links back. The
// Start screen has a box for each optional gate of the workflow: a gate that
// is not ticked is switched off for the run.

const $ = (id) => document.getElementById(id);

// The token of a viewer that is not on a loopback address. The URL that
// loom view printed holds it as ?token=: the page keeps it in the
// sessionStorage of its tab, which no other tab and no other port reads,
// and takes it off the address bar. On a loopback address there is no token.
const tokenKey = "loom_view_token";
(() => {
  const url = new URL(location.href);
  const t = url.searchParams.get("token");
  if (t === null) return;
  if (t) sessionStorage.setItem(tokenKey, t);
  url.searchParams.delete("token");
  history.replaceState(null, "", url.pathname + url.search + url.hash);
})();

// apiFetch is the one fetch of the page to api/...: it sends the token, when
// one is kept, in the header Authorization: Bearer. A 401 answer shows that
// the URL that loom view printed is to be opened.
async function apiFetch(path, init = {}) {
  const t = sessionStorage.getItem(tokenKey);
  const headers = new Headers(init.headers || {});
  if (t) headers.set("Authorization", "Bearer " + t);
  const resp = await fetch(path, { ...init, headers });
  if (resp.status === 401) showError("The viewer refused the request: open the URL that loom view printed, with its token.");
  return resp;
}

// streamURL gives the address of an event stream: a browser stream sends no
// header, so the token goes in the query.
function streamURL(path) {
  const t = sessionStorage.getItem(tokenKey);
  return t ? path + "?token=" + encodeURIComponent(t) : path;
}

// el makes an element with a class and a text.
function el(tag, cls, text) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text !== undefined && text !== null) e.textContent = String(text);
  return e;
}

// refusal gives the sentence of an answer that is an error: the API answers
// {"error": <sentence>}, and anything else is shown as it is.
async function refusal(resp) {
  const text = (await resp.text()).trim();
  try {
    return JSON.parse(text).error || text;
  } catch {
    return text;
  }
}

async function getJSON(path) {
  const resp = await apiFetch(path, { headers: { Accept: "application/json" } });
  if (!resp.ok) throw new Error(`${path}: ${resp.status} ${await refusal(resp)}`);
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
    case "inside":
      td.append(el("b", "", r.state), el("small", "", "waits for its inner runs"));
      break;
    case "stopping":
      td.append(el("b", "", r.state), el("small", "", "stopping, loom serve ends it"));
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
  if (r.depth) {
    tr.classList.add("inner");
    tr.style.setProperty("--depth", r.depth);
    id.title = "a run inside the run above it";
  }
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
  const wf = cell("wfcell", r.workflow);
  if (r.about) wf.append(el("div", "itm", r.about));
  tr.append(
    cell("", id),
    wf,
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
const view = { doc: null, visit: -1, call: null, tab: "step", raw: "", bodies: new Map(), stream: null, whole: null };

// replay is the state of the replay: the seq of the entry whose document
// the screen shows, or null for the whole run as it is now; whether it
// plays; its timer; and the number of the last document it asked for, so
// that an answer that comes late is dropped.
const replay = { at: null, playing: false, timer: 0, ask: 0 };

// frameEvery is how long the replay shows each entry when it plays.
const frameEvery = 700;

// endedWell says whether a step came to an end that is no fault: it did its
// work, it asks a person, or it hands the case up. Whether the run goes on
// from there is the workflow's to say, and the end of the run shows it.
function endedWell(s) {
  return !s.error && ["done", "ask", "escalate"].includes(s.outcome);
}

// stepState gives the state of a step visit for its dot: done, failed,
// waiting, running or none. Whether a visit runs comes from the run
// document, which gives it as running.
function stepState(s) {
  if (endedWell(s)) return "done";
  if (s.status === "waiting") return "waiting";
  if (s.kind === "gate" && s.answer) return "done";
  if (s.outcome) return "failed";
  return s.running ? "running" : "";
}

// visitNames gives each step visit its name in the lanes: the step id, and
// its visit number when the step ran more than once. A run that goes on from
// an earlier one counts on from there.
function visitNames(steps) {
  const more = new Set(steps.filter((s) => s.visit > 1).map((s) => s.id));
  return steps.map((s) => ({ name: more.has(s.id) ? `${s.id} ${s.visit}` : s.id, visit: s.visit }));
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
  $("run-wait").hidden = r.status !== "ready";
  $("run-stop").hidden = r.status !== "stopping";
  // The button goes by the run as it is now, also while a replay shows an
  // earlier entry.
  const now = (view.whole || doc).run;
  $("run-abandon").hidden = !now.abandonable;
  drawRunEnd(r.end);
  drawAgain(now);
  const parent = $("run-parent");
  parent.hidden = !r.parent;
  if (r.parent) {
    parent.textContent = `inside ${r.parent.run}, step ${r.parent.step}`;
    parent.href = "#run=" + encodeURIComponent(r.parent.run);
  }
  drawGoesOn(r);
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

// drawLanes draws the lanes in the view that a person picked: by time or
// by tokens.
function drawLanes(doc) {
  if (layout.lanes === "tokens") drawTokenLanes(doc);
  else drawTimeLanes(doc);
}

// laneRow makes the lane of the step visit i, with its name and its track.
function laneRow(name, i, track) {
  const lane = el("div", "lane");
  if (i >= 0) {
    lane.dataset.visit = String(i);
    lane.addEventListener("click", () => pickVisit(i, true));
  }
  lane.append(el("span", "ln", name), track);
  return lane;
}

// evClass gives the class of the mark of a journal entry in the lanes.
function evClass(event) {
  if (event.startsWith("loom.model_call.")) return "ev call";
  if (event === "loom.retry") return "ev retry";
  if (event === "loom.gate.answer") return "ev gate";
  return "ev";
}

// drawTimeLanes draws a lane of the journal entries, a mark for each, and
// one lane per step visit, by time: a bar per launch, red for a failed
// launch, a hatched bar for a gate, and a tick per model call. In a replay
// the axis is that of the whole run, so that each step of the replay adds
// to the lanes, and a line marks the time of the entry shown.
function drawTimeLanes(doc) {
  const whole = replay.at !== null && view.whole ? view.whole : doc;
  const t0 = ms(whole.run.started);
  const t1 = Math.max(ms(whole.run.updated), t0);
  const now = Math.max(ms(doc.run.updated), t0);
  const span = t1 - t0;
  const at = (t) => (span > 0 && Number.isFinite(ms(t)) ? ((ms(t) - t0) / span) * 100 : 0);
  const atNow = span > 0 ? ((now - t0) / span) * 100 : 100;
  const bar = (track, cls, from, to) => {
    const b = el("i", "lb" + (cls ? " " + cls : ""));
    const left = at(from);
    // A bar with no end runs to the time of the last entry, and stays in
    // sight when it starts there.
    const right = to ? at(to) : atNow;
    b.style.left = to ? `${left}%` : `min(${left}%, calc(${atNow}% - 5px))`;
    b.style.width = `${Math.max(right - left, 0)}%`;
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
  const box = el("div", "lanesbox");
  const journal = el("div", "track");
  for (const e of doc.events) {
    const m = el("i", evClass(e.event));
    m.style.left = `${at(e.time)}%`;
    m.dataset.seq = String(e.seq);
    m.title = `${e.seq}: ${e.label}`;
    journal.append(m);
  }
  box.append(laneRow("journal", -1, journal));
  const names = visitNames(doc.steps);
  doc.steps.forEach((s, i) => {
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
    box.append(laneRow(names[i].name, i, track));
  });
  if (replay.at !== null) {
    const head = el("span", "playhead");
    head.style.left = `calc(120px + (100% - 120px) * ${atNow / 100})`;
    box.append(head);
  }
  rows.append(box);
  if (doc.steps.length === 0) rows.append(el("p", "note", "No step has started yet."));
}

// drawTokenLanes draws one lane per step visit, by tokens: a bar per
// launch, as long as the tokens its model calls used, red for a failed
// launch, and the sum of the visit beside it.
function drawTokenLanes(doc) {
  const per = doc.steps.map((s) => s.launches.map((l) => ({ l, n: l.calls.reduce((n, c) => n + usageTotal(c.usage), 0) })));
  const max = Math.max(1, ...per.map((ls) => ls.reduce((n, p) => n + p.n, 0)));
  // The bars take at most this share of the track, to leave room for
  // the sum.
  const room = 88;

  const axis = $("axis");
  axis.replaceChildren();
  for (let i = 0; i <= 4; i++) {
    const s = el("span", "", count(Math.round((max * i) / 4)));
    s.style.left = `${(i * room) / 4}%`;
    if (i === 0) s.style.transform = "none";
    axis.append(s);
  }

  const rows = $("lanerows");
  rows.replaceChildren();
  const box = el("div", "lanesbox");
  const names = visitNames(doc.steps);
  doc.steps.forEach((s, i) => {
    const track = el("div", "track");
    let x = 0;
    for (const p of per[i]) {
      if (!p.n) continue;
      const w = (room * p.n) / max;
      const b = el("i", "lb" + (p.l.status === "failed" ? " fail" : ""));
      b.style.left = `${x}%`;
      b.style.width = `${w}%`;
      b.title = `launch ${p.l.launch}: ${p.n} tokens`;
      track.append(b);
      x += w;
    }
    const total = per[i].reduce((n, p) => n + p.n, 0);
    const sum = el("span", "tkn", s.kind === "gate" ? "a gate: no model call" : total ? count(total) : "no tokens");
    sum.style.left = x > 0 ? `calc(${x}% + 6px)` : "0";
    track.append(sum);
    box.append(laneRow(names[i].name, i, track));
  });
  rows.append(box);
  if (doc.steps.length === 0) rows.append(el("p", "note", "No step has started yet."));
}

// innerDot gives the dot of an inner run: as for a step visit.
function innerDot(r) {
  if (r.status === "delivered") return "done";
  if (r.status === "abandoned") return "failed";
  if (r.status === "waiting") return "waiting";
  return r.run && r.status && r.status !== "ready" ? "running" : "";
}

// innerText says where an inner run is. A replay does not know.
function innerText(r) {
  if (!r.run) return r.status || "not started yet";
  if (!r.status) return "started";
  if (r.status === "waiting") return `waits for you at ${r.state}`;
  return ended(r.status) ? r.status : `${r.status} at ${r.state}`;
}

// innerRows gives a row for each inner run of a visit, with a link to it. A
// short row, for the narrow tree, has its status alone and no id.
function innerRows(s, cls, short) {
  return (s.inner || []).map((r) => {
    const n = el(r.run ? "a" : "div", cls);
    if (r.run) n.href = "#run=" + encodeURIComponent(r.run);
    n.append(el("span", "dot " + innerDot(r)), el("span", "itm", r.about || `item ${r.item}`));
    n.append(el("span", r.status === "abandoned" ? "bad" : r.status === "waiting" ? "ans waiting" : "kd", short ? r.status || (r.run ? "" : "not started") : innerText(r)));
    if (!short) n.append(el("span", "rt", r.run || ""));
    n.title = [r.about, innerText(r), r.run].filter(Boolean).join(", ");
    return n;
  });
}

// drawTree draws the steps tree: a row per step visit, and under an agent
// step a row per launch. Under a workflow step it draws its inner runs.
function drawTree(doc) {
  const rows = $("treerows");
  rows.replaceChildren();
  const names = visitNames(doc.steps);
  doc.steps.forEach((s, i) => {
    const row = el("button", "nrow");
    row.type = "button";
    row.dataset.visit = String(i);
    row.append(el("span", "dot " + stepState(s)), el("span", "nm", s.id));
    row.append(el("span", "kd", names[i].visit > 1 ? `${s.kind} visit ${names[i].visit}` : s.kind));
    if (s.kind === "gate") {
      if (s.answer) row.append(el("span", "ans", s.answer));
      else if (s.status === "waiting") row.append(el("span", "ans waiting", "waiting"));
    } else if (s.outcome && s.outcome !== "done") {
      row.append(el("span", endedWell(s) ? "kd" : "bad", s.outcome));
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
    if (s.kind === "workflow") {
      rows.append(...innerRows(s, "nrow l1 inrun", true));
      return;
    }
    s.launches.forEach((l, li) => {
      const lr = el("button", "nrow l1");
      lr.type = "button";
      lr.append(el("span", "dot " + (l.status === "failed" ? "failed" : l.status === "done" ? "done" : l.ended ? "" : stepState(s))));
      lr.append(el("span", "", `launch ${l.launch}`));
      if (l.status === "failed") lr.append(el("span", "bad", "failed, retried"));
      else if (l.status && l.status !== "done") lr.append(el("span", endedWell({ outcome: l.status }) ? "kd" : "bad", l.status));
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
  for (const t of doc.taken || []) feed.append(takenRow(t));
  const names = visitNames(doc.steps);
  doc.steps.forEach((s, i) => {
    const sec = el("section", "visit");
    sec.id = `visit-${i}`;
    if (s.kind === "gate") {
      const r = row("gate", s.ended || s.started, doc);
      const hd = el("div", "hd");
      hd.append(el("b", "", names[i].name), el("span", "pth", s.gate_kind ? `${s.gate_kind} gate` : "gate"));
      if (s.answer) {
        hd.append(el("span", "ans", s.answer));
        hd.append(el("span", "pth", s.method === "off" ? "switched off for this run" : s.method ? `answered by ${s.method}` : "answered"));
      } else if (s.status === "waiting") {
        hd.append(el("span", "ans waiting", "waiting"));
        hd.append(el("span", "pth", `answers: ${(s.answers || []).join(", ")}`));
      }
      if (s.ended) hd.append(...goOnButton(s.id, s.visit));
      r.append(hd);
      r.addEventListener("click", () => pickVisit(i, false));
      sec.append(r);
      const controls = i === doc.steps.length - 1 ? gateControls(doc, s) : null;
      if (controls) sec.append(controls);
      feed.append(sec);
      return;
    }
    s.launches.forEach((l, li) => {
      if (l.asked) sec.append(askedRow(doc, l.asked));
      const at = { visit: i };
      const head = row("flow", l.started, doc);
      head.id = `launch-${i}-${li}`;
      head.dataset.visit = String(i);
      const hd = el("div", "hd");
      hd.append(el("b", "", names[i].name), el("span", "pth", s.kind === "workflow" ? "workflow · its inner runs" : `${s.kind} · launch ${l.launch} started`));
      head.append(hd);
      head.addEventListener("click", () => pickVisit(i, false));
      if (s.kind === "workflow") head.append(...innerRows(s, "blk inrun"));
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
      const r = row(endedWell(s) ? "flow" : "retry", s.ended, doc);
      const hd = el("div", "hd");
      hd.append(el("b", "", names[i].name), el("span", "pth", `ended ${s.outcome || ""}`), ...goOnButton(s.id, s.visit));
      r.append(hd);
      if (s.error) r.append(el("div", "blk err", s.error));
      if (s.says) r.append(el("p", "blk txt", s.says));
      sec.append(r);
    }
    feed.append(sec);
  });
  if (doc.asked && doc.run.status !== "waiting") feed.append(askedRow(doc, doc.asked));
  const end = doc.events.length > 0 ? doc.events[doc.events.length - 1] : null;
  if (end && end.event === "loom.run.end") {
    const r = row(doc.run.status === "delivered" ? "flow" : "retry", end.time, doc);
    const hd = el("div", "hd");
    hd.append(el("b", "", end.label));
    // The visit in which a person ended the run has no end of its own to press.
    const last = doc.steps[doc.steps.length - 1];
    if (doc.run.state && (!last || !last.ended || last.id !== doc.run.state)) {
      hd.append(el("span", "pth", `at ${doc.run.state}`), ...goOnButton(doc.run.state, 0));
    }
    r.append(hd);
    feed.append(r);
  }
  if (doc.steps.length === 0 && doc.run.status === "ready") {
    feed.append(el("p", "note queued", "The run is queued: it waits for loom serve, which runs it. Nothing runs and nothing is spent until then."));
  } else if (doc.steps.length === 0 && !doc.asked && !doc.taken) feed.append(el("p", "note", "The journal holds no step yet."));
}

// askedRow is the question whether a step may change something outside, with
// what a person said.
function askedRow(doc, a) {
  const r = row("gate", a.time, doc);
  const hd = el("div", "hd");
  hd.append(el("b", "", a.step), el("span", "pth", "may it change something outside?"));
  if (a.answer) hd.append(el("span", "ans", a.answer), el("span", "pth", a.method ? `answered by ${a.method}` : "answered"));
  else hd.append(el("span", "pth", "nobody allowed it"));
  r.append(hd);
  if (a.comment) r.append(el("p", "blk txt", a.comment));
  return r;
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
    ["Says", s.says],
    ["Gate kind", s.gate_kind],
    ["Answers", s.answers && s.answers.join(", ")],
    ["Answer", s.answer],
    ["Method", s.method],
    ["Started", s.started],
    ["Ended", s.ended],
    ["Duration", s.ended ? duration(ms(s.ended) - ms(s.started)) : ""],
    ["Tokens", visitTokens(s) ? count(visitTokens(s)) : ""],
  ]));
  if (s.kind === "gate") return;
  if (s.kind === "workflow") {
    body.append(el("h3", "", "Inner runs"), ...innerRows(s, "inrun"));
    return;
  }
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
    const p = apiFetch("api/bodies/" + encodeURIComponent(digest)).then(async (resp) => {
      if (!resp.ok) throw new Error(`${resp.status} ${await refusal(resp)}`);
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

// show draws a document of the run on the screen: the whole run, or the
// run after an entry in a replay. A later document of the same run keeps
// what a person picked, the folds they opened and where each column was
// scrolled; a column scrolled to its end stays at its end, so that a new
// call comes into sight.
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
  drawReplay();
}

// follow opens the stream of a run that has not ended. Each event doc
// draws the run again, or, while a replay shows an earlier entry, adds the
// new entries to those the replay steps through; the event end closes the
// stream, and the page follows the run no more.
function follow(id) {
  unfollow();
  const es = new EventSource(streamURL("api/runs/" + encodeURIComponent(id) + "/stream"));
  view.stream = es;
  $("run-live").hidden = false;
  $("run-live").classList.remove("off");
  es.addEventListener("doc", (ev) => {
    if (view.stream !== es) return;
    try {
      const doc = JSON.parse(ev.data);
      view.whole = doc;
      if (replay.at === null) show(doc);
      else drawReplay();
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
  const sc = screen();
  const id = sc.name === "run" ? sc.id : "";
  $("error").hidden = true;
  if ($("abandon").open && abandonForm.run !== id) $("abandon").close();
  if ($("answer").open && answerForm.run !== id) $("answer").close();
  $("list").hidden = sc.name !== "runs";
  $("run").hidden = sc.name !== "run";
  $("wflist").hidden = sc.name !== "workflows";
  $("wfview").hidden = sc.name !== "workflow";
  $("startview").hidden = sc.name !== "start";
  markNav(sc.name);
  unfollow();
  pause();
  replay.at = null;
  replay.ask++;
  if (sc.name === "workflows" || sc.name === "workflow" || sc.name === "start") {
    stopList();
    view.doc = null;
    view.whole = null;
    if (sc.name === "workflows") await drawWorkflows();
    else if (sc.name === "start") await openStart();
    else await openDrawing(sc.id);
    return;
  }
  if (!id) {
    view.doc = null;
    view.whole = null;
    followList();
    await readRuns();
    return;
  }
  stopList();
  const doc = await getJSON("api/runs/" + encodeURIComponent(id));
  if (selected() !== id) return; // the person went elsewhere meanwhile
  view.whole = doc;
  show(doc);
  if (!ended(doc.run.status)) follow(id);
}

// --- The workflows ---

// The workflow list reads api/workflows; the drawing of one workflow reads
// api/workflows/{name}/drawing, where the server has placed every shape and
// routed every line. The page draws them in the shapes of style A, the
// owner's pick: a card for an agent step, a diamond for a gate, a pill for
// each end, a line back with its limit for a loop, and a red cluster of
// marks for the ways of a step to abandon.

// screen gives the screen of the address: the run list at #, a run at
// #run=<id>, the workflow list at #workflows, and the drawing of a
// workflow at #workflow=<name>, and the Start screen at #start.
function screen() {
  const h = location.hash;
  if (h === "#workflows") return { name: "workflows", id: "" };
  if (h === "#start") return { name: "start", id: "" };
  const wf = h.match(/^#workflow=(.+)$/);
  if (wf) return { name: "workflow", id: decodeURIComponent(wf[1]) };
  const id = selected();
  return id ? { name: "run", id } : { name: "runs", id: "" };
}

function markNav(name) {
  const onWorkflows = name === "workflows" || name === "workflow";
  const onStart = name === "start";
  for (const [id, on] of [["nav-runs", !onWorkflows && !onStart], ["nav-workflows", onWorkflows], ["nav-start", onStart]]) {
    if (on) $(id).setAttribute("aria-current", "page");
    else $(id).removeAttribute("aria-current");
  }
}

async function drawWorkflows() {
  const rows = await getJSON("api/workflows");
  if (screen().name !== "workflows") return;
  $("workflows").replaceChildren(
    ...rows.map((r) => {
      const tr = el("tr");
      const name = el("td", "wfname");
      const loads = el("td");
      if (r.error) {
        name.textContent = r.name;
        loads.append(el("span", "loads bad", "does not load"), el("span", "wferr", r.error));
      } else {
        const a = el("a", "", r.name);
        a.href = "#workflow=" + encodeURIComponent(r.name);
        name.append(a);
        loads.append(el("span", "loads", "loads"));
        tr.style.cursor = "pointer";
        tr.addEventListener("click", (ev) => {
          if (!ev.target.closest("a")) location.hash = a.getAttribute("href");
        });
      }
      tr.append(name, loads);
      return tr;
    }),
  );
  $("wf-empty").hidden = rows.length > 0;
  $("wftable").hidden = rows.length === 0;
}

// wf is what the drawing screen shows: the name, the drawing, and the shape
// that a person picked.
const wf = { name: "", drawing: null, picked: "" };

const svgNS = "http://www.w3.org/2000/svg";

// S makes an SVG element with attributes; the key text sets its text, as
// text, never as markup.
function S(tag, attrs, ...kids) {
  const e = document.createElementNS(svgNS, tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v === null || v === undefined || v === false) continue;
    if (k === "text") e.textContent = String(v);
    else e.setAttribute(k, String(v));
  }
  for (const k of kids) if (k) e.append(k);
  return e;
}

const icons = {
  start: "M8 5l11 7-11 7z",
  done: "M5 12.5l4.5 4.5L19 7",
  abandon: "M7 7l10 10M17 7L7 17",
  escalate: "M12 19V6M6.5 11.5L12 6l5.5 5.5",
  limit: "M4 12a8 8 0 1 0 2.3-5.6M4 3.5v3.5h3.5M9.5 14.5l5-5",
  loop: "M4 12a8 8 0 1 0 2.3-5.6M4 3.5v3.5h3.5",
  memory: "M5 6c0-1.7 3.1-3 7-3s7 1.3 7 3-3.1 3-7 3-7-1.3-7-3zM5 6v12c0 1.7 3.1 3 7 3s7-1.3 7-3V6M5 12c0 1.7 3.1 3 7 3s7-1.3 7-3",
  write: "M4 20l4.5-1L19 8.5 15.5 5 5 15.5z",
  secret: "M14.5 4a5.5 5.5 0 1 1-4.7 8.4L4 18.2V21h3v-2h2v-2h2l1.4-1.4A5.5 5.5 0 0 1 14.5 4z",
  tool: "M14.7 6.3a4 4 0 0 0-5.4 5.4L4 17v3h3l5.3-5.3a4 4 0 0 0 5.4-5.4l-2.5 2.5-2.5-2.5z",
};

// The marks of the outcomes of an agent step, and what each means.
const outcomeMarks = {
  done: { icon: "done", means: "the step did its work" },
  ask: { text: "?", means: "the step needs a question answered by a person" },
  escalate: { icon: "escalate", means: "the step hands the case up" },
  limit: { icon: "limit", means: "the step was entered past its limit of visits, or ran out of budget" },
  invalid: { text: "!", means: "the step returned no valid envelope" },
};

function icon(name, x, y, size, cls) {
  return S("svg", { x, y, width: size, height: size, viewBox: "0 0 24 24", class: "ic " + (cls || "") }, S("path", { d: icons[name] }));
}

// textW guesses the width of a text, as the server's layout guesses it.
function textW(s, size) {
  return [...String(s)].length * size * 0.58;
}

function chipW(text, withIcon) {
  return textW(text, 11.5) + 18 + (withIcon ? 16 : 0);
}

// chip draws a small rounded label at x, y, with an icon in front if
// given, and returns its width.
function chip(g, x, y, text, cls, iconName, tip) {
  const w = chipW(text, !!iconName);
  const c = S("g", { class: "chip " + (cls || "") });
  if (tip) c.append(S("title", { text: tip }));
  c.append(S("rect", { x, y, width: w, height: 20, rx: 10 }));
  if (iconName) c.append(icon(iconName, x + 6, y + 3, 14));
  c.append(S("text", { x: x + 9 + (iconName ? 16 : 0), y: y + 14, text }));
  g.append(c);
  return w;
}

// mark draws the mark of an outcome: a small circle with its sign.
function outcomeMark(g, cx, cy, outcome) {
  const m = outcomeMarks[outcome];
  const r = 8.5;
  const n = S("g", { class: "og" }, S("title", { text: `${outcome}: ${m ? m.means : ""}` }), S("circle", { cx, cy, r }));
  if (m && m.icon) n.append(icon(m.icon, cx - r * 0.72, cy - r * 0.72, r * 1.44));
  else n.append(S("text", { x: cx, y: cy + r * 0.45, "text-anchor": "middle", style: `font-size:${r * 1.3}px`, text: m ? m.text : "?" }));
  g.append(n);
}

// path gives an SVG path through points, with round corners.
function path(points, r = 10) {
  let d = `M${points[0].x} ${points[0].y}`;
  for (let i = 1; i < points.length; i++) {
    const p = points[i];
    const next = points[i + 1];
    if (!next) {
      d += `L${p.x} ${p.y}`;
      break;
    }
    const prev = points[i - 1];
    const a = Math.min(r, Math.hypot(p.x - prev.x, p.y - prev.y) / 2);
    const b = Math.min(r, Math.hypot(next.x - p.x, next.y - p.y) / 2);
    const ux = Math.sign(p.x - prev.x), uy = Math.sign(p.y - prev.y);
    const vx = Math.sign(next.x - p.x), vy = Math.sign(next.y - p.y);
    d += `L${p.x - ux * a} ${p.y - uy * a}Q${p.x} ${p.y} ${p.x + vx * b} ${p.y + vy * b}`;
  }
  return d;
}

function line(g, points, cls, marker) {
  g.append(S("path", { d: path(points), class: "e " + cls, "marker-end": marker ? `url(#mk-${marker})` : null }));
}

// toolsText names the tools of a step on its chip, as the server sizes it.
function toolsText(tools) {
  return tools.length > 3 ? `${tools.length} tools` : tools.join(", ");
}

function pickable(n, id, label) {
  n.classList.add("pick");
  n.setAttribute("tabindex", "0");
  n.setAttribute("role", "button");
  n.setAttribute("aria-label", label);
  n.addEventListener("click", () => pickNode(id));
  n.addEventListener("keydown", (e) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      pickNode(id);
    }
  });
}

// stepKinds names the kinds of step that are drawn as a card.
const stepKinds = { agent: "agent step", process: "process step", workflow: "workflow step" };

// stepSub is the second line of a card: the kind of the step, and for a
// workflow step the workflow that it starts.
function stepSub(n) {
  if (n.kind !== "workflow") return stepKinds[n.kind];
  return `workflow step, ${n.workflow}` + (n.limit ? ` for each item, ${n.limit} at a time` : "");
}

function drawCard(g, n) {
  const s = S("g", { class: "n n-agent", "data-id": n.id }, S("rect", { x: n.x, y: n.y, width: n.w, height: n.h, rx: 16, class: "body" }));
  s.append(S("text", { x: n.x + 18, y: n.y + 30, class: "nm", text: n.id }), S("text", { x: n.x + 18, y: n.y + 50, class: "sub", text: stepSub(n) }));
  // The memory: a cylinder for each, and a pen on one with write.
  (n.memory || []).forEach((m, i) => {
    const x = n.x + n.w - 42 - i * 34;
    const b = S("g", { class: "memb" }, S("title", { text: `${m.write ? "reads and writes" : "reads"} the memory ${m.name}` }), S("rect", { x, y: n.y + 12, width: 30, height: 24, rx: 7 }), icon("memory", x + 3, n.y + 15, 18));
    if (m.write) b.append(icon("write", x + 17, n.y + 22, 13));
    s.append(b);
  });
  // The chips: the tools, then each secret.
  let x = n.x + 18;
  const y = n.y + n.h - 34;
  if (n.tools && n.tools.length) x += chip(s, x, y, toolsText(n.tools), "c-tool", "tool", "tools: " + n.tools.join(", ")) + 6;
  for (const [arg, env] of Object.entries(n.secrets || {}).sort()) {
    x += chip(s, x, y, arg, "c-secret", "secret", `secret: the argument ${arg} takes the environment variable ${env}`) + 6;
  }
  pickable(s, n.id, stepKinds[n.kind] + " " + n.id);
  g.append(s);
}

function drawGate(g, n, answers) {
  const cx = n.x + n.w / 2, cy = n.y + n.h / 2;
  const d = `M${cx} ${n.y}L${n.x + n.w} ${cy}L${cx} ${n.y + n.h}L${n.x} ${cy}z`;
  const s = S("g", { class: "n n-gate", "data-id": n.id }, S("path", { d, class: "body" }));
  s.append(S("text", { x: cx, y: cy + 1, class: "nm", "text-anchor": "middle", text: n.id }), S("text", { x: cx, y: cy + 19, class: "sub", "text-anchor": "middle", text: answers.join(" · ") }));
  if (n.when_off) s.append(S("text", { x: cx, y: cy + 35, class: "sub", "text-anchor": "middle", text: "optional" }));
  pickable(s, n.id, "gate " + n.id);
  g.append(s);
}

function drawEnd(g, n) {
  const s = S("g", { class: "n n-end n-" + n.kind, "data-id": n.id }, S("rect", { x: n.x, y: n.y, width: n.w, height: n.h, rx: n.h / 2, class: "body" }));
  s.append(icon(n.kind === "deliver" ? "done" : "abandon", n.x + 16, n.y + n.h / 2 - 9, 18), S("text", { x: n.x + 42, y: n.y + n.h / 2 + 5, class: "nmS", text: n.kind }));
  pickable(s, n.id, n.kind);
  g.append(s);
}

// groups gives the edges grouped by from and to, in the order of the
// drawing, each group with its labels.
function groups(edges) {
  const out = new Map();
  for (const e of edges) {
    const k = e.from + "\u0000" + e.to;
    if (!out.has(k)) out.set(k, { ...e, labels: [] });
    out.get(k).labels.push(e.label);
  }
  return [...out.values()];
}

// drawExits draws the ways of a step to abandon: a red line out to a
// cluster of marks (an outcome mark each for an agent step, a chip with
// the answer for a gate), then on to the line down to the abandon end.
function drawExits(g, node, e) {
  const [p0, p1, p2] = e.points;
  const n = S("g", { class: "exits" }, S("title", { text: `${e.labels.join(", ")}: the run ends as abandoned` }));
  const gx = p0.x + 26;
  line(n, [p0, { x: gx - 2, y: p0.y }], "e-crit");
  let w = 0;
  const gate = node.kind === "gate";
  for (const l of e.labels) w += gate && l !== "limit" ? chipW(l) + 4 : 22;
  w += 8;
  n.append(S("rect", { x: gx, y: p0.y - 13, width: w, height: 26, rx: 13, class: "xcl" }));
  let x = gx + 4;
  for (const l of e.labels) {
    if (gate && l !== "limit") x += chip(n, x, p0.y - 10, l, "c-crit") + 4;
    else {
      outcomeMark(n, x + 11, p0.y, l);
      x += 22;
    }
  }
  line(n, [{ x: gx + w + 2, y: p0.y }, p1, p2], "e-crit", "crit");
  g.append(n);
}

// drawLoop draws a loop: a dashed line back to its target, with the
// answer and the limit of visits of the target on it.
function drawLoop(g, e) {
  const n = S("g", { class: "loop" });
  line(n, e.points, "e-loop", "loop");
  const lx = e.points[1].x;
  const my = (e.points[1].y + e.points[2].y) / 2;
  const label = e.labels.join(" · ");
  const w = chipW(label, true);
  chip(n, lx - w / 2, my - 32, label, "c-loop", "loop", `${label}: back to ${e.to}`);
  if (e.max_visits) {
    const text = `max ${e.max_visits}`;
    const cw = textW(text, 12) + 18;
    n.append(
      S("g", { class: "counter" },
        S("title", { text: `${e.to} is entered at most ${e.max_visits} times; past that its outcome is limit` }),
        S("rect", { x: lx - cw / 2, y: my + 2, width: cw, height: 24, rx: 12 }),
        S("text", { x: lx, y: my + 18.5, "text-anchor": "middle", text })),
    );
  }
  g.append(n);
}

// drawForward draws a way on: a line down to the next shape, with its
// labels on a chip beside the last stretch.
function drawForward(g, from, e) {
  const limit = from.kind === "gate" && e.labels.every((l) => l === "limit");
  line(g, e.points, limit ? "e-limit" : "e-fwd", limit ? "crit" : "fwd");
  const a = e.points[e.points.length - 2];
  const b = e.points[e.points.length - 1];
  const label = e.labels.join(" · ");
  const done = e.labels.length === 1 && e.labels[0] === "done";
  chip(g, b.x + 10, (a.y + b.y) / 2 - 10, label, limit ? "c-crit" : "c-ok", done ? "done" : limit ? "limit" : null);
}

function drawDrawing(d, name) {
  const nodes = new Map(d.nodes.map((n) => [n.id, n]));
  const g = S("g");
  const svg = S("svg", { class: "viz", role: "img", "aria-label": `The workflow drawing of ${name}` });
  const marker = (id, cls) => S("marker", { id: "mk-" + id, viewBox: "0 0 10 10", refX: 9, refY: 5, markerWidth: 10, markerHeight: 10, markerUnits: "userSpaceOnUse", orient: "auto-start-reverse" }, S("path", { d: "M0 0L10 5L0 10z", class: cls }));
  svg.append(S("defs", {}, marker("fwd", "mk-fwd"), marker("loop", "mk-loop"), marker("crit", "mk-crit")), g);

  // The start, with the memory of the workflow beside it.
  const st = d.start;
  const start = S("g", { class: "n n-start" }, S("title", { text: `a run starts at ${d.entry}` }), S("circle", { cx: st.x, cy: st.y, r: 13 }), icon("start", st.x - 6, st.y - 6, 12, "fill"));
  start.append(S("text", { x: st.x + 24, y: st.y + 5, class: "nm", text: name }), S("text", { x: st.x + 32 + textW(name, 16), y: st.y + 5, class: "sub", text: "start" }));
  g.append(start);
  for (const m of d.memory || []) {
    line(g, m.points, "e-ip");
    const n = S("g", { class: "mem" }, S("title", { text: m.write ? `memory ${m.name}: each step that takes it reads it, and a step writes its next revision` : `memory ${m.name}: bound at start, each step that takes it reads it` }), icon("memory", m.x + 6, m.y, 36));
    if (m.write) n.append(icon("write", m.x + 30, m.y + 20, 16));
    n.append(S("text", { x: m.x + 50, y: m.y + 16, class: "mono", text: "memory " + m.name }), S("text", { x: m.x + 50, y: m.y + 33, class: "sub", text: m.write ? "read and write" : "read" }));
    g.append(n);
  }
  const entry = nodes.get(d.entry);
  if (entry) line(g, [{ x: st.x, y: st.y + 17 }, { x: st.x, y: entry.y - 2 }], "e-fwd", "fwd");

  // The lines first, so that the shapes lie on top of them.
  const all = groups(d.edges);
  const answers = new Map();
  for (const e of d.edges) {
    const from = nodes.get(e.from);
    if (from && from.kind === "gate" && e.label !== "limit") {
      if (!answers.has(e.from)) answers.set(e.from, []);
      answers.get(e.from).push(e.label);
    }
  }
  const top = S("g");
  for (const e of all) {
    const from = nodes.get(e.from);
    if (e.to === "abandon") drawExits(g, from, e);
    else if (e.back) drawLoop(top, e);
    else drawForward(g, from, e);
  }
  for (const n of d.nodes) {
    if (stepKinds[n.kind]) drawCard(g, n);
    else if (n.kind === "gate") drawGate(g, n, answers.get(n.id) || []);
    else drawEnd(g, n);
  }
  g.append(top);
  svg.setAttribute("width", d.width);
  svg.setAttribute("height", d.height);
  svg.setAttribute("viewBox", `0 0 ${d.width} ${d.height}`);
  $("wfdraw").replaceChildren(svg);
}

// pickNode shows a shape in the detail panel, and marks it.
function pickNode(id) {
  wf.picked = wf.picked === id ? "" : id;
  for (const n of $("wfdraw").querySelectorAll(".n[data-id]")) n.classList.toggle("sel", n.dataset.id === wf.picked);
  drawNodeDetail();
}

// itemList makes a list of items, each a text, an optional small note and
// an optional class; with no item, a note that says empty.
function itemList(items, empty) {
  if (!items.length) return el("p", "note", empty);
  const ul = el("ul");
  for (const [text, note, cls] of items) {
    const li = el("li", cls || "", text);
    if (note) li.append(" ", el("small", "", note));
    ul.append(li);
  }
  return ul;
}

function drawNodeDetail() {
  const body = $("wfdetail");
  const d = wf.drawing;
  const n = d && d.nodes.find((x) => x.id === wf.picked);
  if (!n) {
    body.replaceChildren(
      el("h2", "", wf.name),
      el("p", "meta", `A run starts at ${d ? d.entry : ""}. Press a step to see where each of its ways out leads, and its memory, secrets and tools.`),
    );
    return;
  }
  const parts = [el("h2", "", n.id), el("span", "kind " + n.kind, stepKinds[n.kind] || n.kind)];
  if (n.kind === "deliver") parts.push(el("p", "meta", "The run ends as delivered."));
  if (n.kind === "abandon") parts.push(el("p", "meta", "The run ends as abandoned: an outcome or answer that leads here, or that the step does not map."));
  if (n.when_off) parts.push(el("p", "meta", `A person can switch this gate off when a run starts. The run then goes on with ${n.when_off}.`));
  if (n.workflow) {
    const link = el("a", "", n.workflow);
    link.href = "#workflow=" + encodeURIComponent(n.workflow);
    const p = el("p", "meta");
    p.append("Starts a run of ", link, n.limit ? ` for each item of a list, at most ${n.limit} open at the same time.` : ".");
    parts.push(p);
  }
  const outs = d.edges.filter((e) => e.from === n.id);
  if (outs.length) {
    parts.push(el("h3", "", n.kind === "gate" ? "Answers" : "Outcomes"));
    parts.push(itemList(outs.map((e) => [`${e.label} → ${e.to}`, e.back ? `back, at most ${e.max_visits} visits` : "", e.to === "abandon" ? "to-abandon" : ""]), ""));
  }
  if (stepKinds[n.kind]) {
    parts.push(el("h3", "", "Memory"), itemList((n.memory || []).map((m) => [m.name, m.write ? "read and write" : "read"]), "The workflow declares no memory."));
    parts.push(el("h3", "", "Secrets"), itemList(Object.entries(n.secrets || {}).sort().map(([arg, env]) => [arg, "from " + env]), "No secret."));
    parts.push(el("h3", "", "Tools"), itemList((n.tools || []).map((t) => [t]), "No tool of the runner's own named in the manifest."));
  }
  body.replaceChildren(...parts);
}

async function openDrawing(name) {
  wf.name = name;
  wf.drawing = null;
  wf.picked = "";
  $("wf-name").textContent = name;
  $("wfdraw").replaceChildren();
  $("wfdetail").replaceChildren();
  const d = await getJSON("api/workflows/" + encodeURIComponent(name) + "/drawing");
  const now = screen();
  if (now.name !== "workflow" || now.id !== name) return; // the person went elsewhere meanwhile
  wf.drawing = d;
  drawDrawing(d, name);
  drawNodeDetail();
}

// --- The replay ---

// seqs gives the seqs of the entries of the run as it is now.
function seqs() {
  return view.whole ? view.whole.events.map((e) => e.seq) : [];
}

// position gives the index of the entry that the screen shows: the last
// for the whole run.
function position() {
  const all = seqs();
  return replay.at === null ? all.length - 1 : all.indexOf(replay.at);
}

// drawReplay shows the state of the replay: the play or the pause icon,
// which steps can be taken, and the entry shown with its label.
function drawReplay() {
  const all = seqs();
  const i = position();
  $("play").setAttribute("aria-label", replay.playing ? "Pause" : "Play");
  $("play").title = replay.playing ? "Pause the replay" : "Play the run from its first entry";
  $("play").querySelector(".i-play").toggleAttribute("hidden", replay.playing);
  $("play").querySelector(".i-pause").toggleAttribute("hidden", !replay.playing);
  $("play").disabled = all.length === 0;
  $("step-back").disabled = i <= 0;
  $("step-fwd").disabled = replay.at === null;
  if (all.length === 0) {
    $("entry-count").textContent = "No entry";
    $("entry-label").textContent = "";
    return;
  }
  $("entry-count").textContent = `Entry ${i + 1} of ${all.length}`;
  const e = view.whole.events[i];
  $("entry-label").textContent = replay.at === null ? `${e.label} · the whole run` : `${e.label} · seq ${e.seq}`;
}

// stepTo shows the document after the entry at index i. The last entry
// brings the screen back to the whole run, which a live run then follows.
async function stepTo(i) {
  const all = seqs();
  if (i < 0 || i >= all.length) return false;
  const id = view.whole.run.id;
  const ask = ++replay.ask;
  const doc = await getJSON("api/runs/" + encodeURIComponent(id) + "?at=" + all[i]);
  if (ask !== replay.ask || selected() !== id) return false; // a later step or another run
  replay.at = i === all.length - 1 ? null : all[i];
  show(doc);
  drawReplay();
  return true;
}

// tick shows the next entry, and asks for the one after it a frame later,
// until the replay reaches the end of the run or is paused.
async function tick() {
  if (!replay.playing) return;
  try {
    if (!(await stepTo(position() + 1)) || replay.at === null) {
      pause();
      return;
    }
  } catch (err) {
    pause();
    showError(err);
    return;
  }
  if (replay.playing) replay.timer = setTimeout(tick, frameEvery);
}

// play starts the replay at the first entry, or goes on from the entry
// shown when the replay was paused before the end.
function play() {
  const from = replay.at === null ? 0 : position();
  replay.playing = true;
  drawReplay();
  stepTo(from).then(
    () => { if (replay.playing && replay.at !== null) replay.timer = setTimeout(tick, frameEvery); else pause(); },
    (err) => { pause(); showError(err); },
  );
}

function pause() {
  clearTimeout(replay.timer);
  replay.timer = 0;
  replay.playing = false;
  if (view.whole) drawReplay();
}

function stepBy(d) {
  pause();
  stepTo(position() + d).catch(showError);
}

$("play").addEventListener("click", () => (replay.playing ? pause() : play()));
$("step-back").addEventListener("click", () => stepBy(-1));
$("step-fwd").addEventListener("click", () => stepBy(1));

// --- The panels ---

// layout is how a person arranged the panels: the width of the steps tree
// and of the detail panel, the height of the lanes, the hidden panels, and
// the view of the lanes.
const narrow = window.matchMedia("(max-width: 1100px)").matches;
const layout = { tw: narrow ? 230 : 290, dw: narrow ? 340 : 460, lh: 172, treeHidden: false, detailHidden: false, lanes: "time" };

// stripWidth is the width of a hidden side panel.
const stripWidth = 40;

function applyLayout() {
  const cols = document.querySelector(".cols");
  cols.style.setProperty("--tw", `${layout.treeHidden ? stripWidth : layout.tw}px`);
  cols.style.setProperty("--dw", `${layout.detailHidden ? stripWidth : layout.dw}px`);
  $("lanespanel").style.setProperty("--lh", `${layout.lh}px`);
  $("tree").classList.toggle("collapsed", layout.treeHidden);
  $("detail").classList.toggle("collapsed", layout.detailHidden);
  $("tree-grip").style.visibility = layout.treeHidden ? "hidden" : "";
  $("detail-grip").style.visibility = layout.detailHidden ? "hidden" : "";
  $("tree-grip").setAttribute("aria-valuenow", String(layout.tw));
  $("detail-grip").setAttribute("aria-valuenow", String(layout.dw));
  $("lanes-grip").setAttribute("aria-valuenow", String(layout.lh));
}

// grip lets a person drag the edge g, or move it with the arrow keys, to
// set the size key of the layout between min and max. measure gives the
// size from the place of the pointer; sign is -1 for an edge whose panel
// grows to the left or upward.
function grip(g, key, min, max, measure, sign) {
  const set = (v) => {
    layout[key] = Math.round(Math.max(min, Math.min(max, v)));
    applyLayout();
  };
  g.setAttribute("aria-valuemin", String(min));
  g.setAttribute("aria-valuemax", String(max));
  g.addEventListener("pointerdown", (e) => {
    e.preventDefault();
    g.setPointerCapture(e.pointerId);
    const move = (ev) => set(measure(ev));
    const up = () => {
      g.removeEventListener("pointermove", move);
      g.removeEventListener("pointerup", up);
      g.removeEventListener("pointercancel", up);
    };
    g.addEventListener("pointermove", move);
    g.addEventListener("pointerup", up);
    g.addEventListener("pointercancel", up);
  });
  g.addEventListener("keydown", (e) => {
    const d = { ArrowLeft: -16, ArrowUp: -16, ArrowRight: 16, ArrowDown: 16 }[e.key];
    if (!d) return;
    e.preventDefault();
    set(layout[key] + sign * d);
  });
}

const colsBox = () => document.querySelector(".cols").getBoundingClientRect();
grip($("tree-grip"), "tw", 180, 560, (ev) => ev.clientX - colsBox().left, 1);
grip($("detail-grip"), "dw", 300, 820, (ev) => colsBox().right - ev.clientX, -1);
grip($("lanes-grip"), "lh", 60, 420, (ev) => ev.clientY - $("lanes").getBoundingClientRect().top, 1);

$("tree-hide").addEventListener("click", () => {
  layout.treeHidden = true;
  applyLayout();
  $("tree-show").focus();
});
$("tree-show").addEventListener("click", () => {
  layout.treeHidden = false;
  applyLayout();
  $("tree-hide").focus();
});
$("detail-hide").addEventListener("click", () => {
  layout.detailHidden = true;
  applyLayout();
  $("detail-show").focus();
});
$("detail-show").addEventListener("click", () => {
  layout.detailHidden = false;
  applyLayout();
  $("detail-hide").focus();
});

// The lanes dropdown, in the header of the lanes: by time or by tokens.
function lanesMenu(open) {
  $("lanes-menu").hidden = !open;
  $("lanes-view").setAttribute("aria-expanded", String(open));
  if (open) {
    const picked = $("lanes-menu").querySelector('[aria-selected="true"]');
    if (picked) picked.focus();
  }
}

function pickLanes(li) {
  layout.lanes = li.dataset.view;
  for (const o of $("lanes-menu").querySelectorAll("li")) o.setAttribute("aria-selected", String(o === li));
  $("lanes-view-name").textContent = li.firstChild.textContent;
  lanesMenu(false);
  $("lanes-view").focus();
  if (view.doc) {
    drawLanes(view.doc);
    mark();
  }
}

$("lanes-view").addEventListener("click", (e) => {
  e.stopPropagation();
  lanesMenu($("lanes-menu").hidden);
});
for (const li of $("lanes-menu").querySelectorAll("li")) {
  li.addEventListener("click", (e) => {
    e.stopPropagation();
    pickLanes(li);
  });
  li.addEventListener("keydown", (e) => {
    const items = [...$("lanes-menu").querySelectorAll("li")];
    const i = items.indexOf(li);
    if (e.key === "Enter" || e.key === " ") pickLanes(li);
    else if (e.key === "ArrowDown") items[Math.min(i + 1, items.length - 1)].focus();
    else if (e.key === "ArrowUp") items[Math.max(i - 1, 0)].focus();
    else if (e.key === "Escape") {
      lanesMenu(false);
      $("lanes-view").focus();
    } else return;
    e.preventDefault();
  });
}
document.addEventListener("click", () => {
  if (!$("lanes-menu").hidden) lanesMenu(false);
});

applyLayout();

// --- The Start screen ---

// The Start screen lists the workflows of api/workflows to pick from, takes
// the question, the prompt and the memory values, and sends them to POST
// api/runs as they are: the server checks them as loom start does. The
// memory that the picked workflow declares comes from its drawing. On 201
// the new run opens; on 400 the message of loom start shows, as text.
// Start again on a run screen opens it filled with that run's inputs.

// startForm is what the Start screen holds: the picked workflow, the memory it
// declares, and whether a start is on its way. fill is the start that Start
// again asked the Start screen to show, until the screen opens.
// goOn is the run and the visit that the screen goes on from, with a row for
// each thing to change, and null for a start from the beginning.
const startForm = { pick: "", declared: [], sending: false, ask: 0, fill: null, off: [], goOn: null };

// shellWord quotes a word for the command line, when it needs it.
function shellWord(w) {
  return /^[A-Za-z0-9_@%+=:,./-]+$/.test(w) ? w : "'" + w.replace(/'/g, "'\\''") + "'";
}

// memoryValues gives the memory values of the form, in order, without
// the rows left empty.
function memoryValues() {
  return [...document.querySelectorAll("#start-mem input")].map((i) => i.value).filter((v) => v !== "");
}

// startRequest gives the JSON object of the form, as POST api/runs takes
// it. The texts go as they are typed: loom start checks them.
function startRequest() {
  return { workflow: startForm.pick, question: $("start-q").value, prompt: $("start-p").value, memory: memoryValues(), without: gatesOff() };
}

// gatesOff gives the optional gates of the form that are not ticked.
function gatesOff() {
  return [...document.querySelectorAll("#start-gatelist input:not(:checked)")].map((i) => i.value);
}

// drawGates lists the optional gates of the picked workflow, each ticked
// unless Start again brought it as switched off.
function drawGates(gates) {
  $("start-gates").hidden = gates.length === 0;
  $("start-gatelist").replaceChildren(
    ...gates.map((name) => {
      const label = el("label");
      const input = el("input");
      input.type = "checkbox";
      input.value = name;
      input.checked = !startForm.off.includes(name);
      input.addEventListener("change", drawCommand);
      label.append(input, el("code", "", name));
      return label;
    }),
  );
  drawCommand();
}

// drawCommand shows the loom start line that the form stands for.
function drawCommand() {
  if (startForm.goOn) {
    $("start-cmd").textContent = goOnCommand();
    return;
  }
  const r = startRequest();
  const lines = [`loom start ${shellWord(r.workflow || "<workflow>")} ${r.question === "" ? '""' : shellWord(r.question)}`];
  for (const m of r.memory) lines.push(`  --memory ${shellWord(m)}`);
  if (r.prompt !== "") lines.push(`  --prompt ${shellWord(r.prompt)}`);
  for (const g of r.without) lines.push(`  --without ${shellWord(g)}`);
  $("start-cmd").textContent = lines.join(" \\\n");
  $("start-memnone").hidden = document.querySelectorAll("#start-mem .memrow").length > 0;
}

// memoryRow adds a row for one memory value to the form.
function memoryRow(value) {
  const row = el("div", "memrow");
  const input = el("input");
  input.type = "text";
  input.value = value;
  input.spellcheck = false;
  input.setAttribute("aria-label", "A memory value, <name>=<artifact>[@<revision>]");
  input.placeholder = `${startForm.declared.length ? startForm.declared[0].name : "recall"}=<artifact>[@<revision>]`;
  input.addEventListener("input", drawCommand);
  const drop = el("button", "btn small", "Remove");
  drop.type = "button";
  drop.addEventListener("click", () => {
    row.remove();
    drawCommand();
  });
  row.append(input, drop);
  $("start-mem").append(row);
  drawCommand();
  return input;
}

// drawDeclared says which memory the picked workflow declares, from its
// drawing: the memory of each agent step.
async function drawDeclared() {
  const ask = ++startForm.ask;
  const name = startForm.pick;
  $("start-drawlink").href = name ? "#workflow=" + encodeURIComponent(name) : "#workflows";
  $("start-memdecl").textContent = "";
  startForm.declared = [];
  drawGates([]);
  if (!name) return;
  let d;
  try {
    d = await getJSON("api/workflows/" + encodeURIComponent(name) + "/drawing");
  } catch {
    return; // a workflow that does not load is not offered
  }
  if (ask !== startForm.ask) return;
  drawGates(d.optional_gates || []);
  const seen = new Map();
  for (const n of d.nodes) for (const m of n.memory || []) seen.set(m.name, seen.get(m.name) || !!m.write);
  startForm.declared = [...seen].map(([n, write]) => ({ name: n, write }));
  const box = $("start-memdecl");
  if (!startForm.declared.length) {
    box.textContent = `The workflow ${name} declares no memory.`;
    return;
  }
  box.append(`The workflow ${name} declares the memory `);
  startForm.declared.forEach((m, i) => {
    if (i > 0) box.append(i === startForm.declared.length - 1 ? " and " : ", ");
    box.append(el("code", "", m.name), m.write ? " (read, and written by the run)" : " (read)");
  });
  box.append(".");
}

// drawPick lists the workflows to pick from. A folder that does not load
// is shown with its error, and cannot be picked.
async function drawPick() {
  const rows = await getJSON("api/workflows");
  if (screen().name !== "start") return;
  const loads = rows.filter((r) => !r.error).map((r) => r.name);
  if (!loads.includes(startForm.pick)) startForm.pick = loads[0] || "";
  $("start-wfpick").replaceChildren(
    ...rows.map((r) => {
      const label = el("label");
      const input = el("input");
      input.type = "radio";
      input.name = "workflow";
      input.value = r.name;
      input.checked = r.name === startForm.pick;
      input.disabled = !!r.error;
      input.addEventListener("change", () => {
        startForm.pick = r.name;
        startForm.off = [];
        drawDeclared().catch(showError);
        drawCommand();
      });
      label.append(input, el("b", "", r.name));
      if (r.error) label.append(el("small", "bad", "does not load: " + r.error));
      else label.append(el("small", "", "loads"));
      return label;
    }),
  );
  $("start-wfempty").hidden = rows.length > 0;
  await drawDeclared();
  drawCommand();
}

// openStart opens the Start screen. After Start again it shows the
// workflow, the question, the prompt and the memory values of that run in
// place of what the form held, and sends nothing.
async function openStart() {
  $("start-refused").hidden = true;
  const fill = startForm.fill;
  startForm.fill = null;
  startForm.goOn = fill && fill.goOn ? fill.goOn : null;
  drawStartKind();
  if (startForm.goOn) {
    await openGoOn(startForm.goOn);
    return;
  }
  startForm.off = fill ? fill.without : [];
  if (fill) startForm.pick = fill.workflow;
  await drawPick();
  if (!fill || screen().name !== "start") return;
  $("start-q").value = fill.question;
  $("start-p").value = fill.prompt;
  $("start-mem").replaceChildren();
  for (const m of fill.memory) memoryRow(m);
  drawCommand();
}

// sendStart sends the form to POST api/runs once, and opens the new run, or
// shows the message that loom start gave.
async function sendStart(ev) {
  ev.preventDefault();
  if (startForm.sending) return;
  startForm.sending = true;
  $("start-go").disabled = true;
  $("start-refused").hidden = true;
  try {
    const from = startForm.goOn;
    const resp = await apiFetch(from ? `api/runs/${encodeURIComponent(from.run)}/go-on` : "api/runs", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(from ? goOnRequest() : startRequest()),
    });
    if (resp.status === 201) {
      const { id } = await resp.json();
      location.hash = "#run=" + encodeURIComponent(id);
      return;
    }
    const text = await refusal(resp);
    $("start-msg").textContent = resp.status === 400 || (from && resp.status === 409) ? text : `${resp.status}: ${text}`;
    if (from && resp.status === 409) $("start-withchanges").hidden = false;
    $("start-refused").hidden = false;
  } catch (err) {
    showError(err);
  } finally {
    startForm.sending = false;
    $("start-go").disabled = false;
  }
}

// --- Going on from a step ---

// drawGoesOn shows in the header the run that this one goes on from, and what
// a person changed.
function drawGoesOn(r) {
  const from = $("run-from");
  from.hidden = !r.goes_on_from;
  $("run-changed").hidden = !(r.changed || []).length;
  if (!r.goes_on_from) return;
  from.textContent = `goes on from ${r.goes_on_from.run}, step ${r.goes_on_from.step}${r.goes_on_from.with_changes ? ", with a changed workflow" : ""}`;
  from.href = "#run=" + encodeURIComponent(r.goes_on_from.run);
  $("run-changed").replaceChildren("changed ", el("b", "", (r.changed || []).map(changeName).join(", ")));
}

// changeName says a source, such as step/scope/angles, in words.
function changeName(what) {
  const [kind, name, ...thing] = what.split("/");
  if (kind === "step") return `${thing.join("/")} of ${name}`;
  if (kind === "answer") return `what was said at ${name}`;
  return kind === "memory" ? `the memory ${name}` : name;
}

// goOnButton gives the button that goes on from a visit, for a run that has
// ended. The visit 0 is the last one. A run that still goes on offers none.
function goOnButton(step, visit) {
  const run = view.whole && view.whole.run;
  if (!run || (run.status !== "delivered" && run.status !== "abandoned")) return [];
  const b = el("button", "btn small", "Go on from here");
  b.type = "button";
  b.title = `Open the Start screen to run ${step} and what follows again in a new run, with something changed. What came before is not run again. Nothing is queued until you press Go on there.`;
  b.addEventListener("click", (ev) => {
    ev.stopPropagation();
    startForm.fill = { goOn: { run: run.id, step, visit, rows: [] } };
    location.hash = "#start";
  });
  return [b];
}

// takenRow is a visit that the run took over from an earlier one.
function takenRow(t) {
  const r = el("div", "row taken");
  r.append(el("span", "tm", ""));
  const hd = el("div", "hd");
  const link = el("a", "pth", t.run);
  link.href = "#run=" + encodeURIComponent(t.run);
  hd.append(el("b", "", t.visit > 1 ? `${t.step} ${t.visit}` : t.step), el("span", "ans", t.result), el("span", "pth", "not run again, taken from"), link, ...goOnButton(t.step, t.visit));
  r.append(hd);
  return r;
}

// drawStartKind sets the words of the Start screen for a start from the
// beginning or for going on from a step.
function drawStartKind() {
  const from = startForm.goOn;
  $("startview").classList.toggle("goon", !!from);
  $("start-title").textContent = from ? `Go on from ${from.step}` : "Start a run";
  $("start-about").textContent = from ? "This makes a new run, which begins at this step." : "Pick a workflow, ask the question, choose its memory.";
  $("start-go").textContent = from ? "Go on" : "Start the run";
  $("start-refused-by").textContent = from ? "loom go-on refused the run" : "loom start refused the run";
  $("start-withchanges").hidden = true;
  $("start-changes").checked = false;
}

// openGoOn asks what the step took in and gives an input for each thing. What
// is left as it is counts as unchanged and is not sent.
async function openGoOn(from) {
  const link = el("a", "", from.run);
  link.href = "#run=" + encodeURIComponent(from.run);
  const about = () => $("start-from").replaceChildren(from.visit ? `Visit ${from.visit} of ${from.step} in the run ` : `The last visit of ${from.step} in the run `, link,
    ". What came before it is not run again and costs nothing. The run stays as it is.");
  about();
  $("start-things").replaceChildren();
  $("start-nothings").hidden = true;
  $("start-go").disabled = true;
  drawCommand();
  const resp = await apiFetch(`api/runs/${encodeURIComponent(from.run)}/go-on?step=${encodeURIComponent(from.step)}&visit=${from.visit}`, { headers: { Accept: "application/json" } });
  if (startForm.goOn !== from) return;
  if (!resp.ok) {
    $("start-msg").textContent = await refusal(resp);
    $("start-refused").hidden = false;
    return;
  }
  const { takes, visit } = await resp.json();
  if (startForm.goOn !== from) return;
  from.visit = visit;
  about();
  for (const t of takes) $("start-things").append(...thingRows(from, t));
  $("start-nothings").hidden = takes.length > 0;
  $("start-go").disabled = false;
  drawCommand();
}

// thingRows gives the inputs for one thing that the step took in, and keeps
// them in from.rows with the text that each had at first.
function thingRows(from, t) {
  const [kind, name, ...rest] = t.what.split("/");
  const out = [];
  const add = (label, note, text, lines, put) => {
    const id = "goon-" + from.rows.length;
    const lbl = el("label", "lbl gap", label + " ");
    lbl.append(el("span", "opt", note));
    lbl.htmlFor = id;
    const input = el(lines ? "textarea" : "input");
    if (lines) input.rows = Math.min(16, Math.max(2, text.split("\n").length));
    else input.type = "text";
    input.id = id;
    input.spellcheck = false;
    input.value = text;
    // Read back, because an input keeps no carriage return.
    const line = { input, was: input.value, put };
    input.addEventListener("input", () => {
      input.classList.toggle("changed", input.value !== line.was);
      drawCommand();
    });
    from.rows.push(line);
    out.push(lbl, input);
  };
  if (kind === "input") {
    add(name, name === "today" ? "(the day that every step sees)" : "(an input of the run)", t.text, name !== "today", (r, v) => { r.inputs[name] = v; });
  } else if (kind === "memory") {
    add(name, "(a memory, as <artifact>[@<revision>])", t.text, false, (r, v) => { r.memory.push(`${name}=${v}`); });
  } else if (kind === "answer") {
    if (t.answer) add(`Comment at ${name}`, `(the answer was ${t.answer}; go on from ${name} to give another one)`, t.text, true, (r, v) => { r.comments[name] = v; });
    for (const [field, value] of Object.entries(t.fields || {})) {
      const isText = typeof value === "string";
      add(`${field} at ${name}`, "(a field of the answer)", isText ? value : JSON.stringify(value), false, (r, v) => {
        (r.fields[name] = r.fields[name] || {})[field] = isText ? v : jsonOr(v);
      });
    }
  } else if (t.file) {
    out.push(el("p", "hint", `${rest.join("/")} of ${name} is no text. loom go-on --thing puts another file in its place.`));
  } else {
    add(rest.join("/"), `(from ${name}${t.data ? ", as JSON" : ""})`, t.text, true, (r, v) => { r.things[`${name}/${rest.join("/")}`] = v; });
  }
  if (t.note) out.push(el("p", "hint", t.note));
  return out;
}

// jsonOr reads a value as JSON, and takes it as a text when it is none. The
// server refuses a value that does not fit the field.
function jsonOr(text) {
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
}

// goOnRequest gives the JSON object of POST api/runs/<run>/go-on, with what a
// person changed and nothing else.
function goOnRequest() {
  const from = startForm.goOn;
  const r = { step: from.step, visit: from.visit, inputs: {}, memory: [], things: {}, comments: {}, fields: {}, with_changes: $("start-changes").checked };
  for (const row of from.rows) if (row.input.value !== row.was) row.put(r, row.input.value);
  return r;
}

// goOnCommand is the loom go-on line that the form stands for.
function goOnCommand() {
  const r = goOnRequest();
  const lines = [`loom go-on ${shellWord(startForm.goOn.run)} ${shellWord(r.step)} --visit ${r.visit}`];
  for (const [k, v] of Object.entries(r.inputs)) lines.push(`  --input ${shellWord(`${k}=${v}`)}`);
  for (const m of r.memory) lines.push(`  --memory ${shellWord(m)}`);
  for (const k of Object.keys(r.things)) lines.push(`  --thing ${shellWord(`${k}=`)}<file>`);
  for (const [k, v] of Object.entries(r.comments)) lines.push(`  --comment ${shellWord(`${k}=${v}`)}`);
  for (const [gate, fields] of Object.entries(r.fields)) {
    for (const [k, v] of Object.entries(fields)) lines.push(`  --field ${shellWord(`${gate}/${k}=${typeof v === "string" ? v : JSON.stringify(v)}`)}`);
  }
  if (r.with_changes) lines.push("  --with-changes");
  return lines.join(" \\\n");
}

$("start-changes").addEventListener("change", drawCommand);
$("startform").addEventListener("submit", sendStart);
$("start-q").addEventListener("input", drawCommand);
$("start-p").addEventListener("input", drawCommand);
$("start-memadd").addEventListener("click", () => memoryRow("").focus());

// --- Who ended a run, and Start again ---

// drawRunEnd shows in the header who asked for the end of the run, and the
// reason, when the run document holds them. A run that its workflow ended,
// or one that has not ended, shows nothing.
function drawRunEnd(end) {
  const box = $("run-end");
  box.hidden = !end;
  if (!end) return;
  box.replaceChildren("ended by ", el("b", "", end.by));
  if (end.reason) box.append(": " + end.reason);
}

// drawAgain sets the Start again button for the run as it is now. A run
// whose workflow folder is not in the workflow list cannot be started
// again from the viewer, and the button says so.
function drawAgain(run) {
  const b = $("run-again");
  const can = !!run.workflow_dir;
  b.disabled = !can;
  b.textContent = can ? "Start again" : "Cannot start again from the viewer";
  b.title = can
    ? "Open the Start screen filled with the workflow, the question, the prompt and the memory of this run. Nothing is queued until you press Start there."
    : "The workflow folder of this run is not in the workflow list (a folder right under LOOM_WORKFLOWS), so the viewer cannot start it again. loom start still takes its folder.";
}

// startAgain opens the Start screen filled with the inputs of the run on
// the screen. It queues nothing: the person presses Start there.
function startAgain() {
  if (!view.whole || !view.whole.run.workflow_dir) return;
  const r = view.whole.run;
  const input = r.input || {};
  startForm.fill = {
    workflow: r.workflow_dir,
    question: input.question || "",
    prompt: input.prompt || "",
    memory: (input.memory || []).map((m) => m.value),
    without: input.gates_off || [],
  };
  location.hash = "#start";
}

$("run-again").addEventListener("click", startAgain);

// --- Abandon ---

const abandonForm = { run: "", sending: false };

// openAbandon opens the confirm dialog for the run on the screen, with an
// empty reason. Nothing is sent until the person confirms.
function openAbandon() {
  if (!view.whole) return;
  abandonForm.run = view.whole.run.id;
  $("abandon-run").textContent = abandonForm.run;
  $("abandon-reason").value = "";
  $("abandon-refused").hidden = true;
  $("abandon").showModal();
  $("abandon-reason").focus();
}

// sendAbandon sends the abandon of the confirmed dialog once. A run that
// was abandoned is read again, so that the screen shows its new status; a
// refusal shows its message in the dialog, which stays open.
async function sendAbandon(ev) {
  ev.preventDefault();
  if (abandonForm.sending) return;
  const id = abandonForm.run;
  abandonForm.sending = true;
  $("abandon-go").disabled = true;
  $("abandon-refused").hidden = true;
  try {
    const resp = await apiFetch("api/runs/" + encodeURIComponent(id) + "/abandon", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({ reason: $("abandon-reason").value }),
    });
    if (resp.ok) {
      $("abandon").close();
      if (selected() === id) await route();
      return;
    }
    $("abandon-msg").textContent = `${resp.status}: ${await refusal(resp)}`;
    $("abandon-refused").hidden = false;
  } catch (err) {
    $("abandon-msg").textContent = String(err.message || err);
    $("abandon-refused").hidden = false;
  } finally {
    abandonForm.sending = false;
    $("abandon-go").disabled = false;
  }
}

$("run-abandon").addEventListener("click", openAbandon);
$("abandonform").addEventListener("submit", (ev) => sendAbandon(ev).catch(showError));
$("abandon-cancel").addEventListener("click", () => $("abandon").close());

// --- Answering a gate ---

// gateForm keeps the comment that a person types at the waiting gate key,
// <run>/<gate>, so that a new drawing of the run keeps it.
const gateForm = { key: "", comment: "", values: {} };

// answerForm is the answer of the open confirm dialog.
const answerForm = { run: "", gate: "", answer: "", fields: {}, sending: false };

// gateControls gives the controls of the gate that the run waits at: a
// comment box and a button for each answer. They follow the run as it is
// now, also while a replay shows an earlier entry: a gate at which the run
// no longer waits gets none.
function gateControls(doc, s) {
  const now = (view.whole || doc).run;
  if (s.status !== "waiting" || now.id !== doc.run.id || now.status !== "waiting" || now.state !== s.id) return null;
  const key = `${now.id}/${s.id}`;
  if (gateForm.key !== key) Object.assign(gateForm, { key, comment: "", values: {} });
  const box = el("div", "gatectl");
  box.append(el("p", "hint", s.text || `The run waits at the ${s.gate_kind || "choice"} gate ${s.id}. Pick an answer; a confirm names it before it is sent.`));
  const lbl = el("label", "lbl", "Comment ");
  lbl.append(el("span", "opt", "(optional)"));
  const ta = el("textarea");
  ta.id = "gate-comment";
  lbl.htmlFor = ta.id;
  ta.value = gateForm.comment;
  ta.addEventListener("input", () => { gateForm.comment = ta.value; });
  const go = el("div", "go");
  for (const a of s.answers || []) {
    const b = el("button", "btn", a);
    b.type = "button";
    b.title = `Answer ${a} ${s.text ? "before the step" : "at the gate"} ${s.id}`;
    b.addEventListener("click", () => openAnswer(now.id, s.id, a, s.fields || {}, !!s.text));
    go.append(b);
  }
  for (const name of s.shows || []) box.append(artifactText(now.id, name));
  box.append(fieldInputs(s.fields || {}), lbl, ta, go);
  if (s.page) box.append(pageButton(now.id, s.id, s.page_error));
  return box;
}

// fieldInputs gives an input for each field of a waiting form, by its type: a
// number input, a checkbox, a select of the values of a pick, or a text
// input. A required field is marked. What a person types is kept in
// gateForm.values, and read again by fieldsOf when the answer is sent.
function fieldInputs(fields) {
  const names = Object.keys(fields).sort();
  if (names.length === 0) return document.createDocumentFragment();
  const wrap = el("div", "fields");
  for (const name of names) {
    const f = fields[name];
    const lbl = el("label", "lbl", `${name} `);
    lbl.append(el("span", "opt", `(${f.type}${f.required ? ", required" : ", optional"})`));
    let input;
    if (f.type === "one_of") {
      input = el("select");
      input.append(new Option("", ""));
      for (const v of f.values || []) input.append(new Option(v, v));
    } else {
      input = el("input");
      input.type = f.type === "number" ? "number" : f.type === "boolean" ? "checkbox" : "text";
      if (f.type === "number") input.step = "any";
    }
    input.id = "field-" + name;
    input.name = name;
    if (f.required) input.setAttribute("aria-required", "true");
    lbl.htmlFor = input.id;
    const saved = gateForm.values[name];
    if (f.type === "boolean") {
      input.checked = saved === true;
      input.addEventListener("change", () => { gateForm.values[name] = input.checked; });
      lbl.classList.add("check");
      wrap.append(input, lbl);
      continue;
    }
    if (saved !== undefined) input.value = saved;
    const keep = () => { gateForm.values[name] = input.value; };
    input.addEventListener("input", keep);
    input.addEventListener("change", keep);
    wrap.append(lbl, input);
  }
  return wrap;
}

// fieldsOf reads the fields of the answer from what was typed. An empty
// input is left out, and the server refuses a required field that is missing;
// a text that is no number is sent as it is, and the server refuses it with
// the name of the field. A boolean is always sent.
function fieldsOf(defs) {
  const out = {};
  for (const [name, f] of Object.entries(defs)) {
    const v = gateForm.values[name];
    if (f.type === "boolean") out[name] = v === true;
    else if (v === undefined || v === "") continue;
    else if (f.type === "number" && v.trim() !== "" && !Number.isNaN(Number(v))) out[name] = Number(v);
    else out[name] = v;
  }
  return out;
}

// pageButton gives the button that opens the review page of the gate in a
// new tab, and the place by it for the message of a refusal. The tab is
// opened on the click, before the answer is awaited, so that the browser
// does not take it for a popup; it goes to the page's address when the answer
// comes, and is closed when the request is refused. The message by the button
// also shows the page_error of the waiting gate.
function pageButton(run, gate, pageError) {
  const wrap = el("div", "pagectl");
  const b = el("button", "btn", "Open the review page");
  b.type = "button";
  b.title = `Start the review page of the gate ${gate} and open it in a new tab`;
  const msg = el("p", "pagemsg");
  // The error of the last page of the run, which the run document gives:
  // a page that failed, or a result that could not be saved. The next click
  // clears it, as a new page of the run clears it in the viewer.
  msg.textContent = pageError || "";
  msg.hidden = !pageError;
  msg.setAttribute("role", "alert");
  b.addEventListener("click", async () => {
    if (b.disabled) return;
    b.disabled = true;
    msg.hidden = true;
    const tab = window.open("", "_blank");
    if (tab) tab.opener = null;
    try {
      const resp = await apiFetch("api/runs/" + encodeURIComponent(run) + "/page", { method: "POST", headers: { Accept: "application/json" } });
      if (!resp.ok) throw new Error(`${resp.status}: ${await refusal(resp)}`);
      const address = (await resp.json()).address;
      if (!address) throw new Error("the viewer answered no address");
      if (tab) tab.location.href = "http://" + address + "/";
      else {
        msg.textContent = `The page is open at http://${address}/ (the browser blocked the new tab).`;
        msg.hidden = false;
      }
    } catch (err) {
      if (tab) tab.close();
      msg.textContent = String(err.message || err);
      msg.hidden = false;
    } finally {
      b.disabled = false;
    }
  });
  wrap.append(b, msg);
  return wrap;
}

// artifactText shows an artifact that a waiting review shows, as plain text
// in a scrollable block: its text comes from GET
// api/runs/{id}/artifacts/{name} and is set as textContent, never as markup.
function artifactText(run, name) {
  const wrap = el("div", "artifact");
  wrap.append(el("div", "artname", name));
  const pre = el("pre", "arttext", "Loading...");
  wrap.append(pre);
  apiFetch("api/runs/" + encodeURIComponent(run) + "/artifacts/" + encodeURIComponent(name))
    .then(async (resp) => {
      pre.textContent = resp.ok ? await resp.text() : `${resp.status}: ${await refusal(resp)}`;
      if (!resp.ok) pre.classList.add("err");
    })
    .catch((err) => {
      pre.textContent = String(err.message || err);
      pre.classList.add("err");
    });
  return wrap;
}

// openAnswer opens the confirm dialog of an answer, with the comment of the
// gate's box and the fields of the form, if there are any. Nothing is sent
// until the person confirms. before says that the run waits before a step that
// may change something outside.
function openAnswer(run, gate, answer, fields, before) {
  Object.assign(answerForm, { run, gate, answer, fields });
  $("answer-name").textContent = answer;
  $("answer-gate").textContent = gate;
  $("answer-at").textContent = before ? "before the step" : "at the gate";
  $("answer-then").textContent = !before ? "The run moves on as its workflow says for this answer."
    : answer === "allow" ? "The step starts, and may do what the question names." : "The run ends for good as abandoned.";
  $("answer-go-name").textContent = answer;
  $("answer-comment").value = gateForm.key === `${run}/${gate}` ? gateForm.comment : "";
  $("answer-refused").hidden = true;
  $("answer").showModal();
  $("answer-go").focus();
}

// sendAnswer sends the answer of the confirmed dialog once. A run that was
// answered is read again, so that the screen shows it moved on and the
// gate's controls are gone; a refusal shows its message in the dialog,
// which stays open.
async function sendAnswer(ev) {
  ev.preventDefault();
  if (answerForm.sending) return;
  const id = answerForm.run;
  answerForm.sending = true;
  $("answer-go").disabled = true;
  $("answer-refused").hidden = true;
  try {
    const resp = await apiFetch("api/runs/" + encodeURIComponent(id) + "/answer", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({ answer: answerForm.answer, comment: $("answer-comment").value, fields: fieldsOf(answerForm.fields) }),
    });
    if (resp.ok) {
      gateForm.key = ""; // the comment went with the answer
      $("answer").close();
      if (selected() === id) await route();
      return;
    }
    $("answer-msg").textContent = `${resp.status}: ${await refusal(resp)}`;
    $("answer-refused").hidden = false;
  } catch (err) {
    $("answer-msg").textContent = String(err.message || err);
    $("answer-refused").hidden = false;
  } finally {
    answerForm.sending = false;
    $("answer-go").disabled = false;
  }
}

// A dialog that closes with no answer sent gives its comment back to the
// gate's box, so that nothing typed is lost.
$("answer").addEventListener("close", () => {
  if (gateForm.key !== `${answerForm.run}/${answerForm.gate}`) return;
  gateForm.comment = $("answer-comment").value;
  const ta = $("gate-comment");
  if (ta) ta.value = gateForm.comment;
});
$("answerform").addEventListener("submit", (ev) => sendAnswer(ev).catch(showError));
$("answer-cancel").addEventListener("click", () => $("answer").close());

window.addEventListener("hashchange", () => route().catch(showError));
route().catch(showError);
