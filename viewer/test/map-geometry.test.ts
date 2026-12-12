import { expect, test } from "bun:test";
import { mapCentre, ringRadii } from "../src/map-geometry";

test("corridor guides use the recorded size and a common portal centre", () => {
  expect(mapCentre({ size: [823, 823] })).toEqual([411, 411]);
  expect(ringRadii({ size: [823, 823] })).toEqual({ outer: 393, inner: 198.5 });
  expect(ringRadii({ size: [911, 911] })).toEqual({ outer: 437, inner: 220.5 });
  expect(mapCentre({ size: [911, 823] })).toEqual([455, 411]);
  expect(ringRadii({ size: [911, 823] })).toEqual({ outer: 393, inner: 198.5 });
  expect(ringRadii({})).toBeUndefined();
});
