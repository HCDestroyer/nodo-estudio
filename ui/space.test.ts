import { describe, expect, it } from "vitest";
import { move, step, widen, type DockId, type Space, type Step } from "./space";

const space: Space = { top: 0, tile: 0, pad: 0, columns: [{ width: 67, stacks: [["scenes", "buttons", "replay"], ["score"], ["mixer"]] }, { width: 33, stacks: [["sound"], ["graphics"]] }] };
const at = (s: Space | null) => s?.columns.map((c) => c.stacks.map((x) => x.join("+")).join(" ")).join(" | ");
const wide = (s: Space) => s.columns.reduce((n, c) => n + c.width, 0);

describe("the arrangement of the screen", () => {
  it("leaves a panel over another, in its stack or in a column of its own", () => {
    expect(at(move(space, "replay", { col: 1, at: 0 }))).toBe("scenes+buttons score mixer | replay sound graphics");
    expect(at(move(space, "graphics", { col: 1, at: 0, join: true }))).toBe("scenes+buttons+replay score mixer | sound+graphics");
    const three = move(space, "sound", { side: 0 });
    expect(at(three)).toBe("sound | scenes+buttons+replay score mixer | graphics");
    expect(wide(three)).toBe(100);
    expect(move(three, "score", { side: 1 })).toBe(three); // no more than three
    expect(at(move(three, "sound", { col: 2, at: 1 }))).toBe("scenes+buttons+replay score mixer | graphics sound");
  });
  it("goes step by step", () => {
    expect(at(step(space, "score", "up"))).toBe("score scenes+buttons+replay mixer | sound graphics");
    expect(at(step(space, "score", "down"))).toBe("scenes+buttons+replay mixer score | sound graphics");
    expect(at(step(space, "buttons", "apart"))).toBe("scenes+replay buttons score mixer | sound graphics");
    expect(at(step(space, "sound", "join"))).toBe("scenes+buttons+replay score mixer | graphics+sound");
    expect(at(step(space, "sound", "left"))).toBe("scenes+buttons+replay score mixer sound | graphics");
    expect(at(step(space, "sound", "right"))).toBe("scenes+buttons+replay score mixer | graphics | sound");
    expect(step(space, "sound", "up")).toBeNull();
    expect(step(space, "score", "apart")).toBeNull();
  });
  it("never loses a panel, whatever the steps", () => {
    const ids = space.columns.flatMap((c) => c.stacks.flat());
    const steps: Step[] = ["left", "right", "up", "down", "join", "apart"];
    let now = space;
    for (let i = 0, seed = 7; i < 3000; i++) {
      seed = (seed * 16807) % 2147483647;
      now = step(now, ids[seed % ids.length] as DockId, steps[(seed >> 8) % 6] as Step) ?? now;
      expect(now.columns.flatMap((c) => c.stacks.flat()).sort()).toEqual([...ids].sort());
      expect(wide(now)).toBe(100);
      expect(now.columns.length).toBeLessThanOrEqual(3);
    }
  });
  it("widens a column without making the other useless", () => {
    expect(widen(space, 0, -10).columns.map((c) => c.width)).toEqual([57, 43]);
    expect(widen(space, 0, 60).columns.map((c) => c.width)).toEqual([80, 20]);
    expect(widen(space, 1, 5)).toBe(space);
  });
});
