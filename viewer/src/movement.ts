import type { Turn } from "./contracts.gen";
import type { components } from "./game.gen";

type State = components["schemas"]["dto.PlayerResponse"];
type Moves = components["schemas"]["command.Player"];
type Reply = components["schemas"]["gamesdk.PublicError"];

type Route = { id: string; cells: number[][] };
const point = (p?: number[]): p is number[] =>
  !!p && p.length === 2 && p.every(Number.isInteger);
const same = (a: number[], b: number[]) => a[0] === b[0] && a[1] === b[1];

export function routes(t: Turn): Route[] {
  const state = t.state as State;
  const moves = t.moves as Moves | null;
  const reply = t.reply as Reply | null;
  if (
    !moves ||
    moves.recall ||
    reply?.code ||
    reply?.errors?.length ||
    (moves.turnNo !== undefined && moves.turnNo !== state.turnNo) ||
    (moves.roundId && moves.roundId !== state.roundId)
  )
    return [];
  const paths: Route[] = [];
  for (const cmd of moves.mice ?? []) {
    const from = state.mice?.find((m) => m.id === cmd.id)?.position;
    if (!cmd.id || !point(from) || !cmd.path?.length) continue;
    // The enemy cell at the end of a dash is a target, not a footstep.
    const cells = [from, ...(cmd.target ? cmd.path.slice(0, -1) : cmd.path)];
    if (
      cells.every(
        (p, i) =>
          point(p) &&
          (i === 0 ||
            Math.abs(p[0] - cells[i - 1][0]) +
              Math.abs(p[1] - cells[i - 1][1]) ===
              1),
      )
    )
      paths.push({ id: cmd.id, cells });
  }
  return paths;
}

export function movement(previous: Turn | undefined, turn: Turn) {
  const state = turn.state as State;
  const before = previous?.state as State | undefined;
  const visited: Route[] = [];
  const teleports: { entry?: number[]; landing: number[] }[] = [];
  for (const m of state.mice ?? [])
    if (m.id && point(m.position))
      visited.push({ id: m.id, cells: [m.position] });
  const consecutive =
    !!previous &&
    before?.turnNo !== undefined &&
    before.roundId === state.roundId &&
    before.turnNo + 1 === state.turnNo;
  const plans = consecutive ? routes(previous!) : [];
  for (const r of state.moves ?? []) {
    if (!r.mouseId || !point(r.position)) continue;
    if (r.action !== "move" && r.action !== "dash" && r.reason !== "teleport")
      continue;
    const steps = r.steps ?? 0;
    const path = plans.find((p) => p.id === r.mouseId)?.cells;
    const entry =
      consecutive && steps === 0
        ? before?.mice?.find((m) => m.id === r.mouseId)?.position
        : path?.[steps];
    if (r.reason === "teleport") teleports.push({ entry, landing: r.position });
    if (
      steps > 0 &&
      path &&
      point(entry) &&
      (r.reason === "teleport" || same(entry, r.position))
    ) {
      visited.push({ id: r.mouseId, cells: path.slice(0, steps + 1) });
    }
  }
  return { visited, teleports };
}

// Cache geometry in map coordinates. Panning reuses it; rewinding rebuilds
// only up to the selected frame, so later moves never leak into a replay.
let recording: Turn[] | undefined;
let last = -1;
const trails: { turn: number; paths: Map<string, Path2D> }[] = [];
const turnAt = (turns: Turn[], i: number) =>
  (turns[i].state as State).turnNo ?? i;

export const trailOpacity = (age: number, lifetime: number) =>
  lifetime > 0 && age >= 0 ? 0.6 * Math.max(0, 1 - age / lifetime) : 0;
let entrances: Path2D;
let landings: Path2D;
function trace(path: Path2D, cells: number[][]) {
  path.moveTo(cells[0][0], cells[0][1]);
  for (const [x, y] of cells.slice(1)) path.lineTo(x, y);
}

const colours = ["#65d4ff", "#ffac68", "#c7a6ff", "#8fe0ad", "#ff93b9"];
export const trailColour = (number: string) =>
  colours[(Number(number) - 1) % colours.length] ?? colours[0];

export function drawMovement(
  ctx: CanvasRenderingContext2D,
  turns: Turn[],
  index: number,
  cell: number,
  ox: number,
  oy: number,
  mouseNo: (id: string) => string,
  lifetime: number,
) {
  if (recording !== turns || index < last) {
    recording = turns;
    last = -1;
    trails.length = 0;
    entrances = new Path2D();
    landings = new Path2D();
  }
  for (; last < index;) {
    last++;
    const frame = movement(turns[last - 1], turns[last]);
    const paths = new Map<string, Path2D>();
    trails.push({ turn: turnAt(turns, last), paths });
    for (const { id, cells } of frame.visited) {
      let path = paths.get(id);
      if (!path) {
        path = new Path2D();
        paths.set(id, path);
      }
      if (cells.length === 1) {
        const [x, y] = cells[0];
        path.moveTo(x - 0.08, y);
        path.lineTo(x + 0.08, y);
      } else trace(path, cells);
    }
    for (const {
      entry,
      landing: [x, y],
    } of frame.teleports) {
      if (point(entry))
        entrances.rect(entry[0] - 0.32, entry[1] - 0.32, 0.64, 0.64);
      landings.moveTo(x + 0.26, y);
      landings.arc(x, y, 0.26, 0, Math.PI * 2);
    }
  }
  ctx.save();
  ctx.translate(ox + cell / 2, oy + cell / 2);
  ctx.scale(cell, cell);
  ctx.lineJoin = "round";
  ctx.lineCap = "round";
  const colour = (id: string) => trailColour(mouseNo(id));
  ctx.lineWidth = Math.max(0.14, 0.8 / cell);
  const now = turnAt(turns, index);
  let first = index;
  while (first > 0 && now - trails[first - 1].turn < lifetime) first--;
  for (let i = first; i <= index; i++) {
    const opacity = trailOpacity(now - trails[i].turn, lifetime);
    if (!opacity) continue;
    ctx.globalAlpha = opacity;
    for (const [id, path] of trails[i].paths) {
      ctx.strokeStyle = colour(id);
      ctx.stroke(path);
    }
  }
  ctx.globalAlpha = 1;
  ctx.lineWidth = Math.max(0.09, 1 / cell);
  ctx.strokeStyle = "#c8a4ff";
  ctx.stroke(entrances);
  ctx.stroke(landings);
  for (const { id, cells } of routes(turns[index])) {
    if (cells.length < 2) continue;
    ctx.strokeStyle = colour(id);
    ctx.fillStyle = colour(id);
    const [x, y] = cells[cells.length - 1],
      prev = cells[cells.length - 2];
    const path = new Path2D();
    trace(path, cells);
    ctx.setLineDash([0.38, 0.22]);
    ctx.lineWidth = Math.max(0.18, 1.3 / cell);
    ctx.stroke(path);
    ctx.setLineDash([]);
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(Math.atan2(y - prev[1], x - prev[0]));
    ctx.beginPath();
    ctx.moveTo(0.3, 0);
    ctx.lineTo(-0.23, -0.22);
    ctx.lineTo(-0.23, 0.22);
    ctx.closePath();
    ctx.fill();
    ctx.restore();
    if (cell >= 13) {
      ctx.font = "bold .40px sans-serif";
      ctx.textAlign = "left";
      ctx.fillText(mouseNo(id), x + 0.27, y - 0.18);
    }
  }
  ctx.restore();
}
