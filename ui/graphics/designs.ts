import type { CanvasLayer, LayerKind } from "./Canvas";
import type { Graphic } from "./Graphic";
import { fresh } from "./styles";

let count = 0;
export const newLayer = (kind: LayerKind, c: Partial<CanvasLayer> = {}): CanvasLayer => ({
  id: `${Date.now().toString(36)}${(++count).toString(36)}`, name: "", kind, x: 35, y: 35, w: 30, h: 30, hidden: false, locked: false, opacity: 100, radius: 0,
  color: kind === "box" ? "#12141a" : "#ffffff", fit: "contain", items: [], text: kind === "text" ? "Tu texto" : "", font: "modern", bold: true, align: "center", size: 6, ...c,
});

const back = (color = "#12141a") => newLayer("box", { name: "Fondo", x: 0, y: 0, w: 100, h: 100, color });
const program = (x: number, y: number, w: number, h: number) => newLayer("program", { x, y, w, h });
const art = (name: string, x: number, y: number, w: number, h: number, fit: "cover" | "contain" = "cover") => newLayer("media", { name, x, y, w, h, fit });
const words = (text: string, x: number, y: number, w: number, h: number, c: Partial<CanvasLayer> = {}) => newLayer("text", { text, x, y, w, h, ...c });

export interface Design { id: string; name: string; about: string; layers: () => CanvasLayer[]; seconds?: number }

/** The ready-made ones. Each number can be changed later in the editor. */
export const DESIGNS: Design[] = [
  { id: "l", name: "Publicidad en L", about: "Tu programa arriba y el anuncio a un lado y abajo", layers: () => [back(), art("Lado", 78, 0, 22, 78), art("Abajo", 0, 78, 100, 22), program(0, 0, 78, 78)] },
  { id: "l-left", name: "L a la izquierda", about: "La misma, con el anuncio al otro lado", layers: () => [back(), art("Lado", 0, 0, 22, 78), art("Abajo", 0, 78, 100, 22), program(22, 0, 78, 78)] },
  { id: "l-art", name: "L con un solo arte", about: "Una imagen de 1920 × 1080: tu programa tapa su parte", layers: () => [art("Arte completo", 0, 0, 100, 100), program(0, 0, 80, 80)] },
  { id: "frame", name: "Marco completo", about: "El anuncio rodea a tu programa", layers: () => [art("Marco", 0, 0, 100, 100), program(10, 7, 80, 80)] },
  { id: "two", name: "Dos a la vez", about: "El anuncio grande y tu programa al lado", layers: () => [back(), art("Anuncio", 3, 22, 45.5, 56, "contain"), program(51.5, 27.25, 45.5, 45.5)] },
  { id: "corner", name: "Tu programa en la esquina", about: "El anuncio ocupa todo y sigues a la vista", layers: () => [art("Anuncio", 0, 0, 100, 100), program(69, 66, 28, 28)] },
  { id: "strip", name: "Franja inferior", about: "Sobre la imagen, sin encogerla", layers: () => [newLayer("box", { name: "Franja", x: 0, y: 84, w: 100, h: 16 }), art("Logo", 3, 86, 14, 12, "contain"), words("Tu mensaje aquí", 19, 85, 62, 14, { align: "left", size: 5.5 }), newLayer("qr", { x: 89.5, y: 85.5, w: 7.3, h: 13, text: "https://" })] },
  { id: "side", name: "Franja lateral", about: "Una columna sobre la imagen", layers: () => [art("Columna", 76, 0, 24, 100)] },
  { id: "full", name: "Pantalla completa", about: "Tapa la imagen; tu sonido sigue", layers: () => [art("Anuncio", 0, 0, 100, 100)], seconds: 20 },
  { id: "sponsor", name: "Presentado por", about: "Una tarjeta con el logo de quien patrocina", layers: () => [newLayer("box", { name: "Tarjeta", x: 34, y: 62, w: 32, h: 28, color: "#ffffff", radius: 2 }), words("Presentado por", 36, 64, 28, 6, { color: "#3a4049", size: 3.4, bold: false }), art("Logo", 38, 71, 24, 16, "contain")], seconds: 10 },
  { id: "blank", name: "En blanco", about: "Empieza de cero, capa por capa", layers: () => [words("Tu texto", 25, 40, 50, 20, { size: 9 })] },
];

export const fromDesign = (d: Design): Graphic => ({ ...fresh("canvas"), name: d.id === "blank" ? "" : d.name, seconds: d.seconds ?? 0, layers: d.layers() });
/** Another one like it, that is not tied to the first. */
export const copyOf = (g: Graphic): Graphic => ({ ...structuredClone(g), id: "", on: false });
export const holdsProgram = (g: Graphic) => g.layers?.some((l) => l.kind === "program" && !l.hidden) ?? false;
