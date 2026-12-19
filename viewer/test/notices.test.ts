import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { noticesAt } from "../src/notices";

const turn = (state: object) => ({ state, moves: null, reply: null }) as Turn;

test("a turn's notices carry what the mouse had the turn before", () => {
  const turns = [
    turn({
      size: [11, 11],
      mice: [
        { id: "a", hp: 80, pocket: { coins: 7 } },
        { id: "b", hp: 40, pocket: { coins: 3 } },
        { id: "c" },
      ],
    }),
    turn({
      size: [11, 11],
      turnNo: 12,
      mice: [{ id: "c" }],
      moves: [{ mouseId: "a", alive: true, position: [5, 5] }],
    }),
  ];
  const deaths = [
    { id: "b", pos: [2, 3], cause: "hatch" as const, frame: 1 },
    { id: "c", pos: [0, 0], cause: "ball" as const, frame: 5 },
  ];
  const [out, lost, ...rest] = noticesAt(turns, 1, deaths);
  expect(rest).toEqual([]);
  expect([out.tone, out.mouse, out.title, out.last?.hp]).toEqual([
    "exit",
    "a",
    "Эвакуировалась · вынесла монет: 7",
    80,
  ]);
  expect([lost.tone, lost.mouse, lost.title, lost.lines]).toEqual([
    "death",
    "b",
    "Провалилась в люк",
    ["ход 12 · клетка [2, 3] · потеряно монет: 3 · осталось на карте: 1"],
  ]);
});
