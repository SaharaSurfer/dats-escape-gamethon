// The timing chart: one column per turn. The bar is the turn's blocking
// time (fetch + plan + send), the planning share bright over the network
// share dim; the strip below reads the arrival rhythm, because the wire
// type does not carry the refetch count yet: a state that arrived much
// later than the median gap was missed or refetched. The dashed line is
// the median total, standing in for the planner's budget, which the wire
// type does not carry either.
import type { Turn } from "./contracts.gen";

// A late command is recorded in its own POST reply. Arrival gaps and slow
// plans alone cannot tell whether the server accepted the order.
export function lateCommand(
  turn: Turn,
): { requested: number; current: number } | undefined {
  const errors = (turn.reply as { errors?: unknown } | null)?.errors;
  if (!Array.isArray(errors)) return;
  for (const error of errors) {
    if (typeof error !== "string") continue;
    const match =
      /\bcommand is for turn (\d+),\s*the current turn is (\d+)\b/i.exec(error);
    if (match && Number(match[2]) > Number(match[1])) {
      return { requested: Number(match[1]), current: Number(match[2]) };
    }
  }
}

const msFormat = new Intl.NumberFormat("ru-RU", {
  maximumFractionDigits: 3,
  useGrouping: false,
});
export function planTime(turn: Turn): string {
  return Number.isFinite(turn.planMs)
    ? msFormat.format(turn.planMs) + " мс"
    : "нет данных";
}

const STRIP = { on: "#3f6f4f", slow: "#b39a3f", missed: "#b04a4a" } as const;

export type Health = keyof typeof STRIP;

const median = (xs: number[]): number => {
  if (xs.length === 0) return 0;
  const s = [...xs].sort((a, b) => a - b);
  return s[Math.floor(s.length / 2)];
};

// The median gap between turn arrivals, in ms: the best estimate of the
// turn period a view has.
export function medianGap(turns: Turn[]): number {
  return median(
    turns
      .slice(1)
      .map((t, i) => Date.parse(t.received) - Date.parse(turns[i].received))
      .filter((g) => g > 0),
  );
}

// health[i] reads turn i's arrival gap against the previous turn: the
// median gap estimates the turn period, a bigger gap means the bot missed
// turns or refetched before this state arrived.
export function health(turns: Turn[]): Health[] {
  const gaps = turns
    .slice(1)
    .map((t, i) => Date.parse(t.received) - Date.parse(turns[i].received));
  const med = medianGap(turns);
  const out: Health[] = ["on"];
  for (const g of gaps) {
    if (g > med * 1.8) out.push("missed");
    else if (g > med * 1.3) out.push("slow");
    else out.push("on");
  }
  return out;
}

// Drift: a rule that rarely mismatched earlier but mismatches often in the
// recent window. The window and thresholds are heuristics, to be tuned
// once real rounds run.
const WINDOW = 20;

export function drift(turns: Turn[]): string[] {
  const recent = turns.slice(-WINDOW);
  const earlier = turns.slice(0, -WINDOW);
  if (earlier.length < WINDOW) return [];
  const rules = new Set<string>();
  for (const t of [...earlier, ...recent])
    for (const m of t.mismatches ?? []) rules.add(m.rule);
  const rate = (ts: Turn[], rule: string) =>
    ts.filter((t) => (t.mismatches ?? []).some((m) => m.rule === rule)).length /
    ts.length;
  const out: string[] = [];
  for (const rule of rules) {
    const now = rate(recent, rule);
    const before = rate(earlier, rule);
    if (now >= 0.25 && now >= 3 * Math.max(before, 0.01)) out.push(rule);
  }
  return out.sort();
}

const layout = (canvas: HTMLCanvasElement, n: number) => {
  const col = Math.min(14, (canvas.width - 8) / n);
  return { col, x0: (canvas.width - col * n) / 2 };
};

const BARS = 78;
const STRIP_H = 14;
const TOP = 8;

export function render(
  canvas: HTMLCanvasElement,
  turns: Turn[],
  current: number,
): void {
  const ctx = canvas.getContext("2d")!;
  ctx.fillStyle = "#0e0e12";
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  if (turns.length === 0) return;
  const hs = health(turns);
  const total = (t: Turn) => t.fetchMs + t.planMs + t.sendMs;
  const maxTotal = Math.max(...turns.map(total), 1);
  const med = median(turns.map(total));
  const { col, x0 } = layout(canvas, turns.length);
  turns.forEach((t, i) => {
    const x = x0 + i * col;
    const bw = Math.max(1, col - 1);
    const fh = Math.round(((t.fetchMs + t.sendMs) / maxTotal) * BARS);
    const ph = Math.round((t.planMs / maxTotal) * BARS);
    ctx.fillStyle = "#41597a";
    ctx.fillRect(x, TOP + BARS - fh, bw, fh);
    ctx.fillStyle = "#7ab3e0";
    ctx.fillRect(x, TOP + BARS - fh - ph, bw, ph);
    ctx.fillStyle = STRIP[hs[i]];
    ctx.fillRect(x, TOP + BARS + 4, bw, STRIP_H);
    if (i === current) {
      ctx.strokeStyle = "#fff";
      ctx.lineWidth = 1;
      ctx.strokeRect(x - 0.5, TOP - 0.5, bw + 1, BARS + STRIP_H + 5);
    }
  });
  // Draw late markers after the bars so adjacent columns cannot paint over
  // a narrow marker when a whole round fits into a small viewport.
  ctx.fillStyle = "#ff856f";
  turns.forEach((t, i) => {
    if (lateCommand(t))
      ctx.fillRect(x0 + i * col, 0, Math.max(2, col - 1), TOP - 1);
  });
  const my = TOP + BARS - Math.round((med / maxTotal) * BARS);
  ctx.strokeStyle = "#666";
  ctx.setLineDash([4, 4]);
  ctx.beginPath();
  ctx.moveTo(0, my);
  ctx.lineTo(canvas.width, my);
  ctx.stroke();
  ctx.setLineDash([]);
  ctx.fillStyle = "#888";
  ctx.font = "10px system-ui, sans-serif";
  ctx.textAlign = "right";
  ctx.fillText(`median total ${Math.round(med)} ms`, canvas.width - 4, my - 3);
}

// The turn under a click, given in CSS pixels; the canvas may be scaled by
// its stylesheet, so map through the rendered width.
export function turnAt(
  canvas: HTMLCanvasElement,
  turns: Turn[],
  cssX: number,
): number | undefined {
  if (turns.length === 0) return undefined;
  const x = (cssX * canvas.width) / canvas.getBoundingClientRect().width;
  const { col, x0 } = layout(canvas, turns.length);
  const i = Math.floor((x - x0) / col);
  return i >= 0 && i < turns.length ? i : undefined;
}
