/** How the screen is arranged: columns with stacks of panels. The program checks it again before saving it. */
export type DockId = "scenes" | "buttons" | "replay" | "sound" | "graphics" | "score" | "words" | "prompter" | "mixer";
export interface Column { width: number; stacks: DockId[][] }
/** `tile` and `pad` are the widths of the scenes and of the buttons; 0 is as they come. */
export interface Space { top: number; tile: number; pad: number; columns: Column[] }
/** Where a panel is left: over another stack, in a stack with others, or in a column of its own before column `side`. */
export type Spot = { col: number; at: number; join?: boolean } | { side: number };

export const DOCKS: Record<DockId, string> = {
  scenes: "Escenas", buttons: "Botones", replay: "Repetición", sound: "Sonido", graphics: "Gráficos en pantalla", score: "Marcador", words: "Letras", prompter: "Apuntador", mixer: "ATEM",
};
export const MAX_COLUMNS = 3;
const NARROWEST = 20;

function tidy(space: Space, cols: Column[]): Space {
  const columns = cols.map((c) => ({ ...c, stacks: c.stacks.filter((s) => s.length) })).filter((c) => c.stacks.length);
  if (columns.length > MAX_COLUMNS) return space;
  if (columns.length !== space.columns.length) {
    columns.forEach((c) => (c.width = Math.floor(100 / columns.length)));
    const first = columns[0];
    if (first) first.width += 100 % columns.length;
  }
  return { ...space, columns };
}

/** The places are those of before the panel leaves its own. */
export function move(space: Space, id: DockId, to: Spot): Space {
  const cols = space.columns.map((c) => ({ width: c.width, stacks: c.stacks.map((s) => s.filter((x) => x !== id)) }));
  if ("side" in to) cols.splice(to.side, 0, { width: 0, stacks: [[id]] });
  else if (to.join) cols[to.col]?.stacks[to.at]?.push(id);
  else cols[to.col]?.stacks.splice(to.at, 0, [id]);
  return tidy(space, cols);
}

export type Step = "left" | "right" | "up" | "down" | "join" | "apart";

/** One step without the mouse. Nothing when there is nowhere to go. */
export function step(space: Space, id: DockId, how: Step): Space | null {
  const col = space.columns.findIndex((c) => c.stacks.some((s) => s.includes(id)));
  const stacks = space.columns[col]?.stacks;
  if (!stacks) return null;
  const at = stacks.findIndex((s) => s.includes(id));
  const shared = (stacks[at]?.length ?? 0) > 1;
  const more = space.columns.length < MAX_COLUMNS && (shared || stacks.length > 1);
  const last = space.columns.length - 1;
  switch (how) {
    case "left": return col > 0 ? move(space, id, { col: col - 1, at: space.columns[col - 1]?.stacks.length ?? 0 }) : more ? move(space, id, { side: 0 }) : null;
    case "right": return col < last ? move(space, id, { col: col + 1, at: space.columns[col + 1]?.stacks.length ?? 0 }) : more ? move(space, id, { side: last + 1 }) : null;
    case "up": return shared ? move(space, id, { col, at }) : at > 0 ? move(space, id, { col, at: at - 1 }) : null;
    case "down": return shared ? move(space, id, { col, at: at + 1 }) : at < stacks.length - 1 ? move(space, id, { col, at: at + 2 }) : null;
    case "join": return shared || stacks.length < 2 ? null : move(space, id, { col, at: at > 0 ? at - 1 : 1, join: true });
    case "apart": return shared ? move(space, id, { col, at: at + 1 }) : null;
  }
}

/** Column `i` gets this much more, in %, from the one at its right. */
export function widen(space: Space, i: number, by: number): Space {
  const a = space.columns[i];
  const b = space.columns[i + 1];
  if (!a || !b) return space;
  const d = Math.min(Math.max(Math.round(by), NARROWEST - a.width), b.width - NARROWEST);
  return { ...space, columns: space.columns.map((c, n) => (n === i ? { ...c, width: a.width + d } : n === i + 1 ? { ...c, width: b.width - d } : c)) };
}
