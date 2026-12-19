// The safe-cell layer: the model's hatch-risk class per cell. Each turn
// carries the cells whose class changed, or the whole layer when `full`
// is set (contracts.SafeCells), so a frame's layer is the last full set
// before it with every later change applied.
import {
  ClassNearLane,
  ClassNearTrap,
  ClassTrapRing,
  ClassWalked,
  type Turn,
} from "./contracts.gen";
import { NEXT_COLOR } from "./lanes";

// Fill colours by class: greens for safe from hatches, yellow for risk
// (the yellow of a ball's next sweep, lanes.ts: one legend entry for both).
// Both "within 2" classes share one colour, and a class without one (a
// suspect bag, loot) is not tinted.
export const SAFE_COLORS: Record<number, string> = {
  [ClassWalked]: "#2e7d32",
  [ClassNearTrap]: "#26a69a",
  [ClassNearLane]: "#26a69a",
  [ClassTrapRing]: NEXT_COLOR,
};

// The layer last built: for frame `last` of `recording`, or for none when
// `last` is -1. A rebuild from the last full set takes a frame's budget
// late in a round, so stepping forward applies only the frames between.
let recording: Turn[] | undefined;
let last = -1;
let layer = new Map<string, number>();

// The layer at frame `index`, keyed "x,y". Empty when no frame up to it
// carries a full set (a recording older than the layer). The map is shared
// with later calls, which change it: callers only read it.
export function safeAt(turns: Turn[], index: number): Map<string, number> {
  if (recording !== turns || index < last) {
    recording = turns;
    last = -1;
    layer = new Map();
  }
  let start = index;
  while (start > last && !turns[start]?.safe?.full) start--;
  if (start > last) {
    layer = new Map();
    last = start - 1;
  } else if (last < 0) return layer;
  for (let i = last + 1; i <= index; i++) {
    for (const [x, y, k] of turns[i].safe?.cells ?? []) {
      if (k) layer.set(`${x},${y}`, k);
      else layer.delete(`${x},${y}`);
    }
  }
  last = index;
  return layer;
}
