// The viewer's memory of the map. Each game state names only that turn's
// vision; this keeps every cell ever seen with the turn it first appeared,
// so the map remembers: cells out of the current view draw dimmer, and the
// view's bounds come from the memory alone — it only grows, so the zoom
// stops jumping between turns. First sighting wins: a wall never becomes
// floor, a hatch never becomes a teleport.
export interface Remembered {
  kind: "floor" | "wall";
  firstSeen: number;
}

// A trap's place. From trapEvents every fired trap is kept, whatever it
// is: a ball strike marks the line the ball travels (D14), a hatch or a
// teleport marks a cell that re-arms (D13). From the visible `traps` list
// only the stationary ones are kept: a rolling ball's position is
// momentary, a hatch's cell is a fixture.
export interface TrapSite {
  type: string;
  firstSeen: number;
}

// Where an enemy was last seen, by id: the map shows a ghost there while
// the enemy itself is out of sight.
export interface EnemySighting {
  pos: [number, number];
  lastSeen: number;
}

// The traps that stay where they are: a hatch and a teleport re-arm where
// they sit. Everything else (a rolling ball) moves on.
export const STATIONARY = new Set(["hatch", "teleport"]);
export const isStationary = (type: string | undefined): boolean =>
  STATIONARY.has(type ?? "");

export class Memory {
  cells = new Map<string, Remembered>();
  traps = new Map<string, TrapSite>();
  enemies = new Map<string, EnemySighting>();

  remember(state: unknown, turn: number): void {
    const s = state as {
      cells?: number[][];
      walls?: number[][];
      traps?: { position?: number[]; type?: string }[];
      trapEvents?: { position?: number[]; type?: string }[];
      enemy?: { id?: string; position?: number[] }[];
    };
    for (const [x, y] of s.cells ?? []) this.put(x, y, "floor", turn);
    for (const [x, y] of s.walls ?? []) this.put(x, y, "wall", turn);
    for (const t of s.traps ?? []) {
      if (!t.position || !isStationary(t.type)) continue;
      this.site(t.position, t.type, turn);
    }
    for (const e of s.trapEvents ?? []) {
      if (!e.position) continue;
      this.site(e.position, e.type, turn);
    }
    for (const e of s.enemy ?? []) {
      if (!e.id || !e.position) continue;
      this.enemies.set(e.id, {
        pos: [e.position[0], e.position[1]],
        lastSeen: turn,
      });
    }
  }

  private site(pos: number[], type: string | undefined, turn: number): void {
    const key = `${pos[0]},${pos[1]}`;
    const old = this.traps.get(key);
    if (!old) {
      this.traps.set(key, { type: type ?? "hatch", firstSeen: turn });
    } else if (isStationary(type) && !isStationary(old.type)) {
      // A hatch seen where a ball once struck: the stationary knowledge
      // is the stronger one, so the site grows into it.
      old.type = type ?? old.type;
    }
  }

  private put(
    x: number,
    y: number,
    kind: "floor" | "wall",
    turn: number,
  ): void {
    const key = `${x},${y}`;
    if (this.cells.has(key)) return;
    this.cells.set(key, { kind, firstSeen: turn });
  }

  bounds(): { minX: number; minY: number; w: number; h: number } | undefined {
    if (this.cells.size === 0) return undefined;
    let minX = Infinity;
    let minY = Infinity;
    let maxX = -Infinity;
    let maxY = -Infinity;
    for (const key of this.cells.keys()) {
      const [x, y] = key.split(",").map(Number);
      if (x < minX) minX = x;
      if (y < minY) minY = y;
      if (x > maxX) maxX = x;
      if (y > maxY) maxY = y;
    }
    return { minX, minY, w: maxX - minX + 1, h: maxY - minY + 1 };
  }
}
