import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { safeAt } from "../src/safe";

const turn = (safe?: Turn["safe"]) => ({ safe }) as Turn;

test("a frame's layer is the last full set with later changes applied", () => {
  const turns = [
    turn(),
    turn({
      full: true,
      cells: [
        [1, 1, 1],
        [2, 2, 5],
      ],
    }),
    turn({
      cells: [
        [2, 2, 0],
        [3, 3, 2],
      ],
    }),
    turn(),
    turn({ full: true, cells: [[4, 4, 6]] }),
  ];
  expect(safeAt(turns, 0).size).toBe(0);
  expect([...safeAt(turns, 3)]).toEqual([
    ["1,1", 1],
    ["3,3", 2],
  ]);
  expect([...safeAt(turns, 1)]).toEqual([
    ["1,1", 1],
    ["2,2", 5],
  ]);
  expect([...safeAt(turns, 4)]).toEqual([["4,4", 6]]);
});
