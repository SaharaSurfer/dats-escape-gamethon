// Drawing one DatsEscape game state: the squad's merged vision, not a map.
// Cells and walls arrive as seen [x,y] pairs; everything unseen stays dark
// and is never a wall. Marks and the HUD come from the planner's debug output
// and draw over the map without knowing the game (docs/ZONES.md, Planner).
import { drawAttacks, type Attack } from "./attacks";
import { drawBelief, type BeliefHistory } from "./belief";
import { mapCentre, ringRadii } from "./map-geometry";
import { exitCells } from "./exit";
import type { Death } from "./deaths";
import type { components } from "./game.gen";
import type { HiddenTraps, Turn } from "./contracts.gen";
import { along, noGlides, type Glides } from "./glide";
import { drawGoals, type MouseGoal } from "./goals";
import { drawMovement } from "./movement";
import { SAFE_CLASSES } from "./safe";
import { drawLanes, drawRing, type Lanes } from "./lanes";
import type { HudLine, Mark } from "./debug";
import { FACING, STATIONARY, type Memory } from "./world";

// Our mice all wear one blue; enemies stay red.
export const MOUSE_COLOR = "#4fc3f7";

export interface DrawOpts {
  goals?: MouseGoal[];
  shut?: [number, number][];
  // The predicted map, drawn as of opts.turn; unset when toggled off.
  belief?: BeliefHistory;
  deaths?: Death[];
  turns?: Turn[];
  marks?: Mark[];
  attacks?: Attack[];
  memory?: Memory;
  // The turn being drawn, so a scrubbed recording shows only what was
  // known by then. Live view omits it: everything remembered counts.
  turn?: number;
  trailLifetime?: number;
  // The safe-cell layer, "x,y" to class (safe.ts), when shown.
  safe?: Map<string, number>;
  // A simulated round's hidden traps, when shown.
  hidden?: HiddenTraps;
  // The ball-lane layer (lanes.ts), when shown.
  lanes?: Lanes;
  // The viewport: zoom over the fit scale, centred on a cell (the bounds'
  // middle when unset). The canvas keeps its size; the scale inside it
  // changes.
  view?: View;
  // Leave out what moves between turns (our mice, enemies, balls):
  // drawMovers paints them, wherever on their way they are.
  still?: boolean;
}

// The map's transform: the fit scale times the zoom, clamped so cells stay
// drawable, centred on the view's centre cell. Both draw() and the wheel
// handler read it, so the zoom anchors on what the cursor points at.
export interface View {
  zoom: number;
  center?: [number, number];
}

export function transform(
  canvas: HTMLCanvasElement,
  b: { minX: number; minY: number; w: number; h: number },
  view: View,
): { cell: number; ox: number; oy: number } {
  // The fit scale stays unrounded: once the seen map outgrows the canvas
  // (the arena is taller than 800 px), a floored base hits zero and pins
  // the cell at its clamp — the map shrank to nothing and the wheel went
  // dead at every zoom level. Unrounded, fit shows the whole seen map and
  // every zoom step changes the picture.
  const base = Math.min(canvas.width / b.w, canvas.height / b.h);
  const cell = Math.min(120, Math.max(0.01, base * view.zoom));
  const cx = view.center?.[0] ?? b.minX + b.w / 2;
  const cy = view.center?.[1] ?? b.minY + b.h / 2;
  return {
    cell,
    ox: canvas.width / 2 - cx * cell,
    oy: canvas.height / 2 - cy * cell,
  };
}

// Keeps the view's centre within reach of the map: a saved centre from an
// older session, or a wild drag, must never point the camera at empty
// space, where nothing draws and zoom looks dead. The centre may wander
// half a viewport past the bounds, no further.
export function clampCenter(
  canvas: HTMLCanvasElement,
  b: { minX: number; minY: number; w: number; h: number },
  view: View,
): void {
  const { cell } = transform(canvas, b, view);
  const vw = canvas.width / cell;
  const vh = canvas.height / cell;
  const cx = view.center?.[0] ?? b.minX + b.w / 2;
  const cy = view.center?.[1] ?? b.minY + b.h / 2;
  view.center = [
    Math.min(b.minX + b.w - 1 + vw / 2, Math.max(b.minX - vw / 2, cx)),
    Math.min(b.minY + b.h - 1 + vh / 2, Math.max(b.minY - vh / 2, cy)),
  ];
}

function boundsOf(
  pts: number[][],
): { minX: number; minY: number; w: number; h: number } | undefined {
  if (pts.length === 0) return undefined;
  const xs = pts.map((p) => p[0]);
  const ys = pts.map((p) => p[1]);
  const minX = Math.min(...xs);
  const minY = Math.min(...ys);
  return {
    minX,
    minY,
    w: Math.max(...xs) - minX + 1,
    h: Math.max(...ys) - minY + 1,
  };
}

// The cells where the state shows an item of one type right now, keyed
// like the memory's item keys without their type suffix.
function itemsNow(s: State, type: string): Set<string> {
  const out = new Set<string>();
  const push = (p: number[] | undefined) => {
    if (p) out.add(`${p[0]},${p[1]}`);
  };
  if (type === "coin") for (const [x, y] of s.coins ?? []) out.add(`${x},${y}`);
  else if (type === "cheese")
    for (const [x, y] of s.cheese ?? []) out.add(`${x},${y}`);
  else if (type === "boots") for (const p of s.boots ?? []) push(p);
  else if (type === "belts") for (const p of s.belts ?? []) push(p);
  else if (type === "armors") for (const p of s.armors ?? []) push(p);
  else if (type === "caps") for (const p of s.caps ?? []) push(p);
  else if (type === "bag") for (const b of s.bags ?? []) push(b.position);
  return out;
}

export type State = components["schemas"]["dto.PlayerResponse"];

// Empty lists may be absent from the JSON (the rules say so), so every
// optional array reads through ?? [].

const EVENT_COLORS: Record<string, string> = {
  hatch: "#ff5252",
  teleport: "#b388ff",
  ball: "#ff8a80",
};

// One colour per ground item, for the bright state drawing and the dim
// remembered marks alike.
const ITEM_COLORS: Record<string, string> = {
  coin: "#ffd54f",
  cheese: "#fff3c4",
  boots: "#64b5f6",
  belts: "#ffb74d",
  armors: "#cfd8dc",
  caps: "#b388ff",
  bag: "#8d6e63",
};
const ITEM_GLYPHS: Record<string, string> = {
  boots: "bo",
  belts: "be",
  armors: "ar",
  caps: "ca",
  bag: "?",
};

function label(id: string | undefined): string {
  return id?.match(/(\d+)$/)?.[1] ?? (id ?? "?").slice(0, 2);
}
export { label };

// A mark's colour is any CSS colour the planner names; anything that does
// not look like one falls back to the alarm red, never to canvas black.
const COLOUR_RE = /^#[0-9a-fA-F]{3,8}$|^[a-zA-Z]{3,20}$/;
const markColour = (m: Mark): string => {
  const c = m.colour ?? m.color;
  return typeof c === "string" && COLOUR_RE.test(c) ? c : "#ff5252";
};

function text(
  ctx: CanvasRenderingContext2D,
  s: string,
  x: number,
  y: number,
  size: number,
  fill: string,
): void {
  ctx.fillStyle = fill;
  ctx.font = `${size}px system-ui, sans-serif`;
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  // A dark outline keeps the text readable over a tinted layer.
  ctx.lineJoin = "round";
  ctx.lineWidth = Math.max(2, size * 0.25);
  ctx.strokeStyle = "#0b0b10";
  ctx.strokeText(s, x, y);
  ctx.fillText(s, x, y);
}

// Every [x,y] the state names, for the view's bounding box: the state
// carries no map bounds, so the view zooms to what is visible.
function points(s: State): number[][] {
  const pts: number[][] = [...(s.cells ?? []), ...(s.walls ?? [])];
  for (const p of [
    ...(s.coins ?? []),
    ...(s.cheese ?? []),
    ...(s.boots ?? []),
    ...(s.belts ?? []),
    ...(s.armors ?? []),
    ...(s.caps ?? []),
  ])
    pts.push([p[0], p[1]]);
  for (const b of s.bags ?? []) if (b.position) pts.push(b.position);
  for (const t of s.traps ?? []) if (t.position) pts.push(t.position);
  for (const t of s.trapEvents ?? []) if (t.position) pts.push(t.position);
  for (const m of s.mice ?? []) if (m.position) pts.push(m.position);
  for (const e of s.enemy ?? []) if (e.position) pts.push(e.position);
  return pts;
}

// The view's bounds come from the memory when there is one: it only
// grows, so the zoom holds still between turns. Without it, fall back
// to the points this state names.
function place(canvas: HTMLCanvasElement, s: State, opts: DrawOpts) {
  const b =
    opts.memory?.bounds() ??
    boundsOf(points(s)) ??
    (ringRadii(s) && s.size
      ? { minX: 0, minY: 0, w: s.size[0], h: s.size[1] }
      : undefined);
  return b && transform(canvas, b, opts.view ?? { zoom: 1 });
}

// A visible rolling ball, its centre at [px,py] in pixels.
function drawBall(
  ctx: CanvasRenderingContext2D,
  cell: number,
  px: number,
  py: number,
  t: { active?: boolean; facing?: string },
): void {
  ctx.beginPath();
  ctx.arc(px, py, cell * 0.34, 0, Math.PI * 2);
  // White over a dark rim reads on plain floor and on a tinted layer.
  ctx.strokeStyle = "#0b0b10";
  ctx.lineWidth = Math.max(3, cell * 0.16);
  ctx.stroke();
  if (t.active) {
    ctx.fillStyle = "#fff";
    ctx.fill();
  } else {
    ctx.strokeStyle = "#fff";
    ctx.lineWidth = Math.max(1.5, cell * 0.07);
    ctx.stroke();
  }
  const [fx, fy] = FACING[t.facing ?? ""] ?? [0, 0];
  if (fx || fy) {
    ctx.strokeStyle = "#616161";
    ctx.lineWidth = Math.max(2, cell * 0.08);
    ctx.beginPath();
    ctx.moveTo(px, py);
    ctx.lineTo(px + fx * cell * 0.45, py + fy * cell * 0.45);
    ctx.stroke();
  }
}

// A mouse drawn like one — oval body, triangular head, ears, a curling
// tail — its centre at [px,py] in pixels, facing along [fx,fy], with
// health and label over it. Everything scales with the cell; the tail,
// ears and eyes drop first as the view zooms out.
function drawUnit(
  ctx: CanvasRenderingContext2D,
  cell: number,
  px: number,
  py: number,
  [fx, fy]: number[],
  hp: number | undefined,
  main: string,
  name?: string,
): void {
  const r = cell * 0.32;
  ctx.save();
  ctx.translate(px, py);
  ctx.rotate(Math.atan2(fy, fx));
  // Tail: root under the body, curling behind and aside.
  if (cell >= 12) {
    ctx.strokeStyle = main;
    ctx.lineWidth = Math.max(1.5, cell * 0.06);
    ctx.lineCap = "round";
    ctx.beginPath();
    ctx.moveTo(-r * 0.7, 0);
    ctx.bezierCurveTo(-r * 1.5, r * 0.2, -r * 1.2, r * 0.75, -r * 1.9, r * 0.8);
    ctx.stroke();
  }
  // Ears: two discs peeking past the head's base.
  if (cell >= 16) {
    ctx.fillStyle = main;
    for (const s of [-1, 1]) {
      ctx.beginPath();
      ctx.arc(r * 0.45, s * r * 0.62, r * 0.32, 0, Math.PI * 2);
      ctx.fill();
    }
  }
  // Body, then the head's wedge over it.
  ctx.fillStyle = main;
  ctx.beginPath();
  ctx.ellipse(-r * 0.1, 0, r * 1.05, r * 0.74, 0, 0, Math.PI * 2);
  ctx.fill();
  ctx.beginPath();
  ctx.moveTo(r * 0.4, -r * 0.6);
  ctx.lineTo(r * 1.55, 0);
  ctx.lineTo(r * 0.4, r * 0.6);
  ctx.closePath();
  ctx.fill();
  // Eyes, when the view is close enough to carry them.
  if (cell >= 18) {
    ctx.fillStyle = "#111";
    for (const s of [-1, 1]) {
      ctx.beginPath();
      ctx.arc(r * 0.85, s * r * 0.2, Math.max(1, r * 0.09), 0, Math.PI * 2);
      ctx.fill();
    }
  }
  ctx.restore();
  if (hp !== undefined) {
    const frac = Math.max(0, Math.min(1, hp / 100));
    ctx.fillStyle = "#333";
    ctx.fillRect(px - cell * 0.4, py - cell * 0.52, cell * 0.8, cell * 0.1);
    ctx.fillStyle =
      frac > 0.5 ? "#66d17a" : frac > 0.25 ? "#e2b344" : "#d16060";
    ctx.fillRect(
      px - cell * 0.4,
      py - cell * 0.52,
      cell * 0.8 * frac,
      cell * 0.1,
    );
  }
  if (name && cell >= 20)
    text(ctx, name, px, py + cell * 0.44, cell * 0.26, "#ddd");
}

// What moves between turns, over a drawing made with opts.still: visible
// balls, our mice and the enemies in view, each the share `progress` (0 to
// 1) of the way along its glide to where the state has it. One without a
// glide stands where the state has it.
export function drawMovers(
  canvas: HTMLCanvasElement,
  raw: unknown,
  opts: DrawOpts,
  glides: Glides,
  progress: number,
): void {
  const s = raw as State;
  const placed = place(canvas, s, opts);
  if (!placed) return;
  const { cell, ox, oy } = placed;
  const ctx = canvas.getContext("2d")!;
  // Where a mover is now, in pixels, and the way it faces.
  const spot = (
    path: number[][] | undefined,
    position: number[],
    facing: string | undefined,
  ) => {
    const at =
      path && progress < 1
        ? along(path, progress)
        : { at: position, heading: [0, 0] };
    const [hx, hy] = at.heading;
    return {
      px: ox + (at.at[0] + 0.5) * cell,
      py: oy + (at.at[1] + 0.5) * cell,
      heading: hx || hy ? at.heading : (FACING[facing ?? ""] ?? [0, 0]),
    };
  };
  (opts.lanes?.at ?? []).forEach((p, i) => {
    const { px, py } = spot(glides.rings[i], p, undefined);
    drawRing(ctx, cell, px, py);
  });
  (s.traps ?? []).forEach((t, i) => {
    if (!t.position) return;
    const { px, py } = spot(glides.traps[i], t.position, t.facing);
    drawBall(ctx, cell, px, py, t);
  });
  for (const m of s.mice ?? []) {
    if (!m.position) continue;
    const coins = (m as { pocket?: { coins?: number } }).pocket?.coins ?? 0;
    const no = opts.memory?.mouseNo(m.id) ?? label(m.id);
    const { px, py, heading } = spot(
      glides.units.get(m.id ?? ""),
      m.position,
      m.facing,
    );
    drawUnit(
      ctx,
      cell,
      px,
      py,
      heading,
      m.hp,
      MOUSE_COLOR,
      `${no}${coins ? ` ${coins}c` : ""}`,
    );
  }
  for (const e of s.enemy ?? []) {
    if (!e.position) continue;
    const coins = (e as { pocket?: { coins?: number } }).pocket?.coins ?? 0;
    const { px, py, heading } = spot(
      glides.units.get(e.id ?? ""),
      e.position,
      e.facing,
    );
    drawUnit(
      ctx,
      cell,
      px,
      py,
      heading,
      e.hp,
      "#ef5350",
      coins ? `${coins}c` : undefined,
    );
  }
}

export function draw(
  canvas: HTMLCanvasElement,
  raw: unknown,
  opts: DrawOpts = {},
): void {
  const s = raw as State;
  const ctx = canvas.getContext("2d")!;
  // Unexplored space is the darkest thing on the map; seen cells, walls
  // and their remembered copies sit clearly above it.
  ctx.fillStyle = "#0e0e12";
  ctx.fillRect(0, 0, canvas.width, canvas.height);

  const rings = ringRadii(s);
  const placed = place(canvas, s, opts);
  if (!placed) return;
  const { cell, ox, oy } = placed;
  const cx = (x: number) => ox + (x + 0.5) * cell;
  const cy = (y: number) => oy + (y + 0.5) * cell;

  if (opts.belief)
    drawBelief(
      ctx,
      opts.belief,
      opts.turn ?? Number.POSITIVE_INFINITY,
      cell,
      ox,
      oy,
    );

  // Predictions belong to this frame only. Paint them beneath observed
  // terrain so even a stale prediction cannot cover known floor or walls.
  if (opts.shut?.length) {
    ctx.save();
    ctx.fillStyle = "#393347";
    ctx.strokeStyle = "#a99aba";
    ctx.lineWidth = cell * 0.09;
    ctx.beginPath();
    for (const [x, y] of opts.shut) {
      const px = ox + x * cell,
        py = oy + y * cell;
      ctx.fillRect(px, py, cell, cell);
      ctx.moveTo(px + cell * 0.1, py + cell * 0.5);
      ctx.lineTo(px + cell * 0.5, py + cell * 0.1);
      ctx.moveTo(px + cell * 0.1, py + cell * 0.9);
      ctx.lineTo(px + cell * 0.9, py + cell * 0.1);
      ctx.moveTo(px + cell * 0.5, py + cell * 0.9);
      ctx.lineTo(px + cell * 0.9, py + cell * 0.5);
    }
    ctx.stroke();
    ctx.restore();
  }

  // Remembered cells, dimmer: everything the squad has ever seen but
  // does not see this turn. A scrubbed recording shows the as-of-turn map:
  // a cell first seen later than the drawn turn stays dark.
  if (opts.memory) {
    const asOf = opts.turn ?? Number.POSITIVE_INFINITY;
    for (const [key, c] of opts.memory.cells) {
      if (c.firstSeen > asOf) continue;
      const [x, y] = key.split(",").map(Number);
      ctx.fillStyle =
        c.kind === "wall"
          ? "#40404e"
          : c.kind === "spawn"
            ? "#3d3158"
            : "#242430";
      ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
    }
  }

  // Floor and walls the state saw this turn, bright over the memory.
  ctx.fillStyle = "#2e2e3a";
  for (const [x, y] of s.cells ?? [])
    ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
  ctx.fillStyle = "#5a5a68";
  for (const [x, y] of s.walls ?? [])
    ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);

  // The safe-cell layer tints known floor, under everything else. The
  // model also classes cells not seen yet; in fog they would read as
  // painted walls, so they wait until the squad sees floor there.
  if (opts.safe?.size) {
    const asOf = opts.turn ?? Number.POSITIVE_INFINITY;
    ctx.save();
    // Faint, so balls, loot and labels over it stay readable.
    ctx.globalAlpha = 0.25;
    for (const [key, k] of opts.safe) {
      const seen = opts.memory?.cells.get(key);
      if (
        opts.memory &&
        (!seen || seen.kind === "wall" || seen.firstSeen > asOf)
      )
        continue;
      const tint = SAFE_CLASSES[k];
      if (!tint) continue;
      const [x, y] = key.split(",").map(Number);
      ctx.fillStyle = tint.color;
      ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
    }
    ctx.restore();
  }

  // A simulated round's hidden traps, seen or not, in their event colours
  // and dashed apart from what the squad knows: a square per hatch or
  // teleport, a line along each ball lane.
  if (opts.hidden) {
    ctx.save();
    ctx.lineWidth = Math.max(1, cell * 0.08);
    ctx.setLineDash([Math.max(2, cell * 0.2), Math.max(2, cell * 0.15)]);
    const r = cell * 0.4;
    for (const [type, cells] of [
      ["hatch", opts.hidden.hatches],
      ["teleport", opts.hidden.teleports],
    ] as const) {
      ctx.strokeStyle = EVENT_COLORS[type];
      for (const [x, y] of cells)
        ctx.strokeRect(cx(x) - r, cy(y) - r, 2 * r, 2 * r);
    }
    ctx.strokeStyle = EVENT_COLORS.ball;
    ctx.beginPath();
    for (const [x1, y1, x2, y2] of opts.hidden.lanes) {
      ctx.moveTo(cx(x1), cy(y1));
      ctx.lineTo(cx(x2), cy(y2));
    }
    ctx.stroke();
    ctx.restore();
  }

  if (opts.lanes)
    drawLanes(
      ctx,
      opts.lanes,
      cell,
      ox,
      oy,
      opts.memory,
      opts.turn ?? Number.POSITIVE_INFINITY,
      false,
    );

  // These are geometric guides, including on parts of the map still in fog.
  if (rings) {
    const [x, y] = mapCentre(s);
    ctx.save();
    ctx.lineWidth = 1.25;
    ctx.strokeStyle = "#84b7d9";
    ctx.beginPath();
    ctx.arc(cx(x), cy(y), rings.outer * cell, 0, Math.PI * 2);
    ctx.stroke();
    ctx.strokeStyle = "#dfba79";
    ctx.setLineDash([6, 4]);
    ctx.beginPath();
    ctx.arc(cx(x), cy(y), rings.inner * cell, 0, Math.PI * 2);
    ctx.stroke();
    ctx.restore();
  }

  if (opts.turns && opts.turn !== undefined && opts.memory)
    drawMovement(
      ctx,
      opts.turns,
      opts.turn,
      cell,
      ox,
      oy,
      (id) => opts.memory!.mouseNo(id),
      opts.trailLifetime ?? 35,
    );

  // Ground loot: coins and cheese carry an amount, the rest are singletons.
  for (const [x, y, n] of s.coins ?? []) {
    ctx.fillStyle = "#ffd54f";
    ctx.beginPath();
    ctx.arc(cx(x), cy(y), cell * 0.18, 0, Math.PI * 2);
    ctx.fill();
    if (n > 1 && cell >= 18)
      text(ctx, String(n), cx(x), cy(y) + cell * 0.32, cell * 0.28, "#ffd54f");
  }
  for (const [x, y, n] of s.cheese ?? []) {
    const r = cell * 0.26;
    ctx.fillStyle = "#fff3c4";
    ctx.beginPath();
    ctx.moveTo(cx(x) - r, cy(y) + r * 0.7);
    ctx.lineTo(cx(x) + r, cy(y) + r * 0.7);
    ctx.lineTo(cx(x), cy(y) - r);
    ctx.fill();
    if (n > 1 && cell >= 18)
      text(ctx, String(n), cx(x), cy(y) + cell * 0.34, cell * 0.28, "#fff3c4");
  }
  const item = (p: number[] | undefined, type: string) => {
    if (!p) return;
    const r = cell * 0.22;
    ctx.fillStyle = ITEM_COLORS[type] ?? "#fff";
    ctx.fillRect(cx(p[0]) - r, cy(p[1]) - r, r * 2, r * 2);
    const glyph = ITEM_GLYPHS[type];
    if (glyph && cell >= 18)
      text(ctx, glyph, cx(p[0]), cy(p[1]), cell * 0.26, "#111");
  };
  for (const p of s.boots ?? []) item(p, "boots");
  for (const p of s.belts ?? []) item(p, "belts");
  for (const p of s.armors ?? []) item(p, "armors");
  for (const p of s.caps ?? []) item(p, "caps");
  for (const b of s.bags ?? []) {
    item(b.position, "bag");
    // The bag's contents are visible in the API: its coins are what a
    // detour pays for.
    if (b.position && (b.coins ?? 0) > 0 && cell >= 18)
      text(
        ctx,
        String(b.coins),
        cx(b.position[0]),
        cy(b.position[1]) + cell * 0.36,
        cell * 0.24,
        "#ffd54f",
      );
  }

  // Fired traps are drawn from the memory below, which keeps each firing
  // with its type; visible balls come with the movers.
  // Paint exactly the reported tiles, including partial sightings.
  {
    const cells = exitCells(s);
    const xs = cells.map(([x]) => x),
      ys = cells.map(([, y]) => y);
    const left = Math.min(...xs),
      right = Math.max(...xs);
    const top = Math.min(...ys),
      bottom = Math.max(...ys);
    const sx = cx((left + right) / 2),
      sy = cy((top + bottom) / 2);
    const onScreen = cells.some(
      ([x, y]) =>
        cx(x) + cell / 2 > 0 &&
        cx(x) - cell / 2 < canvas.width &&
        cy(y) + cell / 2 > 0 &&
        cy(y) - cell / 2 < canvas.height,
    );
    if (onScreen) {
      ctx.fillStyle = "rgba(105,240,174,0.28)";
      for (const [x, y] of cells)
        ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
      if (cell >= 14)
        text(
          ctx,
          "Выход",
          sx,
          oy + top * cell - cell * 0.2,
          cell * 0.28,
          "#69f0ae",
        );
    } else {
      const m = 20;
      const px = Math.min(canvas.width - m, Math.max(m, sx));
      const py = Math.min(canvas.height - m, Math.max(m, sy));
      const ang = Math.atan2(sy - py, sx - px);
      ctx.strokeStyle = "#69f0ae";
      ctx.fillStyle = "#69f0ae";
      ctx.lineWidth = 2;
      ctx.beginPath();
      ctx.arc(px, py, 5, 0, Math.PI * 2);
      ctx.stroke();
      ctx.beginPath();
      ctx.moveTo(px + 7 * Math.cos(ang), py + 7 * Math.sin(ang));
      ctx.lineTo(px + 15 * Math.cos(ang - 0.5), py + 15 * Math.sin(ang - 0.5));
      ctx.lineTo(px + 15 * Math.cos(ang + 0.5), py + 15 * Math.sin(ang + 0.5));
      ctx.closePath();
      ctx.fill();
      text(ctx, "Выход", px, py - 14, 11, "#69f0ae");
    }
  }

  // Remembered knowledge, dimmer than what the state shows this turn:
  // trap sites and items that are gone from where they were seen. A site
  // is a place a trap is known from; its firings are drawn at full
  // strength below, so a cell that fired keeps its marker.
  if (opts.memory) {
    const asOf = opts.turn ?? Number.POSITIVE_INFINITY;
    const seenNow = new Set<string>();
    for (const t of (s.traps ?? []) as { position?: number[]; type?: string }[])
      if (t.position && STATIONARY.has(t.type ?? ""))
        seenNow.add(`${t.position[0]},${t.position[1]}:${t.type}`);
    const firedCells = new Set<string>();
    for (const f of opts.memory.firings)
      if (f.turn <= asOf) firedCells.add(`${f.at[0]},${f.at[1]}`);
    ctx.save();
    ctx.globalAlpha = 0.45;
    for (const [key, site] of opts.memory.traps) {
      if (site.firstSeen > asOf) continue;
      if (firedCells.has(key)) continue;
      const [x, y] = key.split(",").map(Number);
      if (seenNow.has(`${x},${y}:${site.type}`)) continue;
      ctx.fillStyle = EVENT_COLORS[site.type] ?? "#ff5252";
      ctx.strokeStyle = ctx.fillStyle;
      ctx.lineWidth = Math.max(2, cell * 0.08);
      ctx.beginPath();
      if (site.type === "ball") {
        ctx.arc(cx(x), cy(y), cell * 0.2, 0, Math.PI * 2);
        ctx.fill();
        ctx.strokeStyle = "#0b0b10";
        ctx.lineWidth = Math.max(1, cell * 0.05);
        ctx.stroke();
      } else {
        ctx.arc(cx(x), cy(y), cell * 0.3, 0, Math.PI * 2);
        ctx.stroke();
      }
    }
    for (const [key, it] of opts.memory.items) {
      if (it.firstSeen > asOf) continue;
      const sep = key.lastIndexOf(":");
      const [x, y] = key.slice(0, sep).split(",").map(Number);
      const type = key.slice(sep + 1);
      if (itemsNow(s, type).has(`${x},${y}`)) continue;
      const col = ITEM_COLORS[type] ?? "#fff";
      ctx.fillStyle = col;
      ctx.strokeStyle = col;
      ctx.lineWidth = Math.max(1, cell * 0.06);
      if (type === "coin") {
        ctx.beginPath();
        ctx.arc(cx(x), cy(y), cell * 0.14, 0, Math.PI * 2);
        ctx.fill();
      } else if (type === "cheese") {
        ctx.beginPath();
        ctx.arc(cx(x), cy(y), cell * 0.18, 0, Math.PI * 2);
        ctx.stroke();
      } else {
        const r = cell * 0.18;
        ctx.strokeRect(cx(x) - r, cy(y) - r, r * 2, r * 2);
      }
      const glyph = ITEM_GLYPHS[type];
      if (glyph && cell >= 18) text(ctx, glyph, cx(x), cy(y), cell * 0.24, col);
    }
    ctx.restore();

    // Each firing, whatever its type: a hatch is a ring with a cross, a
    // teleport a ring joined to its landing, a ball a strike dot. Its own
    // result turn draws it bright; later turns dim it but keep it. A
    // dashed marker is an inference: the model's before-move deduction
    // (the journal did not name the trap) or a teleport that threw an
    // enemy (world.ts thrownFrom).
    for (const f of opts.memory.firings) {
      if (f.turn > asOf) continue;
      const [x, y] = f.at;
      const colour = EVENT_COLORS[f.type] ?? "#ff5252";
      ctx.save();
      ctx.globalAlpha = f.turn === asOf ? 1 : 0.55;
      ctx.fillStyle = colour;
      ctx.strokeStyle = colour;
      ctx.lineWidth = Math.max(2, cell * 0.09);
      if (f.inferred)
        ctx.setLineDash([Math.max(2, cell * 0.14), Math.max(2, cell * 0.1)]);
      if (f.type === "ball") {
        ctx.beginPath();
        ctx.arc(cx(x), cy(y), cell * 0.22, 0, Math.PI * 2);
        ctx.fill();
      } else {
        ctx.beginPath();
        ctx.arc(cx(x), cy(y), cell * 0.42, 0, Math.PI * 2);
        ctx.stroke();
        if (f.type === "teleport" && f.to) {
          ctx.beginPath();
          ctx.moveTo(cx(x), cy(y));
          ctx.lineTo(cx(f.to[0]), cy(f.to[1]));
          ctx.stroke();
          const r = cell * 0.16;
          ctx.beginPath();
          ctx.rect(cx(f.to[0]) - r, cy(f.to[1]) - r, r * 2, r * 2);
          ctx.stroke();
        } else {
          const r = cell * 0.2;
          ctx.beginPath();
          ctx.moveTo(cx(x) - r, cy(y));
          ctx.lineTo(cx(x) + r, cy(y));
          ctx.moveTo(cx(x), cy(y) - r);
          ctx.lineTo(cx(x), cy(y) + r);
          ctx.stroke();
        }
      }
      ctx.restore();
    }

    // Where our mice killed an enemy: a red X on a dark disc, at full
    // strength — the squad's wins belong on the map. The mark carries the
    // killer's number, so a scrubbed recording shows who struck. A kill
    // claim is an inference (world.ts), the drawn symbol stays modest.
    {
      for (const [key, kill] of opts.memory.kills) {
        if (kill.turn > asOf) continue;
        const [x, y] = key.split(",").map(Number);
        const r = cell * 0.3;
        ctx.fillStyle = "#2a1214";
        ctx.beginPath();
        ctx.arc(cx(x), cy(y), r, 0, Math.PI * 2);
        ctx.fill();
        ctx.strokeStyle = "#ff5252";
        ctx.lineWidth = Math.max(2, cell * 0.08);
        const xr = r * 0.62;
        ctx.beginPath();
        ctx.moveTo(cx(x) - xr, cy(y) - xr);
        ctx.lineTo(cx(x) + xr, cy(y) + xr);
        ctx.moveTo(cx(x) + xr, cy(y) - xr);
        ctx.lineTo(cx(x) - xr, cy(y) + xr);
        ctx.stroke();
        if (cell >= 16)
          text(
            ctx,
            `k${opts.memory.mouseNo(kill.by)}`,
            cx(x),
            cy(y) + r + cell * 0.28,
            cell * 0.24,
            "#ff8a80",
          );
      }
    }

    // Enemy ghosts at full strength, outside the dim block: meeting one
    // and losing it is exactly when the squad needs to know where it was.
    // Tracks are the memory's own identity (the server re-identifies an
    // enemy on every return to view), so the currently visible check maps
    // state ids through the aliases. A scrubbed recording shows each
    // ghost at its latest position, not the one known by that turn.
    const here = new Set(
      (s.enemy ?? [])
        .map((e) => opts.memory!.aliasOf(e.id ?? "") ?? e.id ?? "")
        .filter(Boolean),
    );
    for (const [id, sight] of opts.memory.enemies) {
      if (sight.lastSeen > asOf || here.has(id)) continue;
      // A track the memory killed off needs no ghost: the kill mark above
      // already says where it ended.
      if (opts.memory!.kills.has(`${sight.pos[0]},${sight.pos[1]}`)) continue;
      const [x, y] = sight.pos;
      ctx.fillStyle = "rgba(239, 83, 80, 0.15)";
      ctx.beginPath();
      ctx.arc(cx(x), cy(y), cell * 0.32, 0, Math.PI * 2);
      ctx.fill();
      ctx.strokeStyle = "#ef5350";
      ctx.setLineDash([4, 3]);
      ctx.lineWidth = Math.max(2, cell * 0.12);
      ctx.beginPath();
      ctx.arc(cx(x), cy(y), cell * 0.32, 0, Math.PI * 2);
      ctx.stroke();
      ctx.setLineDash([]);
      if (cell >= 8)
        text(
          ctx,
          `t-${(opts.turn ?? 0) - sight.lastSeen}`,
          cx(x),
          cy(y) + cell * 0.52,
          cell * 0.26,
          "#ef5350",
        );
    }
  }

  // A fallen mouse has a tail and a crossed eye. The frame around it
  // distinguishes an open hatch from a ball even without colour.
  for (const d of opts.deaths ?? []) {
    const current = d.frame === opts.turn;
    const radius = Math.min(23, Math.max(current ? 5 : 3, cell * 0.55));
    const x = cx(d.pos[0]),
      y = cy(d.pos[1]);
    const colour =
      d.cause === "hatch"
        ? "#ff7896"
        : d.cause === "ball"
          ? "#ffb169"
          : "#b9a7ab";
    ctx.save();
    ctx.translate(x, y);
    ctx.scale(radius, radius);
    ctx.globalAlpha = current ? 1 : 0.8;
    ctx.fillStyle = "#241921";
    ctx.strokeStyle = colour;
    ctx.lineWidth = current ? 0.19 : 0.14;
    ctx.beginPath();
    if (d.cause === "ball") ctx.arc(0, 0, 1, 0, Math.PI * 2);
    else if (d.cause === "hatch") ctx.rect(-0.87, -0.87, 1.74, 1.74);
    else {
      ctx.moveTo(0, -1);
      ctx.lineTo(1, 0);
      ctx.lineTo(0, 1);
      ctx.lineTo(-1, 0);
      ctx.closePath();
    }
    ctx.fill();
    ctx.stroke();
    ctx.fillStyle = colour;
    ctx.beginPath();
    ctx.ellipse(-0.07, 0.1, 0.56, 0.31, -0.2, 0, Math.PI * 2);
    ctx.fill();
    ctx.beginPath();
    ctx.arc(0.28, -0.16, 0.19, 0, Math.PI * 2);
    ctx.fill();
    ctx.beginPath();
    ctx.moveTo(-0.52, 0.15);
    ctx.quadraticCurveTo(-0.85, 0.21, -0.73, -0.22);
    ctx.stroke();
    ctx.strokeStyle = "#281b21";
    ctx.lineWidth = 0.1;
    ctx.beginPath();
    ctx.moveTo(0.23, -0.03);
    ctx.lineTo(0.43, 0.17);
    ctx.moveTo(0.43, -0.03);
    ctx.lineTo(0.23, 0.17);
    ctx.stroke();
    ctx.restore();
    if (current && cell >= 12)
      text(
        ctx,
        "№" + (opts.memory?.mouseNo(d.id) ?? label(d.id)),
        x,
        y - radius - 4,
        Math.min(14, Math.max(10, cell * 0.3)),
        colour,
      );
  }
  if (!opts.still) drawMovers(canvas, raw, opts, noGlides(), 1);

  // The planner's marks, last so they sit over everything. They anchor to
  // the state's transform, so a view without bounds draws none; a `to`
  // makes an arrow whatever the shape says, and unknown shapes fall back
  // to a ring so a shape the viewer does not know never hides a mark.
  const isCell = (v: number[] | undefined): v is number[] =>
    !!v && Number.isFinite(v[0]) && Number.isFinite(v[1]);
  for (const m of opts.marks ?? []) {
    if (!isCell(m.position)) continue;
    const [x, y] = m.position;
    const col = markColour(m);
    ctx.strokeStyle = col;
    ctx.fillStyle = col;
    ctx.lineWidth = Math.max(2, cell * 0.07);
    if (isCell(m.to) && (m.to[0] !== x || m.to[1] !== y)) {
      const x2 = cx(m.to[0]);
      const y2 = cy(m.to[1]);
      const ang = Math.atan2(y2 - cy(y), x2 - cx(x));
      const head = Math.max(6, cell * 0.25);
      ctx.beginPath();
      ctx.moveTo(cx(x), cy(y));
      ctx.lineTo(x2, y2);
      ctx.stroke();
      ctx.beginPath();
      ctx.moveTo(x2, y2);
      ctx.lineTo(
        x2 - head * Math.cos(ang - 0.45),
        y2 - head * Math.sin(ang - 0.45),
      );
      ctx.lineTo(
        x2 - head * Math.cos(ang + 0.45),
        y2 - head * Math.sin(ang + 0.45),
      );
      ctx.closePath();
      ctx.fill();
    } else if (m.shape === "flag") {
      const px = cx(x),
        py = cy(y);
      const h = Math.max(
        12 * (canvas.width / (canvas.clientWidth || canvas.width)),
        Math.min(cell, 32),
      );
      ctx.beginPath();
      ctx.moveTo(px, py);
      ctx.lineTo(px, py - h);
      ctx.lineTo(px + h * 0.72, py - h * 0.76);
      ctx.lineTo(px, py - h * 0.48);
      ctx.fill();
      ctx.stroke();
      if (m.label) {
        const font =
          Math.max(10, Math.min(16, cell * 0.3)) *
          (canvas.width / (canvas.clientWidth || canvas.width));
        text(ctx, m.label, px, py - h - font * 0.65, font, col);
      }
    } else if (m.shape === "dot") {
      ctx.beginPath();
      ctx.arc(cx(x), cy(y), cell * 0.3, 0, Math.PI * 2);
      ctx.fill();
    } else if (m.shape === "square") {
      const r = cell * 0.36;
      ctx.strokeRect(cx(x) - r, cy(y) - r, r * 2, r * 2);
    } else {
      ctx.beginPath();
      ctx.arc(cx(x), cy(y), cell * 0.45, 0, Math.PI * 2);
      ctx.stroke();
    }
    if (m.label && m.shape !== "flag" && cell >= 14)
      text(ctx, m.label, cx(x), cy(y) - cell * 0.6, cell * 0.26, col);
  }
  if (opts.attacks) drawAttacks(ctx, opts.attacks, cell, cx, cy);
  if (opts.goals)
    drawGoals(
      ctx,
      opts.goals,
      cell,
      cx,
      cy,
      (id) => opts.memory?.mouseNo(id) ?? label(id),
    );
}

// The HUD floats on the map's top-left corner: the planner's key and value
// lines, visible every turn. It draws over whatever the state shows, so it
// keeps a dark backing.
export function drawHud(canvas: HTMLCanvasElement, hud: HudLine[]): void {
  if (hud.length === 0) return;
  const ctx = canvas.getContext("2d")!;
  const size = 13;
  ctx.font = `${size}px system-ui, sans-serif`;
  const lines = hud.map((h) =>
    h.key ? `${h.key}: ${h.value ?? ""}` : String(h.value ?? ""),
  );
  const w =
    Math.min(
      canvas.width - 12,
      Math.max(...lines.map((l) => ctx.measureText(l).width)),
    ) + 16;
  const h = lines.length * (size + 6) + 10;
  ctx.fillStyle = "rgba(10,10,14,0.75)";
  ctx.fillRect(6, 6, w, h);
  ctx.textAlign = "left";
  ctx.textBaseline = "middle";
  ctx.fillStyle = "#e8e8ee";
  lines.forEach((l, i) =>
    ctx.fillText(l, 14, 6 + 8 + i * (size + 6) + size / 2),
  );
}
