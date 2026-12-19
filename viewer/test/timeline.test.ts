import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { drawTimeline, frameAt } from "../src/timeline";

test("the first and last turn remain reachable when the timeline is narrower than a round", () => {
  expect(frameAt(308, 900, 6.1)).toBe(0);
  expect(frameAt(308, 900, 301.9)).toBe(899);
});

test("a drag past either end of the timeline stays on the round", () => {
  expect(frameAt(308, 900, -40)).toBe(0);
  expect(frameAt(308, 900, 5000)).toBe(899);
});

// A canvas that counts the column paints on its offscreen copy: the
// health strip is one fillRect per turn, in a strip colour.
function stubCanvas(cssWidth: number) {
  let strips = 0;
  const ctx = (counts: boolean) => ({
    fillStyle: "",
    setTransform() {},
    clearRect() {},
    drawImage() {},
    fillText() {},
    beginPath() {},
    moveTo() {},
    lineTo() {},
    fill() {},
    fillRect(this: { fillStyle: string }) {
      if (counts && ["#1f4a37", "#b39a3f", "#d04a4a"].includes(this.fillStyle))
        strips++;
    },
  });
  const offscreen = ctx(true);
  (globalThis as { document?: unknown }).document = {
    createElement: () => ({ width: 0, height: 0, getContext: () => offscreen }),
  };
  const onscreen = ctx(false);
  const canvas = {
    width: cssWidth * 2,
    height: 88,
    getContext: () => onscreen,
    getBoundingClientRect: () => ({ width: cssWidth }),
  } as unknown as HTMLCanvasElement;
  return { canvas, strips: () => strips };
}

const turn = (s: number) =>
  ({
    received: new Date(s * 1000).toISOString(),
    state: {},
    fetchMs: 10,
    planMs: 100,
    sendMs: 10,
  }) as unknown as Turn;

test("hovering and moving the shown turn reuse the painted columns until the turns or the size change", () => {
  const { canvas, strips } = stubCanvas(300);
  const turns = [turn(0), turn(1), turn(2)];
  drawTimeline(canvas, turns, 0, undefined);
  expect(strips()).toBe(3);
  drawTimeline(canvas, turns, 1, 2);
  drawTimeline(canvas, turns, 2, 0);
  expect(strips()).toBe(3);

  turns.push(turn(3));
  drawTimeline(canvas, turns, 3, undefined);
  expect(strips()).toBe(7);

  drawTimeline(canvas, [...turns], 3, undefined);
  expect(strips()).toBe(11);

  canvas.width = 400;
  drawTimeline(canvas, turns, 3, undefined);
  expect(strips()).toBe(15);
  delete (globalThis as { document?: unknown }).document;
});
