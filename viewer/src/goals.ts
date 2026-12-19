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
  const { width, clientWidth } = ctx.canvas;
  const px = width / (clientWidth || width);
  ctx.save();
  // Each goal's bearing, off-screen goals included. What the goal is reads
  // on the squad panel.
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
  ctx.restore();
}
