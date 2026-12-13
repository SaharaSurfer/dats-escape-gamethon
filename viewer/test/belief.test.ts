import { expect, test } from "bun:test";
import { BeliefHistory } from "../src/belief";

test("a cell shows its belief as of the drawn frame", () => {
  const h = new BeliefHistory();
  h.take({ belief: { q: 15, d: [3, 4, 15, 5, 6, 0], full: true } }, 0);
  h.take({ note: "no belief" }, 1);
  h.take({ belief: { q: 15, d: [3, 4, 3] } }, 2);
  expect(h.at(3, 4, 0)).toBe(1);
  expect(h.at(3, 4, 1)).toBe(1);
  expect(h.at(3, 4, 2)).toBe(0.2);
  expect(h.at(3, 4, 9)).toBe(0.2);
  expect(h.at(5, 6, 9)).toBe(0);
  expect(h.at(7, 7, 9)).toBeUndefined();
  h.take({ belief: { q: 15, d: [9, 9, 9] } }, 5);
  expect(h.at(9, 9, 4)).toBeUndefined();
  expect(h.at(9, 9, 5)).toBe(0.6);
});
