import { useEffect, useRef, useState } from "react";
import { Button, SearchField } from "@heroui/react";
import { Ellipsis, Plus, Smartphone, VideoOff } from "lucide-react";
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
      </Button>
      <div className="flex min-h-10 items-center gap-2 pl-2.5 text-sm">
        {n < 9 ? <kbd className="rounded-[5px] bg-[var(--surface-tertiary)] px-1.5 py-0.5 font-sans text-xs font-semibold text-[#c9ced6]">{n + 1}</kbd> : null}
        <span className="min-w-0 flex-1 break-words py-1">{t.name}</span>
        {air || ready ? <span className={`shrink-0 text-xs font-semibold ${air ? "text-[var(--air-text)]" : "text-[var(--accent)]"}`}>{air ? (s.air ? "Al aire" : "Programa") : "Previa"}</span> : null}
        <Button isIconOnly variant="ghost" size="sm" className="size-10 shrink-0" aria-label={`Ajustar ${t.name}`} onPress={onEdit} data-testid="edit"><Ellipsis size={18} aria-hidden /></Button>
      </div>
    </div>
  );
}

const DECKS = [{ id: "scenes", name: "Escenas" }, { id: "buttons", name: "Botones" }, { id: "replay", name: "Repetición" }] as const;
type Deck = (typeof DECKS)[number]["id"];
/** The one that was open, for when the person comes back from another screen. */
let lastDeck: Deck = "scenes";

export function Live({ s, onView }: { s: State; onView: (v: View) => void }) {
  const [editing, setEditing] = useState("");
  const [choosing, setChoosing] = useState(false);
  const [deck, setDeck] = useState<Deck>(lastDeck);
  const open = (d: Deck) => { lastDeck = d; setDeck(d); };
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
  return (
    <main className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-5 pb-5 pt-4">
      <Monitors s={s} />
      <Start s={s} onAdd={() => onView("add")} onSound={() => setChoosing(true)} onOutput={() => onView("output")} />
      <AutoBar s={s} onOpen={() => onView("auto")} />
      <NodoLine s={s} onOpen={() => onView("output")} />
      <div className="flex flex-wrap items-start gap-5">
        <section aria-label="Escenas, botones y repetición" className="flex min-w-0 flex-[3_1_34rem] flex-col gap-3">
          <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
            <div role="group" aria-label="Qué ver" className="flex min-w-0 flex-wrap gap-1">
              {DECKS.map((d) => <Button key={d.id} variant={d.id === deck ? "secondary" : "ghost"} aria-pressed={d.id === deck} className="min-h-10 px-3.5 text-[15px] font-semibold" onPress={() => open(d.id)} data-testid={`deck-${d.id}`}>{d.name}</Button>)}
            </div>
            <p className="min-w-0 flex-1 basis-56 text-sm text-[var(--muted)]">{deck === "scenes" ? "Un clic prepara, doble clic pasa al aire" : deck === "replay" && s.replay.on ? "Toca una cámara para repetirla, o la tecla R" : ""}</p>
            {deck === "scenes" ? <Button variant="secondary" onPress={() => onView("add")} isDisabled={s.takes.length >= 32} data-testid="add"><Plus size={16} aria-hidden />Agregar escena</Button> : null}
          </div>
          {deck === "replay" ? null : <ReplayNow s={s} />}
          <div className={deck === "scenes" ? "contents" : "hidden"}>
          {groups.length || s.takes.length > 8 ? (
            <div className="flex flex-wrap items-center gap-2">
              {groups.length ? (
                <div role="group" aria-label="Grupos" className="flex min-w-0 flex-[3_1_16rem] flex-wrap gap-2">
                  {["", ...groups].map((g) => <Button key={g} size="sm" variant={g === chosen ? "primary" : "secondary"} aria-pressed={g === chosen} className="min-h-9" onPress={() => setGroup(g)} data-testid="group">{g || "Todas"} <span className="opacity-70">{g ? s.takes.filter((t) => t.group === g).length : s.takes.length}</span></Button>)}
                </div>
              ) : null}
              {s.takes.length > 8 ? <SearchField aria-label="Buscar una escena" value={words} onChange={setWords} className="min-w-0 flex-[1_1_12rem]"><SearchField.Group><SearchField.SearchIcon /><SearchField.Input placeholder="Buscar una escena" data-testid="search" /><SearchField.ClearButton /></SearchField.Group></SearchField> : null}
            </div>
          ) : null}
          {seen.length ? null : <p className="text-sm text-[var(--muted)]">Ninguna escena se llama así.</p>}
          <div className="grid grid-cols-[repeat(auto-fill,minmax(11.5rem,1fr))] gap-3">
            {seen.map((t, n) => <Tile key={t.id} s={s} t={t} n={n} i={s.takes.indexOf(t)} onEdit={() => setEditing(t.id)} />)}
          </div>
          </div>
          {/* Always there: their keys work from any of the three. */}
          <div className={deck === "buttons" ? "contents" : "hidden"}><Buttons s={s} /></div>
          {deck === "replay" ? <ReplayBar s={s} /> : null}
          <ScoreControls s={s} />
          <WordsControls s={s} />
          <PrompterBar s={s} />
          <MixerPanel s={s} />
        </section>
        <Sound s={s} onGraphics={() => onView("graphics")} choosing={choosing} onChoose={setChoosing} />
      </div>
      {editingTake ? <TakeEditor key={editing} s={s} take={editingTake} onClose={() => setEditing("")} /> : null}
    </main>
  );
}
