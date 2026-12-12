// bun model/analysis/frontier-lanes.mjs recording-fragments/*.jsonl
// One sample per round, fog cell and direction, taken on the first eligible turn.
import fs from "node:fs";

const rounds = new Map();
for (const filename of process.argv.slice(2).sort()) {
  for (const line of fs.readFileSync(filename, "utf8").trimEnd().split("\n")) {
    const state = JSON.parse(line).turn?.state;
    if (!state) continue;
    if (!rounds.has(state.roundId)) rounds.set(state.roundId, new Map());
    rounds.get(state.roundId).set(state.turnNo, state);
  }
}

function update(grid, state, width) {
  for (const [x, y] of state.cells ?? []) grid[y * width + x] = 1;
  for (const [x, y] of state.walls ?? []) grid[y * width + x] = 2;
}

function classify(visible, across) {
  if (visible.includes(2)) return "wall already visible ahead";
  if (across.includes(2)) return "parallel wall";
  const floor = across.filter((v) => v === 1).length;
  if (floor === 4) return "4 parallel floors";
  if (floor === 3) return "3 parallel floors";
  if (floor) return "1 or 2 parallel floors";
  return "unobserved parallel lane";
}

for (const [round, byTurn] of rounds) {
  const turns = [...byTurn.values()].sort((a, b) => a.turnNo - b.turnNo);
  const [width, height] = turns[0].size;
  if (width !== 823 || height !== 823) continue; // This audit's radial bands.
  const final = new Uint8Array(width * height);
  const memory = new Uint8Array(final.length);
  const counted = new Set();
  const totals = {};
  for (const state of turns) update(final, state, width);
  for (const state of turns) {
    update(memory, state, width);
    for (const mouse of state.mice ?? []) {
      const [x, y] = mouse.position;
      const origin = y * width + x;
      for (const step of [1, -1, width, -width]) {
        const horizontal = Math.abs(step) === 1;
        const lane = (horizontal ? y : x) % 4;
        if (lane !== 0 && lane !== 3) continue;
        const across = (horizontal ? width : 1) * (lane === 3 ? 1 : -1);
        let distance = 1;
        while (distance < 17 && memory[origin + distance * step] === 1)
          distance++;
        const tip = origin + distance * step;
        if (distance < 2 || distance > 16 || memory[tip] !== 0) continue;
        const radius = Math.hypot(
          (tip % width) - 411,
          Math.floor(tip / width) - 411,
        );
        if (radius <= 20 || radius > 385 || Math.abs(radius - 198.5) < 9)
          continue;
        const key = tip + "/" + step;
        if (counted.has(key)) continue;
        counted.add(key);
        const segment = [tip, tip + step, tip + 2 * step, tip + 3 * step];
        const group = classify(
          segment.map((p) => memory[p]),
          segment.map((p) => memory[p + across]),
        );
        const label = segment.some((p) => final[p] === 2)
          ? "blocked"
          : segment.every((p) => final[p] === 1)
            ? "open"
            : "unresolved";
        const counts = (totals[group] ??= {
          blocked: 0,
          open: 0,
          unresolved: 0,
        });
        counts[label]++;
      }
    }
  }
  console.log(JSON.stringify({ round, totals }));
}
