import { readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { expect, it } from "vitest";

const SKIP = new Set(["node_modules", "dist", "build", ".git", "target"]);
function files(dir: string): string[] {
  return readdirSync(dir).flatMap((n) => {
    if (SKIP.has(n)) return [];
    const p = join(dir, n);
    return statSync(p).isDirectory() ? files(p) : [p];
  });
}
const code = files(".").filter((f) => /\.(go|rs|ts|tsx|css|sh|nsi)$/.test(f));

it("looks at the whole repository", () => expect(code.length).toBeGreaterThan(40));

it("no file of ours is over 800 lines", () => {
  expect(code.filter((f) => readFileSync(f, "utf8").split("\n").length > 800)).toEqual([]);
});

it("the page uses HeroUI's controls, not the browser's", () => {
  const bad = code.filter((f) => f.endsWith(".tsx") && /<(button|input|select|textarea)[\s>]/.test(readFileSync(f, "utf8")));
  expect(bad).toEqual([]);
});

it("nothing private is in the repository", () => {
  const bad = files(".").filter((f) => /\.(go|rs|tsx?|css|sh|nsi|md|json|html)$/.test(f) && !f.endsWith("repoRules.test.ts") && !f.endsWith("package-lock.json"))
    .filter((f) => /\bkns\.gt\b|172\.(2[0-9]|3[01])\.\d+\.\d+|BEGIN [A-Z ]*PRIVATE KEY/.test(readFileSync(f, "utf8")));
  expect(bad).toEqual([]);
});
