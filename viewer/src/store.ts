// The viewer's live state, kept across hot code updates. Vite re-runs
// main.ts whenever one of its dependencies changes; everything here
// survives that re-run, so landing a feature never wipes the map. A full
// page reload restores through localStorage and the bot's recording files
// instead.
import type { Header, Turn } from "./contracts.gen";
import type { View } from "./draw";
import { Memory } from "./world";

export interface Store {
  header?: Header;
  turns: Turn[];
  memory: Memory;
  view: View;
  following: boolean;
  // A page reload restores the saved view once; hot code updates must not
  // jump the view back to that saved spot.
  bootRestore: boolean;
  lastLineAt: number;
  driftMsg: string;
  ws?: WebSocket;
}

const hot = import.meta.hot;
const fresh = (): Store => ({
  turns: [],
  memory: new Memory(),
  view: { zoom: 1 },
  following: true,
  bootRestore: true,
  lastLineAt: 0,
  driftMsg: "",
});

// When this very file is edited, hot.data carries the old object over the
// re-run, so the map data outlives even a store.ts change.
export const state: Store = (hot?.data.keep as Store | undefined) ?? fresh();
if (hot) {
  hot.data.keep = state;
  hot.accept();
}
