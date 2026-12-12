import { mapCentre } from "./map-geometry";
import type { State } from "./draw";

const radius = 2;

export function exitCells(s: State): number[][] {
  if (s.evacuationCells?.length) return s.evacuationCells;
  const [x, y] = mapCentre(s);
  const cells: number[][] = [];
  for (let dx = -radius; dx <= radius; dx++)
    for (let dy = -radius; dy <= radius; dy++) cells.push([x + dx, y + dy]);
  return cells;
}

export function evacuated(
  s: State,
  r: NonNullable<State["moves"]>[number],
): boolean {
  if (
    !r.mouseId ||
    !r.alive ||
    !r.position ||
    r.reason === "dead" ||
    r.action === "recall" ||
    r.reason === "recalled" ||
    s.mice?.some((m) => m.id === r.mouseId)
  )
    return false;
  const [x, y] = r.position;
  if (s.evacuationCells?.some(([ex, ey]) => ex === x && ey === y)) return true;
  // Other mice can see only part of the exit after this mouse has left.
  const [cx, cy] = mapCentre(s);
  return Math.abs(x - cx) <= radius && Math.abs(y - cy) <= radius;
}
