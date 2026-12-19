import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { safeAt } from "../src/safe";

const turn = (safe?: Turn["safe"]) => ({ safe }) as Turn;

test("a frame's layer is the last full set with later changes applied", () => {
  const turns = [
    turn(),
    turn({
      full: true,
      cells: [
        [1, 1, 1],
        [2, 2, 5],
      ],
    }),
    turn({
      cells: [
        [2, 2, 0],
        [3, 3, 2],
      ],
    }),
    turn(),
    turn({ full: true, cells: [[4, 4, 6]] }),
  ];
  expect(safeAt(turns, 0).size).toBe(0);
  expect([...safeAt(turns, 3)]).toEqual([
    ["1,1", 1],
    ["3,3", 2],
  ]);
  expect([...safeAt(turns, 1)]).toEqual([
    ["1,1", 1],
    ["2,2", 5],
  ]);
  expect([...safeAt(turns, 4)]).toEqual([["4,4", 6]]);
});

// A from-scratch rebuild, as safeAt did before it cached: the last full
// set up to `index` with every later change applied.
const rebuilt = (turns: Turn[], index: number) => {
  let start = index;
  while (start >= 0 && !turns[start]?.safe?.full) start--;
  const out = new Map<string, number>();
  if (start < 0) return [...out];
  for (let i = start; i <= index; i++)
    for (const [x, y, k] of turns[i].safe?.cells ?? []) {
      if (k) out.set(`${x},${y}`, k);
      else out.delete(`${x},${y}`);
    }
  return [...out];
};

const layers = () => [
  turn({ cells: [[9, 9, 1]] }),
  turn({
    full: true,
    cells: [
      [1, 1, 1],
      [2, 2, 5],
    ],
  }),
  turn({ cells: [[2, 2, 0]] }),
  turn({ cells: [[3, 3, 2]] }),
  turn({ cells: [[1, 1, 4]] }),
  turn({ full: true, cells: [[4, 4, 6]] }),
  turn({ cells: [[5, 5, 1]] }),
];

test("stepping forward matches a rebuild at every frame", () => {
  const turns = layers();
  turns.forEach((_, i) =>
    expect([...safeAt(turns, i)]).toEqual(rebuilt(turns, i)),
  );
});

test("seeking back rebuilds", () => {
  const turns = layers();
  safeAt(turns, 4);
  expect([...safeAt(turns, 2)]).toEqual(rebuilt(turns, 2));
  expect([...safeAt(turns, 0)]).toEqual([]);
});

test("a full set between the cached frame and the asked one restarts the layer", () => {
  const turns = layers();
  safeAt(turns, 3);
  expect([...safeAt(turns, 6)]).toEqual([
    ["4,4", 6],
    ["5,5", 1],
  ]);
});

test("another turns array is never served from the cache", () => {
  const turns = layers();
  safeAt(turns, 4);
  const other = layers();
  other[2] = turn({ cells: [[7, 7, 2]] });
  expect([...safeAt(other, 4)]).toEqual(rebuilt(other, 4));
});

test("asking for the same frame again gives the same layer", () => {
  const turns = layers();
  const first = [...safeAt(turns, 3)];
  expect([...safeAt(turns, 3)]).toEqual(first);
  expect(first).toEqual(rebuilt(turns, 3));
});

test("frames pushed to a growing array are applied", () => {
  const turns = layers().slice(0, 3);
  safeAt(turns, 2);
  turns.push(turn({ cells: [[3, 3, 2]] }));
  expect([...safeAt(turns, 3)]).toEqual(rebuilt(turns, 3));
});
