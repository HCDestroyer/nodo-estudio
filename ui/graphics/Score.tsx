import { useEffect, useRef, useState } from "react";
import { Ads, inkOver, type Graphic } from "./Graphic";
import { reads, said, skew, sportOf, type Team, type Watch } from "./game";

/** The time of a stopwatch. It wakes up when the second changes, and not before. */
export function Time({ w }: { w: Watch }) {
  const [, turn] = useState(0);
  const s = reads(w, Date.now() + skew.ms);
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

const GOAL = 6000;

/** Which sponsor comes with the last points; none when there were not. */
function useGoal(points: number, on: boolean, many: number): number | null {
  const was = useRef(points);
  const turn = useRef(0);
  const [at, setAt] = useState<number | null>(null);
  useEffect(() => {
    const more = points > was.current;
    was.current = points;
    if (!more || !on || !many) return;
    setAt(turn.current++ % many);
    const t = setTimeout(() => setAt(null), GOAL);
    return () => clearTimeout(t);
  }, [points, on, many]);
  return at;
}

export function ScoreView({ g, files, still }: { g: Graphic; files: string; still?: boolean }) {
  const c = g.score;
  const goal = useGoal((c?.home.points ?? 0) + (c?.away.points ?? 0), Boolean(c?.adGoal && !still), g.items.length);
  if (!c || !g.watch) return null;
  const sport = sportOf(c.sport);
  const last = g.style === "final";
  const extra = sport.extra === "Sets" ? sport.extra : "";
  const sponsor = goal === null ? null : g.items[goal];
  const way = g.items.length ? c.adWay : "";
  const word = c.adWord ? <span className="g-spon-word">{c.adWord}</span> : null;
  return (
    <div className={`g-sponsored g-spon-${way || "none"}`}>
      <div className={`g-score g-s-${g.style}`}>
        <div className="g-teams"><Side t={c.home} files={files} extra={extra} /><Side t={c.away} files={files} extra={extra} away /></div>
        <div className="g-when">
          <span>{last ? sport.periods[c.period]?.name : sport.periods[c.period]?.short}</span>
          {c.timed && !last ? <span className="g-time"><Time w={g.watch} /></span> : null}
          {c.added ? <span className="g-added">+{c.added}</span> : null}
        </div>
        {/* In the place of the score, now and then. */}
        {way === "turn" ? <div className="g-spon g-spon-over">{still ? null : <Ads g={{ items: g.items, motion: "slide-up", everyMin: c.adEvery }} files={files} />}</div> : null}
      </div>
      {way === "below" || way === "side" ? <div className="g-spon">{word}<Ads g={{ items: g.items, motion: "fade", everyMin: 0 }} files={files} still={still} /></div> : null}
      {sponsor ? <div className="g-spon g-spon-goal" key={goal}>{word}<Ads g={{ items: [sponsor], motion: "none", everyMin: 0 }} files={files} /></div> : null}
    </div>
  );
}

export function TimerView({ g }: { g: Graphic }) {
  return g.watch ? <div className={`g-clock g-c-${g.style} g-timer`}>{g.title ? <span className="g-what">{g.title}</span> : null}<span className="g-name"><Time w={g.watch} /></span></div> : null;
}
