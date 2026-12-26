import { useEffect, useRef, useState } from "react";
import { Ads, type Graphic, type Item } from "./graphics/Graphic";
import { fresh } from "./graphics/styles";
import "./Saver.css";

export type SaverStyle = "aurora" | "stars" | "bubbles" | "bounce" | "photos";
export interface Saver { style: SaverStyle; text: string; color: string; clock: boolean; items: Item[] }

const rgb = (hex: string) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16)) as [number, number, number];
/** The same numbers every time, so that every place that draws it looks alike. */
const seed = (n: number) => { const x = Math.sin(n * 127.1 + 311.7) * 43758.5453; return x - Math.floor(x); };

type Draw = (c: CanvasRenderingContext2D, w: number, h: number, t: number, color: string) => void;

const aurora: Draw = (c, w, h, t, color) => {
  const [r, g, b] = rgb(color);
  c.globalCompositeOperation = "source-over";
  c.fillStyle = "#0b0c0f";
  c.fillRect(0, 0, w, h);
  c.globalCompositeOperation = "lighter";
  for (let i = 0; i < 6; i++) {
    const x = w * (0.5 + 0.45 * Math.sin(t * (0.09 + 0.03 * seed(i)) + i * 1.9));
    const y = h * (0.5 + 0.42 * Math.cos(t * (0.07 + 0.04 * seed(i + 9)) + i * 2.7));
    const size = h * (0.55 + 0.35 * seed(i + 20));
    const cold = i % 2;
    const by = 0.16 + 0.05 * Math.sin(t * 0.3 + i);
    const mix = (v: number, to: number) => Math.round(cold ? v * 0.35 + to * 0.65 : v);
    const tone = `${mix(r, 30)},${mix(g, 80)},${mix(b, 190)}`;
    const f = c.createRadialGradient(x, y, 0, x, y, size);
    f.addColorStop(0, `rgba(${tone},${by * 1.6})`);
    f.addColorStop(0.5, `rgba(${tone},${by * 0.6})`);
    f.addColorStop(1, `rgba(${tone},0)`);
    c.fillStyle = f;
    c.fillRect(0, 0, w, h);
  }
};

const stars: Draw = (c, w, h, t, color) => {
  c.globalCompositeOperation = "source-over";
  c.fillStyle = "#0b0c0f";
  c.fillRect(0, 0, w, h);
  c.lineCap = "round";
  for (let i = 0; i < 320; i++) {
    const turn = t * 0.07 + seed(i + 1000);
    const z = 1 - (turn % 1); // 1 is far, 0 is here
    const round = Math.floor(turn);
    const a = seed(i * 3 + round * 7) * Math.PI * 2;
    const far = 0.06 + 0.9 * seed(i * 5 + round * 11);
    const at = (k: number) => [w / 2 + (Math.cos(a) * far * h * 0.32) / k, h / 2 + (Math.sin(a) * far * h * 0.32) / k] as const;
    const [x, y] = at(z + 0.02);
    if (x < -20 || y < -20 || x > w + 20 || y > h + 20) continue;
    const [px, py] = at(z + 0.032);
    c.globalAlpha = Math.min(1, (1 - z) * 1.6);
    c.strokeStyle = i % 5 ? "#ffffff" : color;
    c.lineWidth = Math.max(0.6, (1 - z) * h * 0.0045);
    c.beginPath();
    c.moveTo(px, py);
    c.lineTo(x, y);
    c.stroke();
  }
  c.globalAlpha = 1;
};

const bubbles: Draw = (c, w, h, t, color) => {
  const [r, g, b] = rgb(color);
  c.globalCompositeOperation = "source-over";
  c.fillStyle = "#0b0c0f";
  c.fillRect(0, 0, w, h);
  for (let i = 0; i < 34; i++) {
    const size = h * (0.03 + 0.12 * seed(i + 40) ** 2);
    const up = (t * (0.018 + 0.03 * seed(i + 70)) + seed(i)) % 1;
    const y = h + size - up * (h + size * 2);
    const x = w * seed(i + 100) + Math.sin(t * 0.35 + i) * h * 0.04;
    const f = c.createRadialGradient(x - size * 0.35, y - size * 0.35, size * 0.05, x, y, size);
    f.addColorStop(0, `rgba(255,255,255,0.5)`);
    f.addColorStop(0.3, `rgba(${r},${g},${b},0.22)`);
    f.addColorStop(1, `rgba(${r},${g},${b},0.5)`);
    c.globalAlpha = Math.min(1, Math.min(up, 1 - up) * 8) * 0.8;
    c.fillStyle = f;
    c.beginPath();
    c.arc(x, y, size, 0, Math.PI * 2);
    c.fill();
  }
  c.globalAlpha = 1;
};

// Soft shapes are drawn small and grow without being noticed; thin lines need every dot.
const DRAWN: Partial<Record<SaverStyle, { draw: Draw; height: number }>> = { aurora: { draw: aurora, height: 180 }, stars: { draw: stars, height: 1080 }, bubbles: { draw: bubbles, height: 720 } };

function Drawn({ style, color }: { style: SaverStyle; color: string }) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const el = ref.current;
    const c = el?.getContext("2d", { alpha: false });
    const it = DRAWN[style];
    if (!el || !c || !it) return;
    let frame = 0;
    const go = (ms: number) => {
      const h = Math.min(it.height, Math.max(90, Math.round(el.clientHeight * devicePixelRatio)));
      if (el.height !== h) { el.height = h; el.width = Math.round((h * 16) / 9); }
      it.draw(c, el.width, el.height, 40 + ms / 1000, color);
      frame = requestAnimationFrame(go);
    };
    frame = requestAnimationFrame(go);
    return () => cancelAnimationFrame(frame);
  }, [style, color]);
  return <canvas ref={ref} aria-hidden />;
}

/** The logo, or the words, that goes from side to side and changes colour when it touches. */
function Bounce({ v, files }: { v: Saver; files: string }) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = ref.current;
    const room = el?.parentElement;
    if (!el || !room) return;
    let frame = 0;
    const back = (d: number, side: number) => { const n = Math.floor(d / side); return { at: n % 2 ? side - (d - n * side) : d - n * side, n }; };
    const go = (ms: number) => {
      const h = room.clientHeight;
      const x = back((ms / 1000) * h * 0.17 + h * 0.3, Math.max(1, room.clientWidth - el.offsetWidth));
      const y = back((ms / 1000) * h * 0.12 + h * 0.2, Math.max(1, h - el.offsetHeight));
      el.style.transform = `translate(${x.at}px, ${y.at}px)`;
      el.style.filter = (x.n + y.n) % 6 ? `hue-rotate(${((x.n + y.n) % 6) * 60}deg)` : "";
      frame = requestAnimationFrame(go);
    };
    frame = requestAnimationFrame(go);
    return () => cancelAnimationFrame(frame);
  }, []);
  const logo = v.items[0];
  return <div ref={ref} className="v-jump" style={{ color: v.color }}>{logo ? <img src={files + encodeURIComponent(logo.file)} alt="" /> : v.text || "Volvemos en un momento"}</div>;
}

const time = () => new Date().toLocaleTimeString("es", { hour: "2-digit", minute: "2-digit", hour12: false });
function Clock() {
  const [now, setNow] = useState(time);
  useEffect(() => {
    const t = setInterval(() => setNow(time()), 1000);
    return () => clearInterval(t);
  }, []);
  return <div className="v-clock">{now}</div>;
}

const ALBUM: Graphic = { ...fresh("ads"), size: 100 };

export function SaverView({ v, files, className = "", style }: { v: Saver; files: string; className?: string; style?: React.CSSProperties }) {
  const words = v.style === "bounce" && !v.items.length ? "" : v.text; // it is the one that moves
  return (
    <div className={`v ${className}`} style={style}>
      {v.style === "photos" ? (v.items.length ? <div className="g-stage"><Ads key={v.items.map((i) => i.file).join()} g={{ ...ALBUM, items: v.items }} files={files} /></div> : null) : v.style === "bounce" ? <Bounce v={v} files={files} /> : <Drawn style={v.style} color={v.color} />}
      {words || v.clock ? <div className="v-words" data-low={v.style === "photos" || v.style === "bounce" || undefined}>{words ? <div className="v-text">{words}</div> : null}{v.clock ? <Clock /> : null}</div> : null}
    </div>
  );
}
