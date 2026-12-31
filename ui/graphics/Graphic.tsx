import { useEffect, useRef, useState, type CSSProperties, type VideoHTMLAttributes } from "react";
import "./graphics.css";
import { CanvasView, type CanvasLayer } from "./Canvas";
import { ScoreView, TimerView } from "./Score";
import type { Score, Watch } from "./game";

export type GraphicKind = "lower" | "logo" | "ads" | "ticker" | "clock" | "web" | "canvas" | "score" | "timer" | "words";
export type Motion = "fade" | "slide-left" | "slide-up" | "zoom" | "none";
export interface Item { file: string; name: string; video: boolean; seconds: number }
export interface Graphic {
  id: string; name: string; kind: GraphicKind; on: boolean; style: string; title: string; subtitle: string; follow: boolean;
  color: string; light: boolean; font: string; x: number; y: number; size: number; motion: Motion; seconds: number; everyMin: number; items: Item[]; url: string; layers?: CanvasLayer[]; score?: Score; watch?: Watch; pages?: string[]; page?: number;
}

/** Black or white, whichever is read over a colour. */
export function inkOver(hex: string): string {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255).map((c) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b > 0.35 ? "#0b0c0f" : "#ffffff";
}

const time = () => new Date().toLocaleTimeString("es", { hour: "2-digit", minute: "2-digit", hour12: false });
function Clock() {
  const [now, setNow] = useState(time);
  useEffect(() => {
    const t = setInterval(() => setNow(time()), 1000);
    return () => clearInterval(t);
  }, []);
  return <span className="g-name">{now}</span>;
}

/** Words that run from one side to the other, always at the same speed. */
function Ticker({ text }: { text: string }) {
  const run = useRef<HTMLDivElement>(null);
  const one = useRef<HTMLSpanElement>(null);
  const [copies, setCopies] = useState(2);
  useEffect(() => {
    const el = run.current;
    const w = one.current?.offsetWidth ?? 0;
    const room = el?.parentElement?.offsetWidth ?? 0;
    if (!el || !w || !room) return;
    setCopies(Math.min(40, Math.ceil(room / w) + 1));
    const a = el.animate([{ transform: "translateX(0)" }, { transform: `translateX(${-w}px)` }], { duration: (w / room) * 14000, iterations: Infinity });
    return () => a.cancel();
  }, [text]);
  return <div className="g-window"><div ref={run} className="g-run">{Array.from({ length: copies }, (_, i) => <span key={i} ref={i ? undefined : one} aria-hidden={i > 0}>{text}<i /></span>)}</div></div>;
}

/** Pictures and videos one after another; the one that leaves stays under the one that comes. */
export function Ads({ g, files, still }: { g: Pick<Graphic, "items" | "motion" | "everyMin">; files: string; still?: boolean }) {
  const [turn, setTurn] = useState({ at: 0, first: 0, rest: false });
  const n = g.items.length;
  const item = g.items[turn.at % n];
  const alone = n < 2 && !g.everyMin;
  const next = () => setTurn((t) => ({ at: t.at + 1, first: t.first, rest: g.everyMin > 0 && (t.at + 1) % n === 0 }));
  const seconds = item?.video ? 0 : item?.seconds ?? 0;
  useEffect(() => {
    if (still || turn.rest || !seconds || alone) return;
    const t = setTimeout(next, seconds * 1000);
    return () => clearTimeout(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [still, turn, seconds, alone, n, g.everyMin]);
  useEffect(() => {
    if (!turn.rest) return;
    const t = setTimeout(() => setTurn((x) => ({ at: x.at, first: x.at, rest: false })), g.everyMin * 60_000);
    return () => clearTimeout(t);
  }, [turn.rest, g.everyMin]);
  const coming = g.items[(turn.at + 1) % n];
  useEffect(() => { // ready before its turn
    if (!still && coming && !coming.video) new Image().src = files + encodeURIComponent(coming.file);
  }, [still, coming, files]);
  if (!item || turn.rest) return null;
  const seen = turn.at > turn.first ? [turn.at - 1, turn.at] : [turn.at];
  return (
    <div className="g-ads" data-motion={g.motion}>
      {seen.map((k) => {
        const it = g.items[k % n];
        if (!it) return null;
        const src = files + encodeURIComponent(it.file);
        const now = k === turn.at;
        return (
          <div key={k} className={now ? (k > turn.first ? "g-new" : "") : "g-old"}>
            {/* A video that cannot be played gives way to the next one. */}
            {it.video ? <Film src={src} still={still} loop={alone} onEnded={now ? next : undefined} onError={now && !alone ? () => setTimeout(next, 1000) : undefined} /> : <img src={src} alt="" />}
          </div>
        );
      })}
    </div>
  );
}

/** A video of the library. Still, it is seen by its middle: an animation begins and ends with nothing. */
function Film({ still, ...rest }: { still?: boolean } & VideoHTMLAttributes<HTMLVideoElement>) {
  return <video {...rest} muted playsInline autoPlay={!still} onLoadedMetadata={still ? (e) => { const v = e.currentTarget; if (Number.isFinite(v.duration)) v.currentTime = v.duration / 2; } : undefined} />;
}

function Body({ g, files, still }: { g: Graphic; files: string; still?: boolean }) {
  switch (g.kind) {
    case "logo":
      if (!g.items[0]) return null;
      return g.items[0].video ? <Film key={g.items[0].file} className="g-logo" src={files + encodeURIComponent(g.items[0].file)} still={still} loop /> : <img className="g-logo" src={files + encodeURIComponent(g.items[0].file)} alt="" />;
    case "ads":
      return <Ads g={g} files={files} still={still} />;
    case "ticker":
      return <div className={`g-ticker g-t-${g.style}`}>{g.subtitle ? <b>{g.subtitle}</b> : null}<Ticker text={g.title} /></div>;
    case "clock":
      return <div className={`g-clock g-c-${g.style}`}><Clock /></div>;
    case "score":
      return <ScoreView g={g} files={files} still={still} />;
    case "words":
      return <div className={`g-words g-w-${g.style}`}><span key={g.page} className="g-page">{g.pages?.[g.page ?? 0]}</span></div>;
    case "timer":
      return <TimerView g={g} />;
    case "web":
      return <div className="g-web"><span>{g.name}</span></div>;
    default:
      return <div className={`g-lower g-l-${g.style}`}><div className="g-a"><span className="g-name">{g.title}</span></div>{g.subtitle ? <div className="g-b"><span>{g.subtitle}</span></div> : null}</div>;
  }
}

/** Where it is: a share of the room that is left, so it is always inside. */
export function placeOf(g: Graphic): CSSProperties {
  const whole = g.kind === "ticker" || g.kind === "words";
  const x = whole ? 50 : g.x;
  const words = g.kind === "lower" || g.kind === "clock" || g.kind === "score" || g.kind === "timer" || g.kind === "words" || whole;
  return {
    left: `${x}%`, top: `${g.y}%`, transform: `translate(${-x}%, ${-g.y}%)`,
    width: words ? (whole ? "100%" : "max-content") : `${g.size}%`,
    ["--g-size" as string]: words ? g.size / 100 : 1, ["--g-color" as string]: g.color, ["--g-ink" as string]: inkOver(g.color),
  };
}

export function GraphicView({ g, files, still, state }: { g: Graphic; files: string; still?: boolean; state?: "in" | "out" }) {
  if (g.kind === "canvas") return <div className="g-canvas g-move" data-motion={g.motion} data-state={state}><CanvasView g={g} files={files} still={still} part={g.layers?.some((l) => l.kind === "program" && !l.hidden) ? "over" : "all"} /></div>;
  return (
    <div className={`g g-font-${g.font} ${g.light ? "g-light" : ""}`} style={placeOf(g)} data-graphic={g.id}>
      <div className="g-move" data-motion={g.motion} data-state={state}><Body g={g} files={files} still={still} /></div>
    </div>
  );
}
