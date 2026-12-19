// What a turn's timings say: whether its command came late, how regular
// the arrivals are, and whether the bot's predictions started to drift.
// The timeline draws them (timeline.ts).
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
  maximumFractionDigits: 0,
  useGrouping: false,
});
export function planTime(turn: Turn): string {
  return Number.isFinite(turn.planMs)
    ? msFormat.format(turn.planMs) + " мс"
    : "нет данных";
}

export type Health = "on" | "slow" | "missed";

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
