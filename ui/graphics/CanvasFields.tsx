import { Button } from "@heroui/react";
import { ImagePlus } from "lucide-react";
import { act, pick } from "../api";
import { Field, Toggle } from "../Fields";
import { say } from "../words";
import { px, type CanvasLayer } from "./Canvas";
import { Choice } from "./Editor";
import type { Item } from "./Graphic";
import { Colour, Items, Range } from "./Pieces";
import { FONTS } from "./styles";

const ALIGN = [{ id: "left", name: "Izquierda" }, { id: "center", name: "Centro" }, { id: "right", name: "Derecha" }];

/** Everything about a layer. Sliders and words are drawn as they change; the rest are steps of their own. */
export function LayerFields({ l, onDraw, onStep }: { l: CanvasLayer; onDraw: (c: Partial<CanvasLayer>) => void; onStep: (c: Partial<CanvasLayer>) => void }) {
  const bring = async () => {
    try {
      const paths = await pick("ads");
      if (paths.length) onStep({ items: [...l.items, ...(await act<Item[]>("media", { files: paths }))] });
    } catch (e) {
      say(e);
    }
  };
  const done = () => onStep({});
  return (
    <div className="flex flex-col gap-4">
      {l.kind === "program" ? (
        <>
          <p className="text-sm text-[var(--muted)]">Aquí va la imagen que esté al aire, con sus nombres y su reloj.</p>
          <Toggle label="Llenar su espacio" help={l.fit === "cover" ? "Puede tomar cualquier forma; lo que sobra se recorta." : "Se ve completa y guarda su forma."} on={l.fit === "cover"} onChange={(on) => onStep(on ? { fit: "cover" } : { fit: "contain", w: Math.min(l.w, l.h), h: Math.min(l.w, l.h) })} testId="fill" />
        </>
      ) : null}
      {l.kind === "media" ? (
        <>
          {l.items.length ? <Items items={l.items} onChange={(items) => onStep({ items })} /> : null}
          <div className="flex flex-wrap items-center gap-3"><Button variant="secondary" onPress={bring} data-testid="layer-bring"><ImagePlus size={18} aria-hidden />{l.items.length ? "Agregar más" : "Elegir imágenes o videos"}</Button><span className="text-sm text-[var(--muted)]">Medida ideal: {px(l)}</span></div>
          <Toggle label="Llenar su espacio" help={l.fit === "cover" ? "Lo que sobra se recorta." : "Se ve completa, sin recortar."} on={l.fit === "cover"} onChange={(on) => onStep({ fit: on ? "cover" : "contain" })} testId="fill" />
        </>
      ) : null}
      {l.kind === "text" || l.kind === "qr" ? <Field label={l.kind === "qr" ? "Dirección que abre" : "Texto"} value={l.text} onChange={(text) => onDraw({ text })} onDone={done} placeholder={l.kind === "qr" ? "https://" : "Tu texto"} testId="layer-text" /> : null}
      {l.kind === "text" ? (
        <>
          <Range label="Tamaño de letra" value={l.size} min={2} max={40} step={0.5} unit={(v) => `${v} %`} onChange={(size) => onDraw({ size })} />
          <Choice label="Letra" value={l.font} options={FONTS} onChange={(font) => onStep({ font })} />
          <Choice label="Lugar en su espacio" value={l.align} options={ALIGN} onChange={(a) => onStep({ align: a as CanvasLayer["align"] })} />
          <Toggle label="Negrita" on={l.bold} onChange={(bold) => onStep({ bold })} />
        </>
      ) : null}
      {l.kind === "text" || l.kind === "box" ? <Colour value={l.color} onChange={(color) => onStep({ color })} /> : null}
      {l.kind === "program" ? null : (
        <>
          <Range label="Opacidad" value={l.opacity} min={10} max={100} step={5} unit={(v) => `${v} %`} onChange={(opacity) => onDraw({ opacity })} />
          {l.kind === "text" ? null : <Range label="Esquinas redondeadas" value={l.radius} min={0} max={20} step={0.5} unit={(v) => (v ? `${v} %` : "Rectas")} onChange={(radius) => onDraw({ radius })} />}
          <Field label="Nombre de la capa" value={l.name} onChange={(name) => onDraw({ name })} onDone={done} placeholder="Para encontrarla en la lista" />
        </>
      )}
    </div>
  );
}
