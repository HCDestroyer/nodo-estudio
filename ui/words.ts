import { toast } from "@heroui/react";
import type { Check, NodoTarget, State } from "./api";

export const num = (v: number, digits = 1) => v.toLocaleString("es", { minimumFractionDigits: digits, maximumFractionDigits: digits });
export const mbit = (v: number) => `${num(v)} Mbit/s`;

export function clock(seconds: number): string {
  const s = Math.max(0, Math.floor(seconds));
  const two = (n: number) => String(n).padStart(2, "0");
  const h = Math.floor(s / 3600);
  return `${h ? `${h}:` : ""}${two(Math.floor(s / 60) % 60)}:${two(s % 60)}`;
}

const ERRORS: Record<string, string> = {
  "on air": "Está al aire: pasa antes a otra escena.",
  "not found": "Ya no está. Puede que lo hayan quitado o movido.",
  full: "Ya no caben más. Quita uno para agregar otro.",
  file: "Ese archivo no sirve o está dañado. Usa imágenes PNG, JPG, GIF o WebP y videos MP4, WebM, MOV, MKV, AVI o TS.",
  "too long": "Dura demasiado para ir sobre la imagen: el máximo es de 10 minutos. Agrégalo como escena.",
  moving: "Esa imagen se mueve y como escena no se vería. Agrégala en Gráficos, donde sí se mueve.",
  invalid: "Falta algún dato o no es válido.",
  "cannot open": "No se pudo abrir. Mira si otro programa lo está usando.",
  address: "Esa dirección no es válida. Cópiala completa: empieza con srtla://, srt://, rtmp://, udp:// u otra de las que se admiten.",
  "srtla in": "Las señales por varias conexiones (srtla) las recibe un servidor Nodo. Pon aquí la dirección SRT o HLS con que él entrega esa señal.",
  reel: "Ese no es un enlace de control de ReelStore. Es el que lleva /c/ en medio.",
  "link silent": "El otro programa no contesta. Revisa que esté abierto y la dirección.",
  "link refused": "El otro programa no aceptó la orden. Puede que el enlace haya cambiado.",
  "too big": "Esa imagen es demasiado grande: el máximo es de 16 384 píxeles por lado. Redúcela y agrégala otra vez.",
  empty: "Todavía no hay nada que pasar. Agrégalo en Automático.",
  busy: "Ya está en uso.",
  "no ears": "Elige primero en qué audífonos escuchar.",
  memory: "No hay memoria libre para tanto. Elige menos cámaras o menos segundos.",
  "no connection": "Esta computadora no está en ninguna red.",
  "no mixer": "El ATEM no está conectado.",
  "nodo gone": "El panel quitó este estudio. Pide otro enlace.",
  "nodo code": "El enlace venció o ya se usó. Pide otro en el panel.",
  "nodo silent": "El servidor no contesta. Revisa el enlace y el internet.",
  "nodo wait": "Demasiados intentos. Espera un minuto.",
  "nodo on": "Está en vivo: apágalo antes de quitarlo.",
  lost: "Nodo Estudio no responde.",
};
export const wordsFor = (e: unknown) => ERRORS[e instanceof Error ? e.message : String(e)] ?? "No se pudo hacer. Inténtalo otra vez.";
export const say = (e: unknown) => {
  if (!(e instanceof Error && e.message === "stopped")) toast.danger(wordsFor(e)); // that one, the person asked for
};
export const tell = (text: string) => void toast.success(text);

const WHY: Record<string, string> = {
  password: "El servidor no acepta la clave de la dirección.",
  refused: "El servidor no acepta esta señal.",
  name: "No se encuentra el servidor: revisa la dirección o el internet.",
  silent: "El servidor no contesta.",
  cut: "Se cortó la conexión con el servidor.",
};

const TARGET: Record<string, string> = { busy: "En uso por otra transmisión", waiting: "Esperando la señal", connecting: "Conectando", live: "En vivo", retrying: "Reintentando" };
const TARGET_WHY: Record<string, string> = {
  rejected: "La plataforma no aceptó el envío: revisa su clave en el panel.", unreachable: "La plataforma no responde.", dns: "No se encuentra ese servidor.", dropped: "La plataforma cortó la conexión.",
};

/** How a destination is, in a line and in a word. */
export function targetWords(t: NodoTarget): { text: string; short: string; bad: boolean } {
  if (t.off) return { text: "Apagado", short: "Apagado", bad: false };
  const short = TARGET[t.state] ?? "Listo";
  const bad = t.state === "retrying" || t.state === "busy";
  return { text: t.error && t.state !== "live" ? `${short}. ${TARGET_WHY[t.error] ?? ""}`.trim() : short, short, bad };
}

export interface Health { tone: "good" | "warn" | "bad"; text: string }

/** One line that says whether something needs care, and what. */
export function health(s: State): Health {
  const a = s.air;
  if (a?.ending) return { tone: "good", text: "Terminando de enviar" };
  if (a?.broken) return { tone: "bad", text: `${WHY[a.why] ?? "La señal no está llegando."} Reintentando.` };
  if (s.late > 5) return { tone: "warn", text: s.output.light ? "Esta computadora no alcanza a dibujar todo: cierra otros programas" : "Esta computadora no alcanza a dibujar todo: usa el modo ligero, en Destino y ajustes" };
  if (a) {
    const live = s.networks.filter((n) => n.on && n.state === "live").length;
    if (!a.mbps) return { tone: "warn", text: "Conectando con el servidor" };
    if (a.kbps < s.output.kbps * 0.7) return { tone: "warn", text: `Internet justo: la calidad bajó a ${mbit(a.kbps / 1000)}` };
    const n = s.nodo;
    if (n?.trouble && n.opening) return { tone: "warn", text: "El servidor no contesta: los destinos siguen cerrados" };
    if (n && !n.alone && n.targets.length && n.targets.every((t) => t.off)) return { tone: "warn", text: "No hay ningún destino encendido" };
    const down = n?.targets.find((t) => targetWords(t).bad);
    if (down) return { tone: "warn", text: `${down.name}: ${targetWords(down).short.toLowerCase()}` };
    return { tone: "good", text: `Todo bien: ${mbit(a.mbps)}${a.many ? ` por ${live === 1 ? "1 conexión" : `${live} conexiones`}` : ""}` };
  }
  if (s.nodo?.closing) return { tone: "warn", text: "Los destinos siguen abiertos: el servidor no contesta" };
  if (s.saveError) return { tone: "warn", text: "No se pueden guardar los cambios en este disco" };
  if (!s.output.address) return { tone: "warn", text: "Falta decir a dónde sale" };
  return { tone: "good", text: "Listo para salir" };
}

const plural = (n: number, one: string, many: string) => (n === 1 ? `1 ${one}` : `${num(n, 0)} ${many}`);
export const list = (names: string[]) => (names.length < 2 ? names.join("") : `${names.slice(0, -1).join(", ")} y ${names.at(-1)}`);

/** What each check found, in words, and what to do about it. */
export function checkWords(c: Check, s: State): { title: string; text: string; fix?: "live" | "output" | "sound" | "add" } {
  const names = list((c.about ?? []).map((id) => s.takes.find((t) => t.id === id)?.name ?? s.mics.find((m) => m.id === id)?.name ?? "").filter(Boolean));
  const v = c.value ?? 0;
  const busy = c.state === "busy";
  switch (c.id) {
    case "cameras":
      if (c.why === "none") return { title: "Escenas", text: "Solo está la pantalla de espera.", fix: "add" };
      return { title: "Escenas", text: c.why === "dark" ? `Sin imagen: ${names}.` : `${plural(v, "escena", "escenas")} con imagen.`, fix: c.why ? "live" : undefined };
    case "sound":
      if (c.why === "none") return { title: "Sonido", text: "No hay ningún sonido encendido.", fix: "sound" };
      if (c.why === "silent") return { title: "Sonido", text: "No se ha oído nada en los últimos segundos. Habla al micrófono y revisa otra vez.", fix: "live" };
      if (c.why === "gone") return { title: "Sonido", text: `No llega el sonido de ${names}. Apágalo y enciéndelo, o revisa su cable.`, fix: "sound" };
      if (c.why === "loud") return { title: "Sonido", text: `Demasiado fuerte, se oirá distorsionado: ${names}.`, fix: "live" };
      return { title: "Sonido", text: "Se oye bien." };
    case "server":
      if (busy) return { title: "Destino", text: "Llamando al servidor." };
      if (c.why === "none") return { title: "Destino", text: "Falta elegir a dónde sale.", fix: "output" };
      if (c.why === "address") return { title: "Destino", text: "La dirección no es válida.", fix: "output" };
      if (c.why === "unknown") return { title: "Destino", text: "Este servidor solo contesta al salir al aire: no se puede comprobar antes." };
      if (c.why === "mute") return { title: "Destino", text: "Por UDP y RTP nadie contesta: revisa en el otro equipo que llegue." };
      if (c.state === "bad") return { title: "Destino", text: "El servidor no contesta. Revisa la dirección y el internet.", fix: "output" };
      return { title: "Destino", text: `El servidor contesta. Sale en ${s.output.height}p a ${s.output.fps} cuadros.` };
    case "connections":
      if (busy) return { title: "Conexiones", text: "Midiendo cuánto dan." };
      if (c.why === "none") return { title: "Conexiones", text: "No hay ninguna conexión encendida.", fix: "output" };
      if (c.why === "tight") return { title: "Conexiones", text: `Dan ${mbit(v)}, justo para la calidad elegida. Agrega otra o baja la calidad.`, fix: "output" };
      if (c.why === "unknown") return { title: "Conexiones", text: `${plural(v, "conexión lista", "conexiones listas")}.` };
      return { title: "Conexiones", text: `Dan ${mbit(v)} entre todas: hay de sobra.` };
    case "platforms":
      if (c.why === "gone") return { title: "Plataformas", text: "El panel quitó este estudio: los destinos no se abrirán.", fix: "output" };
      if (c.why === "silent") return { title: "Plataformas", text: "El servidor no contesta: los destinos se abrirán cuando vuelva.", fix: "output" };
      if (c.why === "none") return { title: "Plataformas", text: "No hay ningún destino encendido.", fix: "output" };
      if (c.why === "alone") return { title: "Plataformas", text: "Los destinos se encienden desde el panel." };
      return { title: "Plataformas", text: `Se abre${v === 1 ? "" : "n"} ${plural(v, "destino", "destinos")}: «${s.nodo?.title || s.nodo?.name || ""}».` };
    case "mixer": return { title: "Sonido del ATEM", text: "Todas sus entradas están apagadas: no manda ningún sonido.", fix: "live" };
    case "power": return { title: "Batería", text: `Está sin cargador, al ${num(v)} %. Conéctalo antes de salir.` };
    case "updates": return { title: "Windows", text: "Tiene una actualización esperando reiniciar. Reinicia antes del programa, o pausa las actualizaciones." };
    case "data": return { title: "Datos", text: "Windows puede usar tus conexiones para descargar actualizaciones. Enciende «Conexión de uso medido» en sus propiedades." };
    case "card":
      if (c.why === "processor") return { title: "Tarjeta de video", text: "No hay una que comprima video: lo hará el procesador." };
      if (c.why === "busy") return { title: "Tarjeta de video", text: "Está muy ocupada. Cierra otros programas o usa 720p." };
      return { title: "Tarjeta de video", text: "Lista y con margen." };
    default:
      if (c.why === "off") return { title: "Grabación", text: "No se grabará al salir al aire.", fix: "output" };
      if (c.why === "full") return { title: "Grabación", text: "El disco está lleno: no se podrá grabar.", fix: "output" };
      return { title: "Grabación", text: `Caben unas ${num(v)} horas más.`, fix: c.why === "tight" ? "output" : undefined };
  }
}
