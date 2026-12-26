import { useEffect, useState } from "react";
import { Button, Checkbox, CheckboxGroup, Label } from "@heroui/react";
import { Check, Download, History, Play, RotateCcw, Settings2, Undo2 } from "lucide-react";
import { act, type ReplaySettings, type State } from "./api";
import { Dialog } from "./Dialog";
import { Toggle } from "./Fields";
import { Range } from "./graphics/Pieces";
import { clock, say, tell } from "./words";

const LASTS = [4, 8, 15];
const SPEEDS = [{ v: 100, name: "Normal" }, { v: 50, name: "Lenta" }, { v: 25, name: "Muy lenta" }];
const MOVES = new Set(["camera", "phone", "stream", "screen", "window", "video", "web", "mix"]);

const nameOf = (s: State, id: string) => (id === "program" ? "Programa" : s.takes.find((t) => t.id === id)?.name ?? "");

/** The source that a key or a button without a name repeats: what is on air, when it is kept, or the first that is. */
export function mainReplay(s: State): string {
  const held = s.replay.sources.filter((id) => (s.again.held[id] ?? 0) > 1);
  return held.find((id) => id === s.program) ?? held[0] ?? "";
}

function Left({ to }: { to: number }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 200);
    return () => clearInterval(t);
  }, []);
  return <span className="tabular-nums">{clock(Math.ceil(Math.max(0, to - now) / 1000))}</span>;
}

/** What is being repeated, and the way back: it is seen wherever the person is. */
export function ReplayNow({ s }: { s: State }) {
  const p = s.again.playing;
  if (!p) return null;
  return (
    <div className="flex flex-wrap items-center gap-3" role="status">
      <span className="min-w-0 flex-1 basis-48 text-sm"><strong className="font-semibold">Repitiendo {p.name}</strong><span className="text-[var(--muted)]">{p.ends ? <>. Vuelve en <Left to={p.ends} /></> : ". Preparando"}</span></span>
      <Button className="min-h-12" onPress={() => act("stopReplay").catch(say)} data-testid="replay-stop"><Undo2 size={18} aria-hidden />Volver ya</Button>
    </div>
  );
}

/** What just happened, seen again: a touch and it goes on air, slow if wanted, and comes back by itself. */
export function ReplayBar({ s, phone }: { s: State; phone?: boolean }) {
  const [setting, setSetting] = useState(false);
  const [mine, setMine] = useState({ last: s.replay.last, speed: s.replay.speed }); // each phone has its own
  const { last, speed } = phone ? mine : s.replay;
  const choose = (c: Partial<{ last: number; speed: number }>) => { if (phone) setMine({ ...mine, ...c }); else act("setReplay", { replay: { ...s.replay, ...c } }).catch(say); };
  if (!s.replay.on) {
    if (phone) return null;
    return (
      <section aria-label="Repetición" className="flex flex-col items-start gap-3 rounded-xl bg-[var(--surface)] p-4">
        <p className="text-sm text-[var(--muted)]">Guarda los últimos segundos de las cámaras que elijas y los pasa otra vez al aire, más lento si quieres. Al terminar vuelve solo.</p>
        <Button variant="secondary" onPress={() => setSetting(true)} data-testid="replay-setup"><History size={17} aria-hidden />Activar repetición</Button>
        {setting ? <Setup s={s} onClose={() => setSetting(false)} /> : null}
      </section>
    );
  }
  const clips = s.again.clips.slice(0, phone ? 4 : 8);
  return (
    <section aria-label="Repetición" className="flex flex-col gap-3 rounded-xl bg-[var(--surface)] p-4" data-testid="replay">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
        {phone ? <h2 className="min-w-0 flex-1 basis-40 text-base font-semibold">Repetición</h2> : null}
        <div className="flex flex-wrap gap-1" role="group" aria-label="Cuánto se repite">
          {LASTS.filter((v) => v <= s.replay.seconds).map((v) => <Button key={v} size="sm" variant={last === v ? "primary" : "secondary"} aria-pressed={last === v} className="min-h-10" onPress={() => choose({ last: v })}>{v} s</Button>)}
        </div>
        <div className="flex flex-wrap gap-1" role="group" aria-label="Velocidad">
          {SPEEDS.map((x) => <Button key={x.v} size="sm" variant={speed === x.v ? "primary" : "secondary"} aria-pressed={speed === x.v} className="min-h-10" onPress={() => choose({ speed: x.v })} data-testid={`speed-${x.v}`}>{x.name}</Button>)}
        </div>
        {phone ? null : <Button isIconOnly variant="ghost" className="size-10" aria-label="Ajustar la repetición" onPress={() => setSetting(true)} data-testid="replay-setup"><Settings2 size={18} aria-hidden /></Button>}
      </div>
      {phone ? <ReplayNow s={s} /> : null}
      <div className="grid grid-cols-[repeat(auto-fit,minmax(10rem,1fr))] gap-2">
        {s.replay.sources.map((id) => {
          const held = s.again.held[id] ?? 0;
          const bad = s.again.failed.includes(id);
          return (
            <Button key={id} variant="secondary" className="h-auto min-h-14 w-full flex-col items-start justify-center gap-0.5 whitespace-normal px-4 py-2 text-left" isDisabled={held < 2 || !!s.again.busy} onPress={() => act("again", { id, last, speed }).catch(say)} data-testid="again" data-id={id}>
              <span className="flex w-full min-w-0 items-center gap-2 font-semibold"><RotateCcw size={16} aria-hidden className="shrink-0" /><span className="min-w-0 truncate" title={nameOf(s, id)}>{nameOf(s, id)}</span></span>
              <span className={`text-[13px] font-normal ${bad ? "text-[var(--amber)]" : "text-[var(--muted)]"}`}>{s.again.busy === id ? "Preparando" : bad ? "Esta computadora no da para más" : held >= s.replay.seconds ? `Últimos ${s.replay.seconds} s listos` : `Guardando: ${held} de ${s.replay.seconds} s`}</span>
            </Button>
          );
        })}
      </div>
      {clips.length ? (
        <ul className="flex flex-col divide-y divide-[var(--separator)]" aria-label="Repeticiones de hoy">
          {clips.map((c) => (
            <li key={c.id} className="flex flex-wrap items-center gap-2 py-1.5" data-testid="clip">
              <span className="min-w-0 flex-1 basis-32 break-words text-sm">{c.name} <span className="text-[var(--muted)]">{new Date(c.at * 1000).toLocaleTimeString("es", { hour: "2-digit", minute: "2-digit", second: "2-digit", hour12: false })}</span></span>
              <Button size="sm" variant="ghost" className="min-h-10" onPress={() => act("playClip", { id: c.id, last, speed }).catch(say)}><Play size={16} aria-hidden />Pasar otra vez</Button>
              {phone ? null : <Button size="sm" variant="ghost" className="min-h-10" isDisabled={c.kept} onPress={() => act("keepClip", { id: c.id }).then(() => tell("Quedó en la carpeta de tus grabaciones."), say)} data-testid="clip-keep">{c.kept ? <Check size={16} aria-hidden /> : <Download size={16} aria-hidden />}{c.kept ? "Guardada" : "Guardar"}</Button>}
            </li>
          ))}
        </ul>
      ) : null}
      {setting ? <Setup s={s} onClose={() => setSetting(false)} /> : null}
    </section>
  );
}

function Setup({ s, onClose }: { s: State; onClose: () => void }) {
  const [r, setR] = useState<ReplaySettings>({ ...s.replay, on: true });
  const moving = s.takes.filter((t) => MOVES.has(t.kind));
  const memory = Math.round((r.sources.length * r.seconds * 1.5 * 11) / 10);
  const save = (x: ReplaySettings) => act("setReplay", { replay: x }).then(onClose, say);
  return (
    <Dialog open onClose={onClose} title="Repetición" footer={(
      <>
        {s.replay.on ? <Button variant="secondary" onPress={() => save({ ...r, on: false })} data-testid="replay-off">Apagar</Button> : <Button variant="secondary" onPress={onClose}>Volver</Button>}
        <Button isDisabled={!r.sources.length} onPress={() => save({ ...r, on: true })} data-testid="replay-save">{s.replay.on ? "Guardar" : "Encender"}</Button>
      </>
    )}>
      <div className="flex flex-col gap-5">
        <p className="text-sm text-[var(--muted)]">El estudio guarda en memoria los últimos segundos de lo que elijas. Tocas su botón y sale al aire; al terminar, vuelve solo a la cámara.</p>
        <CheckboxGroup value={r.sources} onChange={(v) => setR({ ...r, sources: v as string[] })} className="flex flex-col gap-1">
          <Label>Qué se puede repetir <span className="font-normal text-[var(--muted)]">(hasta {s.again.most})</span></Label>
          {[{ id: "program", name: "Programa: lo que estaba al aire" }, ...moving].map((t) => (
            <Checkbox key={t.id} value={t.id} className="mt-0" isDisabled={r.sources.length >= s.again.most && !r.sources.includes(t.id)} data-testid="replay-source">
              <Checkbox.Content className="flex min-h-11 items-center gap-3"><Checkbox.Control><Checkbox.Indicator /></Checkbox.Control><span className="min-w-0 break-words">{t.name}</span></Checkbox.Content>
            </Checkbox>
          ))}
        </CheckboxGroup>
        <Range label="Cuánto se guarda de cada una" value={r.seconds} min={10} max={60} step={5} unit={(v) => `${v} s`} onChange={(seconds) => setR({ ...r, seconds })} />
        <Toggle label="Poner «REPETICIÓN» sobre la imagen" on={r.tag} onChange={(tag) => setR({ ...r, tag })} />
        <p className="text-sm text-[var(--muted)]">Usa unos {memory} MB de memoria.{s.output.fps < 60 ? " La cámara lenta se ve más suave si el programa va a 60 cuadros (Destino y ajustes) y la cámara también." : ""} Se repite sin sonido. Con el teclado: R repite la que está al aire.</p>
      </div>
    </Dialog>
  );
}
