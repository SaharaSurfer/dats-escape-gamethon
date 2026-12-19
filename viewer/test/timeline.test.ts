import { expect, test } from "bun:test";
import { frameAt } from "../src/timeline";

test("the first and last turn remain reachable when the timeline is narrower than a round", () => {
  expect(frameAt(308, 900, 6.1)).toBe(0);
  expect(frameAt(308, 900, 301.9)).toBe(899);
});

test("a drag past either end of the timeline stays on the round", () => {
  expect(frameAt(308, 900, -40)).toBe(0);
  expect(frameAt(308, 900, 5000)).toBe(899);
});
