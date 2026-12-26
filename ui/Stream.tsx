import { useState } from "react";
import { Button } from "@heroui/react";
import { Field } from "./Fields";
import { wordsFor } from "./words";

const WAYS = [
  { id: "srt", name: "SRT", example: "srt://192.168.1.50:9000", help: "La mejor para otro estudio, un codificador o un servidor. Con srt://:9000 esta computadora espera a que el otro equipo envíe." },
  { id: "udp", name: "UDP o RTP", example: "udp://239.1.1.1:5000", help: "Para la red local: unicast o multicast. Con varias redes, agrega ?localaddr= y la dirección de la que recibe." },
  { id: "hls", name: "HLS", example: "https://servidor/canal/index.m3u8", help: "Señales de internet que terminan en .m3u8. Llegan con varios segundos de retraso." },
  { id: "rtsp", name: "RTSP", example: "rtsp://usuario:clave@192.168.1.60/stream", help: "Cámaras de red y grabadores." },
  { id: "rtmp", name: "RTMP", example: "rtmp://servidor/live/clave", help: "Se toma de un servidor que ya la tiene." },
] as const;

/** Says what this computer does with an address. */
export const waits = (url: string) => /^(udp|rtp):|^srt:\/\/(:|0\.0\.0\.0)|^srt:.*[?&]mode=listener/i.test(url.trim());

export const nameFrom = (url: string) => {
  const [, scheme = "", rest = ""] = /^(\w+):\/\/(?:[^/@]*@)?([^/?]*)/.exec(url.trim()) ?? [];
  return `${scheme.toUpperCase()} ${rest}`.trim().slice(0, 40) || "Señal por red";
};

/** A signal of the network as a take. */
export function StreamForm({ busy, onAdd }: { busy: boolean; onAdd: (t: { kind: "stream"; url: string; name: string; sound: boolean }) => Promise<unknown> }) {
  const [way, setWay] = useState<(typeof WAYS)[number]["id"]>("srt");
  const [url, setUrl] = useState("");
  const [name, setName] = useState("");
  const [wrong, setWrong] = useState("");
  const kind = WAYS.find((w) => w.id === way) ?? WAYS[0];
  const add = () => { setWrong(""); void onAdd({ kind: "stream", url: url.trim(), name: name.trim() || nameFrom(url), sound: true }).catch((e: unknown) => setWrong(wordsFor(e))); };
  return (
    <>
      <div role="group" aria-label="Tipo de señal" className="flex flex-wrap gap-2">
        {WAYS.map((w) => <Button key={w.id} variant="secondary" aria-pressed={w.id === way} className={w.id === way ? "ring-2 ring-[var(--accent)]" : ""} onPress={() => setWay(w.id)} data-testid={`stream-${w.id}`}>{w.name}</Button>)}
      </div>
      <p className="text-sm text-[var(--muted)]">{kind.help}</p>
      <Field label="Dirección" value={url} onChange={(v) => { setUrl(v); setWrong(""); }} placeholder={kind.example} help="Se reconoce sola por cómo empieza. La clave de SRT va en la misma dirección: ?passphrase=" testId="stream-url" />
      <Field label="Nombre" value={name} onChange={setName} placeholder="Cámara del estadio" testId="stream-name" />
      {waits(url) ? <p className="rounded-xl bg-[var(--surface-tertiary)] px-4 py-3 text-sm">Esta computadora esperará la señal. La primera vez, Windows puede preguntar si la dejas entrar por la red.</p> : null}
      {wrong ? <p role="alert" className="text-sm text-[var(--air-text)]">{wrong}</p> : null}
      <div><Button isDisabled={busy || !url.trim()} onPress={add} data-testid="add-stream">Agregar</Button></div>
    </>
  );
}
