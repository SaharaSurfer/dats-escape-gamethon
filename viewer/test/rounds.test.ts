import { expect, test } from "bun:test";
import { groupRounds } from "../src/rounds";

test("a round split over files by a restart is one entry, newest round first whatever the server", () => {
  const rounds = groupRounds([
    "final-20261212-145501-18571-8719f4.jsonl",
    "final-20261212-150952-18571-8719f4.jsonl",
    "sim-20261213-210858-1-401-frontier-1797196138.jsonl",
    "test-20261212-120000-18512-a857d0.jsonl",
  ]);
  expect(rounds.map((r) => [r.key, r.title, r.when, r.files.length])).toEqual([
    ["sim-1-401-frontier-1797196138", "сим 1", "13.12 21:08", 1],
    ["final-18571-8719f4", "18571", "12.12 14:55", 2],
    ["test-18512-a857d0", "18512", "12.12 12:00", 1],
  ]);
});

test("a file named otherwise is a round of its own", () => {
  expect(groupRounds(["old.jsonl"])[0]).toMatchObject({
    key: "old.jsonl",
    title: "old.jsonl",
    files: ["old.jsonl"],
  });
});
