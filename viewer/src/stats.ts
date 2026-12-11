// Per-recording round stats, computed from a recording exactly as
// model/checker reports them: the labels ModelZone asked the rounds list to
// use. The mismatch counts come from the mismatches the bot attached to each
// turn (empty until the bot starts recording them).
import type { Header, Line, Turn } from "./contracts.gen";
import type { components } from "./game.gen";

type State = components["schemas"]["dto.MoveResponse"];

export interface RoundStats {
  revision: string;
  round: string;
  frames: number;
  firstTurn: number;
  lastTurn: number;
  lastScore: number;
  scoreDelta: number;
  deaths: number;
  skipped: number;
  // Denominator for the three rates below: adjacent turn pairs.
  pairs: number;
  late: number;
  movement: number;
  body: number;
}

export function parseRecording(text: string): {
  header?: Header;
  turns: Turn[];
} {
  let header: Header | undefined;
  const turns: Turn[] = [];
  for (const l of text.split("\n")) {
    if (!l) continue;
    const line: Line = JSON.parse(l);
    if (line.header) header = line.header;
    if (line.turn) turns.push(line.turn);
  }
  return { header, turns };
}

// A move received in a later tick cannot change the end of the observed tick
// (model/checker's rule for a late move receipt).
export function lateReceipt(t: Turn): boolean {
  const reply = (t.reply ?? {}) as { turn?: number };
  const turn = ((t.state ?? {}) as State).turn ?? 0;
  return typeof reply.turn === "number" && reply.turn > turn;
}

export function analyze(header: Header | undefined, turns: Turn[]): RoundStats {
  const s: RoundStats = {
    revision: header?.revision ?? "?",
    round: header?.round ?? "?",
    frames: turns.length,
    firstTurn: 0,
    lastTurn: 0,
    lastScore: 0,
    scoreDelta: 0,
    deaths: 0,
    skipped: 0,
    pairs: 0,
    late: 0,
    movement: 0,
    body: 0,
  };
  // Death counts per snake id, cleared when the turn number goes backwards,
  // as a restart inside one recording does.
  const counts = new Map<string, number>();
  let prevTurn: number | undefined;
  let prevReplyLate = false;
  let firstScoreValue = 0;
  for (const [i, t] of turns.entries()) {
    const st: State = (t.state ?? {}) as State;
    const turn = st.turn ?? 0;
    if (i === 0) {
      s.firstTurn = turn;
      firstScoreValue = st.points ?? 0;
    }
    const gap = turn - (prevTurn ?? 0);
    if (gap < 0) counts.clear();
    for (const sn of st.snakes ?? []) {
      const id = sn.id ?? "";
      const last = counts.get(id);
      if (last !== undefined)
        s.deaths += Math.max(0, (sn.deathCount ?? 0) - last);
      counts.set(id, sn.deathCount ?? 0);
    }
    if (i > 0) {
      s.skipped += Math.max(0, gap - 1);
      if (gap === 1) {
        s.pairs++;
        if (prevReplyLate) s.late++;
        for (const rule of new Set((t.mismatches ?? []).map((m) => m.rule))) {
          if (rule === "movement") s.movement++;
          else if (rule === "body") s.body++;
        }
      }
    }
    prevTurn = turn;
    prevReplyLate = lateReceipt(t);
    s.lastTurn = turn;
    s.lastScore = st.points ?? 0;
  }
  s.scoreDelta = s.lastScore - firstScoreValue;
  return s;
}
