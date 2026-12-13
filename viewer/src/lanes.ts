// The ball-lane layer: every ball line the model kept this round, and the
// cells each ball with a known schedule covers next turn
// (contracts.BallLanes). The list stands until a turn carries a full one;
// the next-turn cells belong to their own turn only.
import type { BallLane, Turn } from "./contracts.gen";
import type { Memory } from "./world";

export interface Lanes {
  lanes: BallLane[];
  next: number[][];
  // Where each ball with a known schedule is this turn, seen or not.
  at: number[][];
}

// Colours and legend labels.
export const LANE_COLOR = "#ff8a80";
export const NEXT_COLOR = "#ffab40";
export const LANE_LEGEND = [
  { color: LANE_COLOR, label: "Линия шара (число — период в ходах)" },
  { color: LANE_COLOR, label: "┤ конец виден: разворот или стена" },
  { color: LANE_COLOR, label: "○ конец не виден" },
  { color: NEXT_COLOR, label: "Шар пройдёт на следующем ходу" },
  { color: "#ffffff", label: "◌ шар по расчёту (виден или нет)" },
];

// The layer at frame `index`: the last full list up to it, and the
// frame's own next-turn cells. Empty before the first full list (a
// recording older than the layer).
export function lanesAt(turns: Turn[], index: number): Lanes {
  let start = index;
  while (start >= 0 && !turns[start]?.lanes?.full) start--;
  return {
    lanes: start < 0 ? [] : (turns[start].lanes?.lanes ?? []),
    next: turns[index]?.lanes?.next ?? [],
    at: turns[index]?.lanes?.at ?? [],
  };
}

// The cells from a to b, both included, along their shared row or column.
export function span(a: number[], b: number[]): [number, number][] {
  const dx = Math.sign(b[0] - a[0]),
    dy = Math.sign(b[1] - a[1]);
  const n = Math.max(Math.abs(b[0] - a[0]), Math.abs(b[1] - a[1]));
  const out: [number, number][] = [];
  for (let i = 0; i <= n; i++) out.push([a[0] + i * dx, a[1] + i * dy]);
  return out;
}

// drawLanes paints the layer: a band along each lane, a bar across a seen
// end and a ring on an unseen one, the period at the middle, and the
// next-turn cells. A ball rolled over every lane cell, so the band stays
// on floor; where the squad has not seen that floor by `asOf` it is drawn
// fainter, and a cell the memory holds as a wall is skipped.
export function drawLanes(
  ctx: CanvasRenderingContext2D,
  layer: Lanes,
  cell: number,
  ox: number,
  oy: number,
  memory: Memory | undefined,
  asOf: number,
): void {
  const cx = (x: number) => ox + (x + 0.5) * cell;
  const cy = (y: number) => oy + (y + 0.5) * cell;
  const seen = (x: number, y: number) => {
    const c = memory?.cells.get(`${x},${y}`);
    if (!memory) return "floor";
    if (!c || c.firstSeen > asOf) return "unseen";
    return c.kind === "wall" ? "wall" : "floor";
  };
  ctx.save();
  ctx.fillStyle = NEXT_COLOR;
  for (const [x1, y1, x2, y2] of layer.next) {
    for (const [x, y] of span([x1, y1], [x2, y2])) {
      const k = seen(x, y);
      if (k === "wall") continue;
      ctx.globalAlpha = k === "floor" ? 0.55 : 0.3;
      ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
    }
  }
  ctx.strokeStyle = ctx.fillStyle = LANE_COLOR;
  for (const lane of layer.lanes) {
    const [lx, ly] = lane.lo,
      [hx, hy] = lane.hi;
    const along = lane.vertical ? [0, 1] : [1, 0];
    const band = cell * 0.22;
    for (const [x, y] of span(lane.lo, lane.hi)) {
      const k = seen(x, y);
      if (k === "wall") continue;
      ctx.globalAlpha = k === "floor" ? 0.8 : 0.35;
      const w = along[0] ? cell : band,
        h = along[1] ? cell : band;
      ctx.fillRect(cx(x) - w / 2, cy(y) - h / 2, w, h);
    }
    ctx.globalAlpha = 0.95;
    ctx.lineWidth = Math.max(1.5, cell * 0.12);
    for (const [[x, y], out, end] of [
      [lane.lo, -1, lane.loSeen],
      [lane.hi, 1, lane.hiSeen],
    ] as const) {
      const ex = cx(x) + out * along[0] * cell * 0.45,
        ey = cy(y) + out * along[1] * cell * 0.45;
      ctx.beginPath();
      if (end) {
        // A bar across the lane at the cell's outer edge.
        ctx.moveTo(ex - along[1] * cell * 0.4, ey - along[0] * cell * 0.4);
        ctx.lineTo(ex + along[1] * cell * 0.4, ey + along[0] * cell * 0.4);
      } else {
        ctx.arc(cx(x), cy(y), cell * 0.25, 0, Math.PI * 2);
      }
      ctx.stroke();
    }
    if (lane.period && cell >= 12) {
      ctx.globalAlpha = 1;
      ctx.font = `bold ${Math.round(cell * 0.5)}px sans-serif`;
      ctx.textAlign = "center";
      ctx.textBaseline = "middle";
      ctx.fillStyle = "#ffffff";
      ctx.fillText(
        String(lane.period),
        cx((lx + hx) / 2) + along[1] * cell * 0.6,
        cy((ly + hy) / 2) + along[0] * cell * 0.6,
      );
      ctx.fillStyle = LANE_COLOR;
    }
  }
  // A dashed ring where the schedule puts each ball; a ball in sight is
  // drawn over it (draw.ts).
  ctx.globalAlpha = 1;
  ctx.setLineDash([Math.max(2, cell * 0.18), Math.max(2, cell * 0.12)]);
  for (const [x, y] of layer.at) {
    for (const [color, width] of [
      ["#0b0b10", 0.2],
      ["#ffffff", 0.1],
    ] as const) {
      ctx.strokeStyle = color;
      ctx.lineWidth = Math.max(1.5, cell * width);
      ctx.beginPath();
      ctx.arc(cx(x), cy(y), cell * 0.34, 0, Math.PI * 2);
      ctx.stroke();
    }
  }
  ctx.restore();
}
