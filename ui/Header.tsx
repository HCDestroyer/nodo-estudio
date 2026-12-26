import { useEffect, useState } from "react";
import { Button } from "@heroui/react";
import { AlertTriangle, Check, ChevronDown, Circle } from "lucide-react";
import { act, type State } from "./api";
import { Ask } from "./Dialog";
import { Panels } from "./Panels";
import { clock, health, say } from "./words";

export type View = "live" | "graphics" | "auto" | "output" | "add" | "review";

/** Seconds since a moment, going on by themselves. */
export function Since({ at }: { at: number }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 500);
    return () => clearInterval(t);
  }, []);
  return <span className="tabular-nums">{clock(now / 1000 - at)}</span>;
}

export function Mark() {
  return <img src="./favicon.svg" alt="" width={28} height={28} />;
}

export function HealthLine({ s }: { s: State }) {
  const h = health(s);
  const Icon = h.tone === "good" ? Check : AlertTriangle;
  const tone = h.tone === "good" ? "text-[var(--accent)]" : h.tone === "warn" ? "text-[var(--amber)]" : "text-[var(--air-text)]";
  return (
    <p role="status" className="flex min-w-0 items-center gap-2 text-sm text-[var(--muted)]" data-testid="health" data-tone={h.tone}>
      <Icon size={16} aria-hidden className={`shrink-0 ${tone}`} />
      <span className="min-w-0">{h.text}</span>
    </p>
  );
}

export function Header({ s, view, onView }: { s: State; view: View; onView: (v: View) => void }) {
  const [asking, setAsking] = useState(false);
  const [busy, setBusy] = useState(false);
  const [panels, setPanels] = useState(false);
  const run = (what: string) => {
    setBusy(true);
    act(what).catch(say).finally(() => setBusy(false));
  };
  const tab = (v: View, label: string, on: boolean) => (
    <Button variant={on ? "secondary" : "ghost"} aria-current={on ? "page" : undefined} onPress={() => onView(v)}>{label}</Button>
  );
  return (
    <header className="flex shrink-0 flex-wrap items-center gap-x-5 gap-y-2 border-b border-[var(--separator)] px-5 py-2.5">
      <div className="flex min-w-0 items-center gap-2.5"><Mark /><h1 className="min-w-0 text-base font-semibold"><Button variant="ghost" className="big-button min-h-11 px-2 py-1 text-left text-base font-semibold" aria-label={`Panel ${s.name}: abrir otro o crear uno`} onPress={() => setPanels(true)} data-testid="panels"><span className="min-w-0 break-words">{s.name}</span><ChevronDown size={16} aria-hidden className="shrink-0" /></Button></h1></div>
      <nav aria-label="Secciones" className="flex min-w-0 flex-wrap gap-1">
        {tab("live", "En vivo", view === "live" || view === "add")}
        {tab("graphics", "Gráficos", view === "graphics")}
        {tab("auto", "Automático", view === "auto")}
        {tab("output", "Destino y ajustes", view === "output" || view === "review")}
      </nav>
      <div className="flex min-w-0 flex-1 basis-56 justify-end">
        {!s.output.address && !s.air && !s.saveError && !s.nodo?.closing && s.late <= 5 ? <Button variant="ghost" onPress={() => onView("output")} data-testid="no-destination"><AlertTriangle size={16} aria-hidden className="text-[var(--amber)]" />Elegir a dónde sale</Button> : <HealthLine s={s} />}
      </div>
      <Button variant="secondary" isDisabled={busy || s.recording?.ending} onPress={() => run(s.recording ? "stopRecording" : "startRecording")} data-testid="record">
        <Circle size={14} aria-hidden className={s.recording ? "fill-[var(--air)] text-[var(--air)]" : ""} />
        {s.recording ? <span>Detener grabación <Since at={s.recording.since} /></span> : "Grabar"}
      </Button>
      {s.air ? (
        <div className="flex items-center gap-4">
          <strong className="font-semibold text-[var(--air-text)]">Al aire <Since at={s.air.since} /></strong>
          <Button className="bg-[#cf2a2e] text-white" isDisabled={s.air.ending} onPress={() => setAsking(true)} data-testid="end">{s.air.ending ? "Terminando" : "Terminar"}</Button>
        </div>
      ) : (
        <Button onPress={() => { onView("review"); act("check").catch(say); }} data-testid="to-air">Salir al aire</Button>
      )}
      <Panels s={s} open={panels} onClose={() => setPanels(false)} />
      <Ask open={asking} onClose={() => setAsking(false)} title="¿Terminar la transmisión?" yes="Terminar" danger onYes={() => run("stopAir")}>
        <p>Quien la esté viendo dejará de recibirla.{s.recording ? " La grabación sigue hasta que la detengas." : ""}</p>
      </Ask>
    </header>
  );
}
