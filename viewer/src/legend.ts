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
  [["hatch"], "Люк"],
  [["teleport"], "Телепорт"],
  [["landing"], "Куда выбросил телепорт"],
  [["lane"], "Линия шара"],
  [["hit-lane"], "Возможная линия шара"],
  [["ball-dark"], "Шар вне видимости"],
  [["death"], "Погибшая мышь"],
  [["kill"], "Враг убит"],
  [["ghost"], "Враг пропал из виду"],
  [[tint(NOW_COLOR)], "Шар в этом ходу"],
  [[tint(NEXT_COLOR)], "Опасно"],
  [[tint(SAFE_COLORS[ClassWalked])], "Пройдено"],
  [[tint(SAFE_COLORS[ClassNearTrap])], "Люков нет"],
  [["belief floor"], "Прогноз: проход"],
  [["belief toss"], "Прогноз: неясно"],
  [["belief wall"], "Прогноз: стена"],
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
