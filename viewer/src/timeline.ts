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

// A column's left edge and its bar width, in CSS pixels.
function columnsOf(cssWidth: number, n: number, ratio: number) {
  const { col } = layout(cssWidth, n);
  return {
    x: (i: number) => PAD + i * col,
    bw: Math.max(1 / ratio, col - (col > 3 ? 1 : 0)),
  };
}

const cssWidth = (canvas: HTMLCanvasElement) =>
  canvas.getBoundingClientRect().width || canvas.width;

// Everything but the hover bar and the marker: the background, the
// hundredth-turn ticks, the bars and the health strip.
function paintColumns(
  ctx: CanvasRenderingContext2D,
  turns: Turn[],
  width: number,
  ratio: number,
): void {
  ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
  ctx.fillStyle = "#07090a";
  ctx.fillRect(0, 0, width, TIMELINE_HEIGHT);
  if (!turns.length) return;
  const { x, bw } = columnsOf(width, turns.length, ratio);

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
}

// The columns change with the turns and the canvas size only, while the
// hover bar and the marker move on every shown turn and pointer move: the
// columns are painted once offscreen and copied under them. Turns are only
// ever appended or replaced as a whole array, so the array and its length
// tell when they changed.
let painted:
  | {
      turns: Turn[];
      n: number;
      width: number;
      height: number;
      css: number;
      image: HTMLCanvasElement;
    }
  | undefined;

export function drawTimeline(
  canvas: HTMLCanvasElement,
  turns: Turn[],
  current: number,
  hover: number | undefined,
): void {
  const ctx = canvas.getContext("2d")!;
  const width = cssWidth(canvas);
  const ratio = canvas.width / width;
  if (
    painted?.turns !== turns ||
    painted.n !== turns.length ||
    painted.width !== canvas.width ||
    painted.height !== canvas.height ||
    painted.css !== width
  ) {
    const image = painted?.image ?? document.createElement("canvas");
    image.width = canvas.width;
    image.height = canvas.height;
    paintColumns(image.getContext("2d")!, turns, width, ratio);
    painted = {
      turns,
      n: turns.length,
      width: canvas.width,
      height: canvas.height,
      css: width,
      image,
    };
  }
  ctx.setTransform(1, 0, 0, 1, 0, 0);
  ctx.clearRect(0, 0, canvas.width, canvas.height);
  ctx.drawImage(painted.image, 0, 0);
  if (!turns.length) return;
  ctx.setTransform(ratio, 0, 0, ratio, 0, 0);
  const { x, bw } = columnsOf(width, turns.length, ratio);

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
