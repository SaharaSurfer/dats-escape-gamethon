import type { State } from "./draw";

export function mapCentre(s: State): number[] {
  return s.size?.length === 2
    ? s.size.map((n) => Math.floor((n - 1) / 2))
    : [450, 450]; // Historical recordings without arena dimensions.
}

// How far past the outer corridor's centreline the map reaches: the spawn
// rooms and half a cell of air. In six recordings of 19 December 2026 no
// seen cell reached further than 13 cells past it.
export const RIM_PAST_OUTER = 13.5;

// How far past the outer corridor's centreline its outer wall reaches;
// only the spawn rooms lie further out. In rounds 19039 and 19041 the
// furthest seen cell outside the spawn sectors lay 2.3–3.9 cells past it.
export const WALL_PAST_OUTER = 4;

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
