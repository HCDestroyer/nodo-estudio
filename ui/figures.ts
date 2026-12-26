import type { Network, State, Stats } from "./api";
import { clock, mbit, num } from "./words";

export type Tone = "" | "warn" | "bad";
/** The bar has only the brief ones and those that go wrong; the rest come out with the mouse or a click. */
export interface Figure { id: string; name: string; value: string; more?: string; tone: Tone; brief?: boolean; kind?: string }
export interface Group { id: string; name: string; short: string; figures: Figure[] }

const level = (v: number, warn: number, bad: number): Tone => (v >= bad ? "bad" : v >= warn ? "warn" : "");
const percent = (v: number) => `${num(v, 0)} %`;
const gigas = (mb: number) => (mb < 1000 ? `${num(mb, 0)} MB` : `${num(mb / 1024)} GB`);

/** The numbers of the bar: the computer, this program and what it sends, each one with its own. */
export function groups(s: State, n: Stats | null, now: number): Group[] {
  const all = n?.ready ? n.machine.all : null;
  const own = n?.ready ? n.machine.own : null;
  const pc: Figure[] = [
    { id: "cpu", brief: true, name: "Procesador", value: all ? percent(all.cpu) : "–", tone: all ? level(all.cpu, 80, 93) : "" },
    { id: "memory", brief: true, name: "Memoria", value: n && all ? percent((all.mb * 100) / n.machine.totalMB) : "–", more: n && all ? `${num(all.mb / 1024)} de ${num(n.machine.totalMB / 1024, 0)} GB` : undefined, tone: n && all ? level((all.mb * 100) / n.machine.totalMB, 88, 95) : "" },
  ];
  if (all && all.gpu >= 0) pc.push({ id: "gpu", brief: true, name: "Tarjeta de video", value: percent(all.gpu), tone: s.late > 0 ? level(all.gpu, 85, 95) : "" });
  pc.push({ id: "disk", name: "Disco libre", value: `${num(s.freeGB, 0)} GB`, more: n && n.recLeft >= 0 ? `Alcanza para ${n.recLeft < 1 ? "menos de 1 h" : `${num(n.recLeft, 0)} h`} de grabación` : undefined, tone: s.freeGB < 2 ? "bad" : s.freeGB < 10 ? "warn" : "" });

  const want = s.output.fps;
  const app: Figure[] = [
    { id: "own-cpu", brief: true, name: "Procesador", value: own ? percent(own.cpu) : "–", tone: "" },
    { id: "own-memory", brief: true, name: "Memoria", value: own ? gigas(own.mb) : "–", tone: "" },
  ];
  if (own && own.gpu >= 0) app.push({ id: "own-gpu", name: "Tarjeta de video", value: percent(own.gpu), tone: "" });
  app.push(
    { id: "fps", brief: true, name: "Cuadros por segundo", value: n?.fps ? num(n.fps, 0) : "–", more: `De ${want}`, tone: n?.fps && !s.restart ? (n.fps < want * 0.8 ? "bad" : n.fps < want * 0.95 ? "warn" : "") : "" },
    { id: "late", name: "Cuadros atrasados", value: `${num(s.late)} %`, more: "Los que no se dibujaron a tiempo", tone: level(s.late, 1, 5) },
  );

  const a = s.air;
  const air: Figure[] = [];
  if (a) {
    air.push(
      { id: "time", brief: true, name: "Al aire", value: clock(now / 1000 - a.since), tone: "" },
      { id: "rate", brief: true, name: "Envía", value: a.broken ? "nada" : mbit(a.mbps), more: a.kbps ? `Imagen a ${mbit(a.kbps / 1000)}` : undefined, tone: a.broken ? "bad" : "" },
      { id: "lost", brief: true, name: "Perdido", value: `${num(n?.lostPct ?? 0)} %`, tone: level(n?.lostPct ?? 0, 0.5, 3) },
    );
    if (a.many) {
      // By several connections (srtla): each one with its own numbers.
      const used = s.networks.filter((x) => x.on);
      const live = used.filter((x) => x.state === "live");
      air.push(
        { id: "links", name: "Conexiones enviando", value: `${live.length} de ${used.length}`, tone: live.length ? "" : "bad" },
        { id: "queue", name: "Espera por falta de internet", value: `${num(a.behindSec)} s`, tone: level(a.behindSec, 0.5, 1.5) },
      );
      used.forEach((x, i) => air.push({
        id: `link-${x.id}`, kind: x.kind, name: x.name, brief: i < 4, ...link(x),
      }));
    }
  }
  if (s.recording) air.push({ id: "file", brief: true, name: "Grabación", value: clock(now / 1000 - s.recording.since), more: n && n.recMB >= 1 ? gigas(n.recMB) : undefined, tone: "" });
  if (!air.length) air.push({ id: "idle", brief: true, name: "Estado", value: "Fuera del aire", tone: "" });
  return [{ id: "pc", name: "Computadora", short: "PC", figures: pc }, { id: "app", name: "Nodo Estudio", short: "App", figures: app }, { id: "air", name: "Transmisión", short: "Aire", figures: air }];
}

/** How a connection goes. One that is ready and sends nothing is waiting for its turn: that is no fault. */
function link(x: Network): Pick<Figure, "value" | "more" | "tone"> {
  if (x.state === "live") {
    return { value: mbit(x.mbps), more: `${num(x.share, 0)} % de la señal, demora ${num(x.rttMs, 0)} ms, pierde ${num(x.loss)} %, lleva ${gigas(x.mb)}`, tone: level(x.loss, 3, 10) };
  }
  if (x.state === "idle") return { value: "en reserva", more: x.rttMs ? `Demora ${num(x.rttMs, 0)} ms` : undefined, tone: "" };
  if (x.state === "connecting") return { value: "conectando", tone: "" };
  return { value: "sin respuesta", tone: "bad" };
}
