import { expect, test } from "vitest";
import { KINDS, STYLES } from "./graphics/styles";
import { MODES } from "./modes";

test("every mode is made of what there is", () => {
  expect(MODES.map((m) => m.id)).toEqual(["deportes", "noticias", "canal", "irl", "concierto", "entrevista", "iglesia"]);
  for (const m of MODES) {
    const { graphics } = m.make();
    expect(graphics.length, m.id).toBeGreaterThan(1);
    for (const g of graphics) {
      expect(g.name, m.id).toBeTruthy();
      expect(KINDS.some((k) => k.id === g.kind)).toBe(true);
      const styles = STYLES[g.kind];
      if (styles) expect(styles.map((x) => x.id), `${m.id} ${g.kind}`).toContain(g.style);
    }
    expect(m.make().graphics[0]).not.toBe(graphics[0]);
  }
});
