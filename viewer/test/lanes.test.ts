import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { lanesAt, span } from "../src/lanes";

let turnNo = 0;
const turn = (lanes?: Turn["lanes"]) =>
  ({ lanes, state: { roundId: "1", turnNo: turnNo++ } }) as Turn;

test("a frame shows the last full lists, the sweep of the move shown and the next", () => {
  const lane = { lo: [1, 5], hi: [4, 5], loSeen: true, period: 3 };
  const path = { run: [1, 5, 9, 5], kind: "seen" };
  const turns = [
    turn(),
    turn({ full: true, lanes: [lane], paths: [path], now: [[1, 5, 3, 5]] }),
    turn({ now: [[2, 5, 4, 5]], next: [[4, 5, 8, 5]], at: [[2, 5]] }),
    turn(),
    turn({ full: true }),
  ];
  expect(lanesAt(turns, 0)).toEqual({
    lanes: [],
    paths: [],
    rolling: [],
    next: [],
    at: [],
  });
  expect(lanesAt(turns, 2)).toEqual({
    lanes: [lane],
    paths: [path],
    rolling: [[1, 5, 3, 5]],
    next: [[2, 5, 4, 5]],
    at: [[2, 5]],
  });
  expect(lanesAt(turns, 3)).toEqual({
    lanes: [lane],
    paths: [path],
    rolling: [[2, 5, 4, 5]],
    next: [],
    at: [],
  });
  // A turn that does not follow the one before it shows no move.
  turns[2].state = { ...turns[2].state, turnNo: 0 } as Turn["state"];
  expect(lanesAt(turns, 3).rolling).toEqual([]);
  expect(lanesAt(turns, 4).lanes).toEqual([]);
  expect(lanesAt(turns, 4).paths).toEqual([]);
});

test("a recording older than predicted lanes has none", () => {
  const lane = { lo: [1, 5], hi: [4, 5] };
  const turns = [turn({ full: true, lanes: [lane], next: [[1, 5, 3, 5]] })];
  expect(lanesAt(turns, 0)).toEqual({
    lanes: [lane],
    paths: [],
    rolling: [],
    next: [],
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
