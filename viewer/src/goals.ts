import type { Turn } from "./contracts.gen";
import type { Attack } from "./attacks";
import type { State } from "./draw";
import { trailColour } from "./movement";

const labels = new Map(
  Object.entries({
    exit: "К порталу",
    waypoint: "К точке приказа",
    follow: "За ведущей",
    squad: "К отряду",
    coin: "За монетой",
    cheese: "За сыром",
    bag: "За сумкой",
    teleport: "К телепорту",
    cover: "В укрытие",
    hold: "Держит позицию",
    wait: "Ждёт",
    blocked: "Путь закрыт",
    heal: "Лечится",
    dash: "Атакует",
  }),
);

export interface MouseGoal {
  id: string;
  from: number[];
  label: string;
  target?: number[];
  via?: number[];
  cost?: number;
}

function isCell(p: unknown): p is number[] {
  return Array.isArray(p) && p.length === 2 && p.every(Number.isSafeInteger);
}

export function mouseGoals(turn: Turn, attacks: Attack[]): MouseGoal[] {
  const state = turn.state as State;
  if ((turn.moves as { recall?: boolean } | null)?.recall) {
    return (state.mice ?? []).flatMap((m) =>
      m.id && isCell(m.position)
        ? [{ id: m.id, from: m.position, label: "Отзыв отряда" }]
        : [],
    );
  }
  const debug = turn.debug as {
    note?: unknown;
    frontier?: {
      mouseId?: unknown;
      cell?: unknown;
      kept?: unknown;
      cost?: unknown;
    };
  } | null;
  if (typeof debug?.note !== "string") return [];
  const goals: MouseGoal[] = [];
  for (const line of debug.note.split("\n")) {
    const row = /^([^:\s]+): ([a-z]+) (.*)$/.exec(line);
    if (!row) continue;
    const [, id, kind, value] = row;
    let label = labels.get(kind);
    const from = state.mice?.find((m) => m.id === id)?.position;
    if (!label || !isCell(from)) continue;
    const cell =
      /^(?:(?:at|toward) )?\[(-?\d+),\s*(-?\d+)\](?: via \[(-?\d+),\s*(-?\d+)\])?/.exec(
        value,
      );
    let target: number[] | undefined;
    let via: number[] | undefined;
    let cost: number | undefined;
    if (cell) {
      target = [Number(cell[1]), Number(cell[2])];
      if (cell[3]) via = [Number(cell[3]), Number(cell[4])];
      if (kind === "teleport" && value.endsWith(", waiting on it"))
        label = "Ждёт телепорт";
      if (kind === "hold" && value.endsWith("after a jam"))
        label = "Пропускает отряд";
    } else if (kind === "dash" && value.startsWith("at ")) {
      const enemy = value.slice(3).trim();
      target =
        state.enemy?.find((m) => m.id === enemy)?.position ??
        attacks.find((a) => a.mouse === id && a.target === enemy)?.to;
    } else continue;
    const f = debug.frontier;
    if (kind === "exit" && f?.mouseId === id && isCell(f.cell)) {
      target = f.cell;
      label = f.kept === true ? "К прежней границе" : "К границе разведки";
      if (typeof f.cost === "number" && Number.isFinite(f.cost)) cost = f.cost;
    }
    goals.push({ id, from, label, target, via, cost });
  }
  return goals;
}

export function drawGoals(
  ctx: CanvasRenderingContext2D,
  goals: MouseGoal[],
  cell: number,
  cx: (x: number) => number,
  cy: (y: number) => number,
  numberOf: (id: string) => string,
) {
  if (!goals.length) return;
  const { width, height, clientWidth } = ctx.canvas;
  const px = width / (clientWidth || width);
  const h = 16 * px;
  const occupied: { x: number; y: number; w: number }[] = [];
  ctx.save();
  ctx.font = `600 ${11 * px}px system-ui, sans-serif`;
  ctx.textAlign = "left";
  ctx.textBaseline = "middle";
  // Draw all bearings before their labels, including bearings to off-screen goals.
  for (const g of goals) {
    if (!g.target || (g.target[0] === g.from[0] && g.target[1] === g.from[1]))
      continue;
    const x = cx(g.target[0]),
      y = cy(g.target[1]);
    ctx.strokeStyle = trailColour(numberOf(g.id));
    ctx.lineWidth = 1.5 * px;
    ctx.setLineDash([2 * px, 5 * px]);
    ctx.beginPath();
    ctx.moveTo(cx(g.from[0]), cy(g.from[1]));
    ctx.lineTo(x, y);
    ctx.stroke();
    ctx.setLineDash([]);
    ctx.beginPath();
    ctx.arc(
      x,
      y,
      Math.max(3 * px, Math.min(10 * px, cell * 0.42)),
      0,
      Math.PI * 2,
    );
    ctx.stroke();
  }
  for (const g of goals) {
    const x = cx(g.from[0]),
      y = cy(g.from[1]);
    if (x < 0 || y < 0 || x >= width || y >= height) continue;
    const no = numberOf(g.id),
      colour = trailColour(no);
    const label = `№${no} · ${g.label}`;
    const w = ctx.measureText(label).width + 8 * px;
    const left = Math.max(
      0,
      Math.min(width - w, x + Math.max(5 * px, cell * 0.45)),
    );
    const preferred = Math.max(0, Math.min(height - h, y - h - 2 * px));
    let top = preferred;
    // Stack nearby labels on either side of the anchor even at overview zoom.
    for (let i = 0; i <= 2 * goals.length; i++) {
      const candidate =
        preferred + (i % 2 ? 1 : -1) * Math.ceil(i / 2) * (h + px);
      if (candidate < 0 || candidate + h > height) continue;
      if (
        occupied.every(
          (b) =>
            left + w <= b.x ||
            b.x + b.w <= left ||
            candidate + h <= b.y ||
            b.y + h <= candidate,
        )
      ) {
        top = candidate;
        break;
      }
    }
    occupied.push({ x: left, y: top, w });
    ctx.strokeStyle = colour;
    ctx.lineWidth = px;
    ctx.beginPath();
    ctx.moveTo(x, y);
    ctx.lineTo(Math.max(left, Math.min(x, left + w)), top + h / 2);
    ctx.stroke();
    ctx.fillStyle = "#13212cee";
    ctx.fillRect(left, top, w, h);
    ctx.fillStyle = colour;
    ctx.fillText(label, left + 4 * px, top + h / 2);
  }
  ctx.restore();
}
