import { useEffect, useRef, useState } from "react";
import { Button, SearchField } from "@heroui/react";
import { Ellipsis, LayoutDashboard, Plus, Smartphone, VideoOff } from "lucide-react";
import { act, type State, type Take } from "./api";
import { NodoLine } from "./Nodo";
import { Buttons } from "./Buttons";
import { MixerPanel, useTwice } from "./Mixer";
import { Monitors } from "./Monitors";
import { PrompterBar } from "./Prompter";
import { mainReplay, ReplayBar, ReplayNow } from "./Replay";
import { useCell } from "./sheet";
import { ScoreControls } from "./ScoreControls";
import { Sound } from "./Sound";
import { Arrange, Columns, Divider, PAD, TILE, useSpace, type Dock } from "./Workspace";
import type { DockId } from "./space";
import { GraphicsPanel } from "./graphics/Switches";
import { Start } from "./Start";
import { TakeEditor } from "./TakeEditor";
import type { View } from "./Header";
import { AutoBar } from "./auto/AutoBar";
import { groupsOf, plain } from "./groups";
import { WordsControls } from "./WordsControls";
import { say } from "./words";

function Tile({ s, t, i, n, onEdit }: { s: State; t: Take; i: number; n: number; onEdit: () => void }) {
  const canvas = useCell(i);
  const air = t.id === s.program;
  const ready = t.id === s.preview && !air;
  const dark = !s.has[t.id];
  const press = useTwice(() => { if (!air) act("prepare", { id: t.id }).catch(say); }, () => void act("go", { id: t.id }).catch(say));
  const ring = air ? "0 0 0 3px var(--air)" : ready ? "0 0 0 3px var(--accent)" : "0 0 0 1px var(--border)";
  return (
    <div className="relative overflow-hidden rounded-[10px] bg-[#181b20]" style={{ boxShadow: ring }} data-testid="take" data-id={t.id} data-name={t.name}>
      <Button variant="ghost" className="big-button relative block h-auto w-full rounded-none p-0" onPress={press} aria-pressed={ready} aria-label={`${t.name}${air ? ", al aire" : ready ? ", en previa" : ""}`}>
        <canvas ref={canvas} width={320} height={180} className="block aspect-video w-full bg-black" />
        {dark ? (
          <span className="absolute inset-0 flex flex-col items-center justify-center gap-1.5 bg-black/60 text-[13px] font-normal text-white">
            {t.kind === "phone" ? <Smartphone size={20} aria-hidden /> : <VideoOff size={20} aria-hidden />}
            {t.kind === "phone" ? "Esperando al teléfono" : t.kind === "stream" ? "Esperando la señal" : "Sin imagen"}
          </span>
        ) : null}
        {air || ready ? <span className={`absolute left-1.5 top-1.5 rounded-md bg-black/75 px-1.5 py-0.5 text-xs font-semibold ${air ? "text-[var(--air-text)]" : "text-[var(--accent)]"}`}>{air ? (s.air ? "Al aire" : "Programa") : "Previa"}</span> : null}
      </Button>
      <div className="flex min-h-10 items-center gap-2 pl-2.5 text-sm">
        {n < 9 ? <kbd className="rounded-[5px] bg-[var(--surface-tertiary)] px-1.5 py-0.5 font-sans text-xs font-semibold text-[#c9ced6]">{n + 1}</kbd> : null}
        <span className="min-w-0 flex-1 truncate py-1" title={t.name}>{t.name}</span>
        <Button isIconOnly variant="ghost" size="sm" className="size-10 shrink-0" aria-label={`Ajustar ${t.name}`} onPress={onEdit} data-testid="edit"><Ellipsis size={18} aria-hidden /></Button>
      </div>
    </div>
  );
}

export function Live({ s, onView }: { s: State; onView: (v: View) => void }) {
  const [editing, setEditing] = useState("");
  const [choosing, setChoosing] = useState(false);
  const { space, show, save } = useSpace(s);
  const [arranging, setArranging] = useState(false);
  const top = useRef<HTMLDivElement>(null);
  const from = useRef({ tall: 0, most: 0, now: space });
  from.current.now = space;
  const [group, setGroup] = useState("");
  const [words, setWords] = useState("");
  const groups = groupsOf(s.takes);
  const chosen = groups.includes(group) ? group : "";
  const seen = s.takes.filter((t) => (!chosen || t.group === chosen) && (!words.trim() || plain(`${t.name} ${t.group ?? ""}`).includes(plain(words.trim()))));
  const takes = useRef(seen); // the numbers are of those that are seen
  takes.current = seen;
  const now = useRef(s);
  now.current = s;
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      const on = e.target as HTMLElement;
      if (e.ctrlKey || e.altKey || e.metaKey || e.repeat || on.closest("input, textarea, [role=dialog], [role=listbox]")) return;
      const t = takes.current[Number(e.key) - 1];
      if (e.key >= "1" && e.key <= "9" && t) act("prepare", { id: t.id }).catch(say);
      else if (e.key.toLowerCase() === "f") act("go", {}).catch(say);
      else if (e.key.toLowerCase() === "c") act("go", { cut: true }).catch(say);
      else if (e.key.toLowerCase() === "r" && now.current.replay.on) {
        const id = mainReplay(now.current), { last, speed } = now.current.replay;
        if (now.current.again.playing) act("stopReplay").catch(say);
        else if (id) act("again", { id, last, speed }).catch(say);
      }
    };
    addEventListener("keydown", key);
    return () => removeEventListener("keydown", key);
  }, []);
  const editingTake = s.takes.find((t) => t.id === editing);
  const scenes = (
    <>
      {groups.length || s.takes.length > 8 ? (
        <div className="flex flex-wrap items-center gap-2">
          {groups.length ? (
            <div role="group" aria-label="Grupos" className="flex min-w-0 flex-[3_1_16rem] flex-wrap gap-2">
              {["", ...groups].map((g) => <Button key={g} size="sm" variant={g === chosen ? "primary" : "secondary"} aria-pressed={g === chosen} className="min-h-9 max-w-full" onPress={() => setGroup(g)} data-testid="group"><span className="max-w-48 truncate" title={g || undefined}>{g || "Todas"}</span> <span className="opacity-70">{g ? s.takes.filter((t) => t.group === g).length : s.takes.length}</span></Button>)}
            </div>
          ) : null}
          {s.takes.length > 8 ? <SearchField aria-label="Buscar una escena" value={words} onChange={setWords} className="min-w-0 flex-[1_1_12rem]"><SearchField.Group><SearchField.SearchIcon /><SearchField.Input placeholder="Buscar una escena" data-testid="search" /><SearchField.ClearButton /></SearchField.Group></SearchField> : null}
        </div>
      ) : null}
      {seen.length ? null : <p className="text-sm text-[var(--muted)]">Ninguna escena se llama así.</p>}
      <div className="grid gap-3" style={{ gridTemplateColumns: `repeat(auto-fill, minmax(min(100%, ${space.tile || TILE}px), 1fr))` }}>
        {seen.map((t, n) => <Tile key={t.id} s={s} t={t} n={n} i={s.takes.indexOf(t)} onEdit={() => setEditing(t.id)} />)}
      </div>
    </>
  );
  const hint = (text: string) => <p className="min-w-0 flex-1 basis-48 text-sm text-[var(--muted)]">{text}</p>;
  const docks: Record<DockId, Dock> = {
    scenes: { show: true, titled: true, body: scenes, extra: <>{hint("Un clic prepara, doble clic pasa al aire")}<Button variant="secondary" onPress={() => onView("add")} isDisabled={s.takes.length >= 32} data-testid="add"><Plus size={16} aria-hidden />Agregar escena</Button></> },
    // Always there: the keys of the buttons work from anywhere, and the first steps open the sound.
    buttons: { show: true, titled: true, always: true, body: <Buttons s={s} wide={space.pad || PAD} /> },
    replay: { show: true, titled: true, body: <ReplayBar s={s} />, extra: s.replay.on ? hint("Toca una cámara para repetirla, o la tecla R") : null },
    sound: { show: true, always: true, body: <Sound s={s} choosing={choosing} onChoose={setChoosing} /> },
    graphics: { show: true, body: <GraphicsPanel s={s} onGraphics={() => onView("graphics")} /> },
    score: { show: s.graphics.some((g) => (g.kind === "score" && g.score) || g.kind === "timer"), body: <ScoreControls s={s} /> },
    words: { show: s.graphics.some((g) => g.kind === "words" && g.pages?.length), body: <WordsControls s={s} /> },
    prompter: { show: s.prompter.show, always: true, body: <PrompterBar s={s} /> },
    mixer: { show: Boolean(s.mixer), body: <MixerPanel s={s} /> },
  };
  const height = (v: number) => save({ ...space, top: Math.round(Math.min(Math.max(v, 20), from.current.most)) });
  const measure = () => {
    const tall = top.current?.querySelector("[data-testid=monitor-air]")?.getBoundingClientRect().height ?? 0;
    // No taller than what fits in width, with the buttons between them.
    const most = Math.min(75, Math.max(20, ((((top.current?.clientWidth ?? 0) - 172) / 2) * 9) / 16 / innerHeight * 100));
    from.current = { ...from.current, tall: (tall / innerHeight) * 100, most };
  };
  return (
    <main className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-5 pb-5 pt-4">
      <div ref={top} className="flex shrink-0 flex-col gap-1">
        <Monitors s={s} top={space.top} />
        <div className="flex items-center gap-3">
          <Divider way="rows" label="Alto de los monitores" value={space.top} onGrab={measure} onDrag={(px) => show({ ...from.current.now, top: Math.min(Math.max(from.current.tall + (px / innerHeight) * 100, 20), from.current.most) })}
            onEnd={() => height(from.current.now.top || from.current.tall)} onStep={(n) => { measure(); height(from.current.tall + n); }} onReset={() => save({ ...space, top: 0 })} />
          <Button size="sm" variant="ghost" aria-pressed={arranging} className="min-h-9 text-[var(--muted)]" onPress={() => setArranging(!arranging)} data-testid="arrange-open"><LayoutDashboard size={16} aria-hidden />Acomodar</Button>
        </div>
      </div>
      {arranging ? <Arrange space={space} docks={docks} onShow={show} onSave={save} onClose={() => setArranging(false)} /> : null}
      <Start s={s} onAdd={() => onView("add")} onSound={() => setChoosing(true)} onOutput={() => onView("output")} />
      <AutoBar s={s} onOpen={() => onView("auto")} />
      <NodoLine s={s} onOpen={() => onView("output")} />
      <ReplayNow s={s} />
      <Columns space={space} docks={docks} onShow={show} onSave={save} />
      {editingTake ? <TakeEditor key={editing} s={s} take={editingTake} onClose={() => setEditing("")} /> : null}
    </main>
  );
}
