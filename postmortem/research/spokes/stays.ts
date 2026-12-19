// stays.ts <outdir>: per round, the first squad's stays in components between
// the rings (new note format with corridors), and what the spoke rule does.
import { readFileSync, readdirSync } from "fs";
const dir = process.argv[2];
const re =
  /^spoke: \[(\d+),(\d+)\] (?:component (\d+) rooms, (\d+) corridors, (\d+) junctions, odds (-?[\d.]+), price (\d+)|component (\d+) rooms joins ring 2|off the band)(?:; heads for \[(\d+),(\d+)\] price (\d+))?/;
const rad = (x: number, y: number) => Math.hypot(x - 411, y - 411);
type P = {
  t: number;
  rooms: number;
  c: number;
  j: number;
  odds: number;
  price: number;
  aimP: number;
  aimR: number;
  r: number;
};
type V = { round: string; pts: P[]; end: string };
const visits: V[] = [];
const rounds: { round: string; last: number; reached: boolean; how: string }[] =
  [];
for (const f of readdirSync(dir)
  .filter((f) => f.endsWith(".tsv"))
  .sort()) {
  const round = f.replace(".tsv", "");
  let v: P[] | null = null,
    how = "none",
    last = 0,
    reached = false;
  const close = (end: string) => {
    if (v && v.length >= 2) visits.push({ round, pts: v, end });
    v = null;
  };
  for (const line of readFileSync(dir + "/" + f, "utf8").split("\n")) {
    const c = line.split("\t");
    if (c.length < 5) continue;
    const t = +c[0],
      minR = +c[2];
    last = t;
    if (minR < 201 && !reached) {
      reached = true;
      how = v ? "teleport?" : how == "through" ? "through" : "other";
    }
    const m = re.exec(c[4]);
    if (!m) {
      close(minR < 201 ? "inside" : "x");
      continue;
    }
    if (m[8] !== undefined) {
      close("through");
      if (!reached) how = "through";
      continue;
    }
    if (m[3] === undefined) {
      close("offband");
      continue;
    }
    const p: P = {
      t,
      rooms: +m[3],
      c: +m[4],
      j: +m[5],
      odds: +m[6],
      price: +m[7],
      aimP: m[11] === undefined ? -1 : +m[11],
      aimR: m[9] === undefined ? -1 : rad(+m[9], +m[10]),
      r: rad(+m[1], +m[2]),
    };
    if (v && p.rooms < v[v.length - 1].rooms * 0.6) close("jump");
    if (!v) v = [];
    v.push(p);
  }
  close("end");
  rounds.push({ round, last, reached, how });
}
const final = (v: V) => v.pts[v.pts.length - 1];
const cls = (v: V) =>
  v.end == "through"
    ? "through"
    : final(v).rooms >= 30 && final(v).odds > 3
      ? "spokeish"
      : final(v).rooms >= 30 && final(v).odds < -10
        ? "laby"
        : "small";
const q = (a: number[], x: number) => {
  a = [...a].sort((p, r) => p - r);
  return a.length ? a[Math.min(a.length - 1, Math.floor(a.length * x))] : NaN;
};
console.log(
  "== rounds:",
  rounds.length,
  "crossing:",
  JSON.stringify(
    rounds.reduce((m: any, r) => ((m[r.how] = (m[r.how] || 0) + 1), m), {}),
  ),
);
for (const k of ["through", "spokeish", "laby", "small"]) {
  const vs = visits.filter((v) => cls(v) == k);
  const turns = vs.map((v) => final(v).t - v.pts[0].t + 1);
  // first turn the plan heads for a frontier priced below the leader's component
  const outs = vs
    .map((v) => v.pts.find((p) => p.aimP >= 0 && p.aimP < p.price))
    .filter(Boolean) as P[];
  const outAfter = vs
    .map((v) => {
      const p = v.pts.find((p) => p.aimP >= 0 && p.aimP < p.price);
      return p ? p.t - v.pts[0].t : -1;
    })
    .filter((x) => x >= 0);
  console.log(
    `== ${k}: ${vs.length} stays, ${turns.reduce((a, b) => a + b, 0)} leader turns; stay med ${q(turns, 0.5)} p75 ${q(turns, 0.75)} max ${q(turns, 0.999)}; rule heads out in ${outs.length} of them, after med ${q(outAfter, 0.5)} p75 ${q(outAfter, 0.75)} p90 ${q(outAfter, 0.9)} turns, at rooms med ${q(
      outs.map((p) => p.rooms),
      0.5,
    )}, aim radius: ring ${outs.filter((p) => p.aimR >= 391 && p.aimR < 397.5).length} spawns ${outs.filter((p) => p.aimR >= 397.5).length} band ${outs.filter((p) => p.aimR < 391).length}`,
  );
  if (k == "through" || k == "spokeish")
    for (const v of vs) {
      const min = v.pts.reduce((a, p) => (p.odds < a.odds ? p : a));
      const out = v.pts.find((p) => p.aimP >= 0 && p.aimP < p.price);
      console.log(
        `   ${v.round} t${v.pts[0].t}-${final(v).t} end ${v.end} final ${final(v).rooms}r ${final(v).c}c ${final(v).j}j odds ${final(v).odds}; least odds ${min.odds} at t${min.t} (${min.rooms}r ${min.c}c ${min.j}j)${out ? `; RULE HEADS OUT t${out.t} price ${out.price} for ${out.aimP} at radius ${out.aimR.toFixed(0)}` : ""}`,
      );
    }
}
// what a door of d settled rooms would price: least odds of through stays vs labyrinths at the time settled >= d
for (const d of [8, 12, 16, 20, 24]) {
  const odds = (p: P) =>
    -2.25 +
    (p.c + p.j < d
      ? Math.max(0, 0.435 * p.c - 1.1 * p.j)
      : 0.435 * p.c - 1.1 * p.j);
  const row: string[] = [];
  for (const k of ["through", "spokeish", "laby"]) {
    const vs = visits.filter((v) => cls(v) == k);
    const mins = vs.map((v) => Math.min(...v.pts.map(odds)));
    const firstBelow = vs.map((v) => {
      const p = v.pts.find((p) => odds(p) < -6);
      return p ? p.t - v.pts[0].t : 999;
    });
    row.push(
      `${k}: least odds p10 ${q(mins, 0.1).toFixed(1)} med ${q(mins, 0.5).toFixed(1)}; below -6 in ${firstBelow.filter((x) => x < 999).length}/${vs.length}, after med ${q(
        firstBelow.filter((x) => x < 999),
        0.5,
      )} turns`,
    );
  }
  console.log(`door ${d}: ` + row.join(" | "));
}
