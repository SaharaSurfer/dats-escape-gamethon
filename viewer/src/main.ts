import type { Header, Line, Turn, Control } from "./contracts.gen";
import { draw, drawHud, score, transform, type View } from "./draw";
import { hudOf, marksOf } from "./debug";
import * as timing from "./timing";
import { Memory } from "./world";
import { lines as sampleLines } from "./sample";

// Live bots run on the bot machine: test bot on 8081, final bot on 8082.
const host = import.meta.env.VITE_BOT_HOST || location.hostname;
const ports: Record<string, number> = { test: 8081, final: 8082 };
const me =
  localStorage.getItem("name") ||
  (prompt("Your name, shown when you switch presets") ?? "someone");
localStorage.setItem("name", me);

const $ = <T extends HTMLElement>(id: string) =>
  document.getElementById(id) as T;
const botSel = $<HTMLSelectElement>("bot");
const roundSel = $<HTMLSelectElement>("rounds");
const slider = $<HTMLInputElement>("slider");
const canvas = $<HTMLCanvasElement>("map");

let header: Header | undefined;
let turns: Turn[] = [];
let memory = new Memory();
let following = true;
let ws: WebSocket | undefined;
let driftMsg = "";
let lastLineAt = 0;
// The viewport belongs to the person watching: zoom survives round and bot
// switches, the centre goes back to auto so a differently sized map is
// still found.
const view: View = { zoom: 1 };

const base = () => `http://${host}:${ports[botSel.value]}`;

// One reset for every mode switch: a new bot, a new round, a return to the
// sample. The map memory belongs to the view's round, so it resets too.
function resetView(): void {
  header = undefined;
  turns = [];
  memory = new Memory();
  view.center = undefined;
}

// The send reply is the server's PublicError: code 0 means accepted, a
// code or error strings mean the moves were refused. Summarised here so
// the info panel never shows raw JSON.
function describeReply(reply: unknown): string {
  if (reply == null) return "none";
  const r = reply as { code?: number; errors?: string[] };
  if (r.errors?.length) return `refused: ${r.errors.join("; ")}`;
  if (typeof r.code === "number" && r.code !== 0) return `code ${r.code}`;
  return "ok";
}

// Alarms fire on both live and offline views: silence only makes sense
// live, drift is computed from whatever turns are loaded. The silence
// margin is ten seconds, several turns at the rules' one-to-two second
// period; between rounds the bot streams nothing, so a quiet stretch after
// a round is expected and the alarm text stays factual about it.
const SILENCE_MS = 10_000;

function alarms(): void {
  const quiet =
    roundSel.value === "" &&
    lastLineAt > 0 &&
    Date.now() - lastLineAt > SILENCE_MS;
  const lines = [
    ...(quiet
      ? [
          `silence: no live line for ${Math.round((Date.now() - lastLineAt) / 1000)} s`,
        ]
      : []),
    ...driftMsg.split("\n").filter(Boolean),
  ];
  const el = $("alarm");
  el.textContent = lines.join("\n");
  el.style.display = lines.length ? "block" : "none";
}
setInterval(alarms, 1000);

function show(): void {
  slider.max = String(Math.max(turns.length - 1, 0));
  if (following) slider.value = slider.max;
  const t = turns[Number(slider.value)];
  $("turn").textContent = `${slider.value} / ${turns.length}`;
  if (!t) return;
  draw(canvas, t.state, {
    marks: marksOf(t.debug),
    memory,
    turn: Number(slider.value),
  });
  drawHud(canvas, hudOf(t.debug));
  const ms = t.mismatches ?? [];
  $("mismatches").textContent = ms
    .map((m) => `${m.rule} ${m.mouseId}`)
    .join("\n");
  $("info").textContent = [
    `server ${header?.server}  round ${header?.round}`,
    `revision ${header?.revision}`,
    `score ${score(t.state)}`,
    `preset ${t.preset} (set by ${t.presetBy})`,
    `fetch ${t.fetchMs} ms  plan ${t.planMs} ms  send ${t.sendMs} ms`,
    `reply ${describeReply(t.reply)}`,
    ...(ms.length ? [`mismatches ${ms.length}`] : []),
  ].join("\n");
  const d = t.debug as { note?: string } | null;
  $("debug").textContent = d?.note ?? "";
  $("zoom").textContent = view.zoom === 1 ? "" : `${view.zoom.toFixed(1)}×`;
  timing.render($("timing") as HTMLCanvasElement, turns, Number(slider.value));
  const hs = timing.health(turns);
  $("health").textContent =
    `turns ${turns.length}  missed ${hs.filter((h) => h === "missed").length}` +
    `  slow ${hs.filter((h) => h === "slow").length}`;
  const rules = timing.drift(turns);
  driftMsg = rules.length
    ? rules.map((r) => `drift: "${r}" now mismatches often`).join("\n")
    : "";
  alarms();
  for (const b of document.querySelectorAll<HTMLButtonElement>(
    "#presets button",
  )) {
    b.classList.toggle("active", b.textContent === t.preset);
  }
}

function take(line: Line): void {
  if (line.header) {
    resetView();
    header = line.header;
  }
  if (line.turn) {
    memory.remember(line.turn.state, turns.length);
    turns.push(line.turn);
  }
}

function connect(): void {
  ws?.close();
  const sock = new WebSocket(`ws://${host}:${ports[botSel.value]}/ws`);
  ws = sock;
  sock.onopen = () => ($("status").textContent = "connected");
  sock.onclose = () => {
    if (ws !== sock) return;
    $("status").textContent = "disconnected, retrying";
    setTimeout(connect, 2000);
  };
  sock.onmessage = (e) => {
    if (roundSel.value) return;
    lastLineAt = Date.now();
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

async function loadBot(): Promise<void> {
  document.body.classList.toggle("final", botSel.value === "final");
  following = true;
  roundSel.length = 1;
  roundSel.add(new Option("sample (offline)", "sample"));
  // Clearing belongs to the mode switch, not to connect(): the socket's
  // retry loop calls connect() every two seconds and must keep whatever
  // the user is watching, offline frames included.
  resetView();
  connect();
  const names: string[] = await (await fetch(`${base()}/presets`)).json();
  $("presets").replaceChildren(
    ...names.map((n) => {
      const b = document.createElement("button");
      b.textContent = n;
      b.onclick = () => setPreset(n);
      return b;
    }),
  );
  const files: string[] = await (await fetch(`${base()}/recordings`)).json();
  for (const f of files.reverse()) roundSel.add(new Option(f, f));
}

roundSel.onchange = async () => {
  resetView();
  if (roundSel.value === "sample") {
    for (const l of sampleLines) take(l);
    following = false;
    slider.value = "0";
  } else if (roundSel.value) {
    const text = await (
      await fetch(`${base()}/recordings/${roundSel.value}`)
    ).text();
    for (const l of text.split("\n")) if (l) take(JSON.parse(l));
    following = false;
    slider.value = "0";
  } else {
    following = true;
    lastLineAt = Date.now(); // grace before the silence alarm
    connect();
  }
  show();
};
$("timing").onclick = (e) => {
  const i = timing.turnAt(
    $("timing") as HTMLCanvasElement,
    turns,
    (e as MouseEvent).offsetX,
  );
  if (i === undefined) return;
  following = false;
  slider.value = String(i);
  show();
};
// Wheel zoom anchored on the cell under the cursor: the anchored point
// stays put, so the wheel doubles as panning. Double click returns to the
// fit view.
const ZOOM_STEP = 1.25;
const ZOOM_MIN = 0.2;
const ZOOM_MAX = 10;
canvas.onwheel = (e) => {
  e.preventDefault();
  const b = memory.bounds();
  if (!b) return;
  const { cell, ox, oy } = transform(canvas, b, view);
  const rect = canvas.getBoundingClientRect();
  const px = ((e.clientX - rect.left) * canvas.width) / rect.width;
  const py = ((e.clientY - rect.top) * canvas.height) / rect.height;
  const gx = (px - ox) / cell;
  const gy = (py - oy) / cell;
  const f = e.deltaY < 0 ? ZOOM_STEP : 1 / ZOOM_STEP;
  view.zoom = Math.min(ZOOM_MAX, Math.max(ZOOM_MIN, view.zoom * f));
  const { cell: cell2 } = transform(canvas, b, {
    zoom: view.zoom,
    center: [0, 0],
  });
  view.center = [
    (canvas.width / 2 - (px - gx * cell2)) / cell2,
    (canvas.height / 2 - (py - gy * cell2)) / cell2,
  ];
  show();
};
canvas.ondblclick = () => {
  view.zoom = 1;
  view.center = undefined;
  show();
};
slider.oninput = () => {
  following = false;
  show();
};
$("live").onclick = () => {
  following = true;
  show();
};
botSel.onchange = () => void loadBot();
void loadBot();
