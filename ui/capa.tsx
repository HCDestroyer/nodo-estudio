import { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { Draft } from "./draft";
import { CanvasView } from "./graphics/Canvas";
import { GraphicView, type Graphic } from "./graphics/Graphic";

/** What the program says there is to draw (as in estudio/frame_windows.go). */
interface Drawing { graphics: Graphic[]; frame: [number, number, number, number] | null; want: string; moveMs: number }

/** What identifies what is seen: with other words it is another one, that comes in while the old one leaves. */
const keyOf = (g: Graphic) => [g.id, g.style, g.kind === "ads" ? "" : g.title, g.kind === "ads" ? "" : g.subtitle].join("\n");
const LEAVE = 320;

interface Seen { key: string; g: Graphic; out: number }

const twoFrames = () => new Promise<void>((ok) => requestAnimationFrame(() => requestAnimationFrame(() => ok())));

function Layer() {
  const [seen, setSeen] = useState<Seen[]>([]);
  const [frame, setFrame] = useState<Drawing["frame"]>(null);
  const [ms, setMs] = useState(700);
  const timer = useRef(0);
  useEffect(() => {
    const events = new EventSource("events");
    let last = "";
    // The program puts this page over the picture once it is known to draw: the first time it may take seconds.
    let frames = 0;
    const count = () => { if (++frames < 4) requestAnimationFrame(count); else void fetch("painted").catch(() => undefined); };
    events.onopen = () => { frames = 0; requestAnimationFrame(count); };
    events.onmessage = (e: MessageEvent<string>) => {
      if (e.data === last) return;
      last = e.data;
      const d = JSON.parse(e.data) as Drawing;
      const at = performance.now();
      setFrame(d.frame);
      setMs(d.moveMs);
      setSeen((old) => {
        const next: Seen[] = d.graphics.map((g) => ({ key: keyOf(g), g, out: 0 }));
        // Without a movement there is nothing to wait for: it would stay whole over the next camera.
        const leaving = old.filter((o) => o.g.motion !== "none" && !next.some((n) => n.key === o.key)).map((o) => (o.out ? o : { ...o, out: at }));
        return [...leaving, ...next];
      });
      clearTimeout(timer.current);
      timer.current = window.setTimeout(() => setSeen((old) => old.filter((o) => !o.out)), LEAVE + 60);
    };
    return () => events.close();
  }, []);
  const view = (x: Seen) => <GraphicView key={x.key} g={x.g} files="file/" state={x.out ? "out" : "in"} />;
  const move = frame ? `translate(${frame[0]}%, ${frame[1]}%) scale(${Math.min(frame[2], frame[3]) / 100})` : "none";
  return (
    <div className="g-stage" style={{ width: "100vw", height: "100vh" }}>
      {seen.filter((x) => x.g.kind === "canvas").map(view)}
      <div className="g-follow" style={{ transform: move, transition: `transform ${ms}ms cubic-bezier(0.42, 0, 0.58, 1)` }}>{seen.filter((x) => x.g.kind !== "canvas").map(view)}</div>
    </div>
  );
}

/** The page that goes under the program: only a design, that says when it is painted, with its pictures there. */
function Under() {
  const [g, setG] = useState<Graphic | null>(null);
  const [want, setWant] = useState("");
  useEffect(() => {
    const events = new EventSource("events?under");
    let last = "";
    events.onmessage = (e: MessageEvent<string>) => {
      if (e.data === last) return;
      last = e.data;
      const d = JSON.parse(e.data) as Drawing;
      if (!d.graphics[0]) return; // it stays painted while the program goes back to its size
      setG(d.graphics[0]);
      setWant(d.want);
    };
    return () => events.close();
  }, []);
  useEffect(() => {
    if (!want) return;
    let on = true;
    const ready = async () => {
      await twoFrames(); // the codes are drawn in between
      const all = [...document.querySelectorAll("img, video")].map((el) => (el instanceof HTMLImageElement ? el.decode() : el instanceof HTMLVideoElement && el.readyState < 2 ? new Promise((ok) => el.addEventListener("loadeddata", ok, { once: true })) : null));
      await Promise.race([Promise.allSettled(all), new Promise((ok) => setTimeout(ok, 4000))]); // a file that cannot be read does not stop the rest
      await twoFrames();
      if (on) await fetch(`under/${want}`).catch(() => undefined);
    };
    void ready();
    return () => { on = false; };
  }, [want]);
  return <div className="g-stage" style={{ width: "100vw", height: "100vh", background: "#000" }}>{g ? <CanvasView g={g} files="file/" part="under" /> : null}</div>;
}

document.documentElement.style.background = "transparent";
document.body.style.cssText = "margin:0;overflow:hidden;background:transparent";
createRoot(document.getElementById("root")!).render(location.search === "?under" ? <Under /> : location.search === "?draft" ? <Draft /> : <Layer />);
