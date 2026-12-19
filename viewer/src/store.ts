// The viewer's live state, kept across hot code updates. Vite re-runs
// main.ts whenever one of its dependencies changes; everything here
// survives that re-run, so landing a feature never wipes the map. A full
// page reload restores through localStorage and the bot's recording files
// instead.
import type { Header, Turn } from "./contracts.gen";
import type { View } from "./draw";
import { BeliefHistory } from "./belief";
import { Memory } from "./world";

export interface Store {
  v: number;
  header?: Header;
  turns: Turn[];
  memory: Memory;
  belief: BeliefHistory;
  view: View;
  // What is watched: "" for the live round, "sample", or a round's key
  // (rounds.ts).
  round: string;
  // The index in turns of the turn shown.
  frame: number;
  following: boolean;
  // A page reload restores the saved view once; hot code updates must not
  // jump the view back to that saved spot.
  bootRestore: boolean;
  lastLineAt: number;
  driftMsg: string;
  ws?: WebSocket;
}

// Bump when the shape or the class behaviour behind the kept state changes:
// hot updates keep the old object alive, and an old Memory instance lacks
// the new code, which once froze the whole map. A version mismatch
// rebuilds the state; the recording files refill it within a second.
export const STORE_VERSION = 8;

const hot = import.meta.hot;
const fresh = (): Store => ({
  v: STORE_VERSION,
  turns: [],
  memory: new Memory(),
  belief: new BeliefHistory(),
  view: {},
  round: "",
  frame: 0,
  following: true,
  bootRestore: true,
  lastLineAt: 0,
  driftMsg: "",
});

// When this very file is edited, hot.data carries the kept object over the
// re-run — but only if it still matches the version.
const kept = hot?.data.keep as Store | undefined;
export const state: Store = kept && kept.v === STORE_VERSION ? kept : fresh();
if (hot) {
  hot.data.keep = state;
  hot.accept();
}
