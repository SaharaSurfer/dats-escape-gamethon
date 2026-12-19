// What stands or lies on the maze floor, drawn as the thing itself: a
// mouse with fur, ears and a tail, a stone boulder, a teleport vortex,
// coins, cheese, loot. Every sprite takes its centre in pixels and scales
// with the cell; detail drops away as the view zooms out, and a mouse
// becomes a beacon that reads on the whole map. The light comes from the top
// left, as on the terrain.

type Ctx = CanvasRenderingContext2D;

// The soft shadow under a thing of half-width rx.
function shadow(ctx: Ctx, cell: number, px: number, py: number, rx: number) {
  ctx.fillStyle = "rgba(0,0,0,0.35)";
  ctx.beginPath();
  ctx.ellipse(
    px + cell * 0.04,
    py + cell * 0.07,
    rx,
    rx * 0.8,
    0,
    0,
    Math.PI * 2,
  );
  ctx.fill();
}

const disc = (ctx: Ctx, x: number, y: number, r: number) => {
  ctx.beginPath();
  ctx.arc(x, y, r, 0, Math.PI * 2);
};

// A coat: the fur's light spine, its main colour and the dark outline.
export interface Fur {
  light: string;
  main: string;
  dark: string;
}
// Our mice all wear one blue; enemies stay red.
export const OUR_FUR: Fur = {
  light: "#b3e9ff",
  main: "#4fc3f7",
  dark: "#17658f",
};
export const ENEMY_FUR: Fur = {
  light: "#ffaaa0",
  main: "#ef5350",
  dark: "#8e2220",
};

const PINK = "#f0a9b6";
// One colour per kind of gear, on the ground and on a mouse alike.
const GEAR = {
  boots: "#64b5f6",
  belt: "#ffb74d",
  armor: "#cfd8dc",
  cap: "#b388ff",
};
export interface Gear {
  boots?: number;
  belt?: number;
  armor?: number;
  cap?: number;
}

// How a mouse holds itself this frame.
export interface Pose {
  // Where it is in its stride, in radians: its legs, spine and tail work
  // to this.
  stride: number;
  // 1 running, 0 standing.
  pace: number;
  // How hard it is turning, in radians, clockwise on screen: the head
  // leads into the turn and the tail swings wide of it.
  bend: number;
  // Seconds, for what a standing mouse does (it breathes, sniffs, flicks
  // an ear), and a number of its own so that two mice are not in step.
  time: number;
  seed: number;
}
const STILL: Pose = { stride: 0, pace: 0, bend: 0, time: 0, seed: 0 };

// The grain of the fur on the haunches: where each stroke starts, in radii.
const FUR_GRAIN = [
  [-0.75, -0.3],
  [-0.55, 0.12],
  [-0.8, 0.34],
  [-0.3, -0.42],
  [-0.2, 0.38],
  [-0.45, -0.1],
  [-0.05, -0.12],
  [-0.98, 0.02],
  [0.05, 0.22],
];

// The cell size, in pixels, from which a mouse is drawn as itself; below
// it a beacon stands in.
export const SPRITE_FROM = 9;

// A mouse too small to draw, as a beacon of a fixed size on screen so the
// squad stands out on the whole map: a glow, a ring whose arc is the
// mouse's health (full without one), and a dot in its colour.
export function drawBeacon(
  ctx: Ctx,
  px: number,
  py: number,
  colour: string,
  hp: number | undefined,
): void {
  const { width, clientWidth } = ctx.canvas;
  const u = width / (clientWidth || width);
  const health = hp === undefined ? 1 : Math.max(0, Math.min(1, hp / 100));
  ctx.save();
  ctx.globalAlpha = 0.28;
  ctx.fillStyle = colour;
  disc(ctx, px, py, 11 * u);
  ctx.fill();
  ctx.globalAlpha = 1;
  ctx.lineWidth = 3.5 * u;
  ctx.strokeStyle = "#0b0b10";
  disc(ctx, px, py, 6.5 * u);
  ctx.stroke();
  ctx.lineWidth = 2 * u;
  ctx.strokeStyle = colour;
  ctx.beginPath();
  ctx.arc(px, py, 6.5 * u, -Math.PI / 2, -Math.PI / 2 + health * Math.PI * 2);
  ctx.stroke();
  disc(ctx, px, py, 3 * u);
  ctx.fillStyle = colour;
  ctx.fill();
  ctx.lineWidth = u;
  ctx.strokeStyle = "#0b0b10";
  ctx.stroke();
  ctx.restore();
}

// A mouse seen from above, its centre at [px,py], its nose along [fx,fy]:
// haunches, shoulders and a pointed head that turn on one another, a long
// tail, four feet. What it wears shows on it: an armor plate on the back,
// a belt behind it, a cap between the ears, boots on the feet.
export function drawMouse(
  ctx: Ctx,
  cell: number,
  px: number,
  py: number,
  [fx, fy]: number[],
  fur: Fur,
  gear: Gear = {},
  pose: Pose = STILL,
): void {
  const r = cell * 0.3;
  const { stride, pace, time, seed } = pose;
  const bend = Math.max(-0.9, Math.min(0.9, pose.bend));
  const idle = 1 - pace;
  // One diagonal pair of feet forward, then the other; the spine sways
  // with them.
  const step = Math.sin(stride) * pace;
  const breath = idle * Math.sin(time * 4.2 + seed);
  const sniff = idle * Math.sin(time * 0.7 + seed * 1.7) * 0.22;
  const flick = idle * Math.max(0, Math.sin(time * 1.3 + seed * 2.3)) ** 10;
  const headTurn = bend * 0.55 + step * 0.07 + sniff;
  const rumpTurn = -bend * 0.45 - step * 0.08;

  shadow(ctx, cell, px - fx * r * 0.2, py - fy * r * 0.2, r * 1.15);
  ctx.save();
  ctx.translate(px, py);
  ctx.rotate(Math.atan2(fy, fx));
  ctx.lineCap = "round";
  ctx.lineJoin = "round";
  const outline = Math.max(1, r * 0.09);
  // The haunches turn about the middle of the back, the head on the neck.
  const rump = (paint: () => void) => {
    ctx.save();
    ctx.rotate(rumpTurn);
    paint();
    ctx.restore();
  };
  const head = (paint: () => void) => {
    ctx.save();
    ctx.translate(r * 0.5, 0);
    ctx.rotate(headTurn);
    // A standing mouse's nose works the air.
    ctx.translate(-r * 0.5 + idle * Math.sin(time * 5.3 + seed) * r * 0.025, 0);
    paint();
    ctx.restore();
  };

  rump(() => {
    // The tail, thinner to its tip: a wave runs down it at a run, it
    // swings wide in a turn, and it curls aside at rest.
    ctx.strokeStyle = PINK;
    let [tx, ty] = [-r * 0.95, 0];
    const joints = 10;
    for (let k = 1; k <= joints; k++) {
      const u = k / joints;
      const d = u * r * 1.75;
      const x = -r * 0.95 - d * (1 - 0.14 * idle * u);
      const y =
        r * (0.05 + 0.3 * u ** 1.3) * Math.sin(stride - u * 4.2) * pace +
        idle * r * (0.6 * u * u * (3 - 2 * u)) +
        idle * r * 0.1 * u * Math.sin(time * 0.9 + seed) +
        d * Math.sin(bend) * 0.9;
      ctx.lineWidth = Math.max(1, r * (0.19 - 0.12 * u));
      ctx.beginPath();
      ctx.moveTo(tx, ty);
      ctx.lineTo(x, y);
      ctx.stroke();
      [tx, ty] = [x, y];
    }
  });

  // Feet under the body: long hind ones, short forefeet, each pair
  // stepping against the other.
  if (cell >= 16) {
    ctx.fillStyle = gear.boots ? GEAR.boots : PINK;
    const foot = (x: number, y: number, len: number, s: number) => {
      ctx.beginPath();
      ctx.ellipse(x, s * y, r * len, r * 0.13, s * 0.45, 0, Math.PI * 2);
      ctx.fill();
    };
    rump(() => {
      for (const s of [-1, 1])
        foot(-r * 0.62 + s * step * r * 0.34, r * 0.8, 0.3, s);
    });
    for (const s of [-1, 1])
      foot(r * 0.5 - s * step * r * 0.3, r * 0.66, 0.22, s);
  }

  // The coat: light along the spine, dark at the rim. Haunches, shoulders
  // and head are drawn twice, the dark outline of all three and then the
  // fur, so no outline shows where one part lies over another.
  const coat = ctx.createRadialGradient(0, 0, r * 0.1, 0, 0, r * 1.5);
  coat.addColorStop(0, fur.light);
  coat.addColorStop(0.45, fur.main);
  coat.addColorStop(1, fur.dark);
  const parts = [
    () =>
      rump(() => {
        ctx.beginPath();
        ctx.ellipse(
          -r * 0.32,
          0,
          r * 0.9,
          r * (0.76 + 0.025 * breath),
          0,
          0,
          Math.PI * 2,
        );
      }),
    () => {
      ctx.beginPath();
      ctx.ellipse(r * 0.28, 0, r * 0.62, r * 0.6, 0, 0, Math.PI * 2);
    },
    () =>
      head(() => {
        ctx.beginPath();
        ctx.moveTo(r * 0.25, -r * 0.56);
        ctx.bezierCurveTo(r * 0.95, -r * 0.6, r * 1.3, -r * 0.2, r * 1.66, 0);
        ctx.bezierCurveTo(
          r * 1.3,
          r * 0.2,
          r * 0.95,
          r * 0.6,
          r * 0.25,
          r * 0.56,
        );
        ctx.closePath();
      }),
  ];
  // A path made inside a turned part keeps its shape once the turn is
  // undone, so it is stroked and filled out here.
  ctx.strokeStyle = fur.dark;
  ctx.lineWidth = outline * 2;
  for (const part of parts) {
    part();
    ctx.stroke();
  }
  ctx.fillStyle = coat;
  for (const part of parts) {
    part();
    ctx.fill();
  }

  if (cell >= 30) {
    // The fur's grain, lying back along the haunches.
    rump(() => {
      ctx.strokeStyle = fur.dark;
      ctx.globalAlpha *= 0.35;
      ctx.lineWidth = Math.max(0.75, r * 0.035);
      ctx.beginPath();
      for (const [x, y] of FUR_GRAIN) {
        ctx.moveTo(r * x, r * y);
        ctx.lineTo(r * (x - 0.16), r * y * 1.06);
      }
      ctx.stroke();
    });
  }

  if (cell >= 14) {
    if (gear.belt)
      rump(() => {
        ctx.strokeStyle = GEAR.belt;
        ctx.lineWidth = r * 0.17;
        ctx.lineCap = "butt";
        ctx.beginPath();
        ctx.moveTo(-r * 0.92, -r * 0.5);
        ctx.quadraticCurveTo(-r * 0.8, 0, -r * 0.92, r * 0.5);
        ctx.stroke();
        ctx.lineCap = "round";
      });
    if (gear.armor) {
      // A steel plate over the back, with a bright ridge along the spine.
      const steel = ctx.createLinearGradient(0, -r * 0.6, 0, r * 0.6);
      steel.addColorStop(0, "#77838c");
      steel.addColorStop(0.5, GEAR.armor);
      steel.addColorStop(1, "#77838c");
      ctx.fillStyle = steel;
      ctx.strokeStyle = "#3d474e";
      ctx.lineWidth = outline;
      ctx.beginPath();
      ctx.ellipse(-r * 0.2, 0, r * 0.42, r * 0.56, 0, 0, Math.PI * 2);
      ctx.fill();
      ctx.stroke();
    }
  }

  head(() => {
    // Ears: round, pink inside, standing out past the head; one flicks
    // back now and then.
    for (const s of [-1, 1]) {
      const back = s > 0 ? flick : 0;
      const ex = r * (0.5 - 0.12 * back),
        ey = s * r * (0.64 - 0.06 * back);
      disc(ctx, ex, ey, r * 0.38);
      ctx.fillStyle = fur.main;
      ctx.strokeStyle = fur.dark;
      ctx.lineWidth = outline;
      ctx.fill();
      ctx.stroke();
      disc(ctx, ex + r * 0.02, ey + s * r * 0.02, r * 0.23);
      ctx.fillStyle = PINK;
      ctx.fill();
    }

    if (gear.cap && cell >= 14) {
      disc(ctx, r * 0.62, 0, r * 0.36);
      ctx.fillStyle = GEAR.cap;
      ctx.strokeStyle = "#5e3fa8";
      ctx.lineWidth = outline;
      ctx.fill();
      ctx.stroke();
    }

    if (cell < 16) return;
    // Eyes with a glint, a pink nose, and whiskers when close enough.
    for (const s of [-1, 1]) {
      disc(ctx, r * 1.08, s * r * 0.25, Math.max(1, r * 0.1));
      ctx.fillStyle = "#0b0b10";
      ctx.fill();
      if (cell >= 30) {
        disc(ctx, r * 1.11, s * r * 0.25 - r * 0.03, r * 0.035);
        ctx.fillStyle = "#fff";
        ctx.fill();
      }
    }
    disc(ctx, r * 1.63, 0, Math.max(1, r * 0.1));
    ctx.fillStyle = PINK;
    ctx.fill();
    if (cell >= 30) {
      // The whiskers never quite keep still.
      const twitch =
        1 + Math.sin(time * 13 + seed) * 0.1 * (0.35 + 0.65 * idle);
      ctx.strokeStyle = "rgba(255,255,255,0.6)";
      ctx.lineWidth = Math.max(0.75, r * 0.03);
      ctx.beginPath();
      for (const s of [-1, 1])
        for (const [x, y] of [
          [1.78, 0.55],
          [1.52, 0.68],
          [1.25, 0.72],
        ]) {
          ctx.moveTo(r * 1.44, s * r * 0.1);
          ctx.lineTo(r * x, s * r * y * twitch);
        }
      ctx.stroke();
    }
  });
  ctx.restore();
}

// The boulder's pocks and flecks as points on its sphere: latitude across
// the way it rolls, longitude along it (both in radians), size as a share
// of the radius, and whether the mark is dark.
const POCKS: [number, number, number, boolean][] = [
  [0.1, 0.0, 0.3, true],
  [-0.7, 0.9, 0.24, true],
  [0.75, 1.7, 0.22, true],
  [-0.2, 2.5, 0.34, true],
  [0.45, 3.4, 0.26, true],
  [-0.85, 4.1, 0.2, true],
  [0.2, 4.9, 0.3, true],
  [-0.4, 5.7, 0.22, true],
  [0.55, 0.8, 0.12, false],
  [-0.5, 2.0, 0.1, false],
  [0.3, 4.2, 0.12, false],
  [-0.1, 5.4, 0.1, false],
];

// A rolling stone boulder, its centre at [px,py], rolling along [fx,fy].
// `roll` is how far along its way it is, in cells: the pocks on its face
// turn over with it, so it rolls rather than slides, and dust hangs behind
// it. A disarmed one (older recordings) is a ghost of itself; one out of
// sight, drawn where the planner puts it, is the stone in the dark.
export function drawBall(
  ctx: Ctx,
  cell: number,
  px: number,
  py: number,
  [fx, fy]: number[],
  roll: number,
  armed: boolean,
  seen = true,
): void {
  const r = Math.max(cell * 0.36, 2);
  ctx.save();
  if (!armed) ctx.globalAlpha *= 0.45;
  if (!seen) ctx.globalAlpha *= 0.8;
  if (cell < 9) {
    disc(ctx, px, py, r);
    ctx.fillStyle = seen ? "#cdc3b0" : "#5d574d";
    ctx.fill();
    ctx.strokeStyle = "#0b0b10";
    ctx.lineWidth = 1;
    ctx.stroke();
    ctx.restore();
    return;
  }
  // Dust kicked up behind: puffs that thin out with distance.
  if (seen && (fx || fy)) {
    for (const [back, side, size, alpha] of [
      [1.15, -0.45, 0.42, 0.3],
      [1.3, 0.4, 0.36, 0.26],
      [1.75, -0.1, 0.5, 0.18],
      [2.3, 0.3, 0.4, 0.1],
    ]) {
      disc(
        ctx,
        px - fx * r * back - fy * r * side,
        py - fy * r * back + fx * r * side,
        r * size,
      );
      ctx.fillStyle = `rgba(214,198,170,${alpha})`;
      ctx.fill();
    }
  }
  shadow(ctx, cell, px + cell * 0.03, py + cell * 0.04, r * 1.08);
  disc(ctx, px, py, r);
  ctx.fillStyle = "#8f8573";
  ctx.fill();
  // The face turns over as the boulder rolls: each pock rides the sphere
  // around the axis across its way, flattening toward the rim, and is
  // hidden while on the underside.
  ctx.save();
  ctx.clip();
  const turned = (roll * cell) / r;
  for (const [lat, lon, size, dark] of POCKS) {
    const a = lon + turned;
    const facing = Math.cos(a) * Math.cos(lat);
    if (facing <= 0.05) continue;
    const along = r * Math.cos(lat) * Math.sin(a);
    const across = r * Math.sin(lat);
    ctx.beginPath();
    ctx.ellipse(
      px + fx * along - fy * across,
      py + fy * along + fx * across,
      r * size * facing,
      r * size,
      Math.atan2(fy, fx),
      0,
      Math.PI * 2,
    );
    ctx.fillStyle = dark ? "rgba(58,50,40,0.55)" : "rgba(236,226,204,0.5)";
    ctx.fill();
  }
  // The light stays put while the stone turns under it.
  const light = ctx.createRadialGradient(
    px - r * 0.4,
    py - r * 0.45,
    r * 0.05,
    px,
    py,
    r * 1.05,
  );
  light.addColorStop(0, "rgba(255,248,230,0.6)");
  light.addColorStop(0.35, "rgba(255,248,230,0.12)");
  light.addColorStop(0.7, "rgba(0,0,0,0.12)");
  light.addColorStop(1, "rgba(0,0,0,0.6)");
  ctx.fillStyle = light;
  ctx.fillRect(px - r, py - r, r * 2, r * 2);
  if (!seen) {
    ctx.fillStyle = "rgba(8,8,14,0.6)";
    ctx.fillRect(px - r, py - r, r * 2, r * 2);
  }
  ctx.restore();
  // A dark rim reads on plain floor and on a tinted layer.
  disc(ctx, px, py, r);
  ctx.strokeStyle = "#17130e";
  ctx.lineWidth = Math.max(1, cell * 0.06);
  ctx.stroke();
  ctx.restore();
}

// The wood of a trapdoor's planks, and its iron.
const OAK = ["#6e4f2c", "#7c5a34", "#65482a", "#775531"];
const IRON = "#2b2d31";
const IRON_LIT = "#8d9299";

// A trapdoor's leaf of oak planks filling the box, their grain along y:
// seams between the planks and a few strokes of grain on each.
function planks(ctx: Ctx, x: number, y: number, w: number, h: number): void {
  const n = OAK.length;
  const pw = w / n;
  const seam = Math.max(1, h * 0.03);
  for (let i = 0; i < n; i++) {
    ctx.fillStyle = OAK[i];
    ctx.fillRect(x + i * pw, y, pw, h);
    ctx.fillStyle = "rgba(30,18,8,0.35)";
    for (const [at, from, len] of [
      [0.3, 0.08 + i * 0.07, 0.45],
      [0.68, 0.4 - i * 0.06, 0.5],
    ])
      ctx.fillRect(x + (i + at) * pw, y + h * from, seam * 0.5, h * len);
    ctx.fillStyle = "rgba(15,9,4,0.8)";
    if (i) ctx.fillRect(x + i * pw - seam / 2, y, seam, h);
  }
}

// A hatch in the floor, its centre at [px,py], seen from above and lit
// from the top left like the stone around it. One that has not dropped is
// a trapdoor set in a stone curb: oak planks, two iron strap hinges and a
// ring to lift it by. One that has is the open shaft: its walls falling
// away into the dark, the leaf hanging from its hinges against one of
// them, iron spikes glinting at the bottom. A firing that is an inference
// has a dashed red rim. Far out a hatch is a red ring.
export function drawHatch(
  ctx: Ctx,
  cell: number,
  px: number,
  py: number,
  open: boolean,
  inferred = false,
): void {
  ctx.save();
  if (cell < 9) {
    disc(ctx, px, py, Math.max(cell * 0.35, 1.5));
    ctx.strokeStyle = "#ff5252";
    ctx.lineWidth = Math.max(1, cell * 0.1);
    ctx.stroke();
    ctx.restore();
    return;
  }
  // The curb: a stone frame, bright on its lit edges, dark opposite.
  const h = cell * 0.43;
  const d = h * 0.8;
  const edge = Math.max(1, cell * 0.035);
  ctx.fillStyle = "#5d564e";
  ctx.fillRect(px - h, py - h, h * 2, h * 2);
  ctx.fillStyle = "rgba(255,244,225,0.22)";
  ctx.fillRect(px - h, py - h, h * 2, edge);
  ctx.fillRect(px - h, py - h, edge, h * 2);
  ctx.fillStyle = "rgba(0,0,0,0.4)";
  ctx.fillRect(px - h, py + h - edge, h * 2, edge);
  ctx.fillRect(px + h - edge, py - h, edge, h * 2);
  // The curb's four stones meet at its corners.
  ctx.strokeStyle = "rgba(0,0,0,0.45)";
  ctx.lineWidth = Math.max(1, cell * 0.02);
  ctx.beginPath();
  for (const [sx, sy] of [
    [-1, -1],
    [1, -1],
    [1, 1],
    [-1, 1],
  ]) {
    ctx.moveTo(px + sx * h, py + sy * h);
    ctx.lineTo(px + sx * d, py + sy * d);
  }
  ctx.stroke();
  // The hole in the curb, sunk below it.
  ctx.fillStyle = "#070504";
  ctx.fillRect(px - d, py - d, d * 2, d * 2);

  if (!open) {
    planks(ctx, px - d, py - d, d * 2, d * 2);
    // The leaf sits a little below the curb, which shades its lit side.
    ctx.fillStyle = "rgba(0,0,0,0.38)";
    ctx.fillRect(px - d, py - d, d * 2, edge * 1.4);
    ctx.fillRect(px - d, py - d, edge * 1.4, d * 2);
    // Strap hinges from the left edge, each ending in a spearhead.
    const band = cell * 0.075;
    for (const side of [-1, 1]) {
      const y = py + side * d * 0.5;
      ctx.fillStyle = IRON;
      ctx.beginPath();
      ctx.moveTo(px - d, y - band / 2);
      ctx.lineTo(px + d * 0.25, y - band / 2);
      ctx.lineTo(px + d * 0.25, y - band);
      ctx.lineTo(px + d * 0.6, y);
      ctx.lineTo(px + d * 0.25, y + band);
      ctx.lineTo(px + d * 0.25, y + band / 2);
      ctx.lineTo(px - d, y + band / 2);
      ctx.fill();
      // The hinge's knuckle on the curb.
      ctx.fillRect(px - d - band * 0.7, y - band * 0.8, band * 0.9, band * 1.6);
      ctx.fillStyle = "rgba(255,255,255,0.14)";
      ctx.fillRect(px - d, y - band / 2, d * 1.25, band * 0.22);
      ctx.fillStyle = IRON_LIT;
      for (const x of [-0.75, -0.3, 0.15]) {
        disc(ctx, px + d * x, y, cell * 0.014);
        ctx.fill();
      }
    }
    // The ring, lying flat from its staple, and its shadow.
    const rx = px + d * 0.62,
      r = cell * 0.065;
    ctx.lineWidth = Math.max(1, cell * 0.028);
    ctx.strokeStyle = "rgba(0,0,0,0.5)";
    disc(ctx, rx + cell * 0.012, py + r + cell * 0.018, r);
    ctx.stroke();
    ctx.strokeStyle = IRON;
    disc(ctx, rx, py + r, r);
    ctx.stroke();
    ctx.strokeStyle = IRON_LIT;
    ctx.lineWidth = Math.max(1, cell * 0.012);
    ctx.beginPath();
    ctx.arc(rx, py + r, r, Math.PI * 1.05, Math.PI * 1.6);
    ctx.stroke();
    ctx.fillStyle = IRON;
    ctx.fillRect(rx - cell * 0.03, py - cell * 0.02, cell * 0.06, cell * 0.04);
    ctx.restore();
    return;
  }

  // The shaft: four walls narrowing to the floor far below. The walls
  // facing the light (the right one and the bottom one) are the brighter.
  const f = d * 0.45;
  const wall = (ax: number, ay: number, bx: number, by: number, c: string) => {
    ctx.fillStyle = c;
    ctx.beginPath();
    ctx.moveTo(px + ax * d, py + ay * d);
    ctx.lineTo(px + bx * d, py + by * d);
    ctx.lineTo(px + bx * f, py + by * f);
    ctx.lineTo(px + ax * f, py + ay * f);
    ctx.fill();
  };
  wall(-1, -1, 1, -1, "#1c1611");
  wall(-1, 1, -1, -1, "#231c16");
  wall(1, -1, 1, 1, "#4a4037");
  wall(1, 1, -1, 1, "#3d342c");
  // The dark gathers toward the bottom.
  const dark = ctx.createRadialGradient(px, py, f * 0.6, px, py, d * 1.45);
  dark.addColorStop(0, "rgba(0,0,0,0.75)");
  dark.addColorStop(1, "rgba(0,0,0,0)");
  ctx.fillStyle = dark;
  ctx.fillRect(px - d, py - d, d * 2, d * 2);
  ctx.fillStyle = "#030202";
  ctx.fillRect(px - f, py - f, f * 2, f * 2);
  // The leaf hangs from its hinges down the left wall, seen edge on.
  const leaf = d * 0.3;
  planks(ctx, px - d, py - d, leaf, d * 2);
  ctx.fillStyle = "rgba(0,0,0,0.45)";
  ctx.fillRect(px - d, py - d, leaf, d * 2);
  ctx.fillStyle = IRON;
  for (const side of [-1, 1])
    ctx.fillRect(
      px - d - cell * 0.05,
      py + side * d * 0.5 - cell * 0.035,
      leaf + cell * 0.05,
      cell * 0.07,
    );
  // Spikes on the floor, seen point on: a dark foot, a bright tip.
  for (const [x, y] of [
    [-0.6, -0.5],
    [0.1, -0.65],
    [0.6, -0.15],
    [-0.25, 0.05],
    [-0.6, 0.6],
    [0.35, 0.55],
  ]) {
    const sx = px + f * x * 1.1 + f * 0.1,
      sy = py + f * y * 1.1;
    disc(ctx, sx, sy, cell * 0.035);
    ctx.fillStyle = "#3c3f44";
    ctx.fill();
    disc(ctx, sx - cell * 0.006, sy - cell * 0.006, cell * 0.014);
    ctx.fillStyle = "#d5d9df";
    ctx.fill();
  }
  if (inferred) {
    ctx.strokeStyle = "#ff5252";
    ctx.lineWidth = Math.max(1.5, cell * 0.05);
    ctx.setLineDash([Math.max(2, cell * 0.14), Math.max(2, cell * 0.1)]);
    ctx.strokeRect(px - h, py - h, h * 2, h * 2);
  }
  ctx.restore();
}

// The colours of a teleport: the dark of its pit, the violet of its
// light, the pale sparks. The legend's swatches in style.css match.
const PIT = "#12041f";
const VIOLET = "#b388ff";
const SPARK = "#e9dcff";

// A teleport in the floor: a rune ring around a pit of violet light, with
// three arms winding into it, turned by `spin` (radians). A dashed ring
// marks an inferred one. Zoomed far out it is a plain ring; returns whether
// the arms were drawn, which is when it shows its turning.
export function drawVortex(
  ctx: Ctx,
  cell: number,
  px: number,
  py: number,
  spin: number,
  inferred = false,
): boolean {
  const r = cell * 0.44;
  ctx.save();
  ctx.strokeStyle = VIOLET;
  // Zoomed out, a ring the size of its cell, like the stone around it.
  if (cell < SPRITE_FROM) {
    ctx.lineWidth = Math.max(1, cell * 0.15);
    if (inferred) ctx.setLineDash([cell * 0.3, cell * 0.2]);
    disc(ctx, px, py, r);
    ctx.stroke();
    ctx.restore();
    return false;
  }
  ctx.lineWidth = cell * 0.07;
  if (inferred) ctx.setLineDash([cell * 0.14, cell * 0.1]);
  const pit = ctx.createRadialGradient(px, py, 0, px, py, r);
  pit.addColorStop(0, PIT);
  pit.addColorStop(0.45, "#3a1670");
  pit.addColorStop(0.85, "#7c4dcc");
  pit.addColorStop(1, VIOLET);
  disc(ctx, px, py, r);
  ctx.fillStyle = pit;
  ctx.fill();
  ctx.stroke();
  ctx.setLineDash([]);
  // The arms: each winds three quarters of a turn inward, thinning and
  // fading as it goes.
  ctx.lineCap = "round";
  ctx.strokeStyle = SPARK;
  const alpha = ctx.globalAlpha;
  const at = (from: number, k: number): [number, number] => {
    const rad = r * (0.86 - 0.08 * k);
    const a = from + k * 0.52;
    return [px + rad * Math.cos(a), py + rad * Math.sin(a)];
  };
  for (let arm = 0; arm < 3; arm++) {
    const from = spin + (arm * Math.PI * 2) / 3;
    for (let i = 0; i < 9; i++) {
      ctx.globalAlpha = alpha * (1 - i / 11);
      ctx.lineWidth = Math.max(0.75, cell * 0.06 * (1 - i / 10));
      ctx.beginPath();
      ctx.moveTo(...at(from, i));
      ctx.lineTo(...at(from, i + 1));
      ctx.stroke();
    }
  }
  ctx.restore();
  return true;
}

// Where a teleport threw a mouse: a trail of sparks arcing from the vortex
// at [px,py] to a four-pointed star on the landing cell at [tx,ty].
export function drawThrow(
  ctx: Ctx,
  cell: number,
  px: number,
  py: number,
  tx: number,
  ty: number,
): void {
  ctx.save();
  ctx.strokeStyle = VIOLET;
  ctx.lineCap = "round";
  // Everything scales with the cell, so zooming out shrinks it with the
  // map; only a line keeps a hairline.
  const small = cell < SPRITE_FROM;
  ctx.lineWidth = Math.max(1, cell * 0.11);
  ctx.setLineDash(small ? [] : [0, cell * 0.27]);
  // The arc bows to the left of its way by a fifth of its length.
  ctx.beginPath();
  ctx.moveTo(px, py);
  ctx.quadraticCurveTo(
    (px + tx) / 2 + (ty - py) * 0.2,
    (py + ty) / 2 - (tx - px) * 0.2,
    tx,
    ty,
  );
  ctx.stroke();
  ctx.setLineDash([]);
  // Zoomed out, the star fills its cell.
  const r = cell * (small ? 0.5 : 0.3);
  ctx.beginPath();
  for (let i = 0; i < 8; i++) {
    const rad = i % 2 ? r * 0.3 : r;
    const a = (i * Math.PI) / 4;
    ctx.lineTo(tx + rad * Math.sin(a), ty - rad * Math.cos(a));
  }
  ctx.closePath();
  ctx.fillStyle = SPARK;
  ctx.fill();
  ctx.lineWidth = cell * 0.04;
  if (!small) ctx.stroke();
  ctx.restore();
}

function coin(ctx: Ctx, cell: number, px: number, py: number): void {
  const r = cell * 0.2;
  const gold = ctx.createRadialGradient(
    px - r * 0.35,
    py - r * 0.4,
    r * 0.05,
    px,
    py,
    r,
  );
  gold.addColorStop(0, "#fff8cf");
  gold.addColorStop(0.4, "#ffd54f");
  gold.addColorStop(1, "#c98f13");
  disc(ctx, px, py, r);
  ctx.fillStyle = gold;
  ctx.fill();
  ctx.strokeStyle = "#7a5407";
  ctx.lineWidth = Math.max(1, r * 0.14);
  ctx.stroke();
  // The raised edge of the face.
  disc(ctx, px, py, r * 0.62);
  ctx.strokeStyle = "rgba(122,84,7,0.6)";
  ctx.lineWidth = Math.max(0.75, r * 0.1);
  ctx.stroke();
}

// A wedge of cheese, its point to the left: the top face, the cut side
// below it, and holes in both.
function cheese(ctx: Ctx, cell: number, px: number, py: number): void {
  const r = cell * 0.3;
  const tip = [px - r, py - r * 0.1];
  const back = px + r * 0.85;
  ctx.lineJoin = "round";
  ctx.strokeStyle = "#8a5a0c";
  ctx.lineWidth = Math.max(1, r * 0.09);
  ctx.beginPath();
  ctx.moveTo(tip[0], tip[1]);
  ctx.lineTo(back, py + r * 0.3);
  ctx.lineTo(back, py + r * 0.8);
  ctx.lineTo(tip[0], tip[1] + r * 0.42);
  ctx.closePath();
  ctx.fillStyle = "#e6a328";
  ctx.fill();
  ctx.stroke();
  ctx.beginPath();
  ctx.moveTo(tip[0], tip[1]);
  ctx.lineTo(back, py - r * 0.75);
  ctx.lineTo(back, py + r * 0.3);
  ctx.closePath();
  ctx.fillStyle = "#ffdf6b";
  ctx.fill();
  ctx.stroke();
  for (const [x, y, hr, fill] of [
    [0.45, -0.2, 0.15, "#e6a328"],
    [-0.1, -0.08, 0.09, "#e6a328"],
    [0.2, 0.42, 0.1, "#b97a12"],
    [-0.45, 0.22, 0.06, "#b97a12"],
  ] as const) {
    ctx.beginPath();
    ctx.ellipse(
      px + r * x,
      py + r * y,
      r * hr,
      r * hr * 0.8,
      0,
      0,
      Math.PI * 2,
    );
    ctx.fillStyle = fill;
    ctx.fill();
  }
}

// A dead mouse's loot: a burlap sack tied at the neck.
function bag(ctx: Ctx, cell: number, px: number, py: number): void {
  const r = cell * 0.27;
  const cloth = ctx.createRadialGradient(
    px - r * 0.3,
    py - r * 0.1,
    r * 0.1,
    px,
    py + r * 0.2,
    r * 1.1,
  );
  cloth.addColorStop(0, "#c9a26d");
  cloth.addColorStop(1, "#7a5733");
  ctx.fillStyle = cloth;
  ctx.strokeStyle = "#3a2714";
  ctx.lineWidth = Math.max(1, r * 0.1);
  ctx.lineJoin = "round";
  ctx.beginPath();
  ctx.moveTo(px - r * 0.3, py - r * 0.5);
  ctx.bezierCurveTo(px - r * 1.3, py, px - r * 1.0, py + r, px, py + r);
  ctx.bezierCurveTo(
    px + r * 1.0,
    py + r,
    px + r * 1.3,
    py,
    px + r * 0.3,
    py - r * 0.5,
  );
  ctx.lineTo(px + r * 0.5, py - r);
  ctx.lineTo(px - r * 0.5, py - r);
  ctx.closePath();
  ctx.fill();
  ctx.stroke();
  // The cord.
  ctx.strokeStyle = "#e9d8b4";
  ctx.lineWidth = Math.max(1, r * 0.14);
  ctx.beginPath();
  ctx.moveTo(px - r * 0.36, py - r * 0.5);
  ctx.lineTo(px + r * 0.36, py - r * 0.5);
  ctx.stroke();
}

// Loose gear, each a silhouette in its colour: a boot, a belt with its
// buckle, a breastplate, a cap with its brim.
function gear(ctx: Ctx, type: string, cell: number, px: number, py: number) {
  const r = cell * 0.26;
  const at = (x: number, y: number): [number, number] => [
    px + r * x,
    py + r * y,
  ];
  ctx.lineJoin = "round";
  ctx.strokeStyle = "#0b0b10";
  ctx.lineWidth = Math.max(1, r * 0.1);
  ctx.beginPath();
  if (type === "boots") {
    ctx.fillStyle = GEAR.boots;
    ctx.moveTo(...at(-0.4, -1));
    for (const [x, y] of [
      [0.3, -1],
      [0.3, 0.2],
      [1, 0.45],
      [1, 1],
      [-0.4, 1],
    ])
      ctx.lineTo(...at(x, y));
    ctx.closePath();
  } else if (type === "belts") {
    ctx.fillStyle = GEAR.belt;
    ctx.rect(...at(-1, -0.3), r * 2, r * 0.6);
  } else if (type === "armors") {
    ctx.fillStyle = GEAR.armor;
    ctx.moveTo(...at(-0.9, -0.9));
    ctx.lineTo(...at(0.9, -0.9));
    ctx.bezierCurveTo(...at(0.9, 0.4), ...at(0.5, 0.8), ...at(0, 1));
    ctx.bezierCurveTo(...at(-0.5, 0.8), ...at(-0.9, 0.4), ...at(-0.9, -0.9));
  } else {
    ctx.fillStyle = GEAR.cap;
    ctx.arc(px, py + r * 0.2, r * 0.8, Math.PI, 0);
    ctx.lineTo(...at(1.2, 0.2));
    ctx.lineTo(...at(1.2, 0.5));
    ctx.lineTo(...at(-0.8, 0.5));
    ctx.closePath();
  }
  ctx.fill();
  ctx.stroke();
  if (type === "belts") {
    ctx.fillStyle = "#fff3c4";
    ctx.beginPath();
    ctx.rect(...at(-0.3, -0.5), r * 0.6, r);
    ctx.fill();
    ctx.stroke();
  }
}

const FLAT: Record<string, string> = {
  coin: "#ffd54f",
  cheese: "#ffdf6b",
  bag: "#b08a5a",
  boots: GEAR.boots,
  belts: GEAR.belt,
  armors: GEAR.armor,
  caps: GEAR.cap,
};

// A ground item of a type the memory names (world.ts): coin, cheese, bag,
// boots, belts, armors, caps. Zoomed far out it is a dot of its colour.
export function drawItem(
  ctx: Ctx,
  type: string,
  cell: number,
  px: number,
  py: number,
): void {
  if (cell < 9) {
    disc(ctx, px, py, Math.max(1, cell * 0.2));
    ctx.fillStyle = FLAT[type] ?? "#fff";
    ctx.fill();
    return;
  }
  ctx.save();
  shadow(ctx, cell, px, py, cell * (type === "coin" ? 0.2 : 0.27));
  if (type === "coin") coin(ctx, cell, px, py);
  else if (type === "cheese") cheese(ctx, cell, px, py);
  else if (type === "bag") bag(ctx, cell, px, py);
  else gear(ctx, type, cell, px, py);
  ctx.restore();
}

// A fallen mouse's gravestone, the corpse marker of an old game's minimap:
// a chunky grey headstone under a thick dark outline, its side showing,
// two lines cut in its face, standing in a mound of earth. Its centre is
// at [px,py] and it is about two `r` tall. The legend's swatch in
// style.css matches.
export const TOMB_COLOR = "#c9ced4";
export function drawTomb(ctx: Ctx, px: number, py: number, r: number): void {
  ctx.save();
  ctx.translate(px, py);
  ctx.scale(r, r);
  ctx.lineJoin = "round";
  // The stone's outline, x shifted by `dx`: an arch on two straight sides.
  const stone = (dx: number, dy: number) => {
    ctx.beginPath();
    ctx.moveTo(-0.62 + dx, 0.7 + dy);
    ctx.lineTo(-0.62 + dx, -0.3 + dy);
    ctx.arc(-0.08 + dx, -0.3 + dy, 0.54, Math.PI, 0);
    ctx.lineTo(0.46 + dx, 0.7 + dy);
    ctx.closePath();
  };
  ctx.strokeStyle = "#101216";
  ctx.lineWidth = 0.2;
  // The mound, then the stone's side, then its face.
  ctx.beginPath();
  ctx.ellipse(0.02, 0.74, 0.95, 0.26, 0, 0, Math.PI * 2);
  ctx.stroke();
  ctx.fillStyle = "#5a4630";
  ctx.fill();
  stone(0.24, -0.07);
  ctx.stroke();
  ctx.fillStyle = "#6c727a";
  ctx.fill();
  stone(0, 0);
  ctx.stroke();
  const face = ctx.createLinearGradient(-0.6, -0.8, 0.4, 0.7);
  face.addColorStop(0, "#e3e7ec");
  face.addColorStop(1, "#a3a9b1");
  ctx.fillStyle = face;
  ctx.fill();
  if (r >= 7) {
    // The epitaph, and the earth heaped against the foot.
    ctx.strokeStyle = "#5d636b";
    ctx.lineWidth = 0.1;
    ctx.lineCap = "round";
    ctx.beginPath();
    ctx.moveTo(-0.38, -0.3);
    ctx.lineTo(0.22, -0.3);
    ctx.moveTo(-0.38, 0.02);
    ctx.lineTo(0.22, 0.02);
    ctx.stroke();
    ctx.fillStyle = "#6b5338";
    ctx.beginPath();
    ctx.ellipse(-0.05, 0.78, 0.72, 0.14, 0, 0, Math.PI * 2);
    ctx.fill();
  }
  ctx.restore();
}
