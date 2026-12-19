// Notices over the top of the map: a mouse left with its load, or a mouse
// was lost and how. They pop up, with a sound, when the shown turn moves
// one turn on (live, in playback or by a step), never on a jump: a scrub
// through a round would bury the map under them.
import type { Turn } from "./contracts.gen";
import { causeText, type Death } from "./deaths";
import { el } from "./dom";
import type { State } from "./draw";
import { evacuated } from "./exit";
import { trailColour } from "./movement";
import { equipmentKeys, loadIcon } from "./panel";

type Mouse = NonNullable<State["mice"]>[number];

export interface Notice {
  tone: "exit" | "death";
  // The mouse's server id.
  mouse: string;
  pos: number[];
  title: string;
  // The mouse as last seen alive: its load is what it carried out or lost.
  last?: Mouse;
  lines: string[];
}

// The notices of the turn at `frame`: its evacuations, then the deaths
// given for it.
export function noticesAt(
  turns: Turn[],
  frame: number,
  deaths: Death[],
): Notice[] {
  const s = turns[frame]?.state as State | undefined;
  if (!s) return [];
  const before = (turns[frame - 1]?.state as State | undefined)?.mice ?? [];
  const last = (id: string) => before.find((m) => m.id === id);
  const turnNo = `ход ${s.turnNo ?? frame + 1}`;
  const out: Notice[] = [];
  for (const r of s.moves ?? []) {
    if (!evacuated(s, r)) continue;
    const m = last(r.mouseId!);
    const coins = m?.pocket?.coins;
    out.push({
      tone: "exit",
      mouse: r.mouseId!,
      pos: r.position!,
      title:
        "Эвакуировалась" +
        (coins === undefined ? "" : ` · вынесла монет: ${coins}`),
      last: m,
      lines: [
        turnNo + (m ? ` · осталось на карте: ${s.mice?.length ?? 0}` : ""),
      ],
    });
  }
  for (const d of deaths) {
    if (d.frame !== frame) continue;
    const m = last(d.id);
    const coins = m?.pocket?.coins;
    out.push({
      tone: "death",
      mouse: d.id,
      pos: d.pos,
      title: causeText[d.cause],
      last: m,
      lines: [
        ...(d.detail ? [d.detail] : []),
        `${turnNo} · клетка [${d.pos.join(", ")}]` +
          (coins ? ` · потеряно монет: ${coins}` : "") +
          ` · осталось на карте: ${s.mice?.length ?? 0}`,
      ],
    });
  }
  return out;
}

const LIFE_MS = 8000;
const MOST = 4;

// Pops the notices up in the list; a click looks at the cell and closes.
export function showNotices(
  list: HTMLElement,
  notices: Notice[],
  mouseNo: (id: string) => string,
  look: (pos: number[]) => void,
): void {
  for (const n of notices) {
    const no = mouseNo(n.mouse);
    const card = el("button", "notice " + n.tone);
    card.type = "button";
    const head = el("span", "head");
    const who = el("b", "", "№" + no);
    who.style.color = trailColour(no);
    head.append(who, n.title);
    card.append(head);
    if (n.last) {
      const m = n.last;
      const load = el("span", "vitals", `HP ${m.hp ?? "—"}`);
      if (m.pocket?.coins) load.append(loadIcon("coin", m.pocket.coins));
      if (m.pocket?.cheese) load.append(loadIcon("cheese", m.pocket.cheese));
      for (const key of equipmentKeys)
        if (m.equipment?.[key]) load.append(loadIcon(key, m.equipment[key]));
      card.append(load);
    }
    for (const line of n.lines) card.append(el("small", "", line));
    const close = () => card.remove();
    card.onclick = () => {
      look(n.pos);
      close();
    };
    setTimeout(close, LIFE_MS);
    list.append(card);
  }
  while (list.childElementCount > MOST) list.firstElementChild!.remove();
}

let audio: AudioContext | undefined;

// Two rising notes for an evacuation, two falling ones for a death. A
// browser keeps the page silent until its first click or key.
export function chime(tone: Notice["tone"]): void {
  audio ??= new AudioContext();
  if (audio.state !== "running") {
    void audio.resume();
    return;
  }
  const notes = tone === "exit" ? [660, 990] : [220, 147];
  notes.forEach((hz, i) => {
    const start = audio!.currentTime + i * 0.14;
    const osc = audio!.createOscillator();
    const gain = audio!.createGain();
    osc.type = tone === "exit" ? "triangle" : "sawtooth";
    osc.frequency.value = hz;
    gain.gain.setValueAtTime(0.12, start);
    gain.gain.exponentialRampToValueAtTime(0.001, start + 0.3);
    osc.connect(gain).connect(audio!.destination);
    osc.start(start);
    osc.stop(start + 0.3);
  });
}
