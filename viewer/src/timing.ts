// The timing chart: fetch, plan and send times per turn against the tick
// period, with a per-turn health strip underneath (on time, late receipt,
// missed ticks).
import type { Turn } from "./contracts.gen";
import { lateReceipt } from "./stats";
import type { components } from "./game.gen";

type State = components["schemas"]["dto.MoveResponse"];

const SERIES: { key: "fetchMs" | "planMs" | "sendMs"; color: string }[] = [
  { key: "fetchMs", color: "#38bdf8" },
  { key: "planMs", color: "#22c55e" },
  { key: "sendMs", color: "#f472b6" },
];
const ON_TIME = "#14532d";
const REFETCHED = "#22d3ee";
const LATE = "#eab308";
const MISSED = "#ef4444";

// The tick period as the bot saw it: the median wall time between the
// arrivals of consecutive game states.
function tickPeriod(turns: Turn[]): number {
  const gaps: number[] = [];
  for (let i = 1; i < turns.length; i++) {
    const dt =
      Date.parse(turns[i].received) - Date.parse(turns[i - 1].received);
    if (dt > 0 && dt < 10000) gaps.push(dt);
  }
  if (!gaps.length) return 0;
  gaps.sort((a, b) => a - b);
  return gaps[Math.floor(gaps.length / 2)];
}

function turnNo(t: Turn): number {
  return ((t.state ?? {}) as State).turn ?? 0;
}

export function drawTiming(
  canvas: HTMLCanvasElement,
  turns: Turn[],
  upTo: number,
): void {
  const ctx = canvas.getContext("2d")!;
  ctx.fillStyle = "#15171c";
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  if (turns.length < 2) {
    ctx.fillStyle = "#888";
    ctx.font = "12px system-ui";
    ctx.fillText("timings: waiting for turns", 8, 16);
    return;
  }
  const shown = turns.slice(0, Math.max(0, upTo) + 1);
  const period = tickPeriod(shown);
  const strip = 12;
  const top = 20;
  const height = canvas.height - strip - top - 8;
  const width = canvas.width - 8;
  const x = (i: number): number =>
    4 + (i * width) / Math.max(shown.length - 1, 1);

  let yMax = Math.max(period, 100);
  for (const t of shown)
    for (const s of SERIES) yMax = Math.max(yMax, t[s.key] ?? 0);
  yMax *= 1.1;
  const y = (ms: number): number => top + height - (ms / yMax) * height;

  // Grid and the dashed tick-period line.
  ctx.strokeStyle = "rgba(255,255,255,0.08)";
  ctx.beginPath();
  for (const frac of [0.25, 0.5, 0.75]) {
    ctx.moveTo(4, top + height * frac);
    ctx.lineTo(4 + width, top + height * frac);
  }
  ctx.stroke();
  if (period) {
    ctx.strokeStyle = "rgba(255,255,255,0.35)";
    ctx.setLineDash([4, 4]);
    ctx.beginPath();
    ctx.moveTo(4, y(period));
    ctx.lineTo(4 + width, y(period));
    ctx.stroke();
    ctx.setLineDash([]);
  }

  for (const s of SERIES) {
    ctx.strokeStyle = s.color;
    ctx.lineWidth = 1;
    ctx.beginPath();
    shown.forEach((t, i) => {
      const v = t[s.key] ?? 0;
      if (i) ctx.lineTo(x(i), y(v));
      else ctx.moveTo(x(i), y(v));
    });
    ctx.stroke();
  }

  // Legend.
  ctx.font = "11px system-ui";
  let lx = 8;
  for (const s of SERIES) {
    ctx.fillStyle = s.color;
    ctx.fillRect(lx, 4, 8, 8);
    const label = s.key.replace("Ms", "");
    ctx.fillStyle = "#aaa";
    ctx.fillText(label, lx + 12, 12);
    lx += 12 + ctx.measureText(label).width + 10;
  }
  if (period) {
    const label = `tick ~${Math.round(period)} ms`;
    ctx.fillStyle = "#888";
    ctx.fillText(label, canvas.width - ctx.measureText(label).width - 8, 12);
  }
  ctx.fillStyle = "#888";
  ctx.fillText(String(Math.round(yMax / 1.1)), 8, top + 12);

  // The health strip: one cell per observed turn. A gap over one means the
  // server ticked we did not see; a late receipt means our move landed in a
  // later tick; refetches mean the state repeated a turn we already played.
  for (const [i, t] of shown.entries()) {
    let color = ON_TIME;
    if (i > 0 && turnNo(t) - turnNo(shown[i - 1]) > 1) color = MISSED;
    else if (i > 0 && lateReceipt(shown[i - 1])) color = LATE;
    else if ((t.refetches ?? 0) > 0) color = REFETCHED;
    ctx.fillStyle = color;
    ctx.fillRect(x(i) - 0.5, canvas.height - strip, 1.5, strip);
  }
}
