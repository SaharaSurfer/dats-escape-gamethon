import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { movement, routes } from "../src/movement";

const mouse = "scout";
function frame(
  n: number,
  position: number[],
  path: number[][],
  result: object = {},
  target?: string,
) {
  return {
    state: {
      roundId: "arena",
      turnNo: n,
      mice: [{ id: mouse, position }],
      moves: [{ mouseId: mouse, action: "move", position, ...result }],
    },
    moves: { roundId: "arena", turnNo: n, mice: [{ id: mouse, path, target }] },
    reply: { code: 0 },
  } as unknown as Turn;
}

test("a teleport preserves only steps up to the entrance and the isolated landing", () => {
  const a = frame(
    667,
    [580, 124],
    [
      [581, 124],
      [582, 124],
    ],
  );
  const b = frame(668, [576, 124], [[575, 124]], {
    reason: "teleport",
    steps: 1,
  });
  expect(movement(a, b)).toEqual({
    visited: [
      { id: mouse, cells: [[576, 124]] },
      {
        id: mouse,
        cells: [
          [580, 124],
          [581, 124],
        ],
      },
    ],
    teleports: [{ entry: [581, 124], landing: [576, 124] }],
  });
  expect(routes(b)[0].cells).toEqual([
    [576, 124],
    [575, 124],
  ]);
  expect(movement(undefined, b).teleports[0].entry).toBeUndefined();
});

test("walls truncate paths and a missing turn breaks a track", () => {
  const a = frame(
    1,
    [0, 0],
    [
      [0, 1],
      [1, 1],
      [2, 1],
    ],
  );
  const b = frame(2, [1, 1], [], { reason: "wall", steps: 2 });
  expect(movement(a, b).visited[1].cells).toEqual([
    [0, 0],
    [0, 1],
    [1, 1],
  ]);
  const late = frame(4, [2, 1], [], { steps: 3 });
  expect(movement(a, late).visited).toEqual([{ id: mouse, cells: [[2, 1]] }]);
  expect(routes({ ...a, reply: { errors: ["refused"] } })).toEqual([]);
});

test("a dash excludes the enemy target cell", () => {
  const a = frame(
    1,
    [0, 0],
    [
      [1, 0],
      [2, 0],
      [3, 0],
    ],
    {},
    "enemy",
  );
  expect(routes(a)[0].cells).toEqual([
    [0, 0],
    [1, 0],
    [2, 0],
  ]);
});
