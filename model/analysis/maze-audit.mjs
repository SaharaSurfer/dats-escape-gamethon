// bun model/analysis/maze-audit.mjs recordings/test-2026*.jsonl
import { readFileSync } from "node:fs";

const arenas = new Map();
for (const file of process.argv.slice(2).sort()) {
  const [header, ...lines] = readFileSync(file, "utf8").trimEnd().split("\n");
  const { round } = JSON.parse(header).header;
  const arena = arenas.get(round) ?? { terrain: new Map(), turns: new Set() };
  arenas.set(round, arena);
  for (const line of lines) {
    const state = JSON.parse(line).turn?.state;
    if (!state) continue;
    arena.turns.add(state.turnNo);
    if (state.size) arena.size = state.size;
    for (const layer of ["cells", "walls"]) {
      for (const pos of state[layer] ?? []) {
        const key = pos.join(",");
        const previous = arena.terrain.get(key);
        if (previous && previous.layer !== layer) {
          throw new Error(`Terrain changed within ${round} at ${key}`);
        }
        if (!previous)
          arena.terrain.set(key, { pos, layer, turn: state.turnNo });
      }
    }
  }
}

const atlas = new Map();
for (const [round, { terrain, turns, size }] of arenas) {
  let matches = 0,
    conflicts = 0;
  let firstConflict;
  const bands = {};
  for (const [key, { pos, layer, turn }] of terrain) {
    const previous = atlas.get(key);
    if (previous === layer) matches++;
    else if (previous !== undefined) {
      conflicts++;
      if (!firstConflict || firstConflict.turn > turn)
        firstConflict = { pos, turn };
    }
    const [x, y] = pos;
    for (const [centre, radius] of [
      [455, 437],
      [411, 393],
    ]) {
      const r = Math.hypot(x - centre, y - centre);
      if (r < radius - 1 || r >= radius + 1) continue;
      const name = `${centre}/${radius}/${x < 200 ? "west" : "other"}`;
      const bin = (bands[name] ??= { cells: 0, walls: 0 });
      bin[layer]++;
    }
  }
  console.log(
    JSON.stringify({
      round,
      size,
      turns: turns.size,
      cells: terrain.size,
      matches,
      conflicts,
      firstConflict,
      bands,
    }),
  );
  // Each round is tested against earlier sightings before it contributes any.
  for (const [key, { layer }] of terrain) atlas.set(key, layer);
}

// All 60 cells in this interior cycle were visible by result frame 740.
const witness = arenas.get("18515-c97240")?.terrain;
if (witness) {
  for (let y = 351; y <= 360; y++) {
    let row = "";
    for (let x = 167; x <= 172; x++) {
      const sighting = witness.get(`${x},${y}`);
      if (!sighting || sighting.turn > 740) row += "?";
      else row += sighting.layer === "cells" ? "." : "#";
    }
    console.log(row);
  }
}
