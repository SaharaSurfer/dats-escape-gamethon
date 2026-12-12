import { expect, test } from "bun:test";
import { exitCells, evacuated } from "../src/exit";

test("visible exit tiles and map dimensions in old and new recordings", () => {
  expect(
    exitCells({ size: [823, 823], evacuationCells: [[411, 409]] }),
  ).toEqual([[411, 409]]);
  const inferred = exitCells({ size: [823, 823] });
  expect(inferred).toHaveLength(25);
  expect(inferred).toContainEqual([409, 409]);
  expect(inferred).toContainEqual([413, 413]);
  expect(exitCells({ size: [911, 801] })).toContainEqual([455, 400]);
  expect(exitCells({})).toContainEqual([450, 450]);
});

test("18538 turn 685: the surviving move ends in the exit after vision is lost", () => {
  const s = { size: [823, 823], mice: [] };
  const move = {
    mouseId: "158969ae",
    action: "move",
    completed: true,
    alive: true,
    position: [412, 409],
  };
  expect(evacuated(s, move)).toBe(true);
  expect(evacuated({ ...s, mice: [{ id: move.mouseId }] }, move)).toBe(false);
  expect(evacuated(s, { ...move, position: [412, 408] })).toBe(false);
  expect(evacuated(s, { ...move, reason: "recalled" })).toBe(false);
  expect(evacuated(s, { ...move, alive: false })).toBe(false);
});
