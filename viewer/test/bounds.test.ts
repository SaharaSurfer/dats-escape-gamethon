import { expect, test } from "bun:test";
import { Memory } from "../src/world";

// The bounds a scan of every remembered cell finds.
const scanned = (memory: Memory) => {
  const xy = [...memory.cells.keys()].map((k) => k.split(",").map(Number));
  const xs = xy.map(([x]) => x);
  const ys = xy.map(([, y]) => y);
  const minX = Math.min(...xs);
  const minY = Math.min(...ys);
  return {
    minX,
    minY,
    w: Math.max(...xs) - minX + 1,
    h: Math.max(...ys) - minY + 1,
  };
};

test("the bounds grow with every cell remembered, a spawn included", () => {
  const memory = new Memory();
  expect(memory.bounds()).toBeUndefined();
  const states = [
    { cells: [[5, 5]], walls: [[4, 5]] },
    {
      cells: [
        [5, 5],
        [6, 3],
      ],
      walls: [],
    },
    { cells: [[2, 9]], walls: [[7, 7]] },
  ];
  states.forEach((s, turn) => {
    memory.remember({ roundId: "r", turnNo: turn, mice: [], ...s }, turn);
    expect(memory.bounds()).toEqual(scanned(memory));
  });
  expect(memory.bounds()).toEqual({ minX: 2, minY: 3, w: 6, h: 7 });
  memory.rememberSpawn([-3, 12], 3);
  expect(memory.bounds()).toEqual(scanned(memory));
  expect(memory.bounds()).toEqual({ minX: -3, minY: 3, w: 11, h: 10 });
});
