import { ToggleButton } from "@heroui/react";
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
