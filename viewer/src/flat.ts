// Flat layers. Below FLAT_BELOW pixels a cell, a tile is one flat colour
// (terrain.ts), and so is every layer under the marks. A wide view holds
// tens of thousands of cells, and a rect apiece took most of a frame, so a
// flat layer is written a pixel a cell and laid on the map in one scaled
// drawImage.

// The cell size, in pixels, from which tiles show more than a flat colour.
export const FLAT_BELOW = 6;

// A CSS colour as 0xRRGGBB and its alpha, read once where it is defined.
// Only the forms our layers use: #rrggbb, rgba(r,g,b,a) and hsl(h s% l%).
export function parse(css: string): { rgb: number; alpha: number } {
  if (css.startsWith("#"))
    return { rgb: parseInt(css.slice(1, 7), 16), alpha: 1 };
  const n = (css.match(/[\d.]+/g) ?? []).map(Number);
  if (css.startsWith("rgba"))
    return { rgb: (n[0] << 16) | (n[1] << 8) | n[2], alpha: n[3] };
  if (!css.startsWith("hsl")) throw new Error(`unknown colour ${css}`);
  const [h, s, l] = [n[0], n[1] / 100, n[2] / 100];
  const a = s * Math.min(l, 1 - l);
  const f = (k: number) => {
    const t = (k + h / 30) % 12;
    return Math.round(255 * (l - a * Math.max(-1, Math.min(t - 3, 9 - t, 1))));
  };
  return { rgb: (f(0) << 16) | (f(8) << 8) | f(4), alpha: 1 };
}

// One pixel, 0xRRGGBBAA and not premultiplied: `top` at alpha `ta` laid
// source-over on `bottom` at alpha `ba`, as two fills would paint it.
export function over(
  top: number,
  ta: number,
  bottom: number,
  ba: number,
): number {
  const a = ta + ba * (1 - ta);
  const mix = (shift: number) =>
    Math.round(
      (((top >> shift) & 255) * ta +
        ((bottom >> shift) & 255) * ba * (1 - ta)) /
        a,
    );
  return (
    ((mix(16) << 24) | (mix(8) << 16) | (mix(0) << 8) | Math.round(a * 255)) >>>
    0
  );
}

// One flat layer of a frame: reset, set the cells it paints, paint. Its
// image spans only the cells set, which the callers take from the canvas,
// so even the widest zoom's view never sizes it past the cells there are.
// The buffer stays while the span keeps its size, as during a drag.
export class Flat {
  // x, y and pixel of each cell set, in order: a later one wins.
  private cells: number[] = [];
  minX = Infinity;
  minY = Infinity;
  maxX = -Infinity;
  maxY = -Infinity;
  private canvas?: OffscreenCanvas;
  private image?: ImageData;

  reset(): void {
    this.cells.length = 0;
    this.minX = this.minY = Infinity;
    this.maxX = this.maxY = -Infinity;
  }

  set(x: number, y: number, pixel: number): void {
    this.cells.push(x, y, pixel);
    if (x < this.minX) this.minX = x;
    if (y < this.minY) this.minY = y;
    if (x > this.maxX) this.maxX = x;
    if (y > this.maxY) this.maxY = y;
  }

  get w(): number {
    return Math.max(0, this.maxX - this.minX + 1);
  }
  get h(): number {
    return Math.max(0, this.maxY - this.minY + 1);
  }

  // Writes the cells into `data`, RGBA rows of w pixels from (minX, minY),
  // over whatever it held: the caller clears it.
  write(data: Uint8ClampedArray): void {
    const { cells, w } = this;
    for (let i = 0; i < cells.length; i += 3) {
      const at = ((cells[i + 1] - this.minY) * w + cells[i] - this.minX) * 4;
      const p = cells[i + 2];
      data[at] = p >>> 24;
      data[at + 1] = (p >>> 16) & 255;
      data[at + 2] = (p >>> 8) & 255;
      data[at + 3] = p & 255;
    }
  }

  // Lays the cells on the map, cell (x, y) on the same pixels a rect
  // would cover, and crisp: smoothing would blur each into its neighbours.
  paint(
    ctx: CanvasRenderingContext2D,
    t: { cell: number; ox: number; oy: number },
  ): void {
    const { w, h } = this;
    if (!w) return;
    if (this.image?.width !== w || this.image.height !== h) {
      this.canvas = new OffscreenCanvas(w, h);
      this.image = new ImageData(w, h);
    } else this.image.data.fill(0);
    this.write(this.image.data);
    this.canvas!.getContext("2d")!.putImageData(this.image, 0, 0);
    ctx.save();
    ctx.imageSmoothingEnabled = false;
    ctx.drawImage(
      this.canvas!,
      t.ox + this.minX * t.cell,
      t.oy + this.minY * t.cell,
      w * t.cell,
      h * t.cell,
    );
    ctx.restore();
  }
}
