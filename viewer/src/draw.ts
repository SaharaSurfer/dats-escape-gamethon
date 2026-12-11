// Drawing one game state: an isometric view of the map cube. Specific to the
// game.
import type { components } from "./game.gen";

export type State = components["schemas"]["dto.MoveResponse"];

// 2:1 isometric projection: u right, v down (canvas axes), z up on screen.
// C30 is the horizontal cos; ZSTEP is the cube height per z level in cell
// widths, so the painter's order (x + y + C30 * z, ascending) hides exactly
// the faces a camera from the (+x, +y, +z) octant cannot see.
const C30 = Math.cos(Math.PI / 6);
const S30 = 0.5;
const ZSTEP = 2 / Math.sqrt(3);

// One drawn cell: cube centred in the cell, `size` in cell widths.
type Cube = { x: number; y: number; z: number; color: RGB; size: number };
type RGB = [number, number, number];

type Proj = (x: number, y: number, z: number) => [number, number];

function shade(c: RGB, f: number): string {
  const ch = (v: number) => Math.min(255, Math.round(v * f));
  return `rgb(${ch(c[0])},${ch(c[1])},${ch(c[2])})`;
}

function cube(ctx: CanvasRenderingContext2D, px: Proj, c: Cube): void {
  const cx = c.x + 0.5;
  const cy = c.y + 0.5;
  const cz = c.z + 0.5;
  const r = c.size / 2;
  const face = (corners: [number, number, number][], color: string): void => {
    ctx.beginPath();
    corners.forEach(([dx, dy, dz], i) => {
      const [u, v] = px(cx + dx, cy + dy, cz + dz);
      if (i) ctx.lineTo(u, v);
      else ctx.moveTo(u, v);
    });
    ctx.closePath();
    ctx.fillStyle = color;
    ctx.fill();
  };
  // Top and the two camera-facing sides; shading fakes the lighting.
  face(
    [
      [-r, -r, r],
      [r, -r, r],
      [r, r, r],
      [-r, r, r],
    ],
    shade(c.color, 1.2),
  );
  face(
    [
      [r, -r, r],
      [r, r, r],
      [r, r, -r],
      [r, -r, -r],
    ],
    shade(c.color, 0.75),
  );
  face(
    [
      [-r, r, r],
      [r, r, r],
      [r, r, -r],
      [-r, r, -r],
    ],
    shade(c.color, 0.55),
  );
}

const MINE: RGB[] = [
  [34, 197, 94],
  [6, 182, 212],
  [234, 179, 8],
  [244, 114, 182],
  [163, 230, 53],
  [56, 189, 248],
];
const FOE: RGB[] = [
  [239, 68, 68],
  [251, 113, 133],
  [225, 29, 72],
  [190, 18, 60],
];
const GOLDEN: RGB = [251, 191, 36];
const SUSPICIOUS: RGB = [192, 132, 252];
const ORDINARY: RGB = [251, 146, 60];
const FENCE: RGB = [100, 116, 139];

export function draw(canvas: HTMLCanvasElement, raw: unknown): void {
  const st: State | undefined = raw as State | undefined;
  const ctx = canvas.getContext("2d")!;
  ctx.fillStyle = "#15171c";
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  const [mx = 0, my = 0, mz = 0] = st?.mapSize ?? [];
  if (!mx || !my || !mz) return;

  // Fit the cube's projection into the canvas with a small margin.
  const w = Math.min(
    (canvas.width * 0.94) / (mx + my),
    (canvas.height * 0.94) / ((mx + my) * S30 + mz * ZSTEP),
  );
  const h = w * ZSTEP;
  const ox = canvas.width / 2 - ((mx - my) / 2) * w;
  const oy = canvas.height / 2 - ((mx + my) * S30 * w - mz * h) / 2;
  const px: Proj = (x, y, z) => [
    ox + (x - y) * w,
    oy + (x + y) * S30 * w - z * h,
  ];

  const poly = (pts: [number, number, number][], fill: string): void => {
    ctx.beginPath();
    pts.forEach(([x, y, z], i) => {
      const [u, v] = px(x, y, z);
      if (i) ctx.lineTo(u, v);
      else ctx.moveTo(u, v);
    });
    ctx.closePath();
    ctx.fillStyle = fill;
    ctx.fill();
    ctx.strokeStyle = "rgba(255,255,255,0.10)";
    ctx.lineWidth = 1;
    ctx.stroke();
  };

  // The room: floor and the two far walls.
  poly(
    [
      [0, 0, 0],
      [mx, 0, 0],
      [mx, my, 0],
      [0, my, 0],
    ],
    "rgba(255,255,255,0.04)",
  );
  poly(
    [
      [0, 0, 0],
      [0, my, 0],
      [0, my, mz],
      [0, 0, mz],
    ],
    "rgba(255,255,255,0.03)",
  );
  poly(
    [
      [0, 0, 0],
      [mx, 0, 0],
      [mx, 0, mz],
      [0, 0, mz],
    ],
    "rgba(255,255,255,0.03)",
  );

  // Grid every 10 cells; the 30-cell visibility sector lines brighter.
  const line = (
    a: [number, number, number],
    b: [number, number, number],
    sector: boolean,
  ): void => {
    const [u1, v1] = px(...a);
    const [u2, v2] = px(...b);
    ctx.strokeStyle = sector
      ? "rgba(255,255,255,0.22)"
      : "rgba(255,255,255,0.08)";
    ctx.beginPath();
    ctx.moveTo(u1, v1);
    ctx.lineTo(u2, v2);
    ctx.stroke();
  };
  const sector = 30;
  for (let x = 0; x <= mx; x += 10) {
    line([x, 0, 0], [x, my, 0], x % sector === 0);
    line([x, 0, 0], [x, 0, mz], x % sector === 0);
  }
  for (let y = 0; y <= my; y += 10) {
    line([0, y, 0], [mx, y, 0], y % sector === 0);
    line([0, y, 0], [0, y, mz], y % sector === 0);
  }
  for (let z = 0; z <= mz; z += 10) {
    line([0, 0, z], [mx, 0, z], z % sector === 0);
    line([0, 0, z], [0, my, z], z % sector === 0);
  }

  // Axis markers at the origin corner: x red, y green, z blue.
  const axis = (
    a: [number, number, number],
    b: [number, number, number],
    color: string,
  ): void => {
    const [u1, v1] = px(...a);
    const [u2, v2] = px(...b);
    ctx.strokeStyle = color;
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(u1, v1);
    ctx.lineTo(u2, v2);
    ctx.stroke();
  };
  axis([0, 0, 0], [Math.min(15, mx), 0, 0], "#ef4444");
  axis([0, 0, 0], [0, Math.min(15, my), 0], "#22c55e");
  axis([0, 0, 0], [0, 0, Math.min(15, mz)], "#3b82f6");

  const cubes: Cube[] = [];
  const add = (c: number[] | undefined, color: RGB, size: number): void => {
    if (c && c.length >= 3)
      cubes.push({ x: c[0], y: c[1], z: c[2], color, size });
  };

  for (const f of st?.fences ?? []) add(f, FENCE, 1);

  // Food: golden and suspicious come named in specialFood, the rest are
  // ordinary mandarins.
  const golden = new Set<string>();
  const suspicious = new Set<string>();
  for (const c of st?.specialFood?.golden ?? []) golden.add(`${c}`);
  for (const c of st?.specialFood?.suspicious ?? []) suspicious.add(`${c}`);
  for (const f of st?.food ?? []) {
    const key = `${f.c}`;
    const color = golden.has(key)
      ? GOLDEN
      : suspicious.has(key)
        ? SUSPICIOUS
        : ORDINARY;
    add(f.c, color, 0.5);
  }

  // Our snakes get the palette by index; enemies are red shades. A dead
  // snake is off the map until it revives.
  const snakeCubes = (
    snakes: State["snakes"],
    palette: RGB[],
    bodySize: number,
  ): void => {
    for (const [i, s] of (snakes ?? []).entries()) {
      if (s?.status !== "alive") continue;
      const color = palette[i % palette.length];
      const geo = s.geometry ?? [];
      geo.forEach((c, j) =>
        add(c, j ? color : shadeBright(color), j ? bodySize : 1),
      );
      // A white speck one cell ahead marks where the head is heading.
      const [dx = 0, dy = 0, dz = 0] = s.direction ?? [];
      const head = geo[0];
      if ((dx || dy || dz) && head)
        add([head[0] + dx, head[1] + dy, head[2] + dz], [248, 250, 252], 0.35);
    }
  };
  snakeCubes(st?.snakes, MINE, 0.82);
  snakeCubes(st?.enemies, FOE, 0.82);

  cubes.sort((a, b) => a.x + a.y + C30 * a.z - (b.x + b.y + C30 * b.z));
  for (const c of cubes) cube(ctx, px, c);
}

// The head reads only when brighter, not shifted toward white by multiply.
function shadeBright(c: RGB): RGB {
  return [
    Math.min(255, Math.round(c[0] * 0.5 + 160)),
    Math.min(255, Math.round(c[1] * 0.5 + 160)),
    Math.min(255, Math.round(c[2] * 0.5 + 160)),
  ];
}

export function score(raw: unknown): number | undefined {
  return (raw as State | undefined)?.points;
}
