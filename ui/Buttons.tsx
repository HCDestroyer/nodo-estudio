import { useEffect, useRef, useState } from "react";
import { Button } from "@heroui/react";
import { ArrowDown, ArrowUp, Grid2x2Plus, Link2, Pencil, Plus, Trash2 } from "lucide-react";
import { act, type State } from "./api";
import { describe, type Pad } from "./buttons-words";
import { ButtonEditor } from "./ButtonEditor";
import { Dialog } from "./Dialog";
import { Field } from "./Fields";
import { inkOver } from "./graphics/Graphic";
import { say, tell } from "./words";

const press = (id: string) => void act("press", { id }).catch(say);

/** The panel of buttons: each one does what it was told, in one press. Also in the phone. */
export function Buttons({ s, phone, wide = 108 }: { s: State; phone?: boolean; wide?: number }) {
  const [editing, setEditing] = useState(false);
  const now = useRef(s.buttons);
  now.current = s.buttons;
  useEffect(() => {
    if (phone) return;
    const key = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.altKey || e.metaKey || e.repeat || (e.target as HTMLElement).closest("input, textarea, [role=dialog], [role=listbox]")) return;
      const b = now.current.find((x) => x.key && x.key === e.key.toUpperCase());
      if (b) { e.preventDefault(); press(b.id); }
    };
    addEventListener("keydown", key);
    return () => removeEventListener("keydown", key);
  }, [phone]);
  if (!s.buttons.length && phone) return null;
  return (
    <section aria-label="Botones" className="flex flex-col gap-3" data-testid="buttons">
      {s.buttons.length ? (
        <>
          <div className="flex flex-wrap items-center gap-2">
            {phone ? <h2 className="min-w-0 flex-1 text-base font-semibold">Botones</h2> : <p className="min-w-0 flex-1 text-sm text-[var(--muted)]">Un toque, o su tecla, y hace todo lo que tenga preparado.</p>}
            {phone ? null : <Button variant="ghost" className="min-h-10" onPress={() => setEditing(true)} data-testid="buttons-edit"><Pencil size={16} aria-hidden />Cambiar</Button>}
          </div>
          <div className="grid gap-3" style={{ gridTemplateColumns: `repeat(auto-fill, minmax(min(100%, ${wide}px), 1fr))` }}>
            {s.buttons.map((b) => {
              const lit = s.lit.includes(b.id);
              const back = b.color || "#2a2f37";
              return (
                <Button key={b.id} variant="ghost" aria-pressed={lit} className="big-button relative flex h-auto min-h-20 w-full flex-col items-center justify-center whitespace-normal break-words rounded-xl px-2 py-2 text-center text-[15px] font-semibold leading-tight" style={{ background: back, color: inkOver(back), boxShadow: lit ? "0 0 0 2px var(--background), 0 0 0 5px var(--foreground)" : undefined }} onPress={() => press(b.id)} data-testid="pad" data-name={b.name}>
                  <span className="line-clamp-2 max-w-full" title={b.name}>{b.name}</span>
                  {b.key && !phone ? <kbd className="font-sans text-xs font-medium opacity-75">{b.key}</kbd> : null}
                </Button>
              );
            })}
          </div>
        </>
      ) : (
        <div className="flex flex-col items-start gap-3 rounded-xl bg-[var(--surface)] p-4">
          <p className="text-sm text-[var(--muted)]">Un botón hace varias cosas de un toque: cambiar de escena, mostrar un gráfico o pasar la repetición. También se usan desde el teléfono.</p>
          <Button variant="secondary" onPress={() => setEditing(true)} data-testid="buttons-edit"><Grid2x2Plus size={16} aria-hidden />Crear botones</Button>
        </div>
      )}
      {editing ? <Panel s={s} onClose={() => setEditing(false)} /> : null}
    </section>
  );
}

function Panel({ s, onClose }: { s: State; onClose: () => void }) {
  const [one, setOne] = useState<Pad | null>(null);
  const [link, setLink] = useState("");
  const [busy, setBusy] = useState(false);
  const pads = s.buttons;
  const keep = (buttons: Pad[], reel = s.reel) => act("setButtons", { buttons, url: reel });
  const move = (at: number, by: number) => {
    const next = [...pads];
    const [b] = next.splice(at, 1);
    if (b) next.splice(at + by, 0, b);
    keep(next).catch(say);
  };
  const bring = async () => {
    setBusy(true);
    try {
      const r = await act<{ buttons: Pad[]; reel: string }>("reelButtons", { url: link });
      const had = new Set(pads.flatMap((b) => b.steps.map((x) => x.url)));
      const fresh = r.buttons.filter((b) => !had.has(b.steps[0]?.url));
      await keep([...pads, ...fresh], r.reel);
      setLink("");
      tell(fresh.length ? `Botones agregados: ${fresh.length}` : "Ya los tenías todos");
    } catch (e) {
      say(e);
    } finally {
      setBusy(false);
    }
  };
  if (one) {
    return <ButtonEditor s={s} first={one} onClose={() => setOne(null)} onSave={(b) => keep(b.id ? pads.map((x) => (x.id === b.id ? b : x)) : [...pads, b]).then(() => setOne(null), say)} />;
  }
  return (
    <Dialog open size="lg" onClose={onClose} title="Botones" footer={<Button onPress={onClose} data-testid="buttons-done">Listo</Button>}>
      <div className="flex flex-col gap-6">
        {pads.length ? (
          <ul className="divide-y divide-[var(--separator)]">
            {pads.map((b, i) => (
              <li key={b.id} className="flex flex-wrap items-center gap-x-3 gap-y-1 py-2.5" data-testid="pad-row" data-name={b.name}>
                <span className="size-5 shrink-0 rounded-md" style={{ background: b.color || "#2a2f37" }} aria-hidden />
                <span className="min-w-0 flex-1 basis-48 break-words">{b.name}{b.key ? <kbd className="ml-2 rounded-[5px] bg-[var(--surface-tertiary)] px-1.5 py-0.5 font-sans text-xs font-semibold">{b.key}</kbd> : null}<span className="block text-sm text-[var(--muted)]">{b.steps.map((x) => describe(s, x)).join(". ")}</span></span>
                <div className="flex">
                  <Button isIconOnly variant="ghost" className="size-10" isDisabled={i === 0} aria-label={`Subir ${b.name}`} onPress={() => move(i, -1)}><ArrowUp size={17} aria-hidden /></Button>
                  <Button isIconOnly variant="ghost" className="size-10" isDisabled={i === pads.length - 1} aria-label={`Bajar ${b.name}`} onPress={() => move(i, 1)}><ArrowDown size={17} aria-hidden /></Button>
                  <Button isIconOnly variant="ghost" className="size-10" aria-label={`Cambiar ${b.name}`} onPress={() => setOne(b)} data-testid="pad-edit"><Pencil size={17} aria-hidden /></Button>
                  <Button isIconOnly variant="ghost" className="size-10" aria-label={`Quitar ${b.name}`} onPress={() => keep(pads.filter((x) => x.id !== b.id)).catch(say)}><Trash2 size={17} aria-hidden /></Button>
                </div>
              </li>
            ))}
          </ul>
        ) : <p className="text-sm text-[var(--muted)]">Un toque hace varias cosas: cambiar de escena, mostrar un gráfico, pasar la repetición.</p>}
        <div><Button variant="secondary" isDisabled={pads.length >= 60} onPress={() => setOne({ id: "", name: "", color: "", key: "", steps: [] })} data-testid="pad-new"><Plus size={16} aria-hidden />Nuevo botón</Button></div>
        <section className="flex flex-col gap-3">
          <h3 className="font-semibold">Traer los de ReelStore</h3>
          <Field label="Enlace de control" value={link} onChange={setLink} placeholder="https://reelstore.example/c/…" help="Cópialo en ReelStore, en el overlay. Se crea un botón por cada escena y cada capa, y se encienden cuando están en pantalla." testId="reel-link" />
          <div><Button variant="secondary" isDisabled={busy || !link.trim()} onPress={() => void bring()} data-testid="reel-bring"><Link2 size={16} aria-hidden />Traer botones</Button></div>
          {s.reel ? <p className="text-sm text-[var(--muted)]">Conectado. Para que tu programa se encoja con la publicidad en L, agrega en Gráficos una página web con el enlace de salida de ese mismo overlay.</p> : null}
        </section>
      </div>
    </Dialog>
  );
}
