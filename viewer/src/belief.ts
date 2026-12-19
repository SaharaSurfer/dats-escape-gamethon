// The predicted map: the bot's belief that an unseen cell is floor
// (debug field `belief`, contracts/belief.go). Each turn carries only the
// cells whose level changed, so this keeps every cell's levels by frame
// and a scrubbed recording shows the belief as of the drawn frame.
import type { Belief } from "./contracts.gen";
import { Flat, FLAT_BELOW, over, parse } from "./flat";
import { drawTile, stoneRgb, type Tiles } from "./terrain";

function beliefOf(debug: unknown): Belief | undefined {
  const b = (debug as { belief?: unknown } | null)?.belief as
    Partial<Belief> | undefined;
  if (!b || !Array.isArray(b.d) || !Number.isSafeInteger(b.q) || !b.q)
    return undefined;
  return b as Belief;
}

export class BeliefHistory {
  // Keyed x * 65536 + y: the frames (ascending) a level arrived on, and p.
  cells = new Map<number, { at: number[]; p: number[] }>();

  // Records the belief in a turn's debug output, shown from frame on.
  take(debug: unknown, frame: number): void {
    const b = beliefOf(debug);
    if (!b) return;
    for (let i = 0; i + 2 < b.d.length; i += 3) {
      const key = b.d[i] * 65536 + b.d[i + 1];
      let c = this.cells.get(key);
      if (!c) this.cells.set(key, (c = { at: [], p: [] }));
      if (c.at.at(-1) === frame) c.p[c.p.length - 1] = b.d[i + 2] / b.q;
      else {
        c.at.push(frame);
        c.p.push(b.d[i + 2] / b.q);
      }
    }
  }

  // p of cell (x,y) as of frame, undefined before the bot scored it.
  at(x: number, y: number, frame: number): number | undefined {
    const c = this.cells.get(x * 65536 + y);
    return c && pAt(c, frame);
  }
}

function pAt(c: { at: number[]; p: number[] }, frame: number) {
  let lo = 0,
    hi = c.at.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (c.at[mid] <= frame) lo = mid + 1;
    else hi = mid;
  }
  return lo ? c.p[lo - 1] : undefined;
}

// What the forecast takes an unseen cell for: a wall, a floor, or neither
// while it is a coin toss.
export function guess(p: number | undefined): "wall" | "floor" | undefined {
  if (p === undefined) return undefined;
  return p < 0.35 ? "wall" : p > 0.65 ? "floor" : undefined;
}

// The forecast's light: a cool violet no seen stone has, and over it the
// glint of an enchantment, so a forecast cell reads as a mirage of the
// stone it predicts.
const MIRAGE = "rgba(100,96,210,0.32)";
const MIST = "#1d2038";
// The forecast's stone and mist are thinned to this alpha.
const THIN = 0.8;
const mirage = parse(MIRAGE);
const mist = over(parse(MIST).rgb, THIN, 0, 0);
// The forecast as flat pixels (flat.ts), reused from frame to frame.
const flat = new Flat();

// The glint's tile: broad soft bands of light along one diagonal, gently
// bent, fading smoothly into the stone on either side, violet throughout:
// faint enough that the stone under it always shows which it is. Every wave has a whole number of periods
// across the tile, so it repeats without a seam. Made once; drawGlint
// scales it to the cells.
const TILE = 128;
let glint: CanvasPattern | undefined;
function glintTile(ctx: CanvasRenderingContext2D): CanvasPattern {
  if (glint) return glint;
  const tile = new OffscreenCanvas(TILE, TILE);
  const g = tile.getContext("2d")!;
  const image = g.createImageData(TILE, TILE);
  const turn = 2 * Math.PI;
  for (let y = 0; y < TILE; y++)
    for (let x = 0; x < TILE; x++) {
      const u = x / TILE,
        v = y / TILE;
      const bend = 0.12 * Math.sin(turn * (u - v));
      const light = (0.5 + 0.5 * Math.sin(turn * (u + v + bend))) ** 1.6;
      const i = (y * TILE + x) * 4;
      image.data[i] = 130 + 40 * light;
      image.data[i + 1] = 100 + 40 * light;
      image.data[i + 2] = 240;
      image.data[i + 3] = 255 * light * 0.2;
    }
  g.putImageData(image, 0, 0);
  return (glint = ctx.createPattern(tile, "repeat")!);
}

// Paints the belief as of frame on the cells of the canvas that are not
// `hidden` (seen, or off the map): a likely wall or passage as that stone
// (terrain.ts), unlit, thinned and washed in the mirage's violet; a coin toss as plain mist.
// The glint itself moves, so drawGlint paints it. Below FLAT_BELOW the
// cells go to a flat layer, which shows no glint: too small to see.
// `t.kindAt` answers with the forecast where nothing is seen, so the
// forecast's walls join the seen ones and throw their shadows.
export function drawBelief(
  ctx: CanvasRenderingContext2D,
  h: BeliefHistory,
  frame: number,
  t: Tiles,
  hidden: (x: number, y: number) => boolean,
): void {
  const { cell, ox, oy } = t;
  const x0 = Math.floor(-ox / cell),
    x1 = Math.floor((ctx.canvas.width - ox) / cell);
  const y0 = Math.floor(-oy / cell),
    y1 = Math.floor((ctx.canvas.height - oy) / cell);
  const flatten = cell < FLAT_BELOW;
  flat.reset();
  ctx.save();
  ctx.globalAlpha = THIN;
  const drawn: [number, number][] = [];
  for (const [key, c] of h.cells) {
    const x = Math.floor(key / 65536),
      y = key % 65536;
    if (x < x0 || x > x1 || y < y0 || y > y1 || hidden(x, y)) continue;
    const p = pAt(c, frame);
    if (p === undefined) continue;
    const kind = guess(p);
    if (flatten)
      flat.set(
        x,
        y,
        kind
          ? over(mirage.rgb, mirage.alpha, stoneRgb(kind, false, x, y), THIN)
          : mist,
      );
    else if (kind) {
      drawTile(ctx, t, x, y, kind, false);
      drawn.push([x, y]);
    } else {
      ctx.fillStyle = MIST;
      ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
    }
  }
  ctx.globalAlpha = 1;
  flat.paint(ctx, t);
  ctx.fillStyle = MIRAGE;
  for (const [x, y] of drawn)
    ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
  // Where the glint goes, for drawGlint to sweep over on every frame.
  if (drawn.length) {
    const cells = new Path2D();
    for (const [x, y] of drawn) cells.rect(x * cell, y * cell, cell, cell);
    glinting = { cell, ox, oy, cells };
  } else glinting = undefined;
  ctx.restore();
}

// The cells the last drawBelief found to glint, in the map's own pixels.
let glinting:
  { cell: number; ox: number; oy: number; cells: Path2D } | undefined;

// The glint's two layers, each the tile laid `span` cells wide and
// drifting `speed` cells a second along `dir`: a near one, and a wider,
// slower one mirrored to cross it, so where the bands meet the light
// swells and ebbs as they flow past each other.
const LAYERS = [
  { span: 4, flip: 1, dir: [1, 1], speed: 0.35, alpha: 1 },
  { span: 6.5, flip: -1, dir: [-1, 1], speed: 0.2, alpha: 0.6 },
];

// Sweeps the glint over the forecast cells of the last drawBelief, where
// `seconds` has carried it. It is laid in the map's own coordinates, so
// it runs on from cell to cell and keeps its place under a pan. Whether
// there was anything to glint.
export function drawGlint(
  ctx: CanvasRenderingContext2D,
  seconds: number,
): boolean {
  if (!glinting) return false;
  const { cell, ox, oy, cells } = glinting;
  const pattern = glintTile(ctx);
  ctx.save();
  ctx.translate(ox, oy);
  // Light adds to what it falls on.
  ctx.globalCompositeOperation = "screen";
  ctx.fillStyle = pattern;
  for (const { span, flip, dir, speed, alpha } of LAYERS) {
    const scale = (cell * span) / TILE;
    const d = seconds * speed * cell;
    pattern.setTransform(
      new DOMMatrix()
        .translate(d * dir[0], d * dir[1])
        .scale(flip * scale, scale),
    );
    ctx.globalAlpha = alpha;
    ctx.fill(cells);
  }
  ctx.restore();
  return true;
}
