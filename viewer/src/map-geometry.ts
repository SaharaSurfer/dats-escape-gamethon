import type { State } from "./draw";

export function mapCentre(s: State): number[] {
  return s.size?.length === 2
    ? s.size.map((n) => Math.floor((n - 1) / 2))
    : [450, 450]; // Historical recordings without arena dimensions.
}

// Observed corridor centrelines, calibrated from floor and wall sightings.
// Use the shorter centre-to-edge distance for a rectangular state.
export function ringRadii(s: State) {
  if (
    s.size?.length !== 2 ||
    !s.size.every((n) => Number.isInteger(n) && n > 0)
  )
    return undefined;
  const edge = (Math.min(...s.size) - 1) / 2;
  const outer = edge - 18;
  const inner = (outer + 4) / 2;
  return inner > 0 && inner < outer ? { outer, inner } : undefined;
}
