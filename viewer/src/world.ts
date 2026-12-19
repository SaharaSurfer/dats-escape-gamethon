// The viewer's memory of the map. Each game state names only that turn's
// vision; this keeps every cell ever seen with the turn it first appeared,
// so the map remembers: cells out of the current view draw dimmer, and the
// view's bounds come from the memory alone — it only grows, so the zoom
// stops jumping between turns. First sighting wins: a wall never becomes
// floor, a hatch never becomes a teleport.
// The map's cells as the squad knows them: seen floor and walls, and
// spawn cells the bot inferred from move results refused with
// reason:"spawn" (the docs forbid entering any spawn from outside, and
// rival squads appear there).
export interface Remembered {
  kind: "floor" | "wall" | "spawn";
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
  // The server turn the trap last fired on, so its re-arm cooldown can be
  // read: a stationary trap is dangerous again five turns later.
  lastFired?: number;
}

// The slice of a game state the trap inference reads, mirroring
// model/world.go observeTraps and entrance.
interface TrapState {
  roundId?: string;
  turnNo?: number;
  mice?: { id?: string; position?: number[] }[];
  moves?: {
    mouseId?: string;
    reason?: string;
    position?: number[];
    steps?: number;
    action?: string;
  }[];
  trapEvents?: { mouseId?: string; position?: number[]; type?: string }[];
}

// One firing, kept per event rather than per cell: the same hatch fires
// again after its cooldown and every firing stays on the map.
export interface TrapFiring {
  // hatch | teleport | ball.
  type: string;
  // The frame (state.turns index) the marker opens at: the result turn
  // carrying the event, one turn after the decision that fired it.
  turn: number;
  // The hatch cell, the teleport entrance, or the ball's strike cell.
  at: [number, number];
  // A teleport's landing cell.
  to?: [number, number];
  // A before-move deduction from model/world.go observeTraps that the
  // journal did not confirm, or a teleport that threw an enemy
  // (thrownFrom): the view draws it as an inference.
  inferred?: boolean;
}

// Where an enemy was last seen — one track per physical enemy. The server
// re-identifies an enemy every time it re-enters the squad's view: the
// recordings show a new UUID appearing a turn or two after a loss, within
// a few cells of the last sighting. So the memory keeps its own identity:
// the track is keyed by the first id ever seen for that enemy, later ids
// become aliases, and a new id adopts the nearest track that went missing
// at most two turns ago within five cells. Two new ids on one turn stay
// separate: an enemy pair (D9) is two enemies, and only the first absorbs
// the lost track.
export interface EnemySighting {
  pos: [number, number];
  lastSeen: number;
  hp?: number;
}

// Where our mice killed an enemy: a completed dash whose damage covers the
// target's last seen HP, after which that enemy never came back into view
// within the alias window above. Cell-keyed, first kill wins.
export interface KillSite {
  // The turn index the memory confirmed the kill on: the map shows the
  // mark from that turn on.
  turn: number;
  // The mouse that struck.
  by: string;
}

// Where a ground item was seen, by cell and type: coins, cheese, boots,
// belts, armors, caps, bags. The map shows a dim mark there once the item
// is gone — picked up, or out of view.
export interface ItemSighting {
  type: string;
  firstSeen: number;
  lastSeen: number;
}

// The traps that stay where they are: a hatch and a teleport re-arm where
// they sit. Everything else (a rolling ball) moves on.
export const STATIONARY = new Set(["hatch", "teleport"]);
export const isStationary = (type: string | undefined): boolean =>
  STATIONARY.has(type ?? "");

// The teleport that threw a visible enemy last turn, mirroring
// model/teleport.go thrownFrom: the enemy's walked path ends 2 or more
// cells from its position, within a throw's radius of ten.
export function thrownFrom(e: {
  position?: number[];
  walked?: number[][];
}): number[] | undefined {
  const from = e.walked?.[e.walked.length - 1];
  if (!from || !e.position) return undefined;
  const dx = e.position[0] - from[0];
  const dy = e.position[1] - from[1];
  if (Math.max(Math.abs(dx), Math.abs(dy)) < 2) return undefined;
  return dx * dx + dy * dy <= 100 ? from : undefined;
}

// Facing is up | down | left | right, in screen coordinates with y growing
// downward. OQ3 resolved the server's axes: smaller Y is up, so positions
// and facings flip together and nothing else changes. draw() and the kill
// inference both read them.
export const FACING: Record<string, [number, number]> = {
  up: [0, -1],
  down: [0, 1],
  left: [-1, 0],
  right: [1, 0],
};

// Hit damage by side (docs/RULES.md): the attacker comes from the
// direction `dir`, the target faces `facing` — a rear hit 50, a front hit
// 20, a side hit 30.
export function hitDamage(
  dir: [number, number],
  facing: string | undefined,
): number {
  const [fx, fy] = FACING[facing ?? ""] ?? [0, 0];
  if (fx === dir[0] && fy === dir[1]) return 50;
  if (fx === -dir[0] && fy === -dir[1]) return 20;
  return 30;
}

export class Memory {
  cells = new Map<string, Remembered>();
  traps = new Map<string, TrapSite>();
  firings: TrapFiring[] = [];
  enemies = new Map<string, EnemySighting>();
  items = new Map<string, ItemSighting>();
  // Where our mice killed an enemy, cell -> the kill.
  kills = new Map<string, KillSite>();
  // Server mouse id -> its name in the viewer: 1, 2, 3..., assigned in
  // first-sighting order. The name sticks to the id for the whole round,
  // so a respawn keeps it and the state's order cannot renumber the
  // squad. The server's own ids are unreadable hashes.
  mouseNames = new Map<string, number>();
  // Dashes awaiting their verdict: the target vanished from view and never
  // came back within the alias window, which is what a dead enemy does.
  private dashPend: {
    targetId: string;
    cell: [number, number];
    by: string;
    hitTurn: number;
  }[] = [];
  // Server enemy id -> track key in `enemies`.
  private alias = new Map<string, string>();

  rememberSpawn(pos: number[], turn: number): void {
    if (!Number.isFinite(pos[0]) || !Number.isFinite(pos[1])) return;
    const key = `${pos[0]},${pos[1]}`;
    const old = this.cells.get(key);
    if (old) {
      // Spawn knowledge beats a plain floor sighting: the same cell was
      // seen before, but a refusal proves it is a spawn.
      if (old.kind !== "spawn") old.kind = "spawn";
      return;
    }
    this.cells.set(key, { kind: "spawn", firstSeen: turn });
  }

  // The viewer saw our mouse strike out at an enemy and complete the dash
  // (the move result's action "dash" and completed). What the move result
  // does not say is whether the hit landed or killed: the server's logs
  // know, but recordings do not carry them, so this approximates from what
  // the state showed at planning time — hit side, the target's HP, its
  // armor (one hit absorbed), and the doctrine's damage table. A target
  // that cannot drop below zero is not queued; neither is one wearing
  // armor, whose absorb leaves the HP unwitnessed. The queue settles in
  // remember() below.
  noteDash(
    by: string,
    dir: [number, number],
    enemy:
      | {
          id?: string;
          position?: number[];
          facing?: string;
          hp?: number;
          equipment?: { armor?: number };
        }
      | undefined,
    hitTurn: number,
  ): void {
    if (!enemy?.id || !enemy.position || enemy.hp === undefined) return;
    if (hitDamage(dir, enemy.facing) < enemy.hp) return;
    if ((enemy.equipment?.armor ?? 0) > 0) return;
    this.dashPend.push({
      targetId: enemy.id,
      cell: [enemy.position[0], enemy.position[1]],
      by,
      hitTurn,
    });
  }

  // A queued dash kills when its target stays out of view through the
  // alias window (two turns): anything that survived either keeps showing
  // up under its id or returns near enough to re-attach the track. The
  // mark is placed one turn past the window, so a scrubbed recording
  // shows it only when the memory had the evidence.
  private settleKills(turn: number): void {
    if (this.dashPend.length === 0) return;
    const keep: typeof this.dashPend = [];
    for (const p of this.dashPend) {
      const track = this.enemies.get(this.alias.get(p.targetId) ?? p.targetId);
      if (track && track.lastSeen > p.hitTurn) continue;
      if (turn - p.hitTurn >= 3) {
        const key = `${p.cell[0]},${p.cell[1]}`;
        if (!this.kills.has(key)) this.kills.set(key, { turn, by: p.by });
        continue;
      }
      keep.push(p);
    }
    this.dashPend = keep;
  }

  remember(
    state: unknown,
    turn: number,
    ctx?: {
      // The previous state and the command it carried, so a trap that cut
      // a move short, or fired under a mouse before it moved, is placed.
      prev?: unknown;
      commands?: Map<string, number[][]>;
      dashes?: Map<string, string>;
    },
  ): void {
    const s = state as TrapState & {
      cells?: number[][];
      walls?: number[][];
      traps?: { position?: number[]; type?: string }[];
      enemy?: { id?: string; position?: number[]; walked?: number[][] }[];
      mice?: { id?: string; position?: number[] }[];
      coins?: number[][];
      cheese?: number[][];
      boots?: number[][];
      belts?: number[][];
      armors?: number[][];
      caps?: number[][];
      bags?: { position?: number[] }[];
    };
    for (const m of s.mice ?? []) if (m.id) this.mouseNo(m.id);
    for (const [x, y] of s.cells ?? []) this.put(x, y, "floor", turn);
    for (const [x, y] of s.walls ?? []) this.put(x, y, "wall", turn);
    for (const t of s.traps ?? []) {
      if (!t.position || !isStationary(t.type)) continue;
      this.site(t.position, t.type, turn);
    }
    const fired = new Set<string>();
    for (const e of s.trapEvents ?? []) {
      if (!e.position) continue;
      const type = e.type ?? "hatch";
      this.fired(type, turn, e.position, (s.turnNo ?? turn) - 1);
      if (isStationary(type))
        fired.add(`${type}:${e.position[0]},${e.position[1]}`);
    }
    for (const e of s.enemy ?? []) this.track(e, turn);
    for (const [type, list] of [
      ["coin", s.coins],
      ["cheese", s.cheese],
    ] as const)
      for (const p of list ?? []) this.item(p, type, turn);
    for (const [type, list] of [
      ["boots", s.boots],
      ["belts", s.belts],
      ["armors", s.armors],
      ["caps", s.caps],
    ] as const)
      for (const p of list ?? []) this.item(p, type, turn);
    for (const b of s.bags ?? [])
      if (b.position) this.item(b.position, "bag", turn);
    this.settleKills(turn);
    if (ctx?.prev)
      this.inferTraps(
        s,
        turn,
        ctx.prev,
        ctx.commands ?? new Map(),
        ctx.dashes ?? new Map(),
        fired,
      );
    // After our own results, which name the same teleport as a fact.
    for (const e of s.enemy ?? []) {
      const from = thrownFrom(e);
      if (!from || !e.position) continue;
      const key = `teleport:${from[0]},${from[1]}`;
      if (fired.has(key)) continue;
      const decision = (s.turnNo ?? turn) - 1;
      this.fired("teleport", turn, from, decision, e.position, true);
      fired.add(key);
    }
  }

  // A firing is one event, so a cell that fires twice keeps both markers.
  private fired(
    type: string,
    frame: number,
    at: number[],
    decisionTurn: number,
    to?: number[],
    inferred = false,
  ): void {
    if (at.length < 2) return;
    const cell: [number, number] = [at[0], at[1]];
    if (!Number.isFinite(cell[0]) || !Number.isFinite(cell[1])) return;
    const firing: TrapFiring = { type, turn: frame, at: cell };
    if (
      to &&
      to.length >= 2 &&
      Number.isFinite(to[0]) &&
      Number.isFinite(to[1])
    )
      firing.to = [to[0], to[1]];
    if (inferred) firing.inferred = true;
    this.firings.push(firing);
    if (!isStationary(type)) return;
    this.site(cell, type, frame);
    const site = this.traps.get(`${cell[0]},${cell[1]}`);
    if (site)
      site.lastFired =
        site.lastFired === undefined
          ? decisionTurn
          : Math.max(site.lastFired, decisionTurn);
  }

  // The results and the before-move deduction of model/world.go
  // observeTraps. A hatch fires under a mouse that starts the turn on it,
  // even when its walk then completes; a result reporting reason "trap"
  // with no ball event for the same mouse names a hatch, and "teleport"
  // names the entrance from the command's executed steps.
  private inferTraps(
    s: TrapState,
    frame: number,
    prevRaw: unknown,
    commands: Map<string, number[][]>,
    dashes: Map<string, string>,
    fired: Set<string>,
  ): void {
    const prev = prevRaw as TrapState;
    const turnNo = s.turnNo ?? 0;
    const decision = turnNo - 1;
    const balls = new Set(
      (s.trapEvents ?? [])
        .filter((e) => e.type === "ball")
        .map((e) => e.mouseId),
    );
    for (const r of s.moves ?? []) {
      if (!r.position) continue;
      if (r.reason === "trap") {
        const key = `hatch:${r.position[0]},${r.position[1]}`;
        if (balls.has(r.mouseId) || fired.has(key)) continue;
        this.fired("hatch", frame, r.position, decision);
        fired.add(key);
      } else if (r.reason === "teleport") {
        const entrance = this.entrance(s, prev, commands, r);
        if (!entrance) continue;
        const key = `teleport:${entrance[0]},${entrance[1]}`;
        if (fired.has(key)) continue;
        this.fired("teleport", frame, entrance, decision, r.position);
        fired.add(key);
      }
    }
    if (prev.roundId !== s.roundId || (prev.turnNo ?? 0) + 1 !== turnNo) return;
    for (const mouse of prev.mice ?? []) {
      if (!mouse.id || !mouse.position) continue;
      const site = this.traps.get(`${mouse.position[0]},${mouse.position[1]}`);
      if (!site) continue;
      // Five turns after firing it is dangerous again (docs/RULES.md).
      if ((prev.turnNo ?? 0) < (site.lastFired ?? 0) + 5) continue;
      const key = `${site.type}:${mouse.position[0]},${mouse.position[1]}`;
      if (fired.has(key)) continue;
      if (site.type === "hatch") {
        this.fired(
          "hatch",
          frame,
          mouse.position,
          prev.turnNo ?? 0,
          undefined,
          true,
        );
        fired.add(key);
      } else if (
        site.type === "teleport" &&
        this.waitingThrown(mouse, s, commands, dashes)
      ) {
        const now = (s.mice ?? []).find((m) => m.id === mouse.id);
        if (!now?.position) continue;
        this.fired(
          "teleport",
          frame,
          mouse.position,
          prev.turnNo ?? 0,
          now.position,
          true,
        );
        fired.add(key);
      }
    }
  }

  // The entrance cell of a teleport result: the previous position when no
  // step ran, otherwise the executed cell of the command sent last turn.
  private entrance(
    s: TrapState,
    prev: TrapState,
    commands: Map<string, number[][]>,
    r: { mouseId?: string; steps?: number },
  ): number[] | undefined {
    if (
      prev.roundId !== s.roundId ||
      (prev.turnNo ?? 0) + 1 !== (s.turnNo ?? 0)
    )
      return undefined;
    if ((r.steps ?? 0) === 0) {
      for (const mouse of prev.mice ?? [])
        if (mouse.id === r.mouseId) return mouse.position;
      return undefined;
    }
    const path = commands.get(r.mouseId ?? "");
    if (path && r.steps !== undefined && r.steps <= path.length)
      return path[r.steps - 1];
    return undefined;
  }

  // A mouse a teleport moved without a move result: no command reached it
  // and it ended within ten cells of where it started. Mirrors
  // model/world.go waitingMouseThrown.
  private waitingThrown(
    mouse: { id?: string; position?: number[] },
    s: TrapState,
    commands: Map<string, number[][]>,
    dashes: Map<string, string>,
  ): boolean {
    for (const r of s.moves ?? [])
      if (
        r.mouseId === mouse.id &&
        (r.action === "move" ||
          r.action === "dash" ||
          (r.steps ?? 0) > 0 ||
          r.reason === "teleport")
      )
        return false;
    if ((commands.get(mouse.id ?? "")?.length ?? 0) > 0) return false;
    if (dashes.has(mouse.id ?? "")) return false;
    const now = (s.mice ?? []).find((m) => m.id === mouse.id);
    if (!now?.position || !mouse.position) return false;
    const distance = Math.max(
      Math.abs(now.position[0] - mouse.position[0]),
      Math.abs(now.position[1] - mouse.position[1]),
    );
    return distance > 0 && distance <= 10;
  }

  private item(pos: number[], type: string, turn: number): void {
    if (!Number.isFinite(pos[0]) || !Number.isFinite(pos[1])) return;
    const key = `${pos[0]},${pos[1]}:${type}`;
    const old = this.items.get(key);
    if (old) old.lastSeen = turn;
    else this.items.set(key, { type, firstSeen: turn, lastSeen: turn });
  }

  // The viewer's name for a mouse: its number as a string. Registering
  // happens on first call; remember() feeds every state through it, so
  // the numbering follows the recording order.
  mouseNo(id: string | undefined): string {
    if (!id) return "?";
    let n = this.mouseNames.get(id);
    if (n === undefined) {
      n = this.mouseNames.size + 1;
      this.mouseNames.set(id, n);
    }
    return String(n);
  }

  // The track key an enemy id belongs to, for the ghost drawing to know
  // which tracks the current state already shows.
  aliasOf(id: string): string | undefined {
    return this.alias.get(id);
  }

  private track(
    e: { id?: string; position?: number[]; hp?: number },
    turn: number,
  ): void {
    if (!e.id || !e.position) return;
    const pos: [number, number] = [e.position[0], e.position[1]];
    const known = this.alias.get(e.id);
    if (known) {
      const t = this.enemies.get(known);
      if (t) {
        t.pos = pos;
        t.lastSeen = turn;
        if (e.hp !== undefined) t.hp = e.hp;
        return;
      }
    }
    let best: string | undefined;
    let bestDist = Infinity;
    for (const [key, t] of this.enemies) {
      if (t.lastSeen >= turn) continue; // already seen this turn
      if (turn - t.lastSeen > 2) continue; // lost too long to be sure
      const d = Math.max(
        Math.abs(t.pos[0] - pos[0]),
        Math.abs(t.pos[1] - pos[1]),
      );
      if (d <= 5 && d < bestDist) {
        best = key;
        bestDist = d;
      }
    }
    const key = best ?? e.id;
    this.alias.set(e.id, key);
    const t = this.enemies.get(key);
    if (t) {
      t.pos = pos;
      t.lastSeen = turn;
      if (e.hp !== undefined) t.hp = e.hp;
    } else {
      this.enemies.set(key, {
        pos,
        lastSeen: turn,
        ...(e.hp !== undefined ? { hp: e.hp } : {}),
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

  // The seen cells' bounds. Cells are only ever added, so the answer holds
  // until their count changes: every frame of a glide asks, and a scan of
  // a whole round's cells takes half a frame.
  private bounded?: {
    size: number;
    box: { minX: number; minY: number; w: number; h: number };
  };
  bounds(): { minX: number; minY: number; w: number; h: number } | undefined {
    if (this.cells.size === 0) return undefined;
    if (this.bounded?.size === this.cells.size) return this.bounded.box;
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
    const box = { minX, minY, w: maxX - minX + 1, h: maxY - minY + 1 };
    this.bounded = { size: this.cells.size, box };
    return box;
  }
}
