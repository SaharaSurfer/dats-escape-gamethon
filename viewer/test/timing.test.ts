import { expect, test } from "bun:test";
import type { Turn } from "../src/contracts.gen";
import { lateCommand, planTime } from "../src/timing";

const frame = (errors: unknown, planMs = 1220.33) =>
  ({ reply: { code: 0, errors }, planMs }) as Turn;

test("even a successful reply code can carry a late rejection for the command's own turn", () => {
  expect(
    lateCommand(frame(["command is for turn 116, the current turn is 117"])),
  ).toEqual({ requested: 116, current: 117 });
  expect(
    lateCommand(
      frame([
        "another error",
        "command is for turn 17, the current turn is 20",
      ]),
    ),
  ).toEqual({ requested: 17, current: 20 });
  expect(planTime(frame([]))).toBe("1220 ms");
});

test("slow accepted plans, unrelated errors and future-turn commands are not late", () => {
  for (const errors of [
    [],
    null,
    {},
    ["rate limit"],
    ["command is for turn 119, the current turn is 118"],
    ["command is for turn 4, the current turn is 4"],
  ]) {
    expect(lateCommand(frame(errors, 1500))).toBeUndefined();
  }
  expect(lateCommand({ reply: null } as Turn)).toBeUndefined();
});
