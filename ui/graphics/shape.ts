import type { CanvasLayer } from "./Canvas";

export type Handle = "n" | "s" | "e" | "w" | "ne" | "nw" | "se" | "sw";
export type Box = Pick<CanvasLayer, "x" | "y" | "w" | "h">;
const LEAST = 2;
const round = (v: number) => Math.round(v * 100) / 100;
const clamp = (v: number, low: number, high: number) => Math.min(high, Math.max(low, v));

/** The lines a layer sticks to: the edges and the middle of the picture, and those of the other layers. */
export function linesOf(others: Box[]) {
  const x = [0, 50, 100], y = [0, 50, 100];
  for (const o of others) { x.push(o.x, o.x + o.w / 2, o.x + o.w); y.push(o.y, o.y + o.h / 2, o.y + o.h); }
  return { x, y };
}
type Lines = ReturnType<typeof linesOf>;

/** How much to add so that one of the points falls on a line that is close. */
function pull(points: number[], lines: number[], reach: number): { by: number; line: number | null } {
  let best = { by: 0, line: null as number | null }, far = reach;
  for (const p of points) for (const l of lines) if (Math.abs(l - p) < far) { far = Math.abs(l - p); best = { by: l - p, line: l }; }
  return best;
}

export interface Moved { box: Box; at: { x: number | null; y: number | null } }

/** The program is never out of the picture; the rest may be, but for a bit. */
function inside(b: Box, whole: boolean): Box {
  return whole ? { ...b, x: clamp(b.x, 0, 100 - b.w), y: clamp(b.y, 0, 100 - b.h) } : { ...b, x: clamp(b.x, 1 - b.w, 99), y: clamp(b.y, 1 - b.h, 99) };
}
const tidy = (b: Box): Box => ({ x: round(b.x), y: round(b.y), w: round(b.w), h: round(b.h) });

export function drag(from: Box, dx: number, dy: number, lines: Lines | null, whole: boolean): Moved {
  const b = { ...from, x: from.x + dx, y: from.y + dy };
  const px = lines ? pull([b.x, b.x + b.w / 2, b.x + b.w], lines.x, 0.9) : { by: 0, line: null };
  const py = lines ? pull([b.y, b.y + b.h / 2, b.y + b.h], lines.y, 1.4) : { by: 0, line: null };
  return { box: tidy(inside({ ...b, x: b.x + px.by, y: b.y + py.by }, whole)), at: { x: px.line, y: py.line } };
}

/** With `keep`, the shape stays: in percent, as high as wide in the same measure. */
export function resize(from: Box, handle: Handle, dx: number, dy: number, lines: Lines | null, keep: boolean, whole: boolean): Moved {
  let left = from.x, top = from.y, right = from.x + from.w, bottom = from.y + from.h;
  const at: Moved["at"] = { x: null, y: null };
  const edge = (v: number, l: number[] | undefined, reach: number, axis: "x" | "y") => { const p = l ? pull([v], l, reach) : { by: 0, line: null }; at[axis] = p.line; return v + p.by; };
  if (handle.includes("w")) left = Math.min(edge(left + dx, lines?.x, 0.9, "x"), right - LEAST);
  if (handle.includes("e")) right = Math.max(edge(right + dx, lines?.x, 0.9, "x"), left + LEAST);
  if (handle.includes("n")) top = Math.min(edge(top + dy, lines?.y, 1.4, "y"), bottom - LEAST);
  if (handle.includes("s")) bottom = Math.max(edge(bottom + dy, lines?.y, 1.4, "y"), top + LEAST);
  if (whole) { left = Math.max(0, left); top = Math.max(0, top); right = Math.min(100, right); bottom = Math.min(100, bottom); }
  if (keep) {
    const ratio = from.h / from.w;
    let w = right - left, h = bottom - top;
    if (handle === "n" || handle === "s") w = h / ratio; else if (handle === "e" || handle === "w") h = w * ratio; else if (h / w > ratio) h = w * ratio; else w = h / ratio;
    if (whole) { const k = Math.min(1, (handle.includes("w") ? right : 100 - left) / w, (handle.includes("n") ? bottom : 100 - top) / h); w *= k; h *= k; }
    if (handle.includes("w")) left = right - w; else right = left + w;
    if (handle.includes("n")) top = bottom - h; else bottom = top + h;
  }
  return { box: tidy({ x: left, y: top, w: right - left, h: bottom - top }), at };
}
