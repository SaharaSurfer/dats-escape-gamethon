import { expect, test } from "bun:test";
import { Memory } from "../src/world";

// A minimal state: the trap inference reads round, turn, mice, moves and
// trapEvents, and nothing else.
const state = (turnNo: number, extra: object = {}) => ({
  roundId: "r",
  turnNo,
  mice: [] as object[],
  ...extra,
});

test("a trap result without a ball event marks a hatch; a ball event claims it", () => {
  const prev = state(0, { mice: [{ id: "a", position: [1, 1] }] });
  const hatch = new Memory();
  hatch.remember(prev, 0);
  hatch.remember(
    state(1, {
      moves: [{ mouseId: "a", reason: "trap", position: [2, 2], alive: false }],
    }),
    1,
    { prev },
  );
  expect(hatch.firings).toEqual([{ type: "hatch", turn: 1, at: [2, 2] }]);
  expect(hatch.traps.get("2,2")?.type).toBe("hatch");

  const ball = new Memory();
  ball.remember(prev, 0);
  ball.remember(
    state(1, {
      trapEvents: [{ type: "ball", mouseId: "a", position: [3, 3] }],
      moves: [{ mouseId: "a", reason: "trap", position: [3, 3] }],
    }),
    1,
    { prev },
  );
  expect(ball.firings).toEqual([{ type: "ball", turn: 1, at: [3, 3] }]);
  expect(ball.traps.size).toBe(0);
});

test("a teleport entrance is the executed command cell, or the previous position at zero steps", () => {
  const prev = state(0, { mice: [{ id: "a", position: [10, 10] }] });
  const memory = new Memory();
  memory.remember(prev, 0);
  memory.remember(
    state(1, {
      moves: [
        { mouseId: "a", reason: "teleport", position: [20, 20], steps: 2 },
      ],
    }),
    1,
    {
      prev,
      commands: new Map([
        [
          "a",
          [
            [11, 10],
            [12, 10],
          ],
        ],
      ]),
    },
  );
  expect(memory.firings).toEqual([
    { type: "teleport", turn: 1, at: [12, 10], to: [20, 20] },
  ]);

  const still = new Memory();
  still.remember(prev, 0);
  still.remember(
    state(1, {
      moves: [
        { mouseId: "a", reason: "teleport", position: [15, 10], steps: 0 },
      ],
    }),
    1,
    { prev },
  );
  expect(still.firings).toEqual([
    { type: "teleport", turn: 1, at: [10, 10], to: [15, 10] },
  ]);
});

test("a teleport with no recoverable entrance stays unknown", () => {
  const prev = state(0, { mice: [{ id: "a", position: [10, 10] }] });
  const memory = new Memory();
  memory.remember(prev, 0);
  memory.remember(
    state(1, {
      moves: [
        { mouseId: "a", reason: "teleport", position: [20, 20], steps: 3 },
      ],
    }),
    1,
    { prev },
  );
  expect(memory.firings).toEqual([]);
});

test("the same hatch fires again after its cooldown and both firings stay", () => {
  const memory = new Memory();
  memory.remember(
    state(0, { trapEvents: [{ type: "hatch", position: [5, 5] }] }),
    0,
  );
  memory.remember(
    state(5, { trapEvents: [{ type: "hatch", position: [5, 5] }] }),
    1,
  );
  expect(memory.firings).toHaveLength(2);
  expect(memory.firings.map((f) => f.turn)).toEqual([0, 1]);
  expect(memory.traps.get("5,5")?.lastFired).toBe(4);
});

test("a hatch under a mouse at the start of a turn fires before it moves", () => {
  const memory = new Memory();
  memory.remember(
    state(10, { trapEvents: [{ type: "hatch", position: [1, 1] }] }),
    0,
  );
  const prev = state(15, { mice: [{ id: "a", position: [1, 1] }] });
  memory.remember(prev, 1);
  memory.remember(state(16, { mice: [{ id: "a", position: [1, 2] }] }), 2, {
    prev,
  });
  expect(memory.firings).toEqual([
    { type: "hatch", turn: 0, at: [1, 1] },
    { type: "hatch", turn: 2, at: [1, 1], inferred: true },
  ]);
});

test("an enemy whose walked path ends 2 or more cells away was thrown from its last cell", () => {
  const memory = new Memory();
  memory.remember(
    state(5, {
      enemy: [
        {
          id: "walk",
          position: [3, 5],
          walked: [
            [1, 5],
            [2, 5],
            [3, 5],
          ],
        },
        { id: "next", position: [21, 20], walked: [[20, 20]] },
        {
          id: "thrown",
          position: [15, 13],
          walked: [
            [10, 10],
            [11, 10],
          ],
        },
      ],
    }),
    5,
  );
  expect(memory.firings).toEqual([
    { type: "teleport", turn: 5, at: [11, 10], to: [15, 13], inferred: true },
  ]);
  expect(memory.traps.get("11,10")?.lastFired).toBe(4);
});
