import { describe, expect, it } from "vitest";
import type { State } from "./api";
import { checkWords, clock, health, wordsFor } from "./words";

const state = (over: object) => ({ takes: [{ id: "a", name: "Lucía" }, { id: "b", name: "Mesa" }], mics: [], networks: [], late: 0, saveError: false, output: { address: "srt://tv.example:1", kbps: 6000, height: 1080, fps: 30 }, ...over }) as unknown as State;

describe("words", () => {
  it("writes the time", () => {
    expect([clock(0), clock(65), clock(3661)]).toEqual(["00:00", "01:05", "1:01:01"]);
  });
  it("says one thing about the air", () => {
    expect(health(state({})).text).toBe("Listo para salir");
    expect(health(state({ output: { address: "" } })).tone).toBe("warn");
    expect(health(state({ air: { mbps: 6.1, kbps: 6000 } })).text).toBe("Todo bien: 6,1 Mbit/s");
    expect(health(state({ air: { mbps: 2, kbps: 2000 } })).text).toContain("la calidad bajó a 2,0 Mbit/s");
    expect(health(state({ air: { broken: true, why: "password" } }))).toEqual({ tone: "bad", text: "El servidor no acepta la clave de la dirección. Reintentando." });
  });
  it("names the takes without a picture", () => {
    expect(checkWords({ id: "cameras", state: "warn", why: "dark", about: ["a", "b"] }, state({})).text).toBe("Sin imagen: Lucía y Mesa.");
  });
  it("never shows a bare error", () => {
    expect(wordsFor(new Error("boom"))).toBe("No se pudo hacer. Inténtalo otra vez.");
  });
});
