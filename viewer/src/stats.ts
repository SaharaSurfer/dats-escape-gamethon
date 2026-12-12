// Per-recording statistics, agreed at kickoff (mail #9, ModelZone): the
// arrival rhythm, missed turns, movement result counts by reason, and the
// squad's pockets at the final observation. Pocket totals stay distinct
// from delivered coins: the arena names no score, so nothing here claims
// to be one.
import { evacuated } from "./exit";
import type { State } from "./draw";
import type { Turn } from "./contracts.gen";
import { health, medianGap } from "./timing";

export interface RoundStats {
  turns: number;
  evacuated: number;
  missed: number;
  slow: number;
  reasons: Record<string, number>;
  coins: number;
  cheese: number;
  mismatchTurns: number;
  rules: Record<string, number>;
}

export function roundStats(turns: Turn[]): RoundStats {
  const reasons: Record<string, number> = {};
  let exits = 0;
  for (const t of turns) {
    const arena = t.state as State;
    for (const m of arena.moves ?? []) {
      if (evacuated(arena, m)) exits++;
      const r = m.reason ?? "ok";
      reasons[r] = (reasons[r] ?? 0) + 1;
    }
  }
  const mice =
    (
      turns.at(-1)?.state as {
        mice?: { pocket?: { coins?: number; cheese?: number } }[];
      }
    ).mice ?? [];
  const rules: Record<string, number> = {};
  let mismatchTurns = 0;
  for (const t of turns) {
    const ms = t.mismatches ?? [];
    if (ms.length) mismatchTurns++;
    for (const m of ms) rules[m.rule] = (rules[m.rule] ?? 0) + 1;
  }
  const hs = health(turns);
  return {
    turns: turns.length,
    evacuated: exits,
    missed: hs.filter((h) => h === "missed").length,
    slow: hs.filter((h) => h === "slow").length,
    reasons,
    coins: mice.reduce((s, m) => s + (m.pocket?.coins ?? 0), 0),
    cheese: mice.reduce((s, m) => s + (m.pocket?.cheese ?? 0), 0),
    mismatchTurns,
    rules,
  };
}

export { medianGap };

// A recording's header read from its first bytes, the way the rounds list
// labels every file without downloading it: the bot's file server honours
// HTTP Range.
export function headerOf(
  chunk: string,
): import("./contracts.gen").Header | undefined {
  const line = chunk.split("\n")[0];
  try {
    return (JSON.parse(line) as { header?: import("./contracts.gen").Header })
      .header;
  } catch {
    return undefined;
  }
}
