// The rounds list: every recorded round the bot serves, newest first, each
// with its dense numbers (dense.ts) once its row scrolls into view. A bot
// restart splits a round over several files; the list shows the round once
// and opening it loads every file.
import type { Round } from "./dense.gen";

export interface RoundEntry {
  // "<server>-<round>", the name the bot keys team logs and dense numbers by.
  key: string;
  server: string;
  title: string;
  when: string;
  // The round's recording files, oldest first.
  files: string[];
  // Date and time of the newest file, as its name carries them.
  stamp: string;
}

const NAME = /^(test|final|sim)-(\d{8})-(\d{6})-(\d+)-(.+)\.jsonl$/;

// Groups recording file names (sorted by name, as the bot lists them) into
// rounds, newest first whatever the server. A name of another shape is a round of its own.
export function groupRounds(files: string[]): RoundEntry[] {
  const rounds = new Map<string, RoundEntry>();
  for (const f of files) {
    const m = NAME.exec(f);
    const key = m ? `${m[1]}-${m[4]}-${m[5]}` : f;
    const stamp = m ? m[2] + m[3] : "";
    const known = rounds.get(key);
    if (known) {
      known.files.push(f);
      known.stamp = stamp;
    } else
      rounds.set(key, {
        key,
        server: m?.[1] ?? "",
        // A simulated round's id starts with its seed (model/mazegen).
        title: !m ? f : m[1] === "sim" ? `sim ${m[4]}` : m[4],
        when: m
          ? `${m[2].slice(6, 8)}.${m[2].slice(4, 6)} ${m[3].slice(0, 2)}:${m[3].slice(2, 4)}`
          : "",
        files: [f],
        stamp,
      });
  }
  return [...rounds.values()].sort((a, b) => (a.stamp < b.stamp ? 1 : -1));
}

// The few dense numbers a row shows. A finished round's never change, so
// they are kept in localStorage; the newest round may still be playing.
interface Brief {
  score?: number;
  evacuated: number;
  coinsOut: number;
  deaths: number;
  turns: number;
}

const waiting: (() => Promise<void>)[] = [];
let running = 0;
function enqueue(job: () => Promise<void>): void {
  waiting.push(job);
  const next = () => {
    const job = waiting.shift();
    if (!job) return;
    running++;
    void job().finally(() => {
      running--;
      next();
    });
  };
  // Two at a time: the bot computes each from a whole recording, beside a
  // live round.
  if (running < 2) next();
}

async function brief(
  base: string,
  key: string,
  keep: boolean,
): Promise<Brief | undefined> {
  const stored = localStorage.getItem("dense:" + key);
  if (stored) return JSON.parse(stored) as Brief;
  const response = await fetch(`${base}/dense/${encodeURIComponent(key)}`, {
    signal: AbortSignal.timeout(20000),
  });
  if (!response.ok) return undefined;
  const r = (await response.json()) as Round;
  const b: Brief = {
    score: r.score,
    evacuated: r.evacuated,
    coinsOut: r.coinsOut,
    deaths: Object.values(r.deaths).reduce((a, n) => a + n, 0),
    turns: r.turns,
  };
  if (keep) localStorage.setItem("dense:" + key, JSON.stringify(b));
  return b;
}

let observer: IntersectionObserver | undefined;

// Fills the list with the rounds matching the filter. pick is called with
// a round's key.
export function showRounds(
  list: HTMLElement,
  rounds: RoundEntry[],
  o: { base: string; current: string; filter: string; pick(key: string): void },
): void {
  observer?.disconnect();
  waiting.length = 0;
  const seen = new IntersectionObserver(
    (hits) => {
      for (const hit of hits) {
        if (!hit.isIntersecting) continue;
        seen.unobserve(hit.target);
        const row = hit.target as HTMLElement;
        const key = row.dataset.key!;
        enqueue(async () => {
          // A row that scrolled away again while it waited is skipped.
          if (!row.isConnected) return;
          const b = await brief(o.base, key, key !== rounds[0]?.key).catch(
            () => undefined,
          );
          const cells = row.querySelectorAll<HTMLElement>("[data-n]");
          const values = b
            ? [
                b.score ?? "—",
                b.evacuated ? `${b.evacuated} (${b.coinsOut})` : "0",
                b.deaths,
                b.turns,
              ]
            : ["×", "", "", ""];
          cells.forEach((c, i) => (c.textContent = String(values[i])));
          row.classList.toggle("scored", !!b?.score);
          cells[2].classList.toggle("bad", !!b?.deaths);
        });
      }
    },
    { root: list },
  );
  observer = seen;
  const words = o.filter.toLowerCase().split(/\s+/).filter(Boolean);
  list.replaceChildren(
    ...rounds
      .filter((r) => {
        const text = `${r.title} ${r.when} ${r.server}`.toLowerCase();
        return words.every((w) => text.includes(w));
      })
      .map((r) => {
        const row = document.createElement("button");
        row.type = "button";
        row.className = "round-row";
        row.dataset.key = r.key;
        row.title = r.files.join("\n");
        row.setAttribute("aria-current", String(r.key === o.current));
        const cell = (text: string, n?: boolean) => {
          const c = document.createElement("span");
          c.textContent = text;
          if (n) c.dataset.n = "";
          return c;
        };
        row.append(
          cell(r.title + (r.files.length > 1 ? ` ⧉${r.files.length}` : "")),
          cell(r.when),
          cell(r.server),
          cell("·", true),
          cell("", true),
          cell("", true),
          cell("", true),
        );
        row.onclick = () => o.pick(r.key);
        seen.observe(row);
        return row;
      }),
  );
}
