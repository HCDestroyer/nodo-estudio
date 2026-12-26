import { useCallback, useEffect, useState, type ReactNode } from "react";
import { Button, Spinner } from "@heroui/react";
import { AppWindow, Camera, Globe, Image, LayoutGrid, Monitor, RadioTower, RefreshCw, Smartphone, Sparkles } from "lucide-react";
import { act, devices, pick as choose, type Devices, type State, type Take } from "./api";
import { Field, Toggle } from "./Fields";
import { PhoneGuide } from "./PhoneGuide";
import { firstSaver, SaverForm, saverReady, tidySaver } from "./SaverForm";
import { StreamForm } from "./Stream";
import { say } from "./words";

const KINDS = [
  { id: "camera", name: "Cámara o capturadora", icon: Camera },
  { id: "phone", name: "Teléfono", icon: Smartphone },
  { id: "stream", name: "Señal por red", icon: RadioTower },
  { id: "screen", name: "Pantalla o programa", icon: Monitor },
  { id: "file", name: "Imagen o video", icon: Image },
  { id: "saver", name: "Salvapantallas", icon: Sparkles },
  { id: "web", name: "Página web", icon: Globe },
  { id: "mix", name: "Varias en una", icon: LayoutGrid },
] as const;
type Way = (typeof KINDS)[number]["id"];

export const LAYOUTS = [
  { id: "side", name: "Lado a lado", parts: 2, boxes: ["left-0 top-0 h-full w-1/2", "right-0 top-0 h-full w-1/2"] },
  { id: "corner", name: "Una en la esquina", parts: 2, boxes: ["inset-0", "bottom-[5%] right-[3%] h-[27%] w-[27%]"] },
  { id: "three", name: "Una grande y dos", parts: 3, boxes: ["left-0 top-0 h-full w-[66%]", "right-0 top-0 h-1/2 w-[34%]", "bottom-0 right-0 h-1/2 w-[34%]"] },
  { id: "four", name: "Cuatro", parts: 4, boxes: ["left-0 top-0 h-1/2 w-1/2", "right-0 top-0 h-1/2 w-1/2", "bottom-0 left-0 h-1/2 w-1/2", "bottom-0 right-0 h-1/2 w-1/2"] },
];

export function AddTake({ s, onDone }: { s: State; onDone: () => void }) {
  const [way, setWay] = useState<Way>("camera");
  const [found, setFound] = useState<Devices | null>(null);
  const [busy, setBusy] = useState(false);
  const [phone, setPhone] = useState("");
  const look = useCallback(() => {
    setFound(null);
    devices().then(setFound).catch(say);
  }, []);
  useEffect(look, [look]);
  const add = async (take: Partial<Take>, stay = false) => {
    setBusy(true);
    try {
      const t = await act<Take>("addTake", { take: { volume: 100, sound: false, ...take } });
      if (stay) setPhone(t.id);
      else onDone();
    } catch (e) {
      say(e);
    }
    setBusy(false);
  };
  const used = (id: string) => s.takes.some((t) => t.device === id);
  const row = (key: string, name: string, take: Partial<Take>, note?: string) => (
    <li key={key} className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3">
      <span className="min-w-0 flex-1 basis-56 break-words">{name}{note ? <span className="block text-sm text-[var(--muted)]">{note}</span> : null}</span>
      <Button variant="secondary" isDisabled={busy} onPress={() => add(take)} aria-label={`Agregar ${name}`}>Agregar</Button>
    </li>
  );
  const pick = async (kind: "image" | "video") => {
    const [path] = await choose(kind).catch((e: unknown) => { say(e); return [] as string[]; });
    if (path) await add({ kind, file: path, name: path.split(/[\\/]/).at(-1)?.replace(/\.\w+$/, "") ?? "Archivo", loop: kind === "video", sound: kind === "video" });
  };
  const body: Record<Way, () => ReactNode> = {
    camera: () => (
      <Block title="Conectadas a esta computadora" help="Un mezclador ATEM o una capturadora por USB aparece aquí como una cámara. Si está abierta en otro programa, ciérralo primero." again={look}>
        {found ? found.cameras.length ? <ul className="divide-y divide-[var(--separator)]">{found.cameras.map((d) => row(d.id, d.name, { kind: "camera", device: d.id, name: d.name }, used(d.id) ? "Ya está en tus escenas" : undefined))}</ul> : <p>No hay ninguna. Conéctala y busca otra vez.</p> : <Looking />}
      </Block>
    ),
    phone: () => phone ? (
      <Block title="Usa un teléfono como cámara"><PhoneGuide s={s} id={phone} /><div><Button onPress={onDone}>{s.has[phone] ? "Listo" : "Seguir en las escenas"}</Button></div></Block>
    ) : (
      <Block title="Usa un teléfono como cámara" help="Llega por la red Wi-Fi, con su sonido. Puedes agregar varios.">
        <div><Button isDisabled={busy} onPress={() => add({ kind: "phone", name: "Teléfono" }, true)} data-testid="add-phone">Mostrar el código</Button></div>
      </Block>
    ),
    screen: () => (
      <>
        <Block title="Pantallas" again={look}>{found ? <ul className="divide-y divide-[var(--separator)]">{found.screens.map((d, i) => row(d.id, found.screens.length > 1 ? `Pantalla ${i + 1}` : "Esta pantalla", { kind: "screen", device: d.id, name: found.screens.length > 1 ? `Pantalla ${i + 1}` : "Pantalla" }, d.name))}</ul> : <Looking />}</Block>
        <Block title="Programas abiertos" help="Solo sale esa ventana, aunque la tape otra, pero no la minimices. Su sonido se enciende en los ajustes de la escena.">{found ? found.windows.length ? <ul className="divide-y divide-[var(--separator)]">{found.windows.map((d) => row(d.id, d.name, { kind: "window", device: d.id, name: d.name.replace(/^\[.*?\]:?\s*/, "").slice(0, 40) || "Programa" }))}</ul> : <p>No hay ninguno abierto.</p> : <Looking />}</Block>
      </>
    ),
    file: () => (
      <Block title="Un archivo de esta computadora" help="El video empieza de nuevo al terminar. Puedes cambiarlo en los ajustes de la escena.">
        <div className="flex flex-wrap gap-3">
          <Button variant="secondary" isDisabled={busy} onPress={() => pick("image")}><Image size={18} aria-hidden />Elegir imagen</Button>
          <Button variant="secondary" isDisabled={busy} onPress={() => pick("video")}><AppWindow size={18} aria-hidden />Elegir video</Button>
        </div>
      </Block>
    ),
    stream: () => (
      <Block title="Una señal que llega por la red" help="De otro estudio, un codificador, una cámara de red, un servidor o internet, con su sonido.">
        <StreamForm busy={busy} onAdd={(t) => act("addTake", { take: { volume: 100, ...t } }).then(onDone)} />
      </Block>
    ),
    saver: () => <Savers s={s} busy={busy} onAdd={(t) => add(t)} />,
    web: () => <Web s={s} busy={busy} onAdd={(t) => add(t)} />,
    mix: () => <Mix s={s} busy={busy} onAdd={(t) => add(t)} />,
  };
  return (
    <main className="min-h-0 flex-1 overflow-y-auto p-5">
      <div className="mx-auto flex max-w-5xl flex-col gap-5">
        <div className="flex flex-wrap items-center justify-between gap-3"><h2 className="text-xl font-semibold">Agregar una escena</h2><Button variant="secondary" onPress={onDone}>Volver</Button></div>
        <div className="flex flex-wrap items-start gap-6">
          <nav aria-label="Qué agregar" className="flex min-w-0 flex-[1_1_15rem] flex-col gap-1.5">
            {KINDS.map((k) => <Button key={k.id} variant={way === k.id ? "secondary" : "ghost"} aria-current={way === k.id} className="big-button min-h-12 w-full justify-start gap-3 text-left" onPress={() => setWay(k.id)} data-testid={`way-${k.id}`}><k.icon size={20} aria-hidden className={`shrink-0 ${way === k.id ? "text-[var(--accent)]" : ""}`} />{k.name}</Button>)}
          </nav>
          <div className="flex min-w-0 flex-[3_1_28rem] flex-col gap-6 rounded-2xl bg-[var(--surface)] p-5">{body[way]()}</div>
        </div>
      </div>
    </main>
  );
}

const Looking = () => <div className="flex items-center gap-3"><Spinner size="sm" />Buscando</div>;

function Block({ title, help, again, children }: { title: string; help?: string; again?: () => void; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0 flex-1 basis-64"><h3 className="text-base font-semibold">{title}</h3>{help ? <p className="pt-1 text-sm text-[var(--muted)]">{help}</p> : null}</div>
        {again ? <Button size="sm" variant="ghost" onPress={again}><RefreshCw size={16} aria-hidden />Buscar otra vez</Button> : null}
      </div>
      {children}
    </section>
  );
}

/** A moving background for the pauses. */
function Savers({ s, busy, onAdd }: { s: State; busy: boolean; onAdd: (t: Partial<Take>) => void }) {
  const [v, setV] = useState(firstSaver);
  if (s.noWeb) return <Block title="Un salvapantallas"><p>Falta el componente que lo dibuja. Instala Nodo Estudio otra vez.</p></Block>;
  return (
    <Block title="Una imagen en movimiento para las pausas" help="Se mueve sin parar mientras está al aire. No lleva sonido.">
      <SaverForm v={v} onChange={setV} />
      <div><Button isDisabled={busy || !saverReady(v)} onPress={() => onAdd({ kind: "saver", name: "Salvapantallas", saver: tidySaver(v) })} data-testid="add-saver">Agregar</Button></div>
    </Block>
  );
}

/** A page of the internet or of the network, as a take: a scoreboard, a map, a presentation. */
function Web({ s, busy, onAdd }: { s: State; busy: boolean; onAdd: (t: Partial<Take>) => void }) {
  const [url, setUrl] = useState("");
  const [name, setName] = useState("");
  const [sound, setSound] = useState(false);
  const add = () => onAdd({ kind: "web", url, name: name.trim() || url.replace(/^\w+:\/\//, "").split("/")[0]?.slice(0, 40) || "Página web", sound });
  if (s.noWeb) return <Block title="Una página web"><p>Falta el componente que abre páginas web. Instala Nodo Estudio otra vez.</p></Block>;
  return (
    <Block title="Una página web" help="Se abre dentro del estudio, del tamaño de la imagen. Sirve para un marcador, un mapa, una presentación o la pantalla de publicidad de otro programa.">
      <Field label="Dirección" value={url} onChange={setUrl} placeholder="https://" testId="web-url" />
      <Field label="Nombre" value={name} onChange={setName} placeholder="Marcador" />
      <Toggle label="Usar su sonido" help="Se oye solo mientras la escena está al aire." on={sound} onChange={setSound} testId="web-sound" />
      <div><Button isDisabled={busy || !url.trim()} onPress={add} data-testid="add-web">Agregar</Button></div>
    </Block>
  );
}

/** Puts takes together: first the places, then who goes in each one. */
function Mix({ s, busy, onAdd }: { s: State; busy: boolean; onAdd: (t: Partial<Take>) => void }) {
  const [layout, setLayout] = useState(LAYOUTS[0]!);
  const [parts, setParts] = useState<string[]>([]);
  const usable = s.takes.filter((t) => t.kind !== "mix");
  const chosen = parts.slice(0, layout.parts);
  const name = (id: string) => s.takes.find((t) => t.id === id)?.name ?? "";
  return (
    <Block title="Elige cómo se reparten" help="Después toca las escenas en orden: la primera va en el lugar 1.">
      <div className="grid grid-cols-[repeat(auto-fill,minmax(8.5rem,1fr))] gap-3">
        {LAYOUTS.map((l) => (
          <Button key={l.id} variant="ghost" aria-pressed={l.id === layout.id} className={`big-button flex h-auto w-full flex-col gap-2 rounded-xl p-2 ${l.id === layout.id ? "ring-2 ring-[var(--accent)]" : "ring-1 ring-[var(--border)]"}`} onPress={() => setLayout(l)}>
            <span className="relative block aspect-video w-full overflow-hidden rounded-md bg-black">{l.boxes.map((b, i) => <span key={b} className={`absolute grid place-items-center border border-black bg-[var(--surface-tertiary)] text-xs font-semibold ${b}`}>{i + 1}</span>)}</span>
            <span className="text-sm">{l.name}</span>
          </Button>
        ))}
      </div>
      <ul className="flex flex-wrap gap-2">
        {usable.map((t) => {
          const at = chosen.indexOf(t.id);
          return <li key={t.id}><Button variant="secondary" aria-pressed={at >= 0} className={at >= 0 ? "ring-2 ring-[var(--accent)]" : ""} onPress={() => setParts(at >= 0 ? chosen.filter((p) => p !== t.id) : [...chosen, t.id].slice(-layout.parts))}>{at >= 0 ? <span className="font-bold text-[var(--accent)]">{at + 1}</span> : null}{t.name}</Button></li>;
        })}
      </ul>
      <div className="flex flex-wrap items-center gap-4">
        <Button isDisabled={busy || chosen.length !== layout.parts} onPress={() => onAdd({ kind: "mix", layout: layout.id, parts: chosen, name: chosen.map(name).join(" y ").slice(0, 60) })} data-testid="add-mix">Agregar escena</Button>
        {usable.length < layout.parts ? <p className="text-sm text-[var(--muted)]">Primero agrega {layout.parts} escenas.</p> : chosen.length !== layout.parts ? <p className="text-sm text-[var(--muted)]">Faltan {layout.parts - chosen.length} por elegir.</p> : null}
      </div>
    </Block>
  );
}
