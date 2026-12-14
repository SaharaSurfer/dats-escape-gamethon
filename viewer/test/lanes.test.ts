import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { lanesAt, span } from "../src/lanes";

const turn = (lanes?: Turn["lanes"]) => ({ lanes }) as Turn;

test("a frame shows the last full lists and its own swept cells", () => {
  const lane = { lo: [1, 5], hi: [4, 5], loSeen: true, period: 3 };
  const path = { run: [1, 5, 9, 5], kind: "seen" };
  const turns = [
    turn(),
    turn({ full: true, lanes: [lane], paths: [path], next: [[1, 5, 3, 5]] }),
    turn({ now: [[2, 5, 4, 5]], next: [[4, 5, 8, 5]], at: [[2, 5]] }),
    turn(),
    turn({ full: true }),
  ];
  expect(lanesAt(turns, 0)).toEqual({
    lanes: [],
    paths: [],
    now: [],
    next: [],
    at: [],
  });
  expect(lanesAt(turns, 2)).toEqual({
    lanes: [lane],
    paths: [path],
    now: [[2, 5, 4, 5]],
    next: [[4, 5, 8, 5]],
    at: [[2, 5]],
  });
  expect(lanesAt(turns, 3)).toEqual({
    lanes: [lane],
    paths: [path],
    now: [],
    next: [],
    at: [],
  });
  expect(lanesAt(turns, 4).lanes).toEqual([]);
  expect(lanesAt(turns, 4).paths).toEqual([]);
});

test("a recording older than predicted lanes has none", () => {
  const lane = { lo: [1, 5], hi: [4, 5] };
  const turns = [turn({ full: true, lanes: [lane], next: [[1, 5, 3, 5]] })];
  expect(lanesAt(turns, 0)).toEqual({
    lanes: [lane],
    paths: [],
    now: [],
    next: [[1, 5, 3, 5]],
    at: [],
  });
});

test("a span lists the cells between two ends on a row or column", () => {
  expect(span([3, 7], [3, 9])).toEqual([
    [3, 7],
    [3, 8],
    [3, 9],
  ]);
  expect(span([2, 2], [2, 2])).toEqual([[2, 2]]);
});
