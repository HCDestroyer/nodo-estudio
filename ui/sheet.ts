import { useEffect, useRef } from "react";
import { nextLevels } from "./api";

/**
 * Every small picture comes in one sheet, four in a row, in the order of the takes. Each canvas draws its cell. They are drawn
 * at the moment the sound meters move, every other time: drawing the window again costs, and this way it is done once for both.
 */
const COLS = 4;
const W = 320;
const H = 180;
const canvases = new Map<HTMLCanvasElement, number>();
let running = false;
let last: ImageBitmap | null = null;

function paint(c: HTMLCanvasElement, cell: number, sheet: ImageBitmap) {
  const x = (cell % COLS) * W;
  const y = Math.floor(cell / COLS) * H;
  if (y + H <= sheet.height) c.getContext("2d", { alpha: false })?.drawImage(sheet, x, y, W, H, 0, 0, c.width, c.height);
}

async function draw() {
  const r = await fetch("api/sheet.jpg");
  if (!r.ok) return;
  const sheet = await createImageBitmap(await r.blob());
  await nextLevels(220);
  for (const [c, cell] of canvases) paint(c, cell, sheet);
  last?.close();
  last = sheet;
}

async function run() {
  running = true;
  while (canvases.size) {
    const began = performance.now();
    if (!document.hidden) {
      try {
        await draw();
      } catch {
        // The program is closing or starting again: the next one will come.
      }
    }
    await new Promise((f) => setTimeout(f, Math.max(20, 130 - (performance.now() - began))));
  }
  running = false;
}

export function useCell(cell: number) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const c = ref.current;
    if (!c || cell < 0) return;
    if (last) paint(c, cell, last); // the next sheet takes a moment
    canvases.set(c, cell);
    if (!running) void run();
    return () => void canvases.delete(c);
  }, [cell]);
  return ref;
}
