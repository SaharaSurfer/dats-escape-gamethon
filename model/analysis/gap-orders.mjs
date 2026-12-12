// bun model/analysis/gap-orders.mjs recordings/test-20*.jsonl > gap-orders.jsonl
import fs from "node:fs";
import path from "node:path";

// Use only cells/walls actually visible at or before the order. Include earlier
// player positions as witnessed floor. Keep different maps' coordinates apart.
const files = Map.groupBy(
  process.argv.slice(2).sort(),
  (file) => path.basename(file).match(/-(\d+-[\w]+)\.jsonl$/)[1],
);
const directions = [
  [1, 0],
  [0, 1],
];
const point = (p) => p?.join(",");
for (const [round, group] of files) {
  const turns = new Map();
  for (const file of group) {
    for (const line of fs.readFileSync(file, "utf8").trimEnd().split("\n")) {
      const t = JSON.parse(line).turn;
      if (t) turns.set(t.state.turnNo, t);
    }
  }
  const memory = new Map(),
    findings = [];
  let orders = 0,
    paths = 0,
    notes = 0;
  for (const [n, t] of [...turns].sort((a, b) => a[0] - b[0])) {
    const s = t.state;
    const see = (ps, kind) => {
      for (const p of ps ?? []) {
        const key = point(p);
        if (!memory.has(key)) memory.set(key, { kind, turn: n });
        else if (memory.get(key).kind !== kind)
          throw Error(round + " changes terrain at " + key);
      }
    };
    see(s.cells, "floor");
    see(
      (s.mice ?? []).map((m) => m.position),
      "floor",
    );
    see(s.walls, "wall");
    see(
      (s.enemy ?? []).map((m) => m.position),
      "floor",
    );
    const previous = turns.get(n - 1);
    const sent = new Map((previous?.moves?.mice ?? []).map((m) => [m.id, m]));
    for (const result of s.moves ?? []) {
      const route = sent.get(result.mouseId)?.path,
        steps = result.steps;
      if (
        !route ||
        !["move", "dash"].includes(result.action) ||
        !(steps > 0 && steps <= route.length)
      )
        continue;
      if (result.action === "dash" && steps === route.length) continue;
      if (
        result.reason !== "teleport" &&
        point(route[steps - 1]) !== point(result.position)
      )
        continue;
      const count =
        steps - Number(["trap", "teleport"].includes(result.reason));
      see(route.slice(0, count), "floor");
    }
    const predicted = new Set((t.debug?.shut ?? []).map(point));
    const is = (p, kind) => memory.get(point(p))?.kind === kind;
    const strict = ([x, y]) =>
      directions.some(
        ([dx, dy]) =>
          is([x - dx, y - dy], "wall") && is([x + dx, y + dy], "wall"),
      );
    const staggered = ([x, y], from) => {
      if (!from || !is(from, "floor")) return false;
      const dx = x - from[0],
        dy = y - from[1];
      if (Math.abs(dx) + Math.abs(dy) !== 1) return false;
      return [-1, 1].some(
        (k) =>
          is([x - k * dy, y + k * dx], "wall") &&
          is([from[0] + k * dy, from[1] - k * dx], "wall"),
      );
    };
    const aims = new Map();
    for (const line of (t.debug?.note ?? "").split("\n")) {
      const m = line.match(/^([\da-f-]+): (.+?) \[(-?\d+),\s*(-?\d+)\] via \[/);
      if (m) {
        aims.set(m[1], { label: m[2], cell: [+m[3], +m[4]] });
        notes++;
      }
    }
    const commands = new Map((t.moves?.mice ?? []).map((m) => [m.id, m]));
    const outcomes = new Map(
      (turns.get(n + 1)?.state.moves ?? []).map((r) => [r.mouseId, r]),
    );
    orders += commands.size;
    for (const id of new Set([...commands.keys(), ...aims.keys()])) {
      const cmd = commands.get(id),
        aim = aims.get(id),
        r = outcomes.get(id);
      const route = cmd?.path ?? [];
      if (route.length) paths++;
      const touches = new Map();
      for (let i = 0; i < route.length; i++) {
        const p = route[i];
        if (memory.has(point(p))) continue;
        const from = i
          ? route[i - 1]
          : s.mice?.find((m) => m.id === id)?.position;
        const direct = strict(p),
          offset = staggered(p, from);
        if (!direct && !offset) continue;
        if (!touches.has(point(p)))
          touches.set(point(p), { p, index: i, direct, offset });
      }
      if (aim && !memory.has(point(aim.cell)) && strict(aim.cell)) {
        const key = point(aim.cell),
          a = touches.get(key) ?? { p: aim.cell, direct: true };
        a.goal = aim.label;
        touches.set(key, a);
      }
      for (const [key, a] of touches) {
        findings.push({
          ...a,
          id,
          turn: n,
          shut: predicted.has(key),
          result: r?.reason ?? (r?.completed ? "completed" : null),
          steps: r?.steps ?? (r ? 0 : null),
          rejected: t.reply?.code !== undefined && t.reply.code !== 0,
          waypoint: !!t.debug?.waypoint,
        });
      }
    }
  }
  for (const a of findings) {
    const future = memory.get(point(a.p));
    a.outcome = future?.kind ?? "unknown";
    a.revealed = future?.turn ?? null;
  }
  console.log(
    JSON.stringify({
      round,
      files: group.length,
      frames: turns.size,
      last: Math.max(...turns.keys()),
      orders,
      paths,
      notes,
      findings,
    }),
  );
}
