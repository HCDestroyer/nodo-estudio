import { useState } from "react";
import { Button, ToggleButton } from "@heroui/react";
import { Minus, Pause, Pencil, Play, Plus, RotateCcw } from "lucide-react";
import { act, type State } from "./api";
import { Ask, Dialog } from "./Dialog";
import type { Graphic } from "./graphics/Graphic";
import { reads, skew, sportOf, type Score, type Sport, type Team } from "./graphics/game";
import { Time } from "./graphics/Score";
import { TimeField } from "./graphics/ScoreFields";
import { say } from "./words";

const play = (id: string, kind: string, n = 0, sec = -1) => void act("play", { id, kind, n, sec }).catch(say);

function Side({ g, t, side, sport, title }: { g: Graphic; t: Team; side: "home" | "away"; sport: Sport; title: string }) {
  const name = t.name || title;
  return (
    <div className="flex min-w-0 flex-1 basis-44 flex-col gap-2 rounded-xl bg-[var(--surface-secondary)] p-3" data-testid={`side-${side}`}>
      <div className="flex items-center gap-2"><span className="h-5 w-1.5 shrink-0 rounded-full" style={{ background: t.color }} /><strong className="min-w-0 flex-1 break-words font-semibold">{name}</strong><span className="text-3xl font-bold tabular-nums" data-testid="points">{t.points}</span></div>
      <div className="flex flex-wrap gap-2">
        {sport.by.map((n) => <Button key={n} className="min-h-12 min-w-14 flex-1 text-lg font-bold" aria-label={`Sumar ${n} a ${name}`} onPress={() => play(g.id, side, n)} data-testid={`plus-${n}`}>+{n}</Button>)}
        <Button variant="secondary" isIconOnly className="size-12" isDisabled={!t.points} aria-label={`Restar 1 a ${name}`} onPress={() => play(g.id, side, -1)} data-testid="minus"><Minus size={18} aria-hidden /></Button>
      </div>
      {sport.extra ? (
        <div className="flex items-center gap-1 text-sm">
          <span className="min-w-0 flex-1 text-[var(--muted)]">{sport.extra}</span>
          <Button isIconOnly variant="ghost" className="size-10" isDisabled={!t.extra} aria-label={`Quitar 1 a ${sport.extra.toLowerCase()} de ${name}`} onPress={() => play(g.id, `${side}Extra`, -1)}><Minus size={16} aria-hidden /></Button>
          <span className="min-w-6 text-center font-semibold tabular-nums">{t.extra}</span>
          <Button isIconOnly variant="ghost" className="size-10" aria-label={`Sumar 1 a ${sport.extra.toLowerCase()} de ${name}`} onPress={() => play(g.id, `${side}Extra`, 1)}><Plus size={16} aria-hidden /></Button>
        </div>
      ) : null}
    </div>
  );
}

function Clock({ g, label }: { g: Graphic; label: string }) {
  const [setting, setSetting] = useState<number | null>(null);
  const w = g.watch;
  if (!w) return null;
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="min-w-20 text-2xl font-bold tabular-nums" aria-label={label} data-testid="watch"><Time w={w} /></span>
      <Button variant={w.on ? "secondary" : "primary"} className="min-h-12" onPress={() => play(g.id, "clock", w.on ? 0 : 1)} data-testid="watch-run">{w.on ? <Pause size={18} aria-hidden /> : <Play size={18} aria-hidden />}{w.on ? "Parar" : "Correr"}</Button>
      <Button isIconOnly variant="ghost" className="size-11" aria-label="Poner el tiempo a mano" onPress={() => setSetting(reads(w, Date.now() + skew.ms))} data-testid="watch-set"><Pencil size={17} aria-hidden /></Button>
      {setting === null ? null : (
        <Dialog open onClose={() => setSetting(null)} title="Poner el tiempo" footer={<><Button variant="secondary" onPress={() => setSetting(null)}>Volver</Button><Button onPress={() => { play(g.id, "time", 0, setting); setSetting(null); }} data-testid="watch-save">Poner</Button></>}>
          <TimeField label="Minutos y segundos" value={setting} onChange={setSetting} testId="watch-time" />
        </Dialog>
      )}
    </div>
  );
}

function Game({ g, c }: { g: Graphic; c: Score }) {
  const [asking, setAsking] = useState(false);
  const sport = sportOf(c.sport);
  const start = (from: number) => (g.watch?.down ? g.watch.length : from);
  return (
    <>
      <div className="flex flex-wrap gap-3">
        <Side g={g} t={c.home} side="home" sport={sport} title="Local" />
        <Side g={g} t={c.away} side="away" sport={sport} title="Visita" />
      </div>
      <div className="flex flex-wrap items-center gap-x-5 gap-y-3">
        {c.timed ? <Clock g={g} label="Tiempo del partido" /> : null}
        <div className="flex flex-wrap gap-1" role="group" aria-label="Periodo">
          {sport.periods.map((p, i) => <Button key={p.short} size="sm" variant={i === c.period ? "primary" : "secondary"} aria-pressed={i === c.period} aria-label={p.name} className="min-h-10" onPress={() => { if (i !== c.period) play(g.id, "period", i, start(p.from)); }} data-testid="period">{p.short}</Button>)}
        </div>
        {sport.adds ? (
          <div className="flex items-center gap-1 text-sm">
            <span className="text-[var(--muted)]">Añadido</span>
            <Button isIconOnly variant="ghost" className="size-10" isDisabled={!c.added} aria-label="Un minuto menos" onPress={() => play(g.id, "added", -1)}><Minus size={16} aria-hidden /></Button>
            <span className="min-w-6 text-center font-semibold tabular-nums">+{c.added}</span>
            <Button isIconOnly variant="ghost" className="size-10" aria-label="Un minuto más" onPress={() => play(g.id, "added", 1)} data-testid="added"><Plus size={16} aria-hidden /></Button>
          </div>
        ) : null}
        <Button variant="ghost" className="min-h-10" onPress={() => setAsking(true)} data-testid="game-zero"><RotateCcw size={16} aria-hidden />Partido nuevo</Button>
      </div>
      <Ask open={asking} onClose={() => setAsking(false)} title="¿Poner todo en cero?" yes="Poner en cero" danger onYes={() => play(g.id, "zero", 0, start(0))}><p>Se borran los puntos y el tiempo. Los equipos se quedan.</p></Ask>
    </>
  );
}

/** The scoreboards and stopwatches of the library, under the hand of who keeps the score. */
export function ScoreControls({ s }: { s: State }) {
  const all = s.graphics.filter((g) => (g.kind === "score" && g.score) || g.kind === "timer");
  return all.map((g) => (
    <section key={g.id} aria-label={g.name} className="flex flex-col gap-3 rounded-xl bg-[var(--surface)] p-4" data-testid="game">
      <div className="flex flex-wrap items-center gap-3">
        <h2 className="min-w-0 flex-1 basis-32 break-words text-base font-semibold">{g.name}</h2>
        {g.kind === "timer" ? <><Clock g={g} label={g.name} /><Button variant="ghost" className="min-h-10" onPress={() => play(g.id, "time", 0, g.watch?.down ? g.watch.length : 0)}><RotateCcw size={16} aria-hidden />Desde el principio</Button></> : null}
        <ToggleButton isDisabled={s.noWeb} isSelected={g.on} onChange={(on) => act("showGraphic", { id: g.id, on }).catch(say)} className={`min-h-10 px-3.5 ${g.on ? "bg-[var(--foreground)] text-black" : ""}`} data-testid="game-show">{g.on ? "En pantalla" : "Mostrar"}</ToggleButton>
      </div>
      {g.score ? <Game g={g} c={g.score} /> : null}
    </section>
  ));
}
