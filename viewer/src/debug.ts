// The planner's debug output beyond the note. The seam (docs/ZONES.md)
// promises two game-agnostic fields: `marks` (a position in the game's
// coordinates, a second one for an arrow, a shape, a colour and a label)
// and `hud` (key and value lines). The Go type does not live in contracts/
// yet, so this reads the JSON defensively: unknown fields are ignored and
// bad values fall back to a default drawing.
// TODO(contracts): switch to the generated Debug type once the bot lands
// marks and hud in contracts/recording.go.

export interface Mark {
  position?: number[];
  to?: number[];
  shape?: string;
  colour?: string;
  color?: string; // alias, in case the planner spells it en-US
  label?: string;
}

export interface HudLine {
  key?: string;
  value?: unknown;
}

const isCell = (v: unknown): v is number[] =>
  Array.isArray(v) &&
  v.length >= 2 &&
  Number.isFinite(v[0]) &&
  Number.isFinite(v[1]);

export function marksOf(debug: unknown): Mark[] {
  const raw = (debug as { marks?: unknown } | null)?.marks;
  if (!Array.isArray(raw)) return [];
  return raw.filter(
    (m): m is Mark => !!m && typeof m === "object" && isCell(m.position),
  );
}

export function hudOf(debug: unknown): HudLine[] {
  const raw = (debug as { hud?: unknown } | null)?.hud;
  return Array.isArray(raw)
    ? raw.filter((h): h is HudLine => !!h && typeof h === "object")
    : [];
}
