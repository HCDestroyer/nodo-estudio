import { useState } from "react";
import { Button, ToggleButton } from "@heroui/react";
import { ChevronLeft, ChevronRight, List } from "lucide-react";
import { act, type State } from "./api";
import type { Graphic } from "./graphics/Graphic";
import { say } from "./words";

function One({ s, g }: { s: State; g: Graphic }) {
  const [all, setAll] = useState(false);
  const pages = g.pages ?? [];
  const at = g.page ?? 0;
  const go = (kind: string, n: number) => void act("play", { id: g.id, kind, n }).catch(say);
  return (
    <section aria-label={g.name} className="flex flex-col gap-3 rounded-xl bg-[var(--surface)] p-4" data-testid="words-bar">
      <div className="flex flex-wrap items-center gap-2">
        <h2 className="min-w-0 flex-1 basis-32 break-words text-base font-semibold">{g.name} <span className="font-normal tabular-nums text-[var(--muted)]">{at + 1} de {pages.length}</span></h2>
        <Button variant="ghost" className="min-h-10" aria-expanded={all} onPress={() => setAll(!all)}><List size={17} aria-hidden />Todas</Button>
        <ToggleButton isDisabled={s.noWeb} isSelected={g.on} onChange={(on) => act("showGraphic", { id: g.id, on }).catch(say)} className={`min-h-10 px-3.5 ${g.on ? "bg-[var(--foreground)] text-black" : ""}`}>{g.on ? "En pantalla" : "Mostrar"}</ToggleButton>
      </div>
      <p className="whitespace-pre-wrap break-words text-lg" data-testid="page-now">{pages[at]}</p>
      {pages[at + 1] ? <p className="whitespace-pre-wrap break-words text-sm text-[var(--muted)]">Sigue: {pages[at + 1]}</p> : null}
      <div className="grid grid-cols-2 gap-2">
        <Button variant="secondary" className="min-h-14 w-full" isDisabled={at === 0} onPress={() => go("turn", -1)}><ChevronLeft size={20} aria-hidden />Anterior</Button>
        <Button className="min-h-14 w-full" isDisabled={at >= pages.length - 1} onPress={() => go("turn", 1)} data-testid="page-next">Siguiente<ChevronRight size={20} aria-hidden /></Button>
      </div>
      {all ? <ol className="flex flex-col gap-1">{pages.map((p, i) => <li key={i}><Button variant={i === at ? "secondary" : "ghost"} className="h-auto min-h-11 w-full justify-start whitespace-pre-wrap break-words px-3 py-2 text-left font-normal" aria-pressed={i === at} onPress={() => go("page", i)}>{p}</Button></li>)}</ol> : null}
    </section>
  );
}

/** The words of songs, page by page. */
export const WordsControls = ({ s }: { s: State }) => s.graphics.filter((g) => g.kind === "words" && g.pages?.length).map((g) => <One key={g.id} s={s} g={g} />);
