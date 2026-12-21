// The way each mover took from the turn before to this one, so the map
// can show it under way instead of jumping once a turn. The viewer learns
// of a move only after it happened, so a glide replays the last turn's
// move while this turn's is being played.
import type { Turn } from "./contracts.gen";
import type { components } from "./game.gen";
import { movement } from "./movement";
import { FACING } from "./world";

type State = components["schemas"]["dto.PlayerResponse"];

// Cells a ball rolls in a turn (model/balls.go, ballSpeed).
const BALL_SPEED = 6;

// The farthest a mouse seen on both turns glides in a straight line when
// its route is unknown; a longer jump is a throw or a respawn, and snaps.
const FAR = 20;

export interface Glides {
  // Our mice and the enemies, by id: the cells passed, start to end. One
  // that stood has the one cell.
  units: Map<string, number[][]>;
  // The same for state.traps, by index; only balls have one.
  traps: (number[][] | undefined)[];
  // The same for the balls the planner places, seen or not (the lane
  // layer's `at`), by index.
  rings: number[][][];
}

export const noGlides = (): Glides => ({
  units: new Map(),
  traps: [],
  rings: [],
});

const point = (p?: number[]): p is number[] => !!p && p.length === 2;
const same = (a: number[], b: number[]) => a[0] === b[0] && a[1] === b[1];

// Whether `turn` is the turn right after `previous` in one round.
export function follows(previous: Turn | undefined, turn: Turn): boolean {
  const before = previous?.state as State | undefined;
  const now = turn.state as State | undefined;
  return (
    !!before &&
    !!now &&
    before.roundId === now.roundId &&
    before.turnNo !== undefined &&
    before.turnNo + 1 === now.turnNo
  );
}

// The glides from `previous` to `turn`; none unless one turn follows the
// other.
export function glides(previous: Turn | undefined, turn: Turn): Glides {
  const out = noGlides();
  if (!follows(previous, turn)) return out;
  const before = previous!.state as State;
  const now = turn.state as State;

  // Our mice walk the route they were sent, as far as the server let
  // them; one that took a teleport walks to its entrance, then lands.
  const walked = new Map<string, number[][]>();
  for (const { id, cells } of movement(previous, turn).visited)
    if (cells.length > 1) walked.set(id, cells);
  const straight = (
    id: string | undefined,
    was: number[] | undefined,
    is: number[] | undefined,
  ) => {
    if (!id || !point(is)) return;
    const far =
      !point(was) || Math.abs(was[0] - is[0]) + Math.abs(was[1] - is[1]) > FAR;
    out.units.set(id, far || same(was, is) ? [is] : [was, is]);
  };
  for (const m of now.mice ?? []) {
    const route = m.id && walked.get(m.id);
    if (route) out.units.set(m.id!, route);
    else
      straight(
        m.id,
        before.mice?.find((x) => x.id === m.id)?.position,
        m.position,
      );
  }
  for (const e of now.enemy ?? [])
    straight(
      e.id,
      before.enemy?.find((x) => x.id === e.id)?.position,
      e.position,
    );

  // Balls carry no id: each pairs with the nearest ball of the turn
  // before on its line, within one turn's roll.
  const used = new Set<number>();
  out.traps = (now.traps ?? []).map((t) => {
    const dir = FACING[t.facing ?? ""];
    if (t.type !== "ball" || !point(t.position) || !dir) return;
    const axis = dir[0] ? 0 : 1;
    let best = -1;
    (before.traps ?? []).forEach((b, i) => {
      const d = FACING[b.facing ?? ""];
      if (
        used.has(i) ||
        b.type !== "ball" ||
        !point(b.position) ||
        !d ||
        (d[0] ? 0 : 1) !== axis ||
        b.position[1 - axis] !== t.position![1 - axis] ||
        Math.abs(b.position[axis] - t.position![axis]) > BALL_SPEED
      )
        return;
      if (
        best < 0 ||
        Math.abs(b.position[axis] - t.position![axis]) <
          Math.abs(before.traps![best].position![axis] - t.position![axis])
      )
        best = i;
    });
    if (best < 0) return [t.position];
    used.add(best);
    const from = before.traps![best];
    return ballPath(
      from.position!,
      FACING[from.facing!][axis],
      t.position,
      dir[axis],
      axis,
    );
  });

  // The planner's balls carry neither id nor facing: each pairs with the
  // nearest one of the turn before on its row or column, and the cells
  // the planner held swept that turn say whether it turned on the way.
  const were = previous!.lanes?.at ?? [];
  const swept = previous!.lanes?.now ?? [];
  const taken = new Set<number>();
  out.rings = (turn.lanes?.at ?? []).map((p) => {
    let best = -1,
      gap = BALL_SPEED + 1;
    were.forEach((q, i) => {
      const d = Math.abs(q[0] - p[0]) + Math.abs(q[1] - p[1]);
      if (!taken.has(i) && (q[0] === p[0] || q[1] === p[1]) && d < gap)
        [best, gap] = [i, d];
    });
    if (best < 0) return [p];
    taken.add(best);
    const q = were[best];
    if (same(q, p)) return [p];
    const axis = q[0] === p[0] ? 1 : 0;
    const lo = Math.min(q[axis], p[axis]),
      hi = Math.max(q[axis], p[axis]);
    for (const run of swept) {
      if (
        run[1 - axis] !== p[1 - axis] ||
        run[3 - axis] !== p[1 - axis] ||
        run[axis] > lo ||
        run[2 + axis] < hi
      )
        continue;
      const end = run[axis] < lo ? run[axis] : run[2 + axis];
      if (end === lo || end === hi) break;
      const turnAt = [...p];
      turnAt[axis] = end;
      return [q, turnAt, p];
    }
    return [q, p];
  });
  return out;
}

// The glides into a turn that came while the glides into the one before
// were the share `progress` done: each mover first finishes the way it
// was on, from where it is, so it never jumps. One that is not where its
// old way ended (it took a teleport) starts afresh.
export function carry(old: Glides, progress: number, next: Glides): Glides {
  if (progress >= 1) return next;
  const joiner = (paths: Iterable<number[][] | undefined>) => {
    const ends = new Map<string, number[][]>();
    for (const p of paths)
      if (p && p.length > 1) ends.set(p[p.length - 1].join(), p);
    return (p: number[][]) => {
      const before = ends.get(p[0].join());
      return before ? [...rest(before, progress), ...p.slice(1)] : p;
    };
  };
  const unit = joiner(old.units.values());
  const trap = joiner(old.traps);
  const ring = joiner(old.rings);
  return {
    units: new Map([...next.units].map(([id, p]) => [id, unit(p)])),
    traps: next.traps.map((p) => p && trap(p)),
    rings: next.rings.map(ring),
  };
}

// The same glides, with a ball that has just come into sight rolling in on
// the way of the planner's ball it turned out to be: no ball in sight the
// turn before pairs with it, so its own glide is only where it is.
export function sighted(g: Glides, turn: Turn): Glides {
  const placed = new Map(
    (turn.lanes?.at ?? []).map((p, i) => [p.join(), g.rings[i]]),
  );
  return {
    ...g,
    traps: g.traps.map((p) =>
      p?.length === 1 ? (placed.get(p[0].join()) ?? p) : p,
    ),
  };
}

// What is left of a path past the share `t` of it, from the point there.
function rest(path: number[][], t: number): number[][] {
  const { at } = along(path, t);
  const lengths = path
    .slice(1)
    .map((p, i) => Math.hypot(p[0] - path[i][0], p[1] - path[i][1]));
  let left = Math.max(0, Math.min(1, t)) * lengths.reduce((a, b) => a + b, 0);
  let i = 0;
  for (; i < lengths.length - 1 && left > lengths[i]; i++) left -= lengths[i];
  return [at, ...path.slice(i + 1)];
}

// A ball's way from `from`, where it faced along `was` (1 or -1 on the
// axis), to `to`, where it faces `is`: straight, or out to the wall and
// back when it turned, the turn placed so the whole roll is BALL_SPEED.
function ballPath(
  from: number[],
  was: number,
  to: number[],
  is: number,
  axis: number,
): number[][] | undefined {
  if (same(from, to)) return;
  if (was === is) return [from, to];
  const twice = from[axis] + to[axis] + was * BALL_SPEED;
  const end = twice / 2;
  if (twice % 2 || was * end < was * from[axis] || was * end < was * to[axis])
    return [from, to];
  const turn = [...to];
  turn[axis] = end;
  return [from, turn, to];
}

// The point the share `t` (0 to 1) of the way along a path, by length, and
// the step of the stretch it lies on.
export function along(
  path: number[][],
  t: number,
): { at: number[]; heading: number[] } {
  const lengths = path
    .slice(1)
    .map((p, i) => Math.hypot(p[0] - path[i][0], p[1] - path[i][1]));
  let left = Math.max(0, Math.min(1, t)) * lengths.reduce((a, b) => a + b, 0);
  for (let i = 0; i < lengths.length; i++) {
    const n = lengths[i];
    if (left > n && i < lengths.length - 1) {
      left -= n;
      continue;
    }
    const [ax, ay] = path[i],
      [bx, by] = path[i + 1];
    const k = n ? Math.min(1, left / n) : 1;
    return {
      at: [ax + (bx - ax) * k, ay + (by - ay) * k],
      heading: [Math.sign(bx - ax), Math.sign(by - ay)],
    };
  }
  return { at: path[path.length - 1], heading: [0, 0] };
}

// How far to either side of a mover its way is read to tell where it
// faces, in cells: it turns through a corner rather than at it.
const TURN_REACH = 0.45;

// A mover the share `t` of the way along its path, turning through the
// corners: where it is, the unit vector it faces along, and how hard it is
// turning there (radians, clockwise on screen). Nothing for a path with
// no length.
export function carried(
  path: number[][],
  t: number,
): { at: number[]; heading: number[]; bend: number } | undefined {
  let total = 0;
  for (let i = 1; i < path.length; i++)
    total += Math.hypot(
      path[i][0] - path[i - 1][0],
      path[i][1] - path[i - 1][1],
    );
  if (!total) return;
  const run = Math.max(0, Math.min(1, t)) * total;
  const point = (d: number) =>
    along(path, Math.max(0, Math.min(1, d / total))).at;
  const a = point(run - TURN_REACH),
    at = point(run),
    b = point(run + TURN_REACH);
  const span = Math.hypot(b[0] - a[0], b[1] - a[1]);
  // Doubling straight back, it faces the way of its stretch.
  const heading = span
    ? [(b[0] - a[0]) / span, (b[1] - a[1]) / span]
    : along(path, t).heading;
  const into = Math.atan2(at[1] - a[1], at[0] - a[0]),
    out = Math.atan2(b[1] - at[1], b[0] - at[0]);
  const turning =
    (at[0] !== a[0] || at[1] !== a[1]) && (b[0] !== at[0] || b[1] !== at[1]);
  return {
    at,
    heading,
    bend: turning ? Math.atan2(Math.sin(out - into), Math.cos(out - into)) : 0,
  };
}
