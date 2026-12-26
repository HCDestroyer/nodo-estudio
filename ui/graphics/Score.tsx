import { useEffect, useState } from "react";
import { inkOver, type Graphic } from "./Graphic";
import { reads, said, skew, sportOf, type Team, type Watch } from "./game";

/** The time of a stopwatch. It wakes up when the second changes, and not before. */
export function Time({ w }: { w: Watch }) {
  const [, turn] = useState(0);
  const now = Date.now() + skew.ms;
  const s = reads(w, now);
  useEffect(() => {
    if (!w.on) return;
    let t = 0;
    const next = () => {
      const gone = w.ms + Math.max(0, Date.now() + skew.ms - w.at);
      t = window.setTimeout(() => { turn((n) => n + 1); next(); }, 1005 - (gone % 1000));
    };
    next();
    return () => clearTimeout(t);
  }, [w.on, w.ms, w.at]);
  return <>{said(s)}</>;
}

const Side = ({ t, files, extra, away }: { t: Team; files: string; extra: string; away?: boolean }) => (
  <div className={`g-team ${away ? "g-away" : ""}`} style={{ ["--team" as string]: t.color, ["--team-ink" as string]: inkOver(t.color) }}>
    <span className="g-side">{t.logo ? <img src={files + encodeURIComponent(t.logo.file)} alt="" /> : null}<span className="g-name">{t.name || (away ? "Visita" : "Local")}</span></span>
    {extra ? <span className="g-extra">{t.extra}</span> : null}
    <span className="g-points" key={t.points}>{t.points}</span>
  </div>
);

export function ScoreView({ g, files }: { g: Graphic; files: string }) {
  const c = g.score;
  if (!c || !g.watch) return null;
  const sport = sportOf(c.sport);
  const last = g.style === "final";
  return (
    <div className={`g-score g-s-${g.style}`}>
      <div className="g-teams"><Side t={c.home} files={files} extra={sport.extra === "Sets" ? sport.extra : ""} /><Side t={c.away} files={files} extra={sport.extra === "Sets" ? sport.extra : ""} away /></div>
      <div className="g-when">
        <span>{last ? sport.periods[c.period]?.name : sport.periods[c.period]?.short}</span>
        {c.timed && !last ? <span className="g-time"><Time w={g.watch} /></span> : null}
        {c.added ? <span className="g-added">+{c.added}</span> : null}
      </div>
    </div>
  );
}

export function TimerView({ g }: { g: Graphic }) {
  return g.watch ? <div className={`g-clock g-c-${g.style} g-timer`}>{g.title ? <span className="g-what">{g.title}</span> : null}<span className="g-name"><Time w={g.watch} /></span></div> : null;
}
