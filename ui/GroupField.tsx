import { Button } from "@heroui/react";
import type { Take } from "./api";
import { Field } from "./Fields";
import { groupsOf } from "./groups";

/** In which group a take is kept: one of those there are, or a new one. */
export function GroupField({ takes, value, onChange }: { takes: Take[]; value: string; onChange: (v: string) => void }) {
  const groups = groupsOf(takes);
  return (
    <div className="flex flex-col gap-2">
      <Field label="Grupo" value={value} onChange={onChange} placeholder="Cámaras" help="Para encontrarla rápido cuando hay muchas. Puede ir vacío." testId="take-group" />
      {groups.length ? <div role="group" aria-label="Grupos que ya hay" className="flex flex-wrap gap-2">{groups.map((g) => <Button key={g} size="sm" variant="secondary" aria-pressed={g === value} className={g === value ? "ring-2 ring-[var(--accent)]" : ""} onPress={() => onChange(g === value ? "" : g)}>{g}</Button>)}</div> : null}
    </div>
  );
}
