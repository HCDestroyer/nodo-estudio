import { useState } from "react";
import { Button } from "@heroui/react";
import { ArrowDown, ArrowUp, Trash2 } from "lucide-react";
import type { State } from "./api";
import { DEEDS, describe, wayId, waysOf, type Pad, type Step } from "./buttons-words";
import { Dialog } from "./Dialog";
import { Field, Toggle } from "./Fields";
import { Choice } from "./graphics/Editor";
import { Colour, Range } from "./graphics/Pieces";

const KEYS = /^([a-z]|f([1-4]|[6-9]|10))$/i;
const USED = ["F", "C", "R"];

/** Adds one more thing to a button. */
function Adder({ s, onAdd }: { s: State; onAdd: (x: Step) => void }) {
  const [x, setX] = useState<Step>({ do: "" });
  const deed = DEEDS.find((d) => d.id === x.do);
  const things = deed?.of === "take" ? s.takes : deed?.of === "mic" ? s.mics : deed?.of === "graphic" ? s.graphics : deed?.of === "game" ? s.graphics.filter((g) => ["score", "timer", "words"].includes(g.kind)) : null;
  const ways = things && !x.id ? [] : waysOf(s, x);
  const first = (step: Step): Step => { const w = waysOf(s, step)[0]; return w ? { ...step, kind: w.kind, n: w.n } : step; };
  const start = (id: string) => setX(id === "wait" ? { do: id, n: 20 } : first({ do: id }));
  const ready = Boolean(deed) && (!things || Boolean(x.id)) && (x.do !== "link" || /^https?:\/\/\S+$/.test(x.url?.trim() ?? ""));
  return (
    <div className="flex flex-col gap-4 rounded-xl bg-[var(--surface-secondary)] p-4" data-testid="adder">
      <Choice label="Qué hace" value={x.do} options={DEEDS} onChange={start} />
      {things ? (things.length ? <Choice label="Cuál" value={x.id ?? ""} options={things.map((t) => ({ id: t.id, name: t.name }))} onChange={(id) => setX(first({ do: x.do, id }))} /> : <p className="text-sm">Todavía no hay ninguno en este panel.</p>) : null}
      {ways.length ? <Choice label="Cómo" value={wayId(x)} options={ways.map((w) => ({ id: wayId(w), name: w.name }))} onChange={(id) => { const w = ways.find((y) => wayId(y) === id); if (w) setX({ ...x, kind: w.kind, n: w.n }); }} /> : null}
      {x.do === "wait" ? <Range label="Cuánto" value={(x.n ?? 20) / 10} min={0.5} max={60} step={0.5} unit={(v) => `${v.toLocaleString("es")} s`} onChange={(v) => setX({ ...x, n: Math.round(v * 10) })} /> : null}
      {x.do === "link" ? <Field label="Dirección" value={x.url ?? ""} onChange={(url) => setX({ ...x, url })} placeholder="https://" help="Se llama al pulsar el botón. Sirve con programas que se manejan por una dirección web." /> : null}
      <div><Button variant="secondary" isDisabled={!ready} onPress={() => { onAdd(x); setX({ do: "" }); }} data-testid="step-add">Agregar al botón</Button></div>
    </div>
  );
}

export function ButtonEditor({ s, first, onSave, onClose }: { s: State; first: Pad; onSave: (b: Pad) => void; onClose: () => void }) {
  const [b, setB] = useState(first);
  const steps = (f: (x: Step[]) => Step[]) => setB((o) => ({ ...o, steps: f([...o.steps]) }));
  const key = b.key.trim().toUpperCase();
  const wrong = key && (!KEYS.test(key) || USED.includes(key)) ? "Usa una letra o una tecla de F1 a F10. F, C, R y F5 ya tienen su función." : s.buttons.some((x) => x.id !== b.id && x.key === key && key) ? "Esa tecla ya la usa otro botón." : "";
  return (
    <Dialog open size="lg" onClose={onClose} title={first.id ? "Cambiar botón" : "Nuevo botón"} footer={<><Button variant="secondary" onPress={onClose}>Volver</Button><Button isDisabled={!b.steps.length || Boolean(wrong)} onPress={() => onSave({ ...b, key, name: b.name.trim() || describe(s, b.steps[0]!) })} data-testid="pad-save">Guardar</Button></>}>
      <div className="flex flex-col gap-5">
        <Field label="Nombre" value={b.name} onChange={(name) => setB({ ...b, name })} placeholder="Gol local" testId="pad-name" />
        {b.steps.length ? (
          <ol className="divide-y divide-[var(--separator)]" aria-label="Lo que hace, en orden">
            {b.steps.map((x, i) => (
              <li key={i} className="flex flex-wrap items-center gap-x-3 py-2" data-testid="step">
                <span className="w-5 shrink-0 text-right text-sm tabular-nums text-[var(--muted)]">{i + 1}</span>
                <span className="min-w-0 flex-1 basis-48 break-words">{describe(s, x)}</span>
                <div className="flex">
                  <Button isIconOnly variant="ghost" className="size-10" isDisabled={i === 0} aria-label="Hacerlo antes" onPress={() => steps((l) => { l.splice(i - 1, 0, ...l.splice(i, 1)); return l; })}><ArrowUp size={17} aria-hidden /></Button>
                  <Button isIconOnly variant="ghost" className="size-10" isDisabled={i === b.steps.length - 1} aria-label="Hacerlo después" onPress={() => steps((l) => { l.splice(i + 1, 0, ...l.splice(i, 1)); return l; })}><ArrowDown size={17} aria-hidden /></Button>
                  <Button isIconOnly variant="ghost" className="size-10" aria-label="Quitarlo" onPress={() => steps((l) => l.filter((_, k) => k !== i))}><Trash2 size={17} aria-hidden /></Button>
                </div>
              </li>
            ))}
          </ol>
        ) : null}
        {b.steps.length < 8 ? <Adder s={s} onAdd={(x) => steps((l) => [...l, x])} /> : null}
        <Toggle label="Con color" on={Boolean(b.color)} onChange={(on) => setB({ ...b, color: on ? "#1f6feb" : "" })} />
        {b.color ? <Colour value={b.color} onChange={(color) => setB({ ...b, color })} /> : null}
        <Field label="Tecla" value={b.key} onChange={(k) => setB({ ...b, key: k })} placeholder="G" help={wrong || "Opcional. Funciona con Nodo Estudio al frente, también desde un teclado de botones."} testId="pad-key" />
      </div>
    </Dialog>
  );
}
