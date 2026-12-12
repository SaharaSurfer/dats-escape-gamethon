// The offline fixture: a three-turn sample round shaped exactly like the
// wire types, with values taken from contracts/openapi.yml's examples
// (roundId "7-3f9a1c") and laid out as the two ring corridors the rules
// describe. The middle of the map is left unseen on purpose: the state
// never says where the exit is. Turn 125 carries the planner's note in
// bot/planner's format: four mice claim the four visible coins in id
// order, the rest head for the guessed exit. Turn 127 drops the hatch
// event and the second enemy, so the map shows both memories: the dim trap
// site and the enemy ghost.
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
  "#..#..#   #..#..#",
  "#......   ......#",
  "#..#..#   #..#..#",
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
    [...at(8, 1), 1],
    [...at(8, 5), 1],
    [...at(12, 8), 2],
  ],
  cheese: [
    [...at(7, 2), 2],
    [...at(13, 12), 1],
  ],
  bags: [{ position: at(10, 12), coins: 2, cheese: 1, boots: 1 }],
  boots: [at(15, 12)],
  belts: [at(10, 2)],
  armors: [at(4, 8)],
  caps: [at(10, 1)],
  traps: [{ type: "ball", position: at(10, 13), facing: "left", active: true }],
};

// The squad's command for turn 125: the coin run of the planner's coin-to-
// exit story. mouse-8 steps onto a hidden hatch; the exit cells in the note
// are the planner's guess (OQ2), not a state fact.
const command: components["schemas"]["command.Player"] = {
  roundId: "7-3f9a1c",
  turnNo: 125,
  mice: [
    { id: "mouse-1", path: [at(2, 1), at(2, 2)] },
    { id: "mouse-2", path: [at(6, 1), at(7, 1), at(8, 1)] },
    { id: "mouse-3", path: [at(8, 1), at(8, 2), at(8, 3), at(8, 4), at(8, 5)] },
    {
      id: "mouse-4",
      path: [at(14, 4), at(14, 5), at(14, 6), at(14, 7), at(14, 8)],
    },
    {
      id: "mouse-5",
      path: [at(14, 8), at(14, 9), at(14, 10), at(14, 11), at(14, 12)],
    },
    {
      id: "mouse-6",
      path: [at(14, 10), at(14, 9), at(14, 8), at(14, 7), at(13, 7)],
    },
    { id: "mouse-7", path: [at(4, 7), at(3, 7), at(2, 7)] },
    { id: "mouse-8", path: [at(5, 4)] },
    { id: "mouse-9", path: [at(11, 5), at(11, 6), at(11, 7), at(10, 7)] },
    { id: "mouse-10", path: [at(5, 12)] },
  ],
};

const note = [
  "mouse-1: coin [182,46] via [182,46]",
  "mouse-2: coin [188,45] via [188,45]",
  "mouse-3: coin [188,49] via [188,49]",
  "mouse-4: coin [192,52] via [194,52]",
  "mouse-5: exit [189,51] via [194,56]",
  "mouse-6: exit [189,51] via [193,51]",
  "mouse-7: exit [189,51] via [182,51]",
  "mouse-8: exit [189,51] via [185,48]",
  "mouse-9: exit [189,51] via [190,51]",
  "mouse-10: exit [189,51] via [185,56]",
].join("\n");

const squadB: Mouse[] = squadA.map((m) => ({ ...m }));
const moved = (id: number, x: number, y: number, extra: Mouse) =>
  Object.assign(squadB[id - 1], extra, { position: at(x, y) });
moved(1, 2, 2, { facing: "down", pocket: { coins: 3 } });
moved(2, 8, 1, { facing: "right", pocket: { coins: 4, cheese: 1 } });
moved(3, 8, 5, { facing: "down", pocket: { coins: 1 } });
moved(4, 14, 8, { facing: "down" });
moved(5, 14, 12, { facing: "down" });
moved(6, 13, 7, { facing: "left" });
moved(7, 2, 7, { facing: "left" });
moved(8, 5, 4, { facing: "right", hp: 50 });
moved(9, 10, 7, { facing: "left" });
moved(10, 5, 12, { facing: "left" });

const moveOf = (
  id: number,
  requested: number,
  x: number,
  y: number,
  facing: string,
  extra: components["schemas"]["dto.MoveResult"] = {},
): components["schemas"]["dto.MoveResult"] => ({
  mouseId: `mouse-${id}`,
  action: "move",
  requested,
  steps: requested,
  completed: true,
  position: at(x, y),
  facing,
  alive: true,
  ...extra,
});

const stateB: State = {
  ...stateA,
  turnNo: 126,
  nextTurnIn: 0.9,
  mice: squadB,
  coins: [[...at(12, 8), 2]],
  moves: [
    moveOf(1, 2, 2, 2, "down"),
    moveOf(2, 3, 8, 1, "right"),
    moveOf(3, 5, 8, 5, "down"),
    moveOf(4, 5, 14, 8, "down"),
    moveOf(5, 5, 14, 12, "down"),
    moveOf(6, 5, 13, 7, "left"),
    moveOf(7, 3, 2, 7, "left"),
    moveOf(8, 1, 5, 4, "right", { completed: false, reason: "trap" }),
    moveOf(9, 4, 10, 7, "left"),
    moveOf(10, 1, 5, 12, "left"),
  ],
  trapEvents: [{ mouseId: "mouse-8", position: at(5, 4), type: "hatch" }],
};

// Turn 127: the hatch fired last turn and is out of sight now, one enemy
// left the squad's view, and the visible cheese and coins are gone — all
// three stay on the map as dim memories.
const stateC: State = {
  ...stateB,
  turnNo: 127,
  moves: undefined,
  trapEvents: [],
  enemy: enemyA.slice(0, 1),
  cheese: [],
  coins: [],
};

const header: Header = {
  revision: "sample",
  server: "offline",
  round: "7-3f9a1c",
  started: "2026-12-11T15:00:00Z",
};

function turn(
  n: number,
  state: State,
  mismatches: Turn["mismatches"] = [],
): Turn {
  return {
    received: new Date(Date.parse(header.started) + n * 1500).toISOString(),
    state,
    moves: n === 125 ? command : null,
    reply: n === 125 ? { code: 0, errors: [] } : null,
    debug:
      n === 125
        ? {
            note,
            // The seam's mark and hud shapes, as docs/ZONES.md defines them:
            // the fixture fabricates what the planner will emit once it
            // draws its own decisions.
            shut: [at(12, 0), at(13, 0)],
            marks: [
              {
                position: at(1, 1),
                to: at(2, 2),
                shape: "arrow",
                colour: "#4fc3f7",
                label: "mouse-1 coin",
              },
              {
                position: at(10, 13),
                shape: "ring",
                colour: "#ff5252",
                label: "ball",
              },
            ],
            hud: [
              { key: "claimed", value: "4 coins by 4 mice" },
              { key: "exit guess", value: "[189,51] (OQ2)" },
            ],
          }
        : null,
    mismatches,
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
  // One fabricated mismatch, to exercise the mismatch panel and the red
  // tick on the timing strip.
  { turn: turn(126, stateB, [{ rule: "ball-sweep", mouseId: "mouse-5" }]) },
  { turn: turn(127, stateC) },
];
