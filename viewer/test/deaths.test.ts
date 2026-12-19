import { expect, test } from "bun:test";
import { fatalEvents, roundDeaths } from "../src/deaths";
import type { Turn } from "../src/contracts.gen";
const time = (n: number) => new Date(1000 * n).toISOString();
const frame = (
  n: number,
  alive: boolean,
  result?: object,
  trapEvents?: object[],
) =>
  ({
    received: time(n),
    state: {
      turnNo: n,
      roundId: "r",
      mice: alive ? [{ id: "m", hp: 50 }] : [],
      moves: result ? [{ mouseId: "m", position: [4, 3], ...result }] : [],
      trapEvents,
    },
  }) as unknown as Turn;
const log = (n: number, message: string) =>
  JSON.stringify({ time: time(n), message: "mouse m " + message });
const hatch =
  "fell into a hatch at [4 3] and died (HP 50 of 100, at or below half max)";
const ball = "was crushed by a rolling ball at [4 3] (damage 75)";
test("fatal trap result and delayed journal merge under the same mouse and frame", () => {
  const turns = [
    frame(1, true),
    frame(2, false, { reason: "trap", alive: false }),
  ];
  expect(roundDeaths(turns, [])[0].cause).toBe("trap");
  const events = fatalEvents(log(1.9, hatch));
  expect(roundDeaths(turns, events)).toMatchObject([
    { cause: "hatch", frame: 1, detail: "Health before the fall: 50 of 100" },
  ]);
  expect(roundDeaths(turns.slice(0, 1), events)).toBeEmpty();
});
test("stationary ball deaths and repeated lives stay distinct; a late fragment hides earlier deaths", () => {
  const turns = [
    frame(1, true),
    frame(2, false),
    frame(3, true),
    frame(4, false),
  ];
  const events = fatalEvents([log(1.8, ball), log(3.9, ball)].join("\n"));
  expect(roundDeaths(turns, events).map((d) => d.frame)).toEqual([1, 3]);
  expect(roundDeaths(turns.slice(2), events).map((d) => d.frame)).toEqual([1]);
});
test("nonlethal hits, combat, recall and a different mouse's ball do not identify a trap death", () => {
  const events = fatalEvents(
    [
      log(1.2, "fell into a hatch at [4 3] and took damage 50 (HP 50/100)"),
      log(1.3, "was killed by a hit"),
      "{partial",
    ].join("\n"),
  );
  expect(events).toBeEmpty();
  expect(
    roundDeaths(
      [
        frame(2, true, { reason: "trap", alive: true }),
        frame(3, false, { reason: "recalled", alive: false }),
      ],
      events,
    ),
  ).toBeEmpty();
  expect(
    roundDeaths(
      [
        frame(3, false, { reason: "trap", alive: false }, [
          { type: "ball", mouseId: "other", position: [4, 3] },
        ]),
      ],
      events,
    )[0].cause,
  ).toBe("trap");
});
