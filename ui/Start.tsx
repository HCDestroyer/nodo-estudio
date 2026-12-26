import { Button } from "@heroui/react";
import { Check } from "lucide-react";
import type { State } from "./api";

/** What is missing the first time, in order. It goes away once there is something to see and to hear. */
export function Start({ s, onAdd, onSound, onOutput }: { s: State; onAdd: () => void; onSound: () => void; onOutput: () => void }) {
  const seen = s.takes.some((t) => t.kind !== "wait");
  const heard = s.mics.length > 0 || s.takes.some((t) => t.sound);
  if (seen && heard || s.air || s.recording) return null;
  const steps = [
    { id: "take", done: seen, title: "Agrega una cámara", text: "O tu pantalla, un video o un teléfono", go: "Agregar", on: onAdd },
    { id: "sound", done: heard, title: "Elige el sonido", text: "Un micrófono, una consola o esta computadora", go: "Elegir", on: onSound },
    { id: "output", done: Boolean(s.output.address), title: "Elige a dónde sale", text: "YouTube, Facebook u otro. Para solo grabar no hace falta", go: "Elegir", on: onOutput },
  ];
  const next = steps.find((x) => !x.done)?.id;
  return (
    <section aria-labelledby="start" className="rounded-2xl bg-[var(--surface)] px-5 py-4" data-testid="first-steps">
      <h2 id="start" className="text-base font-semibold">Para empezar</h2>
      <ol className="flex flex-wrap gap-x-8">
        {steps.map((x, i) => (
          <li key={x.id} className="flex min-w-0 flex-[1_1_18rem] items-center gap-3 py-3" data-testid={`step-${x.id}`} data-done={x.done}>
            <span aria-hidden className={`grid size-8 shrink-0 place-items-center rounded-full text-sm font-semibold ${x.done ? "bg-[var(--accent)] text-black" : "bg-[var(--surface-tertiary)]"}`}>{x.done ? <Check size={17} /> : i + 1}</span>
            <div className="min-w-0 flex-1"><p className="text-[15px] font-medium">{x.title}{x.done ? <span className="sr-only">: listo</span> : null}</p><p className="text-[13px] text-[var(--muted)]">{x.text}</p></div>
            {x.done ? null : <Button size="sm" variant={next === x.id ? "primary" : "secondary"} className="min-h-10" onPress={x.on} aria-label={`${x.go}: ${x.title.toLowerCase()}`}>{x.go}</Button>}
          </li>
        ))}
      </ol>
    </section>
  );
}
