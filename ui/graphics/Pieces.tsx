import { useState } from "react";
import { Button, ColorSwatchPicker, Label, Slider } from "@heroui/react";
import { ArrowDown, ArrowUp, Trash2 } from "lucide-react";
import { Field } from "../Fields";
import type { Item } from "./Graphic";
import { COLORS } from "./styles";

export function Range({ label, value, min, max, step = 1, unit, onChange, onDone }: { onDone?: (v: number) => void; label: string; value: number; min: number; max: number; step?: number; unit: (v: number) => string; onChange: (v: number) => void }) {
  return (
    <Slider value={value} minValue={min} maxValue={max} step={step} onChange={(v) => onChange(Array.isArray(v) ? v[0] ?? min : v)} onChangeEnd={(v) => onDone?.(Array.isArray(v) ? v[0] ?? min : v)} className="w-full">
      <Label className="text-sm font-medium">{label}</Label>
      <Slider.Output className="text-sm tabular-nums">{({ state }) => unit(state.values[0] ?? 0)}</Slider.Output>
      <Slider.Track><Slider.Fill /><Slider.Thumb /></Slider.Track>
    </Slider>
  );
}

export const seconds = (v: number) => (v < 60 ? `${v} s` : `${Math.floor(v / 60)} min${v % 60 ? ` ${v % 60} s` : ""}`);

/** The pictures and videos of the advertising, in their order. */
export function Items({ items, onChange }: { items: Item[]; onChange: (i: Item[]) => void }) {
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

/** One of the usual colours, or the exact one of a brand. */
export function Colour({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  return (
    <div className="flex flex-col gap-2">
      <span className="text-sm font-medium" id="color">Color</span>
      <ColorSwatchPicker aria-labelledby="color" value={value} onChange={(c) => onChange(c.toString("hex").toLowerCase())} className="flex flex-wrap gap-2">
        {COLORS.map((c) => <ColorSwatchPicker.Item key={c} color={c}><ColorSwatchPicker.Swatch className="ring-1 ring-[#6f7682]" /><ColorSwatchPicker.Indicator /></ColorSwatchPicker.Item>)}
      </ColorSwatchPicker>
      <Hex value={value} onChange={onChange} />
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
