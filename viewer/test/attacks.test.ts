import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { attacksAt, dashStatus } from "../src/attacks";

const frame = {
  state: {
    roundId: "18540",
    turnNo: 270,
    mice: [
      { id: "a", position: [176, 529] },
      { id: "b", position: [172, 527] },
    ],
    enemy: [{ id: "enemy", position: [170, 527] }],
  },
  moves: {
    turnNo: 270,
    mice: [
      { id: "a", target: "enemy" },
      { id: "b", target: "enemy" },
      { id: "c", path: [[170, 527]] },
    ],
  },
  reply: { code: 0 },
} as Turn;

test("two targeted commands in the same frame retain both origins and the shared target", () => {
  expect(attacksAt(frame)).toEqual([
    { mouse: "a", target: "enemy", from: [176, 529], to: [170, 527] },
    { mouse: "b", target: "enemy", from: [172, 527], to: [170, 527] },
  ]);
  expect(
    attacksAt({ ...frame, moves: null, debug: { note: "a: dash at enemy" } }),
  ).toEqual([]);
  expect(
    attacksAt({
      ...frame,
      moves: { turnNo: 271, mice: [{ id: "a", target: "enemy" }] },
    }),
  ).toEqual([]);
});

test("dash outcome belongs to the next consecutive turn in the same round", () => {
  const next = {
    ...frame,
    state: {
      roundId: "18540",
      turnNo: 271,
      moves: [
        { mouseId: "a", action: "dash", completed: true },
        { mouseId: "b", action: "dash", completed: false, reason: "wall" },
      ],
    },
  };
  expect(dashStatus(frame, next, "a")).toBe("Dash completed");
  expect(dashStatus(frame, next, "b")).toBe("Dash interrupted");
  expect(dashStatus(frame, undefined, "a")).toBe("Dash requested");
  expect(
    dashStatus(frame, { ...next, state: { ...next.state, turnNo: 272 } }, "a"),
  ).toBe("Dash requested");
  expect(
    dashStatus(
      frame,
      { ...next, state: { ...next.state, roundId: "18541" } },
      "a",
    ),
  ).toBe("Dash requested");
});
