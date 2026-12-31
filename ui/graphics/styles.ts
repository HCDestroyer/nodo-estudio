import type { Graphic, GraphicKind, Motion } from "./Graphic";
import { firstScore, SPORTS, watchOf } from "./game";

/** The looks of the library. Each one is a class of graphics.css. */
export const STYLES: Partial<Record<GraphicKind, { id: string; name: string }[]>> = {
  lower: [
    { id: "barra", name: "Barra" }, { id: "bloque", name: "Bloque" }, { id: "limpio", name: "Limpio" }, { id: "pildora", name: "Píldora" }, { id: "noticia", name: "Noticia" },
    { id: "marco", name: "Marco" }, { id: "doble", name: "Doble" }, { id: "tarjeta", name: "Tarjeta" }, { id: "corte", name: "Corte" }, { id: "centro", name: "Centro" },
  ],
  ticker: [{ id: "franja", name: "Franja" }, { id: "linea", name: "Línea" }],
  score: [{ id: "barra", name: "Barra" }, { id: "pila", name: "Dos líneas" }, { id: "final", name: "Resultado" }],
  words: [{ id: "franja", name: "Franja" }, { id: "limpio", name: "Limpio" }, { id: "pantalla", name: "Pantalla completa" }],
  timer: [{ id: "caja", name: "Caja" }, { id: "color", name: "Color" }, { id: "libre", name: "Libre" }],
  clock: [{ id: "caja", name: "Caja" }, { id: "color", name: "Color" }, { id: "libre", name: "Libre" }],
};

export const KINDS: { id: GraphicKind; name: string; about: string }[] = [
  { id: "lower", name: "Tercio inferior", about: "Un nombre y quién es" },
  { id: "logo", name: "Logo", about: "Una imagen o una animación" },
  { id: "ads", name: "Publicidad", about: "Imágenes y videos, uno tras otro" },
  { id: "ticker", name: "Texto que corre", about: "Avisos de lado a lado" },
  { id: "score", name: "Marcador", about: "Equipos, puntos, tiempo y periodo" },
  { id: "timer", name: "Cronómetro", about: "Cuenta el tiempo, o lo que falta" },
  { id: "words", name: "Letras y textos", about: "Canciones, versículos o preguntas, página por página" },
  { id: "clock", name: "Reloj", about: "La hora" },
  { id: "web", name: "Página web", about: "Un marcador o avisos con fondo transparente" },
  { id: "canvas", name: "Diseño por capas", about: "Publicidad en L y otras formas" },
];
export const kindName = (k: GraphicKind) => KINDS.find((x) => x.id === k)?.name ?? "";

export const MOTIONS: { id: Motion; name: string }[] = [
  { id: "fade", name: "Fundido" }, { id: "slide-left", name: "De lado" }, { id: "slide-up", name: "Desde abajo" }, { id: "zoom", name: "Acercar" }, { id: "none", name: "Sin efecto" },
];
export const FONTS = [{ id: "modern", name: "Moderna" }, { id: "narrow", name: "Estrecha" }, { id: "serif", name: "Clásica" }];
export const COLORS = ["#b8ff3d", "#ffffff", "#ffc53d", "#ff7a1a", "#e5383b", "#e0457b", "#7a5cff", "#1f6feb", "#12b5a6", "#0b0c0f"];

const BASE: Graphic = { id: "", name: "", kind: "lower", on: false, style: "", title: "", subtitle: "", follow: false, color: "#b8ff3d", light: false, font: "modern", x: 5, y: 90, size: 100, motion: "slide-left", seconds: 0, everyMin: 0, items: [], url: "" };

/** A new one, placed where its kind usually goes. */
export function fresh(kind: GraphicKind, style = STYLES[kind]?.[0]?.id ?? ""): Graphic {
  const g = { ...BASE, kind, style, name: kindName(kind) };
  switch (kind) {
    case "lower": return { ...g, name: "", x: style === "centro" ? 50 : 5 };
    case "logo": return { ...g, x: 4, y: 6, size: 14, motion: "fade" };
    case "ads": return { ...g, x: 96, y: 88, size: 34, motion: "fade" };
    case "ticker": return { ...g, x: 50, y: 100, motion: "slide-up" };
    case "clock": return { ...g, x: 96, y: 6, motion: "fade" };
    case "score": return { ...g, name: "", x: 4, y: 6, light: false, score: firstScore(), watch: watchOf(SPORTS[0]) };
    case "words": return { ...g, x: 50, y: style === "pantalla" ? 50 : 92, motion: "fade", size: 130, pages: [] };
    case "timer": return { ...g, x: 50, y: 50, size: 150, motion: "fade", watch: { on: false, ms: 0, at: 0, down: true, length: 300 } };
    case "canvas": return { ...g, x: 50, y: 50, motion: "fade" };
    default: return { ...g, x: 50, y: 50, size: 100, motion: "none" };
  }
}

/** Two lower thirds that want the same place: only one is seen (as in estudio/graphics.go). */
export const covers = (a: Graphic, b: Graphic) => a.id !== b.id && a.kind === "lower" && b.kind === "lower" && Math.abs(a.x - b.x) < 15 && Math.abs(a.y - b.y) < 15;

/** With words to be seen in the library when it has none. */
export function sample(g: Graphic): Graphic {
  if (g.kind === "lower") return { ...g, title: g.title || "Lucía Marroquín", subtitle: g.subtitle || (g.title ? "" : "Conductora") };
  if (g.kind === "words" && !g.pages?.length) return { ...g, pages: ["Aquí van los versos\nde tu canción"], page: 0 };
  if (g.kind === "ticker") return { ...g, title: g.title || "Escribe aquí tus avisos" };
  return g;
}
