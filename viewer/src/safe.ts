// The safe-cell layer: the model's hatch-risk class per cell. Each turn
// carries the cells whose class changed, or the whole layer when `full`
// is set (contracts.SafeCells), so a frame's layer is the last full set
// before it with every later change applied.
import {
  ClassNearLane,
  ClassNearTrap,
  ClassSuspectBag,
  ClassTrapRing,
  ClassWalked,
  type Turn,
} from "./contracts.gen";

// Fill colours and legend labels by class: greens for safe from hatches,
// orange and yellow for risk. Both "within 2" classes share one entry, and
// a class without an entry (loot) is not tinted.
const nearTrap = { color: "#26a69a", label: "До 2 от ловушки или линии шара" };
export const SAFE_CLASSES: Record<number, { color: string; label: string }> = {
  [ClassWalked]: { color: "#2e7d32", label: "Пройдено" },
  [ClassNearTrap]: nearTrap,
  [ClassNearLane]: nearTrap,
  [ClassSuspectBag]: { color: "#ff7043", label: "Мешок: возможно, на люке" },
  [ClassTrapRing]: { color: "#fdd835", label: "Ровно 3 от ловушки: риск выше" },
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
