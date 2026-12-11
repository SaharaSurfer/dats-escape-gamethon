// Drawing one DatsEscape game state: the squad's merged vision, not a map.
// Cells and walls arrive as seen [x,y] pairs; everything unseen stays dark
// and is never a wall. The arena state names no exit and no team score, so
// none is drawn.
import type { components } from "./game.gen";

export type State = components["schemas"]["dto.PlayerResponse"];

const MOUSE_COLORS = [
  "#4fc3f7",
  "#aed581",
  "#ffb74d",
  "#f06292",
  "#ba68c8",
  "#4db6ac",
  "#fff176",
  "#ff8a65",
  "#9575cd",
  "#a1887f",
];

// Empty lists may be absent from the JSON (the rules say so), so every
// optional array reads through ?? []. Facing is up | down | left | right,
// drawn with screen y growing downward; if the server's y grows upward,
// positions and facings flip together and nothing else changes.
const FACING: Record<string, [number, number]> = {
  up: [0, -1],
  down: [0, 1],
  left: [-1, 0],
  right: [1, 0],
};

const EVENT_COLORS: Record<string, string> = {
  hatch: "#ff5252",
  teleport: "#b388ff",
  ball: "#ff8a80",
};

function label(id: string | undefined): string {
  return id?.match(/(\d+)$/)?.[1] ?? (id ?? "?").slice(0, 2);
}

function color(id: string | undefined): string {
  let h = 0;
  for (const c of id ?? "") h = (h * 31 + c.charCodeAt(0)) % 997;
  return MOUSE_COLORS[h % MOUSE_COLORS.length];
}

function text(
  ctx: CanvasRenderingContext2D,
  s: string,
  x: number,
  y: number,
  size: number,
  fill: string,
): void {
  ctx.fillStyle = fill;
  ctx.font = `${size}px system-ui, sans-serif`;
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillText(s, x, y);
}

// Every [x,y] the state names, for the view's bounding box: the state
// carries no map bounds, so the view zooms to what is visible.
function points(s: State): number[][] {
  const pts: number[][] = [...(s.cells ?? []), ...(s.walls ?? [])];
  for (const p of [
    ...(s.coins ?? []),
    ...(s.cheese ?? []),
    ...(s.boots ?? []),
    ...(s.belts ?? []),
    ...(s.armors ?? []),
    ...(s.caps ?? []),
  ])
    pts.push([p[0], p[1]]);
  for (const b of s.bags ?? []) if (b.position) pts.push(b.position);
  for (const t of s.traps ?? []) if (t.position) pts.push(t.position);
  for (const t of s.trapEvents ?? []) if (t.position) pts.push(t.position);
  for (const m of s.mice ?? []) if (m.position) pts.push(m.position);
  for (const e of s.enemy ?? []) if (e.position) pts.push(e.position);
  return pts;
}

export function draw(canvas: HTMLCanvasElement, raw: unknown): void {
  const s = raw as State;
  const ctx = canvas.getContext("2d")!;
  ctx.fillStyle = "#15151c";
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  const pts = points(s);
  if (pts.length === 0) return;

  const xs = pts.map((p) => p[0]);
  const ys = pts.map((p) => p[1]);
  const w = Math.max(...xs) - Math.min(...xs) + 1;
  const h = Math.max(...ys) - Math.min(...ys) + 1;
  const cell = Math.max(
    4,
    Math.min(64, Math.floor(Math.min(canvas.width / w, canvas.height / h))),
  );
  const ox = (canvas.width - cell * w) / 2 - Math.min(...xs) * cell;
  const oy = (canvas.height - cell * h) / 2 - Math.min(...ys) * cell;
  const cx = (x: number) => ox + (x + 0.5) * cell;
  const cy = (y: number) => oy + (y + 0.5) * cell;

  // Floor and walls: only what the state saw this turn.
  ctx.fillStyle = "#26262e";
  for (const [x, y] of s.cells ?? [])
    ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);
  ctx.fillStyle = "#4a4a56";
  for (const [x, y] of s.walls ?? [])
    ctx.fillRect(ox + x * cell, oy + y * cell, cell, cell);

  // Ground loot: coins and cheese carry an amount, the rest are singletons.
  for (const [x, y, n] of s.coins ?? []) {
    ctx.fillStyle = "#ffd54f";
    ctx.beginPath();
    ctx.arc(cx(x), cy(y), cell * 0.18, 0, Math.PI * 2);
    ctx.fill();
    if (n > 1 && cell >= 18)
      text(ctx, String(n), cx(x), cy(y) + cell * 0.32, cell * 0.28, "#ffd54f");
  }
  for (const [x, y, n] of s.cheese ?? []) {
    const r = cell * 0.26;
    ctx.fillStyle = "#fff3c4";
    ctx.beginPath();
    ctx.moveTo(cx(x) - r, cy(y) + r * 0.7);
    ctx.lineTo(cx(x) + r, cy(y) + r * 0.7);
    ctx.lineTo(cx(x), cy(y) - r);
    ctx.fill();
    if (n > 1 && cell >= 18)
      text(ctx, String(n), cx(x), cy(y) + cell * 0.34, cell * 0.28, "#fff3c4");
  }
  const item = (p: number[] | undefined, fill: string, glyph: string) => {
    if (!p) return;
    const r = cell * 0.22;
    ctx.fillStyle = fill;
    ctx.fillRect(cx(p[0]) - r, cy(p[1]) - r, r * 2, r * 2);
    if (cell >= 18) text(ctx, glyph, cx(p[0]), cy(p[1]), cell * 0.26, "#111");
  };
  for (const p of s.boots ?? []) item(p, "#64b5f6", "bo");
  for (const p of s.belts ?? []) item(p, "#ffb74d", "be");
  for (const p of s.armors ?? []) item(p, "#cfd8dc", "ar");
  for (const p of s.caps ?? []) item(p, "#b388ff", "ca");
  for (const b of s.bags ?? []) item(b.position, "#8d6e63", "?");

  // Traps: visible rolling balls; last turn's events ring their cell.
  for (const t of s.traps ?? []) {
    if (!t.position) continue;
    const [x, y] = t.position;
    ctx.beginPath();
    ctx.arc(cx(x), cy(y), cell * 0.3, 0, Math.PI * 2);
    if (t.active) {
      ctx.fillStyle = "#bdbdbd";
      ctx.fill();
    } else {
      ctx.strokeStyle = "#bdbdbd";
      ctx.lineWidth = 2;
      ctx.stroke();
    }
    const [fx, fy] = FACING[t.facing ?? ""] ?? [0, 0];
    if (fx || fy) {
      ctx.strokeStyle = "#616161";
      ctx.lineWidth = Math.max(2, cell * 0.08);
      ctx.beginPath();
      ctx.moveTo(cx(x), cy(y));
      ctx.lineTo(cx(x) + fx * cell * 0.45, cy(y) + fy * cell * 0.45);
      ctx.stroke();
    }
  }
  for (const t of s.trapEvents ?? []) {
    if (!t.position) continue;
    const [x, y] = t.position;
    ctx.strokeStyle = EVENT_COLORS[t.type ?? ""] ?? "#ff5252";
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.arc(cx(x), cy(y), cell * 0.45, 0, Math.PI * 2);
    ctx.stroke();
  }

  // The squad and the enemies it sees: body, facing, health, label.
  const unit = (
    m: { position?: number[]; facing?: string; hp?: number },
    main: string,
    name?: string,
  ) => {
    if (!m.position) return;
    const [x, y] = m.position;
    const r = cell * 0.32;
    ctx.fillStyle = main;
    ctx.beginPath();
    ctx.arc(cx(x), cy(y), r, 0, Math.PI * 2);
    ctx.fill();
    const [fx, fy] = FACING[m.facing ?? ""] ?? [0, 0];
    if (fx || fy) {
      ctx.strokeStyle = "#111";
      ctx.lineWidth = Math.max(2, cell * 0.1);
      ctx.beginPath();
      ctx.moveTo(cx(x), cy(y));
      ctx.lineTo(cx(x) + fx * r, cy(y) + fy * r);
      ctx.stroke();
    }
    if (m.hp !== undefined) {
      const frac = Math.max(0, Math.min(1, m.hp / 100));
      ctx.fillStyle = "#333";
      ctx.fillRect(
        cx(x) - cell * 0.4,
        cy(y) - cell * 0.52,
        cell * 0.8,
        cell * 0.1,
      );
      ctx.fillStyle =
        frac > 0.5 ? "#66d17a" : frac > 0.25 ? "#e2b344" : "#d16060";
      ctx.fillRect(
        cx(x) - cell * 0.4,
        cy(y) - cell * 0.52,
        cell * 0.8 * frac,
        cell * 0.1,
      );
    }
    if (name && cell >= 20)
      text(ctx, name, cx(x), cy(y) + cell * 0.44, cell * 0.26, "#ddd");
  };
  for (const m of s.mice ?? []) unit(m, color(m.id), label(m.id));
  for (const e of s.enemy ?? []) unit(e, "#ef5350");
}

// The arena state carries no team score: evacuated mice simply leave mice[]
// with their coins. Nothing to read here until a score source exists.
export function score(_raw: unknown): undefined {
  return undefined;
}
