// The offline fixture: a two-turn sample round shaped exactly like the wire
// types, with values taken from contracts/openapi.yml's examples (roundId
// "7-3f9a1c", the wall-truncated move of the rules' API section) and laid
// out as the two ring corridors the rules describe. The middle of the map
// is left unseen on purpose: the state never says where the exit is.
import type { Header, Line, Turn } from "./contracts.gen";
import type { components } from "./game.gen";

type State = components["schemas"]["dto.PlayerResponse"];
type Mouse = components["schemas"]["dto.Mouse"];
type Enemy = components["schemas"]["dto.EnemyMouse"];

// '#' is a seen wall, '.' a seen walkable cell, ' ' never seen: the state
// omits it, and the view must keep it dark. The base offset puts the
// cluster near the spec examples' [187,50].
const BASE = [180, 44];
const MAP = [
  "############     ",
  "#...........     ",
  "#...........     ",
  "#..#####.#####..#",
  "#..#..##.##..#..#",
  "#..#..##.##..#..#",
  "#..#.##   ##..#.#",
  "#......   ......#",
  "#..#.##   ##..#.#",
  "#..#..##.##..#..#",
  "#..#..##.##..#..#",
  "#..#####.#####..#",
  "#    ...........#",
  "#    ...........#",
  "#    ############",
];

const at = (x: number, y: number): number[] => [BASE[0] + x, BASE[1] + y];

const cells: number[][] = [];
const walls: number[][] = [];
MAP.forEach((row, y) =>
  [...row].forEach((c, x) => {
    if (c === ".") cells.push(at(x, y));
    if (c === "#") walls.push(at(x, y));
  }),
);

function mouse(id: number, x: number, y: number, extra: Mouse = {}): Mouse {
  return {
    id: `mouse-${id}`,
    position: at(x, y),
    facing: "up",
    hp: 100,
    speed: 5,
    dashCooldown: 0,
    immunityTurns: 0,
    pocket: {},
    equipment: {},
    ...extra,
  };
}

const squadA: Mouse[] = [
  mouse(1, 1, 1, { equipment: { armor: 1 } }),
  mouse(2, 5, 1, { pocket: { coins: 3, cheese: 1 } }),
  mouse(3, 9, 1, { facing: "right" }),
  mouse(4, 14, 3, { facing: "left", hp: 50, dashCooldown: 2 }),
  mouse(5, 14, 7, {
    facing: "down",
    speed: 7,
    equipment: { boots: 1, belt: 1 },
    pocket: { coins: 5 },
  }),
  mouse(6, 14, 11, { facing: "up" }),
  mouse(7, 5, 7, { facing: "right" }),
  mouse(8, 4, 4, { facing: "right" }),
  mouse(9, 11, 4, { facing: "down" }),
  mouse(10, 6, 12, { facing: "up" }),
];

const enemyA: Enemy[] = [
  {
    id: "5f0c2e9a-7b1d-4c3e-8a6f-0b2d4c6e8a1f",
    position: at(12, 4),
    facing: "down",
    hp: 100,
    speed: 5,
    dashCooldown: 4,
    immunityTurns: 0,
    pocket: { coins: 2 },
    equipment: {},
    teamId: "team-b21f",
    seenBy: ["mouse-4", "mouse-9"],
  },
  {
    id: "097f8d06-1831-4e7b-a869-da71a6a71e18",
    position: at(12, 9),
    facing: "left",
    hp: 65,
    speed: 5,
    dashCooldown: 0,
    immunityTurns: 0,
    pocket: {},
    equipment: { cap: 1 },
    teamId: "team-b21f",
    seenBy: ["mouse-6"],
  },
];

const stateA: State = {
  roundId: "7-3f9a1c",
  turnNo: 125,
  nextTurnIn: 0.6,
  cells,
  walls,
  mice: squadA,
  enemy: enemyA,
  coins: [
    [...at(2, 2), 3],
    [...at(8, 5), 1],
    [...at(12, 8), 2],
  ],
  cheese: [
    [...at(7, 2), 2],
    [...at(13, 12), 1],
  ],
  bags: [{ position: at(10, 12), coins: 2, cheese: 1, boots: 1 }],
  boots: [at(8, 13)],
  belts: [at(10, 2)],
  armors: [at(4, 8)],
  caps: [at(10, 1)],
  traps: [{ type: "ball", position: at(6, 1), facing: "left", active: true }],
};

// The squad's command for turn 125, in the shape of the spec's
// command.Player example: mouse-2's path runs into a wall, mouse-8 steps
// onto a hidden hatch.
const command: components["schemas"]["command.Player"] = {
  roundId: "7-3f9a1c",
  turnNo: 125,
  mice: [
    { id: "mouse-2", path: [at(6, 1), at(7, 1), at(7, 0)] },
    { id: "mouse-5", path: [at(14, 8), at(14, 9)] },
    { id: "mouse-8", path: [at(5, 4)] },
    { id: "mouse-9", path: [at(11, 5)] },
  ],
};

const squadB: Mouse[] = squadA.map((m) => ({ ...m }));
const moved = (id: number, x: number, y: number, extra: Mouse) =>
  Object.assign(squadB[id - 1], extra, { position: at(x, y) });
moved(2, 7, 1, { facing: "right" });
moved(5, 14, 9, { facing: "down" });
moved(8, 5, 4, { facing: "right", hp: 50 });
moved(9, 11, 5, { facing: "down" });

const stateB: State = {
  ...stateA,
  turnNo: 126,
  nextTurnIn: 0.9,
  mice: squadB,
  moves: [
    {
      mouseId: "mouse-2",
      action: "move",
      requested: 3,
      steps: 2,
      completed: false,
      reason: "wall",
      position: at(7, 1),
      facing: "right",
      alive: true,
    },
    {
      mouseId: "mouse-5",
      action: "move",
      requested: 2,
      steps: 2,
      completed: true,
      position: at(14, 9),
      facing: "down",
      alive: true,
    },
    {
      mouseId: "mouse-8",
      action: "move",
      requested: 1,
      steps: 1,
      completed: false,
      reason: "trap",
      position: at(5, 4),
      facing: "right",
      alive: true,
    },
    {
      mouseId: "mouse-9",
      action: "move",
      requested: 1,
      steps: 1,
      completed: true,
      position: at(11, 5),
      facing: "down",
      alive: true,
    },
  ],
  trapEvents: [{ mouseId: "mouse-8", position: at(5, 4), type: "hatch" }],
};

const header: Header = {
  revision: "sample",
  server: "offline",
  round: "7-3f9a1c",
  started: "2026-12-11T15:00:00Z",
};

function turn(n: number, state: State): Turn {
  return {
    received: new Date(Date.parse(header.started) + n * 1500).toISOString(),
    state,
    moves: n === 125 ? command : null,
    reply: n === 125 ? { code: 0, errors: [] } : null,
    debug: null,
    preset: "sample",
    presetBy: "fixture",
    fetchMs: 42,
    planMs: 3,
    sendMs: 27,
  };
}

export const lines: Line[] = [
  { header },
  { turn: turn(125, stateA) },
  { turn: turn(126, stateB) },
];
