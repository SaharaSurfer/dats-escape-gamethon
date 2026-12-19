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

// The layer at frame `index`, keyed "x,y". Empty when no frame up to it
// carries a full set (a recording older than the layer).
export function safeAt(turns: Turn[], index: number): Map<string, number> {
  let start = index;
  while (start >= 0 && !turns[start]?.safe?.full) start--;
  const out = new Map<string, number>();
  if (start < 0) return out;
  for (let i = start; i <= index; i++) {
    for (const [x, y, k] of turns[i].safe?.cells ?? []) {
      if (k) out.set(`${x},${y}`, k);
      else out.delete(`${x},${y}`);
    }
  }
  return out;
}
