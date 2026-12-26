import { useEffect, useState, type ReactNode } from "react";
import { Button, Label, Slider, ToggleButton, ToggleButtonGroup } from "@heroui/react";
import { Cable, FolderOpen, Network as NetworkIcon, Smartphone, Wifi } from "lucide-react";
import { About } from "./About";
import { act, pick, type Output, type State } from "./api";
import { Code, Field, Toggle } from "./Fields";
import { NodoPanel } from "./Nodo";
import { mbit, num, say, wordsFor } from "./words";

const ICONS = { wifi: Wifi, cable: Cable, mobile: Smartphone } as const;
const KIND: Record<string, string> = { wifi: "Wi-Fi", cable: "Cable", mobile: "Datos de un teléfono o módem" };

function Card({ title, help, children }: { title: string; help?: string; children: ReactNode }) {
  return (
    <section className="flex min-w-0 flex-[1_1_24rem] flex-col gap-4 rounded-2xl bg-[var(--surface)] p-5">
      <div><h3 className="text-base font-semibold">{title}</h3>{help ? <p className="pt-1 text-sm text-[var(--muted)]">{help}</p> : null}</div>
      {children}
    </section>
  );
}

export function OutputView({ s }: { s: State }) {
  const o = s.output;
  const [address, setAddress] = useState(o.address);
  const [name, setName] = useState(s.name);
  const [wrong, setWrong] = useState("");
  const [about, setAbout] = useState(false);
  useEffect(() => setAddress(o.address), [o.address]);
  const set = (c: Partial<Output>) => act("output", { output: { ...o, ...c } }).catch(say);
  const saveAddress = () => {
    if (address.trim() === o.address) return setWrong("");
    act("output", { output: { ...o, address: address.trim() } }).then(() => setWrong(""), (e) => setWrong(wordsFor(e)));
  };
  const many = address.startsWith("srtla://");
  const oneOnly = many && Boolean(s.nodo?.known) && !s.nodo?.links && s.networks.filter((n) => n.on).length > 1 && s.networks.filter((n) => n.state === "live").length < 2;
  const size = `${o.height}p${o.fps}`;
  return (
    <main className="min-h-0 flex-1 overflow-y-auto p-5">
      <div className="mx-auto flex max-w-6xl flex-col gap-5">
        <h2 className="text-xl font-semibold">Salida</h2>
        <div className="flex flex-wrap items-start gap-5">
          <Card title="Nodo"><NodoPanel s={s} /></Card>
          <Card title="Destino">
            <Field label="Nombre del programa" value={name} onChange={setName} onDone={() => { if (name.trim() && name !== s.name) act("over", { name: name.trim() }).catch(say); }} help="También es el nombre de las grabaciones." testId="program-name" />
            <Field label="A dónde sale" value={address} onChange={setAddress} onDone={saveAddress} placeholder="srtla://servidor:5000?…" testId="address" help={s.nodo?.takes ? "La puso el servidor. Cámbiala solo si desde aquí se llega por otra." : "Nodo da una srtla:// o srt://. Las plataformas, una rtmp://servidor/app/clave o HLS (https://….m3u8). En la red local también udp:// y rtp://."} />
            {wrong ? <p role="alert" className="text-sm text-[var(--air-text)]">{wrong}</p> : null}
            <Toggle label="Pasar a la espera si una cámara se cae" help="Si la toma al aire se queda sin imagen, sale la pantalla de espera en vez de cortarse." on={o.emergencyCut} onChange={(emergencyCut) => set({ emergencyCut })} />
            <Toggle label="Seguir al aire si la computadora se reinicia" help="Al entrar a Windows se abre solo y sigue donde iba. Si lo terminas tú, no vuelve." on={o.startup} onChange={(startup) => set({ startup })} testId="startup" />
          </Card>
          <Card title="Varias conexiones" help={oneOnly ? undefined : many || !address ? "La señal se reparte entre todas a la vez. Si una se cae, las demás siguen llevándola." : "Esta dirección usa una sola conexión. Para sumar varias, pide al servidor una que empiece con srtla://."}>
            {oneOnly ? <p role="status" className="rounded-xl bg-[#2a2310] px-4 py-3 text-sm">El servidor recibe esta señal por una sola conexión. Si se cae pasa a otra, con un corte de unos segundos. Para sumar varias a la vez hace falta la licencia, que se pone en el panel.</p> : null}
            {s.networks.length ? (
              <ul className="divide-y divide-[var(--separator)]">
                {s.networks.map((n) => {
                  const Icon = ICONS[n.kind as keyof typeof ICONS] ?? NetworkIcon;
                  const sending = s.air && n.on && n.state === "live";
                  const text = !n.on ? "Apagada" : sending ? `${mbit(n.mbps)}, tarda ${num(n.rttMs, 0)} ms${n.loss > 1 ? `, pierde ${num(n.loss)} %` : ""}` : s.air && many && n.state !== "idle" ? "Sin respuesta por aquí" : n.gives ? `Da ${mbit(n.gives)}` : "Lista";
                  return (
                    <li key={n.id} className="flex items-center gap-3 py-2">
                      <Icon size={20} aria-hidden className="shrink-0 text-[var(--muted)]" />
                      <div className="min-w-0 flex-1">{many || !address
                        ? <Toggle label={n.name} help={`${KIND[n.kind] ?? "Red"} · ${text}`} on={n.on} onChange={(on) => set(n.extra ? { more: on ? [...o.more, n.id] : o.more.filter((x) => x !== n.id) } : { off: on ? o.off.filter((x) => x !== n.id) : [...o.off, n.id] })} />
                        : <p className="py-2 text-[15px] font-medium">{n.name}<span className="block text-[13px] font-normal text-[var(--muted)]">{KIND[n.kind] ?? "Red"}</span></p>}</div>
                    </li>
                  );
                })}
              </ul>
            ) : <p>Esta computadora no está en ninguna red.</p>}
            {s.networks.some((n) => n.extra) ? <p className="text-sm text-[var(--muted)]">Una tarjeta con varias IP sale siempre por el mismo router. Enciéndelas solo si ese router manda cada IP por un proveedor distinto.</p> : null}
            {s.lostNets?.length ? <p role="status" className="rounded-xl bg-[#2a2310] px-4 py-3 text-sm">{s.lostNets.join(", ")} {s.lostNets.length > 1 ? "son" : "es"} de otro router, y Windows usa uno solo por tarjeta. Para aprovecharlo, conéctalo con otro adaptador de red.</p> : null}
            <p className="text-sm text-[var(--muted)]">Para sumar otra, conecta un cable de red, un módem o un teléfono por USB compartiendo sus datos.</p>
          </Card>
          <Card title="Calidad">
            <ToggleButtonGroup aria-label="Tamaño de la imagen" selectionMode="single" disallowEmptySelection selectedKeys={[size]} isDisabled={Boolean(s.air || s.recording || o.light)} className="flex flex-wrap" onSelectionChange={(k) => {
              const [height, fps] = String([...k][0] ?? size).split("p").map(Number);
              void set({ height, fps, kbps: height === 720 ? 3500 : fps === 60 ? 8000 : 6000 });
            }}>
              {["1080p30", "1080p60", "720p30", "720p60"].map((x) => <ToggleButton key={x} id={x} className="min-h-11">{x.replace("p", "p a ")}</ToggleButton>)}
            </ToggleButtonGroup>
            <Toggle label="Modo ligero" help="Para una computadora modesta: 720p a 30 cuadros y menos trabajo en pantalla." on={o.light} onChange={(light) => { if (!s.air && !s.recording) void set({ light }); }} testId="light" />
            {s.restart ? <p role="status" className="rounded-xl bg-[#2a2310] px-4 py-3 text-sm">El tamaño nuevo se usa al abrir Nodo Estudio otra vez.</p> : null}
            <Slider key={`${o.kbps}`} defaultValue={o.kbps / 1000} minValue={1} maxValue={15} step={0.5} onChangeEnd={(v) => set({ kbps: Math.round((Array.isArray(v) ? v[0] ?? 6 : v) * 1000) })} className="w-full">
              <Label className="text-[15px] font-medium">Calidad del envío</Label>
              <Slider.Output className="text-sm tabular-nums">{({ state }) => mbit(state.values[0] ?? 0)}</Slider.Output>
              <Slider.Track><Slider.Fill /><Slider.Thumb /></Slider.Track>
            </Slider>
            <Toggle label="Bajar sola si el internet no alcanza" help={many || !address ? "Baja para no cortarse y vuelve a subir cuando hay lugar." : "Solo con una dirección srtla://."} on={o.autoQuality} onChange={(autoQuality) => set({ autoQuality })} />
          </Card>
          <Card title="Grabación" help="Se graba aparte, con buena calidad aunque el internet falle.">
            <Toggle label="Grabar siempre que salgas al aire" on={o.recordOnAir} onChange={(recordOnAir) => set({ recordOnAir })} />
            <div className="flex flex-col gap-1 text-sm"><span className="text-[var(--muted)]">Carpeta, con {num(s.freeGB, 0)} GB libres</span><span className="break-all">{s.folder}</span></div>
            <div className="flex flex-wrap gap-3">
              <Button variant="secondary" onPress={() => act("openFolder").catch(say)}><FolderOpen size={18} aria-hidden />Abrir</Button>
              <Button variant="secondary" isDisabled={Boolean(s.recording)} onPress={() => pick("folder").then(([path]) => { if (path) void set({ folder: path }); }, say)}>Cambiar carpeta</Button>
            </div>
          </Card>
          <RemoteCard />
        </div>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2 text-[13px] text-[var(--muted)]">
          <p>Nodo Estudio {s.version} © 2026 HC Destroyer. Programa libre, sin garantía.</p>
          <Button size="sm" variant="secondary" onPress={() => setAbout(true)}>Acerca de</Button>
        </div>
        <About version={s.version} open={about} onClose={() => setAbout(false)} />
      </div>
    </main>
  );
}

/** The page for a phone: it opens a port of this computer, so it is off until someone asks for it. */
function RemoteCard() {
  const [url, setUrl] = useState("");
  const turn = (on: boolean) => act<{ url: string }>("remote", { on }).then((r) => setUrl(r.url), say);
  return (
    <Card title="Mando desde el teléfono" help="Cambia de toma desde un teléfono que esté en la misma red. Solo puede manejar el programa: no ve la dirección ni las claves.">
      <Toggle label="Encender el mando" on={Boolean(url)} onChange={turn} testId="remote" />
      {url ? <><Code text={url} label="Código para abrir el mando" /><p className="text-sm text-[var(--muted)]">Escanéalo con la cámara del teléfono. Al apagar el mando, el código deja de servir.</p></> : null}
    </Card>
  );
}
