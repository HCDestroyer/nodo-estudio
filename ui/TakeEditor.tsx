import { useState } from "react";
import { Button } from "@heroui/react";
import { ArrowLeft, ArrowRight, MousePointerClick, Trash2 } from "lucide-react";
import { act, type State, type Take } from "./api";
import { Ask, Dialog } from "./Dialog";
import { Field, Toggle } from "./Fields";
import { MixerFields } from "./Mixer";
import { PhoneGuide } from "./PhoneGuide";
import { SaverForm, saverReady, tidySaver } from "./SaverForm";
import { GroupField } from "./GroupField";
import { PageView, ZOOMS } from "./PageView";
import { say } from "./words";

/** Everything about a take: its name, what is written over it, its sound and its place. */
export function TakeEditor({ s, take, onClose }: { s: State; take: Take; onClose: () => void }) {
  const [t, setT] = useState(take);
  const [removing, setRemoving] = useState(false);
  const [using, setUsing] = useState(false);
  const set = (c: Partial<Take>) => setT((x) => ({ ...x, ...c }));
  const users = s.takes.filter((x) => x.kind === "mix" && x.parts?.includes(take.id));
  const air = s.program === take.id || users.some((u) => u.id === s.program);
  const hasSound = ["camera", "phone", "video", "window", "web", "stream"].includes(take.kind);
  const at = s.takes.findIndex((x) => x.id === take.id);
  const move = (by: number) => {
    const ids = s.takes.map((x) => x.id);
    ids.splice(at, 1);
    ids.splice(at + by, 0, take.id);
    act("order", { ids }).catch(say);
  };
  const save = () => act("changeTake", { take: { ...t, saver: t.saver && tidySaver(t.saver), volume: take.volume, muted: take.muted } }).then(onClose, say);
  return (
    <>
      {using ? <PageView take={take} onClose={() => setUsing(false)} /> : null}
      <Dialog open={!removing && !using} onClose={onClose} title={take.name} footer={(
        <>
          {take.kind === "wait" ? null : <Button variant="ghost" className="mr-auto" isDisabled={air} onPress={() => setRemoving(true)} data-testid="remove"><Trash2 size={18} aria-hidden />Quitar</Button>}
          <Button variant="secondary" onPress={onClose}>Volver</Button>
          <Button onPress={save} isDisabled={!t.name.trim() || (t.saver && !saverReady(t.saver)) || (t.mixer?.by === "net" && !t.mixer.address?.trim())} data-testid="save">Guardar</Button>
        </>
      )}>
        <div className="flex flex-col gap-5">
          <Field label="Nombre de la escena" value={t.name} onChange={(name) => set({ name })} testId="take-name" />
          <Field label="Nombre en pantalla" value={t.title ?? ""} onChange={(title) => set({ title })} placeholder="Lucía Marroquín" help="Sale con «Nombre de la escena» cuando está al aire. El estilo se elige en Gráficos." testId="take-title" />
          <Field label="Segunda línea" value={t.subtitle ?? ""} onChange={(subtitle) => set({ subtitle })} placeholder="Conductora" />
          <GroupField takes={s.takes} value={t.group ?? ""} onChange={(group) => set({ group })} />
          {take.kind === "stream" ? <Field label="Dirección de la señal" value={t.url ?? ""} onChange={(url) => set({ url })} help="Al cambiarla, la escena pasa a la señal nueva, también si está al aire." testId="take-url" /> : null}
          {take.kind === "web" ? (
            <>
              <div className="flex flex-col gap-1.5">
                <Button variant="secondary" className="min-h-11 self-start" onPress={() => setUsing(true)} data-testid="use-page"><MousePointerClick size={18} aria-hidden />Usar la página</Button>
                <p className="text-[13px] text-[var(--muted)]">Para tocarla, escribir en ella, iniciar sesión o bajar por su contenido.</p>
              </div>
              <Field label="Dirección" value={t.url ?? ""} onChange={(url) => set({ url })} help="Al cambiarla se abre la página nueva, también si está al aire." testId="take-url" />
              <div role="group" aria-label="Tamaño de la página" className="flex flex-col gap-1.5">
                <span className="text-sm font-medium">Tamaño del contenido</span>
                <div className="flex flex-wrap gap-2">{ZOOMS.map((z) => <Button key={z} size="sm" className="min-h-10" variant={(t.zoom || 100) === z ? "primary" : "secondary"} aria-pressed={(t.zoom || 100) === z} onPress={() => set({ zoom: z === 100 ? 0 : z })} data-testid="zoom">{z} %</Button>)}</div>
              </div>
            </>
          ) : null}
          {take.kind === "saver" && t.saver ? <SaverForm v={t.saver} onChange={(saver) => set({ saver })} /> : null}
          {take.kind === "video" ? <Toggle label="Repetir sin parar" help={t.loop ? "Al terminar empieza de nuevo." : "Empieza desde el principio cada vez que pasa al aire, y al terminar se queda en la última imagen."} on={t.loop ?? false} onChange={(loop) => set({ loop })} testId="take-loop" /> : null}
          {hasSound ? <Toggle label="Usar su sonido" help="Se oye solo mientras la escena está al aire." on={t.sound} onChange={(sound) => set({ sound })} testId="take-sound" /> : null}
          {take.kind === "camera" ? <MixerFields s={s} take={take.id} mixer={t.mixer} onChange={(mixer) => set({ mixer })} /> : null}
          <div className="flex flex-wrap items-center gap-3">
            <span className="min-w-0 flex-1 basis-40 text-[15px] font-medium">Lugar: {at + 1} de {s.takes.length}</span>
            <Button variant="secondary" isIconOnly className="size-11" isDisabled={at === 0} aria-label="Mover antes" onPress={() => move(-1)}><ArrowLeft size={18} aria-hidden /></Button>
            <Button variant="secondary" isIconOnly className="size-11" isDisabled={at === s.takes.length - 1} aria-label="Mover después" onPress={() => move(1)}><ArrowRight size={18} aria-hidden /></Button>
          </div>
          {take.kind === "phone" ? <PhoneGuide s={s} id={take.id} /> : null}
          {air ? <p className="text-sm text-[var(--muted)]">Está al aire: para quitarla, pasa antes a otra escena.</p> : null}
        </div>
      </Dialog>
      <Ask open={removing} onClose={() => setRemoving(false)} title={`¿Quitar «${take.name}»?`} yes="Quitar" danger onYes={() => act("removeTake", { id: take.id }).then(onClose, say)}>
        <p>{users.length ? `También se quitará ${users.map((u) => `«${u.name}»`).join(" y ")}, que la usa.` : "Puedes agregarla otra vez cuando quieras."}</p>
      </Ask>
    </>
  );
}
