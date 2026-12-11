import type { Header, Line, Turn, Control } from "./contracts.gen";
import { draw, drawHud, score, transform, type View } from "./draw";
import { hudOf, marksOf } from "./debug";
import * as timing from "./timing";
import * as stats from "./stats";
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
// The watching choices survive a page refresh through localStorage; the
// map data itself comes back from the bot: a recording re-fetches, and the
// live round replays its recording file over HTTP, since the stream hands
// a fresh connection only the newest turn.
const saved = JSON.parse(localStorage.getItem("watch") ?? "{}") as {
  bot?: string;
  round?: string;
  turn?: number;
  following?: boolean;
  zoom?: number;
  center?: [number, number];
};
const persist = () => localStorage.setItem("watch", JSON.stringify(saved));
// The viewport belongs to the person watching: zoom survives round and bot
// switches, the centre goes back to auto so a differently sized map is
// still found.
const view: View = { zoom: 1 };

// A reload restores the whole view once: zoom, centre and, for offline
// rounds, the turn position. Later round switches start fresh instead of
// jumping back to where the last session was.
let bootRestore = true;

function restoreView(): void {
  if (!bootRestore) return;
  bootRestore = false;
  view.zoom = saved.zoom ?? 1;
  if (saved.center) view.center = [...saved.center];
  if (roundSel.value && !saved.following && typeof saved.turn === "number") {
    following = false;
    slider.value = String(Math.min(saved.turn, Number(slider.max)));
  }
}

function persistView(): void {
  saved.zoom = view.zoom;
  saved.center = view.center ? [...view.center] : undefined;
  persist();
}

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
    view,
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
  if (turns.length) {
    const st = stats.roundStats(turns);
    const counts = (xs: Record<string, number>) =>
      Object.entries(xs)
        .map(([k, n]) => `${k} ${n}`)
        .join(", ");
    $("round").textContent = [
      `round ${header?.round}  rev ${header?.revision}`,
      `turns ${st.turns}  interval ${(stats.medianGap(turns) / 1000).toFixed(2)} s  missed ${st.missed}  slow ${st.slow}`,
      `moves: ${counts(st.reasons) || "none"}`,
      `pockets at last observation: ${st.coins} coins, ${st.cheese} cheese`,
      `mismatches ${st.mismatchTurns}/${st.turns} turns` +
        (Object.keys(st.rules).length ? ` (${counts(st.rules)})` : ""),
    ].join("\n");
  }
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
    const line = JSON.parse(e.data) as Line;
    if (restoring) {
      pending.push(line);
      return;
    }
    take(line);
    if (line.header) void replayLive(line.header);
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
  for (const f of files.reverse()) {
    const opt = new Option(f, f);
    roundSel.add(opt);
    // Label every recording from its first bytes: the file server honours
    // HTTP Range, so the header line costs one small request, not a
    // download.
    void fetch(`${base()}/recordings/${f}`, {
      headers: { Range: "bytes=0-300" },
    })
      .then((r) => r.text())
      .then((chunk) => {
        const h = stats.headerOf(chunk);
        if (!h) return;
        opt.label =
          `${f.replace(/^test-/, "").slice(0, 15)} ` +
          `${h.revision.slice(0, 7)} ${new Date(h.started).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}`;
      })
      .catch(() => {}); // the file name stays the label
  }

  // Restore what was being watched before the refresh, now that every
  // option exists; live stays the default when the choice is gone.
  const want = saved.round ?? "";
  roundSel.value = [...roundSel.options].some((o) => o.value === want)
    ? want
    : "";
  saved.round = roundSel.value;
  persist();
  if (roundSel.value) loadRound();
}

// While the live round's history is being replayed from its recording
// file, socket lines wait here and fold in afterwards, deduplicated by
// arrival time.
let restoring = false;
let pending: Line[] = [];

// The stream hands a fresh connection only the current header and the
// newest turn, so a page refresh or a socket drop loses the round's
// history. The bot is writing the same round to its recordings; find that
// file over HTTP, replay it, then apply whatever the socket sent meanwhile.
async function replayLive(h: Header): Promise<void> {
  restoring = true;
  pending = [];
  try {
    const files: string[] = await (await fetch(`${base()}/recordings`)).json();
    const heads = await Promise.all(
      files.map(async (f) => ({
        f,
        h: stats.headerOf(
          await (
            await fetch(`${base()}/recordings/${f}`, {
              headers: { Range: "bytes=0-300" },
            })
          ).text(),
        ),
      })),
    );
    // The newest file is the current round's; match on the header the
    // stream sent, so a just-rolled round finds nothing and stays live.
    const match = heads.find(
      (x) => x.h?.round === h.round && x.h?.started === h.started,
    );
    if (match) {
      const text = await (
        await fetch(`${base()}/recordings/${match.f}`)
      ).text();
      resetView();
      for (const l of text.split("\n")) if (l) take(JSON.parse(l));
    }
  } catch {
    // discovery failed; the socket's own lines keep the view alive
  }
  restoring = false;
  for (const l of pending) {
    if (!l.turn) continue; // the live header is already ours
    const last = turns.at(-1)?.received;
    if (!last || Date.parse(l.turn.received) > Date.parse(last)) take(l);
  }
  pending = [];
  restoreView();
  show();
}

function loadRound(): void {
  resetView();
  if (roundSel.value === "sample") {
    for (const l of sampleLines) take(l);
    following = false;
    slider.value = "0";
    restoreView();
  } else if (roundSel.value) {
    void (async () => {
      const text = await (
        await fetch(`${base()}/recordings/${roundSel.value}`)
      ).text();
      for (const l of text.split("\n")) if (l) take(JSON.parse(l));
      following = false;
      slider.value = "0";
      restoreView();
      show();
    })();
  } else {
    following = true;
    lastLineAt = Date.now(); // grace before the silence alarm
    connect();
  }
  saved.turn = Number(slider.value);
  saved.following = following;
  persist();
  show();
}

roundSel.onchange = () => {
  saved.round = roundSel.value;
  persist();
  loadRound();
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
  persistView();
  show();
};
canvas.ondblclick = () => {
  view.zoom = 1;
  view.center = undefined;
  persistView();
  show();
};
// Drag pans the viewport: the centre cell moves opposite the pointer by
// the drag distance measured in cells, so the map follows the hand. With
// no explicit centre yet, it starts from the bounds' middle, the same one
// draw() would pick.
let drag: { x: number; y: number } | undefined;
canvas.onpointerdown = (e) => {
  if (!memory.bounds()) return;
  canvas.setPointerCapture(e.pointerId);
  drag = { x: e.clientX, y: e.clientY };
  canvas.classList.add("dragging");
};
canvas.onpointermove = (e) => {
  if (!drag) return;
  const b = memory.bounds();
  if (!b) return;
  const rect = canvas.getBoundingClientRect();
  const dx = ((e.clientX - drag.x) * canvas.width) / rect.width;
  const dy = ((e.clientY - drag.y) * canvas.height) / rect.height;
  drag = { x: e.clientX, y: e.clientY };
  view.center ??= [b.minX + b.w / 2, b.minY + b.h / 2];
  const { cell } = transform(canvas, b, view);
  view.center[0] -= dx / cell;
  view.center[1] -= dy / cell;
  show();
};
const dragEnd = () => {
  drag = undefined;
  canvas.classList.remove("dragging");
  persistView();
};
canvas.onpointerup = dragEnd;
canvas.onpointercancel = dragEnd;
slider.oninput = () => {
  following = false;
  saved.turn = Number(slider.value);
  saved.following = false;
  persist();
  show();
};
$("live").onclick = () => {
  following = true;
  saved.following = true;
  persist();
  show();
};
botSel.onchange = () => {
  saved.bot = botSel.value;
  persist();
  void loadBot();
};
if (saved.bot === "test" || saved.bot === "final") botSel.value = saved.bot;
void loadBot();
