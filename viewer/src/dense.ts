// The bot computes a round's dense numbers in Go (model/dense) and serves
// them at /dense/<key>; the rounds list shows a few of them (rounds.ts).
import type { Header } from "./contracts.gen";

// The key the bot names a round's team log and dense numbers by.
export function roundKey(h: Header): string {
  return h.server + "-" + h.round.replace(/[\/\\: ]/g, "_");
}
