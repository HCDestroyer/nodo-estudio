import { useEffect, useRef, useSyncExternalStore, type RefObject } from "react";
import { Button, Label, Slider } from "@heroui/react";
import { act, type State } from "./api";
import { useCell } from "./sheet";
import { num, say } from "./words";

/** How many things cover the monitors now. */
let covers = 0;
/** Those that go under the header or the bar, with the page scrolled: as windows they would be over them. */
let clipped = "";
const watchers = new Set<() => void>();
export function coverMonitors() {
  covers++;
  watchers.forEach((f) => f());
  return () => {
    covers--;
    watchers.forEach((f) => f());
  };
}

/** While something covers the monitors the page draws them itself: their places would be black. */
const useCovered = (id: string) => useSyncExternalStore((f) => { watchers.add(f); return () => void watchers.delete(f); }, () => covers > 0 || clipped.includes(id));

/** The top of what the page may use without passing under a monitor that the program draws, at the bottom of the window. */
let lowest = () => 0;
export const underMonitors = () => lowest();

/** The program draws the two monitors over the page, at the places this tells it. */
function usePlaces(on: boolean, places: Record<string, RefObject<HTMLDivElement | null>>) {
  useEffect(() => {
    if (!on) return;
    let last = "";
    lowest = () => (covers ? 0 : Math.max(0, ...Object.entries(places).map(([n, r]) => (clipped.includes(n) ? 0 : r.current?.getBoundingClientRect().bottom ?? 0))));
    let frame = 0;
    const place = () => {
      const monitors: Record<string, { X: number; Y: number; W: number; H: number }> = {};
      const k = devicePixelRatio;
      const cut = Object.entries(places).filter(([, { current: e }]) => {
        const r = e?.getBoundingClientRect();
        const room = e?.closest("main")?.getBoundingClientRect();
        return r && room && (r.top < room.top - 1 || r.bottom > room.bottom + 1);
      }).map(([n]) => n).join();
      if (cut !== clipped) {
        clipped = cut;
        watchers.forEach((f) => f());
      }
      if (!covers) {
        for (const [name, ref] of Object.entries(places)) {
          const r = ref.current?.getBoundingClientRect();
          if (r && r.width > 8 && !clipped.includes(name)) monitors[name] = { X: Math.round(r.left * k), Y: Math.round(r.top * k), W: Math.round(r.width * k), H: Math.round(r.height * k) };
        }
      }
      const now = JSON.stringify(monitors);
      if (now === last) return;
      last = now;
      void act("monitors", { monitors }).catch(() => (last = ""));
    };
    const soon = () => {
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(place);
    };
    const size = new ResizeObserver(soon);
    Object.values(places).forEach((r) => r.current && size.observe(r.current));
    size.observe(document.body);
    addEventListener("resize", soon);
    addEventListener("scroll", soon, true);
    watchers.add(soon);
    const t = setInterval(soon, 1000); // whatever moved them without a word, as a notice above
    soon();
    return () => {
      clearInterval(t);
      lowest = () => 0;
      clipped = "";
      size.disconnect();
      removeEventListener("resize", soon);
      removeEventListener("scroll", soon, true);
      watchers.delete(soon);
      cancelAnimationFrame(frame);
      void act("monitors", { monitors: {} }).catch(() => undefined);
    };
    // The places never change: they are the refs of this screen.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [on]);
}

function Screen({ title, name, tone, cell, place, native, top }: { top: number; title: string; name: string; tone: "ready" | "air"; cell: number; place: RefObject<HTMLDivElement | null>; native: boolean }) {
  const air = tone === "air";
  const covered = useCovered(air ? "program" : "preview");
  const canvas = useCell(native && !covered ? -1 : cell);
  return (
    // As wide as there is room for, without pushing the takes out of the window.
    <div className="min-w-0 flex-1 basis-64" style={{ maxWidth: top ? `max(12rem, calc(${top}vh * 16 / 9))` : "max(16rem, calc((100vh - 25rem) * 16 / 9))" }}>
      <div className="flex justify-between gap-3 pb-2 text-sm">
        <strong className={`shrink-0 font-semibold ${air ? "text-[var(--air-text)]" : "text-[var(--accent)]"}`}>{title}</strong>
        <span className="min-w-0 truncate text-right text-[var(--muted)]" title={name}>{name}</span>
      </div>
      <div className="p-0.5" style={{ background: air ? "var(--air)" : "var(--accent)" }}>
        <div ref={place} className="aspect-video w-full bg-black">
          <canvas ref={canvas} width={320} height={180} className="block h-full w-full" data-testid={`monitor-${tone}`} />
        </div>
      </div>
    </div>
  );
}

export function Monitors({ s, top }: { s: State; top: number }) {
  const preview = useRef<HTMLDivElement>(null);
  const program = useRef<HTMLDivElement>(null);
  usePlaces(s.native, { preview, program });
  const at = (id: string) => { const i = s.takes.findIndex((t) => t.id === id); return i < 0 && id === s.program ? s.takes.length : i; }; // a file of the channel is the last one
  const name = (id: string) => s.takes[at(id)]?.name ?? (id === s.program ? s.pilot?.name ?? "" : "");
  const same = s.preview === s.program;
  const go = (cut: boolean) => act("go", { cut }).catch(say);
  return (
    <section aria-label="Monitores" className="flex shrink-0 flex-wrap items-stretch justify-center gap-4">
      <Screen title="Previa: lo que sigue" name={name(s.preview)} tone="ready" cell={at(s.preview)} place={preview} native={s.native} top={top} />
      <div className="flex min-w-30 flex-none basis-34 flex-col justify-center gap-2.5 pt-7">
        <Button className="big-button min-h-19 w-full rounded-xl text-[17px] font-bold" isDisabled={same} onPress={() => go(false)} aria-keyshortcuts="F" data-testid="fade">Fundir</Button>
        <Button variant="secondary" className="big-button min-h-14 w-full rounded-xl text-base font-semibold" isDisabled={same} onPress={() => go(true)} aria-keyshortcuts="C" data-testid="cut">Cortar</Button>
        <Slider defaultValue={s.fadeMs / 1000} minValue={0.2} maxValue={2} step={0.1} onChangeEnd={(v) => act("over", { fadeMs: Math.round((Array.isArray(v) ? v[0] ?? 0.5 : v) * 1000) }).catch(say)} className="w-full">
          <Label className="text-[13px] font-normal text-[var(--muted)]">Duración</Label>
          <Slider.Output className="text-[13px] tabular-nums">{({ state }) => `${num(state.values[0] ?? 0)} s`}</Slider.Output>
          <Slider.Track><Slider.Fill /><Slider.Thumb /></Slider.Track>
        </Slider>
      </div>
      <Screen title={s.air ? "Al aire" : "Programa: lo que sale"} name={name(s.program)} tone="air" cell={at(s.program)} place={program} native={s.native} top={top} />
    </section>
  );
}
