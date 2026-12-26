import { useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { Button } from "@heroui/react";
import { ArrowDown, ArrowUp, BookmarkPlus, Copy, Eye, EyeOff, Image, Lock, LockOpen, MonitorPlay, QrCode, Redo2, Square, Trash2, Type, Undo2, type LucideIcon } from "lucide-react";
import { act, pick, type State } from "../api";
import { Ask } from "../Dialog";
import { Field } from "../Fields";
import { say, tell } from "../words";
import { LAYER_NAMES, layerName, type CanvasLayer, type LayerKind } from "./Canvas";
import { CanvasStage } from "./CanvasStage";
import { LayerFields } from "./CanvasFields";
import { newLayer } from "./designs";
import type { Graphic, Item } from "./Graphic";
import { Range, seconds } from "./Pieces";
import { drag, type Box } from "./shape";
import { MOTIONS } from "./styles";
import { Choice } from "./Editor";

const ICONS: Record<LayerKind, LucideIcon> = { program: MonitorPlay, box: Square, media: Image, text: Type, qr: QrCode };
const NEW: [LayerKind, string][] = [["media", "Imagen o video"], ["text", "Texto"], ["box", "Fondo"], ["qr", "Código QR"], ["program", "Tu programa"]];

const Tool = ({ icon: Icon, label, onPress, off, testId }: { icon: LucideIcon; label: string; onPress: () => void; off?: boolean; testId?: string }) => (
  <Button isIconOnly variant="ghost" className="size-10 shrink-0" isDisabled={off} aria-label={label} onPress={onPress} data-testid={testId}><Icon size={18} aria-hidden /></Button>
);
const Card = ({ title, children }: { title: string; children: ReactNode }) => <section className="flex flex-col gap-3 rounded-2xl bg-[var(--surface)] p-4"><h3 className="text-base font-semibold">{title}</h3>{children}</section>;

/** The design with everything that was done to it, to be undone. */
function useSteps(first: Graphic) {
  const [all, setAll] = useState({ list: [first], at: 0 });
  const [live, setLive] = useState(first); // while something is dragged
  const now = useRef(first);
  now.current = live;
  const put = (g: Graphic) => { now.current = g; setLive(g); };
  return {
    g: live,
    /** Shows a change; it is a step once it is done. */
    draw: (f: (g: Graphic) => Graphic) => put(f(now.current)),
    step: (f: (g: Graphic) => Graphic = (g) => g) => {
      const g = f(now.current);
      put(g);
      setAll((a) => { const list = [...a.list.slice(0, a.at + 1), g].slice(-60); return { list, at: list.length - 1 }; });
    },
    back: all.at > 0 ? () => { const g = all.list[all.at - 1]; if (g) { put(g); setAll({ ...all, at: all.at - 1 }); } } : null,
    again: all.at < all.list.length - 1 ? () => { const g = all.list[all.at + 1]; if (g) { put(g); setAll({ ...all, at: all.at + 1 }); } } : null,
  };
}

/** Puts a design together layer by layer. */
export function CanvasEditor({ s, first, onDone }: { s: State; first: Graphic; onDone: () => void }) {
  const { g, draw, step, back, again } = useSteps(first);
  const layers = g.layers ?? [];
  const [chosen, setChosen] = useState(() => [...layers].reverse().find((l) => l.kind === "media")?.id ?? "");
  const [busy, setBusy] = useState(false);
  const [removing, setRemoving] = useState(false);
  const stage = useRef<HTMLDivElement>(null);
  const one = layers.find((l) => l.id === chosen);
  const edit = (id: string, c: Partial<CanvasLayer>) => (x: Graphic): Graphic => ({ ...x, layers: x.layers?.map((l) => (l.id === id ? { ...l, ...c } : l)) });
  const order = (id: string, by: number) => step((x) => {
    const list = [...(x.layers ?? [])];
    const i = list.findIndex((l) => l.id === id);
    const [l] = list.splice(i, 1);
    if (l) list.splice(Math.max(0, Math.min(list.length, i + by)), 0, l);
    return { ...x, layers: list };
  });
  const add = async (kind: LayerKind) => {
    try {
      let items: Item[] = [];
      if (kind === "media") {
        const paths = await pick("ads");
        if (!paths.length) return;
        items = await act<Item[]>("media", { files: paths });
      }
      const l = newLayer(kind, { items, ...(kind === "program" ? { x: 0, y: 0, w: 78, h: 78 } : kind === "qr" ? { x: 86, y: 74, w: 11, h: 19.6, text: "https://" } : {}) });
      step((x) => ({ ...x, layers: [...(x.layers ?? []), l] }));
      setChosen(l.id);
    } catch (e) {
      say(e);
    }
  };
  const twin = (l: CanvasLayer) => {
    if (l.kind === "program") return;
    const c = { ...l, id: newLayer(l.kind).id, x: Math.min(l.x + 3, 95), y: Math.min(l.y + 3, 95) };
    step((x) => ({ ...x, layers: [...(x.layers ?? []), c] }));
    setChosen(c.id);
  };
  const drop = (id: string) => { step((x) => ({ ...x, layers: x.layers?.filter((l) => l.id !== id) })); setChosen(""); };
  const key = (e: KeyboardEvent) => {
    if ((e.target as HTMLElement).closest("input, textarea")) return;
    const k = e.key.toLowerCase();
    if (e.ctrlKey && (k === "z" || k === "y")) { e.preventDefault(); (k === "y" || e.shiftKey ? again : back)?.(); return; }
    if (!one || !stage.current?.contains(e.target as Node)) return;
    if (e.ctrlKey && k === "d") { e.preventDefault(); twin(one); return; }
    if (one.locked) return;
    if (k === "delete" || k === "backspace") { e.preventDefault(); drop(one.id); return; }
    const by = { arrowleft: [-1, 0], arrowright: [1, 0], arrowup: [0, -1], arrowdown: [0, 1] }[k];
    if (!by) return;
    e.preventDefault();
    const [dx = 0, dy = 0] = by;
    const whole = one.kind === "program";
    if (!e.shiftKey) { step(edit(one.id, drag(one, dx * 0.5, dy * 0.5, null, whole).box)); return; }
    const by16 = (whole && one.fit !== "cover") || one.kind === "qr";
    const d = dx + dy, w = one.w + (by16 ? d : dx), h = one.h + (by16 ? (d * one.h) / one.w : dy);
    if (w >= 2 && h >= 2 && (!whole || (one.x + w <= 100 && one.y + h <= 100))) step(edit(one.id, { w, h }));
  };
  const name = g.name.trim() || layers.find((l) => l.kind === "text" && l.text)?.text || "Diseño";
  const graphic = { ...g, name: name.slice(0, 60) };
  const on = s.graphics.some((x) => x.id === g.id && x.on);
  const save = async (show: boolean) => {
    setBusy(true);
    try {
      const id = g.id || (await act<Graphic>("addGraphic", { graphic })).id;
      if (g.id) await act("changeGraphic", { graphic });
      if (show) await act("showGraphic", { id, on: true });
      onDone();
    } catch (e) {
      say(e);
      setBusy(false);
    }
  };
  const under = layers.findIndex((l) => l.kind === "program" && !l.hidden);
  const empty = layers.filter((l) => l.kind === "media" && !l.items.length && !l.hidden).length;
  return (
    <div className="mx-auto flex max-w-[100rem] flex-col gap-4" onKeyDown={key}>
      <div className="flex flex-wrap items-center gap-2">
        <h2 className="min-w-0 flex-1 basis-52 break-words text-xl font-semibold">{g.name || "Diseño nuevo"}</h2>
        <Tool icon={Undo2} label="Deshacer" off={!back} onPress={() => back?.()} testId="undo" />
        <Tool icon={Redo2} label="Rehacer" off={!again} onPress={() => again?.()} />
        <Button variant="ghost" isDisabled={!layers.length} onPress={() => act("keepDesign", { graphic }).then(() => tell("Quedó en tus diseños: lo puedes usar en cualquier panel."), say)} data-testid="keep-design"><BookmarkPlus size={18} aria-hidden />Guardar en mis diseños</Button>
        {first.id ? <Button variant="ghost" isDisabled={busy} onPress={() => setRemoving(true)} data-testid="remove-graphic"><Trash2 size={18} aria-hidden />Quitar</Button> : null}
        <Button variant="secondary" onPress={onDone}>Volver</Button>
        {on ? null : <Button variant="secondary" isDisabled={busy || !layers.length || s.noWeb} onPress={() => save(true)} data-testid="save-show">Guardar y mostrar</Button>}
        <Button isDisabled={busy || !layers.length} onPress={() => save(false)} data-testid="save-graphic">Guardar</Button>
      </div>
      <div className="flex flex-wrap items-start gap-5">
        <div className="flex min-w-0 flex-[3_1_34rem] flex-col gap-4">
          <CanvasStage s={s} g={g} chosen={chosen} onChoose={setChosen} onBox={(id, b: Box) => draw(edit(id, b))} onDone={() => step()} stage={stage} />
          <div className="flex flex-wrap items-center gap-2" role="group" aria-label="Agregar una capa">
            {NEW.map(([kind, label]) => { const Icon = ICONS[kind]; return <Button key={kind} variant="secondary" isDisabled={layers.length >= 40 || (kind === "program" && layers.some((l) => l.kind === "program"))} onPress={() => void add(kind)} data-testid={`layer-${kind}`}><Icon size={17} aria-hidden />{label}</Button>; })}
          </div>
          <p className="text-sm text-[var(--muted)]">{under < 0 ? "Este diseño va sobre la imagen. Agrega «Tu programa» si quieres que la imagen se encoja." : "Lo que está debajo de «Tu programa» en la lista se ve alrededor; lo que está encima lo tapa."}{empty ? ` ${empty > 1 ? `${empty} espacios están vacíos: no se verán` : "Un espacio está vacío: no se verá"} al aire.` : ""}</p>
          <Card title="En pantalla">
            <div className="grid grid-cols-[repeat(auto-fit,minmax(15rem,1fr))] gap-x-6 gap-y-4">
              <Range label="Se quita" value={g.seconds} min={0} max={120} step={5} unit={(v) => (v ? `A los ${seconds(v)}` : "Cuando lo apagues")} onChange={(v) => draw((x) => ({ ...x, seconds: v, everyMin: v ? x.everyMin : 0 }))} />
              {g.seconds ? <Range label="Vuelve a salir" value={g.everyMin} min={0} max={60} unit={(v) => (v ? `Cada ${v} min, hasta que lo apagues` : "Solo cuando lo enciendas")} onChange={(everyMin) => draw((x) => ({ ...x, everyMin }))} /> : null}
            </div>
            <Choice label="Cómo entra y cambia de imagen" value={g.motion} options={MOTIONS} onChange={(m) => step((x) => ({ ...x, motion: m as Graphic["motion"] }))} />
            <Field label="Nombre en la biblioteca" value={g.name} onChange={(v) => draw((x) => ({ ...x, name: v }))} placeholder={name} testId="g-name" />
          </Card>
        </div>
        <div className="flex min-w-0 flex-[1_1_21rem] flex-col gap-4">
          <Card title="Capas">
            <ul className="flex flex-col gap-1" data-testid="layers">
              {[...layers].reverse().map((l) => {
                const Icon = ICONS[l.kind];
                const i = layers.indexOf(l), here = l.id === chosen;
                return (
                  <li key={l.id} className={`flex flex-wrap items-center rounded-xl ${here ? "bg-[var(--surface-tertiary)]" : ""}`} data-testid="layer" data-kind={l.kind}>
                    <Button variant="ghost" className="h-auto min-h-11 min-w-0 flex-1 justify-start gap-2.5 whitespace-normal rounded-xl px-3 py-2 text-left font-normal" aria-pressed={here} onPress={() => setChosen(l.id)}><Icon size={17} aria-hidden className={l.kind === "program" ? "text-[var(--accent)]" : ""} /><span className={`min-w-0 break-words ${l.hidden ? "text-[var(--muted)] line-through" : ""}`}>{layerName(l)}</span></Button>
                    <Tool icon={l.hidden ? EyeOff : Eye} label={`${l.hidden ? "Mostrar" : "Ocultar"} ${layerName(l)}`} onPress={() => step(edit(l.id, { hidden: !l.hidden }))} />
                    <Tool icon={l.locked ? Lock : LockOpen} label={`${l.locked ? "Soltar" : "Bloquear"} ${layerName(l)}`} onPress={() => step(edit(l.id, { locked: !l.locked }))} />
                    {here ? (
                      <div className="flex w-full flex-wrap justify-end px-1 pb-1">
                        <Tool icon={ArrowUp} label="Traer adelante" off={i === layers.length - 1} onPress={() => order(l.id, 1)} testId="layer-up" />
                        <Tool icon={ArrowDown} label="Enviar atrás" off={i === 0} onPress={() => order(l.id, -1)} testId="layer-down" />
                        <Tool icon={Copy} label="Duplicar" off={l.kind === "program" || layers.length >= 40} onPress={() => twin(l)} />
                        <Tool icon={Trash2} label="Quitar la capa" onPress={() => drop(l.id)} testId="layer-remove" />
                      </div>
                    ) : null}
                  </li>
                );
              })}
            </ul>
            {layers.length ? null : <p className="text-sm text-[var(--muted)]">Agrega la primera capa con los botones de abajo de la imagen.</p>}
          </Card>
          {one ? <Card title={LAYER_NAMES[one.kind]}><LayerFields key={one.id} l={one} onDraw={(c) => draw(edit(one.id, c))} onStep={(c) => step(edit(one.id, c))} /></Card> : null}
        </div>
      </div>
      <Ask open={removing} onClose={() => setRemoving(false)} title={`¿Quitar «${first.name}»?`} yes="Quitar" danger onYes={() => act("removeGraphic", { id: g.id }).then(onDone, say)}>
        <p>{on ? "Está en pantalla: la imagen vuelve a su tamaño." : "Se borra de la biblioteca de este programa."} Tus archivos originales no se tocan.</p>
      </Ask>
    </div>
  );
}
