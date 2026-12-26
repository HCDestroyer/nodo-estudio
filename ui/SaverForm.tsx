import { Button } from "@heroui/react";
import { ImagePlus, Trash2 } from "lucide-react";
import { act, pick } from "./api";
import { Field, Toggle } from "./Fields";
import { Colour, Items } from "./graphics/Pieces";
import type { Item } from "./graphics/Graphic";
import { SaverView, type Saver, type SaverStyle } from "./SaverView";
import { say } from "./words";

export const SAVERS: { id: SaverStyle; name: string }[] = [
  { id: "aurora", name: "Luces suaves" }, { id: "stars", name: "Estrellas" }, { id: "bubbles", name: "Burbujas" }, { id: "bounce", name: "Logo que rebota" }, { id: "photos", name: "Fotos y videos" },
];
export const firstSaver: Saver = { style: "aurora", text: "Volvemos en un momento", color: "#b8ff3d", clock: false, items: [] };
export const saverReady = (v: Saver) => v.style !== "photos" || v.items.length > 0;
/** What is kept: a logo does not become an album when the style changes, but only what the style uses is saved. */
export const tidySaver = (v: Saver): Saver => ({ ...v, items: v.style === "photos" ? v.items : v.style === "bounce" ? v.items.filter((i) => !i.video).slice(0, 1) : [] });

const FILES = "api/file/";

/** How a saver looks, seen as it moves. */
export function SaverForm({ v, onChange }: { v: Saver; onChange: (v: Saver) => void }) {
  const set = (c: Partial<Saver>) => onChange({ ...v, ...c });
  const logo = v.items.find((i) => !i.video);
  const bring = async (kind: "logo" | "ads") => {
    try {
      const paths = await pick(kind);
      if (!paths.length) return;
      const items = await act<Item[]>("media", { files: paths });
      set({ items: kind === "logo" ? items.slice(0, 1) : [...v.items, ...items] });
    } catch (e) {
      say(e);
    }
  };
  return (
    <div className="flex flex-col gap-5">
      <SaverView v={tidySaver(v)} files={FILES} className="aspect-video w-full rounded-xl" />
      <div role="group" aria-label="Estilo" className="flex flex-wrap gap-2">
        {SAVERS.map((x) => <Button key={x.id} variant="secondary" aria-pressed={x.id === v.style} className={x.id === v.style ? "ring-2 ring-[var(--accent)]" : ""} onPress={() => set({ style: x.id })} data-testid={`saver-${x.id}`}>{x.name}</Button>)}
      </div>
      {v.style === "photos" ? (
        <div className="flex flex-col gap-3">
          {v.items.length ? <Items items={v.items} onChange={(items) => set({ items })} /> : <p className="text-sm text-[var(--muted)]">Agrega las fotos y los videos que van a pasar uno tras otro, sin parar.</p>}
          <div><Button variant="secondary" onPress={() => bring("ads")} data-testid="saver-bring"><ImagePlus size={18} aria-hidden />Agregar fotos y videos</Button></div>
        </div>
      ) : null}
      {v.style === "bounce" ? (
        <div className="flex flex-wrap items-center gap-3">
          <Button variant="secondary" onPress={() => bring("logo")} data-testid="saver-logo"><ImagePlus size={18} aria-hidden />{logo ? "Cambiar logo" : "Elegir logo"}</Button>
          {logo ? <Button variant="ghost" onPress={() => set({ items: v.items.filter((i) => i.video) })}><Trash2 size={18} aria-hidden />Quitar logo</Button> : <p className="min-w-0 flex-1 basis-52 text-sm text-[var(--muted)]">Sin logo, rebota el texto.</p>}
        </div>
      ) : null}
      <Field label="Texto" value={v.text} onChange={(text) => set({ text })} placeholder="Volvemos en un momento" help="Puede ir vacío." testId="saver-text" />
      <Toggle label="Mostrar la hora" on={v.clock} onChange={(clock) => set({ clock })} testId="saver-clock" />
      {v.style === "photos" || (v.style === "bounce" && logo) ? null : <Colour value={v.color} onChange={(color) => set({ color })} />}
    </div>
  );
}
