import { useEffect, useState } from "react";
import { Spinner } from "@heroui/react";
import { Check } from "lucide-react";
import { act, type State } from "./api";
import { Code } from "./Fields";
import { say } from "./words";

/** How to make a phone a camera: the code sets its program up by itself. */
export function PhoneGuide({ s, id }: { s: State; id: string }) {
  const [link, setLink] = useState<{ url: string; link: string } | null>(null);
  useEffect(() => { act<{ url: string; link: string }>("phone", { id }).then(setLink).catch(say); }, [id]);
  const here = s.has[id];
  return (
    <div className="flex flex-wrap items-start gap-6">
      {link ? <Code text={link.link} label="Código para el teléfono" /> : <Spinner />}
      <div className="flex min-w-0 flex-1 basis-64 flex-col gap-4">
        <ol className="flex list-decimal flex-col gap-2 pl-5">
          <li>Conecta el teléfono a la misma red que esta computadora.</li>
          <li>Instala Moblin en el iPhone, si no lo tiene, y escanea el código con la cámara.</li>
          <li>Acepta abrirlo en Moblin y pulsa transmitir.</li>
        </ol>
        <p role="status" className="flex items-center gap-2 font-medium" data-testid="phone-state">
          {here ? <><Check size={18} aria-hidden className="text-[var(--accent)]" />El teléfono ya se ve</> : <><Spinner size="sm" />Esperando al teléfono</>}
        </p>
        <p className="text-sm text-[var(--muted)]">La primera vez, Windows pregunta si permite la conexión: acéptala en redes privadas.</p>
        {link ? <p className="break-all text-[13px] text-[var(--muted)]">Con otro programa que envíe por SRT, como Larix en Android, usa esta dirección: <span className="select-all font-mono">{link.url}</span></p> : null}
      </div>
    </div>
  );
}
