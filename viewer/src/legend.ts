// The map's legend names the marks a newcomer could not guess: a wall, a
// mouse, the exit and an attack arrow explain themselves. The list is
// fixed, the same whatever the shown frame draws, so it never shifts
// during a round. Each row is its swatches (CSS classes in style.css, or a
// tint's colour) and a label naming them in the same order.
import { NEXT_COLOR, NOW_COLOR } from "./lanes";
import { SAFE_COLORS } from "./safe";
import { ClassNearTrap, ClassWalked } from "./contracts.gen";

// A swatch: class names after "sw", or a tint's colour, shown as the map
// shows it: over the floor's stone.
type Swatch = string | { colour: string };

const tint = (colour: string): Swatch => ({ colour });
// The lit floor of terrain.ts, under a tint.
const FLOOR = "#41352a";

// Two columns (style.css): the marks, then the cell tints.
const rows: [Swatch[], string][] = [
  [["hatch"], "Hatch"],
  [["teleport"], "Teleport"],
  [["landing"], "Teleport landing"],
  [["lane"], "Ball lane"],
  [["hit-lane"], "Possible ball lane"],
  [["ball-dark"], "Ball out of sight"],
  [["death"], "Dead mouse"],
  [["kill"], "Enemy killed"],
  [["ghost"], "Enemy lost from sight"],
  [[tint(NOW_COLOR)], "Ball this turn"],
  [[tint(NEXT_COLOR)], "Danger"],
  [[tint(SAFE_COLORS[ClassWalked])], "Walked"],
  [[tint(SAFE_COLORS[ClassNearTrap])], "No hatches"],
  [["belief floor"], "Forecast: passage"],
  [["belief toss"], "Forecast: unclear"],
  [["belief wall"], "Forecast: wall"],
];

// Fills the legend's list, once.
export function fillLegend(list: HTMLElement): void {
  list.replaceChildren(
    ...rows.map(([swatches, label]) => {
      const row = document.createElement("li");
      const marks = document.createElement("span");
      marks.className = "marks";
      for (const s of swatches) {
        const i = document.createElement("i");
        if (typeof s === "string") i.className = "sw " + s;
        else {
          i.className = "sw";
          i.style.background = `linear-gradient(${s.colour}73, ${s.colour}73), ${FLOOR}`;
        }
        marks.append(i);
      }
      row.append(marks, label);
      return row;
    }),
  );
}
