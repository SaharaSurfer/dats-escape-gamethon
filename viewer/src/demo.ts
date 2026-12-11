// A synthetic game state from the dto.MoveResponse example in
// contracts/openapi.yml: the example fixes the scalar values, the geometry is
// illustrative. Shown while no live turn or recording is loaded.
import type { State } from "./draw";

type Snake = NonNullable<State["snakes"]>[number];

// Deterministic scatter, so the demo looks the same on every load.
function rng(seed: number): () => number {
  let s = seed;
  return () => {
    s = (s * 1103515245 + 12345) % 2147483648;
    return s / 2147483648;
  };
}

export function demoState(): State {
  const r = rng(42);
  const size = 100;
  const at = (): [number, number, number] => [
    Math.floor(r() * size),
    Math.floor(r() * size),
    Math.floor(r() * 20),
  ];

  const golden: number[][] = [];
  const suspicious: number[][] = [];
  const food: State["food"] = [];
  for (let i = 0; i < 40; i++) {
    const c = at();
    if (i % 12 === 0) {
      golden.push(c);
      food.push({ c, points: 300, type: 1 });
    } else if (i % 12 === 5) {
      suspicious.push(c);
      food.push({ c, points: 0, type: 2 });
    } else {
      // Worth more near the map centre.
      const d = Math.abs(c[0] - 50) + Math.abs(c[1] - 50) + Math.abs(c[2] - 10);
      food.push({ c, points: Math.max(1, Math.round(60 - d / 4)), type: 0 });
    }
  }

  // A few obstacle walls to show fences.
  const fences: number[][] = [];
  for (let i = 0; i < 8; i++) fences.push([30 + i, 30, 2]);
  for (let i = 0; i < 6; i++) fences.push([30, 30 + i, 2]);
  for (let i = 0; i < 5; i++) fences.push([70 + i, 70, 2]);

  const snake = (
    id: string,
    head: [number, number, number],
    dir: [number, number, number],
    len: number,
  ): Snake => ({
    id,
    direction: dir,
    oldDirection: [dir[0], dir[1], dir[2]],
    geometry: Array.from({ length: len }, (_, j) => [
      head[0] - dir[0] * j,
      head[1] - dir[1] * j,
      head[2] - dir[2] * j,
    ]),
    status: "alive",
    deathCount: 0,
    reviveRemainMs: 0,
  });

  return {
    mapSize: [size, size, size],
    name: "player1",
    points: 100,
    turn: 3,
    tickRemainMs: 100,
    reviveTimeoutSec: 3,
    snakes: [
      snake(
        "00000000-0000-0000-0000-000000000000",
        [70, 40, 10],
        [-1, 0, 0],
        7,
      ),
      snake("00000000-0000-0000-0000-000000000001", [30, 65, 5], [0, -1, 0], 4),
      snake("00000000-0000-0000-0000-000000000002", [50, 50, 20], [0, 0, 1], 1),
    ],
    enemies: [
      {
        geometry: [
          [45, 60, 8],
          [46, 60, 8],
          [47, 60, 8],
        ],
        status: "alive",
        kills: 1,
      },
      {
        geometry: [
          [60, 25, 3],
          [60, 26, 3],
        ],
        status: "alive",
        kills: 0,
      },
    ],
    food,
    specialFood: { golden, suspicious },
    fences,
  };
}
