import { Button, Label, Slider } from "@heroui/react";
import { ArrowDown, ArrowUp, FilmIcon, ImageIcon, Trash2, Video } from "lucide-react";
import type { Take } from "../api";
import { Toggle } from "../Fields";
import { isVideo, lasts, type Entry } from "./types";

const TIMES = [1, 2, 3, 4, 5, 6, 7, 8, 10, 12, 15, 20, 25, 30, 40, 50, 60, 90, 120, 180, 300, 600, 900, 1200, 1800, 2700, 3600, 5400, 7200, 10800, 14400];
/** From a second to four hours: near the beginning each step is a second. */
function Lasting({ value, most, label, onChange }: { value: number; most: number; label: string; onChange: (v: number) => void }) {
  const times = TIMES.filter((t) => t <= most);
  const near = times.reduce((best, t, i) => (Math.abs(t - value) < Math.abs((times[best] ?? 0) - value) ? i : best), 0);
  return (
    <Slider value={near} minValue={0} maxValue={times.length - 1} onChange={(v) => onChange(times[Array.isArray(v) ? v[0] ?? 0 : v] ?? 5)} className="w-full" aria-label={label}>
      <Label className="text-sm">Tiempo</Label>
      <Slider.Output className="text-sm tabular-nums">{lasts(value)}</Slider.Output>
      <Slider.Track><Slider.Fill /><Slider.Thumb /></Slider.Track>
    </Slider>
  );
}

/** What goes on air, in its order. */
export function Rows({ items, takes, most = 14400, open, onChange }: { items: Entry[]; takes: Take[]; most?: number; open?: boolean; onChange: (e: Entry[]) => void }) {
  const put = (at: number, c: Partial<Entry>) => onChange(items.map((x, i) => (i === at ? { ...x, ...c } : x)));
  const move = (at: number, by: number) => {
    const next = [...items];
    const [it] = next.splice(at, 1);
    if (it) next.splice(at + by, 0, it);
    onChange(next);
  };
  return (
    <ol className="flex flex-col divide-y divide-[var(--separator)]">
      {items.map((e, i) => {
        const name = e.take ? takes.find((t) => t.id === e.take)?.name ?? "" : e.name ?? "";
        const Icon = e.take ? Video : isVideo(e) ? FilmIcon : ImageIcon;
        return (
          <li key={i} className="flex flex-wrap items-center gap-x-4 gap-y-1 py-2.5" data-testid="entry" data-name={name}>
            <span className="w-6 shrink-0 text-right text-sm tabular-nums text-[var(--muted)]">{i + 1}</span>
            <Icon size={18} aria-hidden className="shrink-0 text-[var(--muted)]" />
            <span className="min-w-0 flex-[2_1_10rem] break-words text-[15px]" title={e.file}>{name}</span>
            <div className="min-w-0 flex-[2_1_12rem]">
              {isVideo(e) ? <span className="text-sm text-[var(--muted)]">Lo que dura el video</span> : (
                <>
                  {open && e.take ? <Toggle label="Hasta el próximo horario" on={!e.seconds} onChange={(v) => put(i, { seconds: v ? 0 : 600 })} /> : null}
                  {e.seconds ? <Lasting value={e.seconds} most={most} label={`Tiempo de ${name}`} onChange={(seconds) => put(i, { seconds })} /> : null}
                </>
              )}
            </div>
            <div className="flex">
              <Button isIconOnly variant="ghost" className="size-10" isDisabled={i === 0} aria-label={`Subir ${name}`} onPress={() => move(i, -1)}><ArrowUp size={17} aria-hidden /></Button>
              <Button isIconOnly variant="ghost" className="size-10" isDisabled={i === items.length - 1} aria-label={`Bajar ${name}`} onPress={() => move(i, 1)}><ArrowDown size={17} aria-hidden /></Button>
              <Button isIconOnly variant="ghost" className="size-10" aria-label={`Quitar ${name}`} onPress={() => onChange(items.filter((_, k) => k !== i))}><Trash2 size={17} aria-hidden /></Button>
            </div>
          </li>
        );
      })}
    </ol>
  );
}

/** The takes, to be added with a touch. */
export function TakePicker({ takes, label, onPick }: { takes: Take[]; label: string; onPick: (id: string) => void }) {
  return (
    <div className="flex flex-col gap-2">
      <span className="text-sm font-medium">{label}</span>
      <div role="group" aria-label={label} className="flex flex-wrap gap-2">{takes.map((t) => <Button key={t.id} size="sm" variant="secondary" className="big-button min-h-10 text-left" onPress={() => onPick(t.id)} data-testid="pick-take">{t.name}</Button>)}</div>
    </div>
  );
}
