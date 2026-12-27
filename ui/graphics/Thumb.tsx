import { CanvasView, EmptyPlaces } from "./Canvas";
import { holdsProgram } from "./designs";
import { GraphicView, type Graphic } from "./Graphic";

/** A small one, still. */
export function Thumb({ g, files = "api/file/", className = "" }: { g: Graphic; files?: string; className?: string }) {
  if (g.kind === "canvas") {
    return (
      <div className={`g-stage aspect-video w-full ${holdsProgram(g) ? "bg-black" : "bg-[linear-gradient(160deg,#39424f,#171b21_70%)]"} ${className}`} style={{ aspectRatio: "16 / 9", background: holdsProgram(g) ? "#000" : BACK }}>
        <CanvasView g={g} files={files} still program={() => <div style={{ display: "grid", placeItems: "center", width: "100%", height: "100%", background: BACK, fontSize: "7cqh", color: "#fff" }}>Tu programa</div>} />
        <EmptyPlaces g={g} />
      </div>
    );
  }
  return <div className={`g-stage aspect-video w-full ${className}`} style={{ aspectRatio: "16 / 9", background: BACK }}><GraphicView g={g} files={files} still /></div>;
}

const BACK = "linear-gradient(160deg,#39424f,#171b21 70%)";
