import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Button } from "@heroui/react";
import { Cable, CircleDot, CirclePause, Cpu, Film, Gpu, HardDrive, Hourglass, MemoryStick, Network, PackageX, Radio, Smartphone, Timer, Upload, Wifi, type LucideIcon } from "lucide-react";
import { stats, type State, type Stats } from "./api";
import { groups, type Figure, type Group, type Tone } from "./figures";
import { coverMonitors, underMonitors } from "./Monitors";

const ICONS: Record<string, LucideIcon> = {
  cpu: Cpu, "own-cpu": Cpu, memory: MemoryStick, "own-memory": MemoryStick, gpu: Gpu, "own-gpu": Gpu, disk: HardDrive, fps: Film, late: Hourglass,
  wifi: Wifi, cable: Cable, mobile: Smartphone, queue: Timer, time: Radio, rate: Upload, lost: PackageX, links: Network, delay: Timer, file: CircleDot, idle: CirclePause,
};
const TONE: Record<Tone, string> = { "": "", warn: "text-[var(--amber)]", bad: "text-[var(--air-text)]" };
const WORD: Record<Tone, string> = { "": "", warn: "Atención", bad: "Mal" };

/** One of the three parts: an icon and its numbers. The whole of it comes out over it with the mouse, or stays with a click. */
function Part({ g, held, onHold }: { g: Group; held: boolean; onHold: (on: boolean) => void }) {
  const [over, setOver] = useState(false);
  const [room, setRoom] = useState(0);
  const box = useRef<HTMLElement>(null);
  const card = useRef<HTMLDivElement>(null);
  const open = over || held;
  const many = g.figures.length > 6;
  // The monitors are drawn above the page. The mouse alone never makes them step aside: the air has to be seen.
  const hidden = open && room < 0;
  useLayoutEffect(() => {
    if (open && box.current && card.current) setRoom(box.current.getBoundingClientRect().top - underMonitors() - card.current.offsetHeight - 8);
    if (!open) setRoom(0);
  }, [open, g.figures.length]);
  useEffect(() => (held && hidden ? coverMonitors() : undefined), [held, hidden]);
  useEffect(() => {
    if (!held) return;
    const key = (e: KeyboardEvent) => { if (e.key === "Escape") onHold(false); };
    const away = (e: PointerEvent) => { if (!box.current?.contains(e.target as Node)) onHold(false); };
    addEventListener("keydown", key);
    addEventListener("pointerdown", away);
    return () => { removeEventListener("keydown", key); removeEventListener("pointerdown", away); };
  }, [held, onHold]);
  return (
    <section ref={box} aria-label={g.name} className="relative min-w-0" onPointerEnter={(e) => { if (e.pointerType === "mouse") setOver(true); }} onPointerLeave={() => setOver(false)} data-testid={`group-${g.id}`}>
      {open ? (
        <div ref={card} id={`stats-${g.id}`} className={`stats-card ${many ? "stats-wide" : ""} absolute bottom-full z-30 pb-2 ${hidden && !held ? "invisible" : ""}`} data-testid={`card-${g.id}`}>
          <div className="rounded-2xl border border-[var(--border)] bg-[var(--overlay)] max-h-[60vh] overflow-y-auto p-4 shadow-xl">
            <h2 className="pb-3 text-sm font-semibold">{g.name}</h2>
            <dl className={many ? "gap-x-8 [&>div]:mb-2.5 [&>div]:break-inside-avoid sm:columns-2" : "flex flex-col gap-2.5"}>
              {g.figures.map((f) => (
                <div key={f.id} className="flex items-start gap-2.5 text-sm" data-testid={`stat-${f.id}`} data-tone={f.tone}>
                  <Pic f={f} />
                  <dt className="min-w-0 flex-1">{f.name}{f.more ? <span className="block text-xs text-[var(--muted)]">{f.more}</span> : null}</dt>
                  <dd className={`font-semibold tabular-nums ${TONE[f.tone]}`}>{f.tone ? <span className="sr-only">{WORD[f.tone]}: </span> : null}{f.value}</dd>
                </div>
              ))}
            </dl>
          </div>
        </div>
      ) : null}
      <Button size="sm" variant="ghost" className="big-button min-h-8 max-w-full flex-wrap justify-start gap-x-3.5 gap-y-0.5 px-2 py-1 text-xs font-medium" aria-expanded={open} aria-controls={open ? `stats-${g.id}` : undefined} onPress={() => onHold(!held)} data-testid={`stats-${g.id}`}>
        <span className="font-normal text-[var(--muted)]">{g.short}</span>
        {g.figures.filter((f) => f.brief || f.tone).map((f) => (
          <span key={f.id} className={`flex items-center gap-1.5 tabular-nums ${TONE[f.tone]}`} data-testid={`brief-${f.id}`} data-tone={f.tone}>
            <Pic f={f} /><span className="sr-only">{f.name}</span>{f.value}
          </span>
        ))}
      </Button>
    </section>
  );
}

function Pic({ f }: { f: Figure }) {
  const Icon = ICONS[f.kind ?? f.id] ?? CircleDot;
  return <Icon size={14} aria-hidden className={`shrink-0 ${TONE[f.tone] || "text-[var(--muted)]"}`} />;
}

/** Only numbers: how the computer, this program and the air are doing. It asks for them while it is on screen. */
export function StatsBar({ s }: { s: State }) {
  const [n, setN] = useState<Stats | null>(null);
  const [now, setNow] = useState(Date.now());
  const [held, setHeld] = useState("");
  useEffect(() => {
    let last = 0;
    let busy = false;
    const look = () => {
      setNow(Date.now());
      if (document.hidden || busy || Date.now() - last < 1900) return;
      last = Date.now();
      busy = true;
      stats().then(setN, () => setN(null)).finally(() => { busy = false; });
    };
    look();
    const t = setInterval(look, 1000);
    return () => clearInterval(t);
  }, []);
  return (
    <footer aria-label="Estadísticas" className="relative flex shrink-0 flex-wrap items-center justify-between gap-x-4 border-t border-[var(--separator)] px-3 py-0.5" data-testid="stats">
      {groups(s, n, now).map((g) => <Part key={g.id} g={g} held={held === g.id} onHold={(on) => setHeld(on ? g.id : "")} />)}
    </footer>
  );
}
