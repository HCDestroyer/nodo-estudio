import { useState } from "react";
import { Button } from "@heroui/react";
import { FilmIcon, Plus, Trash2 } from "lucide-react";
import { pick, type State } from "../api";
import { Ask } from "../Dialog";
import { Field, Toggle } from "../Fields";
import { say } from "../words";
import { Rows, TakePicker } from "./Rows";
import { DAYS, hour, type Auto, type Block, type Entry, type List } from "./types";

type Change = (f: (a: Auto) => Auto) => void;

/** Files of this computer as entries. */
export async function bring(): Promise<Entry[]> {
  const files = await pick("list").catch((e: unknown) => { say(e); return [] as string[]; });
  return files.map((file) => ({ file, name: file.split(/[\\/]/).at(-1)?.replace(/\.\w+$/, "") ?? "", seconds: 8 }));
}

/** An hour that is taken when it can be read. */
function Hour({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const [text, setText] = useState(value);
  const done = () => { const h = hour(text); setText(h ?? value); if (h && h !== value) onChange(h); };
  return <div className="w-24"><Field label="Hora" value={text} onChange={setText} onDone={done} placeholder="20:00" testId="block-hour" /></div>;
}

function BlockRow({ b, lists, onChange, onRemove }: { b: Block; lists: List[]; onChange: (b: Block) => void; onRemove: () => void }) {
  return (
    <li className="flex flex-wrap items-end gap-x-5 gap-y-3 py-4" data-testid="block">
      <Hour key={b.at} value={b.at} onChange={(at) => onChange({ ...b, at })} />
      <div className="flex min-w-0 flex-col gap-1.5">
        <span className="text-sm font-medium">Días</span>
        <div role="group" aria-label="Días" className="flex flex-wrap gap-1">
          {DAYS.map((d) => { const on = b.days.includes(d.id); return <Button key={d.id} isIconOnly variant={on ? "primary" : "secondary"} className="size-10" aria-pressed={on} aria-label={d.name} isDisabled={on && b.days.length === 1} onPress={() => onChange({ ...b, days: on ? b.days.filter((x) => x !== d.id) : [...b.days, d.id] })}>{d.short}</Button>; })}
        </div>
      </div>
      <div className="flex min-w-0 flex-1 basis-56 flex-col gap-1.5">
        <span className="text-sm font-medium">Pasa</span>
        <div role="group" aria-label="Lista" className="flex flex-wrap gap-2">
          {[...lists, { id: "", name: "Nada, pantalla de espera" }].map((l) => <Button key={l.id} size="sm" variant="secondary" aria-pressed={l.id === b.list} className={`big-button min-h-10 ${l.id === b.list ? "ring-2 ring-[var(--accent)]" : ""}`} onPress={() => onChange({ ...b, list: l.id })}>{l.name}</Button>)}
        </div>
      </div>
      <Button isIconOnly variant="ghost" className="size-11" aria-label={`Quitar el horario de las ${b.at}`} onPress={onRemove}><Trash2 size={18} aria-hidden /></Button>
    </li>
  );
}

const newID = () => Array.from(crypto.getRandomValues(new Uint8Array(8)), (b) => "abcdefghijkmnpqrstuvwxyz23456789"[b % 32]).join("");

export function ChannelPart({ s, a, change }: { s: State; a: Auto; change: Change }) {
  const [at, setAt] = useState(a.channel.list);
  const [removing, setRemoving] = useState(false);
  const c = a.channel;
  const list = c.lists.find((l) => l.id === at) ?? c.lists[0];
  const channel = (x: Partial<Auto["channel"]>) => change((o) => ({ ...o, channel: { ...o.channel, ...x } }));
  const put = (x: Partial<List>) => change((o) => ({ ...o, channel: { ...o.channel, lists: o.channel.lists.map((l) => (l.id === list?.id ? { ...l, ...x } : l)) } }));
  const more = (e: Entry[]) => change((o) => ({ ...o, channel: { ...o.channel, lists: o.channel.lists.map((l) => (l.id === list?.id ? { ...l, items: [...l.items, ...e] } : l)) } }));
  const add = () => {
    const l = { id: newID(), name: `Lista ${c.lists.length + 1}`, random: false, items: [] };
    channel({ lists: [...c.lists, l], list: c.list || l.id });
    setAt(l.id);
  };
  const last = c.blocks.at(-1);
  return (
    <>
      <div className="flex flex-col gap-4">
        <div className="flex flex-wrap items-center gap-2" role="group" aria-label="Listas">
          {c.lists.map((l) => <Button key={l.id} variant="secondary" aria-pressed={l.id === list?.id} className={`big-button min-h-11 ${l.id === list?.id ? "ring-2 ring-[var(--accent)]" : ""}`} onPress={() => setAt(l.id)} data-testid="list">{l.name || "Sin nombre"}</Button>)}
          <Button variant="ghost" onPress={add} data-testid="new-list"><Plus size={17} aria-hidden />Nueva lista</Button>
        </div>
        {list ? (
          <div className="flex flex-col gap-4" key={list.id}>
            <div className="flex flex-wrap items-end gap-3">
              <div className="min-w-0 flex-1 basis-56"><Field label="Nombre de la lista" value={list.name} onChange={(name) => put({ name })} testId="list-name" /></div>
              <Button variant="ghost" onPress={() => setRemoving(true)}><Trash2 size={18} aria-hidden />Borrar lista</Button>
            </div>
            {list.items.length ? <Rows items={list.items} takes={s.takes} open onChange={(items) => put({ items })} /> : <p className="text-sm text-[var(--muted)]">Está vacía. Agrega videos, imágenes o escenas: pasan en orden y vuelven a empezar.</p>}
            <div className="flex flex-wrap items-center gap-3"><Button variant="secondary" onPress={() => void bring().then(more)} data-testid="list-files"><FilmIcon size={18} aria-hidden />Agregar videos e imágenes</Button></div>
            <TakePicker takes={s.takes} label="O agrega una escena, para salir en vivo" onPick={(take) => more([{ take, seconds: 600 }])} />
            <Toggle label="En orden al azar" on={list.random} onChange={(random) => put({ random })} />
          </div>
        ) : <p className="text-sm text-[var(--muted)]">Una lista son los videos, imágenes y escenas que pasan uno tras otro. Crea la primera.</p>}
      </div>
      {c.lists.length ? (
        <div className="flex flex-col gap-3 border-t border-[var(--separator)] pt-5">
          <h4 className="font-semibold">Horarios</h4>
          <p className="text-sm text-[var(--muted)]">{c.blocks.length ? "Cada lista empieza a su hora y sigue hasta el próximo horario. La hora es la de esta computadora." : `Sin horarios, pasa todo el día «${c.lists.find((l) => l.id === c.list)?.name ?? ""}».`}</p>
          {c.blocks.length ? <ul className="flex flex-col divide-y divide-[var(--separator)]">{c.blocks.map((b, i) => <BlockRow key={i} b={b} lists={c.lists} onChange={(x) => channel({ blocks: c.blocks.map((y, k) => (k === i ? x : y)).sort((p, q) => p.at.localeCompare(q.at)) })} onRemove={() => channel({ blocks: c.blocks.filter((_, k) => k !== i) })} />)}</ul> : c.lists.length > 1 ? (
            <div role="group" aria-label="Lista de todo el día" className="flex flex-wrap gap-2">{c.lists.map((l) => <Button key={l.id} size="sm" variant="secondary" aria-pressed={l.id === c.list} className={`big-button min-h-10 ${l.id === c.list ? "ring-2 ring-[var(--accent)]" : ""}`} onPress={() => channel({ list: l.id })}>{l.name}</Button>)}</div>
          ) : null}
          <div><Button variant="secondary" onPress={() => channel({ blocks: [...c.blocks, { days: last?.days ?? [0, 1, 2, 3, 4, 5, 6], at: last ? hour(String((Number(last.at.slice(0, 2)) + 1) % 24)) ?? "08:00" : "08:00", list: list?.id ?? "" }].sort((p, q) => p.at.localeCompare(q.at)) })} data-testid="new-block"><Plus size={17} aria-hidden />Agregar horario</Button></div>
          {c.blocks.length ? <Toggle label="Empezar a la hora en punto" help={c.exact ? "Corta lo que esté pasando." : "Espera a que termine lo que está pasando."} on={c.exact} onChange={(exact) => channel({ exact })} /> : null}
          <Toggle label="Fundir entre uno y otro" on={c.fade} onChange={(fade) => channel({ fade })} />
        </div>
      ) : null}
      <Ask open={removing} onClose={() => setRemoving(false)} title={`¿Borrar «${list?.name ?? ""}»?`} yes="Borrar" danger onYes={() => channel({ lists: c.lists.filter((l) => l.id !== list?.id), blocks: c.blocks.filter((b) => b.list !== list?.id), list: c.list === list?.id ? c.lists.find((l) => l.id !== list?.id)?.id ?? "" : c.list })}>
        <p>También se quitan sus horarios. Tus archivos no se tocan.</p>
      </Ask>
    </>
  );
}
