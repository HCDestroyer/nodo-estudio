import type { State } from "./api";
import { sportOf } from "./graphics/game";

export interface Step { do: string; id?: string; kind?: string; n?: number; url?: string }
export interface Pad { id: string; name: string; color: string; key: string; steps: Step[] }

/** What a button can do (as in estudio/buttons.go). `of` says what has to be chosen next. */
export const DEEDS: { id: string; name: string; of?: "take" | "graphic" | "mic" | "game" }[] = [
  { id: "take", name: "Pasar una escena al aire", of: "take" },
  { id: "go", name: "Pasar lo que está en previa" },
  { id: "graphic", name: "Mostrar u ocultar un gráfico", of: "graphic" },
  { id: "play", name: "Marcador, tiempo o letras", of: "game" },
  { id: "again", name: "Repetición" },
  { id: "ads", name: "Publicidad" },
  { id: "mic", name: "Silenciar un sonido", of: "mic" },
  { id: "record", name: "Grabar" },
  { id: "pilot", name: "Automático" },
  { id: "wait", name: "Esperar" },
  { id: "link", name: "Llamar a otro programa" },
];

export interface Way { name: string; kind: string; n?: number }

/** The ways of doing a deed; the first is the usual one. */
export function waysOf(s: State, step: Step): Way[] {
  switch (step.do) {
    case "take":
    case "go": return [{ name: "Fundiendo", kind: "" }, { name: "Cortando", kind: "cut" }];
    case "graphic": return [{ name: "Alternar", kind: "" }, { name: "Mostrar", kind: "show" }, { name: "Ocultar", kind: "hide" }];
    case "mic": return [{ name: "Alternar", kind: "" }, { name: "Encender", kind: "on" }, { name: "Silenciar", kind: "off" }];
    case "pilot": return [{ name: "Cambio de escenas", kind: "cameras" }, { name: "Cámaras del ATEM", kind: "mixer" }, { name: "Escenas y ATEM", kind: "both" }, { name: "Canal", kind: "channel" }];
    case "play": {
      const g = s.graphics.find((x) => x.id === step.id);
      if (g?.kind === "words") return [{ name: "Página siguiente", kind: "turn", n: 1 }, { name: "Página anterior", kind: "turn", n: -1 }, { name: "Primera página", kind: "page", n: 0 }];
      if (g?.kind === "timer") return [{ name: "Echar a andar", kind: "clock", n: 1 }, { name: "Parar", kind: "clock", n: 0 }];
      if (!g?.score) return [];
      const by = sportOf(g.score.sport).by;
      const side = (kind: string, name: string) => by.map((n) => ({ name: `+${n} ${name}`, kind, n }));
      return [...side("home", g.score.home.name || "Local"), ...side("away", g.score.away.name || "Visita"), { name: "Correr el tiempo", kind: "clock", n: 1 }, { name: "Parar el tiempo", kind: "clock", n: 0 }];
    }
    default: return [];
  }
}

export const wayId = (w: { kind?: string; n?: number }) => `${w.kind ?? ""}:${w.n ?? 0}`;

/** What a step does, in words. */
export function describe(s: State, x: Step): string {
  const way = waysOf(s, x).find((w) => wayId(w) === wayId(x))?.name ?? "";
  const gone = "algo que ya no está";
  switch (x.do) {
    case "take": return `${x.kind === "cut" ? "Corta" : "Funde"} a ${s.takes.find((t) => t.id === x.id)?.name ?? gone}`;
    case "go": return x.kind === "cut" ? "Corta a la previa" : "Funde a la previa";
    case "graphic": return `${x.kind === "show" ? "Muestra" : x.kind === "hide" ? "Oculta" : "Muestra u oculta"} ${s.graphics.find((g) => g.id === x.id)?.name ?? gone}`;
    case "play": return `${s.graphics.find((g) => g.id === x.id)?.name ?? gone}: ${way.toLowerCase()}`;
    case "again": return "Pasa la repetición";
    case "ads": return "Pasa la publicidad";
    case "mic": return `${x.kind === "on" ? "Enciende" : x.kind === "off" ? "Silencia" : "Enciende o silencia"} ${s.mics.find((m) => m.id === x.id)?.name ?? gone}`;
    case "record": return "Graba o termina de grabar";
    case "pilot": return `Automático: ${way.toLowerCase()}`;
    case "wait": return `Espera ${((x.n ?? 0) / 10).toLocaleString("es")} s`;
    default: return x.kind === "reel" ? "Muestra u oculta en ReelStore" : x.url?.includes("/do/scene/") ? "Pone una escena de ReelStore" : "Llama a otro programa";
  }
}
