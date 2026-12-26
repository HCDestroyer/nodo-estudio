import { expect, test } from "vitest";
import { reads, said, typed } from "./game";

test("a stopwatch goes on from what it had", () => {
  const w = { on: true, ms: 2_700_000, at: 1000, down: false, length: 0 };
  expect(said(reads(w, 1999))).toBe("45:00");
  expect(said(reads(w, 2000))).toBe("45:01");
  expect(said(reads({ ...w, on: false }, 99_000))).toBe("45:00");
  expect(said(reads({ ...w, ms: 5_999_000 }, 2000))).toBe("100:00");
});
test("a countdown says zero only at the end", () => {
  const w = { on: true, ms: 0, at: 0, down: true, length: 10 };
  expect([0, 1, 999, 1000, 9999, 10_000, 60_000].map((t) => reads(w, t))).toEqual([10, 10, 10, 9, 1, 0, 0]);
  expect(reads({ ...w, at: 5000 }, 0)).toBe(10); // a clock that is behind
});
test("the time as it is written", () => {
  expect(["12:30", "12.5", " 90 ", "0:09", "1:75", "", "a"].map(typed)).toEqual([750, 725, 5400, 9, null, null, null]);
});
