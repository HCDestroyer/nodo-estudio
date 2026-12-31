import type { Space } from "./space";
import { useSyncExternalStore } from "react";
import type { Graphic } from "./graphics/Graphic";
import type { Auto, DeskPilot, Pilot } from "./auto/types";
import type { Pad } from "./buttons-words";
import type { PrompterText } from "./Prompter";
import type { Saver } from "./SaverView";

export type Kind = "camera" | "phone" | "screen" | "window" | "image" | "video" | "mix" | "web" | "stream" | "saver" | "wait";

export interface Take {
  id: string; name: string; kind: Kind; device?: string; file?: string; url?: string; port?: number; layout?: string; parts?: string[]; places?: unknown[]; loop?: boolean; zoom?: number;
  title?: string; subtitle?: string; sound: boolean; volume: number; muted: boolean; listen?: boolean; mixer?: Mixer; saver?: Saver; group?: string;
}
/** The ATEM that sends a camera. */
export interface Mixer { by: "usb" | "net"; address?: string; names?: Record<number, { title: string; subtitle: string }> }
export interface MixerInput { id: number; name: string; camera: boolean; kind?: "still" | "black" }
export interface MixerState { take: string; by: "usb" | "net"; on: boolean; why: string; model: string; inputs: MixerInput[]; program: number; preview: number; moving: boolean }
export interface Mic { id: string; name: string; device: string; system?: boolean; volume: number; muted: boolean; delayMs: number; listen?: boolean }
/** Where the person who makes the program listens; nothing of it goes on air. */
export interface Ears { device: string; name: string; program: boolean }
export interface Output {
  address: string; kbps: number; height: number; fps: number; recordOnAir: boolean; folder: string; off: string[]; more: string[]; startup: boolean; autoQuality: boolean; light: boolean; emergencyCut: boolean; keepSync: boolean;
}
export interface Network { id: string; extra: boolean; name: string; kind: string; on: boolean; state: string; mbps: number; gives: number; rttMs: number; loss: number; share: number; mb: number }
export interface Check { id: string; state: "busy" | "ok" | "warn" | "bad"; why?: string; about?: string[]; value?: number }
export interface Air { since: number; mbps: number; kbps: number; broken: number; why: string; ending: boolean; dropped: number; many: boolean; behindSec: number }
export interface NodoTarget { id: string; name: string; platform: string; off: boolean; words: boolean; title: string; state: string; error: string; viewers: number; counted: boolean; watch: string; own: boolean; url: string; hasKey: boolean }
/** The broadcast of the server this studio is connected to. */
export interface NodoState {
  server: string; alone: boolean; trouble: "" | "gone" | "silent"; known: boolean; name: string; title: string; description: string; state: string; error: string;
  targets: NodoTarget[]; links: boolean; takes: boolean; opening: boolean; closing: boolean;
}
/** What is kept in memory to be seen again. */
export interface ReplaySettings { on: boolean; seconds: number; sources: string[]; last: number; speed: number; tag: boolean }
export interface Again {
  held: Record<string, number>; failed: string[]; busy: string; playing: { clip: string; name: string; speed: number; ends: number } | null;
  clips: { id: string; source: string; name: string; at: number; kept: boolean }[]; memory: number; most: number;
}
export interface Panel { id: string; name: string; takes: number; used: number; open: boolean }
export interface State {
  prompter: PrompterText; buttons: Pad[]; reel: string; lit: string[]; replay: ReplaySettings; again: Again; cut: boolean; lostNets: string[] | null;
  panel: string; panels: Panel[]; auto: Auto; pilot: Pilot | null; deskPilot: DeskPilot | null;
  name: string; takes: Take[]; mics: Mic[]; preview: string; program: string; fadeMs: number; graphics: Graphic[]; designs: Graphic[]; output: Output; ears: Ears; space: Space; earsHeld: boolean;
  has: Record<string, boolean>; air: Air | null; nodo: NodoState | null; mixer: MixerState | null; recording: { since: number; file: string; ending: boolean } | null; networks: Network[];
  review: { checks: Check[] | null; at: number; running: boolean };
  encoder: "card" | "processor"; folder: string; freeGB: number; late: number; notice: string; saveError: boolean; version: string; restart: boolean; native: boolean; closing: boolean; noWeb: boolean; warming: boolean; making?: { name: string; percent: number } | null;
}
export interface Device { id: string; name: string }
export interface Devices { cameras: Device[]; screens: Device[]; windows: Device[]; mics: Device[]; speakers: Device[]; playing: string }
export type Levels = Record<string, number>;

/** What the program answers when it cannot: a code the page puts in words. */
export class Refused extends Error {}

let state: State | null = null;
let connected = false;
let levels: Levels = {};
const listeners = new Set<() => void>();
const levelListeners = new Set<(l: Levels) => void>();
const tell = () => listeners.forEach((f) => f());

export function connect() {
  const events = new EventSource("api/events");
  events.addEventListener("state", (e) => {
    state = JSON.parse((e as MessageEvent<string>).data) as State;
    connected = true;
    tell();
  });
  events.addEventListener("levels", (e) => {
    levels = (JSON.parse((e as MessageEvent<string>).data) as Levels | null) ?? {};
    levelListeners.forEach((f) => f(levels));
  });
  events.onerror = () => {
    connected = false;
    tell();
  };
  return () => events.close();
}

const subscribe = (f: () => void) => {
  listeners.add(f);
  return () => void listeners.delete(f);
};
export const useStudio = () => useSyncExternalStore(subscribe, () => state);
export const useConnected = () => useSyncExternalStore(subscribe, () => connected);

/** Sound levels come ten times a second: they are drawn without React. */
export function onLevels(f: (l: Levels) => void) {
  levelListeners.add(f);
  return () => void levelListeners.delete(f);
}

/** Waits for the next levels, or for so many milliseconds: in silence they do not come. */
export const nextLevels = (ms: number) => new Promise<void>((ok) => {
  const done = () => { clearTimeout(t); stop(); ok(); };
  const t = setTimeout(done, ms);
  const stop = onLevels(done);
});

async function read<T>(r: Response): Promise<T> {
  const body = (await r.json().catch(() => null)) as (T & { error?: string }) | null;
  if (!r.ok) throw new Refused(body?.error ?? "lost");
  return body as T;
}

export async function act<T = unknown>(what: string, more: Record<string, unknown> = {}): Promise<T> {
  let r: Response;
  try {
    r = await fetch("api/do", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ do: what, ...more }) });
  } catch {
    throw new Refused("lost");
  }
  return read<T>(r);
}

/** Opens Windows' dialog; nothing when the person changes their mind. */
export const pick = async (kind: "image" | "video" | "logo" | "over" | "ads" | "list" | "folder") => (await act<{ paths: string[] | null }>("pick", { kind })).paths ?? [];

export interface Use { cpu: number; mb: number; gpu: number; encode: number }
export interface Stats { ready: boolean; machine: { all: Use; own: Use; totalMB: number }; fps: number; drawMs: number; lostPct: number; recMB: number; recLeft: number }
export const stats = async () => read<Stats>(await fetch("api/stats"));

export async function devices(): Promise<Devices> {
  return read<Devices>(await fetch("api/devices"));
}
