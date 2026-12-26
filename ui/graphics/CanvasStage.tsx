import { useRef, useState, type PointerEvent, type RefObject } from "react";
import type { State } from "../api";
import { useCell } from "../sheet";
import { CanvasView, EmptyPlaces, type CanvasLayer } from "./Canvas";
import type { Graphic } from "./Graphic";
import { drag, linesOf, resize, type Box, type Handle } from "./shape";

const HANDLES: [Handle, string, string][] = [["nw", "0%", "0%"], ["n", "50%", "0%"], ["ne", "100%", "0%"], ["e", "100%", "50%"], ["se", "100%", "100%"], ["s", "50%", "100%"], ["sw", "0%", "100%"], ["w", "0%", "50%"]];

/** The design over the picture on air: each layer is taken, moved and stretched where it is. */
export function CanvasStage({ s, g, chosen, onChoose, onBox, onDone, stage }: { s: State; g: Graphic; chosen: string; onChoose: (id: string) => void; onBox: (id: string, b: Box) => void; onDone: () => void; stage: RefObject<HTMLDivElement | null> }) {
  const at = s.takes.findIndex((t) => t.id === s.program);
  const picture = useCell(at < 0 ? s.takes.length : at);
  const layers = g.layers ?? [];
  const own = layers.some((l) => l.kind === "program" && !l.hidden);
  const hold = useRef<{ l: CanvasLayer; handle: Handle | null; x: number; y: number; moved: boolean } | null>(null);
  const [lines, setLines] = useState<{ x: number | null; y: number | null }>({ x: null, y: null });
  const one = layers.find((l) => l.id === chosen);
  const point = (e: PointerEvent) => {
    const r = stage.current!.getBoundingClientRect();
    return { x: ((e.clientX - r.left) / r.width) * 100, y: ((e.clientY - r.top) / r.height) * 100 };
  };
  const down = (e: PointerEvent) => {
    if (e.button) return;
    const p = point(e);
    const handle = ((e.target as HTMLElement).dataset.handle as Handle | undefined) ?? null;
    const hit = (l: CanvasLayer) => !l.hidden && !l.locked && p.x >= l.x && p.x <= l.x + l.w && p.y >= l.y && p.y <= l.y + l.h;
    const l = handle ? one : e.altKey && one && hit(one) ? one : [...layers].reverse().find(hit);
    onChoose(l?.id ?? "");
    if (!l || l.locked) return;
    hold.current = { l, handle, ...p, moved: false };
    stage.current?.setPointerCapture(e.pointerId);
  };
  const move = (e: PointerEvent) => {
    const h = hold.current;
    if (!h) return;
    const p = point(e);
    if (!h.moved && Math.hypot(p.x - h.x, p.y - h.y) < 0.4) return;
    h.moved = true;
    const near = e.ctrlKey ? null : linesOf(layers.filter((o) => o.id !== h.l.id && !o.hidden));
    const whole = h.l.kind === "program";
    const r = h.handle ? resize(h.l, h.handle, p.x - h.x, p.y - h.y, near, (whole && h.l.fit !== "cover") || h.l.kind === "qr" || e.shiftKey, whole) : drag(h.l, p.x - h.x, p.y - h.y, near, whole);
    setLines(r.at);
    onBox(h.l.id, r.box);
  };
  const up = () => {
    if (hold.current?.moved) onDone();
    hold.current = null;
    setLines({ x: null, y: null });
  };
  const view = <canvas ref={picture} width={1280} height={720} className="absolute inset-0 h-full w-full" />;
  return (
    <div ref={stage} className="g-stage aspect-video w-full touch-none select-none bg-black outline-offset-4 focus-visible:outline-2 focus-visible:outline-[var(--accent)]" tabIndex={0} role="group" aria-label="El diseño: las flechas mueven la capa elegida, con Mayúsculas cambian su tamaño" onPointerDown={down} onPointerMove={move} onPointerUp={up} onPointerCancel={up} data-testid="canvas-stage">
      {own ? null : view}
      <CanvasView g={g} files="api/file/" program={() => view} />
      <EmptyPlaces g={g} words />
      {lines.x === null ? null : <span className="pointer-events-none absolute inset-y-0 w-px bg-[var(--accent)]" style={{ left: `${lines.x}%` }} />}
      {lines.y === null ? null : <span className="pointer-events-none absolute inset-x-0 h-px bg-[var(--accent)]" style={{ top: `${lines.y}%` }} />}
      {one && !one.hidden ? (
        <div className={`pointer-events-none absolute border-2 ${one.locked ? "border-dashed border-white/70" : "border-[var(--accent)]"}`} style={{ left: `${one.x}%`, top: `${one.y}%`, width: `${one.w}%`, height: `${one.h}%` }} data-testid="chosen">
          {one.locked ? null : HANDLES.map(([h, x, y]) => <span key={h} data-handle={h} className="pointer-events-auto absolute grid size-7 -translate-x-1/2 -translate-y-1/2 place-items-center" style={{ left: `clamp(0.4rem, ${x}, calc(100% - 0.4rem))`, top: `clamp(0.4rem, ${y}, calc(100% - 0.4rem))`, cursor: `${h}-resize` }}><span className="pointer-events-none size-3 rounded-full border border-black bg-[var(--accent)]" /></span>)}
        </div>
      ) : null}
    </div>
  );
}
