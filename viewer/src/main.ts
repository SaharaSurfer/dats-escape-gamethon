import type { Header, Line, Control } from "./contracts.gen";
import { draw, drawHud, transform, clampCenter } from "./draw";
import { trailColour } from "./movement";
import type { State } from "./draw";
import { hudOf, marksOf } from "./debug";
import * as timing from "./timing";
import * as stats from "./stats";
import { Memory } from "./world";
import { lines as sampleLines } from "./sample";
import { state } from "./store";

// Live bots run on the bot machine: test bot on 8081, final bot on 8082.
const host = import.meta.env.VITE_BOT_HOST || location.hostname;
const ports: Record<string, number> = { test: 8081, final: 8082 };
const me =
  localStorage.getItem("name") ||
  (prompt("Your name, shown when you switch presets") ?? "someone");
localStorage.setItem("name", me);

const $ = <T extends HTMLElement>(id: string) =>
  document.getElementById(id) as T;

// What a mouse wears: counts per slot (dto.MouseEquipment).
type MouseGear = {
  boots?: number;
  belt?: number;
  armor?: number;
  cap?: number;
};
const botSel = $<HTMLSelectElement>("bot");
const roundSel = $<HTMLSelectElement>("rounds");
const slider = $<HTMLInputElement>("slider");
const canvas = $<HTMLCanvasElement>("map");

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

function restoreView(): void {
  if (!state.bootRestore) return;
  state.bootRestore = false;
  state.view.zoom = saved.zoom ?? 1;
  if (saved.center) state.view.center = [...saved.center];
  if (roundSel.value && !saved.following && typeof saved.turn === "number") {
    state.following = false;
    slider.value = String(Math.min(saved.turn, Number(slider.max)));
  }
}

function persistView(): void {
  saved.zoom = state.view.zoom;
  saved.center = state.view.center ? [...state.view.center] : undefined;
  persist();
}

const base = () => `http://${host}:${ports[botSel.value]}`;

// One reset for every mode switch: a new bot, a new round, a return to the
// sample. The map memory belongs to the view's round, so it resets too.
function resetView(): void {
  liveReceived = "";
  recallButton.disabled = true;
  state.header = undefined;
  state.turns = [];
  state.memory = new Memory();
  state.view.center = undefined;
  lastCommands = new Map();
}

// The send reply is the server's PublicError: code 0 means accepted, a
// code or error strings mean the moves were refused. Summarised in the
// viewer's own words so the info panel never shows raw JSON.
function describeReply(reply: unknown): string {
  if (reply == null) return "ответ сервера: нет";
  const r = reply as { code?: number; errors?: string[] };
  if (r.errors?.length) return `ответ: отклонено — ${r.errors.join("; ")}`;
  if (typeof r.code === "number" && r.code !== 0) return `ответ: код ${r.code}`;
  return "ответ: принято";
}

// Why a move result stopped early, in the rules' own words (dto.MoveResult
// reason): one Russian phrase each. An absent reason is a clean run.
const REASON_RU: Record<string, string> = {
  border: "граница",
  wall: "стена",
  spawn: "спавн",
  collision: "столкновение",
  trap: "ловушка",
  teleport: "телепорт",
  invalid: "отклонено",
  noCheese: "без сыра",
  dead: "погиб",
  recalled: "отозван",
};

// The last turn's move results as one human line: how many mice ran clean
// and what stopped the rest.
function describeMoves(
  moves: { reason?: string; completed?: boolean }[],
): string {
  if (moves.length === 0) return "ходы: данных нет";
  const done = moves.filter((m) => !m.reason).length;
  const counts = new Map<string, number>();
  for (const m of moves)
    if (m.reason) counts.set(m.reason, (counts.get(m.reason) ?? 0) + 1);
  const rest = [...counts].map(([r, n]) => `${n} ${REASON_RU[r] ?? r}`);
  return `ходы: ${done} ок` + (rest.length ? `, ${rest.join(", ")}` : "");
}

// Alarms fire on both live and offline views: silence only makes sense
// live, drift is computed from whatever turns are loaded. The silence
// margin is ten seconds, several turns at the rules' one-to-two second
// period; between rounds the bot streams nothing, so a quiet stretch after
// a round is expected and the alarm text stays factual about it.
const SILENCE_MS = 10_000;

const recallButton = $<HTMLButtonElement>("recall");
let liveReceived = "";
let recallSentFor = "";

function recallSquad() {
  const latest = state.turns.at(-1);
  if (
    !latest ||
    !liveReceived ||
    latest.received !== liveReceived ||
    recallSentFor === liveReceived ||
    !state.following ||
    roundSel.value ||
    state.ws?.readyState !== WebSocket.OPEN ||
    Date.now() - state.lastLineAt > SILENCE_MS
  )
    return;
  const alive = ((latest.state as State).mice ?? []).filter(
    (m) => (m.hp ?? 0) > 0,
  );
  if (alive.length && alive.length <= 2) return alive;
}

recallButton.onclick = () => {
  const alive = recallSquad();
  if (!alive) return;
  const coins = alive.reduce((sum, m) => sum + (m.pocket?.coins ?? 0), 0);
  const which = botSel.value === "final" ? "ФИНАЛЬНЫЙ БОТ. " : "";
  if (
    !confirm(
      `${which}Отозвать мышей: ${alive.length}? Монет будет потеряно: ${coins}.`,
    )
  )
    return;
  if (!recallSquad()) return;
  const msg: Control = { recall: { by: me } };
  state.ws!.send(JSON.stringify(msg));
  recallSentFor = liveReceived;
  recallButton.disabled = true;
};

function alarms(): void {
  recallButton.disabled = !recallSquad();
  const quiet =
    roundSel.value === "" &&
    state.lastLineAt > 0 &&
    Date.now() - state.lastLineAt > SILENCE_MS;
  const lines = [
    ...(quiet
      ? [
          `тишина: живых строк нет ${Math.round((Date.now() - state.lastLineAt) / 1000)} с`,
        ]
      : []),
    ...state.driftMsg.split("\n").filter(Boolean),
  ];
  const el = $("alarm");
  el.textContent = lines.join("\n");
  el.style.display = lines.length ? "block" : "none";
}
// One timer per page, hot updates included: a re-run of this module must
// not stack a second interval.
const alarmTimer = window.setInterval(alarms, 1000);
import.meta.hot?.dispose(() => window.clearInterval(alarmTimer));

function show(): void {
  slider.max = String(Math.max(state.turns.length - 1, 0));
  if (state.following) slider.value = slider.max;
  const t = state.turns[Number(slider.value)];
  // The label shows the arena's turn number, not the slider index: a
  // recording starts mid-round, so index 0 can be turn 405.
  const turnNo = (t?.state as { turnNo?: number } | undefined)?.turnNo;
  $("turn").textContent =
    turnNo !== undefined
      ? `ход ${turnNo} (${Number(slider.value) + 1}/${state.turns.length})`
      : `${slider.value} / ${state.turns.length}`;
  recallButton.disabled = !recallSquad();
  if (!t) return;
  // The camera can never point off the map, whatever a restored view or a
  // drag tried.
  const b = state.memory.bounds();
  if (b) clampCenter(canvas, b, state.view);
  try {
    draw(canvas, t.state, {
      turns: state.turns,
      marks: marksOf(t.debug),
      memory: state.memory,
      turn: Number(slider.value),
      view: state.view,
    });
    drawHud(canvas, hudOf(t.debug));
  } catch (err) {
    // A stale kept state after a code change must never freeze the page
    // silently; the version gate in store.ts is the real fix, this makes
    // any leftover failure visible.
    console.error("render failed", err);
    const el = $("alarm");
    el.textContent = `ошибка отрисовки: ${err instanceof Error ? err.message : String(err)}`;
    el.style.display = "block";
    return;
  }
  const ms = t.mismatches ?? [];
  $("mismatches").textContent = ms
    .map(
      (m) => `${m.rule} ${m.mouseId ? state.memory.mouseNo(m.mouseId) : "?"}`,
    )
    .join("\n");
  // The state as the viewer reads it: who is where and how it stands —
  // the bot's own diagnostics go last, small.
  const arena = t.state as {
    mice?: {
      id?: string;
      position?: number[];
      hp?: number;
      pocket?: { coins?: number; cheese?: number };
      equipment?: MouseGear;
    }[];
    enemy?: { hp?: number; pocket?: { coins?: number } }[];
    moves?: { reason?: string; completed?: boolean }[];
  };
  const mice = arena.mice ?? [];
  const foe = arena.enemy ?? [];
  const pocket = mice.reduce(
    (a, m) => ({
      coins: a.coins + (m.pocket?.coins ?? 0),
      cheese: a.cheese + (m.pocket?.cheese ?? 0),
    }),
    { coins: 0, cheese: 0 },
  );
  $("info").textContent = [
    `сервер ${state.header?.server ?? "—"}  раунд ${state.header?.round ?? "—"}`,
    `мышей на карте: ${mice.length}` +
      (mice.length ? `, HP ${mice.map((m) => m.hp ?? 0).join("/")}` : ""),
    `в карманах: ${pocket.coins} монет, ${pocket.cheese} сыра`,
    `врагов видно: ${foe.length}` +
      (foe.length
        ? `, HP ${foe.map((e) => e.hp ?? 0).join("/")}, монет ${foe.reduce((a, e) => a + (e.pocket?.coins ?? 0), 0)}`
        : ""),
    describeMoves(arena.moves ?? []),
    `пресет ${t.preset} (задал ${t.presetBy})`,
    describeReply(t.reply),
    `задержки: приём ${t.fetchMs} · план ${t.planMs} · отправка ${t.sendMs} мс`,
    ...(ms.length ? [`расхождений с предсказанием: ${ms.length}`] : []),
  ].join("\n");
  const d = t.debug as { note?: string } | null;
  $("debug").textContent = d?.note ?? "";
  $("zoom").textContent =
    state.view.zoom === 1
      ? ""
      : `${state.view.zoom < 1 ? state.view.zoom.toFixed(2) : state.view.zoom.toFixed(1)}×`;
  timing.render(
    $("timing") as HTMLCanvasElement,
    state.turns,
    Number(slider.value),
  );
  if (state.turns.length) {
    const st = stats.roundStats(state.turns);
    const counts = (xs: Record<string, number>) =>
      Object.entries(xs)
        .map(([k, n]) => `${n} ${REASON_RU[k] ?? k}`)
        .join(", ");
    $("round").textContent = [
      `раунд ${state.header?.round ?? "—"}  сборка ${state.header?.revision ?? "—"}`,
      `ходов ${st.turns}  шаг ${(stats.medianGap(state.turns) / 1000).toFixed(2)} с  пропущено ${st.missed}  поздних ${st.slow}`,
      `результаты ходов: ${counts(st.reasons) || "нет"}`,
      `карманы на последнем наблюдении: ${st.coins} монет, ${st.cheese} сыра`,
      `расхождения: ${st.mismatchTurns}/${st.turns} ходов` +
        (Object.keys(st.rules).length
          ? ` (${Object.keys(st.rules).join(", ")})`
          : ""),
    ].join("\n");
  }
  const rules = timing.drift(state.turns);
  state.driftMsg = rules.length
    ? rules
        .map((r) => `дрейф: правило "${r}" стало часто расходиться`)
        .join("\n")
    : "";
  alarms();
  // One card per live mouse: the button aims the view's centre at that
  // mouse's cell for the drawn turn, and the line under it reads that
  // mouse's pocket (coins, cheese) and worn equipment.
  const ABBR: [keyof MouseGear, string][] = [
    ["boots", "bo"],
    ["belt", "be"],
    ["armor", "ar"],
    ["cap", "ca"],
  ];
  $("mice").replaceChildren(
    ...mice.map((m) => {
      const card = document.createElement("div");
      card.className = "mouse-card";
      const no = state.memory.mouseNo(m.id);
      const b = document.createElement("button");
      b.textContent = no;
      b.style.borderBottom = `3px solid ${trailColour(no)}`;
      b.title = `центр карты на мыши ${no}`;
      b.onclick = () => {
        if (!m.position) return;
        state.view.center = [m.position[0] + 0.5, m.position[1] + 0.5];
        persistView();
        show();
      };
      const inv = document.createElement("div");
      inv.className = "inv";
      const parts = [
        `<span><i class="sw coin"></i>${m.pocket?.coins ?? 0}</span>`,
        `<span><i class="sw cheese"></i>${m.pocket?.cheese ?? 0}</span>`,
      ];
      const gear = m.equipment ?? {};
      for (const [k, ab] of ABBR) {
        const n = gear[k] ?? 0;
        if (n > 0)
          parts.push(`<span class="chip">${ab}${n > 1 ? n : ""}</span>`);
      }
      inv.innerHTML = parts.join("");
      card.append(b, inv);
      return card;
    }),
  );
  for (const b of document.querySelectorAll<HTMLButtonElement>(
    "#presets button",
  )) {
    b.classList.toggle("active", b.textContent === t.preset);
  }
}

function take(line: Line): void {
  if (line.header) {
    // A header for the same round is a bot restart: the recording file
    // rotated mid-round, the round and everything seen continue. Only a
    // new round id resets the view.
    if (state.header?.round !== line.header.round) resetView();
    state.header = line.header;
  }
  if (line.turn) {
    // The state's move results answer the command sent on the previous
    // line: a refusal with reason "spawn" marks the cell the path was
    // denied at, a death marks the cell the mouse fell on. A completed
    // dash feeds the kill inference: its target and strike direction
    // come from that command, the target's HP and facing from the state
    // the command planned on.
    const prev = state.turns.at(-1)?.state as
      | {
          enemy?: {
            id?: string;
            position?: number[];
            facing?: string;
            hp?: number;
            equipment?: { armor?: number };
          }[];
          mice?: { id?: string; position?: number[] }[];
        }
      | undefined;
    const results =
      (
        line.turn.state as {
          moves?: {
            mouseId?: string;
            reason?: string;
            position?: number[];
            steps?: number;
            action?: string;
            completed?: boolean;
          }[];
        }
      ).moves ?? [];
    for (const r of results) {
      if (r.reason === "dead") {
        state.memory.rememberDeath(r.position, state.turns.length);
      } else if (r.reason === "spawn" && r.mouseId) {
        const path = lastCommands.get(r.mouseId);
        const denied = path?.[r.steps ?? path.length];
        if (denied) state.memory.rememberSpawn(denied, state.turns.length);
      }
      const target =
        r.action === "dash" && r.completed
          ? lastDashes.get(r.mouseId ?? "")
          : undefined;
      if (target && r.mouseId) {
        const enemy = prev?.enemy?.find((e) => e.id === target);
        const path = lastCommands.get(r.mouseId);
        const dir = dashDir(
          path,
          prev?.mice?.find((m) => m.id === r.mouseId),
        );
        state.memory.noteDash(r.mouseId, dir, enemy, state.turns.length - 1);
      }
    }
    state.memory.remember(line.turn.state, state.turns.length);
    state.turns.push(line.turn);
    // This line's command is what the next line's results answer.
    lastCommands = new Map();
    lastDashes = new Map();
    const cmd = line.turn.moves as {
      mice?: { id?: string; path?: number[][]; target?: string }[];
    } | null;
    for (const m of cmd?.mice ?? []) {
      if (m.id && m.path) lastCommands.set(m.id, m.path);
      if (m.id && m.target) lastDashes.set(m.id, m.target);
    }
  }
}

function connect(): void {
  state.ws?.close();
  const sock = new WebSocket(`ws://${host}:${ports[botSel.value]}/ws`);
  state.ws = sock;
  sock.onopen = () => ($("status").textContent = "connected");
  sock.onclose = () => {
    if (state.ws !== sock) return;
    liveReceived = "";
    recallButton.disabled = true;
    $("status").textContent = "disconnected, retrying";
    setTimeout(connect, 2000);
  };
  sock.onmessage = (e) => {
    if (state.ws !== sock || roundSel.value) return;
    state.lastLineAt = Date.now();
    try {
      const line = JSON.parse(e.data) as Line;
      if (line.turn) liveReceived = line.turn.received;
      if (restoring) {
        pending.push(line);
        return;
      }
      take(line);
      if (line.header) void replayLive(line.header);
      show();
    } catch (err) {
      // A torn live line must not break the stream.
      console.error("bad live line", err);
    }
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
  state.ws?.send(JSON.stringify(msg));
}

async function loadBot(): Promise<void> {
  document.body.classList.toggle("final", botSel.value === "final");
  state.following = true;
  roundSel.length = 1;
  roundSel.add(new Option("sample (offline)", "sample"));
  // Clearing belongs to the mode switch, not to connect(): the socket's
  // retry loop calls connect() every two seconds and must keep whatever
  // the user is watching, offline frames included.
  resetView();
  connect();
  void fillIdle();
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
    // The name carries the stamp and the round id; the bot's revision
    // would need a Range request, which the file server's CORS does not
    // admit yet, so the label stays name-derived for now.
    const m = f.match(/^(test|final)-(\d{8})-(\d{6})-\d+-(.+)\.jsonl$/);
    if (m) {
      opt.label = `${m[2].slice(4)}.${m[3].slice(0, 2)}:${m[3].slice(2)} ${m[4]}`;
      opt.title = f;
    }
    roundSel.add(opt);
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
// The command of the last taken line, by mouse: the next line's move
// results answer it (spawn refusals, deaths), and its dash targets name
// which enemy a completed dash struck.
let lastCommands = new Map<string, number[][]>();
let lastDashes = new Map<string, string>();

// The direction a dash struck along: its last path step, or, with only
// the target's cell recorded, the step from the mouse's standing cell.
function dashDir(
  path: number[][] | undefined,
  mouse: { position?: number[] } | undefined,
): [number, number] {
  if (path && path.length >= 2) {
    const [ax, ay] = path[path.length - 2] as number[];
    const [bx, by] = path[path.length - 1] as number[];
    return [bx - ax, by - ay];
  }
  if (path?.length === 1 && mouse?.position)
    return [path[0][0] - mouse.position[0], path[0][1] - mouse.position[1]];
  return [0, 0];
}

// The stream hands a fresh connection only the current header and the
// newest turn, so a page refresh or a socket drop loses the round's
// history. A round spans many recording files — the bot rotates the file
// on every restart — so replay all of them, oldest first, skipping turns
// already held and torn lines left where a restart cut a write short.
async function replayLive(h: Header): Promise<void> {
  restoring = true;
  pending = [];
  try {
    for (let attempt = 0; attempt < 3; attempt++) {
      const files: string[] = await (
        await fetch(`${base()}/recordings`)
      ).json();
      const matches = files.filter((f) => f.includes(`-${h.round}.jsonl`));
      if (matches.length) {
        const held = new Set(state.turns.map((t) => t.received));
        for (const f of matches) {
          const text = await (await fetch(`${base()}/recordings/${f}`)).text();
          for (const l of text.split("\n")) {
            if (!l) continue;
            try {
              const parsed = JSON.parse(l) as Line;
              if (parsed.turn) {
                if (held.has(parsed.turn.received)) continue;
                held.add(parsed.turn.received);
              }
              take(parsed);
            } catch {
              // a torn line at a restart boundary: skip, keep the rest
            }
          }
        }
        break;
      }
      if (attempt < 2) await new Promise((r) => setTimeout(r, 1200));
    }
  } catch {
    // discovery failed; the socket's own lines keep the view alive
  }
  restoring = false;
  for (const l of pending) {
    if (!l.turn) continue; // the live header is already ours
    const last = state.turns.at(-1)?.received;
    if (!last || Date.parse(l.turn.received) > Date.parse(last)) take(l);
  }
  pending = [];
  restoreView();
  show();
}

// Between rounds the bot streams nothing: a page that (re)connects in the
// gap sits blank until the next round starts. Fill the view from the
// newest recording on disk instead; the next live header takes over when
// the round begins.
async function fillIdle(): Promise<void> {
  await new Promise((r) => setTimeout(r, 700));
  if (roundSel.value !== "" || restoring || state.turns.length > 0) return;
  try {
    const files: string[] = await (await fetch(`${base()}/recordings`)).json();
    const f = files.at(-1);
    if (!f) return;
    const text = await (await fetch(`${base()}/recordings/${f}`)).text();
    if (roundSel.value !== "" || state.turns.length > 0) return;
    for (const l of text.split("\n")) {
      if (!l) continue;
      try {
        take(JSON.parse(l));
      } catch {
        // a torn line at a restart boundary: skip, keep the rest
      }
    }
    restoreView();
    show();
  } catch {
    // stay as-is until the bot talks
  }
}

function loadRound(): void {
  resetView();
  if (roundSel.value === "sample") {
    for (const l of sampleLines) take(l);
    state.following = false;
    slider.value = "0";
    restoreView();
  } else if (roundSel.value) {
    void (async () => {
      const text = await (
        await fetch(`${base()}/recordings/${roundSel.value}`)
      ).text();
      for (const l of text.split("\n")) {
        if (!l) continue;
        try {
          take(JSON.parse(l));
        } catch {
          // a torn line at a restart boundary: skip, keep the rest
        }
      }
      state.following = false;
      slider.value = "0";
      restoreView();
      show();
    })();
  } else {
    state.following = true;
    state.lastLineAt = Date.now(); // grace before the silence alarm
    connect();
    void fillIdle();
  }
  saved.turn = Number(slider.value);
  saved.following = state.following;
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
    state.turns,
    (e as MouseEvent).offsetX,
  );
  if (i === undefined) return;
  state.following = false;
  slider.value = String(i);
  show();
};
// Wheel zoom anchored on the cell under the cursor: the anchored point
// stays put, so the wheel doubles as panning. Double click returns to the
// fit view.
const ZOOM_STEP = 1.25;
const ZOOM_MIN = 0.02;
const ZOOM_MAX = 20;
canvas.onwheel = (e) => {
  e.preventDefault();
  const b = state.memory.bounds();
  if (!b) return;
  const { cell, ox, oy } = transform(canvas, b, state.view);
  const rect = canvas.getBoundingClientRect();
  const px = ((e.clientX - rect.left) * canvas.width) / rect.width;
  const py = ((e.clientY - rect.top) * canvas.height) / rect.height;
  const gx = (px - ox) / cell;
  const gy = (py - oy) / cell;
  const f = e.deltaY < 0 ? ZOOM_STEP : 1 / ZOOM_STEP;
  state.view.zoom = Math.min(ZOOM_MAX, Math.max(ZOOM_MIN, state.view.zoom * f));
  const { cell: cell2 } = transform(canvas, b, {
    zoom: state.view.zoom,
    center: [0, 0],
  });
  state.view.center = [
    (canvas.width / 2 - (px - gx * cell2)) / cell2,
    (canvas.height / 2 - (py - gy * cell2)) / cell2,
  ];
  clampCenter(canvas, b, state.view);
  persistView();
  show();
};
canvas.ondblclick = () => {
  state.view.zoom = 1;
  state.view.center = undefined;
  persistView();
  show();
};
// Drag pans the viewport: the centre cell moves opposite the pointer by
// the drag distance measured in cells, so the map follows the hand. With
// no explicit centre yet, it starts from the bounds' middle, the same one
// draw() would pick.
let drag: { x: number; y: number } | undefined;
canvas.onpointerdown = (e) => {
  if (!state.memory.bounds()) return;
  canvas.setPointerCapture(e.pointerId);
  drag = { x: e.clientX, y: e.clientY };
  canvas.classList.add("dragging");
};
canvas.onpointermove = (e) => {
  if (!drag) return;
  const b = state.memory.bounds();
  if (!b) return;
  const rect = canvas.getBoundingClientRect();
  const dx = ((e.clientX - drag.x) * canvas.width) / rect.width;
  const dy = ((e.clientY - drag.y) * canvas.height) / rect.height;
  drag = { x: e.clientX, y: e.clientY };
  state.view.center ??= [b.minX + b.w / 2, b.minY + b.h / 2];
  const { cell } = transform(canvas, b, state.view);
  state.view.center[0] -= dx / cell;
  state.view.center[1] -= dy / cell;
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
  state.following = false;
  saved.turn = Number(slider.value);
  saved.following = false;
  persist();
  show();
};
$("live").onclick = () => {
  state.following = true;
  saved.following = true;
  persist();
  show();
};
botSel.onchange = () => {
  saved.bot = botSel.value;
  persist();
  void loadBot();
};

// The map fills the window: the canvas buffer matches its CSS size times
// the device pixel ratio, so the drawing stays crisp and the transform
// math keeps working in real pixels.
function resize(): void {
  const dpr = window.devicePixelRatio || 1;
  const map = $("map") as HTMLCanvasElement;
  map.width = Math.max(200, Math.floor(map.clientWidth * dpr));
  map.height = Math.max(200, Math.floor(map.clientHeight * dpr));
  const t = $("timing") as HTMLCanvasElement;
  t.width = Math.max(200, Math.floor(t.clientWidth * dpr));
  t.height = Math.floor(110 * dpr);
  show();
}
window.onresize = resize;

// Accept hot updates of this module and its dependencies: vite re-runs
// this file instead of reloading the page, and the state in store.ts
// survives, so a landed feature never wipes the map.
if (import.meta.hot) import.meta.hot.accept();
if (import.meta.hot?.data.ran) {
  // A hot update, not a boot: the handlers above are rebound already.
  // Reconnect the socket so its handlers use the new code and repaint
  // from the kept state; a live round refills from its recording file.
  resize();
  if (roundSel.value === "") connect();
  show();
} else {
  if (import.meta.hot) import.meta.hot.data.ran = true;
  resize();
  if (saved.bot === "test" || saved.bot === "final") botSel.value = saved.bot;
  void loadBot();
}
