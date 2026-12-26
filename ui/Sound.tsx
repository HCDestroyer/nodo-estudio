import { useEffect, useRef, useState } from "react";
import { Button, Label, Slider, Spinner } from "@heroui/react";
import { Headphones, Trash2, Volume2, VolumeX } from "lucide-react";
import { act, devices, onLevels, type Device, type Mic, type State, type Take } from "./api";
import { Ask, Dialog } from "./Dialog";
import { EarsButton, EarsDialog, EarsHeld, type EarsFor } from "./Ears";
import { GraphicSwitches } from "./graphics/Switches";
import { say } from "./words";

const FLOOR = -60;
/** The takes that can bring sound of their own. */
const WITH_SOUND = new Set(["camera", "phone", "window", "video", "web", "stream"]);

/** The meter of a sound, drawn without React: it moves up to ten times a second, and its number, which nobody could read so fast, three. */
export function Meter({ id, off }: { id: string; off?: boolean }) {
  const cover = useRef<HTMLDivElement>(null);
  const words = useRef<HTMLSpanElement>(null);
  useEffect(() => {
    let shown = FLOOR;
    let read = 0;
    let last = performance.now();
    let bar = "";
    let text = "";
    return onLevels((l) => {
      const now = performance.now();
      const v = off ? FLOOR : l[id] ?? FLOOR;
      shown = Math.max(v, shown - Math.min(12, (now - last) * 0.03)); // it falls slowly, to be read
      const b = `scaleX(${(1 - Math.min(1, Math.max(0, 1 - shown / FLOOR))).toFixed(3)})`;
      if (cover.current && b !== bar) cover.current.style.transform = bar = b;
      last = now;
      if (now - read < 290) return;
      read = now;
      const w = off ? "Silenciado" : shown <= FLOOR ? "−∞ dB" : `${Math.round(shown) > 0 ? "+" : shown < -0.5 ? "−" : ""}${Math.abs(Math.round(shown))} dB`;
      if (words.current && w !== text) words.current.textContent = text = w;
    });
  }, [id, off]);
  return (
    <>
      <span ref={words} className="shrink-0 text-right tabular-nums text-[var(--muted)]" />
      <div className="vu basis-full" aria-hidden><div ref={cover} /></div>
    </>
  );
}

interface Channel { id: string; name: string; note?: string; volume: number; muted: boolean; listen?: boolean; set: (c: { volume?: number; muted?: boolean }) => void; remove: () => void; take?: boolean }

function Row({ c, onListen, onRemove }: { c: Channel; onListen: () => void; onRemove: () => void }) {
  const [volume, setVolume] = useState(c.volume);
  const moving = useRef(false);
  const sent = useRef(0);
  useEffect(() => { if (!moving.current) setVolume(c.volume); }, [c.volume]);
  const send = (v: number, last: boolean) => {
    moving.current = !last;
    setVolume(v);
    if (!last && performance.now() - sent.current < 80) return;
    sent.current = performance.now();
    c.set({ volume: v });
  };
  const one = (v: number | number[]) => (Array.isArray(v) ? v[0] ?? 0 : v);
  return (
    <li className="flex min-w-0 flex-col gap-1.5" data-testid="channel" data-name={c.name}>
      <div className="flex flex-wrap items-baseline justify-between gap-x-2 gap-y-1.5 text-sm">
        <span className="min-w-0 flex-1 break-words">{c.name}{c.note ? <span className="block text-xs text-[var(--muted)]">{c.note}</span> : null}</span>
        <Meter id={c.id} off={c.muted && !c.listen} />
      </div>
      <div className="flex items-center gap-1.5">
        <Slider value={volume} minValue={0} maxValue={100} onChange={(v) => send(one(v), false)} onChangeEnd={(v) => send(one(v), true)} aria-label={`Volumen: ${c.name}`} className="fader min-w-0 flex-1 pr-2">
          <Slider.Track><Slider.Fill /><Slider.Thumb /></Slider.Track>
        </Slider>
        <Button isIconOnly variant="ghost" className={`size-11 shrink-0 ${c.listen ? "bg-[var(--accent)] text-black" : ""}`} aria-pressed={Boolean(c.listen)} aria-label={`${c.listen ? "Dejar de escuchar" : "Escuchar"} ${c.name}`} onPress={onListen} data-testid="listen"><Headphones size={19} aria-hidden /></Button>
        <Button isIconOnly className={`size-11 shrink-0 ${c.muted ? "bg-[var(--foreground)] text-black" : "bg-[var(--default)] text-[var(--foreground)]"}`} aria-pressed={c.muted} aria-label={`${c.muted ? "Activar" : "Silenciar"} ${c.name}`} onPress={() => c.set({ muted: !c.muted })}>
          {c.muted ? <VolumeX size={20} aria-hidden /> : <Volume2 size={20} aria-hidden />}
        </Button>
        <Button isIconOnly variant="ghost" className="size-11 shrink-0" aria-label={`Quitar ${c.name}`} onPress={onRemove} data-testid="sound-remove"><Trash2 size={18} aria-hidden /></Button>
      </div>
    </li>
  );
}

export function Sound({ s, onGraphics, choosing, onChoose }: { s: State; onGraphics: () => void; choosing: boolean; onChoose: (open: boolean) => void }) {
  const [ears, setEars] = useState<EarsFor>(null);
  const [leaving, setLeaving] = useState<Channel | null>(null);
  const listen = (c: Channel) => (s.ears.device ? void act("listen", { id: c.id, on: !c.listen }).catch(say) : setEars({ id: c.id }));
  const ofMic = (m: Mic): Channel => ({ ...m, remove: () => void act("removeMic", { id: m.id }).catch(say), set: (c) => void act("changeMic", { mic: { ...m, ...c } }).catch(say) });
  const program = s.takes.find((t) => t.id === s.program);
  const onAir = (t: Take) => t === program || Boolean(program?.parts?.includes(t.id));
  const ofTake = (t: Take): Channel => ({ id: t.id, name: t.name, take: true, listen: t.listen, remove: () => void act("changeTake", { take: { ...t, sound: false } }).catch(say), note: onAir(t) ? undefined : "Se oye cuando pasa al aire", volume: t.volume, muted: t.muted, set: (c) => void act("changeTake", { take: { ...t, ...c } }).catch(say) });
  const channels = [...s.mics.map(ofMic), ...s.takes.filter((t) => t.sound).map(ofTake)];
  return (
    <section aria-labelledby="sound" className="flex min-w-0 flex-[1_1_20rem] flex-col gap-4 rounded-2xl bg-[var(--surface)] p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="sound" className="text-base font-semibold">Sonido</h2>
        <div className="flex flex-wrap gap-2">
          <EarsButton s={s} onOpen={() => setEars({})} />
          <Button variant="secondary" onPress={() => onChoose(true)} data-testid="equipment">Elegir sonido</Button>
        </div>
      </div>
      <EarsHeld s={s} onOpen={() => setEars({})} />
      {channels.length ? <ul className="flex flex-col gap-4">{channels.map((c) => <Row key={c.id} c={c} onListen={() => listen(c)} onRemove={() => setLeaving(c)} />)}</ul> : <p className="text-sm text-[var(--muted)]">Aún no se oye nada.</p>}
      <div className="flex flex-col gap-2.5 border-t border-[var(--border)] pt-3.5">
        <div className="flex flex-wrap items-center justify-between gap-2"><h2 className="text-base font-semibold">Gráficos en pantalla</h2><Button variant="secondary" onPress={onGraphics} data-testid="to-graphics">Cambiar</Button></div>
        <GraphicSwitches s={s} />
        {s.takes.length > 1 && s.graphics.some((g) => g.on && g.follow) && !s.takes.some((t) => t.title || Object.values(t.mixer?.names ?? {}).some((n) => n.title)) ? <p className="text-sm text-[var(--muted)]">Escribe el nombre en los ajustes de cada escena, y saldrá con ella.</p> : null}
      </div>
      <Equipment s={s} open={choosing} onClose={() => onChoose(false)} />
      <EarsDialog s={s} what={ears} onClose={() => setEars(null)} />
      <Ask open={leaving !== null} onClose={() => setLeaving(null)} title={`Quitar el sonido de ${leaving?.name ?? ""}`} yes="Quitar" danger onYes={() => leaving?.remove()}>
        <p className="text-sm">{leaving?.take ? "La escena se queda, pero ya no se oye." : "Deja de oírse en el programa."} Puedes volver a agregarlo en «Elegir sonido».</p>
      </Ask>
    </section>
  );
}

/** Which microphones and desks are open, and how late each one goes to match the picture. */
function Equipment({ s, open, onClose }: { s: State; open: boolean; onClose: () => void }) {
  const [found, setFound] = useState<{ mics: Device[]; speakers: Device[] } | null>(null);
  useEffect(() => {
    if (!open) return;
    setFound(null);
    devices().then(setFound).catch(say);
  }, [open]);
  const mute = s.takes.filter((t) => WITH_SOUND.has(t.kind) && !t.sound);
  const free = (list: Device[], system: boolean) => list.filter((d) => !s.mics.some((m) => m.device === d.id && Boolean(m.system) === system));
  const add = (d: Device, system: boolean) => act("addMic", { mic: { name: system ? "Esta computadora" : d.name, device: d.id, system } }).catch(say);
  const row = (d: Device, system: boolean) => (
    <li key={d.id} className="flex items-center gap-3 py-2.5"><span className="min-w-0 flex-1 break-words text-sm">{d.name}</span><Button size="sm" variant="secondary" onPress={() => add(d, system)} aria-label={`Agregar ${d.name}`}>Agregar</Button></li>
  );
  return (
    <Dialog open={open} onClose={onClose} title="Equipos de sonido" footer={<Button onPress={onClose}>Listo</Button>}>
      <div className="flex flex-col gap-6">
        {s.mics.length ? (
          <div>
            <h3 className="font-semibold">En uso</h3>
            <ul className="divide-y divide-[var(--separator)]">
              {s.mics.map((m) => (
                <li key={m.id} className="flex flex-col gap-3 py-3">
                  <div className="flex items-center gap-3">
                    <span className="min-w-0 flex-1 break-words text-sm">{m.name}</span>
                    <Button isIconOnly variant="ghost" aria-label={`Quitar ${m.name}`} onPress={() => act("removeMic", { id: m.id }).catch(say)}><Trash2 size={18} aria-hidden /></Button>
                  </div>
                  <Slider defaultValue={m.delayMs} minValue={0} maxValue={500} step={10} onChangeEnd={(v) => act("changeMic", { mic: { ...m, delayMs: Array.isArray(v) ? v[0] ?? 0 : v } }).catch(say)} className="w-full">
                    <Label className="text-[13px] font-normal text-[var(--muted)]">Atrasar, si la voz va antes que la imagen</Label>
                    <Slider.Output className="text-[13px] tabular-nums">{({ state }) => `${state.values[0]} ms`}</Slider.Output>
                    <Slider.Track><Slider.Fill /><Slider.Thumb /></Slider.Track>
                  </Slider>
                </li>
              ))}
            </ul>
          </div>
        ) : null}
        {found ? (
          <>
            <div><h3 className="font-semibold">Micrófonos y consolas</h3>{free(found.mics, false).length ? <ul className="divide-y divide-[var(--separator)]">{free(found.mics, false).map((d) => row(d, false))}</ul> : <p className="pt-2 text-sm text-[var(--muted)]">No hay más conectados.</p>}</div>
            {mute.length ? (
              <div>
                <h3 className="font-semibold">El sonido de las escenas</h3>
                <ul className="divide-y divide-[var(--separator)]">
                  {mute.map((t) => <li key={t.id} className="flex items-center gap-3 py-2.5"><span className="min-w-0 flex-1 break-words text-sm">{t.name}</span><Button size="sm" variant="secondary" onPress={() => void act("changeTake", { take: { ...t, sound: true } }).catch(say)} aria-label={`Agregar el sonido de ${t.name}`}>Agregar</Button></li>)}
                </ul>
              </div>
            ) : null}
            <div><h3 className="font-semibold">Lo que suena en esta computadora</h3>{free(found.speakers, true).length ? <ul className="divide-y divide-[var(--separator)]">{free(found.speakers, true).map((d) => row(d, true))}</ul> : <p className="pt-2 text-sm text-[var(--muted)]">Ya está todo agregado.</p>}</div>
          </>
        ) : <div className="flex items-center gap-3 text-sm"><Spinner size="sm" />Buscando equipos</div>}
      </div>
    </Dialog>
  );
}
