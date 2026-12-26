import { useEffect, useRef, useState } from "react";
import { Button, Label, TextArea, TextField } from "@heroui/react";
import { ChevronsDown, ChevronsUp, ExternalLink, Pause, Pencil, Play, RotateCcw } from "lucide-react";
import { act, type State } from "./api";
import { Dialog } from "./Dialog";
import { Toggle } from "./Fields";
import { skew } from "./graphics/game";
import { Range } from "./graphics/Pieces";
import { say } from "./words";

export interface PrompterText { show: boolean; text: string; on: boolean; pos: number; at: number; speed: number; size: number; mirror: boolean }

/** Where it is, in heights of its letter (as in estudio/prompter.go). */
export const placeOf = (p: PrompterText, now: number) => (p.on ? p.pos + (Math.max(0, now - p.at) / 10_000) * p.speed : p.pos);

/** The text that runs, in all of its box. Moved without React: sixty times a second. */
function Running({ p }: { p: PrompterText }) {
  const words = useRef<HTMLDivElement>(null);
  const now = useRef(p);
  now.current = p;
  useEffect(() => {
    let id = 0;
    let shown = placeOf(now.current, Date.now() + skew.ms);
    const move = () => {
      const el = words.current;
      const want = placeOf(now.current, Date.now() + skew.ms);
      shown = Math.abs(want - shown) > 12 ? want : shown + (want - shown) * 0.2;
      if (el) {
        const em = parseFloat(getComputedStyle(el).fontSize);
        const end = el.scrollHeight - em; // the last line stays in its place
        el.style.transform = `translateY(${-Math.min(shown * em, Math.max(0, end))}px)`;
      }
      id = requestAnimationFrame(move);
    };
    id = requestAnimationFrame(move);
    return () => cancelAnimationFrame(id);
  }, []);
  return (
    <div className="relative h-full w-full overflow-hidden bg-black text-white [container-type:size]" style={{ transform: p.mirror ? "scaleX(-1)" : undefined }} data-testid="prompter">
      <div className="absolute inset-x-0 top-[30%] h-0.5 bg-[var(--accent)] opacity-60" aria-hidden />
      <div className="absolute inset-x-[5%] top-[30%]"><div ref={words} className="whitespace-pre-wrap break-words font-semibold leading-[1.35]" style={{ fontSize: `${p.size}cqh` }}>{p.text || "Escribe el texto en Nodo Estudio."}</div></div>
    </div>
  );
}

/** Only the text, for the screen in front of the camera. */
export function PrompterScreen({ s }: { s: State }) {
  return <div className="h-full w-full cursor-none"><Running p={s.prompter} /></div>;
}

const prompt = (kind: string, n = 0) => void act("prompt", { kind, n }).catch(say);

export function PrompterBar({ s, phone }: { s: State; phone?: boolean }) {
  const [editing, setEditing] = useState(false);
  const p = s.prompter;
  if (!p.show && !editing) return null;
  return (
    <section aria-label="Apuntador" className="flex flex-col gap-3 rounded-xl bg-[var(--surface)] p-4" data-testid="prompter-bar">
      <div className="flex flex-wrap items-center gap-2">
        <h2 className="min-w-0 flex-1 basis-32 text-base font-semibold">Apuntador</h2>
        {phone ? null : <Button variant="ghost" className="min-h-10" onPress={() => void open(location.href.split("#")[0] + "#apuntador", "_blank")} data-testid="prompter-open"><ExternalLink size={16} aria-hidden />Abrir en otra pantalla</Button>}
        {phone ? null : <Button variant="ghost" className="min-h-10" onPress={() => setEditing(true)} data-testid="prompter-edit"><Pencil size={16} aria-hidden />Texto</Button>}
      </div>
      <div className="aspect-[3/1] w-full overflow-hidden rounded-lg"><Running p={{ ...p, mirror: false, size: Math.max(16, p.size) }} /></div>
      <div className="flex flex-wrap items-center gap-2">
        <Button variant={p.on ? "secondary" : "primary"} className="min-h-12" isDisabled={!p.text} onPress={() => prompt("run", p.on ? 0 : 1)} data-testid="prompter-run">{p.on ? <Pause size={18} aria-hidden /> : <Play size={18} aria-hidden />}{p.on ? "Parar" : "Correr"}</Button>
        <Button variant="secondary" isIconOnly className="size-12" aria-label="Subir unas líneas" onPress={() => prompt("step", -3)}><ChevronsUp size={18} aria-hidden /></Button>
        <Button variant="secondary" isIconOnly className="size-12" aria-label="Bajar unas líneas" onPress={() => prompt("step", 3)}><ChevronsDown size={18} aria-hidden /></Button>
        <Button variant="secondary" className="min-h-12" isDisabled={p.speed <= 2} onPress={() => prompt("speed", -1)}>Más lento</Button>
        <Button variant="secondary" className="min-h-12" isDisabled={p.speed >= 40} onPress={() => prompt("speed", 1)}>Más rápido</Button>
        <Button variant="ghost" className="min-h-12" onPress={() => prompt("start")}><RotateCcw size={16} aria-hidden />Al principio</Button>
      </div>
      {editing ? <PrompterText s={s} onClose={() => setEditing(false)} /> : null}
    </section>
  );
}

export function PrompterText({ s, onClose }: { s: State; onClose: () => void }) {
  const [p, setP] = useState<PrompterText>({ ...s.prompter, show: true });
  const save = (x: PrompterText) => act("setPrompter", { prompter: x }).then(onClose, say);
  return (
    <Dialog open size="lg" onClose={onClose} title="Apuntador" footer={<>{s.prompter.show ? <Button variant="secondary" onPress={() => save({ ...p, show: false })}>Quitar</Button> : <Button variant="secondary" onPress={onClose}>Volver</Button>}<Button onPress={() => save(p)} data-testid="prompter-save">Guardar</Button></>}>
      <div className="flex flex-col gap-5">
        <TextField value={p.text} onChange={(text) => setP({ ...p, text })}><Label>Texto que se lee</Label><TextArea fullWidth rows={12} data-testid="prompter-text" /></TextField>
        <Range label="Tamaño de letra" value={p.size} min={5} max={25} unit={(v) => `${v} %`} onChange={(size) => setP({ ...p, size })} />
        <Toggle label="Al revés, para un vidrio frente a la cámara" on={p.mirror} onChange={(mirror) => setP({ ...p, mirror })} />
        <p className="text-sm text-[var(--muted)]">Ábrelo en otra pantalla de esta computadora, o en una tableta: enciende el mando (en Destino y ajustes, Más ajustes), escanea el código y toca «Apuntador».</p>
      </div>
    </Dialog>
  );
}
