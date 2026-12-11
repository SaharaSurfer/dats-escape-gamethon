import type { Turn } from "./contracts.gen";
import type { components } from "./game.gen";

type State = components["schemas"]["dto.PlayerResponse"];
export interface Death {
  id: string;
  pos: number[];
  cause: "hatch" | "ball" | "trap" | "unknown";
  detail?: string;
  frame: number;
}

export const causeText: Record<Death["cause"], string> = {
  hatch: "Провалилась в люк",
  ball: "Попала под катящийся шар",
  trap: "Погибла в ловушке",
  unknown: "Погибла",
};
type Logged = Omit<Death, "frame"> & { time: number };

export function fatalEvents(text: string): Logged[] {
  const events: Logged[] = [];
  for (const line of text.split("\n")) {
    if (!line.includes("and died") && !line.includes("was crushed")) continue;
    try {
      const row = JSON.parse(line);
      const time = Date.parse(row.time);
      if (!Number.isFinite(time) || typeof row.message !== "string") continue;
      const hatch =
        /^mouse (\S+) fell into a hatch at \[(\d+) (\d+)\] and died\b(?: \(HP (\d+) of (\d+),)?/.exec(
          row.message,
        );
      const ball =
        /^mouse (\S+) was crushed by a rolling ball at \[(\d+) (\d+)\](?: \(damage (\d+)\))?/.exec(
          row.message,
        );
      const hit = hatch ?? ball;
      if (hit)
        events.push({
          time,
          id: hit[1],
          pos: [+hit[2], +hit[3]],
          cause: hatch ? "hatch" : "ball",
          detail: hit[4]
            ? hatch
              ? `Здоровье до падения: ${hit[4]} из ${hit[5]}`
              : `Урон от шара: ${hit[4]}`
            : undefined,
        });
    } catch {
      /* The log can end mid-write. */
    }
  }
  return events.sort((a, b) => a.time - b.time);
}

export function roundDeaths(turns: Turn[], events: Logged[]): Death[] {
  const deaths: Death[] = [];
  let cursor = 0;
  let previous: Turn | undefined;
  for (const [frame, turn] of turns.entries()) {
    const s = turn.state as State;
    const here = new Map<string, Death>();
    const alive = (id: string) =>
      s.mice?.some((m) => m.id === id && (m.hp ?? 0) > 0);
    for (const r of s.moves ?? []) {
      if (!r.mouseId || r.position?.length !== 2 || alive(r.mouseId)) continue;
      const trapped = r.reason === "trap" && r.alive === false;
      if (!trapped && r.reason !== "dead") continue;
      const triggers = (s.trapEvents ?? []).filter(
        (e) => e.mouseId === r.mouseId,
      );
      const trigger = triggers.length === 1 ? triggers[0] : undefined;
      const direct =
        trapped &&
        trigger?.position?.[0] === r.position[0] &&
        trigger?.position?.[1] === r.position[1]
          ? trigger.type
          : undefined;
      here.set(r.mouseId, {
        id: r.mouseId,
        pos: r.position,
        cause:
          direct === "ball" || direct === "hatch"
            ? direct
            : trapped
              ? "trap"
              : "unknown",
        frame,
      });
    }
    const time = Date.parse(turn.received);
    while (cursor < events.length && events[cursor].time <= time) {
      const e = events[cursor++];
      const reported = here.get(e.id);
      const matches =
        reported?.pos[0] === e.pos[0] && reported?.pos[1] === e.pos[1];
      // A file can start late. Only enrich a matching result in its first frame.
      if (!previous) {
        if (matches && time - e.time < 1000) here.set(e.id, { ...e, frame });
        continue;
      }
      if (e.time <= Date.parse(previous.received)) continue;
      const prior = previous.state as State;
      if (prior.roundId !== s.roundId) continue;
      if (matches) here.set(e.id, { ...e, frame });
      else if (
        (s.turnNo ?? 0) > (prior.turnNo ?? 0) + 1 ||
        (!alive(e.id) && prior.mice?.some((m) => m.id === e.id))
      ) {
        // A ball can kill a stationary, uncommanded mouse. More than one
        // expedition can end between recorded frames.
        deaths.push({ ...e, frame });
      }
    }
    deaths.push(...here.values());
    previous = turn;
  }
  return deaths;
}
