import { useEffect, useRef, useState } from "react";
import { Button } from "@heroui/react";
import { House, RotateCw } from "lucide-react";
import { act, type Take } from "./api";
import { Dialog } from "./Dialog";
import { say } from "./words";

export const ZOOMS = [50, 75, 100, 125, 150, 200];

type Touch = Record<string, string | number | boolean>;

/** The page of a take, to use it: what is done over its picture is done in the page, in order. */
export function PageView({ take, onClose }: { take: Take; onClose: () => void }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const send = useRef<(t: Touch) => void>(() => undefined);
  const [seen, setSeen] = useState(false);
  useEffect(() => {
    const c = canvas.current;
    if (!c) return;
    let open = true;
    let waiting: Touch[] = [];
    let busy = false;
    const flush = async () => {
      if (busy) return;
      busy = true;
      while (waiting.length) {
        const touches = waiting;
        waiting = [];
        await act("touchPage", { id: take.id, touches }).catch(say);
      }
      busy = false;
    };
    const put = (t: Touch) => {
      const last = waiting[waiting.length - 1];
      if (t.kind === "move" && last?.kind === "move") waiting.pop(); // only where it is now matters
      waiting.push(t);
      void flush();
    };
    send.current = put;
    const draw = async () => {
      while (open) {
        const began = performance.now();
        try {
          const r = await fetch(`api/page.jpg?id=${encodeURIComponent(take.id)}`);
          if (r.status === 200) {
            const p = await createImageBitmap(await r.blob());
            c.getContext("2d")?.drawImage(p, 0, 0, c.width, c.height);
            p.close();
            setSeen(true);
          }
        } catch { /* the next one may come */ }
        await new Promise((ok) => setTimeout(ok, Math.max(10, 66 - (performance.now() - began))));
      }
    };
    void draw();
    const at = (e: MouseEvent) => {
      const r = c.getBoundingClientRect();
      return { x: (e.clientX - r.left) / r.width, y: (e.clientY - r.top) / r.height, shift: e.shiftKey, ctrl: e.ctrlKey, alt: e.altKey };
    };
    let held = false;
    const down = (e: PointerEvent) => {
      if (e.button) return;
      c.focus();
      c.setPointerCapture(e.pointerId);
      held = true;
    };
    const press = (e: MouseEvent) => { if (!e.button) put({ kind: "down", ...at(e), clicks: e.detail }); };
    const lift = (e: MouseEvent) => {
      if (e.button || !held) return;
      held = false;
      put({ kind: "up", ...at(e), clicks: e.detail });
    };
    const move = (e: PointerEvent) => put({ kind: "move", ...at(e), held });
    const leave = (e: PointerEvent) => { if (!held) put({ kind: "leave", ...at(e) }); };
    const wheel = (e: WheelEvent) => {
      e.preventDefault();
      const k = e.deltaMode ? 40 : 1;
      put({ kind: "wheel", ...at(e), dx: Math.round(-e.deltaX * k), dy: Math.round(-e.deltaY * k) });
    };
    let code = 0;
    const written = (e: KeyboardEvent) => {
      e.preventDefault();
      e.stopPropagation();
      put({ kind: "key", code, text: String.fromCharCode(e.charCode), shift: e.shiftKey });
    };
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape" || e.isComposing) return; // Escape is the way out for who only uses the keyboard
      e.stopPropagation();
      if (e.type === "keydown") code = Math.min(255, e.keyCode);
      if (e.type === "keydown" && (e.key === "Dead" || (e.key.length === 1 && e.ctrlKey === e.altKey))) return; // written() says which letter comes out, with its accent
      e.preventDefault();
      const written = e.key === "Enter" ? "\r" : e.key === "Tab" ? "\t" : e.key === "Backspace" ? "\b" : "";
      put({ kind: e.type === "keyup" ? "keyup" : "key", code: Math.min(255, e.keyCode), text: written, shift: e.shiftKey, ctrl: e.ctrlKey && !written, alt: e.altKey && !written });
    };
    const focus = () => put({ kind: "focus" });
    const blur = () => put({ kind: "blur" });
    const no = (e: Event) => e.preventDefault();
    const all: [string, (e: never) => void][] = [["pointerdown", down], ["mousedown", press], ["mouseup", lift], ["pointermove", move], ["pointerleave", leave], ["wheel", wheel], ["keydown", key], ["keyup", key], ["keypress", written], ["focus", focus], ["blur", blur], ["contextmenu", no]];
    all.forEach(([n, f]) => c.addEventListener(n, f as EventListener, { passive: false }));
    c.focus();
    return () => {
      open = false;
      all.forEach(([n, f]) => c.removeEventListener(n, f as EventListener));
      put({ kind: "blur" });
    };
  }, [take.id]);
  return (
    <Dialog open onClose={onClose} size="cover" title={take.name} footer={(
      <>
        <Button variant="ghost" onPress={() => send.current({ kind: "home" })} data-testid="page-home"><House size={18} aria-hidden />Ir al inicio</Button>
        <Button variant="ghost" className="mr-auto" onPress={() => send.current({ kind: "reload" })} data-testid="page-reload"><RotateCw size={18} aria-hidden />Recargar</Button>
        <Button onPress={onClose} data-testid="page-done">Listo</Button>
      </>
    )}>
      <div className="flex flex-col items-center gap-3">
        <canvas ref={canvas} width={1280} height={720} tabIndex={0} role="application" aria-label={`Página de ${take.name}. Escape para salir.`} aria-busy={!seen} className="block aspect-video w-full touch-none bg-black outline-offset-2 focus-visible:outline-2 focus-visible:outline-[var(--accent)]" style={{ maxWidth: "calc((100vh - 19rem) * 16 / 9)" }} data-testid="page" />
        <p className="text-sm text-[var(--muted)]">Lo que haces aquí se ve igual en la escena. Si está al aire, lo ve el público: para escribir una contraseña, sácala antes.</p>
      </div>
    </Dialog>
  );
}
