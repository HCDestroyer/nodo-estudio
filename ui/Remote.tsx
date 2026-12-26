import { useState } from "react";
import { Button } from "@heroui/react";
import { X } from "lucide-react";
import { act, type State, type Take } from "./api";
import { HealthLine, Since } from "./Header";
import { GraphicSwitches } from "./graphics/Switches";
import { Buttons } from "./Buttons";
import { MixerPanel } from "./Mixer";
import { AutoBar } from "./auto/AutoBar";
import { PrompterBar, PrompterScreen } from "./Prompter";
import { ReplayBar } from "./Replay";
import { ScoreControls } from "./ScoreControls";
import { useCell } from "./sheet";
import { WordsControls } from "./WordsControls";
import { say } from "./words";

function Tile({ s, t, i }: { s: State; t: Take; i: number }) {
  const canvas = useCell(i);
  const air = t.id === s.program;
  const ready = t.id === s.preview && !air;
  const ring = air ? "0 0 0 3px var(--air)" : ready ? "0 0 0 3px var(--accent)" : "0 0 0 1px var(--border)";
  return (
    <Button variant="ghost" className="big-button block h-auto w-full overflow-hidden rounded-[10px] bg-[#181b20] p-0 text-left" style={{ boxShadow: ring }} aria-pressed={ready} onPress={() => { if (!air) act("prepare", { id: t.id }).catch(say); }}>
      <canvas ref={canvas} width={320} height={180} className="block aspect-video w-full bg-black" />
      <span className="flex min-h-10 items-center gap-2 px-2.5 text-sm"><span className="min-w-0 flex-1 break-words">{t.name}</span>{air || ready ? <span className={`text-xs font-semibold ${air ? "text-[var(--air-text)]" : "text-[var(--accent)]"}`}>{air ? (s.air ? "Al aire" : "Programa") : "Previa"}</span> : null}</span>
    </Button>
  );
}

/** The studio in a phone: the program, the takes and the two buttons, under the thumb. */
export function Remote({ s }: { s: State }) {
  const at = s.takes.findIndex((t) => t.id === s.program);
  const canvas = useCell(at < 0 ? s.takes.length : at);
  const same = s.preview === s.program;
  const [reading, setReading] = useState(false);
  if (reading) return <div className="relative h-full"><PrompterScreen s={s} /><Button isIconOnly variant="secondary" className="absolute bottom-4 right-4 size-12 opacity-60" aria-label="Volver al mando" onPress={() => setReading(false)}><X size={20} aria-hidden /></Button></div>;
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <header className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-3">
        <h1 className="min-w-0 break-words font-semibold">{s.name}</h1>
        {s.air ? <strong className="font-semibold text-[var(--air-text)]">Al aire <Since at={s.air.since} /></strong> : <span className="text-sm text-[var(--muted)]">Fuera del aire</span>}
      </header>
      <main className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-4 pb-4">
        <div className="shrink-0 p-0.5" style={{ background: "var(--air)" }}><canvas ref={canvas} width={640} height={360} className="mx-auto block aspect-video w-full bg-black" /></div>
        {s.air ? <HealthLine s={{ ...s, output: { ...s.output, kbps: s.air.kbps } }} /> : null}
        <AutoBar s={s} />
        <div className="grid grid-cols-[repeat(auto-fill,minmax(9.5rem,1fr))] gap-3">{s.takes.map((t, i) => <Tile key={t.id} s={s} t={t} i={i} />)}</div>
        <Buttons s={s} phone />
        <ScoreControls s={s} />
        <WordsControls s={s} />
        {s.prompter.show ? <><PrompterBar s={s} phone /><Button variant="secondary" className="min-h-12 shrink-0" onPress={() => setReading(true)}>Apuntador en toda la pantalla</Button></> : null}
        <ReplayBar s={s} phone />
        <MixerPanel s={s} />
        <GraphicSwitches s={s} />
      </main>
      <footer className="grid shrink-0 grid-cols-2 gap-3 border-t border-[var(--separator)] p-4 pb-[max(1rem,env(safe-area-inset-bottom))]">
        <Button variant="secondary" className="big-button min-h-16 w-full rounded-xl text-lg font-semibold" isDisabled={same} onPress={() => act("go", { cut: true }).catch(say)}>Cortar</Button>
        <Button className="big-button min-h-16 w-full rounded-xl text-lg font-bold" isDisabled={same} onPress={() => act("go").catch(say)}>Fundir</Button>
      </footer>
    </div>
  );
}
