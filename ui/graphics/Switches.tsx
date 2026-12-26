import { Button, ToggleButton } from "@heroui/react";
import { act, type State } from "../api";
import { say } from "../words";

/** Turns on and off what goes over the picture. */
export function GraphicSwitches({ s }: { s: State }) {
  if (!s.graphics.length) return <p className="text-sm text-[var(--muted)]">Agrega un logo, un tercio inferior o publicidad en Gráficos.</p>;
  return (
    <div className="flex flex-wrap items-center gap-2" data-testid="switches">
      {s.warming ? <p role="status" className="w-full text-sm text-[var(--muted)]">Preparando los gráficos: salen en unos segundos.</p> : null}
      {s.graphics.map((g) => (
        <ToggleButton key={g.id} isDisabled={s.noWeb} isSelected={g.on} onChange={(on) => act("showGraphic", { id: g.id, on }).catch(say)} className={`h-auto min-h-11 max-w-full whitespace-normal break-words px-3.5 py-2 text-left ${g.on ? "bg-[var(--foreground)] text-black" : ""}`}>{g.name}</ToggleButton>
      ))}
    </div>
  );
}

/** The same, as a panel of the screen. */
export function GraphicsPanel({ s, onGraphics }: { s: State; onGraphics: () => void }) {
  return (
    <section aria-label="Gráficos en pantalla" className="flex min-w-0 flex-col gap-2.5 rounded-2xl bg-[var(--surface)] p-4">
      <div className="flex flex-wrap items-center justify-between gap-2"><h2 className="text-base font-semibold">Gráficos en pantalla</h2><Button variant="secondary" onPress={onGraphics} data-testid="to-graphics">Cambiar</Button></div>
      <GraphicSwitches s={s} />
      {s.takes.length > 1 && s.graphics.some((g) => g.on && g.follow) && !s.takes.some((t) => t.title || Object.values(t.mixer?.names ?? {}).some((n) => n.title)) ? <p className="text-sm text-[var(--muted)]">Escribe el nombre en los ajustes de cada escena, y saldrá con ella.</p> : null}
    </section>
  );
}
