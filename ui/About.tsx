import { Button } from "@heroui/react";
import { act } from "./api";
import { Dialog } from "./Dialog";
import { say } from "./words";

/** What the program carries: the same list as NOTICE.md. */
const CREDITS: [string, string, string][] = [
  ["OBS Studio 32.2.2", "Motor de video y sus complementos, sin cambios", "GPL‑2.0 o posterior"],
  ["FFmpeg y x264", "Leer, codificar y grabar", "GPL‑3.0 y GPL‑2.0, o posteriores"],
  ["libsrt, librist, curl y zlib", "Señales por red", "MPL‑2.0, BSD, curl y zlib"],
  ["Chromium (CEF) y obs-browser", "Páginas web y gráficos", "BSD y GPL‑2.0 o posterior"],
  ["Qt 6", "Lo necesita obs-browser", "LGPL‑3.0"],
  ["gosrt y go-webview2", "Envío por SRT y la ventana", "MIT"],
  ["React, HeroUI, Lucide y qrcode", "La interfaz", "MIT, Apache‑2.0 e ISC"],
];

export function About({ version, open, onClose }: { version: string; open: boolean; onClose: () => void }) {
  return (
    <Dialog open={open} onClose={onClose} title="Acerca de Nodo Estudio" size="lg" footer={(
      <>
        <Button variant="secondary" onPress={() => act("openLicences").catch(say)}>Ver las licencias completas</Button>
        <Button onPress={onClose}>Cerrar</Button>
      </>
    )}>
      <div className="flex flex-col gap-5" data-testid="about">
        <div className="flex flex-col gap-1">
          <p className="text-lg font-semibold">Nodo Estudio {version}</p>
          <p>© 2026 HC Destroyer</p>
          <p className="text-sm text-[var(--muted)]">Programa libre con licencia GPL‑3.0 o posterior. Puedes usarlo, estudiarlo, cambiarlo y repartirlo con la misma licencia. No tiene garantía.</p>
          <p className="break-words text-sm text-[var(--muted)]">Su código: github.com/HCDestroyer/nodo-estudio</p>
        </div>
        <div className="flex flex-col gap-3">
          <h3 className="text-base font-semibold">Está hecho con</h3>
          <ul className="flex flex-col gap-3">
            {CREDITS.map(([name, use, licence]) => (
              <li key={name} className="flex flex-wrap items-baseline justify-between gap-x-4">
                <span className="min-w-0"><span className="font-medium">{name}</span><span className="block text-sm text-[var(--muted)]">{use}</span></span>
                <span className="text-sm text-[var(--muted)]">{licence}</span>
              </li>
            ))}
          </ul>
        </div>
        <p className="text-[13px] text-[var(--muted)]">Nodo Estudio es independiente: no está afiliado a estos proyectos ni cuenta con su respaldo.</p>
      </div>
    </Dialog>
  );
}
