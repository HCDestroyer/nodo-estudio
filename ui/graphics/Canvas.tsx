import { useEffect, useState, type CSSProperties, type ReactNode } from "react";
import QRCode from "qrcode";
import { Ads, type Graphic, type Item } from "./Graphic";

export type LayerKind = "program" | "box" | "media" | "text" | "qr";
export interface CanvasLayer {
  id: string; name: string; kind: LayerKind; x: number; y: number; w: number; h: number; hidden: boolean; locked: boolean; opacity: number; radius: number;
  color: string; fit: "cover" | "contain"; items: Item[]; text: string; font: string; bold: boolean; align: "left" | "center" | "right"; size: number;
}

export const LAYER_NAMES: Record<LayerKind, string> = { program: "Tu programa", box: "Fondo", media: "Imágenes y videos", text: "Texto", qr: "Código QR" };

const place = (l: CanvasLayer): CSSProperties => ({ left: `${l.x}%`, top: `${l.y}%`, width: `${l.w}%`, height: `${l.h}%`, opacity: l.opacity / 100, borderRadius: `${l.radius}cqh`, ["--fit" as string]: l.fit });

function QR({ text }: { text: string }) {
  const [src, setSrc] = useState("");
  useEffect(() => {
    QRCode.toDataURL(text || " ", { margin: 2, width: 512 }).then(setSrc, () => setSrc(""));
  }, [text]);
  return src ? <img src={src} alt="" /> : null;
}

function Inside({ l, files, still, motion }: { l: CanvasLayer; files: string; still?: boolean; motion: Graphic["motion"] }) {
  switch (l.kind) {
    case "box": return <div className="g-c-box" style={{ background: l.color }} />;
    case "media": return l.items.length ? <Ads g={{ items: l.items, motion, everyMin: 0 }} files={files} still={still} /> : null;
    case "text": return <div className={`g-c-text g-font-${l.font}`} style={{ color: l.color, fontSize: `${l.size}cqh`, fontWeight: l.bold ? 700 : 400, textAlign: l.align }}><span>{l.text}</span></div>;
    case "qr": return l.text ? <QR text={l.text} /> : null;
    default: return null;
  }
}

/** What goes under the program, what goes over it, or everything with `program` in its place. */
export function CanvasView({ g, files, part = "all", still, program }: { g: Graphic; files: string; part?: "all" | "under" | "over"; still?: boolean; program?: (l: CanvasLayer) => ReactNode }) {
  const layers = g.layers ?? [];
  const at = layers.findIndex((l) => l.kind === "program" && !l.hidden);
  const seen = layers.filter((l, i) => !l.hidden && (part === "all" || (l.kind !== "program" && (part === "under" ? i < at : i > at))));
  return (
    <div className="g-canvas" data-graphic={g.id}>
      {seen.map((l) => <div key={l.id} className="g-layer" data-layer={l.id} style={place(l)}>{l.kind === "program" ? program?.(l) : <Inside l={l} files={files} still={still} motion={g.motion} />}</div>)}
    </div>
  );
}

/** The size of a layer in a picture of 1920 by 1080. */
export const px = (l: Pick<CanvasLayer, "w" | "h">) => `${Math.round(l.w * 19.2)} × ${Math.round(l.h * 10.8)}`;
export const layerName = (l: CanvasLayer) => l.name || (l.kind === "text" && l.text ? l.text : LAYER_NAMES[l.kind]);

/** Where the pictures that are missing will go. On air nothing is seen there. */
export function EmptyPlaces({ g, words }: { g: Graphic; words?: boolean }) {
  const layers = g.layers ?? [];
  const at = layers.findIndex((l) => l.kind === "program" && !l.hidden);
  const program = layers[at];
  return layers.filter((l) => l.kind === "media" && !l.items.length && !l.hidden).map((l) => {
    const below = program && layers.indexOf(l) < at && l.w > 99 && l.h > 99; // its words where the program does not cover them
    return (
      <div key={l.id} className="pointer-events-none absolute border border-dashed border-white/60" style={{ left: `${l.x}%`, top: `${l.y}%`, width: `${l.w}%`, height: `${l.h}%` }}>
        {words ? <div className={`grid w-full place-content-center overflow-hidden p-1 text-center text-[clamp(10px,2.1cqh,14px)] leading-tight text-white ${below ? "absolute bottom-0" : "h-full bg-black/35"}`} style={below ? { height: `${Math.max(8, 100 - program.y - program.h)}%` } : undefined}><strong className="break-words">{layerName(l)}</strong><span>{px(l)}</span></div> : null}
      </div>
    );
  });
}
