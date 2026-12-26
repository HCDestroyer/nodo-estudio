import { expect, it } from "vitest";
import { DESIGNS } from "./designs";
import { drag, linesOf, resize } from "./shape";

const box = { x: 20, y: 20, w: 40, h: 40 };

it("a layer sticks to the edges and to the others, and says to which line", () => {
  const lines = linesOf([{ x: 70, y: 0, w: 30, h: 100 }]);
  expect(drag(box, 9.6, 0, lines, false)).toEqual({ box: { x: 30, y: 20, w: 40, h: 40 }, at: { x: 50, y: null } });
  expect(drag(box, 5, 0, null, false).box.x).toBe(25);
});

it("the program never leaves the picture; the rest keeps a bit inside", () => {
  expect(drag(box, 500, -500, null, true).box).toEqual({ x: 60, y: 0, w: 40, h: 40 });
  expect(drag(box, 500, -500, null, false).box).toEqual({ x: 99, y: -39, w: 40, h: 40 });
});

it("a handle moves its side, never past the other", () => {
  expect(resize(box, "e", 10, 99, null, false, false).box).toEqual({ x: 20, y: 20, w: 50, h: 40 });
  expect(resize(box, "nw", 90, 90, null, false, false).box).toEqual({ x: 58, y: 58, w: 2, h: 2 });
});

it("keeping the shape, also against the edge", () => {
  for (const h of ["se", "nw", "ne", "sw", "e", "n"] as const) {
    const b = resize(box, h, 200, -200, null, true, true).box;
    expect(b.h).toBeCloseTo(b.w, 1);
    expect(Math.min(b.x, b.y, 100.01 - b.x - b.w, 100.01 - b.y - b.h)).toBeGreaterThanOrEqual(0);
  }
});

it("the ready-made designs are inside the picture and have the program once at most", () => {
  for (const d of DESIGNS) {
    const l = d.layers();
    expect(l.filter((x) => x.kind === "program").length).toBeLessThan(2);
    for (const x of l) expect(Math.min(x.x, x.y, 100 - x.x - x.w, 100 - x.y - x.h)).toBeGreaterThanOrEqual(-0.001);
  }
});
