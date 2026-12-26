import { useEffect } from "react";
import { act, type State } from "./api";
import { Ask } from "./Dialog";
import { say } from "./words";

/** The X of the window was pressed while on air or recording: nothing is cut without a yes. */
export function Closing({ s }: { s: State }) {
  const live = Boolean(s.air || s.recording);
  const answer = (on: boolean) => void act("closing", { on }).catch(say);
  useEffect(() => {
    if (s.closing && !live) answer(false); // it ended by itself meanwhile
  }, [s.closing, live]);
  const what = s.air ? (s.recording ? "la transmisión y la grabación se cortan" : "la transmisión se corta") : "la grabación termina";
  return (
    <Ask open={s.closing && live} onClose={() => answer(false)} title="¿Cerrar de todos modos?" yes="Cerrar Nodo Estudio" danger onYes={() => answer(true)}>
      <p>{s.air ? "Estás al aire" : "Estás grabando"}: si cierras, {what}.{s.recording ? " Lo grabado hasta ahora se guarda." : ""}</p>
    </Ask>
  );
}
