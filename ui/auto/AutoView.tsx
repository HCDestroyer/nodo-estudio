import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { Button } from "@heroui/react";
import { FilmIcon } from "lucide-react";
import { act, type State } from "../api";
import { Toggle } from "../Fields";
import { Choice } from "../graphics/Editor";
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

const WAYS = [{ id: "time", name: "Con el tiempo de cada una" }, { id: "beat", name: "Con la música" }, { id: "voice", name: "Según quién habla" }];

/** Which camera shows who speaks in each microphone. */
function Voices({ s, c, onChange }: { s: State; c: Auto["cameras"]; onChange: (c: Partial<Auto["cameras"]>) => void }) {
  const takes = s.takes.filter((t) => t.kind !== "wait").map((t) => ({ id: t.id, name: t.name }));
  const mics = s.mics.filter((m) => !m.system);
  if (!mics.length || !takes.length) return <p className="text-sm">Agrega una cámara por persona, y en «Sonido» un micrófono para cada una.</p>;
  const none = { id: "none", name: "Ninguna" };
  const put = (mic: string, take: string) => onChange({ voices: [...c.voices.filter((v) => v.mic !== mic), ...(take === "none" ? [] : [{ mic, take }])] });
  return (
    <div className="flex flex-col gap-4" data-testid="voices">
      {mics.map((m) => <Choice key={m.id} label={`Cuando habla ${m.name}`} value={c.voices.find((v) => v.mic === m.id)?.take ?? "none"} options={[...takes, none]} onChange={(t) => put(m.id, t)} />)}
      <Choice label="Cuando hablan todos, o nadie" value={c.wide || "none"} options={[...takes, { id: "none", name: "La que esté" }]} onChange={(t) => onChange({ wide: t === "none" ? "" : t })} />
    </div>
  );
}

export function AutoView({ s }: { s: State }) {
  const [a, change] = useAuto(s.auto);
  const cameras = (x: Partial<Auto["cameras"]>) => change((o) => ({ ...o, cameras: { ...o.cameras, ...x } }));
  const ads = (x: Partial<Auto["ads"]>) => change((o) => ({ ...o, ads: { ...o.ads, ...x } }));
  return (
    <main className="min-h-0 flex-1 overflow-y-auto p-5">
      <div className="mx-auto flex max-w-5xl flex-col gap-5">
        <h2 className="text-xl font-semibold">Automático</h2>
        <AutoBar s={s} />
        <Part title="Cambio de cámaras" help="Pasa de una escena a otra: con el tiempo de cada una, con la música o según quién habla. Se salta las que no tengan imagen. Si cambias a mano, se detiene hasta que le digas que siga.">
          <Choice label="Cuándo cambia" value={a.cameras.way || "time"} options={WAYS} onChange={(w) => cameras({ way: w === "time" ? "" : (w as Auto["cameras"]["way"]) })} />
          {a.cameras.way ? <Range label="Cada cámara se queda al menos" value={a.cameras.leastSec} min={1} max={30} unit={(v) => `${v} s`} onChange={(leastSec) => cameras({ leastSec })} /> : null}
          {a.cameras.way === "voice" ? <Voices s={s} c={a.cameras} onChange={cameras} /> : <>
          {a.cameras.steps.length ? <Rows items={a.cameras.steps} takes={s.takes} most={600} onChange={(steps) => cameras({ steps })} /> : null}
          <TakePicker takes={s.takes.filter((t) => t.kind !== "wait")} label={a.cameras.steps.length ? "Agrega otra" : "Toca las escenas en el orden en que van a salir"} onPick={(take) => change((o) => ({ ...o, cameras: { ...o.cameras, steps: [...o.cameras.steps, { take, seconds: 8 }] } }))} />
          {a.cameras.steps.length ? <div><Toggle label="En orden al azar" on={a.cameras.random} onChange={(random) => cameras({ random })} /><Toggle label="Cortar en vez de fundir" on={a.cameras.cut} onChange={(cut) => cameras({ cut })} /></div> : null}
          </>}
        </Part>
        <Part title="Canal" help="Pasa listas de videos, imágenes y escenas todo el día, cada una a su hora. Los archivos se usan desde su carpeta: no los muevas ni los borres.">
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
