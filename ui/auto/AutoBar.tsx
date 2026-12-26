import { useEffect, useState } from "react";
import { Button } from "@heroui/react";
import { Megaphone, Play, Repeat, SkipForward, Square } from "lucide-react";
import { act, type State } from "../api";
import { clock, say } from "../words";

function Left({ to }: { to: number }) {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 250);
    return () => clearInterval(t);
  }, []);
  return <span className="tabular-nums">{clock(Math.ceil(Math.max(0, to - now) / 1000))}</span>;
}

const hourOf = (at: number) => new Date(at * 1000).toLocaleTimeString("es", { hour: "2-digit", minute: "2-digit", hour12: false });

/** What the studio does by itself, now and next, and the buttons to stop it or to start it. */
export function AutoBar({ s, onOpen }: { s: State; onOpen?: () => void }) {
  const p = s.pilot;
  const c = s.auto.cameras;
  const cameras = c.way === "voice" ? c.voices.length + (c.wide ? 1 : 0) > 1 : c.steps.length > 1;
  const channel = s.auto.channel.lists.some((l) => l.items.length);
  const ads = s.auto.ads.items.length > 0;
  const name = (take: string, file: string) => s.takes.find((t) => t.id === take)?.name ?? file;
  const run = (what: string, more?: Record<string, unknown>) => () => void act(what, more).catch(say);
  const pause = ads ? <Button variant="secondary" onPress={run("playAds", { on: true })} data-testid="ads-now"><Megaphone size={17} aria-hidden />Publicidad</Button> : null;
  if (!p) {
    if (!cameras && !channel && !ads) return null;
    return (
      <section aria-label="Automático" className="flex flex-wrap items-center gap-3" data-testid="auto-bar">
        {cameras ? <Button variant="secondary" onPress={run("pilot", { kind: "cameras" })} data-testid="cameras-on"><Repeat size={17} aria-hidden />{c.way === "beat" ? "Cámaras con la música" : c.way === "voice" ? "Seguir a quien habla" : "Cambiar cámaras solo"}</Button> : null}
        {channel ? <Button variant="secondary" onPress={run("pilot", { kind: "channel" })} data-testid="channel-on"><Play size={17} aria-hidden />Poner el canal</Button> : null}
        {pause}
      </section>
    );
  }
  const what = p.ads ? "Publicidad" : p.mode === "channel" ? `Canal${p.list ? `: ${p.list}` : ""}` : c.way === "beat" ? "Cámaras con la música" : c.way === "voice" ? "La cámara sigue a quien habla" : "Cambio de cámaras";
  const next = name(p.nextTake, p.next);
  const now = name(p.take, p.name);
  return (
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
  );
}
