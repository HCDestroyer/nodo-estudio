import { useEffect, useState } from "react";
import { Button, Spinner } from "@heroui/react";
import { Check, Headphones } from "lucide-react";
import { act, devices, type Device, type State } from "./api";
import { Dialog } from "./Dialog";
import { Toggle } from "./Fields";
import { say } from "./words";

/** What the dialog is open for: only to choose, or to listen to one sound as soon as it is chosen. */
export type EarsFor = { id?: string } | null;

/** The headphones: where the person listens. Nothing here changes the program. */
export function EarsDialog({ s, what, onClose }: { s: State; what: EarsFor; onClose: () => void }) {
  const open = what !== null;
  const [found, setFound] = useState<Device[] | null>(null);
  const [playing, setPlaying] = useState("");
  useEffect(() => {
    if (!open) return;
    setFound(null);
    devices().then((d) => {
      const same = (x: Device) => x.id.toLowerCase() === d.playing.toLowerCase();
      setPlaying(d.playing.toLowerCase());
      setFound(d.speakers.filter((x) => x.id !== "default").sort((a, b) => Number(same(b)) - Number(same(a))));
    }).catch(say);
  }, [open]);
  const choose = async (d: Device) => {
    try {
      await act("setEars", { ears: { ...s.ears, device: d.id, name: d.name } });
      if (what?.id) {
        await act("listen", { id: what.id, on: true });
        onClose();
      }
    } catch (e) {
      say(e);
    }
  };
  const gone = found && s.ears.device && !found.some((d) => d.id === s.ears.device);
  return (
    <Dialog open={open} onClose={onClose} title="Escuchar en los audífonos" footer={<Button onPress={onClose}>Listo</Button>}>
      <div className="flex flex-col gap-5" data-testid="ears">
        <p className="text-sm text-[var(--muted)]">Lo que escuches aquí no cambia lo que sale al aire. Usa audífonos: con bocinas, el micrófono volvería a tomar el sonido.</p>
        <div>
          <h3 className="font-semibold">Dónde escuchar</h3>
          {found ? (found.length ? (
            <ul className="divide-y divide-[var(--separator)]">
              {found.map((d) => (
                <li key={d.id} className="flex items-center gap-3 py-2.5">
                  <span className="min-w-0 flex-1 break-words text-sm">{d.name}{d.id.toLowerCase() === playing ? <span className="block text-xs text-[var(--muted)]">Donde suena esta computadora ahora</span> : null}</span>
                  {d.id === s.ears.device ? <span className="flex items-center gap-1.5 text-sm font-medium text-[var(--accent)]"><Check size={16} aria-hidden />En uso</span>
                    : <Button size="sm" variant="secondary" onPress={() => void choose(d)} aria-label={`Escuchar en ${d.name}`}>Elegir</Button>}
                </li>
              ))}
            </ul>
          ) : <p className="pt-2 text-sm text-[var(--muted)]">Esta computadora no tiene dónde reproducir sonido.</p>) : <div className="flex items-center gap-3 pt-2 text-sm"><Spinner size="sm" />Buscando equipos</div>}
          {gone ? <p role="alert" className="pt-2 text-sm text-[var(--warning)]">{s.ears.name} no está conectado.</p> : null}
        </div>
        {s.ears.device ? (
          <>
            <Toggle label="Escuchar todo lo que sale" help="Los micrófonos encendidos y la escena que está al aire." on={s.ears.program} onChange={(program) => void act("setEars", { ears: { ...s.ears, program } }).catch(say)} testId="ears-program" />
            <Button variant="secondary" className="self-start" onPress={() => void act("setEars", { ears: { device: "", name: "", program: false } }).catch(say)} data-testid="ears-off">Dejar de escuchar</Button>
          </>
        ) : null}
      </div>
    </Dialog>
  );
}

/** The button of the headphones, and why nothing is heard when it is so. */
export function EarsButton({ s, onOpen }: { s: State; onOpen: () => void }) {
  const on = s.ears.device !== "" && (s.ears.program || s.mics.some((m) => m.listen) || s.takes.some((t) => t.listen));
  return (
    <Button variant="secondary" onPress={onOpen} aria-pressed={on} className={on ? "text-[var(--accent)]" : ""} data-testid="ears-open"><Headphones size={18} aria-hidden />Audífonos</Button>
  );
}

export function EarsHeld({ s, onOpen }: { s: State; onOpen: () => void }) {
  if (!s.earsHeld) return null;
  return (
    <div role="alert" className="flex flex-col items-start gap-2 rounded-xl bg-[#2b2110] p-3 text-sm" data-testid="ears-held">
      <p>En los audífonos no se oye nada: «Lo que suena en esta computadora» ya los está tomando, y todo saldría doble al aire. Escucha en otro equipo, o quita esa entrada.</p>
      <Button size="sm" variant="secondary" onPress={onOpen}>Elegir otro</Button>
    </div>
  );
}
