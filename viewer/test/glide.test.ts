import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { along, carry, glides, noGlides, sighted } from "../src/glide";

const turn = (n: number, state: object, moves?: object) =>
  ({
    state: { roundId: "arena", turnNo: n, ...state },
    moves: moves && { roundId: "arena", turnNo: n, ...moves },
    reply: { code: 0 },
  }) as unknown as Turn;

test("a mouse glides along the route it walked, not straight to its end", () => {
  const a = turn(
    5,
    { mice: [{ id: "m", position: [10, 10] }] },
    {
      mice: [
        {
          id: "m",
          path: [
            [11, 10],
            [11, 11],
            [11, 12],
          ],
        },
      ],
    },
  );
  const b = turn(6, {
    mice: [{ id: "m", position: [11, 11] }],
    moves: [{ mouseId: "m", action: "move", position: [11, 11], steps: 2 }],
  });
  expect(glides(a, b).units.get("m")).toEqual([
    [10, 10],
    [11, 10],
    [11, 11],
  ]);
});

test("an enemy seen on both turns glides straight; a far jump snaps", () => {
  const a = turn(5, {
    enemy: [
      { id: "e", position: [3, 3] },
      { id: "far", position: [0, 0] },
    ],
  });
  const b = turn(6, {
    enemy: [
      { id: "e", position: [6, 3] },
      { id: "far", position: [40, 0] },
      { id: "new", position: [9, 9] },
    ],
  });
  const g = glides(a, b).units;
  expect(g.get("e")).toEqual([
    [3, 3],
    [6, 3],
  ]);
  expect(g.get("far")).toEqual([[40, 0]]);
  expect(g.get("new")).toEqual([[9, 9]]);
});

test("a ball that turned rolls out to the wall and back, six cells in all", () => {
  // Round 18692-8213d7, column 559: down from 426 to the wall under 428,
  // back up to 424.
  const ball = (y: number, facing: string) => ({
    type: "ball",
    active: true,
    facing,
    position: [559, y],
  });
  const g = glides(
    turn(417, { traps: [ball(426, "down")] }),
    turn(418, {
      traps: [{ type: "hatch", position: [1, 1] }, ball(424, "up")],
    }),
  );
  expect(g.traps).toEqual([
    undefined,
    [
      [559, 426],
      [559, 428],
      [559, 424],
    ],
  ]);
});

test("nothing glides across a gap in the turns", () => {
  const a = turn(5, { enemy: [{ id: "e", position: [3, 3] }] });
  const b = turn(7, { enemy: [{ id: "e", position: [6, 3] }] });
  expect(glides(a, b).units.size).toBe(0);
  expect(glides(undefined, b).units.size).toBe(0);
});

test("along measures by length and faces along the stretch", () => {
  const path = [
    [0, 0],
    [2, 0],
    [2, 6],
  ];
  expect(along(path, 0)).toEqual({ at: [0, 0], heading: [1, 0] });
  expect(along(path, 0.125)).toEqual({ at: [1, 0], heading: [1, 0] });
  expect(along(path, 0.625)).toEqual({ at: [2, 3], heading: [0, 1] });
  expect(along(path, 1)).toEqual({ at: [2, 6], heading: [0, 1] });
});

test("a ball the planner places glides like one in sight, turn and all", () => {
  // The same ball, unseen: the cells held swept on turn 417 reach the
  // wall, so it turned there. Another, on a row, rolled straight.
  const a = turn(417, {});
  a.lanes = {
    at: [
      [559, 426],
      [100, 50],
    ],
    now: [
      [100, 50, 106, 50],
      [559, 424, 559, 428],
    ],
  } as unknown as Turn["lanes"];
  const b = turn(418, {});
  b.lanes = {
    at: [
      [106, 50],
      [559, 424],
      [300, 300],
    ],
  } as unknown as Turn["lanes"];
  expect(glides(a, b).rings).toEqual([
    [
      [100, 50],
      [106, 50],
    ],
    [
      [559, 426],
      [559, 428],
      [559, 424],
    ],
    [[300, 300]],
  ]);
});

test("a turn that comes mid-glide carries each mover on from where it is", () => {
  const old = noGlides();
  old.units.set("m", [
    [0, 0],
    [4, 0],
    [4, 4],
  ]);
  old.units.set("gone", [
    [9, 9],
    [9, 5],
  ]);
  const next = noGlides();
  next.units.set("m", [
    [4, 4],
    [8, 4],
  ]);
  // It landed off a teleport: not where its old way ended.
  next.units.set("gone", [[30, 30]]);
  next.units.set("stood", [[1, 1]]);
  const got = carry(old, 0.75, next).units;
  expect(got.get("m")).toEqual([
    [4, 2],
    [4, 4],
    [8, 4],
  ]);
  expect(got.get("gone")).toEqual([[30, 30]]);
  expect(got.get("stood")).toEqual([[1, 1]]);
  expect(carry(old, 1, next)).toBe(next);
});

test("a ball coming into sight takes the way of the planner's ball", () => {
  const seen = { type: "ball", facing: "down", position: [579, 670] };
  const other = { type: "ball", facing: "up", position: [10, 10] };
  const a = { ...turn(5, {}), lanes: { at: [[579, 664]] } } as Turn;
  const b = {
    ...turn(6, { traps: [seen, other] }),
    lanes: { at: [[579, 670]] },
  } as Turn;
  expect(sighted(glides(a, b), b).traps).toEqual([
    [
      [579, 664],
      [579, 670],
    ],
    [[10, 10]],
  ]);
});
