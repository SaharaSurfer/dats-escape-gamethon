import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { mouseGoals } from "../src/goals";

function frame(note: string, frontier?: unknown): Turn {
  return {
    state: {
      mice: [
        { id: "a", position: [1, 2] },
        { id: "b", position: [2, 2] },
      ],
      enemy: [{ id: "e", position: [3, 2] }],
    },
    debug: { note, frontier },
    moves: {},
  } as Turn;
}

test("a mouse's target, this turn's endpoint and another mouse's order stay separate", () => {
  const f = frame(
    "a: exit [411,411] via [16,9]\nb: follow [16,9] via [2,3]\nwaypoint [8,4] reached",
  );
  expect(
    mouseGoals(f, []).map((g) => [g.id, g.label, g.target, g.via]),
  ).toEqual([
    ["a", "To the portal", [411, 411], [16, 9]],
    ["b", "Following the leader", [16, 9], [2, 3]],
  ]);
});

test("only the owner's current exit goal gains the recorded frontier and its cost", () => {
  const f = frame("a: exit [411,411] via [5,3]\nb: wait at [2,2]", {
    mouseId: "a",
    cell: [40, 30],
    kept: true,
    cost: 52,
  });
  expect(mouseGoals(f, [])[0]).toMatchObject({
    label: "To the previous frontier",
    target: [40, 30],
    cost: 52,
    via: [5, 3],
  });
  expect(mouseGoals(f, [])[1]).toMatchObject({
    label: "Waiting",
    target: [2, 2],
  });
  expect(
    mouseGoals(
      frame("a: exit [9,9] via [3,0]", { mouseId: "a", cell: [undefined, 1] }),
      [],
    )[0].target,
  ).toEqual([9, 9]);
});

test("dash notes resolve enemy ids and a recall overrides the older plan", () => {
  const f = frame(
    "a: dash at e\nb: teleport [2,2], waiting on it\ndead: hold at [1,2]",
  );
  expect(mouseGoals(f, []).map((g) => [g.label, g.target])).toEqual([
    ["Attacking", [3, 2]],
    ["Waiting for a teleport", [2, 2]],
  ]);
  expect(
    mouseGoals({ ...f, moves: { recall: true } }, []).map((g) => g.label),
  ).toEqual(["Squad recall", "Squad recall"]);
  expect(mouseGoals({ ...f, debug: null }, [])).toEqual([]);
});
