// Drawing one DatsEscape game state: the squad's merged vision, not a map.
// Cells and walls arrive as seen [x,y] pairs; everything unseen stays dark
// and is never a wall. Marks come from the planner's debug output and draw
// over the map without knowing the game (docs/ZONES.md, Planner); its HUD
// lines go to the side panel's plan tab (panel.ts).
import { drawAttacks, type Attack } from "./attacks";
import { drawBelief, drawGlint, guess, type BeliefHistory } from "./belief";
import {
  mapCentre,
  RIM_PAST_OUTER,
  ringRadii,
  WALL_PAST_OUTER,
} from "./map-geometry";
import { noBackdrop, paintBackdrop } from "./backdrop";
import { exitCells } from "./exit";
import { Flat, FLAT_BELOW, over, parse } from "./flat";
import type { Death } from "./deaths";
import type { components } from "./game.gen";
import type { HiddenTraps, Turn } from "./contracts.gen";
import { along, carried, noGlides, type Glides } from "./glide";
import { drawGoals, type MouseGoal } from "./goals";
import { drawMovement, trailColour } from "./movement";
import { SAFE_COLORS } from "./safe";
import { drawLanes, type Lanes } from "./lanes";
import type { Mark } from "./debug";
import {
  drawBall,
  drawHatch,
  drawTomb,
  TOMB_COLOR,
  drawThrow,
  drawVortex,
  drawItem,
  drawBeacon,
  drawMouse,
  ENEMY_FUR,
  OUR_FUR,
  SPRITE_FROM,
  type Fur,
  type Gear,
  type Pose,
} from "./sprites";
import { drawTile, stoneRgb, type Kind } from "./terrain";
import { FACING, STATIONARY, type Memory } from "./world";

export interface DrawOpts {
  goals?: MouseGoal[];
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
  // The safe-cell layer, "x,y" to class (safe.ts), when shown.
  safe?: Map<string, number>;
  // A simulated round's hidden traps, when shown.
  hidden?: HiddenTraps;
  // The ball-lane layer (lanes.ts), when shown.
  lanes?: Lanes;
  // The viewport: its zoom, centred on a cell (the bounds' middle when
  // unset). The canvas keeps its size; the scale inside it changes.
  view?: View;
  // Leave out the pointer at the map's edge to an exit out of view.
  noExitPointer?: boolean;
  // Leave out what moves between turns (our mice, enemies, balls):
  // drawMovers paints them, wherever on their way they are.
  still?: boolean;
}

// The map's transform: the zoom in ZOOM_PX pixels a cell, clamped so cells
// stay drawable, centred on the view's centre cell. A zoom means the same
// size in every round and on every turn: the seen map's extent, which
// differs between rounds and grows during one, sets the scale only of a
// view with no zoom, which fits the whole seen map. Both draw() and the
// wheel handler read the transform, so the zoom anchors on what the cursor
// points at.
export const ZOOM_PX = 8;
export interface View {
  zoom?: number;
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
  const fit = Math.min(canvas.width / b.w, canvas.height / b.h);
  const cell = Math.min(
    120,
    Math.max(0.01, view.zoom === undefined ? fit : view.zoom * ZOOM_PX),
  );
  const cx = view.center?.[0] ?? b.minX + b.w / 2;
  const cy = view.center?.[1] ?? b.minY + b.h / 2;
  return {
    cell,
    ox: canvas.width / 2 - cx * cell,
    oy: canvas.height / 2 - cy * cell,
  };
}

// The widest zoom, unless the whole arena needs a wider one to fit.
export const ZOOM_MIN = 0.1;
// The widest view's cell size: the frame the camera stays in.
export function frameCell(canvas: HTMLCanvasElement, arena: Box): number {
  return Math.min(transform(canvas, arena, {}).cell, ZOOM_MIN * ZOOM_PX);
}

// Keeps the camera inside its frame. With the arena's box known, the frame
// is the widest view, centred on the arena: the zoom never goes wider, and
// the viewport's edges never leave it, so that widest view cannot pan at
// all. Without the box (older recordings carry no size), the centre may
// wander half a viewport past the seen bounds, no further: it must never
// point at empty space, where nothing draws and zoom looks dead.
type Box = { minX: number; minY: number; w: number; h: number };
export function clampCenter(
  canvas: HTMLCanvasElement,
  b: Box,
  view: View,
  arena?: Box,
): void {
  if (arena) {
    const fit = frameCell(canvas, arena);
    if (view.zoom !== undefined && view.zoom * ZOOM_PX < fit)
      view.zoom = fit / ZOOM_PX;
    const { cell } = transform(canvas, b, view);
    const mid = [arena.minX + arena.w / 2, arena.minY + arena.h / 2];
    // How far the centre may sit from the arena's middle, per axis.
    const slack = [canvas.width, canvas.height].map((px) =>
      Math.max(0, px / fit / 2 - px / cell / 2),
    );
    const at = view.center ?? [b.minX + b.w / 2, b.minY + b.h / 2];
    view.center = [0, 1].map((i) =>
      Math.min(mid[i] + slack[i], Math.max(mid[i] - slack[i], at[i])),
    ) as [number, number];
    return;
  }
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

// A mouse's walked trail fades out over this many turns.
const TRAIL_TURNS = 5;

// The stone and the safe tint over it as flat pixels (flat.ts), below
// FLAT_BELOW, reused from frame to frame.
const ground = new Flat();
// The safe layer's tint is faint, so balls, loot and labels over it stay
// readable.
const SAFE_ALPHA = 0.25;
const SAFE_RGB: Record<number, number> = Object.fromEntries(
  Object.entries(SAFE_COLORS).map(([k, c]) => [k, parse(c).rgb]),
);

type Known = Map<string, { kind: Kind; firstSeen: number }>;
type Span = { x0: number; x1: number; y0: number; y1: number };

// The stone (terrain.ts) on the span of cells as of asOf: every known
// cell, but one first seen later than the drawn turn stays dark.
export function eachStone(
  known: Known,
  asOf: number,
  { x0, x1, y0, y1 }: Span,
  paint: (x: number, y: number, key: string, kind: Kind) => void,
): void {
  for (const [key, c] of known) {
    if (c.firstSeen > asOf) continue;
    const comma = key.indexOf(",");
    const x = +key.slice(0, comma),
      y = +key.slice(comma + 1);
    if (x >= x0 && x <= x1 && y >= y0 && y <= y1) paint(x, y, key, c.kind);
  }
}

// The safe-cell layer on the span as of asOf: the class of each cell to
// tint, and the stone under it. It tints known floor, under everything
// else. The model also classes cells not seen yet; in fog they would read
// as painted walls, so they wait until the squad sees floor there. Without
// a memory every classed cell is tinted, stone or none.
export function eachTint(
  safe: Map<string, number>,
  memory: Known | undefined,
  asOf: number,
  { x0, x1, y0, y1 }: Span,
  paint: (x: number, y: number, k: number, key: string, under?: Kind) => void,
): void {
  // A late round's layer holds tens of thousands of cells, so the cheap
  // rejections come first: no tint, then off the canvas, then not seen.
  for (const [key, k] of safe) {
    if (!SAFE_COLORS[k]) continue;
    const comma = key.indexOf(",");
    const x = +key.slice(0, comma);
    if (x < x0 || x > x1) continue;
    const y = +key.slice(comma + 1);
    if (y < y0 || y > y1) continue;
    const seen = memory?.get(key);
    if (memory && (!seen || seen.kind === "wall" || seen.firstSeen > asOf))
      continue;
    paint(x, y, k, key, seen?.kind);
  }
}

// Painters into flat pixels, the stone lit where `lit` has its cell: the
// stone itself, and a safe tint blended over its stone.
export const flatStone =
  (into: Flat, lit: Set<string>) =>
  (x: number, y: number, key: string, kind: Kind) =>
    into.set(x, y, over(stoneRgb(kind, lit.has(key), x, y), 1, 0, 0));
export const flatTint =
  (into: Flat, lit: Set<string>) =>
  (x: number, y: number, k: number, key: string, under?: Kind) =>
    into.set(
      x,
      y,
      over(SAFE_RGB[k], SAFE_ALPHA, stoneRgb(under!, lit.has(key), x, y), 1),
    );

const EVENT_COLORS: Record<string, string> = {
  hatch: "#ff5252",
  teleport: "#b388ff",
  ball: "#ff8a80",
};

// The colour of a count of coins or cheese under a ground item.
const COUNT_COLOR = "#ffd54f";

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
  return b && transform(canvas, b, opts.view ?? {});
}

// A mouse (sprites.ts), its centre at [px,py] in pixels, facing along
// [fx,fy] and holding itself as `pose` says, with health over it; zoomed
// out, a beacon in `colour` instead.
function drawUnit(
  ctx: CanvasRenderingContext2D,
  cell: number,
  px: number,
  py: number,
  heading: number[],
  hp: number | undefined,
  fur: Fur,
  colour: string,
  gear: Gear | undefined,
  pose: Pose,
): void {
  if (cell < SPRITE_FROM) return drawBeacon(ctx, px, py, colour, hp);
  drawMouse(ctx, cell, px, py, heading, fur, gear, pose);
  if (hp !== undefined) {
    const frac = Math.max(0, Math.min(1, hp / 100));
    const w = cell * 0.8,
      h = Math.max(2, cell * 0.09);
    const x = px - w / 2,
      y = py - cell * 0.58;
    ctx.fillStyle = "#0b0b10";
    ctx.fillRect(x - 1, y - 1, w + 2, h + 2);
    ctx.fillStyle =
      frac > 0.5 ? "#66d17a" : frac > 0.25 ? "#e2b344" : "#d16060";
    ctx.fillRect(x, y, w * frac, h);
  }
}

// The teleports the squad knows by the drawn turn, one per cell, each with
// its strength: full on the turn it throws, dimmer after, fainter where
// only its site is known. One is inferred while every firing there is.
function vortices(
  opts: DrawOpts,
): { at: number[]; alpha: number; inferred: boolean }[] {
  if (!opts.memory) return [];
  const asOf = opts.turn ?? Number.POSITIVE_INFINITY;
  const out = new Map<
    string,
    { at: number[]; alpha: number; inferred: boolean }
  >();
  for (const f of opts.memory.firings) {
    if (f.turn > asOf || f.type !== "teleport") continue;
    const key = `${f.at[0]},${f.at[1]}`;
    const alpha = f.turn === asOf ? 1 : 0.55;
    const old = out.get(key);
    out.set(key, {
      at: f.at,
      alpha: Math.max(alpha, old?.alpha ?? 0),
      inferred: !!f.inferred && (old?.inferred ?? true),
    });
  }
  for (const [key, site] of opts.memory.traps)
    if (site.type === "teleport" && site.firstSeen <= asOf && !out.has(key))
      out.set(key, {
        at: key.split(",").map(Number),
        alpha: 0.45,
        inferred: false,
      });
  return [...out.values()];
}

// A vortex turns at this many radians a second.
const SPIN = 1.6;
// A running mouse's strides to a cell.
const STRIDES = 1.5;
// The cell size, in pixels, from which a standing mouse shows it is alive.
const ALIVE_FROM = 16;
// Nothing fidgets for those who ask for reduced motion.
const calm =
  typeof matchMedia === "function" &&
  matchMedia("(prefers-reduced-motion: reduce)").matches;

// What moves between turns, over a drawing made with opts.still: the
// forecast's glint, the teleports' vortices, visible balls, our mice and the enemies in view,
// each mover the share `progress` (0 to 1) of the way along its glide to
// where the state has it. One without a glide stands where the state has
// it. Returns whether something on the canvas moves by itself (the glint,
// a vortex close enough to show its arms, or a mouse close enough to show
// its breathing), so the caller keeps painting frames.
export function drawMovers(
  canvas: HTMLCanvasElement,
  raw: unknown,
  opts: DrawOpts,
  glides: Glides,
  progress: number,
): boolean {
  const s = raw as State;
  const placed = place(canvas, s, opts);
  if (!placed) return false;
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
  const seconds = performance.now() / 1000;
  // The forecast's glint lies under every mover.
  let turning = !!opts.belief && drawGlint(ctx, seconds);
  const spin = seconds * SPIN;
  for (const { at, alpha, inferred } of vortices(opts)) {
    const px = ox + (at[0] + 0.5) * cell,
      py = oy + (at[1] + 0.5) * cell;
    if (px < -cell || py < -cell) continue;
    if (px > canvas.width + cell || py > canvas.height + cell) continue;
    ctx.globalAlpha = alpha;
    if (drawVortex(ctx, cell, px, py, spin, inferred)) turning = true;
  }
  ctx.globalAlpha = 1;
  // How far along its way a boulder is, in cells.
  const rolled = (px: number, py: number, [fx, fy]: number[]) =>
    ((px - ox) * fx + (py - oy) * fy) / cell;
  // A ball the planner places where the squad sees none is drawn in the
  // dark; one in sight is drawn once, as itself.
  // Zoomed out to beacons, balls are left out: the lanes (lanes.ts) show
  // where they roll.
  const balls = cell >= SPRITE_FROM;
  const inSight = new Set((s.traps ?? []).map((t) => String(t.position)));
  if (balls)
    (opts.lanes?.at ?? []).forEach((p, i) => {
      if (inSight.has(String(p))) return;
      const { px, py, heading } = spot(glides.rings[i], p, undefined);
      drawBall(
        ctx,
        cell,
        px,
        py,
        heading,
        rolled(px, py, heading),
        true,
        false,
      );
    });
  if (balls)
    (s.traps ?? []).forEach((t, i) => {
      if (!t.position) return;
      const { px, py } = spot(glides.traps[i], t.position, t.facing);
      const facing = FACING[t.facing ?? ""] ?? [0, 0];
      drawBall(
        ctx,
        cell,
        px,
        py,
        facing,
        rolled(px, py, facing),
        t.active !== false,
      );
    });
  // A mouse runs its way: it turns through the corners, and its legs,
  // spine and tail work to the ground it covers. Standing, it breathes and
  // sniffs, which goes on between turns while it is close enough to show.
  const unit = (
    u: { id?: string; position?: number[]; facing?: string; hp?: number },
    fur: Fur,
    colour: string,
    gear: Gear | undefined,
  ) => {
    if (!u.position) return;
    const path = glides.units.get(u.id ?? "");
    const run = path && progress < 1 ? carried(path, progress) : undefined;
    const at = run?.at ?? u.position;
    const px = ox + (at[0] + 0.5) * cell,
      py = oy + (at[1] + 0.5) * cell;
    const seed = [...(u.id ?? "")].reduce((n, ch) => n + ch.charCodeAt(0), 0);
    drawUnit(
      ctx,
      cell,
      px,
      py,
      run?.heading ?? FACING[u.facing ?? ""] ?? [0, 0],
      u.hp,
      fur,
      colour,
      gear,
      {
        stride: (at[0] + at[1]) * STRIDES * Math.PI * 2,
        pace: run ? 1 : 0,
        bend: run?.bend ?? 0,
        time: calm ? 0 : seconds,
        seed,
      },
    );
    if (
      !calm &&
      cell >= ALIVE_FROM &&
      px > -cell &&
      py > -cell &&
      px < canvas.width + cell &&
      py < canvas.height + cell
    )
      turning = true;
  };
  // A beacon wears the mouse's colour on the squad panel.
  for (const m of s.mice ?? [])
    unit(
      m,
      OUR_FUR,
      trailColour(opts.memory?.mouseNo(m.id) ?? label(m.id)),
      m.equipment,
    );
  for (const e of s.enemy ?? [])
    unit(e, ENEMY_FUR, ENEMY_FUR.main, e.equipment);
  return turning;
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

  // The forest outside the arena and the fog inside it. The disc ends at
  // the map's rim.
  if (!rings) noBackdrop();
  else {
    const [mx, my] = mapCentre(s);
    paintBackdrop(
      ctx,
      canvas,
      cx(mx),
      cy(my),
      (rings.outer + RIM_PAST_OUTER) * cell,
      ox,
      oy,
      cell,
    );
  }

  // The stone (terrain.ts): everything the squad has ever seen, lit where
  // it sees it this turn, as of the drawn turn (eachStone). Without a memory
  // the state's own cells are all there is. Where nothing is seen the
  // forecast, when shown, stands in for the stone's neighbours.
  const asOf = opts.turn ?? Number.POSITIVE_INFINITY;
  let known: Map<string, { kind: Kind; firstSeen: number }>;
  if (opts.memory) known = opts.memory.cells;
  else {
    known = new Map();
    for (const [x, y] of s.cells ?? [])
      known.set(`${x},${y}`, { kind: "floor", firstSeen: 0 });
    for (const [x, y] of s.walls ?? [])
      known.set(`${x},${y}`, { kind: "wall", firstSeen: 0 });
  }
  const lit = new Set<string>();
  for (const [x, y] of s.cells ?? []) lit.add(`${x},${y}`);
  for (const [x, y] of s.walls ?? []) lit.add(`${x},${y}`);
  const seen = (x: number, y: number) => {
    const c = known.get(`${x},${y}`);
    return c && c.firstSeen <= asOf ? c.kind : undefined;
  };
  // The forecast guesses a band of cells past every wall the squad has
  // seen, the map's edge included. Outside the spawn rooms the map ends at
  // the outer corridor's wall, so the forecast ends there too; what lies
  // past it shows only once seen.
  const reach = rings && (rings.outer + WALL_PAST_OUTER) ** 2;
  const [mx, my] = mapCentre(s);
  const inMap = (x: number, y: number) =>
    !reach || (x - mx) ** 2 + (y - my) ** 2 <= reach;
  const tiles = {
    cell,
    ox,
    oy,
    kindAt: (x: number, y: number) =>
      seen(x, y) ??
      (inMap(x, y) ? guess(opts.belief?.at(x, y, asOf)) : undefined),
  };
  // Only the cells on the canvas are painted.
  const x0 = Math.floor(-ox / cell),
    x1 = Math.floor((canvas.width - ox) / cell);
  const y0 = Math.floor(-oy / cell),
    y1 = Math.floor((canvas.height - oy) / cell);

  // The forecast (belief.ts) lies under everything seen.
  if (opts.belief)
    drawBelief(
      ctx,
      opts.belief,
      asOf,
      tiles,
      (x, y) => !!seen(x, y) || !inMap(x, y),
    );

  const view = { x0, x1, y0, y1 };
  // Below FLAT_BELOW the stone goes to the ground's pixels.
  const flatten = cell < FLAT_BELOW;
  ground.reset();
  eachStone(
    known,
    asOf,
    view,
    flatten
      ? flatStone(ground, lit)
      : (x, y, key, kind) => drawTile(ctx, tiles, x, y, kind, lit.has(key)),
  );

  // On the ground's pixels a safe tint blends into its stone. Without a
  // memory it may fall where no stone is, so there it stays a rect, over
  // the ground.
  const blend = flatten && !!opts.memory;
  if (!blend) ground.paint(ctx, tiles);
  if (opts.safe?.size) {
    ctx.save();
    ctx.globalAlpha = SAFE_ALPHA;
    eachTint(
      opts.safe,
      opts.memory?.cells,
      asOf,
      view,
      blend
        ? flatTint(ground, lit)
        : (x, y, k) => {
            ctx.fillStyle = SAFE_COLORS[k];
            ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
          },
    );
    ctx.restore();
  }
  if (blend) ground.paint(ctx, tiles);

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
    );

  // A geometric guide, including on parts of the map still in fog.
  if (rings) {
    const [x, y] = mapCentre(s);
    ctx.save();
    ctx.lineWidth = 1.25;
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
      TRAIL_TURNS,
    );

  // Ground loot (sprites.ts), with a count under it when it has one: coins
  // and cheese carry an amount, and a bag shows its coins in the API, which
  // are what a detour pays for.
  const item = (p: number[] | undefined, type: string, count = 0) => {
    if (!p) return;
    drawItem(ctx, type, cell, cx(p[0]), cy(p[1]));
    if (count && cell >= 18)
      text(
        ctx,
        String(count),
        cx(p[0]),
        cy(p[1]) + cell * 0.38,
        cell * 0.26,
        COUNT_COLOR,
      );
  };
  for (const [x, y, n] of s.coins ?? []) item([x, y], "coin", n > 1 ? n : 0);
  for (const [x, y, n] of s.cheese ?? []) item([x, y], "cheese", n > 1 ? n : 0);
  for (const p of s.boots ?? []) item(p, "boots");
  for (const p of s.belts ?? []) item(p, "belts");
  for (const p of s.armors ?? []) item(p, "armors");
  for (const p of s.caps ?? []) item(p, "caps");
  for (const b of s.bags ?? []) item(b.position, "bag", b.coins);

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
      // Daylight from the way out: a glow around the exit, brighter tiles
      // inside it.
      const reach = (Math.max(right - left, bottom - top) / 2 + 3) * cell;
      const glow = ctx.createRadialGradient(sx, sy, 0, sx, sy, reach);
      glow.addColorStop(0, "rgba(105,240,174,0.3)");
      glow.addColorStop(1, "rgba(105,240,174,0)");
      ctx.fillStyle = glow;
      ctx.fillRect(sx - reach, sy - reach, reach * 2, reach * 2);
      ctx.fillStyle = "rgba(105,240,174,0.28)";
      ctx.strokeStyle = "rgba(105,240,174,0.5)";
      ctx.lineWidth = Math.max(1, cell * 0.05);
      const inset = cell * 0.1;
      for (const [x, y] of cells) {
        ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
        if (cell >= 10)
          ctx.strokeRect(
            ox + x * cell + inset,
            oy + y * cell + inset,
            cell - inset * 2,
            cell - inset * 2,
          );
      }
      if (cell >= 14)
        text(
          ctx,
          "Exit",
          sx,
          oy + top * cell - cell * 0.2,
          cell * 0.28,
          "#69f0ae",
        );
    } else if (!opts.noExitPointer) {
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
      text(ctx, "Exit", px, py - 14, 11, "#69f0ae");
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
      // A teleport is a vortex, which turns: drawMovers paints it.
      if (site.type === "teleport") continue;
      if (site.type === "ball") {
        ctx.fillStyle = EVENT_COLORS.ball;
        ctx.beginPath();
        ctx.arc(cx(x), cy(y), cell * 0.2, 0, Math.PI * 2);
        ctx.fill();
        ctx.strokeStyle = "#0b0b10";
        ctx.lineWidth = Math.max(1, cell * 0.05);
        ctx.stroke();
      } else drawHatch(ctx, cell, cx(x), cy(y), false);
    }
    for (const [key, it] of opts.memory.items) {
      if (it.firstSeen > asOf) continue;
      const sep = key.lastIndexOf(":");
      const [x, y] = key.slice(0, sep).split(",").map(Number);
      const type = key.slice(sep + 1);
      if (itemsNow(s, type).has(`${x},${y}`)) continue;
      drawItem(ctx, type, cell, cx(x), cy(y));
    }
    ctx.restore();

    // Each firing, whatever its type: a hatch is its open pit, a
    // teleport a vortex (sprites.ts) with sparks arcing to its landing, a
    // ball a strike dot. Its own result turn draws it bright; later turns
    // dim it but keep it. A dashed marker is an inference: the model's
    // before-move deduction (the journal did not name the trap) or a
    // teleport that threw an enemy (world.ts thrownFrom).
    for (const f of opts.memory.firings) {
      if (f.turn > asOf) continue;
      const [x, y] = f.at;
      ctx.save();
      ctx.globalAlpha = f.turn === asOf ? 1 : 0.55;
      if (f.type === "teleport") {
        // The vortex itself turns, so drawMovers paints it. Zoomed out,
        // only this turn's throw shows: the old ones would bury the map.
        if (f.to && (cell >= SPRITE_FROM || f.turn === asOf))
          drawThrow(ctx, cell, cx(x), cy(y), cx(f.to[0]), cy(f.to[1]));
        ctx.restore();
        continue;
      }
      if (f.type === "ball") {
        ctx.fillStyle = EVENT_COLORS.ball;
        ctx.beginPath();
        ctx.arc(cx(x), cy(y), cell * 0.22, 0, Math.PI * 2);
        ctx.fill();
      } else {
        // A pit stays solid: only the turn it dropped on is brighter.
        ctx.globalAlpha = f.turn === asOf ? 1 : 0.8;
        drawHatch(ctx, cell, cx(x), cy(y), true, f.inferred);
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

  // A fallen mouse is a gravestone (sprites.ts), the same whatever killed it: a hatch
  // mark on the cell or a ball lane beside it tells the cause.
  for (const d of opts.deaths ?? []) {
    const current = d.frame === opts.turn;
    // A share of the cell like every other thing on the map, small enough
    // to leave the curb of a hatch under it in view; far out, a speck.
    const radius = Math.max(3, cell * 0.38);
    const x = cx(d.pos[0]),
      y = cy(d.pos[1]);
    ctx.globalAlpha = current ? 1 : 0.8;
    drawTomb(ctx, x, y, radius);
    ctx.globalAlpha = 1;
    if (current && cell >= 12)
      text(
        ctx,
        "№" + (opts.memory?.mouseNo(d.id) ?? label(d.id)),
        x,
        y - radius - 4,
        Math.min(14, Math.max(10, cell * 0.3)),
        TOMB_COLOR,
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
