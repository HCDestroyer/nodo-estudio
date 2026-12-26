import { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { GraphicView, type Graphic } from "./graphics/Graphic";

/** What identifies what is seen: with other words it is another one, that comes in while the old one leaves. */
const keyOf = (g: Graphic) => [g.id, g.style, g.kind === "ads" ? "" : g.title, g.kind === "ads" ? "" : g.subtitle].join("\n");
const LEAVE = 320;

interface Seen { key: string; g: Graphic; out: number }

function Layer() {
  const [seen, setSeen] = useState<Seen[]>([]);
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
      const now = JSON.parse(e.data) as Graphic[];
      const at = performance.now();
      setSeen((old) => {
        const next: Seen[] = now.map((g) => ({ key: keyOf(g), g, out: 0 }));
        const leaving = old.filter((o) => !next.some((n) => n.key === o.key)).map((o) => (o.out ? o : { ...o, out: at }));
        return [...leaving, ...next];
      });
      clearTimeout(timer.current);
      timer.current = window.setTimeout(() => setSeen((old) => old.filter((o) => !o.out)), LEAVE + 60);
    };
    return () => events.close();
  }, []);
  return <div className="g-stage" style={{ width: "100vw", height: "100vh" }}>{seen.map((x) => <GraphicView key={x.key} g={x.g} files="file/" state={x.out ? "out" : "in"} />)}</div>;
}

document.documentElement.style.background = "transparent";
document.body.style.cssText = "margin:0;overflow:hidden;background:transparent";
createRoot(document.getElementById("root")!).render(<Layer />);
