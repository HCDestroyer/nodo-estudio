// Turns the Lucide icons that the interface uses into strokes for the native window: node scripts/iconos.mjs
// Each icon is a list of lines on a grid of 24 x 24, so the window needs neither a font nor an SVG reader.
import { readFileSync, writeFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { resolve } from "node:path";

const dir = resolve("node_modules/lucide-react/dist/esm/icons");
const names = readFileSync("ventana/kit/iconos.txt", "utf8").split(/\s+/).filter(Boolean);
const round = (v) => Math.round(v * 100) / 100;

function arcTo(x1, y1, rx, ry, turn, large, sweep, x2, y2) {
  if (!rx || !ry) return [[x2, y2]];
  const f = (turn * Math.PI) / 180, c = Math.cos(f), s = Math.sin(f);
  const dx = (x1 - x2) / 2, dy = (y1 - y2) / 2;
  const x = c * dx + s * dy, y = -s * dx + c * dy;
  rx = Math.abs(rx); ry = Math.abs(ry);
  const k = (x * x) / (rx * rx) + (y * y) / (ry * ry);
  if (k > 1) { rx *= Math.sqrt(k); ry *= Math.sqrt(k); }
  const n = Math.max(0, (rx * rx * ry * ry - rx * rx * y * y - ry * ry * x * x) / (rx * rx * y * y + ry * ry * x * x));
  const q = (large === sweep ? -1 : 1) * Math.sqrt(n);
  const cx = (q * rx * y) / ry, cy = (-q * ry * x) / rx;
  const mx = c * cx - s * cy + (x1 + x2) / 2, my = s * cx + c * cy + (y1 + y2) / 2;
  const from = Math.atan2((y - cy) / ry, (x - cx) / rx);
  let by = Math.atan2((-y - cy) / ry, (-x - cx) / rx) - from;
  if (sweep && by < 0) by += 2 * Math.PI;
  if (!sweep && by > 0) by -= 2 * Math.PI;
  const steps = Math.max(2, Math.ceil((Math.abs(by) * Math.max(rx, ry)) / 1.2), Math.ceil(Math.abs(by) / 0.5));
  return Array.from({ length: steps }, (_, i) => {
    const a = from + (by * (i + 1)) / steps;
    return [c * rx * Math.cos(a) - s * ry * Math.sin(a) + mx, s * rx * Math.cos(a) + c * ry * Math.sin(a) + my];
  });
}

function lines(d) {
  const t = d.match(/[a-zA-Z]|[-+]?(?:\d+\.?\d*|\.\d+)(?:e[-+]?\d+)?/g);
  const out = [];
  let i = 0, x = 0, y = 0, sx = 0, sy = 0, cmd = "", line = null, px = 0, py = 0, last = "";
  const num = () => Number(t[i++]);
  let pending = ""; // the flags of an arc may come together: 01 or 013.5
  const flag = () => {
    const s = pending || t[i++];
    pending = s.length > 1 ? s.slice(1) : "";
    if (pending && !/^[01]/.test(pending)) { t.splice(i, 0, pending); pending = ""; }
    return s[0] === "1";
  };
  const go = (p) => { line.push(p); [x, y] = p; };
  while (i < t.length) {
    if (/[a-zA-Z]/.test(t[i])) cmd = t[i++];
    const rel = cmd === cmd.toLowerCase(), ox = rel ? x : 0, oy = rel ? y : 0, C = cmd.toUpperCase();
    if (C === "M") { x = num() + ox; y = num() + oy; sx = x; sy = y; line = [[x, y]]; out.push(line); cmd = rel ? "l" : "L"; }
    else if (C === "L") go([num() + ox, num() + oy]);
    else if (C === "H") go([num() + ox, y]);
    else if (C === "V") go([x, num() + oy]);
    else if (C === "Z") { line.push([sx, sy]); x = sx; y = sy; line = [[x, y]]; out.push(line); }
    else if (C === "C" || C === "S") {
      let ax, ay;
      if (C === "C") { ax = num() + ox; ay = num() + oy; } else { const s = /[CS]/.test(last); ax = s ? 2 * x - px : x; ay = s ? 2 * y - py : y; }
      const bx = num() + ox, by = num() + oy, ex = num() + ox, ey = num() + oy, x0 = x, y0 = y;
      for (let k = 1; k <= 8; k++) { const u = k / 8, w = 1 - u; go([w ** 3 * x0 + 3 * w * w * u * ax + 3 * w * u * u * bx + u ** 3 * ex, w ** 3 * y0 + 3 * w * w * u * ay + 3 * w * u * u * by + u ** 3 * ey]); }
      px = bx; py = by;
    } else if (C === "Q") {
      const ax = num() + ox, ay = num() + oy, ex = num() + ox, ey = num() + oy, x0 = x, y0 = y;
      for (let k = 1; k <= 6; k++) { const u = k / 6, w = 1 - u; go([w * w * x0 + 2 * w * u * ax + u * u * ex, w * w * y0 + 2 * w * u * ay + u * u * ey]); }
    } else if (C === "A") {
      const rx = num(), ry = num(), turn = num(), large = flag(), sweep = flag(), ex = num() + ox, ey = num() + oy;
      for (const p of arcTo(x, y, rx, ry, turn, large, sweep, ex, ey)) go(p);
    } else throw new Error(`${cmd} in ${d}`);
    last = C;
  }
  return out.filter((l) => l.length > 1);
}

const circle = (cx, cy, rx, ry = rx) => [[[cx + rx, cy], ...arcTo(cx + rx, cy, rx, ry, 0, false, true, cx - rx, cy), ...arcTo(cx - rx, cy, rx, ry, 0, false, true, cx + rx, cy)]];

function shape([tag, a]) {
  const n = (k) => Number(a[k] ?? 0);
  if (tag === "path") return lines(a.d);
  if (tag === "circle") return circle(n("cx"), n("cy"), n("r"));
  if (tag === "ellipse") return circle(n("cx"), n("cy"), n("rx"), n("ry"));
  if (tag === "line") return [[[n("x1"), n("y1")], [n("x2"), n("y2")]]];
  if (tag === "polyline" || tag === "polygon") {
    const v = a.points.trim().split(/[\s,]+/).map(Number), l = [];
    for (let i = 0; i < v.length; i += 2) l.push([v[i], v[i + 1]]);
    return [tag === "polygon" ? [...l, l[0]] : l];
  }
  if (tag === "rect") {
    const x = n("x"), y = n("y"), w = n("width"), h = n("height"), r = n("rx") || n("ry");
    return lines(r ? `M${x + r} ${y}h${w - 2 * r}a${r} ${r} 0 0 1 ${r} ${r}v${h - 2 * r}a${r} ${r} 0 0 1 ${-r} ${r}h${2 * r - w}a${r} ${r} 0 0 1 ${-r} ${-r}v${2 * r - h}a${r} ${r} 0 0 1 ${r} ${-r}Z` : `M${x} ${y}h${w}v${h}h${-w}Z`);
  }
  throw new Error(tag);
}

const kebab = (s) => s.replace(/([a-z0-9])([A-Z])/g, "$1-$2").replace(/([a-zA-Z])(\d)/g, "$1-$2").toLowerCase();
const all = [];
for (const name of names) {
  let mod;
  for (const file of [kebab(name), kebab(name).replace(/(\d)-?x-?(\d)/, "$1x$2")]) {
    try {
      let at = `${dir}/${file}.mjs`;
      const other = readFileSync(at, "utf8").match(/from ['"]\.\/([\w-]+\.mjs)['"]/); // the old name of an icon
      if (other) at = `${dir}/${other[1]}`;
      mod = await import(pathToFileURL(at));
      break;
    } catch (e) { if (e.code !== "ENOENT") throw e; }
  }
  if (!mod) throw new Error(`no icon ${name}`);
  all.push([name, mod.__iconData.node.flatMap(shape)]);
}
const f = (v) => { const s = String(round(v)); return s.includes(".") ? s : `${s}.0`; };
writeFileSync("ventana/kit/src/icons_gen.rs", `// Made by scripts/iconos.mjs from Lucide (ISC licence). Do not edit.

/// The icons of the interface, drawn on a grid of 24 x 24.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Icon {
${all.map(([n]) => `    ${n},`).join("\n")}
}

type Lines = &'static [&'static [(f32, f32)]];

pub(crate) fn lines(icon: Icon) -> Lines {
    match icon {
${all.map(([n, ls]) => `        Icon::${n} => &[${ls.map((l) => `&[${l.map(([x, y]) => `(${f(x)}, ${f(y)})`).join(", ")}]`).join(", ")}],`).join("\n")}
    }
}
`);
console.log(`${all.length} icons`);
