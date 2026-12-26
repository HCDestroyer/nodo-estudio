import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { Button } from "@heroui/react";
import { FilmIcon } from "lucide-react";
import { act, type State } from "../api";
import { Toggle } from "../Fields";
import { Range } from "../graphics/Pieces";
import { say } from "../words";
import { AutoBar } from "./AutoBar";
import { bring, ChannelPart } from "./Channel";
import { Rows, TakePicker } from "./Rows";
import type { Auto } from "./types";

/** What is changed is kept by itself a moment later. */
function useAuto(first: Auto) {
  const [a, setA] = useState(first);
  const now = useRef(a);
  const timer = useRef(0);
  const send = useCallback(() => {
    clearTimeout(timer.current);
    timer.current = 0;
    if (now.current.channel.lists.every((l) => l.name.trim())) act("setAuto", { auto: now.current }).catch(say);
  }, []);
  const change = useCallback((f: (a: Auto) => Auto) => {
    now.current = f(now.current);
    setA(now.current);
    clearTimeout(timer.current);
    timer.current = window.setTimeout(send, 300);
  }, [send]);
  useEffect(() => () => { if (timer.current) send(); }, [send]);
  return [a, change] as const;
}

const Part = ({ title, help, children }: { title: string; help: string; children: ReactNode }) => (
  <section className="flex flex-col gap-5 rounded-2xl bg-[var(--surface)] p-5">
    <div><h3 className="text-lg font-semibold">{title}</h3><p className="pt-1 text-sm text-[var(--muted)]">{help}</p></div>
    {children}
  </section>
);

export function AutoView({ s }: { s: State }) {
  const [a, change] = useAuto(s.auto);
  const cameras = (x: Partial<Auto["cameras"]>) => change((o) => ({ ...o, cameras: { ...o.cameras, ...x } }));
  const ads = (x: Partial<Auto["ads"]>) => change((o) => ({ ...o, ads: { ...o.ads, ...x } }));
  return (
    <main className="min-h-0 flex-1 overflow-y-auto p-5">
      <div className="mx-auto flex max-w-5xl flex-col gap-5">
        <h2 className="text-xl font-semibold">Automático</h2>
        <AutoBar s={s} />
        <Part title="Cambio de cámaras" help="Pasa de una toma a otra con el tiempo de cada una. Se salta las que no tengan imagen. Si cambias a mano, se detiene hasta que le digas que siga.">
          {a.cameras.steps.length ? <Rows items={a.cameras.steps} takes={s.takes} most={600} onChange={(steps) => cameras({ steps })} /> : null}
          <TakePicker takes={s.takes.filter((t) => t.kind !== "wait")} label={a.cameras.steps.length ? "Agrega otra" : "Toca las tomas en el orden en que van a salir"} onPick={(take) => change((o) => ({ ...o, cameras: { ...o.cameras, steps: [...o.cameras.steps, { take, seconds: 8 }] } }))} />
          {a.cameras.steps.length ? <div><Toggle label="En orden al azar" on={a.cameras.random} onChange={(random) => cameras({ random })} /><Toggle label="Cortar en vez de fundir" on={a.cameras.cut} onChange={(cut) => cameras({ cut })} /></div> : null}
        </Part>
        <Part title="Canal" help="Pasa listas de videos, imágenes y tomas todo el día, cada una a su hora. Los archivos se usan desde su carpeta: no los muevas ni los borres.">
          <ChannelPart s={s} a={a} change={change} />
        </Part>
        <Part title="Publicidad" help="Con el botón «Publicidad» interrumpe lo que esté al aire y al terminar vuelve a donde iba. En el canal también puede salir sola.">
          {a.ads.items.length ? <Rows items={a.ads.items} takes={[]} most={120} onChange={(items) => ads({ items })} /> : null}
          <div><Button variant="secondary" onPress={() => void bring().then((e) => change((o) => ({ ...o, ads: { ...o.ads, items: [...o.ads.items, ...e] } })))} data-testid="ads-files"><FilmIcon size={18} aria-hidden />Agregar anuncios</Button></div>
          {a.ads.items.length ? (
            <div className="grid gap-5 sm:grid-cols-2">
              <Range label="Anuncios en cada pausa" value={a.ads.count} min={1} max={20} unit={String} onChange={(count) => ads({ count })} />
              <Range label="En el canal, sola" value={a.ads.everyMin} min={0} max={120} unit={(v) => (v ? `Cada ${v} min` : "No, solo con el botón")} onChange={(everyMin) => ads({ everyMin })} />
            </div>
          ) : null}
        </Part>
      </div>
    </main>
  );
}
