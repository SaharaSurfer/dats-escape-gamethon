import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { nearestEvent, turnEvents, type RoundEvent } from "../src/events";

const turn = (state: object, extra: Partial<Turn> = {}) =>
  ({ state, moves: null, reply: null, preset: "default", ...extra }) as Turn;

test("a turn names its evacuation, its new squad, a preset switch and a late command", () => {
  const before = turn({ size: [11, 11], mice: [] });
  const after = turn(
    {
      size: [11, 11],
      mice: [{ id: "b", position: [1, 1] }],
      moves: [{ mouseId: "a", alive: true, position: [5, 5] }],
    },
    {
      preset: "look",
      presetBy: "ann",
      reply: { errors: ["command is for turn 7, the current turn is 8"] },
    },
  );
  expect(turnEvents(before, after, 3).map((e) => [e.kind, e.mouse])).toEqual([
    ["squad", undefined],
    ["preset", undefined],
    ["exit", "a"],
    ["late", undefined],
  ]);
});

test("the first turn of a recording starts no squad and switches no preset", () => {
  const first = turn({ mice: [{ id: "a", position: [1, 1] }] });
  expect(turnEvents(undefined, first, 0)).toEqual([]);
});

test("the event keys step to the nearest event on either side", () => {
  const events = [4, 4, 9, 20].map(
    (frame) => ({ frame, kind: "death", text: "" }) as RoundEvent,
  );
  expect(nearestEvent(events, 4, 1)).toBe(9);
  expect(nearestEvent(events, 9, -1)).toBe(4);
  expect(nearestEvent(events, 20, 1)).toBeUndefined();
  expect(nearestEvent(events, 4, -1)).toBeUndefined();
});
