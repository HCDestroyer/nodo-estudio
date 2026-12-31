import { useEffect, useRef, useState, type CSSProperties } from "react";
import { CanvasView, EmptyPlaces } from "./graphics/Canvas";
import { holdsProgram } from "./graphics/designs";
import { GraphicView, type Graphic } from "./graphics/Graphic";
import { Thumb } from "./graphics/Thumb";

/** What the window of the computer wants to see drawn (as in estudio/draft_windows.go). */
interface Want { n: number; way: "one" | "still" | "many"; cells: Graphic[] }

const FILES = "file/";
const twoFrames = () => new Promise<void>((ok) => requestAnimationFrame(() => requestAnimationFrame(() => ok())));

/** A video has its picture, and is not on its way to another one. */
async function shown(el: HTMLVideoElement) {
  while (el.isConnected && (el.readyState < 2 || el.seeking)) await new Promise((ok) => setTimeout(ok, 30));
}

/** Everything that has to be read is there, or does not come. */
async function read() {
  const all = [...document.querySelectorAll("img, video")].map((el) => (el instanceof HTMLImageElement ? el.decode() : el instanceof HTMLVideoElement ? shown(el) : null));
  await Promise.race([Promise.allSettled(all), new Promise((ok) => setTimeout(ok, 3000))]);
}

/** Leaves out of a picture the place of the program, which the window paints itself. */
function hole(g: Graphic): CSSProperties {
  const p = g.layers?.find((l) => l.kind === "program" && !l.hidden);
  if (!p) return {};
  const at = (v: number, size: number) => (size >= 100 ? 0 : (v / (100 - size)) * 100);
  const all = "linear-gradient(#000, #000)";
  return { maskImage: `${all}, ${all}`, maskSize: `100% 100%, ${p.w}% ${p.h}%`, maskPosition: `0 0, ${at(p.x, p.w)}% ${at(p.y, p.h)}%`, maskRepeat: "no-repeat", maskComposite: "exclude" };
}

function One({ g }: { g: Graphic }) {
  if (g.kind !== "canvas") return <GraphicView g={g} files={FILES} />;
  if (!holdsProgram(g)) return <><CanvasView g={g} files={FILES} /><EmptyPlaces g={g} words /></>;
  const full: CSSProperties = { position: "absolute", inset: 0 };
  return (
    <>
      <div style={{ ...full, ...hole(g) }}><CanvasView g={g} files={FILES} part="under" /></div>
      <CanvasView g={g} files={FILES} part="over" />
      <EmptyPlaces g={g} words />
    </>
  );
}

/** Where the graphic is, in parts of a hundred. */
function boxOf(g: Graphic | undefined) {
  const r = g && document.querySelector(`[data-graphic="${CSS.escape(g.id)}"]`)?.getBoundingClientRect();
  return r ? [r.left / innerWidth, r.top / innerHeight, r.width / innerWidth, r.height / innerHeight].map((v) => (v * 100).toFixed(3)).join() : "";
}

/** A corner whose colour says which drawing this is: its picture reaches the program later than the word that it is painted. */
function Mark({ n }: { n: number }) {
  const [r, g, b] = [n, n >> 3, n >> 6].map((v) => (v & 7) * 36);
  return <div style={{ position: "fixed", left: 0, top: 0, width: 4, height: 4, zIndex: 9, background: `rgb(${r} ${g} ${b})` }} />;
}

/** Draws apart what is being made in the window, and says when it is there. */
export function Draft() {
  const [want, setWant] = useState<Want | null>(null);
  const [mark, setMark] = useState(0);
  const last = useRef(0);
  useEffect(() => {
    const events = new EventSource("events?draft");
    events.onmessage = (e: MessageEvent<string>) => setWant(JSON.parse(e.data) as Want);
    return () => events.close();
  }, []);
  useEffect(() => {
    if (!want?.n) return;
    last.current = want.n;
    void (async () => {
      await twoFrames(); // the codes are drawn in between
      if (want.way !== "one") { await read(); await twoFrames(); }
      if (last.current === want.n) setMark(want.n);
      if (last.current === want.n) await fetch(`drafted?n=${want.n}&box=${want.way === "one" ? boxOf(want.cells[0]) : ""}`).catch(() => undefined);
    })();
  }, [want]);
  if (!want?.cells) return null;
  if (want.way === "many") return <><Mark n={mark} /><div style={{ display: "grid", gridTemplateColumns: "repeat(4, 25vw)" }}>{want.cells.map((g, i) => <Thumb key={i} g={{ ...g, id: `${i}` }} files={FILES} />)}</div></>;
  const g = want.cells[0];
  return <div className="g-stage" style={{ width: "100vw", height: "100vh" }}><Mark n={mark} />{want.way === "one" ? g ? <One g={g} /> : null : want.cells.map((x) => <GraphicView key={x.id} g={x} files={FILES} still />)}</div>;
}
