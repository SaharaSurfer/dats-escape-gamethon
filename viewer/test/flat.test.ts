import { expect, test } from "bun:test";
import { eachStone, eachTint, flatStone, flatTint } from "../src/draw";
import { Flat, over, parse } from "../src/flat";
import { SAFE_COLORS } from "../src/safe";
import { drawTile, stoneRgb, type Kind } from "../src/terrain";

const rgbOf = (p: number) => [p >>> 24, (p >>> 16) & 255, (p >>> 8) & 255];

test("parse reads hex, rgba and hsl", () => {
  expect(parse("#1d2038")).toEqual({ rgb: 0x1d2038, alpha: 1 });
  expect(parse("rgba(100,96,210,0.32)")).toEqual({
    rgb: 0x6460d2,
    alpha: 0.32,
  });
  expect(parse("hsl(0 100% 50%)").rgb).toBe(0xff0000);
  expect(parse("hsl(120 100% 25%)").rgb).toBe(0x008000);
  expect(parse("hsl(214 10% 54%)").rgb).toBe(0x7e8895);
});

test("a flat tile has the shade drawTile fills, lit or dim, of each kind", () => {
  let fill = "";
  const ctx = {
    set fillStyle(v: string) {
      fill = v;
    },
    fillRect() {},
  } as unknown as CanvasRenderingContext2D;
  const t = { cell: 5, ox: 0, oy: 0, kindAt: () => undefined };
  for (const kind of ["floor", "wall", "spawn"] as Kind[])
    for (const lit of [true, false])
      for (let x = 0; x < 6; x++)
        for (let y = 0; y < 6; y++) {
          drawTile(ctx, t, x, y, kind, lit);
          expect(stoneRgb(kind, lit, x, y)).toBe(parse(fill).rgb);
        }
});

// Two fills, `a` at alpha aa then `b` at ab, source-over onto an opaque
// background, as a canvas paints them.
function twoFills(bg: number, a: number, aa: number, b: number, ab: number) {
  const [g, ca, cb] = [bg, a, b].map((p) => rgbOf(p << 8));
  return g.map((v, i) => {
    const afterA = ca[i] * aa + v * (1 - aa);
    return cb[i] * ab + afterA * (1 - ab);
  });
}

test("one composed pixel paints as the two fills it stands for", () => {
  for (const bg of [0x000000, 0xffffff, 0x203040, 0x8a6b3c])
    for (const [a, b] of [
      [0x2f2620, 0x6460d2],
      [0x828a93, 0x6460d2],
      [0xffffff, 0x000000],
    ]) {
      const p = over(b, 0.32, a, 0.8);
      const alpha = (p & 255) / 255;
      const got = rgbOf(p).map(
        (c, i) => c * alpha + rgbOf(bg << 8)[i] * (1 - alpha),
      );
      twoFills(bg, a, 0.8, b, 0.32).forEach((want, i) =>
        expect(Math.abs(got[i] - want)).toBeLessThanOrEqual(1),
      );
    }
});

test("a flat layer spans only the cells set, the last one winning", () => {
  const f = new Flat();
  // At the widest clamp the view spans millions of cells; the image does not.
  f.set(100, 200, over(0x102030, 1, 0, 0));
  f.set(102, 201, over(0x405060, 1, 0, 0));
  f.set(102, 201, over(0x708090, 1, 0, 0));
  expect([f.minX, f.minY, f.w, f.h]).toEqual([100, 200, 3, 2]);
  const data = new Uint8ClampedArray(f.w * f.h * 4);
  f.write(data);
  expect([...data.slice(0, 4)]).toEqual([0x10, 0x20, 0x30, 255]);
  expect([...data.slice(4, 8)]).toEqual([0, 0, 0, 0]);
  expect([...data.slice(20, 24)]).toEqual([0x70, 0x80, 0x90, 255]);
  f.reset();
  expect(f.w).toBe(0);
});

test("the flat ground holds stone seen by the drawn turn, tinted on floor", () => {
  const known = new Map<string, { kind: Kind; firstSeen: number }>([
    ["0,0", { kind: "floor", firstSeen: 1 }],
    ["1,0", { kind: "wall", firstSeen: 1 }],
    ["1,1", { kind: "floor", firstSeen: 9 }],
    ["0,1", { kind: "spawn", firstSeen: 1 }],
  ]);
  // Every cell classed walked.
  const safe = new Map(["0,0", "1,0", "1,1", "0,1", "3,1"].map((k) => [k, 1]));
  const lit = new Set(["0,0"]);
  const span = { x0: 0, x1: 3, y0: 0, y1: 1 };
  const f = new Flat();
  eachStone(known, 5, span, flatStone(f, lit));
  eachTint(safe, known, 5, span, flatTint(f, lit));
  // 3,1 is classed but unknown, so it is neither stone nor tint.
  expect([f.minX, f.minY, f.w, f.h]).toEqual([0, 0, 2, 2]);
  const data = new Uint8ClampedArray(f.w * f.h * 4);
  f.write(data);
  const px = (x: number, y: number) => [
    ...data.slice((y * f.w + x) * 4, (y * f.w + x) * 4 + 4),
  ];
  const tinted = (kind: Kind, lit: boolean, x: number, y: number) => {
    const p = over(
      parse(SAFE_COLORS[1]).rgb,
      0.25,
      stoneRgb(kind, lit, x, y),
      1,
    );
    return [...rgbOf(p), 255];
  };
  expect(px(0, 0)).toEqual(tinted("floor", true, 0, 0));
  expect(px(0, 1)).toEqual(tinted("spawn", false, 0, 1));
  // A wall keeps its stone untinted.
  expect(px(1, 0)).toEqual([...rgbOf(stoneRgb("wall", false, 1, 0) << 8), 255]);
  // Seen only after the drawn turn: neither stone nor tint.
  expect(px(1, 1)).toEqual([0, 0, 0, 0]);
  // Off the span: nothing.
  f.reset();
  eachStone(known, 5, { x0: 5, x1: 9, y0: 5, y1: 9 }, flatStone(f, lit));
  expect(f.w).toBe(0);
});
