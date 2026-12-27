// Writes the licences of the libraries inside the program: node scripts/licencias.mjs <file>
import { execFileSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { basename, join } from "node:path";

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

// What comes with the engine, with the words of obs-deps 2026-07-15 (the libraries of OBS Studio 32.2.2); several are inside
// others, such as those of FFmpeg. Chromium's own parts are listed in chrome://credits.
for (const f of readdirSync("licencias/motor").sort((a, b) => a.localeCompare(b))) {
  out.push(`${"=".repeat(80)}\n${basename(f, ".txt")}\n${"=".repeat(80)}\n\n${readFileSync(join("licencias/motor", f), "utf8").trimEnd()}\n`);
}
out.push(`${"=".repeat(80)}\nChromium Embedded Framework\n${"=".repeat(80)}\n\n${readFileSync("licencias/cef.txt", "utf8").trim()}\n`);

// The page: everything npm installs for it, not for building it.
const lock = JSON.parse(readFileSync("package-lock.json", "utf8")).packages;
for (const [path, p] of Object.entries(lock)) {
  if (!path || p.dev || p.optional && !existsSync(path)) continue;
  const name = `${path.replace(/^.*node_modules\//, "")} ${p.version} (${p.license ?? "?"})`;
  if (!add(name, path)) out.push(`${"=".repeat(80)}\n${name}\n${"=".repeat(80)}\n`);
}
// The window: the libraries of Rust that end up in it. The words of the crates that bring none are in licencias/ventana.
const cargo = (...args) => execFileSync("bash", ["scripts/ventana.sh", ...args], { encoding: "utf8", maxBuffer: 1 << 27, stdio: ["ignore", "pipe", "ignore"] });
const target = "x86_64-pc-windows-msvc";
const inside = new Set(cargo("tree", "--locked", "-p", "nodo-estudio-ventana", "-e", "normal", "--target", target, "--prefix", "none")
  .split(/\r?\n/).map((l) => /^(\S+) v(\S+)/.exec(l)?.slice(1).join(" ")).filter(Boolean));
const crates = JSON.parse(cargo("metadata", "--locked", "--format-version", "1", "--filter-platform", target)).packages.filter((p) => p.source && inside.has(`${p.name} ${p.version}`));
for (const p of crates.sort((a, b) => a.name.localeCompare(b.name))) {
  const dir = join(p.manifest_path, "..");
  const name = `${p.name} ${p.version} (${p.license ?? "?"})`;
  if (!add(name, dir)) out.push(`${"=".repeat(80)}\n${name}\n${"=".repeat(80)}\n\n${p.authors.join(", ")}\n${p.repository ?? ""}\n`);
  if (p.name === "epaint_default_fonts") for (const f of readdirSync(join(dir, "fonts")).filter((f) => f.endsWith(".txt"))) out.push(`${"=".repeat(80)}\n${p.name}: ${f}\n${"=".repeat(80)}\n\n${readFileSync(join(dir, "fonts", f), "utf8").trim()}\n`);
}
for (const f of readdirSync("licencias/ventana")) out.push(`${"=".repeat(80)}\n${basename(f, ".txt")}\n${"=".repeat(80)}\n\n${readFileSync(join("licencias/ventana", f), "utf8").trim()}\n`);
if (crates.length < 50) throw new Error("the libraries of the window are not there");
if (missing.length) throw new Error(`no licence: ${missing.join(", ")}`);
writeFileSync(process.argv[2], out.join("\n"));
console.log(`${out.length} licences`);
