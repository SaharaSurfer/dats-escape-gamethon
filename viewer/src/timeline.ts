// The timeline under the map: one column per recorded turn. The turn's
// blocking time as a bar (the planning share bright over the network
// share dim), then a strip reading the arrival rhythm (timing.ts health).
// Click or drag to scrub.
import type { Turn } from "./contracts.gen";
import { health, type Health } from "./timing";

const STRIP: Record<Health, string> = {
  on: "#1f4a37",
  slow: "#b39a3f",
  missed: "#d04a4a",
};

// The canvas is laid out in CSS pixels and scaled by the buffer's ratio.
const PAD = 6;
const BARS = { y: 8, h: 26 };
const STRIP_Y = 36;
const STRIP_H = 4;
export const TIMELINE_HEIGHT = 44;

function layout(cssWidth: number, n: number) {
  return { col: Math.min(16, (cssWidth - 2 * PAD) / Math.max(n, 1)) };
}

const cssWidth = (canvas: HTMLCanvasElement) =>
  canvas.getBoundingClientRect().width || canvas.width;

export function drawTimeline(
  canvas: HTMLCanvasElement,
  turns: Turn[],
  current: number,
  hover: number | undefined,
): void {
  const ctx = canvas.getContext("2d")!;
  const width = cssWidth(canvas);
  const ratio = canvas.width / width;
  ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
  ctx.fillStyle = "#07090a";
  ctx.fillRect(0, 0, width, TIMELINE_HEIGHT);
  if (!turns.length) return;
  const { col } = layout(width, turns.length);
  const x = (i: number) => PAD + i * col;
  const bw = Math.max(1 / ratio, col - (col > 3 ? 1 : 0));

  // Every hundredth turn, by the arena's own count.
  ctx.font = "9px ui-monospace, monospace";
  ctx.textBaseline = "top";
  ctx.textAlign = "left";
  turns.forEach((t, i) => {
    const no = (t.state as { turnNo?: number }).turnNo;
    if (no === undefined || no % 100 || no === 0) return;
    ctx.fillStyle = "#1d2a26";
    ctx.fillRect(x(i), 0, 1, TIMELINE_HEIGHT);
    ctx.fillStyle = "#6f8078";
    ctx.fillText(String(no), x(i) + 3, BARS.y - 1);
  });

  // The scale is twice the median turn, so the usual turn reads at half
  // the height and one slow turn cannot flatten the rest; a turn slower
  // than that is cut at the top and capped red.
  const total = (t: Turn) => t.fetchMs + t.planMs + t.sendMs;
  const sorted = turns.map(total).sort((a, b) => a - b);
  const max = Math.max(2 * sorted[sorted.length >> 1], 1);
  const hs = health(turns);
  turns.forEach((t, i) => {
    const net = Math.min(1, (t.fetchMs + t.sendMs) / max) * BARS.h;
    const plan = Math.min(BARS.h - net, (t.planMs / max) * BARS.h);
    ctx.fillStyle = "#24443a";
    ctx.fillRect(x(i), BARS.y + BARS.h - net, bw, net);
    ctx.fillStyle = "#4f9e83";
    ctx.fillRect(x(i), BARS.y + BARS.h - net - plan, bw, plan);
    if (total(t) > max) {
      ctx.fillStyle = "#d04a4a";
      ctx.fillRect(x(i), BARS.y, bw, 2);
    }
    ctx.fillStyle = STRIP[hs[i]];
    ctx.fillRect(x(i), STRIP_Y, bw, STRIP_H);
  });

  if (hover !== undefined && hover !== current) {
    ctx.fillStyle = "#ffffff33";
    ctx.fillRect(x(hover), 0, Math.max(1, bw), TIMELINE_HEIGHT);
  }
  const px = x(current) + bw / 2;
  ctx.fillStyle = "#ffb000";
  ctx.fillRect(px - 0.75, 0, 1.5, TIMELINE_HEIGHT);
  ctx.beginPath();
  ctx.moveTo(px - 4, 0);
  ctx.lineTo(px + 4, 0);
  ctx.lineTo(px, 5);
  ctx.fill();
}

// The frame under a pointer, given in CSS pixels from the canvas's left
// edge; a pointer past either end takes the first or the last frame, so a
// drag can overshoot.
export function frameAt(width: number, n: number, cssX: number): number {
  const { col } = layout(width, n);
  return Math.max(0, Math.min(n - 1, Math.floor((cssX - PAD) / col)));
}
