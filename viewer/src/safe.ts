// The safe-cell layer: the model's hatch-risk class per cell. Each turn
// carries the cells whose class changed, or the whole layer when `full`
// is set (contracts.SafeCells), so a frame's layer is the last full set
// before it with every later change applied.
import {
  ClassLoot,
  ClassNearLane,
  ClassNearTrap,
  ClassSuspectBag,
  ClassTrapRing,
  ClassWalked,
  type Turn,
} from "./contracts.gen";

// Fill colours and legend labels by class: greens for safe from hatches,
// orange and red for risk.
export const SAFE_CLASSES: Record<number, { color: string; label: string }> = {
  [ClassWalked]: { color: "#2e7d32", label: "Пройдено" },
  [ClassNearTrap]: { color: "#26a69a", label: "До 2 от люка или телепорта" },
  [ClassNearLane]: { color: "#7cb342", label: "До 2 от линии шара" },
  [ClassLoot]: { color: "#c0ca33", label: "Монета или сыр: люк редко" },
  [ClassSuspectBag]: { color: "#ff7043", label: "Мешок: возможно, на люке" },
  [ClassTrapRing]: { color: "#e53935", label: "Ровно 3 от ловушки: риск выше" },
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
