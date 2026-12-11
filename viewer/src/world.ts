// The viewer's memory of the map. Each game state names only that turn's
// vision; this keeps every cell ever seen with the turn it first appeared,
// so the map remembers: cells out of the current view draw dimmer, and the
// view's bounds come from the memory alone — it only grows, so the zoom
// stops jumping between turns. First sighting wins: a wall never becomes
// floor.
export interface Remembered {
  kind: "floor" | "wall";
  firstSeen: number;
}

export class Memory {
  cells = new Map<string, Remembered>();

  remember(state: unknown, turn: number): void {
    const s = state as { cells?: number[][]; walls?: number[][] };
    for (const [x, y] of s.cells ?? []) this.put(x, y, "floor", turn);
    for (const [x, y] of s.walls ?? []) this.put(x, y, "wall", turn);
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
