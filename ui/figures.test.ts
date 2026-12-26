import { expect, test } from "vitest";
import type { State, Stats } from "./api";
import { groups, type Figure } from "./figures";

const s = (more: object) => ({ freeGB: 40, late: 0, restart: false, output: { fps: 30 }, networks: [], air: null, recording: null, ...more }) as unknown as State;
const use = { cpu: 20, mb: 4096, gpu: 97, encode: 0 };
const n = (more: object) => ({ ready: true, machine: { all: use, own: { ...use, cpu: 5, mb: 700 }, totalMB: 8192 }, fps: 30, drawMs: 1, lostPct: 0, recMB: 0, recLeft: -1, ...more }) as Stats;
const all = (a: State, b: Stats | null) => Object.fromEntries(groups(a, b, 100_000).flatMap((g) => g.figures.map((f) => [f.id, f]))) as Record<string, Figure>;

test("each number, and only what matters in color", () => {
  const calm = all(s({}), n({}));
  expect(calm.memory).toMatchObject({ value: "50 %", more: "4,0 de 8 GB", tone: "" });
  expect(calm["own-memory"]?.value).toBe("700 MB");
  expect(calm.idle?.value).toBe("Fuera del aire");
  expect(Object.values(calm).every((f) => f.tone === "")).toBe(true); // a busy card that draws everything in time is not a fault
  expect(all(s({ late: 6, freeGB: 1 }), n({ fps: 20 }))).toMatchObject({ gpu: { tone: "bad" }, late: { tone: "bad" }, fps: { tone: "bad" }, disk: { tone: "bad" } });
});

test("before the first measure, and without the numbers of the card", () => {
  expect(all(s({}), null).cpu?.value).toBe("–");
  const old = all(s({}), n({ machine: { all: { ...use, gpu: -1 }, own: { ...use, gpu: -1 }, totalMB: 8192 } }));
  expect(old.gpu).toBeUndefined();
  expect(old["own-gpu"]).toBeUndefined();
});

test("the air", () => {
  const air = { since: 40, mbps: 5.2, kbps: 5000, broken: 0, dropped: 0, many: true, behindSec: 0.2 };
  const nets = [
    { id: "c", name: "Cable", on: true, state: "live", mbps: 3, rttMs: 40, loss: 0, share: 58, mb: 12 }, { id: "w", name: "Wi-Fi", on: true, state: "live", mbps: 2.2, rttMs: 25, loss: 4, share: 42, mb: 9 },
    { id: "o", name: "Otra", on: true, state: "silent", mbps: 0, rttMs: 0, loss: 0 }, { id: "x", name: "Apagada", on: false, state: "off" },
  ];
  const good = all(s({ air, networks: nets, recording: { since: 90 } }), n({ lostPct: 1, recMB: 2048, recLeft: 7.4 }));
  expect(good).toMatchObject({ time: { value: "01:00" }, rate: { value: "5,2 Mbit/s", tone: "" }, lost: { tone: "warn" }, links: { value: "2 de 3", tone: "" }, queue: { value: "0,2 s" }, "link-c": { value: "3,0 Mbit/s", more: "58 % de la señal, demora 40 ms, pierde 0,0 %, lleva 12 MB", tone: "" }, "link-w": { tone: "warn" }, "link-o": { value: "sin respuesta", tone: "bad" }, file: { value: "00:10", more: "2,0 GB" }, disk: { more: "Alcanza para 7 h de grabación" } });
  expect(all(s({ air: { ...air, broken: 50 } }), n({}))).toMatchObject({ rate: { value: "nada", tone: "bad" }, links: { tone: "bad" } });
});
