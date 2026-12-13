// The predicted map: the bot's belief that an unseen cell is floor
// (debug field `belief`, contracts/belief.go). Each turn carries only the
// cells whose level changed, so this keeps every cell's levels by frame
// and a scrubbed recording shows the belief as of the drawn frame.
import type { Belief } from "./contracts.gen";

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

// From the wall colour at p = 0 to the floor colour at p = 1 (draw.ts).
const WALL = [0x5a, 0x5a, 0x68];
const FLOOR = [0x2e, 0x2e, 0x3a];
export const beliefColour = (p: number) =>
  `rgb(${WALL.map((w, i) => Math.round(w + (FLOOR[i] - w) * p)).join(",")})`;

// Paints the belief as of frame at about 60% opacity, beneath observed
// terrain: a hatch marks a likely wall (p < 0.2), a dot a coin toss
// (0.35–0.65).
export function drawBelief(
  ctx: CanvasRenderingContext2D,
  h: BeliefHistory,
  frame: number,
  cell: number,
  ox: number,
  oy: number,
): void {
  // p takes a few levels only: one fill style per level.
  const byLevel = new Map<number, [number, number][]>();
  for (const [key, c] of h.cells) {
    const p = pAt(c, frame);
    if (p === undefined) continue;
    let list = byLevel.get(p);
    if (!list) byLevel.set(p, (list = []));
    list.push([Math.floor(key / 65536), key % 65536]);
  }
  ctx.save();
  ctx.globalAlpha = 0.6;
  for (const [p, list] of byLevel) {
    ctx.fillStyle = beliefColour(p);
    for (const [x, y] of list)
      ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
    if (p < 0.2) {
      ctx.strokeStyle = "#8a8a9a";
      ctx.lineWidth = cell * 0.08;
      ctx.beginPath();
      for (const [x, y] of list) {
        const px = ox + x * cell,
          py = oy + y * cell;
        ctx.moveTo(px, py + cell);
        ctx.lineTo(px + cell, py);
      }
      ctx.stroke();
    } else if (p >= 0.35 && p <= 0.65) {
      ctx.fillStyle = "#9a9aaa";
      for (const [x, y] of list)
        ctx.fillRect(
          ox + (x + 0.4) * cell,
          oy + (y + 0.4) * cell,
          cell * 0.2,
          cell * 0.2,
        );
    }
  }
  ctx.restore();
}
