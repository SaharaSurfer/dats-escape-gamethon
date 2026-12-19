// The maze's stone: a floor of warm brown flagstones, one slab a cell, and
// raised walls of cool grey cobbles in dark mortar, so the two differ in
// hue, in lightness and in pattern. Both are lit from the
// top left, so a wall carries a bright rim there and throws a shadow onto
// the floor below and to the right of it. A cell the squad sees this turn
// is torch-lit; a remembered one is the same stone, darker. Each tile
// paints only inside its own cell, so the tiles draw in any order. Detail
// arrives with the zoom: flat stone first, then rims and shadows, then
// joints, then grit.
import { FLAT_BELOW, parse } from "./flat";

export type Kind = "floor" | "wall" | "spawn";

export interface Tiles {
  cell: number;
  ox: number;
  oy: number;
  // What the squad knows of a cell, undefined in fog.
  kindAt: (x: number, y: number) => Kind | undefined;
}

// Four shades of each stone, so neighbouring tiles differ a little, each
// also as 0xRRGGBB for the flat layers (flat.ts).
const shades = (h: number, s: number, l: number) =>
  [-1.6, -0.5, 0.6, 1.7].map((d) => {
    const css = `hsl(${h} ${s}% ${l + d}%)`;
    return { css, rgb: parse(css).rgb };
  });
const STONE: Record<
  Kind,
  Record<"lit" | "dim", { css: string; rgb: number }[]>
> = {
  // A remembered wall stays lighter than a lit floor, so the two never
  // read as each other.
  floor: { lit: shades(27, 22, 21), dim: shades(25, 16, 12.5) },
  wall: { lit: shades(214, 10, 54), dim: shades(216, 9, 35) },
  // A spawn is a nest off limits from outside: the floor, tinted violet.
  spawn: { lit: shades(264, 30, 34), dim: shades(264, 28, 24) },
};

// A stable pseudo-random number per cell: the same tile looks the same on
// every frame and at every zoom.
function hash(x: number, y: number): number {
  let h = (Math.imul(x, 73856093) ^ Math.imul(y, 19349663)) >>> 0;
  h = Math.imul(h ^ (h >>> 13), 0x5bd1e995) >>> 0;
  return (h ^ (h >>> 15)) >>> 0;
}

// The flat colour of a tile, 0xRRGGBB: all a tile shows below FLAT_BELOW.
export function stoneRgb(kind: Kind, lit: boolean, x: number, y: number) {
  return STONE[kind][lit ? "lit" : "dim"][hash(x, y) & 3].rgb;
}

export function drawTile(
  ctx: CanvasRenderingContext2D,
  t: Tiles,
  x: number,
  y: number,
  kind: Kind,
  lit: boolean,
): void {
  const { cell } = t;
  const px = t.ox + x * cell;
  const py = t.oy + y * cell;
  const h = hash(x, y);
  ctx.fillStyle = STONE[kind][lit ? "lit" : "dim"][h & 3].css;
  ctx.fillRect(px, py, cell, cell);
  if (cell < FLAT_BELOW) return;

  const wall = (dx: number, dy: number) => t.kindAt(x + dx, y + dy) === "wall";
  const line = Math.max(1, cell * 0.045);
  if (kind === "wall") {
    // The block's top: a bright rim on the lit edges, a dark one opposite,
    // wherever the wall ends there.
    const rim = Math.max(1, cell * 0.11);
    const north = wall(0, -1),
      west = wall(-1, 0),
      south = wall(0, 1),
      east = wall(1, 0);
    if (cell >= 14) {
      // Cobbles set in dark mortar: three uneven rows of two or three
      // rounded stones, each its own shade.
      ctx.fillStyle = "rgba(0,0,0,0.5)";
      ctx.fillRect(px, py, cell, cell);
      const shade = STONE.wall[lit ? "lit" : "dim"];
      const gap = Math.max(0.6, cell * 0.03);
      // Where a row or a stone ends, as a share of the cell: near i/n,
      // pushed off it by the hash.
      const cut = (i: number, n: number, bits: number) =>
        i === 0 || i === n ? i / n : (i + ((bits & 7) - 3.5) * 0.07) / n;
      for (let r = 0; r < 3; r++) {
        const top = cut(r, 3, h >>> (r * 3)),
          bottom = cut(r + 1, 3, h >>> (r * 3 + 3));
        const g = hash(x * 5 + r, y * 7 - r);
        const n = 2 + (g & 1);
        for (let i = 0; i < n; i++) {
          const left = cut(i, n, g >>> (i * 3 + 1)),
            right = cut(i + 1, n, g >>> (i * 3 + 4));
          const w = (right - left) * cell - gap * 2,
            hgt = (bottom - top) * cell - gap * 2;
          ctx.fillStyle = shade[(g >>> (i * 2 + 12)) & 3].css;
          ctx.beginPath();
          ctx.roundRect(
            px + left * cell + gap,
            py + top * cell + gap,
            w,
            hgt,
            Math.min(w, hgt) * 0.42,
          );
          ctx.fill();
        }
      }
    }
    ctx.fillStyle = "rgba(255,255,255,0.17)";
    if (!north) ctx.fillRect(px, py, cell, rim);
    if (!west) ctx.fillRect(px, py, rim, cell);
    ctx.fillStyle = "rgba(0,0,0,0.34)";
    if (!south) ctx.fillRect(px, py + cell - rim * 1.3, cell, rim * 1.3);
    if (!east) ctx.fillRect(px + cell - rim * 1.3, py, rim * 1.3, cell);
    return;
  }

  if (cell >= 14) {
    // Grout around the flagstone; one in five is cracked across.
    ctx.fillStyle = "rgba(0,0,0,0.3)";
    ctx.fillRect(px + cell - line, py, line, cell);
    ctx.fillRect(px, py + cell - line, cell, line);
    if (h % 5 === 0) {
      const at = (n: number) => 0.2 + ((h >>> n) % 60) / 100;
      ctx.strokeStyle = "rgba(0,0,0,0.28)";
      ctx.lineWidth = line * 0.8;
      ctx.beginPath();
      ctx.moveTo(px, py + cell * at(4));
      ctx.lineTo(px + cell * at(10), py + cell * at(16));
      ctx.lineTo(px + cell * at(22), py + cell);
      ctx.stroke();
    }
  }
  if (cell >= 26) {
    // Grit: a few specks, light and dark.
    for (let i = 0; i < 3; i++) {
      const g = hash(x * 3 + i, y * 3 - i);
      ctx.fillStyle = g & 1 ? "rgba(255,255,255,0.07)" : "rgba(0,0,0,0.2)";
      const r = cell * (0.02 + ((g >>> 3) % 3) * 0.012);
      ctx.fillRect(
        px + cell * (0.12 + ((g >>> 6) % 76) / 100),
        py + cell * (0.12 + ((g >>> 14) % 76) / 100),
        r * 2,
        r * 2,
      );
    }
  }
  // The shadow of a wall above or to the left, falling in two steps.
  const north = wall(0, -1),
    west = wall(-1, 0);
  if (!north && !west) {
    // A wall's corner still throws its tip of shadow.
    if (wall(-1, -1)) {
      ctx.fillStyle = "rgba(0,0,0,0.22)";
      ctx.beginPath();
      ctx.moveTo(px, py);
      ctx.lineTo(px + cell * 0.34, py);
      ctx.lineTo(px, py + cell * 0.34);
      ctx.fill();
    }
    return;
  }
  for (const [reach, alpha] of [
    [0.34, 0.2],
    [0.16, 0.24],
  ]) {
    ctx.fillStyle = `rgba(0,0,0,${alpha})`;
    if (north) ctx.fillRect(px, py, cell, cell * reach);
    if (west)
      ctx.fillRect(
        px,
        py + (north ? cell * reach : 0),
        cell * reach,
        cell * (north ? 1 - reach : 1),
      );
  }
}
