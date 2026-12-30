/** Something that goes on air by itself: a file, or a take. */
export interface Entry { take?: string; input?: number; file?: string; name?: string; seconds: number }
export interface List { id: string; name: string; random: boolean; items: Entry[] }
export interface Block { days: number[]; at: string; list: string }
export interface Cameras { steps: Entry[]; random: boolean; cut: boolean; way: "" | "beat" | "voice"; voices: { mic: string; take?: string; input?: number }[]; wide: string; wideInput?: number; leastSec: number }
export interface Auto {
  cameras: Cameras;
  /** Among the cameras of the ATEM. */
  mixer: Cameras;
  /** Among the scenes and those cameras. */
  both: Cameras;
  channel: { lists: List[]; list: string; blocks: Block[]; exact: boolean; fade: boolean };
  ads: { items: Entry[]; everyMin: number; count: number };
  on: boolean;
}
export interface DeskPilot { held: boolean; wait: boolean; input: number; next: number; ends: number }
export interface Pilot { mode: "" | "cameras" | "both" | "channel"; held: boolean; ads: boolean; take: string; input: number; name: string; next: string; nextTake: string; nextInput: number; ends: number; list: string; block: number; skipped: string }

const VIDEO = /\.(mp4|webm|mov|mkv|avi|ts|m4v)$/i;
export const isVideo = (e: Entry) => VIDEO.test(e.file ?? "");

/** A time as it is said: 8 s, 2 min, 1 h 30 min. */
export function lasts(seconds: number): string {
  const h = Math.floor(seconds / 3600);
  const m = Math.floor(seconds / 60) % 60;
  const s = seconds % 60;
  return [h ? `${h} h` : "", m ? `${m} min` : "", s || (!h && !m) ? `${s} s` : ""].filter(Boolean).join(" ");
}

export const DAYS = [{ id: 1, name: "Lunes", short: "L" }, { id: 2, name: "Martes", short: "M" }, { id: 3, name: "Miércoles", short: "X" }, { id: 4, name: "Jueves", short: "J" }, { id: 5, name: "Viernes", short: "V" }, { id: 6, name: "Sábado", short: "S" }, { id: 0, name: "Domingo", short: "D" }];

/** An hour as it was typed, tidied: 8, 8:5, 0830 and 20:00 are all right. */
export function hour(text: string): string | null {
  const m = /^(\d{1,2})(?:[:.\s]?(\d{1,2}))?$/.exec(text.trim());
  if (!m) return null;
  const h = Number(m[1]);
  const min = Number(m[2] ?? 0);
  return h < 24 && min < 60 ? `${String(h).padStart(2, "0")}:${String(min).padStart(2, "0")}` : null;
}
