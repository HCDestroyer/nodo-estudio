import type { Item } from "./Graphic";

/** How much the clock of this device is off that of the computer of the studio. */
export const skew = { ms: 0 };

export interface Team { name: string; color: string; points: number; extra: number; logo?: Item }
export interface Score { sport: string; home: Team; away: Team; period: number; added: number; timed: boolean; adWay: "" | "below" | "side" | "turn"; adEvery: number; adGoal: boolean; adWord: string }
/** A stopwatch, kept as the moment it began (as in estudio/score.go). */
export interface Watch { on: boolean; ms: number; at: number; down: boolean; length: number }

export interface Sport { id: string; name: string; periods: { short: string; name: string; from: number }[]; timed: boolean; down: boolean; length: number; by: number[]; extra: string; adds: boolean }
const parts = (n: number, short: (i: number) => string, name: (i: number) => string, step = 0) => Array.from({ length: n }, (_, i) => ({ short: short(i + 1), name: name(i + 1), from: i * step }));
const quarter = parts(4, (i) => `${i}C`, (i) => `${i}.er cuarto`.replace("2.er", "2.º").replace("4.er", "4.º"));

export const SPORTS: [Sport, ...Sport[]] = [
  { id: "futbol", name: "Fútbol", periods: [{ short: "1T", name: "Primer tiempo", from: 0 }, { short: "2T", name: "Segundo tiempo", from: 2700 }, { short: "TE1", name: "Extra 1", from: 5400 }, { short: "TE2", name: "Extra 2", from: 6300 }, { short: "PEN", name: "Penales", from: 0 }], timed: true, down: false, length: 0, by: [1], extra: "", adds: true },
  { id: "basquet", name: "Baloncesto", periods: [...quarter, { short: "TE", name: "Extra", from: 0 }], timed: true, down: true, length: 600, by: [1, 2, 3], extra: "Faltas", adds: false },
  { id: "futsal", name: "Fútbol sala", periods: [{ short: "1T", name: "Primer tiempo", from: 0 }, { short: "2T", name: "Segundo tiempo", from: 0 }, { short: "TE", name: "Extra", from: 0 }], timed: true, down: true, length: 1200, by: [1], extra: "Faltas", adds: false },
  { id: "voleibol", name: "Voleibol", periods: parts(5, (i) => `S${i}`, (i) => `Set ${i}`), timed: false, down: false, length: 0, by: [1], extra: "Sets", adds: false },
  { id: "beisbol", name: "Béisbol", periods: parts(12, (i) => `E${i}`, (i) => `Entrada ${i}`), timed: false, down: false, length: 0, by: [1], extra: "", adds: false },
  { id: "otro", name: "Otro", periods: parts(6, (i) => `${i}`, (i) => `Parte ${i}`), timed: true, down: false, length: 0, by: [1, 5], extra: "", adds: false },
];
export const sportOf = (id: string): Sport => SPORTS.find((s) => s.id === id) ?? SPORTS[0];
export const watchOf = (s: Sport): Watch => ({ on: false, ms: 0, at: 0, down: s.down, length: s.length });

export const firstScore = (): Score => ({
  sport: SPORTS[0].id, home: { name: "", color: "#1f6feb", points: 0, extra: 0 }, away: { name: "", color: "#e5383b", points: 0, extra: 0 }, period: 0, added: 0, timed: true, adWay: "", adEvery: 5, adGoal: false, adWord: "",
});

/** What a stopwatch says, in seconds: one that counts down says 0 only at the very end. */
export function reads(w: Watch, now: number): number {
  const ms = w.on ? w.ms + Math.max(0, now - w.at) : w.ms;
  return w.down ? Math.ceil(Math.max(0, w.length * 1000 - ms) / 1000) : Math.floor(ms / 1000);
}
/** 90 minutes are 90:00, as in the games. */
export const said = (s: number) => `${String(Math.floor(s / 60)).padStart(2, "0")}:${String(s % 60).padStart(2, "0")}`;
/** Minutes and seconds as someone writes them: 12:30, 12.30 or 12. */
export function typed(text: string): number | null {
  const m = /^\s*(\d{1,4})(?:\s*[:.,]\s*([0-5]?\d))?\s*$/.exec(text);
  return m ? Number(m[1]) * 60 + Number(m[2] ?? 0) : null;
}
