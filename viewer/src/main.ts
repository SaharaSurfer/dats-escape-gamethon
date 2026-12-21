import "./style.css";
import { attacksAt, type Attack } from "./attacks";
import { BeliefHistory } from "./belief";
import { causeText, fatalEvents, roundDeaths, type Death } from "./deaths";
import { $, el } from "./dom";
import { roundKey } from "./dense";
import {
  type Header,
  type Line,
  type Control,
  type Turn,
} from "./contracts.gen";
import {
  draw,
  drawMovers,
  transform,
  clampCenter,
  frameCell,
  type DrawOpts,
  ZOOM_MIN,
  ZOOM_PX,
} from "./draw";
import {
  FIRED,
  KINDS,
  nearestEvent,
  turnEvents,
  type EventKind,
  type RoundEvent,
} from "./events";
import { along, carry, glides, noGlides, sighted, type Glides } from "./glide";
import type { State } from "./draw";
import { mouseGoals, type MouseGoal } from "./goals";
import { marksOf, waypointResult } from "./debug";
import { fillLegend } from "./legend";
import { chime, noticesAt, showNotices } from "./notices";
import { mouseTag, showCommand, showFeed, showSquad, turnNoAt } from "./panel";
import { groupRounds, showRounds, type RoundEntry } from "./rounds";
import {
  waypointState,
  livingIds,
  recipients,
  type Audience,
} from "./waypoints";
import * as timing from "./timing";
import { drawTimeline, frameAt, TIMELINE_HEIGHT } from "./timeline";
import { Memory } from "./world";
import { lines as sampleLines } from "./sample";
import { state } from "./store";
import { animateBackdrop } from "./backdrop";
import { safeAt } from "./safe";
import { lanesAt } from "./lanes";

// The address parameters, described where they override the saved choices.
const address = new URLSearchParams(location.search);

// Bots on the bot machine: the final bot on 8082, the test bot on 8081,
// and one that only serves recordings, playing no round, on 8083. The
// viewer talks to the first of them that answers, in that order, and looks
// again whenever its connection drops: the live round is that bot's, and
// any of them serves every recording, since they share one folder. An
// address with server=<host>:<port> names the only one to ask. Only the
// final bot's switches need a confirmation.
const host = import.meta.env.VITE_BOT_HOST || location.hostname;
const FINAL_PORT = 8082;
const BOTS = address.has("server")
  ? [address.get("server")!]
  : [FINAL_PORT, 8081, 8083].map((p) => `${host}:${p}`);
let bot = BOTS[0];
const isFinal = () => bot.endsWith(`:${FINAL_PORT}`);
async function findBot(): Promise<void> {
  for (const b of BOTS) {
    try {
      await fetch(`http://${b}/presets`, {
        signal: AbortSignal.timeout(1500),
      });
      bot = b;
      return;
    } catch {
      // not running: try the next one
    }
  }
}

// The name sent with a preset switch, an order or a recall. It is asked for
// on the first of them; without one the action does not go through.
function myName(): string | undefined {
  const known = localStorage.getItem("name");
  if (known) return known;
  const name = prompt(
    "Your name, sent with preset switches, orders and recalls",
  )?.trim();
  if (!name) return;
  localStorage.setItem("name", name);
  return name;
}

const canvas = $<HTMLCanvasElement>("map");
const timeline = $<HTMLCanvasElement>("timeline");

// The watching choices survive a page refresh through localStorage; the
// map data itself comes back from the bot: a recording re-fetches, and the
// live round replays its recording file over HTTP, since the stream hands
// a fresh connection only the newest turn.
const saved = JSON.parse(localStorage.getItem("watch") ?? "{}") as {
  round?: string;
  turn?: number;
  following?: boolean;
  hiddenLayer?: boolean;
  sound?: boolean;
  zoom?: number;
  center?: [number, number];
  belief?: boolean;
  legend?: boolean;
  tab?: string;
  speed?: number;
  // Event kinds switched off in the round log.
  muted?: EventKind[];
};
// A page opened by a link keeps its choices to itself.
const persist = () => {
  if (!address.size) localStorage.setItem("watch", JSON.stringify(saved));
};

// Address parameters override the saved choices, so a link opens an exact
// moment of a recording: ?round=<server>-<round id>&turn=<turn number, as
// the readout shows it>&zoom=<n>&center=<x>,<y>&speed=<times real time>
// &layers=<those to show, of belief,lanes,safe,routes,goals,exit>: routes
// are the ways walked and ordered, exit the pointer to one out of view. A
// zoom without a centre sits on the squad's first mouse.
{
  const num = (k: string) =>
    address.has(k) ? Number(address.get(k)) : undefined;
  if (address.has("round")) {
    saved.round = address.get("round")!;
    saved.following = false;
    saved.turn = 0;
  }
  saved.zoom = num("zoom") ?? saved.zoom;
  if (address.has("center"))
    saved.center = address.get("center")!.split(",").map(Number) as [
      number,
      number,
    ];
  saved.speed = num("speed") ?? saved.speed;
}
const layersShown = address.get("layers")?.split(",");
const layerOn = (name: string) => layersShown?.includes(name) ?? true;
if (layersShown) saved.belief = layerOn("belief");

// A map layer's checkbox: ticked as saved, repainting on a change: a
// simulated round's hidden traps (contracts.HiddenTraps; unticked, the map
// is what the bot knew) and the predicted map. The safe cells (safe.ts)
// and ball lanes (lanes.ts) show unless the address leaves them out.
function layer(
  id: string,
  key: "hiddenLayer" | "belief",
  initial: boolean,
): HTMLInputElement {
  const box = $<HTMLInputElement>(id);
  box.checked = saved[key] ?? initial;
  box.onchange = () => {
    saved[key] = box.checked;
    persist();
    show();
  };
  return box;
}
const hiddenLayer = layer("hidden-layer", "hiddenLayer", false);
const beliefOn = layer("belief-on", "belief", true);

// The sound of the notices, on until switched off.
const sound = $("sound");
const showSound = () =>
  sound.setAttribute("aria-pressed", String(saved.sound ?? true));
sound.onclick = () => {
  saved.sound = !(saved.sound ?? true);
  persist();
  showSound();
};
showSound();

// The round and frame the notices (notices.ts) were last shown for.
let noticed: { round: string; frame: number } | undefined;
function notify(index: number, deaths: Death[]): void {
  const stepped = noticed?.round === state.round && noticed.frame === index - 1;
  noticed = { round: state.round, frame: index };
  if (!stepped) return;
  const notices = noticesAt(state.turns, index, deaths);
  showNotices(
    $("notices"),
    notices,
    (id) => state.memory.mouseNo(id),
    (pos) => {
      lookAt(pos, 2);
      repaint();
    },
  );
  if (saved.sound === false) return;
  // A death drowns an evacuation out.
  const tone = notices.find((n) => n.tone === "death") ?? notices[0];
  if (tone) chime(tone.tone);
}

const legend = $<HTMLDetailsElement>("legend");
fillLegend($("legend-items"));
legend.open = saved.legend ?? true;
legend.ontoggle = () => {
  saved.legend = legend.open;
  persist();
};

// The side panel's tabs: the squad now and the round as a whole.
const tabs = [...document.querySelectorAll<HTMLButtonElement>(".tabs button")];
function showTab(name: string): void {
  if (!tabs.some((b) => b.dataset.tab === name)) name = "squad";
  for (const b of tabs) {
    const on = b.dataset.tab === name;
    b.setAttribute("aria-selected", String(on));
    $("tab-" + b.dataset.tab).hidden = !on;
  }
  if (saved.tab !== name) {
    saved.tab = name;
    persist();
  }
}
for (const b of tabs)
  b.onclick = () => {
    showTab(b.dataset.tab!);
    show();
  };

function restoreView(): void {
  if (!state.bootRestore) return;
  state.bootRestore = false;
  state.view.zoom = saved.zoom;
  if (saved.center) state.view.center = [...saved.center];
  if (state.round && !saved.following && typeof saved.turn === "number") {
    state.following = false;
    state.frame = saved.turn;
    const turnNo = Number(address.get("turn"));
    if (turnNo) {
      const at = state.turns.findIndex(
        (t) => ((t.state as State).turnNo ?? 0) >= turnNo,
      );
      // A turn past the end opens the last one.
      state.frame = at < 0 ? state.turns.length - 1 : at;
    }
  }
  if (address.has("zoom") && !address.has("center")) {
    const t = state.following ? state.turns.at(-1) : state.turns[state.frame];
    const at = (t?.state as State | undefined)?.mice?.find(
      (m) => m.position,
    )?.position;
    state.view.center = at && [at[0], at[1]];
  }
}

function persistView(): void {
  saved.zoom = state.view.zoom;
  saved.center = state.view.center ? [...state.view.center] : undefined;
  persist();
}

const base = () => `http://${bot}`;

// One reset for every mode switch: a new bot, a new round, a return to the
// sample. The map memory belongs to the view's round, so it resets too.
function resetView(): void {
  liveReceived = "";
  showTurnTick();
  waypointFeedback = undefined;
  orderAudience.value = "all";
  picked.clear();
  followId = undefined;
  deathLog = { url: "", retry: 0, events: [] };
  recallButton.disabled = true;
  state.header = undefined;
  state.turns = [];
  state.frame = 0;
  state.memory = new Memory();
  state.belief = new BeliefHistory();
  state.view.center = undefined;
  lastCommands = new Map();
}

// The recorder writes the team's event log separately, every ten turns.
let deathLog = {
  url: "",
  retry: 0,
  events: [] as ReturnType<typeof fatalEvents>,
};
function refreshDeathLog() {
  const h = state.header;
  if (!h || state.round === "sample" || !state.turns.length) return;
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

// Each turn's own events (events.ts), in frame order. They are read off
// the kept turns, never collected as lines arrive: whoever adds a turn
// (the socket, a replayed file, a module instance a hot update left
// behind), the list is whole.
let own: { turns: Turn[]; events: RoundEvent[] } | undefined;
let ownUpto = 0;
function ownEvents(): RoundEvent[] {
  if (own?.turns !== state.turns) {
    own = { turns: state.turns, events: [] };
    ownUpto = 0;
  }
  for (; ownUpto < state.turns.length; ownUpto++)
    own.events.push(
      ...turnEvents(state.turns[ownUpto - 1], state.turns[ownUpto], ownUpto),
    );
  return own.events;
}

// Every death of the loaded round; a death's frame is the turn it shows on,
// so the deaths up to a frame are a prefix.
let deathCache:
  | { turns: number; events: typeof deathLog.events; deaths: Death[] }
  | undefined;
function allDeaths(): Death[] {
  if (
    deathCache?.turns !== state.turns.length ||
    deathCache.events !== deathLog.events
  )
    deathCache = {
      turns: state.turns.length,
      events: deathLog.events,
      deaths: roundDeaths(state.turns, deathLog.events),
    };
  return deathCache.deaths;
}

// The round's events of the kinds switched on: each turn's own, the
// deaths, the kills and the trap firings, by frame. The same array comes back until something
// changes, so the round log redraws only then.
let eventCache:
  | {
      own: RoundEvent[];
      count: number;
      deaths: Death[];
      kills: number;
      firings: number;
      muted: string;
      list: RoundEvent[];
    }
  | undefined;
function roundEvents(): RoundEvent[] {
  const deaths = allDeaths();
  const muted = (saved.muted ?? []).join();
  const mine = ownEvents();
  if (
    eventCache?.own === mine &&
    eventCache.count === mine.length &&
    eventCache.deaths === deaths &&
    eventCache.kills === state.memory.kills.size &&
    eventCache.firings === state.memory.firings.length &&
    eventCache.muted === muted
  )
    return eventCache.list;
  const list = [...mine];
  for (const d of deaths)
    list.push({
      frame: d.frame,
      kind: "death",
      mouse: d.id,
      pos: d.pos,
      text: causeText[d.cause],
    });
  for (const [key, kill] of state.memory.kills)
    list.push({
      frame: kill.turn,
      kind: "kill",
      mouse: kill.by,
      pos: key.split(",").map(Number),
      text: "Killed an enemy",
    });
  for (const f of state.memory.firings)
    list.push({
      frame: f.turn,
      kind: f.type === "teleport" ? "teleport" : "trap",
      pos: f.at,
      text:
        (FIRED[f.type] ?? "Trap") + (f.inferred ? " (model inference)" : ""),
    });
  eventCache = {
    own: mine,
    count: mine.length,
    deaths,
    kills: state.memory.kills.size,
    firings: state.memory.firings.length,
    muted,
    list: list
      .filter((e) => !saved.muted?.includes(e.kind))
      .sort((a, b) => a.frame - b.frame),
  };
  return eventCache.list;
}

// The switches of the round log's event kinds.
$("kinds").replaceChildren(
  ...(Object.keys(KINDS) as EventKind[]).map((kind) => {
    const b = el("button", "", KINDS[kind].label);
    b.type = "button";
    b.style.setProperty("--c", KINDS[kind].colour);
    b.setAttribute("aria-pressed", String(!saved.muted?.includes(kind)));
    b.onclick = () => {
      const muted = new Set(saved.muted);
      if (!muted.delete(kind)) muted.add(kind);
      saved.muted = [...muted];
      persist();
      b.setAttribute("aria-pressed", String(!muted.has(kind)));
      show();
    };
    return b;
  }),
);

// The zoom the map is drawn at, a fitted view's included.
const zoomNow = (b: NonNullable<ReturnType<Memory["bounds"]>>) =>
  transform(canvas, b, state.view).cell / ZOOM_PX;

function lookAt(pos: number[] | undefined, zoom = 0): void {
  if (!pos) return;
  followId = undefined;
  state.view.center = [pos[0] + 0.5, pos[1] + 0.5];
  const b = state.memory.bounds();
  if (zoom && b) state.view.zoom = Math.max(zoomNow(b), zoom);
  persistView();
}

const command = $<HTMLDetailsElement>("command");
command.ontoggle = () => show();

function showPanel(
  t: Turn,
  arena: State,
  index: number,
  deaths: Death[],
  events: RoundEvent[],
  goals: MouseGoal[],
  attacks: Attack[],
) {
  const alive = (arena.mice ?? []).filter((m) => (m.hp ?? 0) > 0);
  $("alive").textContent = String(alive.length);
  $("cargo-coins").textContent = String(
    alive.reduce((n, m) => n + (m.pocket?.coins ?? 0), 0),
  );
  $("cargo-cheese").textContent = String(
    alive.reduce((n, m) => n + (m.pocket?.cheese ?? 0), 0),
  );
  $("foes").textContent = String(arena.enemy?.length ?? 0);
  $("evacuated").textContent = String(
    ownEvents().filter((e) => e.kind === "exit" && e.frame <= index).length,
  );
  if (!$("tab-squad").hidden)
    showSquad(
      t,
      arena,
      index,
      deaths,
      goals,
      attacks,
      followId,
      follow,
      (pos) => {
        lookAt(pos, 2);
        repaint();
      },
    );
  if ($("tab-round").hidden) return;
  showFeed(events, index, (e) => {
    lookAt(e.pos, 2);
    seek(e.frame);
  });
  if (command.open) showCommand(t);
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
  return ids.length ? ids.map(mouseTag).join(", ") : "Whole squad";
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
        : b.textContent + " · Group " + (team + 1);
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
    state.round ||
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
  if (turn && state.following && !state.round && turn === tickFrame) return;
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
  const which = isFinal() ? "FINAL BOT. " : "";
  if (!confirm(`${which}Recall ${alive.length} mice? Coins lost: ${coins}.`))
    return;
  const by = myName();
  if (!by || !recallSquad()) return;
  const msg: Control = { recall: { by } };
  state.ws!.send(JSON.stringify(msg));
  recallSentFor = liveReceived;
  recallButton.disabled = true;
};

function alarms(): void {
  recallButton.disabled = !recallSquad();
  const quiet =
    state.round === "" &&
    state.lastLineAt > 0 &&
    Date.now() - state.lastLineAt > SILENCE_MS;
  const lines = [
    ...(quiet
      ? [
          `No updates for ${Math.round((Date.now() - state.lastLineAt) / 1000)} s`,
        ]
      : []),
    ...state.driftMsg.split("\n").filter(Boolean),
  ];
  const bar = $("alarm");
  bar.textContent = lines.join("\n");
  bar.style.display = lines.length ? "block" : "none";
}
// One timer per page, hot updates included: a re-run of this module must
// not stack a second interval.
const alarmTimer = window.setInterval(() => {
  alarms();
  if (!state.round) refreshDeathLog();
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
// The frame requested next, 0 when none is.
let glideFrame = 0;
import.meta.hot?.dispose(() => cancelAnimationFrame(glideFrame));
// A step forward through a recording glides this long, or for the whole
// step when playback steps faster.
const STEP_MS = 300;

// The glides into turn t, the frame at index. Only a turn shown right
// after the one before it glides: a live or played turn for a little over
// the gap until the next one comes, a scrubbed one for STEP_MS. A turn
// that comes while the glides before it are under way carries them on
// (carry), so a mover neither jumps nor, while turns come on time, stands
// still.
function glidesInto(t: Turn, index: number) {
  const before = gliding;
  if (before?.turn === t) return before;
  const follows =
    !!before &&
    index === before.index + 1 &&
    state.turns[index - 1] === before.turn;
  const gap =
    t === liveTurn()
      ? timing.medianGap(state.turns.slice(-16)) ||
        ((t.state as State).nextTurnIn ?? 0) * 1000
      : playing
        ? playStep()
        : 0;
  const ms = !follows ? 0 : gap ? Math.min(2500, gap * 1.15) : STEP_MS;
  const done =
    before && before.ms ? (Date.now() - before.start) / before.ms : 1;
  const paths =
    follows && ms
      ? sighted(
          carry(before!.paths, done, glides(state.turns[index - 1], t)),
          t,
        )
      : noGlides();
  gliding = {
    turn: t,
    index,
    paths,
    start: Date.now(),
    ms,
  };
  return gliding;
}

// The mouse the camera follows: one picked in the squad tab or by its
// digit, until a pan, a zoom or a look elsewhere lets it go; picking it
// again lets it go too. Picking a mouse sets the view to FOLLOW_ZOOM once.
const FOLLOW_ZOOM = 3;
let followId: string | undefined;
function follow(id: string | undefined): void {
  followId = id === followId ? undefined : id;
  if (followId) state.view.zoom = FOLLOW_ZOOM;
  show();
}

// The camera sits on the followed mouse as it glides, so it neither jumps
// a turn at a time nor trails behind. When another mouse is picked, the
// camera starts where it was and its offset from the new mouse fades over
// about CAMERA_MS. It jumps only to a mouse off the screen. Whether the
// camera moved.
const CAMERA_MS = 250;
let camera: { id?: string; offset: number[] } = { offset: [0, 0] };
function steer(
  b: NonNullable<ReturnType<Memory["bounds"]>>,
  id: string | undefined,
  at: number[],
  dt: number,
): boolean {
  const [tx, ty] = [at[0] + 0.5, at[1] + 0.5];
  const c = state.view.center;
  const { cell } = transform(canvas, b, state.view);
  if (
    !c ||
    Math.abs(c[0] - tx) > canvas.width / cell / 2 ||
    Math.abs(c[1] - ty) > canvas.height / cell / 2
  ) {
    state.view.center = [tx, ty];
    camera = { id, offset: [0, 0] };
    return true;
  }
  if (camera.id !== id) camera = { id, offset: [c[0] - tx, c[1] - ty] };
  const fade = Math.exp(-dt / CAMERA_MS);
  camera.offset = camera.offset.map((o) => (Math.abs(o) < 0.01 ? 0 : o * fade));
  const next: [number, number] = [tx + camera.offset[0], ty + camera.offset[1]];
  state.view.center = next;
  return Math.abs(next[0] - c[0]) > 1e-3 || Math.abs(next[1] - c[1]) > 1e-3;
}

// The timeline's frame under the pointer, while it hovers.
let hover: number | undefined;

// The live button is also the bot connection's lamp: red without a
// connection, filled while the map shows the round as it is played.
function showLive(): void {
  const live = $("live");
  const online = state.ws?.readyState === WebSocket.OPEN;
  live.classList.toggle("offline", !online);
  live.classList.toggle("on", online && !state.round && state.following);
  live.textContent = online ? "● live" : "○ offline";
}

// A hot update leaves the module instance it replaced with timers and
// fetches still in flight; once replaced, an instance neither draws nor
// reconnects, so it cannot paint its stale view over the new one's.
let replaced = false;
import.meta.hot?.dispose(() => {
  replaced = true;
  window.clearInterval(playing);
});

// The shown turn's map as show() worked it out, kept so that a camera move
// repaints it without working the turn out again: the view in opts is
// state.view itself, so it draws where the camera is now.
let scene:
  | {
      t: Turn;
      opts: DrawOpts;
      g: ReturnType<typeof glidesInto>;
      b: ReturnType<Memory["bounds"]>;
      // The mouse followed when the scene was made, and that mouse while
      // this turn has it on the map.
      followId: string | undefined;
      followed: NonNullable<State["mice"]>[number] | undefined;
    }
  | undefined;
// Whether the next frame redraws the whole map, and when the last one was
// painted.
let whole = true;
let lastPaint = 0;

// One frame of the scene. The map redraws whole after a camera move or on
// a frame the camera steers; otherwise only the movers repaint over the
// still copy.
function paint(): void {
  const { t, opts, g, b, followed } = scene!;
  const now = performance.now();
  const progress = g.ms ? Math.min(1, (Date.now() - g.start) / g.ms) : 1;
  const path = followed && g.paths.units.get(followed.id ?? "");
  const moved =
    !!followed &&
    steer(
      b!,
      followed.id,
      path && progress < 1 ? along(path, progress).at : followed.position!,
      now - lastPaint,
    );
  lastPaint = now;
  if (whole || moved) {
    draw(canvas, t.state, opts);
    // draw() fills the whole canvas opaque, so the copy overwrites the
    // last one; resizing would reallocate the buffer.
    if (still.width !== canvas.width || still.height !== canvas.height) {
      still.width = canvas.width;
      still.height = canvas.height;
    }
    still.getContext("2d")!.drawImage(canvas, 0, 0);
    whole = false;
  } else canvas.getContext("2d")!.drawImage(still, 0, 0);
  // The forecast’s glint and a vortex in view move by themselves, so
  // the frames go on for them.
  const turning = drawMovers(canvas, t.state, opts, g.paths, progress);
  if (progress < 1 || moved || turning)
    glideFrame = requestAnimationFrame(frame);
}

function frame(): void {
  glideFrame = 0;
  try {
    paint();
  } catch (err) {
    renderFailed(err);
  }
}

function renderFailed(err: unknown): void {
  // A stale kept state after a code change must never freeze the page
  // silently; the version gate in store.ts is the real fix, this makes
  // any leftover failure visible.
  console.error("render failed", err);
  const bar = $("alarm");
  bar.textContent = `render error: ${err instanceof Error ? err.message : String(err)}`;
  bar.style.display = "block";
}

// The camera never leaves the view that fits the whole arena, whatever
// a restored view or a drag tried; the readout tells its zoom.
function keepCamera(b: ReturnType<Memory["bounds"]>): void {
  if (b) clampCenter(canvas, b, state.view, arenaBox());
  const zoom = b ? zoomNow(b) : 1;
  $("zoom").textContent = `${zoom.toFixed(zoom < 1 ? 2 : 1)}×`;
}

// Repaints the map after a camera move, at most once an animation frame:
// a drag moves the pointer several times a frame. A move that lets the
// followed mouse go, or one after the shown turn changed, takes show()
// instead, so the panels and the scene stay true.
function repaint(): void {
  const shown = state.following ? state.turns.at(-1) : state.turns[state.frame];
  if (replaced || !scene || scene.t !== shown || scene.followId !== followId)
    return show();
  keepCamera(state.memory.bounds());
  whole = true;
  glideFrame ||= requestAnimationFrame(frame);
}

function show(): void {
  if (replaced) return;
  cancelAnimationFrame(glideFrame);
  glideFrame = 0;
  const lastFrame = Math.max(state.turns.length - 1, 0);
  if (state.following) state.frame = lastFrame;
  state.frame = Math.max(0, Math.min(lastFrame, state.frame));
  const index = state.frame;
  const t = state.turns[index];
  showTurnTick(t);
  showRoundTitle(t);
  showLive();
  // The readout shows the arena's turn number, not the frame index: a
  // recording starts mid-round, so index 0 can be turn 405.
  const turnNo = (t?.state as { turnNo?: number } | undefined)?.turnNo;
  const readout = $("turn");
  readout.textContent = t ? `turn ${turnNo ?? "—"}` : "no turns";
  if (t) readout.append(el("small", "", `/${turnNoAt(lastFrame)}`));
  const ms = (v: number) => (Number.isFinite(v) ? Math.round(v) : "—");
  $("turn-timing").textContent = t
    ? `plan ${timing.planTime(t)} · ↓ ${ms(t.fetchMs)} ms · ↑ ${ms(t.sendMs)} ms`
    : "";
  timeline.setAttribute("aria-valuemax", String(lastFrame));
  timeline.setAttribute("aria-valuenow", String(index));
  timeline.setAttribute("aria-valuetext", readout.textContent);
  recallButton.disabled = !recallSquad();
  const events = roundEvents();
  drawTimeline(timeline, state.turns, index, hover);
  showTip();
  $("side").classList.toggle("idle", !t);
  $("idle").hidden = !!t;
  document.title = t
    ? `AM · ${$("round-open").textContent} · turn ${turnNo ?? "—"}`
    : "AM · Allied Mastercomputer";
  if (!t) {
    $("idle-status").textContent = loading
      ? "reading the round recording"
      : notFound && state.round === notFound
        ? `round ${notFound} was not found; an address names it as test-18986-53e0f8`
        : state.ws?.readyState === WebSocket.OPEN
          ? "waiting for a round"
          : "no connection to the bot";
    showPreset();
    legend.hidden = true;
    scene = undefined;
    draw(canvas, {}, {});
    return;
  }
  refreshDeathLog();
  const arena = t.state as State;
  const attacks = attacksAt(t);
  const goals = mouseGoals(t, attacks);
  const deaths = allDeaths().filter((d) => d.frame <= index);
  notify(index, deaths);
  const b = state.memory.bounds();
  const followed =
    b && arena.mice?.find((m) => m.id === followId && m.position);
  // A mouse picked again after the camera left it fades in afresh.
  if (!followed) camera.id = undefined;
  keepCamera(b);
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
        ? "No living mice to carry it out"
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
  const safe = layerOn("safe") ? safeAt(state.turns, index) : undefined;
  const lanes = layerOn("lanes") ? lanesAt(state.turns, index) : undefined;
  try {
    scene = {
      t,
      opts: {
        still: true,
        deaths,
        attacks,
        goals: layerOn("goals") ? goals : undefined,
        turns: layerOn("routes") ? state.turns : undefined,
        marks,
        safe,
        lanes,
        hidden: hiddenLayer.checked ? hidden : undefined,
        belief: beliefOn.checked ? state.belief : undefined,
        noExitPointer: !layerOn("exit"),
        memory: state.memory,
        turn: index,
        view: state.view,
      },
      g: glidesInto(t, index),
      b,
      followId,
      followed,
    };
    whole = true;
    lastPaint = performance.now();
    paint();
  } catch (err) {
    scene = undefined;
    renderFailed(err);
    return;
  }
  legend.hidden = false;
  showOrderControls(livingIds(arena), info, Boolean(liveTurn()));
  const feedback =
    waypointFeedback &&
    state.following &&
    !state.round &&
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
        ? "Left-click a mouse to select it. Right-click a cell to give an order. Repeating an order to the same point cancels it for the same mice."
        : "Right-click the map to send the whole squad."
      : "");
  showPanel(t, arena, index, deaths, events, goals, attacks);
  const rules = timing.drift(state.turns.slice(0, index + 1));
  state.driftMsg = rules.length
    ? "The bot's forecast increasingly disagrees with the game."
    : "";
  alarms();
  showPreset(t.preset);
}

// Beside the turn readout: the timeline's turn under the pointer. The
// round's events live in the round tab, not here.
function showTip(): void {
  $("tip").textContent =
    hover === undefined || hover === state.frame
      ? ""
      : `→ turn ${turnNoAt(hover)}`;
}

// The round button names what is on screen.
function showRoundTitle(t: Turn | undefined): void {
  const id = (
    (t?.state as State | undefined)?.roundId ?? state.header?.round
  )?.split("-")[0];
  const entry = rounds.find((r) => r.key === state.round);
  $("round-open").textContent =
    state.round === "sample"
      ? "demo recording"
      : entry
        ? `round ${entry.title} · ${entry.when}`
        : id
          ? `round ${id}`
          : "waiting for a round";
  $("revision").textContent = state.header?.revision || "—";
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
  // A recording may have played a preset the bot no longer offers.
  const archived = $("archived-preset");
  archived.hidden = !name || offered;
  archived.textContent = name && !offered ? name : "";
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

// Takes a recording file's lines, skipping turns already held and torn
// lines left where a restart cut a write short.
function takeFile(text: string, held: Set<string>): void {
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

function connect(): void {
  if (replaced) return;
  state.ws?.close();
  const sock = new WebSocket(`ws://${bot}/ws`);
  state.ws = sock;
  showLive();
  sock.onopen = () => {
    if (state.ws !== sock) return;
    show();
  };
  sock.onclose = () => {
    if (state.ws !== sock) return;
    liveReceived = "";
    countdown?.pause();
    recallButton.disabled = true;
    showLive();
    setTimeout(() => void findBot().then(connect), 2000);
  };
  sock.onmessage = (e) => {
    if (state.ws !== sock || state.round) return;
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
  if (isFinal() && !confirm(`Switch the FINAL bot to "${name}"?`)) return;
  const by = myName();
  if (!by) return;
  const msg: Control = { setPreset: { name, by } };
  state.ws?.send(JSON.stringify(msg));
}

// The recorded rounds the bot serves, newest first.
let rounds: RoundEntry[] = [];
async function listRounds(): Promise<void> {
  const files: string[] = await (await fetch(`${base()}/recordings`)).json();
  rounds = groupRounds(files);
}

async function loadBot(): Promise<void> {
  await findBot();
  state.following = true;
  // After a refresh the round watched before comes back. Naming it before
  // the socket opens keeps the live round's lines out of it.
  const want = state.bootRestore ? (saved.round ?? "") : "";
  state.round = want;
  rounds = [];
  // Clearing belongs to the mode switch, not to connect(): the socket's
  // retry loop calls connect() every two seconds and must keep whatever
  // the user is watching, offline frames included.
  resetView();
  connect();
  if (!want) void fillIdle();
  const names: string[] = await (await fetch(`${base()}/presets`)).json();
  $("presets").replaceChildren(
    ...names.map((n) => {
      const b = document.createElement("button");
      b.value = n;
      b.textContent = n;
      b.onclick = () => setPreset(n);
      return b;
    }),
  );
  showPreset(state.turns[state.frame]?.preset);
  await listRounds();

  // Live stays the default when the round watched before is gone.
  if (want === "sample" || rounds.some((r) => r.key === want)) watch(want);
  else if (want && address.has("round")) {
    notFound = want;
    // The address's turn and view are not for the round picked instead.
    state.bootRestore = false;
    show();
  } else if (want) watch("");
  else show();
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
// on every restart — so replay all of them, oldest first.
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
          // A recorded round was picked while the live one loaded.
          if (state.round) break;
          takeFile(text, held);
        }
        break;
      }
      if (attempt < 2) await new Promise((r) => setTimeout(r, 1200));
    }
  } catch {
    // discovery failed; the socket's own lines keep the view alive
  }
  restoring = false;
  if (state.round) return;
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
  if (state.round !== "" || restoring || state.turns.length > 0) return;
  try {
    const files: string[] = await (await fetch(`${base()}/recordings`)).json();
    const f = files.at(-1);
    if (!f) return;
    const text = await (await fetch(`${base()}/recordings/${f}`)).text();
    if (state.round !== "" || state.turns.length > 0) return;
    takeFile(text, new Set());
    restoreView();
    show();
  } catch {
    // stay as-is until the bot talks
  }
}

// A recorded round is on its way from the bot: the files are large.
let loading = false;
// The round an address asked for that the bot does not have.
let notFound: string | undefined;

// Switches to the live round (""), the sample, or a recorded round by key.
function watch(round: string): void {
  loading = false;
  setPlaying(false);
  state.round = saved.round = round;
  resetView();
  if (round === "sample") {
    for (const l of sampleLines) take(l);
    state.following = false;
    restoreView();
  } else if (round) {
    state.following = false;
    loading = true;
    void (async () => {
      const held = new Set<string>();
      for (const f of rounds.find((r) => r.key === round)?.files ?? []) {
        const text = await (await fetch(`${base()}/recordings/${f}`)).text();
        // Another round was picked while this one loaded.
        if (state.round !== round) return;
        takeFile(text, held);
      }
      loading = false;
      restoreView();
      saved.turn = state.frame;
      persist();
      show();
    })();
  } else {
    state.following = true;
    state.lastLineAt = Date.now(); // grace before the silence alarm
    connect();
    void fillIdle();
  }
  saved.following = state.following;
  persist();
  show();
}

// The rounds list.
const roundsDialog = $<HTMLDialogElement>("rounds");
const roundFilter = $<HTMLInputElement>("round-filter");
function fillRounds(): void {
  showRounds($("round-list"), rounds, {
    base: base(),
    current: state.round,
    filter: roundFilter.value,
    pick: (key) => {
      roundsDialog.close();
      watch(key);
    },
  });
}
function openRounds(): void {
  roundsDialog.showModal();
  fillRounds();
  $("round-list")
    .querySelector('[aria-current="true"]')
    ?.scrollIntoView({ block: "center" });
  // A live round ends and another is recorded while the page stays open.
  const newest = rounds[0]?.key;
  void listRounds().then(() => {
    if (rounds[0]?.key !== newest) fillRounds();
  });
}
$("round-open").onclick = openRounds;
roundFilter.oninput = fillRounds;
$("round-sample").onclick = () => {
  roundsDialog.close();
  watch("sample");
};
const helpDialog = $<HTMLDialogElement>("help");
$("help-open").onclick = () => helpDialog.showModal();
// A click on the backdrop closes a dialog.
for (const d of [roundsDialog, helpDialog])
  d.onclick = (e) => {
    if (e.target === d) d.close();
  };

// One round older (1) or newer (-1) than the one on screen. The live
// round is newer than every recording, and usually has one of its own.
function stepRound(step: 1 | -1): void {
  const at = rounds.findIndex((r) => r.key === state.round);
  if (state.round && at < 0) return;
  let to = at + step;
  if (!state.round) {
    if (step < 0) return;
    const live = state.header && roundKey(state.header);
    to = rounds[0]?.key === live ? 1 : 0;
  }
  if (to < 0) watch("");
  else if (rounds[to]) watch(rounds[to].key);
}
$("round-older").onclick = () => stepRound(1);
$("round-newer").onclick = () => stepRound(-1);

// Moves the shown turn; the view stops following the newest one.
function seek(frame: number): void {
  state.following = false;
  state.frame = frame;
  saved.turn = frame;
  saved.following = false;
  persist();
  show();
}
function toLast(): void {
  setPlaying(false);
  state.following = true;
  saved.following = true;
  persist();
  show();
}
function seekEvent(step: 1 | -1): void {
  const frame = nearestEvent(roundEvents(), state.frame, step);
  if (frame === undefined) return;
  const e = roundEvents().find((e) => e.frame === frame && e.pos);
  if (e && !followId) lookAt(e.pos);
  seek(frame);
}

// Playback steps through the recording at the chosen multiple of the
// round's own pace: its median gap between turns (a second when unknown).
const speedSel = $<HTMLSelectElement>("speed");
if (saved.speed) {
  // The address may ask for a speed the list does not have.
  if (![...speedSel.options].some((o) => Number(o.value) === saved.speed))
    speedSel.add(new Option(`${saved.speed}×`, String(saved.speed)));
  speedSel.value = String(saved.speed);
}
const speed = () => Number(speedSel.value) || 5;
const playStep = () => (timing.medianGap(state.turns) || 1000) / speed();
let playing = 0;
function setPlaying(on: boolean): void {
  window.clearInterval(playing);
  playing = 0;
  if (on && state.frame < state.turns.length - 1)
    playing = window.setInterval(() => {
      if (state.frame >= state.turns.length - 1) setPlaying(false);
      else seek(state.frame + 1);
    }, playStep());
  $("play").classList.toggle("on", !!playing);
  $("play").textContent = playing ? "⏸" : "▶";
}
speedSel.onchange = () => {
  saved.speed = speed();
  persist();
  if (playing) setPlaying(true);
};
import.meta.hot?.dispose(() => window.clearInterval(playing));

$("play").onclick = () => setPlaying(!playing);
$("to-first").onclick = () => seek(0);
$("to-last").onclick = toLast;
$("step-back").onclick = () => seek(state.frame - 1);
$("step-on").onclick = () => seek(state.frame + 1);
$("event-back").onclick = () => seekEvent(-1);
$("event-on").onclick = () => seekEvent(1);
$("live").onclick = () => {
  if (state.round) watch("");
  else toLast();
};

// The timeline scrubs: a press or a drag goes to the turn under the
// pointer, a hover names it.
const timelineFrame = (e: PointerEvent) => {
  const rect = timeline.getBoundingClientRect();
  return frameAt(rect.width, state.turns.length, e.clientX - rect.left);
};
timeline.onpointerdown = (e) => {
  if (e.button !== 0 || !state.turns.length) return;
  timeline.setPointerCapture(e.pointerId);
  seek(timelineFrame(e));
};
timeline.onpointermove = (e) => {
  if (!state.turns.length) return;
  hover = timelineFrame(e);
  if (e.buttons & 1) return seek(hover);
  drawTimeline(timeline, state.turns, state.frame, hover);
  showTip();
};
timeline.onpointerleave = () => {
  hover = undefined;
  drawTimeline(timeline, state.turns, state.frame, hover);
  showTip();
};

// The whole arena, outer ring included, when the shown turn tells its
// size.
function arenaBox() {
  const size = (state.turns[state.frame]?.state as State | undefined)?.size;
  return size && { minX: 0, minY: 0, w: size[0], h: size[1] };
}

// Fits the whole arena; the seen map when the arena's size is unknown.
function fitMap(): void {
  followId = undefined;
  const arena = arenaBox();
  state.view.zoom = arena && transform(canvas, arena, {}).cell / ZOOM_PX;
  state.view.center = arena && [arena.w / 2, arena.h / 2];
  persistView();
  repaint();
}
$("fit").onclick = fitMap;

// Keys work anywhere but in a field or an open dialog.
const keydown = (e: KeyboardEvent) => {
  if (e.ctrlKey || e.metaKey || e.altKey) return;
  if (
    (e.target as Element).closest?.("input, select, textarea, dialog") ||
    document.querySelector("dialog[open]")
  )
    return;
  const big = e.shiftKey ? 10 : 1;
  // By physical key, so the Russian layout works too.
  switch (e.code) {
    case "ArrowLeft":
      seek(state.frame - big);
      break;
    case "ArrowRight":
      seek(state.frame + big);
      break;
    case "Space":
      setPlaying(!playing);
      break;
    case "Comma":
      seekEvent(-1);
      break;
    case "Period":
      seekEvent(1);
      break;
    case "Home":
      seek(0);
      break;
    case "End":
      toLast();
      break;
    case "BracketLeft":
      stepRound(1);
      break;
    case "BracketRight":
      stepRound(-1);
      break;
    case "KeyL":
      $("live").click();
      break;
    case "KeyR":
      openRounds();
      break;
    case "Digit0":
      fitMap();
      break;
    case "Slash":
      helpDialog.showModal();
      break;
    default: {
      const no = /^Digit([1-9])$/.exec(e.code)?.[1];
      const mouse = (
        (state.turns[state.frame]?.state as State)?.mice ?? []
      ).find((m) => state.memory.mouseNo(m.id) === no);
      if (!mouse) return;
      follow(mouse.id);
    }
  }
  e.preventDefault();
};
document.addEventListener("keydown", keydown);
import.meta.hot?.dispose(() =>
  document.removeEventListener("keydown", keydown),
);

// Wheel zoom anchored on the cell under the cursor: the anchored point
// stays put, so the wheel doubles as panning. It zooms out to ZOOM_MIN, or
// further when the whole arena needs it to fit. Double click returns to
// the fit view. A zoom takes the camera off its mouse.
const ZOOM_STEP = 1.25;
const ZOOM_MAX = 15;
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
      "Orders are available live, while the squad is on the map.";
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
    text = "Pick a cell inside the map.";
  } else if (kind === "wall" || kind === "spawn") {
    text = "This cell cannot be entered. Pick a passage.";
  } else {
    const audience = orderAudience.value as Audience;
    const info = waypointState(t.debug);
    const ids = recipients(audience, picked, livingIds(arena), info.teams);
    if (audience !== "all" && !info.targeted) {
      text = 'Pick "Whole squad". This bot accepts only squad-wide orders.';
    } else if (!ids.length) {
      text = "Pick at least one living mouse.";
    } else {
      const by = myName();
      if (!by) return;
      const order = {
        round: arena.roundId,
        position,
        by,
        ...(audience === "all" ? {} : { mice: ids }),
      };
      const msg: Control = { waypoint: order };
      state.ws!.send(JSON.stringify(msg));
      text = `Order sent · ${mouseLabels(audience === "all" ? [] : ids)} → (${x}, ${y}).`;
    }
  }
  waypointFeedback = { text, turn: arena.turnNo ?? 0 };
  $("waypoint-status").textContent = text;
  showTab("squad");
};

canvas.onwheel = (e) => {
  e.preventDefault();
  const b = state.memory.bounds();
  if (!b) return;
  followId = undefined;
  const { px, py, gx, gy } = mapPoint(e, b);
  const f = e.deltaY < 0 ? ZOOM_STEP : 1 / ZOOM_STEP;
  const arena = arenaBox();
  const widest = arena ? frameCell(canvas, arena) / ZOOM_PX : ZOOM_MIN;
  state.view.zoom = Math.min(ZOOM_MAX, Math.max(widest, zoomNow(b) * f));
  const { cell: cell2 } = transform(canvas, b, state.view);
  state.view.center = [
    (canvas.width / 2 - (px - gx * cell2)) / cell2,
    (canvas.height / 2 - (py - gy * cell2)) / cell2,
  ];
  clampCenter(canvas, b, state.view, arenaBox());
  persistView();
  repaint();
};
canvas.ondblclick = fitMap;
// Drag pans the viewport: the centre cell moves opposite the pointer by
// the drag distance measured in cells, so the map follows the hand. With
// no explicit centre yet, it starts from the bounds' middle, the same one
// draw() would pick. A drag takes the camera off its mouse.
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
  const frame = state.frame;
  let text = "";
  if (b && beliefOn.checked) {
    const { gx, gy } = mapPoint(e, b);
    const [x, y] = [Math.floor(gx), Math.floor(gy)];
    const seen = state.memory.cells.get(`${x},${y}`);
    const p = state.belief.at(x, y, frame);
    if (p !== undefined && !(seen && seen.firstSeen <= frame))
      text = `Forecast: passage with probability ${p.toFixed(2)}`;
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
  followId = undefined;
  const rect = canvas.getBoundingClientRect();
  const dx = ((e.clientX - drag.x) * canvas.width) / rect.width;
  const dy = ((e.clientY - drag.y) * canvas.height) / rect.height;
  drag.x = e.clientX;
  drag.y = e.clientY;
  state.view.center ??= [b.minX + b.w / 2, b.minY + b.h / 2];
  const { cell } = transform(canvas, b, state.view);
  state.view.center[0] -= dx / cell;
  state.view.center[1] -= dy / cell;
  repaint();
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

// The map fills its stage: the canvas buffer matches its CSS size times
// the device pixel ratio, so the drawing stays crisp and the transform
// math keeps working in real pixels.
function resize(): void {
  const dpr = window.devicePixelRatio || 1;
  canvas.width = Math.max(200, Math.floor(canvas.clientWidth * dpr));
  canvas.height = Math.max(200, Math.floor(canvas.clientHeight * dpr));
  timeline.width = Math.max(200, Math.floor(timeline.clientWidth * dpr));
  timeline.height = Math.floor(TIMELINE_HEIGHT * dpr);
  show();
}
window.onresize = resize;

// Accept hot updates of this module and its dependencies: vite re-runs
// this file instead of reloading the page, and the state in store.ts
// survives, so a landed feature never wipes the map.
if (import.meta.hot) import.meta.hot.accept();
// Snow, smoke and animals outside the arena.
const stopBackdrop = animateBackdrop();
import.meta.hot?.dispose(stopBackdrop);
showTab(saved.tab ?? "squad");
if (import.meta.hot?.data.ran) {
  // A hot update, not a boot: the handlers above are rebound already.
  // Reconnect the socket so its handlers use the new code and repaint
  // from the kept state; a live round refills from its recording file.
  resize();
  void findBot().then(async () => {
    if (state.round === "") connect();
    await listRounds();
    show();
  });
} else {
  if (import.meta.hot) import.meta.hot.data.ran = true;
  resize();
  void loadBot();
}
