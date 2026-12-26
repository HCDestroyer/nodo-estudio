import { useState, type ReactNode } from "react";
import { Button, ColorSwatchPicker, Label, Slider, ToggleButton, ToggleButtonGroup } from "@heroui/react";
import { ArrowDown, ArrowUp, ImagePlus, Trash2 } from "lucide-react";
import { act, pick, type State } from "../api";
import { Ask } from "../Dialog";
import { Field, Toggle } from "../Fields";
import { say } from "../words";
import type { Graphic, Item } from "./Graphic";
import { Places, Stage } from "./Stage";
import { COLORS, covers, FONTS, kindName, MOTIONS, sample, STYLES } from "./styles";

function Choice({ label, value, options, onChange }: { label: string; value: string; options: { id: string; name: string }[]; onChange: (v: string) => void }) {
  return (
    <div className="flex flex-col gap-2">
      <span className="text-sm font-medium">{label}</span>
      <ToggleButtonGroup aria-label={label} selectionMode="single" disallowEmptySelection selectedKeys={[value]} isDetached className="flex flex-wrap justify-start gap-2" onSelectionChange={(k) => { const v = [...k][0]; if (v !== undefined) onChange(String(v)); }}>
        {options.map((o) => <ToggleButton key={o.id} id={o.id} className="min-h-10 px-3.5">{o.name}</ToggleButton>)}
      </ToggleButtonGroup>
    </div>
  );
}

function Range({ label, value, min, max, step = 1, unit, onChange }: { label: string; value: number; min: number; max: number; step?: number; unit: (v: number) => string; onChange: (v: number) => void }) {
  return (
    <Slider value={value} minValue={min} maxValue={max} step={step} onChange={(v) => onChange(Array.isArray(v) ? v[0] ?? min : v)} className="w-full">
      <Label className="text-sm font-medium">{label}</Label>
      <Slider.Output className="text-sm tabular-nums">{({ state }) => unit(state.values[0] ?? 0)}</Slider.Output>
      <Slider.Track><Slider.Fill /><Slider.Thumb /></Slider.Track>
    </Slider>
  );
}

const Part = ({ title, children }: { title: string; children: ReactNode }) => (
  <section className="flex flex-col gap-4 border-t border-[var(--separator)] pt-4 first:border-0 first:pt-0"><h3 className="text-base font-semibold">{title}</h3>{children}</section>
);

const seconds = (v: number) => (v < 60 ? `${v} s` : `${Math.floor(v / 60)} min${v % 60 ? ` ${v % 60} s` : ""}`);

/** The pictures and videos of the advertising, in their order. */
function Items({ items, onChange }: { items: Item[]; onChange: (i: Item[]) => void }) {
  const put = (at: number, c: Partial<Item>) => onChange(items.map((x, i) => (i === at ? { ...x, ...c } : x)));
  const move = (at: number, by: number) => {
    const next = [...items];
    const [it] = next.splice(at, 1);
    if (it) next.splice(at + by, 0, it);
    onChange(next);
  };
  return (
    <ul className="flex flex-col divide-y divide-[var(--separator)]">
      {items.map((it, i) => (
        <li key={it.file} className="flex flex-wrap items-center gap-x-3 gap-y-2 py-3" data-testid="ad">
          <div className="h-12 w-20 shrink-0 overflow-hidden rounded-md bg-black">{it.video ? <video src={`api/file/${it.file}#t=0.5`} muted preload="metadata" className="h-full w-full object-contain" /> : <img src={`api/file/${it.file}`} alt="" className="h-full w-full object-contain" />}</div>
          <span className="min-w-0 flex-1 basis-28 break-words text-sm">{it.name}</span>
          <div className="flex">
            <Button isIconOnly variant="ghost" className="size-10" isDisabled={i === 0} aria-label={`Subir ${it.name}`} onPress={() => move(i, -1)}><ArrowUp size={17} aria-hidden /></Button>
            <Button isIconOnly variant="ghost" className="size-10" isDisabled={i === items.length - 1} aria-label={`Bajar ${it.name}`} onPress={() => move(i, 1)}><ArrowDown size={17} aria-hidden /></Button>
            <Button isIconOnly variant="ghost" className="size-10" aria-label={`Quitar ${it.name}`} onPress={() => onChange(items.filter((_, k) => k !== i))}><Trash2 size={17} aria-hidden /></Button>
          </div>
          <div className="basis-full">{it.video ? <p className="text-[13px] text-[var(--muted)]">Dura lo que dura el video. Va sin sonido.</p> : <Range label="Tiempo en pantalla" value={it.seconds} min={2} max={60} unit={seconds} onChange={(v) => put(i, { seconds: v })} />}</div>
        </li>
      ))}
    </ul>
  );
}

export function Editor({ s, first, onDone }: { s: State; first: Graphic; onDone: () => void }) {
  const [g, setG] = useState(first);
  const [busy, setBusy] = useState(false);
  const [removing, setRemoving] = useState(false);
  const [others, setOthers] = useState(true);
  const set = (c: Partial<Graphic>) => setG((x) => ({ ...x, ...c }));
  const words = g.kind === "lower" || g.kind === "ticker" || g.kind === "clock";
  const files = g.kind === "logo" || g.kind === "ads";
  const program = s.takes.find((t) => t.id === s.program);
  const seen = sample(g.follow ? { ...g, title: program?.title ?? "", subtitle: program?.subtitle ?? "" } : g);
  const name = g.name.trim() || (g.kind === "lower" && !g.follow ? g.title.trim() : "") || g.items[0]?.name || kindName(g.kind);
  const missing = files ? !g.items.length : g.kind === "web" ? !g.url.trim() : g.kind === "ticker" ? !g.title.trim() : g.kind === "lower" ? !g.follow && !g.title.trim() : false;
  const bring = async () => {
    try {
      const paths = await pick(g.kind === "logo" ? "logo" : "ads");
      if (!paths.length) return;
      const items = await act<Item[]>("media", { files: paths });
      set({ items: g.kind === "logo" ? items.slice(0, 1) : [...g.items, ...items] });
    } catch (e) {
      say(e);
    }
  };
  const save = async (show: boolean) => {
    setBusy(true);
    try {
      const graphic = { ...g, name: name.slice(0, 60) };
      const id = g.id || (await act<Graphic>("addGraphic", { graphic })).id;
      if (g.id) await act("changeGraphic", { graphic });
      if (show) await act("showGraphic", { id, on: true });
      onDone();
    } catch (e) {
      say(e);
      setBusy(false);
    }
  };
  const on = s.graphics.some((x) => x.id === g.id && x.on);
  const around = s.graphics.filter((x) => x.on && x.id !== g.id && !covers(x, g) && !(x.follow && !program?.title)).map((x) => (x.follow ? { ...x, title: program?.title ?? "", subtitle: program?.subtitle ?? "" } : x));
  return (
    <div className="mx-auto flex max-w-7xl flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <h2 className="min-w-0 flex-1 basis-52 break-words text-xl font-semibold">{first.id ? first.name : kindName(g.kind)}</h2>
        {first.id ? <Button variant="ghost" isDisabled={busy} onPress={() => setRemoving(true)} data-testid="remove-graphic"><Trash2 size={18} aria-hidden />Quitar</Button> : null}
        <Button variant="secondary" onPress={onDone}>Volver</Button>
        {on ? null : <Button variant="secondary" isDisabled={busy || missing || s.noWeb} onPress={() => save(true)} data-testid="save-show">Guardar y mostrar</Button>}
        <Button isDisabled={busy || missing} onPress={() => save(false)} data-testid="save-graphic">Guardar</Button>
      </div>
      <div className="flex flex-wrap items-start gap-5">
        <div className="flex min-w-0 flex-[3_1_30rem] flex-col gap-4">
          <Stage s={s} g={seen} others={others ? around : []} onMove={set} />
          <div className="flex flex-wrap items-center gap-x-6 gap-y-3">
            {g.kind === "ticker" ? null : <Places g={g} onMove={set} />}
            <div className="flex min-w-0 flex-1 basis-60 flex-col gap-3">
              <p className="text-sm text-[var(--muted)]">Arrástralo a donde quieras, elige un lugar o muévelo con las flechas.</p>
              {around.length ? <Toggle label="Ver también los que están puestos" on={others} onChange={setOthers} /> : null}
            </div>
          </div>
          <Range label="Tamaño" value={g.size} min={words ? 50 : 5} max={words ? 200 : 100} unit={(v) => (words ? `${v} %` : `${v} % del ancho`)} onChange={(size) => set({ size })} />
        </div>
        <div className="flex min-w-0 flex-[2_1_22rem] flex-col gap-5 rounded-2xl bg-[var(--surface)] p-5">
          <Part title="Contenido">
            {g.kind === "lower" ? (
              <>
                <Toggle label="Usar el nombre de cada toma" help="Cambia solo al pasar de una toma a otra. El nombre se escribe en los ajustes de la toma." on={g.follow} onChange={(follow) => set({ follow })} testId="follow" />
                {g.follow ? null : <><Field label="Nombre" value={g.title} onChange={(title) => set({ title })} placeholder="Lucía Marroquín" testId="g-title" /><Field label="Segunda línea" value={g.subtitle} onChange={(subtitle) => set({ subtitle })} placeholder="Conductora" testId="g-subtitle" /></>}
              </>
            ) : null}
            {g.kind === "ticker" ? <><Field label="Texto" value={g.title} onChange={(title) => set({ title })} placeholder="Escribe aquí tus avisos" testId="g-title" /><Field label="Etiqueta" value={g.subtitle} onChange={(subtitle) => set({ subtitle })} placeholder="Avisos" help="Queda fija al principio. Puede ir vacía." /></> : null}
            {g.kind === "web" ? <Field label="Dirección" value={g.url} onChange={(url) => set({ url })} placeholder="https://" help="Lo que la página deje transparente deja ver la imagen. Aquí se ve solo su lugar." testId="g-url" /> : null}
            {g.kind === "ads" && g.items.length ? <Items items={g.items} onChange={(items) => set({ items })} /> : null}
            {files ? <div><Button variant="secondary" onPress={bring} data-testid="bring"><ImagePlus size={18} aria-hidden />{g.kind === "ads" ? "Agregar imágenes y videos" : g.items.length ? "Cambiar imagen" : "Elegir imagen"}</Button></div> : null}
            <Field label="Nombre en la biblioteca" value={g.name} onChange={(v) => set({ name: v })} placeholder={name} testId="g-name" />
          </Part>
          {words ? (
            <Part title="Estilo">
              <Choice label="Forma" value={g.style} options={STYLES[g.kind] ?? []} onChange={(style) => set({ style })} />
              <div className="flex flex-col gap-2">
                <span className="text-sm font-medium" id="color">Color</span>
                <ColorSwatchPicker aria-labelledby="color" value={g.color} onChange={(c) => set({ color: c.toString("hex").toLowerCase() })} className="flex flex-wrap gap-2">
                  {COLORS.map((c) => <ColorSwatchPicker.Item key={c} color={c}><ColorSwatchPicker.Swatch className="ring-1 ring-[#6f7682]" /><ColorSwatchPicker.Indicator /></ColorSwatchPicker.Item>)}
                </ColorSwatchPicker>
                <Hex value={g.color} onChange={(color) => set({ color })} />
              </div>
              <Toggle label="Fondo claro" on={g.light} onChange={(light) => set({ light })} />
              <Choice label="Letra" value={g.font} options={FONTS} onChange={(font) => set({ font })} />
            </Part>
          ) : null}
          {g.kind === "web" ? null : (
            <Part title="En pantalla">
              <Choice label={g.kind === "ads" ? "Cómo cambia de una a otra" : "Cómo entra y sale"} value={g.motion} options={MOTIONS} onChange={(m) => set({ motion: m as Graphic["motion"] })} />
              {g.kind === "ads" ? <Range label="Al terminar la vuelta" value={g.everyMin} min={0} max={60} unit={(v) => (v ? `Vuelve a salir en ${v} min` : "Sigue sin parar")} onChange={(everyMin) => set({ everyMin })} /> : (
                <Range label="Se quita" value={g.seconds} min={0} max={120} step={5} unit={(v) => (v ? `A los ${seconds(v)}` : "Cuando lo apagues")} onChange={(v) => set({ seconds: v })} />
              )}
            </Part>
          )}
        </div>
      </div>
      <Ask open={removing} onClose={() => setRemoving(false)} title={`¿Quitar «${first.name}»?`} yes="Quitar" danger onYes={() => act("removeGraphic", { id: g.id }).then(onDone, say)}>
        <p>{on ? "Está en pantalla: desaparece al quitarlo." : "Se borra de la biblioteca de este programa."}{files ? " Tus archivos originales no se tocan." : ""}</p>
      </Ask>
    </div>
  );
}

/** The exact colour of a brand. */
function Hex({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const [text, setText] = useState("");
  const typed = (v: string) => {
    setText(v);
    const hex = `#${v.replace(/^#/, "").toLowerCase()}`;
    if (/^#[0-9a-f]{6}$/.test(hex)) onChange(hex);
  };
  return <Field label="O el código de tu marca" value={text} onChange={typed} placeholder={value} />;
}
