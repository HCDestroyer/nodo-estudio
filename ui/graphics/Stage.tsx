import { useRef, type KeyboardEvent, type PointerEvent } from "react";
import { Button } from "@heroui/react";
import type { State } from "../api";
import { useCell } from "../sheet";
import { CanvasView, EmptyPlaces } from "./Canvas";
import { holdsProgram } from "./designs";
import { GraphicView, type Graphic } from "./Graphic";

const FILES = "api/file/";
const clamp = (v: number) => Math.min(100, Math.max(0, v));
/** Close to a usual place, it goes to it. */
const snap = (v: number, usual: number[]) => usual.find((u) => Math.abs(u - v) < 1.6) ?? Math.round(v * 10) / 10;
const XS = [0, 4, 50, 96, 100];
const YS = [0, 6, 50, 90, 100];

/** The picture on air with the graphic over it. It is moved with the mouse, a finger or the arrows. */
export function Stage({ s, g, others, onMove }: { s: State; g: Graphic; others: Graphic[]; onMove: (p: { x: number; y: number }) => void }) {
  const canvas = useCell(s.takes.some((t) => t.id === s.program) ? s.takes.findIndex((t) => t.id === s.program) : s.takes.length);
  const stage = useRef<HTMLDivElement>(null);
  const hold = useRef<{ dx: number; dy: number } | null>(null);
  const boxes = () => {
    const el = stage.current;
    const it = el?.querySelector(`[data-graphic="${g.id}"]`);
    return el && it ? { all: el.getBoundingClientRect(), one: it.getBoundingClientRect() } : null;
  };
  const down = (e: PointerEvent) => {
    const b = boxes();
    if (!b || e.clientX < b.one.left || e.clientX > b.one.right || e.clientY < b.one.top || e.clientY > b.one.bottom) return;
    hold.current = { dx: e.clientX - b.one.left, dy: e.clientY - b.one.top };
    stage.current?.setPointerCapture(e.pointerId);
  };
  const move = (e: PointerEvent) => {
    const b = boxes();
    if (!hold.current || !b) return;
    const share = (at: number, room: number) => (room < 2 ? 50 : clamp((at / room) * 100));
    onMove({
      x: snap(share(e.clientX - hold.current.dx - b.all.left, b.all.width - b.one.width), XS),
      y: snap(share(e.clientY - hold.current.dy - b.all.top, b.all.height - b.one.height), YS),
    });
  };
  const key = (e: KeyboardEvent) => {
    const by = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key];
    if (!by) return;
    e.preventDefault();
    const step = e.shiftKey ? 5 : 1;
    onMove({ x: clamp(g.x + (by[0] ?? 0) * step), y: clamp(g.y + (by[1] ?? 0) * step) });
  };
  return (
    <div
      ref={stage} className="g-stage aspect-video w-full cursor-move touch-none select-none bg-black" tabIndex={0} role="group" data-testid="stage"
      aria-label="Lugar del gráfico: arrástralo, o muévelo con las flechas" onPointerDown={down} onPointerMove={move} onPointerUp={() => (hold.current = null)} onPointerCancel={() => (hold.current = null)} onKeyDown={key}
    >
      <canvas ref={canvas} width={1280} height={720} className="absolute inset-0 h-full w-full" />
      <div className="pointer-events-none">{others.map((o) => <GraphicView key={o.id} g={o} files={FILES} still />)}</div>
      <GraphicView g={g} files={FILES} />
    </div>
  );
}

const PLACES = [["Arriba a la izquierda", 4, 6], ["Arriba al centro", 50, 6], ["Arriba a la derecha", 96, 6], ["A la izquierda", 4, 50], ["Al centro", 50, 50], ["A la derecha", 96, 50], ["Abajo a la izquierda", 4, 90], ["Abajo al centro", 50, 90], ["Abajo a la derecha", 96, 90]] as const;

export function Places({ g, onMove }: { g: Graphic; onMove: (p: { x: number; y: number }) => void }) {
  return (
    <div className="grid w-36 grid-cols-3 gap-1" role="group" aria-label="Lugares">
      {PLACES.map(([name, x, y]) => {
        const here = Math.abs(g.x - x) < 2 && Math.abs(g.y - y) < 2;
        return <Button key={name} isIconOnly variant="secondary" className="h-9 w-full rounded-md" aria-label={name} aria-pressed={here} onPress={() => onMove({ x, y })}><span className={`block h-1.5 w-3.5 rounded-sm ${here ? "bg-[var(--accent)]" : "bg-[#6f7682]"}`} /></Button>;
      })}
    </div>
  );
}

/** A small one, still. */
export function Thumb({ g, className = "" }: { g: Graphic; className?: string }) {
  if (g.kind === "canvas") {
    return (
      <div className={`g-stage aspect-video w-full ${holdsProgram(g) ? "bg-black" : "bg-[linear-gradient(160deg,#39424f,#171b21_70%)]"} ${className}`}>
        <CanvasView g={g} files={FILES} still program={() => <div className="grid h-full w-full place-items-center bg-[linear-gradient(160deg,#39424f,#171b21_70%)] text-[7cqh] text-white">Tu programa</div>} />
        <EmptyPlaces g={g} />
      </div>
    );
  }
  return <div className={`g-stage aspect-video w-full bg-[linear-gradient(160deg,#39424f,#171b21_70%)] ${className}`}><GraphicView g={g} files={FILES} still /></div>;
}
