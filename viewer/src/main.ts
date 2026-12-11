import type { Control, Header, Line, Turn } from "./contracts.gen";
import { demoState } from "./demo";
import { draw, score } from "./draw";
import { analyze, parseRecording, type RoundStats } from "./stats";
import { drawTiming } from "./timing";

// Live bots run on the bot machine: test bot on 8081, final bot on 8082.
// The team opens the viewer from their own machines, so the default host is
// the bot machine's name; VITE_BOT_HOST overrides it.
const host = import.meta.env.VITE_BOT_HOST || "am-hub";
const ports: Record<string, number> = { test: 8081, final: 8082 };
const me =
  localStorage.getItem("name") ||
  (prompt("Your name, shown when you switch presets") ?? "someone");
localStorage.setItem("name", me);

const $ = <T extends HTMLElement>(id: string) =>
  document.getElementById(id) as T;
const botSel = $<HTMLSelectElement>("bot");
const slider = $<HTMLInputElement>("slider");
const canvas = $<HTMLCanvasElement>("map");
const timings = $<HTMLCanvasElement>("timings");
const roundsBody = $<HTMLTableSectionElement>("roundsBody");

let header: Header | undefined;
let turns: Turn[] = [];
let following = true;
let ws: WebSocket | undefined;
// "" follows the live stream; a recording name shows that recording.
let selected = "";
// Cancels the background stats scan when the bot or the page changes.
let scan = 0;

const base = () => `http://${host}:${ports[botSel.value]}`;
const stats = new Map<string, RoundStats>();
const rows = new Map<string, HTMLTableRowElement>();

function fillRow(name: string): void {
  const row = rows.get(name);
  if (!row) return;
  const s = stats.get(name);
  const cells = row.children as HTMLCollection;
  const set = (i: number, text: string, title?: string): void => {
    const c = cells[i] as HTMLElement;
    c.textContent = text;
    if (title) c.title = title;
  };
  if (!s) {
    for (let i = 1; i < cells.length; i++) set(i, "-");
    return;
  }
  const rate = (n: number) => `${n}/${s.pairs}`;
  set(1, `${s.firstTurn}..${s.lastTurn}`, `${s.frames} frames`);
  set(
    2,
    `${s.lastScore} (${s.scoreDelta >= 0 ? "+" : ""}${s.scoreDelta})`,
    "last score (delta)",
  );
  set(3, String(s.deaths), "deaths (deathCount deltas)");
  set(4, String(s.skipped), "skipped game ticks");
  set(5, rate(s.late), "adjacent pairs with a late move receipt");
  set(6, rate(s.movement), "adjacent pairs with a movement mismatch");
  set(7, rate(s.body), "adjacent pairs with a body mismatch");
  set(8, s.revision.slice(0, 7), s.revision);
}

function addRow(name: string, label = name): HTMLTableRowElement {
  const row = document.createElement("tr");
  const name_ = document.createElement("td");
  name_.textContent = label;
  name_.className = "name";
  row.append(name_);
  for (let i = 1; i < 9; i++) row.append(document.createElement("td"));
  fillRow(name);
  row.onclick = () => {
    if (name) void loadRecording(name);
    else goLive();
  };
  rows.set(name, row);
  roundsBody.append(row);
  return row;
}

function markActive(): void {
  for (const [name, row] of rows)
    row.classList.toggle("active", name === selected);
}

function show(): void {
  slider.max = String(Math.max(turns.length - 1, 0));
  if (following) slider.value = slider.max;
  const t = turns[Number(slider.value)];
  $("turn").textContent = `${slider.value} / ${turns.length}`;
  if (!t) {
    // Nothing live or recorded yet: show the openapi example state.
    draw(canvas, demoState());
    drawTiming(timings, [], -1);
    $("info").textContent = "demo state from the openapi example";
    return;
  }
  draw(canvas, t.state);
  drawTiming(timings, turns, Number(slider.value));
  $("info").textContent = [
    `server ${header?.server}  round ${header?.round}`,
    `revision ${header?.revision}`,
    `score ${score(t.state)}`,
    `preset ${t.preset} (set by ${t.presetBy})`,
    `fetch ${t.fetchMs} ms  plan ${t.planMs} ms  send ${t.sendMs} ms`,
    `reply ${JSON.stringify(t.reply)}`,
    `debug ${JSON.stringify(t.debug)}`,
  ].join("\n");
  for (const b of document.querySelectorAll<HTMLButtonElement>(
    "#presets button",
  )) {
    b.classList.toggle("active", b.textContent === t.preset);
  }
}

function take(line: Line): void {
  if (line.header) {
    header = line.header;
    turns = [];
  }
  if (line.turn) turns.push(line.turn);
}

function connect(): void {
  ws?.close();
  header = undefined;
  turns = [];
  const sock = new WebSocket(`ws://${host}:${ports[botSel.value]}/ws`);
  ws = sock;
  sock.onopen = () => ($("status").textContent = "connected");
  sock.onclose = () => {
    if (ws !== sock) return;
    $("status").textContent = `no stream at ${sock.url}, retrying`;
    setTimeout(connect, 2000);
  };
  sock.onmessage = (e) => {
    if (selected) return;
    take(JSON.parse(e.data));
    show();
  };
}

function setPreset(name: string): void {
  if (
    botSel.value === "final" &&
    !confirm(`Switch the FINAL bot to "${name}"?`)
  ) {
    return;
  }
  const msg: Control = { setPreset: { name, by: me } };
  ws?.send(JSON.stringify(msg));
}

async function loadRecording(name: string): Promise<void> {
  selected = name;
  markActive();
  try {
    const text = await (await fetch(`${base()}/recordings/${name}`)).text();
    if (selected !== name) return;
    ({ header, turns } = parseRecording(text));
  } catch (e) {
    $("status").textContent = `cannot load ${name}: ${e}`;
    return;
  }
  following = false;
  slider.value = "0";
  show();
}

function goLive(): void {
  selected = "";
  markActive();
  following = true;
  connect();
  show();
}

// The rounds list: every recording with its stats, filled in as a
// background scan fetches them newest first.
async function scanStats(names: string[]): Promise<void> {
  const gen = ++scan;
  for (const name of names) {
    if (gen !== scan) return;
    if (stats.has(name)) {
      fillRow(name);
      continue;
    }
    try {
      const text = await (await fetch(`${base()}/recordings/${name}`)).text();
      if (gen !== scan) return;
      const parsed = parseRecording(text);
      stats.set(name, analyze(parsed.header, parsed.turns));
    } catch {
      // The bot may have dropped it mid-scan; leave the row dashed.
      continue;
    }
    fillRow(name);
  }
}

async function loadBot(): Promise<void> {
  document.body.classList.toggle("final", botSel.value === "final");
  selected = "";
  following = true;
  stats.clear();
  rows.clear();
  roundsBody.replaceChildren();
  addRow("", "live");
  connect();
  try {
    const presets: string[] = await (await fetch(`${base()}/presets`)).json();
    $("presets").replaceChildren(
      ...presets.map((n) => {
        const b = document.createElement("button");
        b.textContent = n;
        b.onclick = () => setPreset(n);
        return b;
      }),
    );
    const names: string[] = await (await fetch(`${base()}/recordings`)).json();
    if (selected) return;
    for (const f of names) addRow(f);
    markActive();
    void scanStats(names);
  } catch (e) {
    $("status").textContent = `bot unreachable at ${base()}: ${e}`;
  }
}

slider.oninput = () => {
  following = false;
  show();
};
$("live").onclick = () => goLive();
botSel.onchange = () => void loadBot();
void loadBot();
