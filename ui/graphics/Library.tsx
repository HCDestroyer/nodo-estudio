import { useState } from "react";
import { Button, Switch } from "@heroui/react";
import { GalleryHorizontalEnd, Globe, Image, Pencil, Plus, Trash2 } from "lucide-react";
import { act, type State } from "../api";
import { Ask } from "../Dialog";
import { say } from "../words";
import { CanvasEditor } from "./CanvasEditor";
import { copyOf, DESIGNS, fromDesign } from "./designs";
import { Editor } from "./Editor";
import type { Graphic } from "./Graphic";
import { Thumb } from "./Thumb";
import { fresh, kindName, KINDS, sample, STYLES } from "./styles";

function Card({ s, g, onEdit }: { s: State; g: Graphic; onEdit: () => void }) {
  return (
    <li className="flex min-w-0 flex-col overflow-hidden rounded-[10px] bg-[var(--surface)]" style={{ boxShadow: `0 0 0 ${g.on ? "3px var(--air)" : "1px var(--border)"}` }} data-testid="graphic" data-name={g.name}>
      <Thumb g={sample(g)} />
      <div className="flex min-h-14 items-center gap-2 py-1.5 pl-3 pr-1.5">
        <span className="min-w-0 flex-1 break-words text-sm font-medium">{g.name}<span className="block text-xs font-normal text-[var(--muted)]">{kindName(g.kind)}</span></span>
        <Switch isSelected={g.on} isDisabled={s.noWeb} onChange={(on) => act("showGraphic", { id: g.id, on }).catch(say)} aria-label={`Mostrar ${g.name}`}>
          <Switch.Content className="flex min-h-11 items-center"><Switch.Control><Switch.Thumb /></Switch.Control></Switch.Content>
        </Switch>
        <Button isIconOnly variant="ghost" className="size-11 shrink-0" aria-label={`Editar ${g.name}`} onPress={onEdit} data-testid="edit-graphic"><Pencil size={17} aria-hidden /></Button>
      </div>
    </li>
  );
}

/** The words close enough to be read; what has no picture yet, with a drawing of it. */
function Look({ g }: { g: Graphic }) {
  if (g.kind === "canvas") return <Thumb g={g} />;
  if (g.kind === "lower") return <Thumb g={{ ...sample(g), size: g.style === "pildora" || g.style === "centro" ? 160 : 230, x: 50, y: 50 }} />;
  if (g.kind === "words") return <Thumb g={{ ...sample(g), size: 200 }} />;
  if (g.kind === "score" || g.kind === "timer") return <Thumb g={{ ...g, size: g.kind === "score" ? 130 : 260, x: 50, y: 50 }} />;
  if (g.kind === "ticker" || g.kind === "clock") return <Thumb g={{ ...sample(g), size: g.kind === "clock" ? 260 : 170 }} />;
  const Icon = g.kind === "logo" ? Image : g.kind === "ads" ? GalleryHorizontalEnd : Globe;
  return <span className="grid aspect-video w-full place-items-center bg-[linear-gradient(160deg,#39424f,#171b21_70%)]"><Icon size={44} strokeWidth={1.5} aria-hidden className="size-11! text-[var(--accent)]" /></span>;
}

/** Which kind and which look: seen before they are chosen. */
function Choose({ s, onPick, onBack }: { s: State; onPick: (g: Graphic) => void; onBack: () => void }) {
  const option = (g: Graphic, name: string, about?: string) => (
    <Button key={g.kind + g.style} variant="ghost" className="big-button flex h-auto w-full flex-col items-stretch justify-start gap-0 overflow-hidden rounded-[10px] bg-[var(--surface)] p-0 text-left ring-1 ring-[var(--border)]" onPress={() => onPick(g)} data-testid={`new-${g.kind}-${g.style}`}>
      <Look g={g} />
      <span className="px-3 py-2.5 text-sm font-medium">{name}{about ? <span className="block pt-0.5 text-[13px] font-normal text-[var(--muted)]">{about}</span> : null}</span>
    </Button>
  );
  const [dropping, setDropping] = useState<Graphic | null>(null);
  const rest = KINDS.filter((k) => k.id !== "lower" && k.id !== "canvas");
  return (
    <div className="mx-auto flex max-w-6xl flex-col gap-6">
      <Ask open={!!dropping} onClose={() => setDropping(null)} title={`¿Quitar «${dropping?.name ?? ""}» de tus diseños?`} yes="Quitar" danger onYes={() => { if (dropping) act("dropDesign", { id: dropping.id }).catch(say); }}><p>Lo que ya hiciste con él se queda.</p></Ask>
      <div className="flex flex-wrap items-center justify-between gap-3"><h2 className="text-xl font-semibold">Agregar un gráfico</h2><Button variant="secondary" onPress={onBack}>Volver</Button></div>
      {s.designs.length ? (
        <section className="flex flex-col gap-3">
          <h3 className="text-base font-semibold">Mis diseños</h3>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3">
            {s.designs.map((d) => (
              <div key={d.id} className="relative" data-testid="design" data-name={d.name}>
                {option(copyOf(d), d.name)}
                <Button isIconOnly variant="secondary" className="absolute right-2 top-2 size-10" aria-label={`Quitar ${d.name} de mis diseños`} onPress={() => setDropping(d)} data-testid="drop-design"><Trash2 size={17} aria-hidden /></Button>
              </div>
            ))}
          </div>
        </section>
      ) : null}
      <section className="flex flex-col gap-3">
        <h3 className="text-base font-semibold">Publicidad y diseños</h3>
        <div className="grid grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3">{DESIGNS.map((d) => <div key={d.id} data-testid={`design-${d.id}`}>{option(fromDesign(d), d.name, d.about)}</div>)}</div>
      </section>
      <section className="flex flex-col gap-3">
        <h3 className="text-base font-semibold">Tercios inferiores</h3>
        <div className="grid grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3">{STYLES.lower?.map((x) => option(fresh("lower", x.id), x.name))}</div>
      </section>
      <section className="flex flex-col gap-3">
        <h3 className="text-base font-semibold">Lo demás</h3>
        <div className="grid grid-cols-[repeat(auto-fill,minmax(13rem,1fr))] gap-3">{rest.map((k) => option(fresh(k.id), k.name, k.about))}</div>
      </section>
    </div>
  );
}

export function Library({ s }: { s: State }) {
  const [choosing, setChoosing] = useState(false);
  const [editing, setEditing] = useState<Graphic | null>(null);
  const done = () => { setEditing(null); setChoosing(false); };
  return (
    <main className="min-h-0 flex-1 overflow-y-auto p-5">
      {editing?.kind === "canvas" ? <CanvasEditor key={editing.id} s={s} first={editing} onDone={done} /> : editing ? <Editor key={editing.id} s={s} first={editing} onDone={done} /> : choosing ? <Choose s={s} onPick={setEditing} onBack={done} /> : (
        <div className="mx-auto flex max-w-6xl flex-col gap-4">
          <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
            <h2 className="text-xl font-semibold">Gráficos</h2>
            <p className="min-w-0 flex-1 basis-56 text-sm text-[var(--muted)]">Lo que va encima de la imagen, sea cual sea la escena. Sale también en la grabación.</p>
            <Button onPress={() => setChoosing(true)} data-testid="add-graphic"><Plus size={16} aria-hidden />Agregar gráfico</Button>
          </div>
          {s.noWeb ? <p role="alert" className="rounded-xl bg-[#2a2310] p-4 text-sm">Falta el componente que dibuja los gráficos: no saldrán en la imagen. Instala Nodo Estudio otra vez.</p> : null}
          {s.graphics.length ? <ul className="grid grid-cols-[repeat(auto-fill,minmax(15rem,1fr))] gap-3.5">{s.graphics.map((g) => <Card key={g.id} s={s} g={g} onEdit={() => setEditing(g)} />)}</ul> : <p className="rounded-xl bg-[var(--surface)] p-5">Aún no hay ninguno. Agrega un tercio inferior, tu logo o tu publicidad.</p>}
        </div>
      )}
    </main>
  );
}
