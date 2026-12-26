import { DESIGNS, fromDesign } from "./graphics/designs";
import type { Graphic, GraphicKind } from "./graphics/Graphic";
import { fresh } from "./graphics/styles";

/** What a new panel begins with (as Setup in estudio/prompter.go). */
export interface Setup { graphics: Graphic[]; replay: boolean; prompter: boolean; way: "" | "beat" | "voice" }
export interface Mode { id: string; name: string; about: string; then: string; make: () => Setup }

const names = (style = "barra"): Graphic => ({ ...fresh("lower", style), name: "Nombre de la escena", follow: true, on: true });
const one = (kind: GraphicKind, style: string | undefined, c: Partial<Graphic>): Graphic => ({ ...fresh(kind, style), ...c });
const design = (id: string, name: string): Graphic[] => DESIGNS.filter((d) => d.id === id).map((d) => ({ ...fromDesign(d), name }));
const base: Setup = { graphics: [], replay: false, prompter: false, way: "" };
const soon = (): Graphic => one("timer", "libre", { name: "Cuenta regresiva", title: "Empezamos en" });

/** Prepared panels. Each one turns on only what it uses. */
export const MODES: Mode[] = [
  { id: "deportes", name: "Deportes", about: "Marcador, tiempo, repetición y publicidad en L", then: "Escribe los equipos en Gráficos. Para que la cámara lenta se vea suave, pon 60 cuadros en Destino y ajustes.",
    make: () => ({ ...base, replay: true, graphics: [one("score", "barra", { name: "Marcador" }), ...design("l", "Publicidad en L"), names("corte"), soon()] }) },
  { id: "noticias", name: "Noticias", about: "Apuntador, titulares, avisos que corren y reloj", then: "Escribe el texto del apuntador y ábrelo en la pantalla que está frente a la cámara.",
    make: () => ({ ...base, prompter: true, graphics: [names("noticia"), one("ticker", "franja", { name: "Avisos", title: "Escribe aquí tus avisos", subtitle: "Última hora" }), one("clock", "caja", { name: "Reloj" }), ...design("two", "Dos a la vez")] }) },
  { id: "canal", name: "Canal", about: "Listas de videos a su hora, con reloj y avisos", then: "Arma tus listas y horarios en Automático.",
    make: () => ({ ...base, graphics: [one("clock", "libre", { name: "Reloj", on: true }), one("ticker", "linea", { name: "Avisos", title: "Escribe aquí tus avisos" }), ...design("l", "Publicidad en L")] }) },
  { id: "irl", name: "En la calle", about: "Teléfonos como cámaras y varias conexiones a la vez", then: "Agrega el teléfono como escena y enciende el mando para manejar todo desde la mano.",
    make: () => ({ ...base, graphics: [names("pildora"), one("clock", "libre", { name: "Reloj" }), soon()] }) },
  { id: "concierto", name: "Concierto", about: "Las cámaras cambian con la música, y la letra en pantalla", then: "Agrega tus cámaras y el sonido, y elígelas en Automático.",
    make: () => ({ ...base, way: "beat", graphics: [one("lower", "limpio", { name: "Canción", title: "Nombre de la canción", subtitle: "Artista", seconds: 10 }), one("words", "limpio", { name: "Letra", pages: ["Primera estrofa", "Segunda estrofa"] }), soon()] }) },
  { id: "entrevista", name: "Entrevista o podcast", about: "La cámara sigue a quien habla", then: "Agrega una cámara y un micrófono por persona, y únelos en Automático.",
    make: () => ({ ...base, way: "voice", graphics: [names("tarjeta"), one("words", "franja", { name: "Preguntas", pages: ["Primera pregunta", "Segunda pregunta"] })] }) },
  { id: "iglesia", name: "Iglesia o conferencia", about: "Letras y versículos página por página, y diapositivas", then: "Pega las letras en Gráficos. Las diapositivas se agregan como escena: captura la ventana de tu presentación.",
    make: () => ({ ...base, graphics: [one("words", "franja", { name: "Letras", pages: ["Primera estrofa", "Segunda estrofa"] }), one("words", "pantalla", { name: "Versículo", pages: ["Escribe aquí el versículo"] }), names("limpio"), ...design("two", "Presentación y cámara"), soon()] }) },
];
