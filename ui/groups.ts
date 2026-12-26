import type { Take } from "./api";

/** The groups in use, in the order in which their takes are. */
export const groupsOf = (takes: Take[]) => [...new Set(takes.map((t) => t.group ?? "").filter(Boolean))];
/** Words as they are looked for: without accents or capitals. */
export const plain = (s: string) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
