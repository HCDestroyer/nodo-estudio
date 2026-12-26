import { useState } from "react";
import { Button, Spinner } from "@heroui/react";
import { AlertTriangle, CheckCircle2, XCircle } from "lucide-react";
import { act, type Check, type State } from "./api";
import type { View } from "./Header";
import { checkWords, say } from "./words";

const ICON = { ok: CheckCircle2, warn: AlertTriangle, bad: XCircle };
const TONE = { ok: "text-[var(--accent)]", warn: "text-[var(--amber)]", bad: "text-[var(--air-text)]" };
const FIX = { live: "Ver las escenas", sound: "Elegir sonido", output: "Abrir ajustes", add: "Agregar escena" };

function Line({ c, s, onView }: { c: Check; s: State; onView: (v: View) => void }) {
  const w = checkWords(c, s);
  const Icon = c.state === "busy" ? null : ICON[c.state];
  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 py-4" data-testid="check" data-id={c.id} data-state={c.state}>
      {Icon ? <Icon size={24} aria-hidden className={`shrink-0 ${TONE[c.state as keyof typeof TONE]}`} /> : <Spinner size="sm" />}
      <div className="min-w-0 flex-1 basis-60"><h3 className="font-semibold">{w.title}</h3><p className="text-sm text-[var(--muted)]">{w.text}</p></div>
      {w.fix && c.state !== "ok" ? <Button variant="secondary" onPress={() => onView(w.fix === "output" ? "output" : w.fix === "add" ? "add" : "live")}>{c.id === "server" || c.id === "platforms" ? "Elegir destino" : FIX[w.fix]}</Button> : null}
    </li>
  );
}

/** Looks at everything before the air: what fails is seen here and not by the audience. */
export function Review({ s, onView }: { s: State; onView: (v: View) => void }) {
  const [busy, setBusy] = useState(false);
  const checks = s.review.checks ?? [];
  const bad = checks.filter((c) => c.state === "bad");
  const warn = checks.filter((c) => c.state === "warn");
  // A server that does not answer now may answer in a while, and the program keeps calling: only what cannot start stops it.
  const cannot = checks.some((c) => c.id === "server" && (c.why === "none" || c.why === "address"));
  const head = s.review.running ? "Revisando todo" : !checks.length ? "Revisión" : bad.length ? "Hay algo que arreglar" : warn.length ? "Puedes salir, pero mira esto" : "Todo listo para salir";
  const start = () => {
    setBusy(true);
    act("startAir").then(() => onView("live"), say).finally(() => setBusy(false));
  };
  const rehearse = () => act("startRecording").then(() => onView("live"), say);
  return (
    <main className="min-h-0 flex-1 overflow-y-auto p-5">
      <div className="mx-auto flex max-w-3xl flex-col gap-5">
        <h2 className="text-2xl font-semibold" role="status">{head}</h2>
        <ul className="divide-y divide-[var(--separator)] rounded-2xl bg-[var(--surface)] px-5">{checks.map((c) => <Line key={c.id} c={c} s={s} onView={onView} />)}</ul>
        <div className="flex flex-wrap items-center gap-3">
          <Button size="lg" className="big-button min-h-13 px-7 text-base font-bold" isDisabled={busy || cannot || Boolean(s.air) || !checks.length} onPress={start} data-testid="start">{s.review.running && !cannot ? "Salir sin esperar" : "Salir al aire"}</Button>
          {s.recording ? null : <Button size="lg" variant="secondary" className="big-button min-h-13" onPress={rehearse}>Ensayar sin publicar</Button>}
          <Button size="lg" variant="ghost" className="big-button min-h-13" isDisabled={s.review.running} onPress={() => act("check").catch(say)}>Revisar otra vez</Button>
          <Button size="lg" variant="ghost" className="big-button min-h-13" onPress={() => onView("live")}>Volver</Button>
        </div>
        <p className="text-sm text-[var(--muted)]">El ensayo solo graba en esta computadora: nadie lo ve.</p>
      </div>
    </main>
  );
}
