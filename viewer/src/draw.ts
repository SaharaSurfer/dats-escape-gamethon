// Drawing one game state. Specific to the game.
//
// Kickoff: type raw with the generated game types in ./game.gen and draw
// the map; read the score from it.

export function draw(canvas: HTMLCanvasElement, raw: unknown): void {
  const ctx = canvas.getContext("2d")!;
  ctx.fillStyle = "#222";
  ctx.fillRect(0, 0, canvas.width, canvas.height);
}

export function score(raw: unknown): number | undefined {
  return undefined;
}
