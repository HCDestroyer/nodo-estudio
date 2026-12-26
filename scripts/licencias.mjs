// Writes the licences of the libraries inside the program: node scripts/licencias.mjs <file>
import { execFileSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const out = [];
const add = (name, dir) => {
  const files = existsSync(dir) ? readdirSync(dir).filter((f) => /^(licen[cs]e|copying|notice)/i.test(f)) : [];
  if (files.length) out.push(`${"=".repeat(80)}\n${name}\n${"=".repeat(80)}\n\n${files.map((f) => readFileSync(join(dir, f), "utf8").trim()).join("\n\n")}\n`);
  return files.length > 0;
};

// Go: the modules that end up in the program.
const mods = new Map(execFileSync("go", ["list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}|{{.Dir}}{{end}}{{end}}", "."], { encoding: "utf8", env: { ...process.env, GOOS: "windows" } })
  .split(/\r?\n/).filter(Boolean).map((l) => l.split("|")));
const goroot = execFileSync("go", ["env", "GOROOT"], { encoding: "utf8" }).trim();
add("Go", goroot);
const missing = [...mods].filter(([n, d]) => !add(n, d)).map(([n]) => n);

// What comes with the engine and has its own words. Chromium's own parts are listed in chrome://credits.
out.push(`${"=".repeat(80)}\nChromium Embedded Framework\n${"=".repeat(80)}\n\n${readFileSync("licencias/cef.txt", "utf8").trim()}\n`);

// The page: everything npm installs for it, not for building it.
const lock = JSON.parse(readFileSync("package-lock.json", "utf8")).packages;
for (const [path, p] of Object.entries(lock)) {
  if (!path || p.dev || p.optional && !existsSync(path)) continue;
  const name = `${path.replace(/^.*node_modules\//, "")} ${p.version} (${p.license ?? "?"})`;
  if (!add(name, path)) out.push(`${"=".repeat(80)}\n${name}\n${"=".repeat(80)}\n`);
}
if (missing.length) throw new Error(`no licence: ${missing.join(", ")}`);
writeFileSync(process.argv[2], out.join("\n"));
console.log(`${out.length} licences`);
