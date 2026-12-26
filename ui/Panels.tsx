import { useState } from "react";
import { Button } from "@heroui/react";
import { Copy, FilePlus2, Trash2 } from "lucide-react";
import { act, type Panel, type State } from "./api";
import { Ask, Dialog } from "./Dialog";
import { Field } from "./Fields";
import { Choice } from "./graphics/Editor";
import { MODES } from "./modes";
import { say } from "./words";

const day = new Intl.DateTimeFormat("es", { day: "numeric", month: "long", hour: "2-digit", minute: "2-digit", hour12: false });

/** The studios that are kept: each one with its takes, its sound, its graphics and what it does by itself. */
export function Panels({ s, open, onClose }: { s: State; open: boolean; onClose: () => void }) {
  const [name, setName] = useState("");
  const [mine, setMine] = useState<string | null>(null);
  const [mode, setMode] = useState("");
  const chosen = MODES.find((m) => m.id === mode);
  const [busy, setBusy] = useState(false);
  const [removing, setRemoving] = useState<Panel | null>(null);
  const busyNow = Boolean(s.air || s.recording);
  const run = (what: string, more: Record<string, unknown>) => {
    setBusy(true);
    act(what, more).then(() => { setName(""); setMine(null); onClose(); }, say).finally(() => setBusy(false));
  };
  const rename = () => { if (mine?.trim() && mine.trim() !== s.name) act("over", { name: mine.trim() }).catch(say); setMine(null); };
  const takes = (n: number) => (n === 1 ? "1 escena" : `${n} escenas`);
  return (
    <>
      <Dialog open={open && !removing} onClose={onClose} title="Paneles" footer={<Button variant="secondary" onPress={onClose}>Volver</Button>}>
        <div className="flex flex-col gap-6">
          <Field label="Nombre de este panel" value={mine ?? s.name} onChange={setMine} onDone={rename} help="Se guarda solo, con todo lo que cambias." testId="panel-name" />
          {s.panels.length > 1 ? (
            <section className="flex flex-col gap-2">
              <h3 className="font-semibold">Guardados</h3>
              {busyNow ? <p className="text-sm text-[var(--muted)]">Para abrir otro, termina antes la transmisión y la grabación.</p> : null}
              <ul className="divide-y divide-[var(--separator)]">
                {s.panels.filter((p) => !p.open).map((p) => (
                  <li key={p.id} className="flex flex-wrap items-center gap-x-3 gap-y-2 py-3" data-testid="panel" data-name={p.name}>
                    <span className="min-w-0 flex-1 basis-40 break-words">{p.name}<span className="block text-sm text-[var(--muted)]">{takes(p.takes)}. {day.format(p.used * 1000)}</span></span>
                    <Button variant="ghost" isIconOnly className="size-11" isDisabled={busy} aria-label={`Borrar ${p.name}`} onPress={() => setRemoving(p)}><Trash2 size={18} aria-hidden /></Button>
                    <Button variant="secondary" isDisabled={busy || busyNow} onPress={() => run("openPanel", { id: p.id })} aria-label={`Abrir ${p.name}`}>Abrir</Button>
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
          <section className="flex flex-col gap-3">
            <h3 className="font-semibold">Crear otro</h3>
            <Field label="Nombre" value={name} onChange={setName} placeholder={chosen?.name ?? "Noticiero de la noche"} testId="panel-new-name" />
            <Choice label="Para qué" value={mode} options={[{ id: "", name: "Vacío" }, ...MODES]} onChange={setMode} />
            {chosen ? <p className="text-sm">{chosen.about}. <span className="text-[var(--muted)]">{chosen.then}</span></p> : null}
            <div className="flex flex-wrap gap-3">
              <Button variant="secondary" isDisabled={busy || busyNow || !(name.trim() || chosen)} onPress={() => run("newPanel", { text: name.trim() || chosen?.name, setup: chosen?.make() })} data-testid="panel-new"><FilePlus2 size={18} aria-hidden />Crear</Button>
              <Button variant="secondary" isDisabled={busy || !name.trim()} onPress={() => run("newPanel", { text: name, on: true })} data-testid="panel-copy"><Copy size={18} aria-hidden />Copiar este</Button>
            </div>
            <p className="text-sm text-[var(--muted)]">El que tienes abierto queda guardado. A dónde sale la transmisión es igual en todos.</p>
          </section>
        </div>
      </Dialog>
      <Ask open={Boolean(removing)} onClose={() => setRemoving(null)} title={`¿Borrar «${removing?.name ?? ""}»?`} yes="Borrar" danger onYes={() => act("removePanel", { id: removing?.id }).catch(say)}>
        <p>Se borran sus escenas, sus gráficos y su programación. No se puede deshacer. Tus videos y fotos originales no se tocan.</p>
      </Ask>
    </>
  );
}
