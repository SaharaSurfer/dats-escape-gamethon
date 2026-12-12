import type { State } from "./draw";

type Order = { position: number[]; mice: string[] };
export type Audience = "all" | "team1" | "team2" | "custom";

function cell(v: unknown): v is number[] {
  return Array.isArray(v) && v.length === 2 && v.every(Number.isSafeInteger);
}

export function waypointState(debug: unknown) {
  const d = debug as {
    waypoint?: unknown;
    orders?: unknown;
    teams?: unknown;
  } | null;
  const raw = d?.orders;
  const teams = new Map<string, number>();
  for (const [id, team] of Object.entries(d?.teams ?? {})) {
    if (team === 0 || team === 1) teams.set(id, team);
  }
  const fallback = d?.waypoint;
  const legacy = !Array.isArray(raw) && cell(fallback);
  const orders: Order[] = [];
  if (legacy) orders.push({ position: fallback, mice: [] });
  else if (Array.isArray(raw)) {
    for (const entry of raw) {
      if (!cell(entry?.position)) continue;
      const mice: unknown = entry.mice ?? [];
      if (Array.isArray(mice) && mice.every((id) => typeof id === "string")) {
        orders.push({ position: entry.position, mice });
      }
    }
  }
  return {
    teams,
    orders,
    legacy,
    targeted: Array.isArray(raw),
  };
}

export function livingIds(arena: State) {
  return (arena.mice ?? []).flatMap((m) =>
    (m.hp ?? 0) > 0 && m.id ? [m.id] : [],
  );
}

// An empty explicit selection must never become the wire's whole-squad order.
export function recipients(
  audience: Audience,
  picked: ReadonlySet<string>,
  living: string[],
  teams: ReadonlyMap<string, number>,
) {
  if (audience === "all") return living;
  if (audience === "custom") return living.filter((id) => picked.has(id));
  const team = audience === "team1" ? 0 : 1;
  return living.filter((id) => teams.get(id) === team);
}
