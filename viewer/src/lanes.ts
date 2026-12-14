// The ball-lane layer (contracts.BallLanes): the spans balls were seen to
// roll (the confirmed part of each lane), each ball's predicted lane, and
// the cells the planner holds swept this turn and next. The two lists
// stand until a turn carries full ones; the swept cells belong to their
// own turn only. A recording older than predicted lanes and this-turn
// sweeps carries neither, and draws as it did.
import {
  LaneHit,
  LaneProbable,
  type BallLane,
  type LaneRun,
  type Turn,
} from "./contracts.gen";
import type { Memory } from "./world";

export interface Lanes {
  lanes: BallLane[];
  // Each ball's predicted lane, as runs of a kind.
  paths: LaneRun[];
  // Runs of cells a ball may sweep this turn: no path crosses them.
  now: number[][];
  // Runs of cells a ball sweeps next turn: no move ends on them.
  next: number[][];
  // Where each ball with an exact sweep is this turn, seen or not.
  at: number[][];
}

// Colours and legend labels.
export const LANE_COLOR = "#ff8a80";
export const NOW_COLOR = "#ff1744";
export const NEXT_COLOR = "#ffab40";
export const HIT_COLOR = "#b388ff";
export const LANE_LEGEND = [
  { color: LANE_COLOR, label: "Линия шара: пройдена шаром (число — период)" },
  { color: LANE_COLOR, label: "┤ конец виден: разворот или стена" },
  { color: LANE_COLOR, label: "○ конец не виден" },
  { color: LANE_COLOR, label: "— линия шара по виденному полу" },
  { color: LANE_COLOR, label: "┄ вероятная линия: через невиданное до стены" },
  { color: HIT_COLOR, label: "┈ линия по удару шара, ось не подтверждена" },
  { color: NOW_COLOR, label: "Шар может пройти в этом ходу: не пересекать" },
  { color: NEXT_COLOR, label: "□ шар пройдёт на следующем ходу: не стоять" },
  { color: "#ffffff", label: "◌ шар по расчёту (виден или нет)" },
];

// The layer at frame `index`: the last full lists up to it, and the
// frame's own swept cells. Empty before the first full list (a recording
// older than the layer).
export function lanesAt(turns: Turn[], index: number): Lanes {
  let start = index;
  while (start >= 0 && !turns[start]?.lanes?.full) start--;
  const full = start < 0 ? undefined : turns[start].lanes;
  const own = turns[index]?.lanes;
  return {
    lanes: full?.lanes ?? [],
    paths: full?.paths ?? [],
    now: own?.now ?? [],
    next: own?.next ?? [],
    at: own?.at ?? [],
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

// drawLanes paints the layer, from the bottom: this turn's swept cells
// filled, next turn's outlined, a line along each predicted lane (solid
// on seen floor, dashed where probable, dotted for a hit lane), a band
// along each confirmed lane with a bar across a seen end, a ring on an
// unseen one and the period at the middle, and a ring on each ball. A
// cell the memory holds as a wall is skipped; where the squad has not
// seen a cell by `asOf` it is drawn fainter.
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
  const cells = function* (runs: number[][]) {
    for (const [x1, y1, x2, y2] of runs)
      for (const [x, y] of span([x1, y1], [x2, y2])) {
        const k = seen(x, y);
        if (k !== "wall") yield [x, y, k === "floor" ? 1 : 0.55] as const;
      }
  };
  ctx.save();
  ctx.fillStyle = NOW_COLOR;
  for (const [x, y, a] of cells(layer.now)) {
    ctx.globalAlpha = 0.4 * a;
    ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
  }
  // A recording older than `now` has only next-turn cells: filled, as
  // they were drawn then.
  const outline = layer.now.length > 0;
  ctx.fillStyle = ctx.strokeStyle = NEXT_COLOR;
  ctx.lineWidth = Math.max(1, cell * 0.12);
  for (const [x, y, a] of cells(layer.next)) {
    ctx.globalAlpha = (outline ? 0.9 : 0.55) * a;
    if (outline) {
      const inset = ctx.lineWidth / 2 + cell * 0.08;
      ctx.strokeRect(
        ox + x * cell + inset,
        oy + y * cell + inset,
        cell - 2 * inset,
        cell - 2 * inset,
      );
    } else ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
  }
  ctx.lineCap = "round";
  for (const { run, kind } of layer.paths) {
    const [x1, y1, x2, y2] = run;
    const probable = kind === LaneProbable,
      hit = kind === LaneHit;
    ctx.strokeStyle = hit ? HIT_COLOR : LANE_COLOR;
    ctx.globalAlpha = probable ? 0.6 : 0.95;
    ctx.lineWidth = Math.max(1, cell * (probable ? 0.1 : 0.14));
    ctx.setLineDash(
      probable
        ? [Math.max(3, cell * 0.35), Math.max(3, cell * 0.3)]
        : hit
          ? [Math.max(1, cell * 0.08), Math.max(3, cell * 0.25)]
          : [],
    );
    ctx.beginPath();
    ctx.moveTo(cx(x1), cy(y1));
    ctx.lineTo(cx(x2), cy(y2));
    ctx.stroke();
  }
  ctx.setLineDash([]);
  ctx.lineCap = "butt";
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
  // A dashed ring where the planner puts each ball; a ball in sight is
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
