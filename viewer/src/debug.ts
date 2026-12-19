// The planner's debug output beyond the note. The seam (docs/ZONES.md)
// promises a game-agnostic field, `marks` (a position in the game's
// coordinates, a second one for an arrow, a shape, a colour and a label).
// The Go type does not live in contracts/ yet, so this reads the JSON
// defensively: unknown fields are ignored and bad values fall back to a
// default drawing.
// TODO(contracts): switch to the generated Debug type once the bot lands
// marks in contracts/recording.go.

export interface Mark {
  position?: number[];
  to?: number[];
  shape?: string;
  colour?: string;
  color?: string; // alias, in case the planner spells it en-US
  label?: string;
}

const isCell = (v: unknown): v is number[] =>
  Array.isArray(v) &&
  v.length >= 2 &&
  Number.isFinite(v[0]) &&
  Number.isFinite(v[1]);

export function waypointResult(debug: unknown): string {
  const note = (debug as { note?: unknown } | null)?.note;
  if (typeof note !== "string") return "";
  const result = /^waypoint \[(-?\d+),\s*(-?\d+)\] (.+)$/m.exec(note);
  if (!result) return "";
  const [, x, y, reason] = result;
  const point = `(${x}, ${y})`;
  if (reason.startsWith("served:")) {
    const status = reason.includes("the squad did not close up")
      ? `Время сбора у телепорта ${point} истекло.`
      : `Отряд прошёл через телепорт ${point}.`;
    return `${status} Приказ действует для следующих отрядов.`;
  }
  if (reason === "reached") return `Отряд у точки ${point}. Приказ выполнен.`;
  if (reason.startsWith("reached:"))
    return `Мышь дошла до ${point}. Время сбора истекло.`;
  if (reason.includes("no known way"))
    return `Не найден проход к ${point}. Приказ снят.`;
  return `Приказ двигаться к ${point} снят.`;
}

export function marksOf(debug: unknown): Mark[] {
  const raw = (debug as { marks?: unknown } | null)?.marks;
  if (!Array.isArray(raw)) return [];
  return raw.filter(
    (m): m is Mark => !!m && typeof m === "object" && isCell(m.position),
  );
}
