// The map's backdrop: a stone maze in a clearing of a snowy forest on a
// December night, where a watchman keeps a lodge.
//
// On the map it paints the outside (ground, trails, trees and the rest,
// all standing in the map's own space), the fog (the arena's disc, under
// every seen tile) and the rim (the disc's edge). What moves (animals,
// the watchman, smoke, falling snow) is drawn on a canvas of its own over
// the map, outside the disc only: the map is never redrawn for it and
// nothing drifts over the game.

interface Geo {
  ctx: CanvasRenderingContext2D;
  w: number;
  h: number;
  // The arena's disc in canvas pixels.
  px: number;
  py: number;
  r: number;
  // The map's origin and a cell's size in canvas pixels.
  ox: number;
  oy: number;
  cell: number;
}

function rng(seed: number): () => number {
  let a = seed;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

function hash(x: number, y: number): number {
  let h = (Math.imul(x, 73856093) ^ Math.imul(y, 19349663)) >>> 0;
  h = Math.imul(h ^ (h >>> 13), 0x5bd1e995) >>> 0;
  return ((h ^ (h >>> 15)) >>> 0) / 4294967296;
}

// A seamless pattern tile, built once. `paint` draws at one offset and is
// run at all nine wraps, so shapes crossing an edge continue on the other.
const SIZE = 512;
const tiles = new Map<string, CanvasPattern>();
function fillTile(
  g: Geo,
  id: string,
  base: string,
  paint: (c: CanvasRenderingContext2D) => void,
): void {
  let pattern = tiles.get(id);
  if (!pattern) {
    const cv = document.createElement("canvas");
    cv.width = cv.height = SIZE;
    const c = cv.getContext("2d")!;
    c.fillStyle = base;
    c.fillRect(0, 0, SIZE, SIZE);
    for (const dx of [-SIZE, 0, SIZE])
      for (const dy of [-SIZE, 0, SIZE]) {
        c.save();
        c.translate(dx, dy);
        paint(c);
        c.restore();
      }
    pattern = g.ctx.createPattern(cv, "repeat")!;
    tiles.set(id, pattern);
  }
  pattern.setTransform(new DOMMatrix().translate(g.ox % SIZE, g.oy % SIZE));
  g.ctx.fillStyle = pattern;
  g.ctx.fillRect(0, 0, g.w, g.h);
}

const TAU = Math.PI * 2;

// Soft blobs of one colour, stretched along `angle` by 1/squash: round
// ones are mist, long ones are drifts and wind streaks.
function blobs(
  c: CanvasRenderingContext2D,
  r: () => number,
  n: number,
  rgb: string,
  alpha: number,
  squash = 1,
  angle = 0,
  radius = 60,
): void {
  for (let i = 0; i < n; i++) {
    const rad = radius * (0.5 + r());
    c.save();
    c.translate(r() * SIZE, r() * SIZE);
    c.rotate(angle + (r() - 0.5) * 0.3);
    c.scale(1, squash);
    const grad = c.createRadialGradient(0, 0, 0, 0, 0, rad);
    grad.addColorStop(0, `rgba(${rgb},${alpha})`);
    grad.addColorStop(1, `rgba(${rgb},0)`);
    c.fillStyle = grad;
    c.fillRect(-rad, -rad, rad * 2, rad * 2);
    c.restore();
  }
}

// Tiny glints of light on snow.
function glints(
  c: CanvasRenderingContext2D,
  r: () => number,
  n: number,
  alpha: number,
): void {
  for (let i = 0; i < n; i++) {
    c.fillStyle = `rgba(225,238,255,${alpha * (0.4 + r() * 0.6)})`;
    c.fillRect(r() * SIZE, r() * SIZE, 1.5, 1.5);
  }
}

function ring(g: Geo, k: number, width: number, colour: string): void {
  g.ctx.beginPath();
  g.ctx.arc(g.px, g.py, g.r * k, 0, TAU);
  // Widths grow with the disc, up to a line that stays a line zoomed in.
  g.ctx.lineWidth = Math.min(width, 5);
  g.ctx.strokeStyle = colour;
  g.ctx.stroke();
}

// A glow from the disc's edge outwards, `reach` radii wide but no wider
// than `cap` pixels: a snowbank against the outer wall.
function bank(g: Geo, reach: number, cap: number, alpha: number): void {
  const out = g.r + Math.min(g.r * reach, cap);
  const grad = g.ctx.createRadialGradient(g.px, g.py, g.r, g.px, g.py, out);
  grad.addColorStop(0, `rgba(214,232,255,${alpha})`);
  grad.addColorStop(1, "rgba(214,232,255,0)");
  g.ctx.beginPath();
  g.ctx.arc(g.px, g.py, out, 0, TAU);
  g.ctx.arc(g.px, g.py, g.r, 0, TAU, true);
  g.ctx.fillStyle = grad;
  g.ctx.fill();
}

// ---- The scene: things standing in the map's own space ----------------

type Thing = "fir" | "bare" | "bush" | "rock" | "stump" | "drift" | "earth";
const FLAT: Thing[] = ["earth", "drift"];
const TALL: Thing[] = ["stump", "rock", "bush", "bare", "fir"];
// A thing's radius in cells: the least, and how much more it may have.
const GIRTH: Record<Thing, [number, number]> = {
  fir: [6, 5],
  bare: [6, 4],
  bush: [3, 2],
  rock: [2.5, 2.5],
  stump: [2.5, 1],
  drift: [7, 7],
  earth: [6, 6],
};

interface Scene {
  // The share of the forest's plots each thing takes; the rest is snow.
  mix: Partial<Record<Thing, number>>;
  // Trails trodden from the forest to the wall, by their angle.
  trails?: number[];
  // A trail beaten round the wall.
  ring?: boolean;
  // Lanterns along the trails.
  lanterns?: boolean;
  // Cabins, by their angle.
  cabins?: number[];
}

// The arena's centre and radius in cells.
const centre = (g: Geo) => ({
  mx: (g.px - g.ox) / g.cell,
  my: (g.py - g.oy) / g.cell,
  R: g.r / g.cell,
});
const RING_OUT = 9;
const CABIN_OUT = 46;
// A trail wanders a little on its way out.
const trailAt = (i: number, angle: number, rho: number) =>
  angle + 0.035 * Math.sin(rho / 31 + i * 2);

// Whether a thing of this radius may stand at [rho, phi] from the centre.
function free(s: Scene, R: number, rho: number, phi: number, rad: number) {
  if (rho < R + 2 + rad * 0.7) return false;
  if (s.ring && Math.abs(rho - R - RING_OUT) < 3 + rad * 0.6) return false;
  const near = (angle: number) =>
    Math.abs(Math.atan2(Math.sin(phi - angle), Math.cos(phi - angle))) * rho;
  for (const [i, a] of (s.trails ?? []).entries())
    if (near(trailAt(i, a, rho)) < 3 + rad * 0.6) return false;
  for (const a of s.cabins ?? [])
    if (Math.abs(rho - R - CABIN_OUT) < 22 && near(a) < 24) return false;
  return true;
}

// One thing may stand in each plot of a coarse grid; calls back for those
// on the canvas, with pixels for its place and radius.
const PLOT = 22;
interface Planted {
  kind: Thing;
  // Its place and radius in cells.
  wx: number;
  wy: number;
  rad: number;
  seed: number;
}
// What stands in a plot, if anything.
function planted(
  s: Scene,
  mx: number,
  my: number,
  R: number,
  gx: number,
  gy: number,
): Planted | undefined {
  let pick = hash(gx, gy);
  let kind: Thing | undefined;
  for (const k of [...TALL, ...FLAT]) {
    const share = s.mix[k] ?? 0;
    if (pick < share) {
      kind = k;
      break;
    }
    pick -= share;
  }
  if (!kind) return;
  const wx = (gx + hash(gx + 7, gy)) * PLOT,
    wy = (gy + hash(gx, gy + 13)) * PLOT;
  const rad = GIRTH[kind][0] + GIRTH[kind][1] * hash(gx + 3, gy + 5);
  const rho = Math.hypot(wx - mx, wy - my);
  if (!free(s, R, rho, Math.atan2(wy - my, wx - mx), rad)) return;
  return { kind, wx, wy, rad, seed: hash(gx + 11, gy + 1) };
}

function plots(
  g: Geo,
  s: Scene,
  kinds: Thing[],
  put: (kind: Thing, x: number, y: number, rad: number, seed: number) => void,
): void {
  const { mx, my, R } = centre(g);
  const x0 = Math.floor(-g.ox / g.cell / PLOT) - 1,
    x1 = Math.floor((g.w - g.ox) / g.cell / PLOT) + 1;
  const y0 = Math.floor(-g.oy / g.cell / PLOT) - 1,
    y1 = Math.floor((g.h - g.oy) / g.cell / PLOT) + 1;
  for (let gy = y0; gy <= y1; gy++)
    for (let gx = x0; gx <= x1; gx++) {
      const p = planted(s, mx, my, R, gx, gy);
      if (!p || !kinds.includes(p.kind)) continue;
      put(
        p.kind,
        g.ox + p.wx * g.cell,
        g.oy + p.wy * g.cell,
        p.rad * g.cell,
        p.seed,
      );
    }
}

// A beast's line before anything stands in its way: where it is after s
// cells, in cells from the arena's centre, and the unit vector to its side.
interface Course {
  total: number;
  // Whether it comes round to its start.
  loop: boolean;
  at: (s: number) => [number, number, number, number];
}

// The beast's way round what stands on its course: how far to step aside
// at every STEP cells along it. Each tree, rock and cabin in the way is
// passed on the nearer side, and the beast starts to bear off well before
// it and eases back after, so it never has to dodge.
const STEP = 2;
const detours = new Map<string, Float32Array>();
function detour(
  key: string,
  s: Scene,
  mx: number,
  my: number,
  R: number,
  course: Course,
  room: number,
): Float32Array {
  let aside = detours.get(key);
  if (aside) return aside;
  const n = Math.ceil(course.total / STEP) + 1;
  const line = Array.from({ length: n }, (_, i) =>
    course.at(Math.min(course.total, i * STEP)),
  );
  // What stands along the course: its place and the room it needs.
  const seen = new Set<string>();
  const blocks: number[][] = [];
  for (let i = 0; i < n; i += 4) {
    const gx = Math.floor((line[i][0] + mx) / PLOT),
      gy = Math.floor((line[i][1] + my) / PLOT);
    for (let dy = -1; dy <= 1; dy++)
      for (let dx = -1; dx <= 1; dx++) {
        const plot = `${gx + dx},${gy + dy}`;
        if (seen.has(plot)) continue;
        seen.add(plot);
        const p = planted(s, mx, my, R, gx + dx, gy + dy);
        if (p && TALL.includes(p.kind))
          blocks.push([
            p.wx - mx,
            p.wy - my,
            p.rad * (p.kind === "bare" ? 0.3 : 0.85) + room,
          ]);
      }
  }
  for (const a of s.cabins ?? [])
    blocks.push([
      Math.cos(a) * (R + CABIN_OUT),
      Math.sin(a) * (R + CABIN_OUT),
      14 + room,
    ]);
  aside = new Float32Array(n);
  // Stepping round one thing may lead into the next: look again.
  for (let pass = 0; pass < 3; pass++) {
    const left = new Float32Array(n),
      right = new Float32Array(n);
    let blocked = false;
    for (const [bx, by, reach] of blocks) {
      let gap = Infinity,
        i0 = 0;
      for (let i = 0; i < n; i++) {
        const [x, y, nx, ny] = line[i];
        const d = Math.hypot(x + nx * aside[i] - bx, y + ny * aside[i] - by);
        if (d < gap) {
          gap = d;
          i0 = i;
        }
      }
      if (gap >= reach) continue;
      blocked = true;
      const [x, y, nx, ny] = line[i0];
      // The thing's place to the beast's side: it is passed on the other.
      const off =
        (bx - x - nx * aside[i0]) * nx + (by - y - ny * aside[i0]) * ny;
      const depth = (reach - Math.abs(off)) * 1.1 + 0.5;
      const span = Math.ceil((reach * 2.5 + 10) / STEP);
      for (let k = -span; k <= span; k++) {
        let i = i0 + k;
        if (course.loop) i = ((i % n) + n) % n;
        else if (i < 0 || i >= n) continue;
        const bell = depth * Math.cos(((Math.PI / 2) * k) / span) ** 2;
        const to = off >= 0 ? right : left;
        to[i] = Math.max(to[i], bell);
      }
    }
    if (!blocked) break;
    for (let i = 0; i < n; i++) aside[i] += left[i] - right[i];
  }
  if (detours.size > 200) detours.clear();
  detours.set(key, aside);
  return aside;
}

const SHADE = "rgba(4,10,22,0.35)";
const SNOW = "rgba(226,238,250,0.9)";

// Each thing, lit by a moon at the top left: its shadow falls down and to
// the right, its snow lies up and to the left.
const things: Record<
  Thing,
  (
    c: CanvasRenderingContext2D,
    x: number,
    y: number,
    rad: number,
    seed: number,
  ) => void
> = {
  // A fir from above: four tiers of boughs, each with snow on its
  // moonlit fringe.
  fir(c, x, y, rad, seed) {
    c.fillStyle = SHADE;
    c.beginPath();
    c.ellipse(x + rad * 0.45, y + rad * 0.45, rad, rad * 0.8, 0.8, 0, TAU);
    c.fill();
    const star = (cx: number, cy: number, radius: number, turn: number) => {
      c.beginPath();
      for (let i = 0; i < 18; i++) {
        const a = turn + (i / 18) * TAU;
        const k = i % 2 ? 0.66 : 1;
        c.lineTo(cx + Math.cos(a) * radius * k, cy + Math.sin(a) * radius * k);
      }
      c.fill();
    };
    if (rad < 3.5) {
      c.fillStyle = "#103322";
      star(x, y, rad, seed * TAU);
      c.fillStyle = SNOW;
      c.fillRect(x - rad * 0.35, y - rad * 0.35, rad * 0.5, rad * 0.5);
      return;
    }
    const greens = ["#0b2317", "#113b27", "#185034", "#216542"];
    [1, 0.78, 0.56, 0.32].forEach((tier, i) => {
      const turn = seed * TAU + i * 0.55;
      c.fillStyle = greens[i];
      star(x, y, rad * tier, turn);
      c.fillStyle = SNOW;
      star(x - rad * 0.07, y - rad * 0.07, rad * tier * 0.78, turn + 0.2);
      c.fillStyle = greens[i];
      star(x + rad * 0.02, y + rad * 0.02, rad * tier * 0.7, turn + 0.2);
    });
    c.fillStyle = SNOW;
    c.beginPath();
    c.arc(x, y, Math.max(1, rad * 0.07), 0, TAU);
    c.fill();
  },
  // A leafless tree: branches from the trunk, snow along each.
  bare(c, x, y, rad, seed) {
    if (rad < 4) {
      c.fillStyle = "#3a2e27";
      c.fillRect(x - 1, y - 1, 2, 2);
      return;
    }
    const r = rng(Math.floor(seed * 1e6));
    const lines: number[][] = [];
    for (let i = 0; i < 6; i++) {
      const a = (i / 6) * TAU + r() * 0.6;
      const len = rad * (0.6 + r() * 0.4);
      const ex = x + Math.cos(a) * len,
        ey = y + Math.sin(a) * len;
      lines.push([x, y, ex, ey]);
      for (const at of [0.45, 0.72]) {
        const b = a + (r() < 0.5 ? 0.7 : -0.7);
        const sx = x + Math.cos(a) * len * at,
          sy = y + Math.sin(a) * len * at;
        lines.push([
          sx,
          sy,
          sx + Math.cos(b) * len * 0.35,
          sy + Math.sin(b) * len * 0.35,
        ]);
      }
    }
    const stroke = (dx: number, colour: string, width: number) => {
      c.beginPath();
      for (const [ax, ay, bx, by] of lines) {
        c.moveTo(ax + dx, ay + dx);
        c.lineTo(bx + dx, by + dx);
      }
      c.strokeStyle = colour;
      c.lineWidth = width;
      c.lineCap = "round";
      c.stroke();
    };
    const w = Math.max(1, rad * 0.07);
    stroke(rad * 0.18, "rgba(4,10,22,0.3)", w);
    stroke(0, "#3d3029", w);
    stroke(-w * 0.45, "rgba(226,238,250,0.6)", w * 0.5);
    c.fillStyle = "#2a211c";
    c.beginPath();
    c.arc(x, y, rad * 0.12, 0, TAU);
    c.fill();
  },
  bush(c, x, y, rad, seed) {
    const r = rng(Math.floor(seed * 1e6));
    const lumps = Array.from({ length: 4 }, () => [
      x + (r() - 0.5) * rad,
      y + (r() - 0.5) * rad,
      rad * (0.4 + r() * 0.2),
    ]);
    const all = (dx: number, k: number, colour: string) => {
      c.fillStyle = colour;
      for (const [lx, ly, lr] of lumps) {
        c.beginPath();
        c.arc(lx + dx * rad, ly + dx * rad, lr * k, 0, TAU);
        c.fill();
      }
    };
    all(0.2, 1, SHADE);
    all(0, 1, "#1a3223");
    all(-0.1, 0.62, SNOW);
  },
  rock(c, x, y, rad, seed) {
    const r = rng(Math.floor(seed * 1e6));
    const pts = Array.from({ length: 7 }, (_, i) => {
      const a = (i / 7) * TAU;
      const k = 0.65 + r() * 0.35;
      return [Math.cos(a) * rad * k, Math.sin(a) * rad * k];
    });
    const shape = (dx: number, k: number, colour: string) => {
      c.beginPath();
      for (const [px, py] of pts)
        c.lineTo(x + dx * rad + px * k, y + dx * rad + py * k);
      c.fillStyle = colour;
      c.fill();
    };
    shape(0.25, 1, SHADE);
    shape(0, 1, "#3d444e");
    shape(-0.04, 0.9, "#565f6b");
    shape(-0.16, 0.6, SNOW);
  },
  stump(c, x, y, rad) {
    for (const [dx, k, colour] of [
      [0.3, 1, SHADE],
      [0, 1, "#5b4330"],
      [0, 0.7, "#8a6a48"],
      [-0.2, 0.55, SNOW],
    ] as const) {
      c.fillStyle = colour;
      c.beginPath();
      c.arc(x + dx * rad, y + dx * rad, rad * k, 0, TAU);
      c.fill();
    }
  },
  // A snowdrift: a long mound across the wind, bright on its crest.
  drift(c, x, y, rad, seed) {
    const turn = -0.25 + (seed - 0.5) * 0.5;
    c.fillStyle = "rgba(4,10,22,0.28)";
    c.beginPath();
    c.ellipse(x + rad * 0.1, y + rad * 0.16, rad, rad * 0.3, turn, 0, TAU);
    c.fill();
    c.fillStyle = "rgba(196,216,240,0.5)";
    c.beginPath();
    c.ellipse(x, y, rad, rad * 0.3, turn, 0, TAU);
    c.fill();
    c.fillStyle = "rgba(236,244,255,0.6)";
    c.beginPath();
    c.ellipse(
      x - rad * 0.05,
      y - rad * 0.07,
      rad * 0.8,
      rad * 0.14,
      turn,
      0,
      TAU,
    );
    c.fill();
  },
  // Bare frozen ground where the wind took the snow, with dry grass.
  earth(c, x, y, rad, seed) {
    const r = rng(Math.floor(seed * 1e6));
    c.fillStyle = "rgba(58,48,38,0.5)";
    for (let i = 0; i < 4; i++) {
      c.beginPath();
      c.ellipse(
        x + (r() - 0.5) * rad,
        y + (r() - 0.5) * rad * 0.6,
        rad * (0.4 + r() * 0.4),
        rad * (0.2 + r() * 0.2),
        r() * 0.6 - 0.3,
        0,
        TAU,
      );
      c.fill();
    }
    if (rad < 30) return;
    c.strokeStyle = "rgba(150,140,84,0.7)";
    c.lineWidth = Math.max(1, rad * 0.012);
    c.beginPath();
    for (let i = 0; i < 14; i++) {
      const tx = x + (r() - 0.5) * rad * 1.2,
        ty = y + (r() - 0.5) * rad * 0.6;
      for (const lean of [-0.4, 0, 0.4]) {
        c.moveTo(tx, ty);
        c.lineTo(tx + lean * rad * 0.06, ty - rad * 0.07);
      }
    }
    c.stroke();
  },
};

// A point at [rho, phi] from the arena's centre, in pixels.
function at(g: Geo, rho: number, phi: number): [number, number] {
  return [
    g.px + Math.cos(phi) * rho * g.cell,
    g.py + Math.sin(phi) * rho * g.cell,
  ];
}

function onCanvas(g: Geo, x: number, y: number, pad: number): boolean {
  return x > -pad && y > -pad && x < g.w + pad && y < g.h + pad;
}

// Trodden snow: a dark furrow with earth showing along its middle.
function trails(g: Geo, s: Scene): void {
  const { ctx: c, cell } = g;
  const { R } = centre(g);
  const path = () => {
    c.beginPath();
    if (s.ring) c.arc(g.px, g.py, (R + RING_OUT) * cell, 0, TAU);
    for (const [i, a] of (s.trails ?? []).entries()) {
      for (let rho = R + 1; rho < R + 520; rho += 8) {
        const [x, y] = at(g, rho, trailAt(i, a, rho));
        if (rho === R + 1) c.moveTo(x, y);
        else c.lineTo(x, y);
      }
    }
    // A doorstep trail from each cabin to the ring.
    for (const a of s.cabins ?? []) {
      c.moveTo(...at(g, R + CABIN_OUT - 8, a));
      c.lineTo(...at(g, R + RING_OUT, a));
    }
  };
  c.lineCap = c.lineJoin = "round";
  path();
  c.strokeStyle = "rgba(6,12,24,0.42)";
  c.lineWidth = Math.max(1.5, 3.4 * cell);
  c.stroke();
  path();
  c.strokeStyle = "rgba(92,78,62,0.4)";
  c.lineWidth = Math.max(0.8, 1.5 * cell);
  c.stroke();
}

// Where the lanterns stand: along the ring and beside each trail.
function lanternsAt(g: Geo, s: Scene): [number, number][] {
  const { R } = centre(g);
  const out: [number, number][] = [];
  if (s.ring) {
    const n = Math.round((TAU * (R + RING_OUT)) / 36);
    for (let i = 0; i < n; i++)
      out.push(at(g, R + RING_OUT + 3.5, (i / n) * TAU));
  }
  for (const [i, a] of (s.trails ?? []).entries())
    for (let rho = R + RING_OUT + 30; rho < R + 330; rho += 42)
      out.push(at(g, rho, trailAt(i, a, rho) + 4 / rho));
  return out.filter(([x, y]) => onCanvas(g, x, y, 12 * g.cell));
}

function glow(
  c: CanvasRenderingContext2D,
  x: number,
  y: number,
  rad: number,
  alpha: number,
): void {
  const grad = c.createRadialGradient(x, y, 0, x, y, rad);
  grad.addColorStop(0, `rgba(255,196,96,${alpha})`);
  grad.addColorStop(1, "rgba(255,196,96,0)");
  c.fillStyle = grad;
  c.fillRect(x - rad, y - rad, rad * 2, rad * 2);
}

function lanterns(g: Geo, s: Scene): void {
  const { ctx: c, cell } = g;
  for (const [x, y] of lanternsAt(g, s)) {
    glow(c, x, y, 10 * cell, 0.38);
    c.fillStyle = "#ffd98a";
    c.beginPath();
    c.arc(x, y, Math.max(1, cell * 0.55), 0, TAU);
    c.fill();
  }
}

// A cabin's frame: its centre, turned so its door faces the maze.
function cabinFrame(g: Geo, a: number) {
  const { R } = centre(g);
  const [x, y] = at(g, R + CABIN_OUT, a);
  return { x, y, turn: a + Math.PI / 2 };
}
// The chimney, in the cabin's own frame, in cells.
const CHIMNEY = [5, 2];

function cabin(g: Geo, a: number): void {
  const { ctx: c, cell } = g;
  const { x, y, turn } = cabinFrame(g, a);
  // Light from the window on the snow, towards the maze.
  const [wx, wy] = at(g, centre(g).R + CABIN_OUT - 9, a);
  glow(c, wx, wy, 17 * cell, 0.42);
  c.save();
  c.translate(x, y);
  c.fillStyle = SHADE;
  c.fillRect(-9 * cell, -5 * cell, 22 * cell, 15 * cell);
  c.rotate(turn);
  const u = cell;
  c.fillStyle = "#3a2a1e";
  c.fillRect(-11 * u, -8 * u, 22 * u, 16 * u);
  // The roof under snow: two slopes and a ridge.
  c.fillStyle = "#dbe7f6";
  c.fillRect(-10 * u, -7 * u, 20 * u, 7 * u);
  c.fillStyle = "#b5c8df";
  c.fillRect(-10 * u, 0, 20 * u, 7 * u);
  c.fillStyle = "rgba(60,44,32,0.6)";
  c.fillRect(-10 * u, -0.3 * u, 20 * u, 0.6 * u);
  c.fillStyle = "#2a211c";
  c.fillRect((CHIMNEY[0] - 1.5) * u, (CHIMNEY[1] - 1.5) * u, 3 * u, 3 * u);
  // The lit window and the door, on the side facing the maze.
  c.fillStyle = "#ffd27a";
  c.fillRect(-11.6 * u, -5 * u, 0.9 * u, 3 * u);
  c.fillStyle = "#1e1611";
  c.fillRect(-11.6 * u, 1 * u, 0.9 * u, 3 * u);
  c.restore();
}

function paintScene(g: Geo, s: Scene, seed: number): void {
  fillTile(g, `ground${seed}`, "#18242f", (c) => {
    const r = rng(seed);
    blobs(c, r, 24, "150,185,220", 0.11, 0.5, -0.2, 90);
    blobs(c, r, 16, "6,12,20", 0.28, 0.5, -0.2, 80);
    glints(c, r, 90, 0.3);
  });
  const put = (kind: Thing, x: number, y: number, rad: number, seed: number) =>
    things[kind](g.ctx, x, y, rad, seed);
  plots(g, s, FLAT, put);
  trails(g, s);
  if (s.lanterns) lanterns(g, s);
  for (const a of s.cabins ?? []) cabin(g, a);
  plots(g, s, TALL, put);
}

// ---- What moves ---------------------------------------------------------

type Beast = "hare" | "fox" | "deer" | "cat" | "wolf" | "dog" | "watchman";
const BEASTS: Record<
  Beast,
  {
    // Length in cells.
    len: number;
    body: string;
    tail?: "bushy" | "thin";
    tip?: string;
    ears?: "long" | "point";
    snout?: boolean;
  }
> = {
  hare: { len: 4.5, body: "#eef2f8", ears: "long" },
  fox: {
    len: 7,
    body: "#d9682a",
    tail: "bushy",
    tip: "#f3efe8",
    ears: "point",
    snout: true,
  },
  deer: { len: 10, body: "#8f6e4c", snout: true },
  cat: { len: 5, body: "#22201f", tail: "thin", ears: "point" },
  wolf: {
    len: 8.5,
    body: "#8791a0",
    tail: "bushy",
    ears: "point",
    snout: true,
  },
  dog: { len: 6, body: "#b98f5c", tail: "thin", ears: "point", snout: true },
  watchman: { len: 6, body: "#2e2520" },
};

// How a beast moves. One on its round circles the arena for ever, `out`
// cells beyond the wall. A visitor comes out of the forest from beyond
// the frame, runs along the wall for a stretch, `near` cells from it,
// stops there for `pause` seconds, and leaves the way it came in, further
// along; after a while it visits somewhere else.
type Actor = { kind: Beast; speed: number; sway?: number; tone?: string } & (
  | { round: { a0: number; out: number } }
  | {
      visit: {
        seed: number;
        near: number;
        phase?: number;
        pause?: number;
        // Cells behind the visit's leader, and to its side.
        lag?: number;
        aside?: number;
      };
    }
);

// Beyond the frame at any window shape: at the widest zoom the frame's
// corner is about 680 cells past the wall on a 16:9 window.
const FAR = 720;
const smooth = (u: number) => {
  const k = Math.min(1, Math.max(0, u));
  return k * k * (3 - 2 * k);
};

// A visit's path in cells from the arena's centre, with the length run
// up to each point. The same for every beast sharing the seed.
const visits = new Map<string, { pts: number[][]; run: number[] }>();
function visitPath(seed: number, n: number, R: number, near: number) {
  const key = `${seed}:${n}:${R}:${near}`;
  let path = visits.get(key);
  if (path) return path;
  const h = (k: number) => hash(seed * 131 + n, k);
  const phi0 = h(1) * TAU,
    dir = h(2) < 0.5 ? 1 : -1,
    sweep = 0.5 + h(3),
    close = near + h(4) * 14;
  const pts: number[][] = [];
  const run: number[] = [];
  for (let i = 0; i <= 80; i++) {
    const u = i / 80;
    const phi = phi0 + dir * sweep * smooth((u - 0.2) / 0.6);
    const away = 1 - smooth(Math.min(u, 1 - u) / 0.35);
    const rho = R + close + (FAR - close) * away;
    pts.push([Math.cos(phi) * rho, Math.sin(phi) * rho]);
    run.push(
      i
        ? run[i - 1] +
            Math.hypot(pts[i][0] - pts[i - 1][0], pts[i][1] - pts[i - 1][1])
        : 0,
    );
  }
  if (visits.size > 200) visits.clear();
  visits.set(key, (path = { pts, run }));
  return path;
}

// How each beast goes, by its speed: a hare bounds, the quick ones gallop,
// the slow ones trot, the watchman walks.
type Gait = "hop" | "run" | "trot" | "walk";
const gaitOf = (a: Actor): Gait =>
  a.kind === "hare"
    ? "hop"
    : a.kind === "watchman"
      ? "walk"
      : a.speed > 12
        ? "run"
        : "trot";
// Cells covered in one full cycle of the gait.
const strideOf = (a: Actor, gait: Gait): number =>
  gait === "walk" ? 5 : BEASTS[a.kind].len * (gait === "trot" ? 0.9 : 1.65);

// The marks one footfall leaves, as [ahead, aside, long, wide] in body
// lengths. `j` counts footfalls, so left and right alternate.
function marks(kind: Beast, gait: Gait, j: number): number[][] {
  const side = j & 1 ? 1 : -1;
  // A boot, left then right.
  if (gait === "walk") return [[0, side * 0.13, 0.11, 0.05]];
  // A hare lands its long hind feet side by side ahead of its forefeet.
  if (gait === "hop")
    return [
      [0.16, 0.09, 0.09, 0.04],
      [0.16, -0.09, 0.09, 0.04],
      [-0.1, 0.02, 0.04, 0.035],
      [-0.26, -0.02, 0.04, 0.035],
    ];
  // A gallop leaves all four in a stretched group.
  if (gait === "run")
    return [
      [0.32, 0.05, 0.045, 0.035],
      [0.18, -0.05, 0.045, 0.035],
      [-0.2, 0.04, 0.045, 0.035],
      [-0.32, -0.04, 0.045, 0.035],
    ];
  // A deer's cloven hoof.
  if (kind === "deer")
    return [
      [0, side * 0.07 + 0.018, 0.05, 0.016],
      [0, side * 0.07 - 0.018, 0.05, 0.016],
    ];
  // A fox steps in one line; a dog straddles.
  const straddle = kind === "fox" ? 0.015 : kind === "dog" ? 0.07 : 0.045;
  return [[0, side * straddle, 0.04, 0.032]];
}

// The watchman's round: he stops now and then to look at the maze.
const HALT = { every: 48, rest: 8 };

const turnTo = (from: number, to: number, k: number) =>
  from + Math.atan2(Math.sin(to - from), Math.cos(to - from)) * k;

// The watchman from above: boots, coat, fur hat, a scarf, one arm
// swinging and the other holding the lantern out ahead.
function drawWatchman(
  g: Geo,
  x: number,
  y: number,
  L: number,
  heading: number,
  step: number,
  moving: number,
  t: number,
): void {
  const c = g.ctx;
  const swing = Math.sin(step) * moving;
  // The hand with the lantern, lifted further out when he stands looking.
  const hand = [
    (0.42 + 0.2 * (1 - moving)) * L,
    (0.34 - 0.12 * (1 - moving)) * L + swing * 0.04 * L,
  ];
  const cos = Math.cos(heading),
    sin = Math.sin(heading);
  const flicker = 1 + 0.05 * Math.sin(t * 13) + 0.03 * Math.sin(t * 7.3);
  glow(
    c,
    x + hand[0] * cos - hand[1] * sin,
    y + hand[0] * sin + hand[1] * cos,
    Math.max(15 * g.cell, L * 3) * flicker,
    0.42,
  );
  const oval = (
    ox: number,
    oy: number,
    rx: number,
    ry: number,
    colour: string,
  ) => {
    c.fillStyle = colour;
    c.beginPath();
    c.ellipse(ox * L, oy * L, rx * L, ry * L, 0, 0, TAU);
    c.fill();
  };
  c.fillStyle = SHADE;
  c.beginPath();
  c.ellipse(x + 0.08 * L, y + 0.1 * L, 0.3 * L, 0.38 * L, heading, 0, TAU);
  c.fill();
  c.save();
  c.translate(x, y);
  // He rolls a little from foot to foot.
  c.rotate(heading + swing * 0.07);
  c.translate(0, swing * 0.03 * L);
  // Boots, one ahead and one behind.
  oval(swing * 0.24, -0.13, 0.13, 0.07, "#14100d");
  oval(-swing * 0.24, 0.13, 0.13, 0.07, "#14100d");
  // The free arm swings against the legs.
  oval(-swing * 0.16, -0.36, 0.1, 0.065, "#59432c");
  oval(-swing * 0.16 + 0.07, -0.36, 0.045, 0.05, "#1a1512");
  // The arm with the lantern.
  c.strokeStyle = "#59432c";
  c.lineWidth = 0.12 * L;
  c.lineCap = "round";
  c.beginPath();
  c.moveTo(0.02 * L, 0.3 * L);
  c.lineTo(hand[0] - 0.06 * L, hand[1]);
  c.stroke();
  // The sheepskin coat: shoulders across, a paler collar.
  oval(0, 0, 0.21, 0.37, "#6b5236");
  oval(0.02, 0, 0.14, 0.24, "#7d6243");
  oval(0.03, 0, 0.13, 0.17, "#cdbf9f");
  // A red scarf's end, flapping behind.
  c.strokeStyle = "#b5352b";
  c.lineWidth = 0.07 * L;
  c.beginPath();
  c.moveTo(-0.05 * L, 0.1 * L);
  c.quadraticCurveTo(
    -0.2 * L,
    (0.16 + swing * 0.05) * L,
    -0.34 * L,
    (0.1 - swing * 0.06) * L,
  );
  c.stroke();
  // The fur hat with its ear flaps; he looks about when he stands.
  c.save();
  c.translate(0.03 * L, 0);
  c.rotate((1 - moving) * Math.sin(t * 0.9) * 0.6);
  oval(0, 0, 0.16, 0.17, "#2e2520");
  oval(0, -0.15, 0.07, 0.05, "#2e2520");
  oval(0, 0.15, 0.07, 0.05, "#2e2520");
  oval(-0.01, 0, 0.1, 0.1, "#43362c");
  oval(0.15, 0, 0.035, 0.05, "#d9a989");
  c.restore();
  // The lantern: a dark frame round a flame.
  oval(hand[0] / L, hand[1] / L, 0.075, 0.075, "#1a1512");
  oval(hand[0] / L, hand[1] / L, 0.05 * flicker, 0.05 * flicker, "#ffd27a");
  oval(hand[0] / L, hand[1] / L, 0.022, 0.022, "#fff6dc");
  c.restore();
}

function drawActor(g: Geo, s: Scene, a: Actor, t: number): void {
  const { ctx: c, cell } = g;
  const { R } = centre(g);
  const spec = BEASTS[a.kind];
  // The beast's course; how far along it it has run; whether it stands
  // still, and how much of its pace is left (1 going, 0 standing).
  let course: Course;
  let name: string;
  let d: number;
  let resting = false;
  let moving = 1;
  // Sets one beast's idling apart from the next one's.
  let me: number;
  if ("round" in a) {
    const { a0, out } = a.round;
    me = a0 * 40;
    const lap = Math.floor(t / HALT.every),
      into = t - lap * HALT.every,
      walk = HALT.every - HALT.rest;
    d = a.speed * (lap * walk + Math.min(into, walk));
    if (into > walk) {
      resting = true;
      moving = 1 - smooth(Math.min(into - walk, HALT.every - into) / 1.2);
    }
    name = `round:${a0}:${out}`;
    course = {
      total: TAU * (R + out),
      loop: true,
      at: (dd) => {
        const phi = a0 + dd / (R + out);
        const rho = R + out + (a.sway ?? 0) * Math.sin(phi * 9);
        const nx = Math.cos(phi),
          ny = Math.sin(phi);
        return [nx * rho, ny * rho, nx, ny];
      },
    };
  } else {
    const v = a.visit;
    me = v.seed * 7 + (v.lag ?? 0);
    const clock = t + (v.phase ?? 0);
    // A visit and the wait for the next: time for the longest path, the
    // pause and the band's tail, and a little more.
    const every = (2 * FAR + 740) / a.speed + (v.pause ?? 0) + 8;
    const n = Math.floor(clock / every);
    const { pts, run } = visitPath(v.seed, n, R, v.near);
    const total = run[run.length - 1];
    const pause = v.pause ?? 0;
    // The band stops when its leader is half way, and keeps its spacing.
    let led = a.speed * (clock - n * every);
    if (led > total / 2) {
      const stood = led / a.speed - total / 2 / a.speed;
      resting = stood < pause;
      if (resting) moving = 1 - smooth(Math.min(stood, pause - stood) / 0.8);
      led = Math.max(total / 2, led - a.speed * pause);
    }
    d = led - (v.lag ?? 0);
    // Not come yet, or gone already.
    if (d < 0 || d > total) return;
    name = `visit:${v.seed}:${n}:${v.near}:${v.aside ?? 0}`;
    course = {
      total,
      loop: false,
      at: (dd) => {
        const at_ = Math.min(total, Math.max(0, dd));
        let i = 1;
        while (i < run.length - 1 && run[i] < at_) i++;
        const k = (at_ - run[i - 1]) / (run[i] - run[i - 1] || 1);
        const x = pts[i - 1][0] + (pts[i][0] - pts[i - 1][0]) * k,
          y = pts[i - 1][1] + (pts[i][1] - pts[i - 1][1]) * k;
        // To the side of the path: its own place in the band, and its sway.
        const side =
          (v.aside ?? 0) + (a.sway ?? 0) * Math.sin(at_ / 23 + v.seed);
        const nx = -(pts[i][1] - pts[i - 1][1]),
          ny = pts[i][0] - pts[i - 1][0];
        const len = Math.hypot(nx, ny) || 1;
        return [
          x + (nx / len) * side,
          y + (ny / len) * side,
          nx / len,
          ny / len,
        ];
      },
    };
  }
  // Round the trees, rocks and cabins in the way, and never into the wall.
  // The watchman keeps to his trail, which is clear.
  const { mx, my } = centre(g);
  const aside =
    a.kind === "watchman"
      ? undefined
      : detour(
          [
            name,
            a.kind,
            a.sway ?? 0,
            mx.toFixed(1),
            my.toFixed(1),
            R.toFixed(1),
          ].join(),
          s,
          mx,
          my,
          R,
          course,
          spec.len * 0.3,
        );
  // Where the beast is after running dd cells, in pixels.
  const where = (dd: number): [number, number] => {
    const at_ = course.loop
      ? ((dd % course.total) + course.total) % course.total
      : Math.min(course.total, Math.max(0, dd));
    const [x0, y0, nx, ny] = course.at(at_);
    let x = x0,
      y = y0;
    if (aside) {
      const i = Math.min(aside.length - 2, Math.floor(at_ / STEP));
      const k = Math.min(1, at_ / STEP - i);
      const step = aside[i] + (aside[i + 1] - aside[i]) * k;
      x += nx * step;
      y += ny * step;
      const rho = Math.hypot(x, y);
      if (rho < R + 2 && rho > 0) {
        x *= (R + 2) / rho;
        y *= (R + 2) / rho;
      }
    }
    return [g.px + x * cell, g.py + y * cell];
  };

  const gait = gaitOf(a);
  const stride = strideOf(a, gait);
  const step = (d / stride) * TAU;
  // A hare covers its ground in leaps: quick in the air, slow on landing.
  const shown =
    gait === "hop" ? d + ((0.8 * stride) / TAU) * Math.sin(step) * moving : d;
  const [x, y] = where(shown);
  // Never too small to make out, however far the camera is.
  const L = Math.max(spec.len * cell, a.kind === "watchman" ? 8 : 6);
  // Footfalls: a hare's on landing, a trot's twice a stride.
  const fall = gait === "trot" || gait === "walk" ? stride / 2 : stride;
  const first = gait === "hop" ? fall / 2 : 0;
  const count = Math.min(36, Math.ceil((spec.len * 30) / fall));
  if (!onCanvas(g, x, y, count * fall * cell + L * 3)) return;

  // Tracks in the snow, fading with age: a faint furrow, and each print.
  const newest = Math.floor((d - first) / fall);
  const spots: [number, number][] = [];
  for (let k = 0; k <= count; k++)
    spots.push(where((newest - k) * fall + first));
  c.lineCap = "round";
  // Snow kicked up along the way is paler than the crust.
  c.strokeStyle = "#a9bfdc";
  c.lineWidth = Math.max(1, L * (gait === "walk" ? 0.3 : 0.14));
  for (let k = 0; k < count; k++) {
    c.globalAlpha = 0.13 * (1 - k / count);
    c.beginPath();
    c.moveTo(...(k ? spots[k - 1] : ([x, y] as const)));
    c.lineTo(...spots[k]);
    c.stroke();
  }
  for (let k = 0; k < count; k++) {
    const [fx, fy] = spots[k];
    const [ux, uy] = k ? spots[k - 1] : [x, y];
    const way = Math.atan2(uy - spots[k + 1][1], ux - spots[k + 1][0]);
    const fade = (1 - k / count) ** 1.3;
    const cos = Math.cos(way),
      sin = Math.sin(way);
    for (const [ahead, aside, long, wide] of marks(a.kind, gait, newest - k)) {
      const mx = fx + (ahead * cos - aside * sin) * L,
        my = fy + (ahead * sin + aside * cos) * L;
      const rx = Math.max(0.6, long * L * 1.15),
        ry = Math.max(0.5, wide * L * 1.15);
      // The far lip of a deep print catches the light.
      if (ry > 1.2) {
        c.globalAlpha = 0.22 * fade;
        c.fillStyle = "#e6f0fb";
        c.beginPath();
        c.ellipse(mx + ry * 0.3, my + ry * 0.3, rx, ry, way, 0, TAU);
        c.fill();
      }
      c.globalAlpha = 0.8 * fade;
      c.fillStyle = "#040a14";
      c.beginPath();
      c.ellipse(mx, my, rx, ry, way, 0, TAU);
      c.fill();
    }
  }
  c.globalAlpha = 1;

  const [nx, ny] = where(shown + 1.5);
  const going = Math.atan2(ny - y, nx - x);
  const toMaze = Math.atan2(g.py - y, g.px - x);
  if (a.kind === "watchman") {
    // He stops and turns to the maze.
    drawWatchman(
      g,
      x,
      y,
      L,
      turnTo(going, toMaze, (1 - moving) * 0.8),
      step,
      moving,
      t,
    );
    return;
  }

  const body = a.tone ?? spec.body;
  // A resting cat sits facing the maze.
  const heading =
    a.kind === "cat" && resting ? turnTo(going, toMaze, 1 - moving) : going;
  // How the path bends under the beast: its tail trails the turn, its
  // head leads it.
  const [bx, by] = where(shown - spec.len * 0.5);
  const bend = Math.max(
    -0.7,
    Math.min(0.7, turnTo(0, going - Math.atan2(y - by, x - bx), 1)),
  );
  // The gait: `reach` stretches fore and hind legs apart (a bound, a
  // gallop), `swing` works the diagonal pairs (a trot), `air` lifts it.
  let reach = 0,
    swing = 0,
    air = 0;
  if (gait === "hop") {
    reach = Math.cos(step) * moving;
    air = Math.max(0, reach);
  } else if (gait === "run") {
    reach = Math.sin(step) * moving;
    air = Math.max(0, reach) ** 2 * 0.5;
  } else swing = Math.sin(step) * moving;
  const idle = 1 - moving;
  // Standing, it breathes and looks about; a deer puts its head down.
  const grazing =
    a.kind === "deer" && Math.sin(t * 0.25 + me) > -0.3 ? idle : 0;
  const look =
    bend * 0.5 +
    swing * 0.06 +
    idle * (1 - grazing) * Math.sin(t * 0.8 + me) * 0.6;
  const breath = 1 + idle * 0.03 * Math.sin(t * 2.6 + me);
  // A hare sits up into a ball.
  const squat = a.kind === "hare" ? 1 - idle * 0.22 : 1;

  const oval = (
    ox: number,
    oy: number,
    rx: number,
    ry: number,
    colour: string,
  ) => {
    c.fillStyle = colour;
    c.beginPath();
    c.ellipse(ox * L, oy * L, rx * L, ry * L, 0, 0, TAU);
    c.fill();
  };
  // The shadow falls further off the higher the beast is.
  c.fillStyle = SHADE;
  c.beginPath();
  c.ellipse(
    x + (0.05 + 0.28 * air) * L,
    y + (0.08 + 0.28 * air) * L,
    0.48 * L * squat,
    0.2 * L,
    heading,
    0,
    TAU,
  );
  c.fill();
  c.save();
  c.translate(x, y);
  // A trot rocks the body from side to side.
  c.rotate(heading + swing * 0.05);
  c.scale(1 + 0.16 * air, 1 + 0.16 * air);

  // Legs, darker than the back and tucked under when standing.
  const hare = a.kind === "hare";
  for (const side of [-1, 1]) {
    const pair = side * swing * 0.09;
    const legs: [number, number, number][] = [
      // Fore, then hind: where along the body, and how long the foot.
      [0.2 * squat + reach * 0.13 + pair, 0.17, 0.07],
      [-0.22 * squat - reach * 0.15 - pair, 0.17, hare ? 0.12 : 0.075],
    ];
    for (const [lx, ly, long] of legs)
      for (const colour of [body, "rgba(0,0,0,0.28)"])
        oval(lx, side * ly * (0.75 + 0.25 * moving), long, 0.04, colour);
  }

  // The tail swings from its root: with the turn, with the stride, and a
  // standing dog wags it.
  c.save();
  c.translate(-0.33 * L * squat, 0);
  c.rotate(
    -bend * 0.8 -
      swing * 0.22 +
      idle *
        (a.kind === "dog"
          ? Math.sin(t * 11) * 0.5
          : Math.sin(t * 1.3 + me) * 0.35),
  );
  if (spec.tail === "bushy") {
    oval(-0.22, 0, 0.25, 0.09, body);
    if (spec.tip) oval(-0.41, 0, 0.09, 0.07, spec.tip);
  } else if (spec.tail === "thin") {
    c.strokeStyle = body;
    c.lineWidth = L * 0.06;
    c.lineCap = "round";
    c.beginPath();
    c.moveTo(-0.02 * L, 0);
    c.quadraticCurveTo(-0.27 * L, 0.12 * L, -0.39 * L, 0.02 * L);
    c.stroke();
  } else oval(-0.07, 0, 0.07, 0.07, "#f3efe8");
  c.restore();

  // The back stretches in a bound and gathers on landing.
  oval(0, 0, 0.38 * squat * (1 + reach * 0.1), 0.17 * breath, body);
  if (a.kind === "deer") oval(-0.3, 0, 0.1, 0.13, "#e9e2d6");

  // The head turns on the neck.
  c.save();
  c.translate((0.3 * squat + reach * 0.04 + grazing * 0.07) * L, 0);
  c.rotate(look + grazing * Math.sin(t * 3.1 + me) * 0.12);
  oval(0.12, 0, 0.13, 0.13, body);
  if (spec.snout) oval(0.26, 0, 0.08, 0.055, body);
  // Ears flick now and then when it stands listening.
  const flick = idle * Math.max(0, Math.sin(t * 1.7 + me * 3)) ** 8;
  for (const side of [-1, 1]) {
    if (spec.ears === "long")
      oval(
        0.02 * idle,
        side * (0.075 + 0.05 * reach * moving + 0.03 * flick),
        0.15,
        0.035,
        "#d5dce6",
      );
    if (spec.ears === "point") {
      c.fillStyle = body;
      c.beginPath();
      c.moveTo(0.14 * L, side * 0.07 * L);
      c.lineTo(0.06 * L, side * (0.2 + 0.04 * flick) * L);
      c.lineTo(0.02 * L, side * 0.08 * L);
      c.fill();
    }
    if (a.kind === "deer") {
      c.strokeStyle = "#d9c9a8";
      c.lineWidth = Math.max(1, L * 0.025);
      c.beginPath();
      c.moveTo(0.14 * L, side * 0.07 * L);
      c.lineTo(0.2 * L, side * 0.24 * L);
      c.moveTo(0.17 * L, side * 0.15 * L);
      c.lineTo(0.28 * L, side * 0.2 * L);
      c.stroke();
    }
    if (a.kind === "cat" && resting)
      oval(0.2, side * 0.05, 0.025, 0.025, "#b6ff6a");
  }
  c.restore();
  c.restore();
}

// Smoke from a cabin's chimney, carried off by the wind.
function smoke(g: Geo, a: number, t: number): void {
  const { ctx: c, cell } = g;
  const { x, y, turn } = cabinFrame(g, a);
  const cx =
      x + (Math.cos(turn) * CHIMNEY[0] - Math.sin(turn) * CHIMNEY[1]) * cell,
    cy = y + (Math.sin(turn) * CHIMNEY[0] + Math.cos(turn) * CHIMNEY[1]) * cell;
  for (let k = 0; k < 7; k++) {
    const age = (t * 0.22 + k / 7) % 1;
    c.globalAlpha = 0.3 * (1 - age);
    c.fillStyle = "#c8d2e1";
    c.beginPath();
    c.arc(
      cx + age * 24 * cell + Math.sin(age * 9 + k) * cell,
      cy - age * 11 * cell,
      (1.4 + age * 5) * cell,
      0,
      TAU,
    );
    c.fill();
  }
  c.globalAlpha = 1;
}

// ---- The scenes -----------------------------------------------------------

const mist = (g: Geo) =>
  fillTile(g, "mist", "#10151f", (c) =>
    blobs(c, rng(2), 60, "150,180,220", 0.1),
  );
const snowbank = (g: Geo) => {
  bank(g, 0.04, 30, 0.45);
  ring(g, 1, Math.max(1.5, g.r * 0.006), "#c9dcf2");
};

// Visitors sharing a seed come and go together: a herd, a pack, a chase.
const together = (
  n: number,
  kind: Beast,
  speed: number,
  visit: Extract<Actor, { visit: unknown }>["visit"],
  sway = 2,
): Actor[] =>
  Array.from({ length: n }, (_, i) => ({
    kind,
    speed,
    sway,
    visit: { ...visit, lag: i * 9, aside: ((i * 7) % 3) * 5 - 5 },
  }));

// Somebody lives here: trails to the wall and round it, lanterns along
// them, two cabins with lit windows and smoking chimneys. A watchman
// walks the round with a lantern and a dog. The forest's beasts come out
// to the wall, run along it and go back beyond the frame.
const lodge: Scene = {
  mix: {
    fir: 0.22,
    bare: 0.06,
    bush: 0.06,
    rock: 0.03,
    stump: 0.07,
    drift: 0.1,
  },
  trails: [0.55, 2.3, 3.85, 5.4],
  ring: true,
  lanterns: true,
  cabins: [0.12, 3.3],
};
const cast: Actor[] = [
  { kind: "watchman", speed: 3, round: { a0: 1, out: RING_OUT } },
  { kind: "dog", speed: 3, sway: 3.5, round: { a0: 1.03, out: RING_OUT } },
  // A fox after a hare.
  { kind: "hare", speed: 17, sway: 5, visit: { seed: 1, near: 8 } },
  {
    kind: "fox",
    speed: 17,
    sway: 5,
    visit: { seed: 1, near: 8, lag: 22 },
  },
  ...together(4, "deer", 8, { seed: 2, near: 14, pause: 9 }),
  ...together(3, "wolf", 14, { seed: 3, near: 12, phase: 60 }),
  ...[4, 5, 6, 7].map((seed): Actor => ({
    kind: "hare",
    speed: 13,
    sway: 6,
    visit: { seed, near: 5, pause: 5, phase: seed * 23 },
  })),
  {
    kind: "fox",
    speed: 11,
    sway: 4,
    visit: { seed: 8, near: 9, pause: 3, phase: 80 },
  },
  {
    kind: "cat",
    tone: "#c9853a",
    speed: 7,
    sway: 2,
    visit: { seed: 9, near: 4, pause: 12, phase: 35 },
  },
];

// Falling snow: how many flakes, how fast (canvas heights a second), how
// far sideways per unit fallen, the largest flake in pixels.
const SNOWFALL = { count: 90, speed: 0.05, slant: 0.08, size: 2.2 };

// The last painted disc and its canvas, for the snow to stay clear of.
let painted: (Geo & { map: HTMLCanvasElement }) | undefined;

// Paints the outside, the fog and the rim for the arena's disc: centre
// [px,py] and radius r in canvas pixels, the map's origin at [ox,oy].
export function paintBackdrop(
  ctx: CanvasRenderingContext2D,
  canvas: HTMLCanvasElement,
  px: number,
  py: number,
  r: number,
  ox: number,
  oy: number,
  cell: number,
): void {
  const g: Geo = {
    ctx,
    w: canvas.width,
    h: canvas.height,
    px,
    py,
    r,
    ox,
    oy,
    cell,
  };
  painted = { ...g, map: canvas };
  ctx.save();
  paintScene(g, lodge, 12);
  ctx.save();
  ctx.beginPath();
  ctx.arc(px, py, r, 0, TAU);
  ctx.clip();
  // The flat fill hides the outside's texture under the fog.
  ctx.fillStyle = "#0e0e12";
  ctx.fillRect(0, 0, g.w, g.h);
  mist(g);
  ctx.restore();
  snowbank(g);
  ctx.restore();
}

// The map shown has no arena to paint a backdrop for.
export function noBackdrop(): void {
  painted = undefined;
}

// Paints what moves at time t (seconds) for the last painted map.
function paintAlive(g: Geo, t: number): void {
  for (const a of lodge.cabins ?? []) smoke(g, a, t);
  for (const a of cast) drawActor(g, lodge, a, t);
}

// Runs what moves on its own canvas over the map, outside the arena's
// disc, until the returned function is called. Nothing moves for those who
// ask for reduced motion.
export function animateBackdrop(): () => void {
  const sky = document.createElement("canvas");
  sky.style.cssText =
    "position:absolute;inset:0;width:100%;height:100%;pointer-events:none";
  const r = rng(9);
  // Each flake: where it starts, how deep it is (near ones are larger and
  // faster), and its sway.
  const flakes = Array.from({ length: 400 }, () => ({
    x: r(),
    y: r(),
    depth: 0.35 + r() * 0.65,
    phase: r() * TAU,
  }));
  let frame = 0;
  const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
  const tick = (now: number) => {
    frame = requestAnimationFrame(tick);
    const snow = SNOWFALL;
    if (!painted || still) {
      sky.remove();
      return;
    }
    const { map, px, py, r: radius } = painted;
    if (sky.previousSibling !== map) map.after(sky);
    if (sky.width !== map.width) sky.width = map.width;
    if (sky.height !== map.height) sky.height = map.height;
    const c = sky.getContext("2d")!;
    const { width: w, height: h } = sky;
    c.clearRect(0, 0, w, h);
    c.save();
    c.beginPath();
    c.rect(0, 0, w, h);
    c.arc(px, py, radius, 0, TAU, true);
    c.clip();
    const t = now / 1000;
    paintAlive({ ...painted, ctx: c }, t);
    c.fillStyle = "#eef5ff";
    for (const f of flakes.slice(0, snow.count)) {
      const fall = f.y + t * snow.speed * f.depth;
      const y = (fall % 1) * (h + 10) - 5;
      const sway = Math.sin(t * 0.8 + f.phase) * 0.006;
      const x = ((((f.x + fall * snow.slant + sway) % 1) + 1) % 1) * w;
      c.globalAlpha = 0.25 + f.depth * 0.6;
      c.beginPath();
      c.arc(x, y, snow.size * f.depth, 0, TAU);
      c.fill();
    }
    c.restore();
  };
  frame = requestAnimationFrame(tick);
  return () => {
    cancelAnimationFrame(frame);
    sky.remove();
  };
}
