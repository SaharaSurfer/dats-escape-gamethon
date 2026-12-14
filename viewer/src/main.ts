import { attacksAt, dashStatus } from "./attacks";
import { BeliefHistory } from "./belief";
import { evacuated } from "./exit";
import { causeText, fatalEvents, roundDeaths, type Death } from "./deaths";
import { denseSummary, denseTable, roundKey } from "./dense";
import type { Round } from "./dense.gen";
import type { Header, Line, Control, Turn } from "./contracts.gen";
import { draw, drawHud, drawMovers, transform, clampCenter } from "./draw";
import { carry, glides, noGlides, type Glides } from "./glide";
import { trailColour } from "./movement";
import type { State } from "./draw";
import { mouseGoals } from "./goals";
import { hudOf, marksOf, shutOf, waypointResult } from "./debug";
import {
  waypointState,
  livingIds,
  recipients,
  type Audience,
} from "./waypoints";
import * as timing from "./timing";
import * as stats from "./stats";
import { Memory } from "./world";
import { lines as sampleLines } from "./sample";
import { state } from "./store";
import { SAFE_CLASSES, safeAt } from "./safe";
import { LANE_LEGEND, lanesAt } from "./lanes";

// Live bots run on the bot machine: test bot on 8081, final bot on 8082.
// A bot that only serves recordings, and plays no round, listens on 8083,
// or on VITE_RECORDINGS_PORT beside the bots already running.
const host = import.meta.env.VITE_BOT_HOST || location.hostname;
const ports: Record<string, number> = {
  test: 8081,
  final: 8082,
  recordings: Number(import.meta.env.VITE_RECORDINGS_PORT) || 8083,
};
const me =
  localStorage.getItem("name") ||
  (prompt("Your name, shown when you switch presets") ?? "someone");
localStorage.setItem("name", me);

const $ = <T extends HTMLElement>(id: string) =>
  document.getElementById(id) as T;

const equipmentKeys = ["boots", "belt", "armor", "cap"] as const;
const itemNames = {
  coin: "Монеты",
  cheese: "Сыр",
  boots: "Сапоги",
  belt: "Пояс",
  armor: "Броня",
  cap: "Кепка",
};

const columns = $("roster-columns");
while (columns.children.length > 2) columns.lastElementChild!.remove();
for (const item of ["coin", "cheese", ...equipmentKeys] as const) {
  const th = document.createElement("th");
  th.scope = "col";
  th.title = itemNames[item];
  th.setAttribute("aria-label", itemNames[item]);
  const icon = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  icon.setAttribute("aria-hidden", "true");
  const use = document.createElementNS(icon.namespaceURI, "use");
  use.setAttribute("href", "#item-" + item);
  icon.append(use);
  th.append(icon);
  columns.append(th);
}

if (!import.meta.hot?.data.ran)
  $<HTMLDetailsElement>("legend").open = window.matchMedia(
    "(min-width: 900px) and (min-height: 600px)",
  ).matches;

const botSel = $<HTMLSelectElement>("bot");
const roundSel = $<HTMLSelectElement>("rounds");
const slider = $<HTMLInputElement>("slider");
const lateSelect = $<HTMLSelectElement>("late-turn");
const attackSelect = $<HTMLSelectElement>("attack-turn");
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
  trailLifetime?: number;
  safeLayer?: boolean;
  hiddenLayer?: boolean;
  laneLayer?: boolean;
  zoom?: number;
  center?: [number, number];
  belief?: boolean;
};
const persist = () => localStorage.setItem("watch", JSON.stringify(saved));

const trailLife = $<HTMLInputElement>("trail-life");
let trailLifetime = saved.trailLifetime ?? trailLife.valueAsNumber;
trailLife.value = String(trailLifetime);
trailLife.oninput = () => {
  const turns = trailLife.valueAsNumber;
  if (!trailLife.validity.valid || !Number.isSafeInteger(turns)) return;
  saved.trailLifetime = trailLifetime = turns;
  persist();
  show();
};
trailLife.onblur = () => {
  trailLife.value = String(trailLifetime);
};

// The safe-cell layer (safe.ts) shows with its legend while ticked.
const safeLayer = $<HTMLInputElement>("safe-layer");
safeLayer.checked = saved.safeLayer ?? false;
$("safe-legend").replaceChildren(
  ...[...new Set(Object.values(SAFE_CLASSES))].map(({ color, label }) => {
    const row = document.createElement("span");
    const swatch = document.createElement("i");
    swatch.className = "sw";
    swatch.style.background = color;
    row.append(swatch, label);
    return row;
  }),
);
const showSafeLegend = () => {
  $("safe-legend").hidden = !safeLayer.checked;
};
showSafeLegend();
safeLayer.onchange = () => {
  saved.safeLayer = safeLayer.checked;
  persist();
  showSafeLegend();
  show();
};

// The ball-lane layer (lanes.ts) shows with its legend while ticked.
const laneLayer = $<HTMLInputElement>("lane-layer");
laneLayer.checked = saved.laneLayer ?? false;
$("lane-legend").replaceChildren(
  ...LANE_LEGEND.map(({ color, label }) => {
    const row = document.createElement("span");
    const swatch = document.createElement("i");
    swatch.className = "sw";
    swatch.style.background = color;
    row.append(swatch, label);
    return row;
  }),
);
const showLaneLegend = () => {
  $("lane-legend").hidden = !laneLayer.checked;
};
showLaneLegend();
laneLayer.onchange = () => {
  saved.laneLayer = laneLayer.checked;
  persist();
  showLaneLegend();
  show();
};

// A simulated round's hidden traps (contracts.HiddenTraps) show with their
// legend while ticked; unticked, the map is what the bot knew.
const hiddenLayer = $<HTMLInputElement>("hidden-layer");
hiddenLayer.checked = saved.hiddenLayer ?? false;
hiddenLayer.onchange = () => {
  saved.hiddenLayer = hiddenLayer.checked;
  persist();
  show();
};

// The predicted map layer, on unless the human turned it off.
const beliefOn = $<HTMLInputElement>("belief-on");
beliefOn.checked = saved.belief ?? true;
beliefOn.onchange = () => {
  saved.belief = beliefOn.checked;
  persist();
  show();
};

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
  showTurnTick();
  waypointFeedback = undefined;
  orderAudience.value = "all";
  picked.clear();
  deathLog = { url: "", retry: 0, events: [] };
  $("panel-content").hidden = true;
  $("round-details").hidden = true;
  densePanel.open = false;
  $<HTMLDetailsElement>("round-details").open = false;
  showPreset();
  $("context").textContent = "Ожидаем раунд";
  recallButton.disabled = true;
  state.header = undefined;
  state.turns = [];
  resetTurnLists();
  state.memory = new Memory();
  state.belief = new BeliefHistory();
  state.view.center = undefined;
  lastCommands = new Map();
}

const strategies: Record<string, string> = {
  column: "Колонна",
  frontier: "Поиск прохода",
  RAIDER: "Патруль",
  portal: "К порталу",
  default: "Основная",
};

const outcomes: Record<string, string> = {
  border: "Достигла границы карты",
  wall: "Упёрлась в стену",
  spawn: "Вход в стартовую зону закрыт",
  collision: "Путь перекрыла другая мышь",
  trap: "Сработала ловушка",
  teleport: "Попала в телепорт",
  invalid: "Команда отклонена",
  noCheese: "Не хватило сыра",
  dead: "Погибла",
  recalled: "Отозвана",
};

// The recorder writes the team's event log separately, every ten turns.
let deathLog = {
  url: "",
  retry: 0,
  events: [] as ReturnType<typeof fatalEvents>,
};
function refreshDeathLog() {
  const h = state.header;
  if (!h || roundSel.value === "sample" || !state.turns.length) return;
  const url =
    base() + "/recordings/" + encodeURIComponent(roundKey(h) + ".logs.jsonl");
  if (deathLog.url !== url) deathLog = { url, retry: 0, events: [] };
  const source = deathLog;
  if (Date.now() < source.retry) return;
  source.retry = Infinity;
  void (async () => {
    try {
      const response = await fetch(url, {
        cache: "no-cache",
        signal: AbortSignal.timeout(8000),
      });
      if (!response.ok) return;
      const events = fatalEvents(await response.text());
      if (source !== deathLog) return;
      source.events = events;
      show();
    } catch {
      /* Without a team log the move result still supplies a death marker. */
    } finally {
      source.retry = Date.now() + 15000;
    }
  })();
}

// The dense numbers load each time the panel opens, so a live round's
// are as fresh as its recording.
const densePanel = $<HTMLDetailsElement>("dense");
densePanel.ontoggle = () => {
  if (densePanel.open) void refreshDense();
};
async function refreshDense() {
  const h = state.header;
  const status = $("dense-status");
  $("dense-table").replaceChildren();
  if (!h || roundSel.value === "sample") {
    status.textContent = "Показатели считает бот по своим записям.";
    return;
  }
  status.textContent = "Загрузка…";
  try {
    const response = await fetch(
      `${base()}/dense/${encodeURIComponent(roundKey(h))}`,
      { cache: "no-cache", signal: AbortSignal.timeout(15000) },
    );
    if (!response.ok) throw new Error(await response.text());
    const round = (await response.json()) as Round;
    if (state.header?.round !== h.round || !densePanel.open) return;
    status.textContent = denseSummary(round);
    $("dense-table").replaceChildren(denseTable(round));
  } catch {
    if (state.header?.round === h.round)
      status.textContent = "Бот не отдал показатели.";
  }
}

let lossCache:
  { turn: Turn; events: typeof deathLog.events; deaths: Death[] } | undefined;
function lossesAt(index: number) {
  const turn = state.turns[index];
  if (lossCache?.turn !== turn || lossCache.events !== deathLog.events)
    lossCache = {
      turn,
      events: deathLog.events,
      deaths: roundDeaths(state.turns.slice(0, index + 1), deathLog.events),
    };
  return lossCache.deaths;
}

function showPanel(t: Turn, arena: State, index: number, deaths: Death[]) {
  $("panel-content").hidden = false;
  $("round-details").hidden = false;
  const round = (arena.roundId ?? state.header?.round)?.split("-")[0];
  $("context").textContent = round ? `Раунд ${round}` : "Раунд";
  const alive = (arena.mice ?? []).filter((m) => (m.hp ?? 0) > 0);
  $("alive").textContent = String(alive.length);
  $("cargo-coins").textContent = String(
    alive.reduce((n, m) => n + (m.pocket?.coins ?? 0), 0),
  );
  $("cargo-cheese").textContent = String(
    alive.reduce((n, m) => n + (m.pocket?.cheese ?? 0), 0),
  );
  $("foes").textContent = String(arena.enemy?.length ?? 0);
  const results = [...(arena.moves ?? [])].sort(
    (a, b) => Number(!!b.reason) - Number(!!a.reason),
  );
  const rows = results.map((r) => {
    const row = document.createElement("li"),
      name = document.createElement("span");
    const no = state.memory.mouseNo(r.mouseId);
    name.textContent = `№${no}`;
    name.className = "mouse-number";
    name.style.color = trailColour(no);
    let text: string;
    const loss = deaths.find((d) => d.frame === index && d.id === r.mouseId);
    if (loss) {
      text =
        loss.cause === "ball" || loss.cause === "hatch"
          ? causeText[loss.cause] + " · погибла"
          : causeText[loss.cause];
      row.className = "incident";
    } else if (evacuated(arena, r)) {
      row.className = "evacuated";
      text = "Эвакуировалась";
    } else if (r.reason) {
      row.className = "incident";
      text = outcomes[r.reason] ?? "Действие прервано";
    } else {
      switch (r.action) {
        case "move":
          text =
            (r.steps ?? 0) > 0
              ? `Прошла клеток: ${r.steps}`
              : "Осталась на месте";
          break;
        case "dash":
          text = "Совершила рывок";
          break;
        case "heal":
          text = "Лечилась сыром";
          break;
        case "turn":
          text = "Повернулась";
          break;
        case "recall":
          text = "Отозвана";
          break;
        case "wait":
          text = "Ожидала";
          break;
        default:
          text = "Действие завершено";
      }
    }
    const hp = alive.find((m) => m.id === r.mouseId)?.hp;
    row.append(
      name,
      document.createTextNode(
        text + (hp !== undefined && hp <= 50 ? ` · здоровье ${hp}` : ""),
      ),
    );
    return row;
  });
  if (!rows.length) {
    const row = document.createElement("li");
    row.textContent = alive.length
      ? "Результатов движения пока нет."
      : "На карте нет мышей отряда.";
    rows.push(row);
  }
  $("outcomes").replaceChildren(...rows);
  const recent = deaths
    .filter((d) => d.cause !== "unknown")
    .slice(-3)
    .reverse();
  $("trap-losses").hidden = !recent.length;
  $("loss-list").replaceChildren(
    ...recent.map((d) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "loss " + d.cause;
      const frame = state.turns[d.frame].state as State;
      const title = document.createElement("strong");
      title.textContent = `№${state.memory.mouseNo(d.id)} · ${causeText[d.cause]}`;
      const detail = document.createElement("small");
      detail.textContent = [`Кадр ${frame.turnNo ?? "—"}`, d.detail]
        .filter(Boolean)
        .join(" · ");
      button.append(title, detail);
      button.title = "Показать место гибели на карте";
      button.onclick = () => {
        state.view.center = [d.pos[0] + 0.5, d.pos[1] + 0.5];
        state.view.zoom = Math.max(state.view.zoom, 2);
        persistView();
        show();
      };
      return button;
    }),
  );
  const reply = t.reply as { code?: number; errors?: unknown[] } | null;
  const note =
    reply?.code || reply?.errors?.length
      ? "Сервер отклонил команды на следующий ход."
      : "";
  $("panel-note").textContent = note;
  $("panel-note").hidden = !note;
  $("server-name").textContent =
    state.header?.server === "final"
      ? "Финальный"
      : state.header?.server === "test"
        ? "Тестовый"
        : state.header?.server === "sim"
          ? "Симулятор"
          : "Не указан";
  $("operator").textContent = t.presetBy || "Не указан";
  const history = state.turns.slice(0, index + 1);
  const summary = stats.roundStats(history);
  $("evacuated").textContent = String(summary.evacuated);
  $("frames").textContent = String(summary.turns);
  $("prediction-errors").textContent = String(summary.mismatchTurns);
  $("planning-time").textContent = timing.planTime(t);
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

let waypointFeedback: { text: string; turn: number } | undefined;

const orderAudience = $<HTMLSelectElement>("order-audience");
const picked = new Set<string>();
orderAudience.onchange = () => {
  picked.clear();
  waypointFeedback = undefined;
  show();
};

function toggleMouse(id: string) {
  if (orderAudience.value !== "custom") picked.clear();
  orderAudience.value = "custom";
  if (picked.has(id)) picked.delete(id);
  else picked.add(id);
  waypointFeedback = undefined;
  show();
}

function mouseLabels(ids: string[]) {
  return ids.length
    ? ids.map((id) => "№" + state.memory.mouseNo(id)).join(", ")
    : "Весь отряд";
}

function showOrderControls(
  living: string[],
  info: ReturnType<typeof waypointState>,
  live: boolean,
) {
  $("waypoint-controls").hidden =
    !live ||
    !living.length ||
    (!info.targeted && orderAudience.value === "all");
  if ($("waypoint-controls").hidden) return;
  for (const id of picked) if (!living.includes(id)) picked.delete(id);
  const selected = recipients(
    orderAudience.value as Audience,
    picked,
    living,
    info.teams,
  );
  for (const option of Array.from(orderAudience.options)) {
    if (option.value === "team1" || option.value === "team2") {
      option.disabled =
        !info.targeted ||
        !recipients(option.value, picked, living, info.teams).length;
    } else if (option.value === "custom") {
      option.disabled = !info.targeted;
    }
  }
  const group = $("order-mice");
  group.hidden = !info.targeted;
  if (!info.targeted) return;
  const buttons = new Map(
    Array.from(group.querySelectorAll("button")).map((b) => [b.dataset.id!, b]),
  );
  for (const [id, b] of buttons) if (!living.includes(id)) b.remove();
  for (const id of living) {
    let b = buttons.get(id);
    if (!b) {
      b = document.createElement("button");
      b.type = "button";
      b.dataset.id = id;
      b.textContent = mouseLabels([id]);
      b.onclick = () => toggleMouse(id);
      group.append(b);
    }
    const team = info.teams.get(id);
    b.title =
      team === undefined
        ? b.textContent!
        : b.textContent + " · Группа " + (team + 1);
    b.setAttribute("aria-pressed", String(selected.includes(id)));
  }
}

function liveTurn() {
  const latest = state.turns.at(-1);
  if (
    !latest ||
    !liveReceived ||
    latest.received !== liveReceived ||
    !state.following ||
    roundSel.value ||
    state.ws?.readyState !== WebSocket.OPEN ||
    Date.now() - state.lastLineAt > SILENCE_MS
  )
    return;
  return latest;
}

const tick = $("turn-tick");
let tickFrame: Turn | undefined;
let countdown: Animation | undefined;

function showTurnTick(turn?: Turn): void {
  if (turn && state.following && !roundSel.value && turn === tickFrame) return;
  countdown?.cancel();
  countdown = undefined;
  tickFrame = undefined;
  tick.hidden = true;
  if (!turn || turn !== liveTurn()) return;

  const seconds = (turn.state as State).nextTurnIn;
  const duration =
    typeof seconds === "number" && Number.isFinite(seconds) && seconds >= 0
      ? seconds * 1000
      : timing.medianGap(state.turns.slice(-16));
  if (!duration && seconds !== 0) return;

  // received timestamps the arena before planning and broadcasting it.
  const now = Date.now();
  const elapsed = Math.max(0, now - Date.parse(turn.received));
  if (!Number.isFinite(elapsed)) return;
  const remaining = Math.max(0, duration - elapsed);
  const run = Math.min(
    remaining,
    Math.max(0, state.lastLineAt + SILENCE_MS - now),
  );
  const scale = (ms: number) => `scaleX(${duration ? ms / duration : 0})`;
  tickFrame = turn;
  tick.hidden = false;
  countdown = tick.firstElementChild!.animate(
    [{ transform: scale(remaining) }, { transform: scale(remaining - run) }],
    { duration: run, fill: "forwards" },
  );
}
if (import.meta.hot) import.meta.hot.dispose(() => showTurnTick());

function recallSquad() {
  const latest = liveTurn();
  if (!latest || recallSentFor === liveReceived) return;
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
          `Нет обновлений уже ${Math.round((Date.now() - state.lastLineAt) / 1000)} с`,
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
const alarmTimer = window.setInterval(() => {
  alarms();
  if (!roundSel.value) refreshDeathLog();
}, 1000);
import.meta.hot?.dispose(() => window.clearInterval(alarmTimer));

// The map without what moves between turns, kept so that a frame of a
// glide repaints only the movers over it.
const still = document.createElement("canvas");
// The turn on the map and the glides into it, on a clock that starts when
// the turn is first shown: panning or a timer's repaint does not restart it.
let gliding:
  | { turn: Turn; index: number; paths: Glides; start: number; ms: number }
  | undefined;
let glideFrame = 0;
import.meta.hot?.dispose(() => cancelAnimationFrame(glideFrame));
// A step forward through a recording glides this long.
const STEP_MS = 300;

// The glides into turn t, the frame at index. Only a turn shown right
// after the one before it glides: a live turn for a little over the usual
// gap between turns, a scrubbed one for STEP_MS. A turn that comes while
// the glides before it are under way carries them on (carry), so a mover
// neither jumps nor, while turns come on time, stands still.
function glidesInto(t: Turn, index: number) {
  const before = gliding;
  if (before?.turn === t) return before;
  const follows =
    !!before &&
    index === before.index + 1 &&
    state.turns[index - 1] === before.turn;
  let ms = follows ? STEP_MS : 0;
  if (follows && t === liveTurn()) {
    const gap =
      timing.medianGap(state.turns.slice(-16)) ||
      ((t.state as State).nextTurnIn ?? 0) * 1000;
    ms = Math.min(2500, gap * 1.15);
  }
  const done =
    before && before.ms ? (Date.now() - before.start) / before.ms : 1;
  gliding = {
    turn: t,
    index,
    paths:
      follows && ms
        ? carry(before!.paths, done, glides(state.turns[index - 1], t))
        : noGlides(),
    start: Date.now(),
    ms,
  };
  return gliding;
}

function show(): void {
  cancelAnimationFrame(glideFrame);
  slider.max = String(Math.max(state.turns.length - 1, 0));
  if (state.following) slider.value = slider.max;
  const t = state.turns[Number(slider.value)];
  showTurnTick(t);
  // The label shows the arena's turn number, not the slider index: a
  // recording starts mid-round, so index 0 can be turn 405.
  const turnNo = (t?.state as { turnNo?: number } | undefined)?.turnNo;
  $("turn").textContent =
    turnNo !== undefined
      ? `Ход ${turnNo}`
      : t
        ? `Кадр ${Number(slider.value) + 1}`
        : "";
  slider.title = t
    ? `Кадр ${Number(slider.value) + 1} из ${state.turns.length}`
    : "";
  const late = t && timing.lateCommand(t);
  const lateStatus = $("late-status");
  lateStatus.hidden = !late;
  lateStatus.textContent = late
    ? "Команда опоздала · расчёт " + timing.planTime(t)
    : "";
  lateStatus.title = late
    ? `Команда на ход ${late.requested} отклонена: сервер уже на ходу ${late.current}.`
    : "";
  $("late-ticks").style.setProperty(
    "--last-frame",
    String(Math.max(1, state.turns.length - 1)),
  );
  slider.setAttribute(
    "aria-valuetext",
    [$("turn").textContent, lateStatus.textContent]
      .filter(Boolean)
      .join(" · ") || "Нет ходов",
  );
  recallButton.disabled = !recallSquad();
  if (!t) {
    $("panel-content").hidden = true;
    $("round-details").hidden = true;
    $<HTMLDetailsElement>("round-details").open = false;
    showPreset();
    $("context").textContent = "Ожидаем раунд";
    return;
  }
  refreshDeathLog();
  const index = Number(slider.value);
  const attacks = attacksAt(t);
  const goals = mouseGoals(t, attacks);
  const attackStatus = $("attack-status");
  $("attack-info").hidden = attacks.length === 0;
  attackStatus.textContent = attacks
    .map(
      (a) =>
        `№${state.memory.mouseNo(a.mouse)} → враг [${a.to.join(", ")}] · ${dashStatus(t, state.turns[index + 1], a.mouse)}`,
    )
    .join("\n");
  const deaths = lossesAt(index);
  // The camera can never point off the map, whatever a restored view or a
  // drag tried.
  const b = state.memory.bounds();
  if (b) clampCenter(canvas, b, state.view);
  const result = waypointResult(t.debug);
  const info = waypointState(t.debug);
  const orders = info.legacy && result ? [] : info.orders;
  const marks = marksOf(t.debug);
  const list = $("standing-orders");
  list.replaceChildren();
  list.hidden = !orders.length;
  const flags = new Map<string, { position: number[]; labels: string[] }>();
  for (const order of orders) {
    const label =
      !order.mice.length && !info.legacy
        ? "Нет живых исполнителей"
        : mouseLabels(order.mice);
    const key = order.position.join(", ");
    const row = document.createElement("li");
    row.textContent = label + " → (" + key + ")";
    list.append(row);
    const flag = flags.get(key);
    if (flag) flag.labels.push(label);
    else flags.set(key, { position: order.position, labels: [label] });
  }
  for (const { position, labels } of flags.values()) {
    marks.push({
      position,
      shape: "flag",
      colour: "#ffce75",
      label: labels.join(" / "),
    });
  }
  // Only a simulated round carries the hidden traps, on its first turn.
  const hidden = state.turns.find((x) => x.hidden)?.hidden;
  $("hidden-control").hidden = !hidden;
  $("hidden-legend").hidden = !hidden || !hiddenLayer.checked;
  try {
    const opts = {
      still: true,
      deaths,
      attacks,
      goals,
      turns: state.turns,
      trailLifetime,
      marks,
      safe: safeLayer.checked ? safeAt(state.turns, index) : undefined,
      lanes: laneLayer.checked ? lanesAt(state.turns, index) : undefined,
      hidden: hiddenLayer.checked ? hidden : undefined,
      shut: shutOf(t.debug),
      belief: beliefOn.checked ? state.belief : undefined,
      memory: state.memory,
      turn: Number(slider.value),
      view: state.view,
    };
    draw(canvas, t.state, opts);
    still.width = canvas.width;
    still.height = canvas.height;
    still.getContext("2d")!.drawImage(canvas, 0, 0);
    const g = glidesInto(t, index);
    const hud = hudOf(t.debug);
    const paint = () => {
      const progress = g.ms ? Math.min(1, (Date.now() - g.start) / g.ms) : 1;
      canvas.getContext("2d")!.drawImage(still, 0, 0);
      drawMovers(canvas, t.state, opts, g.paths, progress);
      drawHud(canvas, hud);
      if (progress < 1) glideFrame = requestAnimationFrame(paint);
    };
    paint();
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
  const arena = t.state as State;
  const mice = arena.mice ?? [];
  showOrderControls(livingIds(arena), info, Boolean(liveTurn()));
  const feedback =
    waypointFeedback &&
    state.following &&
    !roundSel.value &&
    (turnNo ?? 0) <= waypointFeedback.turn + 2
      ? waypointFeedback.text
      : "";
  const lastResult =
    result ||
    (!orders.length &&
      state.turns
        .slice(Math.max(0, index - 2), index)
        .reverse()
        .map((frame) => waypointResult(frame.debug))
        .find(Boolean));
  $("waypoint-status").textContent =
    result ||
    feedback ||
    lastResult ||
    (liveTurn()
      ? info.targeted
        ? "ЛКМ по мыши — выбрать. ПКМ по клетке — отдать приказ. Повторный приказ в ту же точку отменяет его для тех же мышей."
        : "ПКМ по карте — направить весь отряд."
      : "");
  showPanel(t, arena, index, deaths);
  $("zoom").textContent =
    state.view.zoom === 1
      ? ""
      : `${state.view.zoom < 1 ? state.view.zoom.toFixed(2) : state.view.zoom.toFixed(1)}×`;
  timing.render(
    $("timing") as HTMLCanvasElement,
    state.turns,
    Number(slider.value),
  );
  const rules = timing.drift(state.turns.slice(0, Number(slider.value) + 1));
  state.driftMsg = rules.length
    ? "Прогноз бота всё чаще расходится с результатами игры."
    : "";
  alarms();
  const sortedMice = [...mice].sort(
    (a, b) =>
      Number(state.memory.mouseNo(a.id)) - Number(state.memory.mouseNo(b.id)),
  );
  $("mice").replaceChildren(
    ...sortedMice.map((m) => {
      const row = document.createElement("tr");
      const no = state.memory.mouseNo(m.id);
      const b = document.createElement("button");
      b.textContent = `№${no}`;
      b.style.borderBottom = `3px solid ${trailColour(no)}`;
      b.title = `центр карты на мыши ${no}`;
      b.onclick = () => {
        if (!m.position) return;
        state.view.center = [m.position[0] + 0.5, m.position[1] + 0.5];
        persistView();
        show();
      };
      const name = document.createElement("th");
      name.scope = "row";
      name.append(b);
      row.append(name);
      const health = row.insertCell();
      health.className =
        m.hp !== undefined && m.hp <= 50 ? "mouse-health low" : "mouse-health";
      health.textContent = m.hp === undefined ? "—" : String(m.hp);
      for (const count of [
        m.pocket?.coins,
        m.pocket?.cheese,
        ...equipmentKeys.map((key) => m.equipment?.[key]),
      ]) {
        const cell = row.insertCell();
        cell.textContent = String(count ?? 0);
        if (!count) cell.className = "empty";
      }
      return row;
    }),
  );
  $("goals-panel").hidden = !goals.length;
  $("goals").replaceChildren(
    ...goals.map((g) => {
      const row = document.createElement("li");
      const no = state.memory.mouseNo(g.id);
      const name = document.createElement("b");
      name.style.color = trailColour(no);
      name.textContent = "№" + no;
      const coordinates = (p: number[]) => "[" + p.join(", ") + "]";
      const target = g.target ? " " + coordinates(g.target) : "";
      const via = g.via ? " · ход до " + coordinates(g.via) : "";
      const cost =
        g.cost === undefined ? "" : " · путь до границы: " + g.cost + " шаг.";
      row.append(name, " " + g.label + target + cost + via);
      return row;
    }),
  );
  showPreset(t.preset);
}

function showPreset(name?: string): void {
  let offered = false;
  for (const b of document.querySelectorAll<HTMLButtonElement>(
    "#presets button",
  )) {
    const selected = b.value === name;
    if (selected) offered = true;
    b.classList.toggle("active", selected);
    b.setAttribute("aria-pressed", String(selected));
  }
  const archived = $("archived-preset");
  archived.hidden = !name || offered;
  archived.textContent = name && !offered ? (strategies[name] ?? name) : "";
}

function resetTurnLists(): void {
  lateSelect.length = 1;
  lateSelect.hidden = true;
  $("late-ticks").replaceChildren();
  attackSelect.length = 1;
  attackSelect.hidden = true;
}

function indexTurnEvents(turn: Turn, index: number): void {
  const late = timing.lateCommand(turn);
  if (late) {
    const tick = document.createElement("i");
    tick.style.setProperty("--frame", String(index));
    $("late-ticks").append(tick);
    lateSelect.add(
      new Option(
        `Ход ${late.requested} · расчёт ${timing.planTime(turn)}`,
        String(index),
      ),
    );
    lateSelect.options[0].textContent = `Опоздания (${lateSelect.length - 1})`;
    lateSelect.hidden = false;
  }
  const arena = turn.state as State;
  for (const attack of attacksAt(turn)) {
    const frame =
      arena.turnNo === undefined
        ? "Кадр " + (index + 1)
        : "Ход " + arena.turnNo;
    const label = frame + " · мышь №" + state.memory.mouseNo(attack.mouse);
    const option = new Option(label, String(index));
    option.dataset.mouse = attack.mouse;
    attackSelect.add(option);
    attackSelect.options[0].textContent =
      "Атаки (" + (attackSelect.length - 1) + ")";
    attackSelect.hidden = false;
  }
}

lateSelect.onchange = () => {
  if (lateSelect.value === "") return;
  slider.value = lateSelect.value;
  slider.dispatchEvent(new Event("input"));
  lateSelect.selectedIndex = 0;
};

attackSelect.onchange = () => {
  const option = attackSelect.selectedOptions[0];
  if (!option?.value) return;
  const index = Number(option.value);
  const attack = attacksAt(state.turns[index]).find(
    (a) => a.mouse === option.dataset.mouse,
  );
  if (!attack) return;
  state.view.center = [
    (attack.from[0] + attack.to[0] + 1) / 2,
    (attack.from[1] + attack.to[1] + 1) / 2,
  ];
  const bounds = state.memory.bounds();
  if (bounds) {
    const fit = transform(canvas, bounds, { zoom: 1 }).cell;
    const px = Math.min(
      32 * (window.devicePixelRatio || 1),
      canvas.width / (6 + Math.abs(attack.from[0] - attack.to[0])),
      canvas.height / (6 + Math.abs(attack.from[1] - attack.to[1])),
    );
    state.view.zoom = Math.max(ZOOM_MIN, Math.min(ZOOM_MAX, px / fit));
  }
  persistView();
  slider.value = String(index);
  slider.dispatchEvent(new Event("input"));
  attackSelect.selectedIndex = 0;
};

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
      if (r.reason === "spawn" && r.mouseId) {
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
    state.memory.remember(line.turn.state, state.turns.length, {
      prev,
      commands: lastCommands,
      dashes: lastDashes,
    });
    indexTurnEvents(line.turn, state.turns.length);
    state.belief.take(line.turn.debug, state.turns.length);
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
  const status = $("status");
  status.textContent = "Подключение…";
  status.classList.remove("online");
  sock.onopen = () => {
    if (state.ws !== sock) return;
    status.textContent = "На связи";
    status.classList.add("online");
  };
  sock.onclose = () => {
    if (state.ws !== sock) return;
    liveReceived = "";
    countdown?.pause();
    recallButton.disabled = true;
    status.textContent = "Нет связи · повторяем";
    status.classList.remove("online");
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
  roundSel.add(new Option("Демозапись", "sample"));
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
      b.value = n;
      b.textContent = strategies[n] ?? n;
      b.onclick = () => setPreset(n);
      return b;
    }),
  );
  showPreset(state.turns[Number(slider.value)]?.preset);
  const files: string[] = await (await fetch(`${base()}/recordings`)).json();
  for (const f of files.reverse()) {
    const opt = new Option(f, f);
    // The name carries the stamp and the round id; the bot's revision
    // would need a Range request, which the file server's CORS does not
    // admit yet, so the label stays name-derived for now.
    // A simulated round's id starts with its seed (model/mazegen).
    const m = f.match(/^(test|final|sim)-(\d{8})-(\d{6})-(\d+)-(.+)\.jsonl$/);
    if (m) {
      const what = m[1] === "sim" ? `Симуляция, сид ${m[4]}` : `Раунд ${m[4]}`;
      opt.label = `${what} · ${m[2].slice(6, 8)}.${m[2].slice(4, 6)} ${m[3].slice(0, 2)}:${m[3].slice(2, 4)}:${m[3].slice(4)}`;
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
function mapPoint(e: MouseEvent, b: NonNullable<ReturnType<Memory["bounds"]>>) {
  const { cell, ox, oy } = transform(canvas, b, state.view);
  const rect = canvas.getBoundingClientRect();
  const px = ((e.clientX - rect.left) * canvas.width) / rect.width;
  const py = ((e.clientY - rect.top) * canvas.height) / rect.height;
  return { px, py, gx: (px - ox) / cell, gy: (py - oy) / cell };
}

canvas.oncontextmenu = (e) => {
  e.preventDefault();
  const t = liveTurn();
  const arena = t?.state as State | undefined;
  const bounds = state.memory.bounds();
  if (
    !arena?.roundId ||
    !bounds ||
    !arena.mice?.some((m) => (m.hp ?? 0) > 0) ||
    !t ||
    Date.now() - Date.parse(t.received) > SILENCE_MS
  ) {
    $("waypoint-status").textContent =
      "Приказ доступен в прямом эфире, когда отряд на карте.";
    return;
  }
  const { gx, gy } = mapPoint(e, bounds);
  const position: [number, number] = [Math.floor(gx), Math.floor(gy)];
  const [x, y] = position;
  const kind = state.memory.cells.get(position.join(","))?.kind;
  let text: string;
  if (
    x < 0 ||
    y < 0 ||
    (arena.size && (x >= arena.size[0] || y >= arena.size[1]))
  ) {
    text = "Выбери клетку внутри карты.";
  } else if (kind === "wall" || kind === "spawn") {
    text = "В эту клетку нельзя войти. Выбери проход.";
  } else {
    const audience = orderAudience.value as Audience;
    const info = waypointState(t.debug);
    const ids = recipients(audience, picked, livingIds(arena), info.teams);
    if (audience !== "all" && !info.targeted) {
      text = "Выбери «Весь отряд». Этот бот принимает только общие приказы.";
    } else if (!ids.length) {
      text = "Выбери хотя бы одну живую мышь.";
    } else {
      const order = {
        round: arena.roundId,
        position,
        by: me,
        ...(audience === "all" ? {} : { mice: ids }),
      };
      const msg: Control = { waypoint: order };
      state.ws!.send(JSON.stringify(msg));
      text = `Приказ отправлен · ${mouseLabels(audience === "all" ? [] : ids)} → (${x}, ${y}).`;
    }
  }
  waypointFeedback = { text, turn: arena.turnNo ?? 0 };
  $("waypoint-status").textContent = text;
};

canvas.onwheel = (e) => {
  e.preventDefault();
  const b = state.memory.bounds();
  if (!b) return;
  const { px, py, gx, gy } = mapPoint(e, b);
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
let drag:
  | { x: number; y: number; startX: number; startY: number; moved: boolean }
  | undefined;
canvas.onpointerdown = (e) => {
  if (e.button !== 0 || !state.memory.bounds()) return;
  canvas.setPointerCapture(e.pointerId);
  drag = {
    x: e.clientX,
    y: e.clientY,
    startX: e.clientX,
    startY: e.clientY,
    moved: false,
  };
  canvas.classList.add("dragging");
};
// Hovering an unseen cell shows the predicted map's p for the drawn frame.
function beliefHover(e: PointerEvent): void {
  const b = state.memory.bounds();
  const frame = Number(slider.value);
  let text = "";
  if (b && beliefOn.checked) {
    const { gx, gy } = mapPoint(e, b);
    const [x, y] = [Math.floor(gx), Math.floor(gy)];
    const seen = state.memory.cells.get(`${x},${y}`);
    const p = state.belief.at(x, y, frame);
    if (p !== undefined && !(seen && seen.firstSeen <= frame))
      text = `Прогноз: проход с вероятностью ${p.toFixed(2)}`;
  }
  canvas.title = text;
}

canvas.onpointermove = (e) => {
  if (!drag) return beliefHover(e);
  const b = state.memory.bounds();
  if (!b) return;
  if (
    !drag.moved &&
    Math.hypot(e.clientX - drag.startX, e.clientY - drag.startY) < 4
  )
    return;
  drag.moved = true;
  const rect = canvas.getBoundingClientRect();
  const dx = ((e.clientX - drag.x) * canvas.width) / rect.width;
  const dy = ((e.clientY - drag.y) * canvas.height) / rect.height;
  drag.x = e.clientX;
  drag.y = e.clientY;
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
canvas.onpointerup = (e) => {
  const click = drag && !drag.moved && e.button === 0;
  dragEnd();
  const t = liveTurn(),
    b = state.memory.bounds();
  if (!click || !t || !b || !waypointState(t.debug).targeted) return;
  const { gx, gy } = mapPoint(e, b);
  const mouse = (t.state as State).mice?.find(
    (m) =>
      (m.hp ?? 0) > 0 &&
      m.position?.[0] === Math.floor(gx) &&
      m.position[1] === Math.floor(gy),
  );
  if (mouse?.id) toggleMouse(mouse.id);
};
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
  resetTurnLists();
  state.turns.forEach(indexTurnEvents);
  // A hot update, not a boot: the handlers above are rebound already.
  // Reconnect the socket so its handlers use the new code and repaint
  // from the kept state; a live round refills from its recording file.
  resize();
  if (roundSel.value === "") connect();
  show();
} else {
  if (import.meta.hot) import.meta.hot.data.ran = true;
  resize();
  if (saved.bot && saved.bot in ports) botSel.value = saved.bot;
  void loadBot();
}
