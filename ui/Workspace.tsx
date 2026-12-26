import { useEffect, useRef, useState, type KeyboardEvent, type MouseEvent, type PointerEvent, type ReactNode } from "react";
import { Button } from "@heroui/react";
import { ArrowDown, ArrowLeft, ArrowRight, ArrowUp, Combine, GripVertical, SplitSquareVertical } from "lucide-react";
import { act, type State } from "./api";
import { Range } from "./graphics/Pieces";
import { coverMonitors } from "./Monitors";
import { DOCKS, MAX_COLUMNS, move, step, widen, type DockId, type Space, type Spot, type Step } from "./space";
import { say } from "./words";

/** The arrangement, changed here at once and kept by the program. */
export function useSpace(s: State) {
  const [draft, setDraft] = useState<Space | null>(null);
  const kept = JSON.stringify(s.space);
  useEffect(() => setDraft(null), [kept]);
  const save = (space: Space) => {
    setDraft(space);
    act("setSpace", { space }).catch((e: unknown) => { setDraft(null); say(e); });
  };
  return { space: draft ?? s.space, show: setDraft, save };
}

/** Without this the browser selects text, or carries away what was selected, and the drag ends. */
const still = (e: MouseEvent) => e.preventDefault();

/** A line that is dragged, or moved with the arrows, to give more room to one side. */
export function Divider({ way, label, value, onGrab, onDrag, onEnd, onStep, onReset }: { way: "rows" | "columns"; label: string; value: number; onGrab: () => void; onDrag: (px: number) => void; onEnd: () => void; onStep: (n: number) => void; onReset: () => void }) {
  const from = useRef<number | null>(null);
  const free = useRef<(() => void) | null>(null);
  const rows = way === "rows";
  const down = (e: PointerEvent<HTMLDivElement>) => {
    from.current = rows ? e.clientY : e.clientX;
    e.currentTarget.focus({ preventScroll: true });
    e.currentTarget.setPointerCapture(e.pointerId);
    free.current = coverMonitors(); // they are windows: the mouse would be lost over them
    onGrab();
  };
  const up = () => {
    if (from.current === null) return;
    from.current = null;
    free.current?.();
    onEnd();
  };
  useEffect(() => () => free.current?.(), []);
  const key = (e: KeyboardEvent) => {
    const n = { ArrowUp: rows ? -2 : 0, ArrowDown: rows ? 2 : 0, ArrowLeft: rows ? 0 : -2, ArrowRight: rows ? 0 : 2 }[e.key];
    if (n) { e.preventDefault(); onStep(n); }
  };
  return (
    <div role="separator" tabIndex={0} aria-orientation={rows ? "horizontal" : "vertical"} aria-label={label} aria-valuenow={value} aria-valuemin={0} aria-valuemax={100} title={`${label}. Doble clic: como venía`} data-testid={`divider-${way}`}
      className={`group flex touch-none items-center justify-center rounded outline-offset-2 focus-visible:outline-2 focus-visible:outline-[var(--accent)] ${rows ? "h-5 min-w-0 flex-1 cursor-row-resize" : "hidden w-5 shrink-0 cursor-col-resize self-stretch min-[900px]:flex"}`}
      onMouseDown={still} onPointerDown={down} onPointerMove={(e) => { if (from.current !== null) onDrag((rows ? e.clientY : e.clientX) - from.current); }} onPointerUp={up} onPointerCancel={up} onDoubleClick={onReset} onKeyDown={key}>
      <span className={`rounded-full bg-[var(--border)] group-hover:bg-[var(--accent)] group-focus-visible:bg-[var(--accent)] ${rows ? "h-1 w-16" : "h-16 w-1"}`} />
    </div>
  );
}

/** What a panel needs to be in the screen. */
export interface Dock { show: boolean; titled?: boolean; always?: boolean; extra?: ReactNode; body: ReactNode }

/** The one that was opened last goes first: which panel of each stack is seen, also after another screen. */
let recent: DockId[] = [];

function Stack({ ids, docks, onOpen }: { ids: DockId[]; docks: Record<DockId, Dock>; onOpen: () => void }) {
  const seen = ids.filter((id) => docks[id].show);
  const rank = (id: DockId) => { const i = recent.indexOf(id); return i < 0 ? recent.length : i; };
  const active = [...seen].sort((a, b) => rank(a) - rank(b))[0];
  const open = (id: DockId) => { recent = [id, ...recent.filter((x) => x !== id)]; onOpen(); };
  const alone = seen.length === 1;
  return (
    <div className={active ? "flex min-w-0 flex-col gap-3" : "hidden"} data-testid="stack">
      {active && (!alone || docks[active].titled) ? (
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
          {alone ? <h2 className="text-base font-semibold">{DOCKS[active]}</h2> : (
            <div role="group" aria-label="Qué ver" className="flex min-w-0 flex-wrap gap-1">
              {seen.map((id) => <Button key={id} variant={id === active ? "secondary" : "ghost"} aria-pressed={id === active} className="min-h-10 px-3.5 text-[15px] font-semibold" onPress={() => open(id)} data-testid={`deck-${id}`}>{DOCKS[id]}</Button>)}
            </div>
          )}
          {docks[active].extra}
        </div>
      ) : null}
      {ids.map((id) => (id === active || docks[id].always ? <div key={id} className={id === active ? "flex min-w-0 flex-col gap-3" : "hidden"}>{docks[id].body}</div> : null))}
    </div>
  );
}

/** The columns of panels, with a line between them. */
export function Columns({ space, docks, onShow, onSave }: { space: Space; docks: Record<DockId, Dock>; onShow: (s: Space) => void; onSave: (s: Space) => void }) {
  const [, again] = useState(0);
  const box = useRef<HTMLDivElement>(null);
  const start = useRef(space);
  const now = useRef(space);
  now.current = space;
  // A column with nothing to show leaves its room to the others.
  const seen = space.columns.map((c, i) => ({ c, i })).filter(({ c }) => c.stacks.some((st) => st.some((id) => docks[id].show)));
  return (
    <div ref={box} className="flex flex-col gap-5 min-[900px]:flex-row min-[900px]:gap-0" data-testid="columns">
      {space.columns.map((c, i) => {
        const at = seen.findIndex((x) => x.i === i);
        return [
          at > 0 ? <Divider key={`d${i}`} way="columns" label="Ancho de los paneles" value={space.columns[i - 1]?.width ?? 0} onGrab={() => (start.current = space)}
            onDrag={(px) => onShow(widen(start.current, i - 1, (px / (box.current?.clientWidth || 1)) * 100))} onEnd={() => onSave(now.current)} onStep={(n) => onSave(widen(space, i - 1, n))}
            onReset={() => onSave({ ...space, columns: space.columns.map((x, n) => ({ ...x, width: space.columns.length === 2 ? (n ? 33 : 67) : n ? 33 : 34 })) })} /> : null,
          <div key={`c${i}`} className={at < 0 ? "hidden" : "flex min-w-0 flex-col gap-5"} style={{ flex: `${c.width} 1 0%` }} data-testid="column">
            {c.stacks.map((st) => <Stack key={st.join()} ids={st} docks={docks} onOpen={() => again((n) => n + 1)} />)}
          </div>,
        ];
      })}
    </div>
  );
}

const STEPS: { id: Step; name: string; icon: typeof ArrowUp }[] = [
  { id: "left", name: "A la izquierda", icon: ArrowLeft }, { id: "right", name: "A la derecha", icon: ArrowRight }, { id: "up", name: "Subir", icon: ArrowUp }, { id: "down", name: "Bajar", icon: ArrowDown },
  { id: "join", name: "Juntar en pestañas", icon: Combine }, { id: "apart", name: "Separar", icon: SplitSquareVertical },
];
const same = (a: Spot | null, b: Spot) => JSON.stringify(a) === JSON.stringify(b);

/** The plan of the screen: each panel is a tag that is dragged to where it should be. */
export function Arrange({ space, docks, onShow, onSave, onClose }: { space: Space; docks: Record<DockId, Dock>; onShow: (s: Space) => void; onSave: (s: Space) => void; onClose: () => void }) {
  const [chosen, setChosen] = useState<DockId | null>(null);
  const [drag, setDrag] = useState<{ id: DockId; x: number; y: number } | null>(null);
  const [over, setOver] = useState<Spot | null>(null);
  const hold = useRef<{ id: DockId; x: number; y: number; moved: boolean; free?: () => void } | null>(null);
  const plan = useRef<HTMLDivElement>(null);
  useEffect(() => () => hold.current?.free?.(), []);

  const find = (x: number, y: number): Spot | null => {
    const inside = (e: Element, room = 0) => { const r = e.getBoundingClientRect(); return x >= r.left - room && x <= r.right + room && y >= r.top - room && y <= r.bottom + room; };
    const side = [...(plan.current?.querySelectorAll<HTMLElement>("[data-side]") ?? [])].find((e) => inside(e));
    if (side) return { side: Number(side.dataset.side) };
    const c = [...(plan.current?.querySelectorAll<HTMLElement>("[data-col]") ?? [])].find((e) => inside(e, 6));
    if (!c) return null;
    const col = Number(c.dataset.col);
    const stacks = [...c.querySelectorAll<HTMLElement>("[data-stack]")];
    for (const [at, e] of stacks.entries()) {
      const r = e.getBoundingClientRect();
      if (y < r.top + r.height * 0.28) return { col, at };
      if (y < r.bottom - r.height * 0.28) return { col, at, join: true };
    }
    return { col, at: stacks.length };
  };
  const down = (id: DockId) => (e: PointerEvent<HTMLDivElement>) => {
    e.currentTarget.focus({ preventScroll: true });
    e.currentTarget.setPointerCapture(e.pointerId);
    hold.current = { id, x: e.clientX, y: e.clientY, moved: false };
  };
  const drift = (e: PointerEvent) => {
    const h = hold.current;
    if (!h || (!h.moved && Math.hypot(e.clientX - h.x, e.clientY - h.y) < 6)) return;
    if (!h.moved) { h.moved = true; h.free = coverMonitors(); }
    setDrag({ id: h.id, x: e.clientX, y: e.clientY });
    setOver(find(e.clientX, e.clientY));
  };
  const up = (e: PointerEvent) => {
    const h = hold.current;
    hold.current = null;
    h?.free?.();
    setDrag(null);
    setOver(null);
    if (!h) return;
    if (!h.moved) return setChosen(h.id === chosen ? null : h.id);
    const to = e.type === "pointerup" ? find(e.clientX, e.clientY) : null;
    if (to) { setChosen(h.id); onSave(move(space, h.id, to)); }
  };
  const go = (id: DockId, how: Step) => { const next = step(space, id, how); if (next) onSave(next); };
  const key = (id: DockId) => (e: KeyboardEvent) => {
    const how = ({ ArrowLeft: "left", ArrowRight: "right", ArrowUp: "up", ArrowDown: "down" } as Record<string, Step>)[e.key];
    if (how) { e.preventDefault(); setChosen(id); go(id, how); } else if (e.key === "Enter" || e.key === " ") { e.preventDefault(); setChosen(id === chosen ? null : id); }
  };
  const mark = "bg-[var(--accent)]";
  const line = (spot: Spot) => <div className={`h-1 rounded-full ${same(over, spot) ? mark : "bg-transparent"}`} />;
  const edge = (side: number) => (space.columns.length < MAX_COLUMNS ? (
    <div data-side={side} className={`flex min-h-12 items-center justify-center rounded-xl border border-dashed px-2 text-center text-xs min-[900px]:w-20 ${same(over, { side }) ? "border-[var(--accent)] text-[var(--accent)]" : "border-[var(--border)] text-[var(--muted)]"}`}>Otra columna</div>
  ) : null);
  return (
    <section aria-label="Acomodar los paneles" className="flex select-none flex-col gap-4 rounded-2xl bg-[var(--surface)] p-4" data-testid="arrange">
      <div className="flex flex-wrap items-center gap-3">
        <div className="min-w-0 flex-1 basis-64">
          <h2 className="text-base font-semibold">Acomodar los paneles</h2>
          <p className="text-sm text-[var(--muted)]">Arrastra cada panel a donde lo quieras. Suéltalo encima de otro para juntarlos en pestañas.</p>
        </div>
        <Button variant="secondary" onPress={() => { setChosen(null); onSave({ top: 0, tile: 0, pad: 0, columns: [] }); }} data-testid="arrange-reset">Dejar como venía</Button>
        <Button onPress={onClose} data-testid="arrange-done">Listo</Button>
      </div>
      <div ref={plan} className="flex flex-col gap-3 min-[900px]:flex-row">
        {edge(0)}
        {space.columns.map((c, col) => (
          <div key={col} data-col={col} className="flex min-w-0 flex-col gap-1 rounded-xl bg-[var(--background)] p-2.5" style={{ flex: `${c.width} 1 0%` }}>
            {c.stacks.map((st, at) => (
              <div key={st.join()} className="flex flex-col gap-1">
                {line({ col, at })}
                <div data-stack={at} className={`flex flex-wrap gap-1.5 rounded-lg p-1 ${same(over, { col, at, join: true }) ? "outline-2 outline-[var(--accent)]" : ""} bg-[var(--default)]`}>
                  {st.map((id) => (
                    <div key={id} role="button" tabIndex={0} aria-pressed={id === chosen} aria-label={`Mover ${DOCKS[id]}`} data-testid="tag" data-id={id} onMouseDown={still} onPointerDown={down(id)} onPointerMove={drift} onPointerUp={up} onPointerCancel={up} onKeyDown={key(id)}
                      className={`flex min-h-10 min-w-0 cursor-grab touch-none select-none items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium outline-offset-2 focus-visible:outline-2 focus-visible:outline-[var(--accent)] ${id === chosen ? "bg-[var(--foreground)] text-black" : "bg-[var(--surface)]"} ${drag?.id === id ? "opacity-40" : ""}`}>
                      <GripVertical size={16} aria-hidden className="shrink-0" /><span className="min-w-0">{DOCKS[id]}{docks[id].show ? null : <span className="text-xs font-normal opacity-75"> · sale al usarlo</span>}</span>
                    </div>
                  ))}
                </div>
              </div>
            ))}
            {line({ col, at: c.stacks.length })}
          </div>
        ))}
        {edge(space.columns.length)}
      </div>
      {chosen ? (
        <div role="group" aria-label={`Mover ${DOCKS[chosen]}`} className="flex flex-wrap items-center gap-2">
          <span className="text-sm font-medium">{DOCKS[chosen]}</span>
          {STEPS.map((x) => <Button key={x.id} size="sm" variant="secondary" className="min-h-10" isDisabled={!step(space, chosen, x.id)} onPress={() => go(chosen, x.id)} data-testid={`step-${x.id}`}><x.icon size={16} aria-hidden />{x.name}</Button>)}
        </div>
      ) : null}
      <div className="grid gap-x-8 gap-y-3 border-t border-[var(--border)] pt-3.5 min-[700px]:grid-cols-2">
        <Range label="Tamaño de las escenas" value={space.tile || TILE} min={120} max={320} step={8} unit={(v) => `${v} px`} onChange={(tile) => onShow({ ...space, tile })} onDone={(tile) => onSave({ ...space, tile })} />
        <Range label="Tamaño de los botones" value={space.pad || PAD} min={88} max={200} step={8} unit={(v) => `${v} px`} onChange={(pad) => onShow({ ...space, pad })} onDone={(pad) => onSave({ ...space, pad })} />
      </div>
      {drag ? <div className="pointer-events-none fixed z-50 rounded-lg bg-[var(--accent)] px-3 py-2 text-sm font-semibold text-black" style={{ left: Math.min(drag.x + 12, innerWidth - 180), top: drag.y + 12 }}>{DOCKS[drag.id]}</div> : null}
    </section>
  );
}

/** As they come, in points. */
export const TILE = 184;
export const PAD = 108;
