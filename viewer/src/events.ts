// The round's events: what happened, on which frame, to which mouse. The
// round log lists them and the event keys jump between them. A turn's own events come from the turn alone; deaths need
// the team log (deaths.ts), kills and trap firings the map memory
// (world.ts), so main.ts merges those in.
import { attacksAt } from "./attacks";
import type { Turn } from "./contracts.gen";
import type { State } from "./draw";
import { evacuated } from "./exit";
import { lateCommand } from "./timing";

export type EventKind =
  | "death"
  | "exit"
  | "kill"
  | "attack"
  | "trap"
  | "teleport"
  | "squad"
  | "preset"
  | "late";

export interface RoundEvent {
  frame: number;
  kind: EventKind;
  // The mouse it happened to, by server id.
  mouse?: string;
  pos?: number[];
  text: string;
}

export const KINDS: Record<EventKind, { colour: string; label: string }> = {
  death: { colour: "#ff5c5c", label: "Deaths" },
  exit: { colour: "#5dffa8", label: "Evacuations" },
  kill: { colour: "#ffb000", label: "Kills" },
  squad: { colour: "#7fb4ff", label: "Squads" },
  attack: { colour: "#ff7ac4", label: "Attacks" },
  trap: { colour: "#ff8a65", label: "Hatches and balls" },
  teleport: { colour: "#b388ff", label: "Teleports" },
  late: { colour: "#ff856f", label: "Late commands" },
  preset: { colour: "#c9d6cf", label: "Strategy" },
};

// A trap's firing, by type; the map memory keeps the firings (world.ts).
export const FIRED: Record<string, string> = {
  hatch: "Hatch triggered",
  ball: "Ball hit",
  teleport: "Teleport triggered",
};

// The events a turn shows by itself, given the turn before it.
export function turnEvents(
  previous: Turn | undefined,
  turn: Turn,
  frame: number,
): RoundEvent[] {
  const s = turn.state as State;
  const out: RoundEvent[] = [];
  const before = previous?.state as State | undefined;
  if (previous && s.mice?.length && !before?.mice?.length)
    out.push({
      frame,
      kind: "squad",
      pos: s.mice[0].position,
      text: `New squad: ${s.mice.length} mice`,
    });
  if (previous && previous.preset !== turn.preset)
    out.push({
      frame,
      kind: "preset",
      text: `Strategy ${turn.preset}` + by(turn.presetBy),
    });
  for (const r of s.moves ?? [])
    if (evacuated(s, r))
      out.push({
        frame,
        kind: "exit",
        mouse: r.mouseId,
        pos: r.position,
        text: "Evacuated",
      });
  for (const a of attacksAt(turn))
    out.push({
      frame,
      kind: "attack",
      mouse: a.mouse,
      pos: a.from,
      text: `Attack on enemy [${a.to.join(", ")}]`,
    });
  const late = lateCommand(turn);
  if (late)
    out.push({
      frame,
      kind: "late",
      text: `Command for turn ${late.requested} was late`,
    });
  return out;
}

const by = (name: string) => (name ? ` (${name})` : "");

// The frame of the nearest event after (step 1) or before (step -1) the
// given frame; events are sorted by frame.
export function nearestEvent(
  events: RoundEvent[],
  frame: number,
  step: 1 | -1,
): number | undefined {
  if (step > 0) return events.find((e) => e.frame > frame)?.frame;
  for (let i = events.length - 1; i >= 0; i--)
    if (events[i].frame < frame) return events[i].frame;
}
