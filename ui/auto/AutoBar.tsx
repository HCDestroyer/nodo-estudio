import { useEffect, useState } from "react";
import { Button } from "@heroui/react";
import { Camera, Combine, Megaphone, Play, Repeat, SkipForward, Square } from "lucide-react";
import { act, type State } from "../api";
import { clock, say } from "../words";
import type { Cameras } from "./types";

function Left({ to }: { to: number }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 250);
    return () => clearInterval(t);
  }, []);
  return <span className="tabular-nums">{clock(Math.ceil(Math.max(0, to - now) / 1000))}</span>;
}

const hourOf = (at: number) => new Date(at * 1000).toLocaleTimeString("es", { hour: "2-digit", minute: "2-digit", hour12: false });

const ready = (c: Cameras) => (c.way === "voice" ? c.voices.length + (c.wide || c.wideInput ? 1 : 0) > 1 : c.steps.length > 1);
const called = (c: Cameras, what: string) => `${what} ${c.way === "beat" ? "con la música" : c.way === "voice" ? "según quién habla" : "por tiempo"}`;

/** The cameras of the ATEM that change by themselves: it goes on at the same time as the scenes or the channel. */
function DeskBar({ s }: { s: State }) {
  const d = s.deskPilot;
  if (!d) return null;
  const name = (id: number) => s.mixer?.inputs.find((i) => i.id === id)?.name ?? "";
  const run = (kind: string) => () => void act("deskPilot", { kind }).catch(say);
  return (
    <section aria-label="ATEM automático" className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-xl bg-[var(--surface)] px-4 py-3" data-testid="desk-bar">
      <div className="min-w-0 flex-1 basis-64 text-sm" role="status">
        <strong className="font-semibold">{called(s.auto.mixer, "ATEM")}</strong>
        {d.wait ? <span className="text-[var(--amber)]">. El ATEM no responde.</span> : d.held ? <span className="text-[var(--amber)]">. En pausa: cambiaste a mano.</span> : (
          <span className="text-[var(--muted)]">
            {name(d.input) ? <>. {name(d.input)}{d.ends ? <>, quedan <Left to={d.ends} /></> : null}</> : null}
            {name(d.next) ? <>. Sigue {name(d.next)}</> : null}
          </span>
        )}
      </div>
      <div className="flex flex-wrap gap-2">
        {d.held ? <Button onPress={run("go")}><Play size={17} aria-hidden />Seguir</Button> : <Button variant="secondary" isDisabled={d.wait} onPress={run("next")}><SkipForward size={17} aria-hidden />Siguiente</Button>}
        <Button variant="secondary" onPress={run("off")} data-testid="desk-pilot-off"><Square size={15} aria-hidden />Detener</Button>
      </div>
    </section>
  );
}

/** What the studio does by itself, now and next, and the buttons to stop it or to start it. */
export function AutoBar({ s, onOpen }: { s: State; onOpen?: () => void }) {
  const p = s.pilot;
  const c = p?.mode === "both" ? s.auto.both : s.auto.cameras;
  const cameras = ready(s.auto.cameras);
  const desk = Boolean(s.mixer) && ready(s.auto.mixer) && !s.deskPilot;
  const both = Boolean(s.mixer) && ready(s.auto.both);
  const channel = s.auto.channel.lists.some((l) => l.items.length);
  const ads = s.auto.ads.items.length > 0;
  const camera = (input: number) => s.mixer?.inputs.find((i) => i.id === input)?.name ?? "";
  const name = (take: string, file: string, input = 0) => camera(input) || s.takes.find((t) => t.id === take)?.name || file;
  const run = (what: string, more?: Record<string, unknown>) => () => void act(what, more).catch(say);
  const pause = ads ? <Button variant="secondary" onPress={run("playAds", { on: true })} data-testid="ads-now"><Megaphone size={17} aria-hidden />Publicidad</Button> : null;
  if (!p) {
    if (!cameras && !desk && !both && !channel && !ads) return <DeskBar s={s} />;
    return (
      <>
      <DeskBar s={s} />
      <section aria-label="Automático" className="flex flex-wrap items-center gap-3" data-testid="auto-bar">
        {cameras ? <Button variant="secondary" onPress={run("pilot", { kind: "cameras" })} data-testid="cameras-on"><Repeat size={17} aria-hidden />{called(s.auto.cameras, "Escenas")}</Button> : null}
        {desk ? <Button variant="secondary" onPress={run("deskPilot", { kind: "on" })} data-testid="mixer-pilot-on"><Camera size={17} aria-hidden />{called(s.auto.mixer, "ATEM")}</Button> : null}
        {both ? <Button variant="secondary" onPress={run("pilot", { kind: "both" })} data-testid="both-on"><Combine size={17} aria-hidden />{called(s.auto.both, "Escenas y ATEM")}</Button> : null}
        {channel ? <Button variant="secondary" onPress={run("pilot", { kind: "channel" })} data-testid="channel-on"><Play size={17} aria-hidden />Poner el canal</Button> : null}
        {pause}
      </section>
      </>
    );
  }
  const what = p.ads ? "Publicidad" : p.mode === "channel" ? `Canal${p.list ? `: ${p.list}` : ""}` : called(c, p.mode === "both" ? "Escenas y ATEM" : "Escenas");
  const next = name(p.nextTake, p.next, p.nextInput);
  const now = name(p.take, p.name, p.input);
  return (
    <>
    <DeskBar s={s} />
    <section aria-label="Automático" className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-xl bg-[var(--surface)] px-4 py-3" data-testid="auto-bar">
      <div className="min-w-0 flex-1 basis-64 text-sm" role="status">
        <strong className="font-semibold">{what}</strong>
        {p.held ? <span className="text-[var(--amber)]">. En pausa: cambiaste a mano.</span> : (
          <span className="text-[var(--muted)]">
            {now ? <>. {now}{p.ends ? <>, quedan <Left to={p.ends} /></> : null}</> : p.mode === "channel" ? ". En espera" : null}
            {next ? <>. Sigue {next}</> : null}
          </span>
        )}
        {p.block ? <span className="block text-[var(--muted)]">Próximo horario: {hourOf(p.block)}</span> : null}
        {p.skipped ? <span className="block text-[var(--amber)]">No se pudo pasar «{p.skipped}». Revisa que el archivo siga en su carpeta.</span> : null}
      </div>
      <div className="flex flex-wrap gap-2">
        {p.held ? <Button onPress={run("pilotOn")} data-testid="pilot-on"><Play size={17} aria-hidden />Seguir</Button> : null}
        {p.ads ? <Button variant="secondary" onPress={run("playAds", { on: false })} data-testid="ads-off">Terminar publicidad</Button> : pause}
        {!p.held ? <Button variant="secondary" onPress={run("pilotNext")} data-testid="pilot-next"><SkipForward size={17} aria-hidden />Siguiente</Button> : null}
        {p.mode ? <Button variant="secondary" onPress={run("pilot", { kind: "" })} data-testid="pilot-off"><Square size={15} aria-hidden />Detener</Button> : null}
        {onOpen ? <Button variant="ghost" onPress={onOpen}>Ajustar</Button> : null}
      </div>
    </section>
    </>
  );
}
