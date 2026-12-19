import type { Turn } from "./contracts.gen";
import type { components } from "./game.gen";
import type { State } from "./draw";

export interface Attack {
  mouse: string;
  target: string;
  from: number[];
  to: number[];
}

function point(p?: number[]): p is number[] {
  return p?.length === 2 && p.every(Number.isInteger);
}

// A dash is a targeted command. The target cell is part of the command
// path even though the attacker stops in the preceding cell.
export function attacksAt(turn: Turn): Attack[] {
  const state = turn.state as State;
  const moves = turn.moves as components["schemas"]["command.Player"] | null;
  if (
    !moves ||
    moves.recall ||
    (moves.turnNo !== undefined && moves.turnNo !== state.turnNo) ||
    (moves.roundId && moves.roundId !== state.roundId)
  )
    return [];
  const attacks: Attack[] = [];
  for (const cmd of moves.mice ?? []) {
    if (!cmd.id || !cmd.target) continue;
    const from = state.mice?.find((m) => m.id === cmd.id)?.position;
    const to =
      state.enemy?.find((e) => e.id === cmd.target)?.position ??
      cmd.path?.at(-1);
    if (point(from) && point(to))
      attacks.push({ mouse: cmd.id, target: cmd.target, from, to });
  }
  return attacks;
}

export function dashStatus(
  turn: Turn,
  next: Turn | undefined,
  mouse: string,
): string {
  const before = turn.state as State;
  const after = next?.state as State | undefined;
  if (
    before.turnNo !== undefined &&
    before.roundId === after?.roundId &&
    after?.turnNo === before.turnNo + 1
  ) {
    const result = after.moves?.find(
      (r) => r.mouseId === mouse && r.action === "dash",
    );
    if (result?.completed) return "Dash completed";
    if (result?.reason || result?.completed === false)
      return "Dash interrupted";
  }
  const reply = turn.reply as
    components["schemas"]["gamesdk.PublicError"] | null;
  if (reply?.code || reply?.errors?.length)
    return "Server replied with an error";
  return "Dash requested";
}

export function drawAttacks(
  ctx: CanvasRenderingContext2D,
  attacks: Attack[],
  cell: number,
  cx: (x: number) => number,
  cy: (y: number) => number,
) {
  if (!attacks.length) return;
  ctx.save();
  ctx.strokeStyle = "#ff7ac4";
  ctx.lineWidth = Math.max(2, cell * 0.075);
  const r = Math.max(4, cell * 0.54);
  for (const { from, to } of attacks) {
    const x = cx(from[0]),
      y = cy(from[1]),
      tx = cx(to[0]),
      ty = cy(to[1]);
    ctx.beginPath();
    ctx.moveTo(x, y);
    ctx.lineTo(tx, ty);
    ctx.stroke();
    ctx.beginPath();
    ctx.arc(x, y, r, 0, Math.PI * 2);
    ctx.stroke();
    ctx.strokeRect(tx - r, ty - r, 2 * r, 2 * r);
  }
  ctx.restore();
}
