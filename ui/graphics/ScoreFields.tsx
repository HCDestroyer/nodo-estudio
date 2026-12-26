import { useState } from "react";
import { Button } from "@heroui/react";
import { ImagePlus, X } from "lucide-react";
import { act, pick } from "../api";
import { Field, Toggle } from "../Fields";
import { say } from "../words";
import { Choice } from "./Editor";
import type { Graphic, Item } from "./Graphic";
import { said, sportOf, SPORTS, typed, watchOf, type Score, type Team } from "./game";
import { Colour, Items, Range } from "./Pieces";

function TeamFields({ title, t, onChange }: { title: string; t: Team; onChange: (t: Team) => void }) {
  const bring = async () => {
    try {
      const [path] = await pick("logo");
      if (!path) return;
      const [logo] = await act<Item[]>("media", { files: [path] });
      onChange({ ...t, logo });
    } catch (e) {
      say(e);
    }
  };
  return (
    <fieldset className="flex flex-col gap-3">
      <legend className="mb-2 text-sm font-semibold">{title}</legend>
      <Field label="Nombre o siglas" value={t.name} onChange={(name) => onChange({ ...t, name })} placeholder={title} testId={`team-${title}`} />
      <div className="flex flex-wrap items-center gap-2">
        {t.logo ? <img src={`api/file/${t.logo.file}`} alt="" className="size-10 object-contain" /> : null}
        <Button variant="secondary" onPress={bring}><ImagePlus size={18} aria-hidden />{t.logo ? "Cambiar escudo" : "Poner escudo"}</Button>
        {t.logo ? <Button isIconOnly variant="ghost" className="size-10" aria-label={`Quitar el escudo de ${t.name || title}`} onPress={() => onChange({ ...t, logo: undefined })}><X size={18} aria-hidden /></Button> : null}
      </div>
      <Colour value={t.color} onChange={(color) => onChange({ ...t, color })} />
    </fieldset>
  );
}

const WAYS = [{ id: "below", name: "Debajo" }, { id: "side", name: "Al lado" }, { id: "turn", name: "Por turnos, en su lugar" }, { id: "none", name: "Solo al anotar" }];

/** Minutes and seconds, as they are written. */
export function TimeField({ label, value, onChange, testId }: { label: string; value: number; onChange: (sec: number) => void; testId?: string }) {
  const [text, setText] = useState(said(value));
  return <Field label={label} value={text} onChange={(v) => { setText(v); const s = typed(v); if (s !== null) onChange(s); }} help={typed(text) === null ? "Escríbelo como 45:00" : undefined} testId={testId} />;
}

/** The teams and the sport of a scoreboard, or what a stopwatch counts. */
export function ScoreFields({ g, onChange }: { g: Graphic; onChange: (c: Partial<Graphic>) => void }) {
  const w = g.watch;
  const c = g.score;
  if (!w) return null;
  const time = (
    <>
      <Choice label="El tiempo" value={w.down ? "down" : "up"} options={[{ id: "up", name: "Sube desde cero" }, { id: "down", name: "Baja hasta cero" }]} onChange={(v) => onChange({ watch: { ...w, on: false, ms: 0, down: v === "down", length: v === "down" ? w.length || 600 : 0 } })} />
      {w.down ? <TimeField key={g.score?.sport} label="Empieza en" value={w.length} onChange={(length) => onChange({ watch: { ...w, on: false, ms: 0, length } })} testId="watch-length" /> : null}
    </>
  );
  if (!c) return <><Field label="Texto" value={g.title} onChange={(title) => onChange({ title })} placeholder="Empezamos en" help="Va encima del tiempo. Puede ir vacío." testId="g-title" />{time}</>;
  const sponsors = async () => {
    try {
      const paths = await pick("ads");
      if (paths.length) onChange({ items: [...g.items, ...(await act<Item[]>("media", { files: paths }))], ...(g.items.length || c.adWay ? {} : { score: { ...c, adWay: "below" } }) });
    } catch (e) {
      say(e);
    }
  };
  const set = (x: Partial<Score>) => onChange({ score: { ...c, ...x } });
  return (
    <>
      <Choice label="Deporte" value={c.sport} options={SPORTS} onChange={(id) => { const sport = sportOf(id); onChange({ score: { ...c, sport: id, period: 0, added: 0, timed: sport.timed }, watch: watchOf(sport) }); }} />
      <TeamFields title="Local" t={c.home} onChange={(home) => set({ home })} />
      <TeamFields title="Visita" t={c.away} onChange={(away) => set({ away })} />
      <Toggle label="Mostrar el tiempo" on={c.timed} onChange={(timed) => set({ timed })} />
      {c.timed ? time : null}
      <fieldset className="flex flex-col gap-3">
        <legend className="mb-2 text-sm font-semibold">Publicidad en el marcador</legend>
        {g.items.length ? <Items items={g.items} onChange={(items) => onChange({ items })} /> : null}
        <div><Button variant="secondary" onPress={sponsors} data-testid="sponsors"><ImagePlus size={18} aria-hidden />Agregar patrocinadores</Button></div>
        {g.items.length ? (
          <>
            <Choice label="Dónde salen" value={c.adWay || "none"} options={WAYS} onChange={(v) => set({ adWay: v === "none" ? "" : (v as Score["adWay"]) })} />
            {c.adWay === "turn" ? <Range label="Tapan el marcador" value={c.adEvery} min={1} max={30} unit={(v) => `Cada ${v} min`} onChange={(adEvery) => set({ adEvery })} /> : null}
            <Toggle label="Uno aparece con cada anotación" help="Baja del marcador unos segundos cuando un equipo suma." on={c.adGoal} onChange={(adGoal) => set({ adGoal })} testId="ad-goal" />
            <Field label="Palabra junto al logo" value={c.adWord} onChange={(adWord) => set({ adWord })} placeholder="Patrocina" help="Puede ir vacía." />
          </>
        ) : null}
      </fieldset>
    </>
  );
}
