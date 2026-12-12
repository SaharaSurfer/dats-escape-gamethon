import { expect, test } from "bun:test";
import { recipients, waypointState } from "../src/waypoints";

test("orders advertises targeted control and takes precedence over the legacy mirror", () => {
  const old = waypointState({ waypoint: [2, 3], teams: { a: 1 } });
  expect(old.targeted).toBe(false);
  expect(old.orders).toEqual([{ position: [2, 3], mice: [] }]);
  expect(waypointState({ orders: [], waypoint: [2, 3] }).orders).toEqual([]);
  expect(waypointState({ orders: [] }).targeted).toBe(true);
  const orders = [
    { position: [2, 3], mice: ["a"] },
    { position: [5, 6], mice: ["b", "c"] },
  ];
  expect(waypointState({ orders, waypoint: [2, 3] }).orders).toEqual(orders);
});

test("groups resolve against the current frame and an empty subset stays empty", () => {
  const { teams } = waypointState({
    orders: [],
    teams: { a: 1, b: 0, c: 1, dead: 0 },
  });
  const living = ["a", "b", "c"];
  const picked = new Set(["a", "dead"]);
  expect(recipients("team1", picked, living, teams)).toEqual(["b"]);
  expect(recipients("team2", picked, living, teams)).toEqual(["a", "c"]);
  expect(recipients("custom", picked, living, teams)).toEqual(["a"]);
  expect(recipients("custom", new Set(), living, teams)).toEqual([]);
  expect(recipients("team2", picked, living, new Map())).toEqual([]);
  expect(recipients("all", picked, living, teams)).toEqual(living);
});
