import { useState, type ReactNode } from "react";
import { Button, Label, Slider, ToggleButton, ToggleButtonGroup } from "@heroui/react";
import { Cable, ChevronDown, FolderOpen, Network as NetworkIcon, Smartphone, Wifi } from "lucide-react";
import { About } from "./About";
import { act, pick, type Output, type State } from "./api";
import { DestinationPanel } from "./DestinationPanel";
import { Code, Field, Toggle } from "./Fields";
import { mbit, num, say } from "./words";

const ICONS = { wifi: Wifi, cable: Cable, mobile: Smartphone } as const;
const KIND: Record<string, string> = { wifi: "Wi-Fi", cable: "Cable", mobile: "Datos de un teléfono o módem" };

function Card({ title, help, children }: { title: string; help?: string; children: ReactNode }) {
  return (
    <section className="flex min-w-0 flex-col gap-4 rounded-2xl bg-[var(--surface)] p-5">
      <div><h3 className="text-base font-semibold">{title}</h3>{help ? <p className="pt-1 text-sm text-[var(--muted)]">{help}</p> : null}</div>
      {children}
    </section>
  );
}

/** Where it goes, how it looks and what is kept. What is seldom touched waits under «Más ajustes». */
export function OutputView({ s }: { s: State }) {
  const o = s.output;
  const [name, setName] = useState(s.name);
  const [about, setAbout] = useState(false);
  const [more, setMore] = useState(false);
  const set = (c: Partial<Output>) => act("output", { output: { ...o, ...c } }).catch(say);
  const many = o.address.startsWith("srtla://");
  const size = `${o.height}p${o.fps}`;
  return (
    <main className="min-h-0 flex-1 overflow-y-auto p-5">
      <div className="mx-auto flex max-w-3xl flex-col gap-5">
        <Card title="A dónde sale"><DestinationPanel s={s} /></Card>
        {many ? <Networks s={s} set={set} /> : null}
        <Card title="Calidad">
          <ToggleButtonGroup aria-label="Tamaño de la imagen" selectionMode="single" disallowEmptySelection selectedKeys={[size]} isDisabled={Boolean(s.air || s.recording || o.light)} className="flex flex-wrap" onSelectionChange={(k) => {
            const [height, fps] = String([...k][0] ?? size).split("p").map(Number);
            void set({ height, fps, kbps: height === 720 ? 3500 : fps === 60 ? 8000 : 6000 });
          }}>
            {["1080p30", "1080p60", "720p30", "720p60"].map((x) => <ToggleButton key={x} id={x} className="min-h-11">{x.replace("p", "p a ")}</ToggleButton>)}
          </ToggleButtonGroup>
          {s.restart ? <p role="status" className="rounded-xl bg-[#2a2310] px-4 py-3 text-sm">El tamaño nuevo se usa al abrir Nodo Estudio otra vez.</p> : null}
          <Slider key={`${o.kbps}`} defaultValue={o.kbps / 1000} minValue={1} maxValue={15} step={0.5} onChangeEnd={(v) => set({ kbps: Math.round((Array.isArray(v) ? v[0] ?? 6 : v) * 1000) })} className="w-full">
            <Label className="text-[15px] font-medium">Calidad del envío</Label>
            <Slider.Output className="text-sm tabular-nums">{({ state }) => mbit(state.values[0] ?? 0)}</Slider.Output>
            <Slider.Track><Slider.Fill /><Slider.Thumb /></Slider.Track>
          </Slider>
          {many ? <Toggle label="Bajar sola si el internet no alcanza" help="Baja para no cortarse y vuelve a subir cuando hay lugar." on={o.autoQuality} onChange={(autoQuality) => set({ autoQuality })} /> : null}
          <Toggle label="Modo ligero" help="Para una computadora modesta: 720p a 30 cuadros y menos trabajo en pantalla." on={o.light} onChange={(light) => { if (!s.air && !s.recording) void set({ light }); }} testId="light" />
        </Card>
        <Card title="Grabación" help="Se graba aparte, con buena calidad aunque el internet falle.">
          <Toggle label="Grabar siempre que salgas al aire" on={o.recordOnAir} onChange={(recordOnAir) => set({ recordOnAir })} />
          <div className="flex flex-col gap-1 text-sm"><span className="text-[var(--muted)]">Carpeta, con {num(s.freeGB, 0)} GB libres</span><span className="break-all">{s.folder}</span></div>
          <div className="flex flex-wrap gap-3">
            <Button variant="secondary" onPress={() => act("openFolder").catch(say)}><FolderOpen size={18} aria-hidden />Abrir</Button>
            <Button variant="secondary" isDisabled={Boolean(s.recording)} onPress={() => pick("folder").then(([path]) => { if (path) void set({ folder: path }); }, say)}>Cambiar carpeta</Button>
          </div>
        </Card>
        <Button variant="ghost" className="min-h-11 self-start" aria-expanded={more} onPress={() => setMore(!more)} data-testid="more"><ChevronDown size={18} aria-hidden className={more ? "rotate-180" : ""} />Más ajustes</Button>
        {more ? (
          <>
            <Card title="Si algo falla">
              <Toggle label="Pasar a la espera si una cámara se cae" help="Si la escena al aire se queda sin imagen, sale la pantalla de espera en vez de cortarse." on={o.emergencyCut} onChange={(emergencyCut) => set({ emergencyCut })} />
              <Toggle label="Seguir al aire si la computadora se reinicia" help="Al entrar a Windows se abre solo y sigue donde iba. Si lo terminas tú, no vuelve." on={o.startup} onChange={(startup) => set({ startup })} testId="startup" />
              <Toggle label="Pausar OneDrive mientras estás al aire" help="Así no usa tu internet durante el programa. Se vuelve a abrir solo al terminar." on={!o.keepSync} onChange={(on) => set({ keepSync: !on })} />
            </Card>
            <Card title="Nombre del programa">
              <Field label="Nombre" value={name} onChange={setName} onDone={() => { if (name.trim() && name !== s.name) act("over", { name: name.trim() }).catch(say); }} help="También es el nombre de las grabaciones." testId="program-name" />
            </Card>
            <RemoteCard />
          </>
        ) : null}
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2 text-[13px] text-[var(--muted)]">
          <p>Nodo Estudio {s.version} © 2026 HC Destroyer. Programa libre, sin garantía.</p>
          <Button size="sm" variant="secondary" onPress={() => setAbout(true)}>Acerca de</Button>
        </div>
        <About version={s.version} open={about} onClose={() => setAbout(false)} />
      </div>
    </main>
  );
}

/** The connections of this computer, which srtla uses all at once. */
function Networks({ s, set }: { s: State; set: (c: Partial<Output>) => Promise<unknown> }) {
  const o = s.output;
  const oneOnly = Boolean(s.nodo?.known) && !s.nodo?.links && s.networks.filter((n) => n.on).length > 1 && s.networks.filter((n) => n.state === "live").length < 2;
  return (
    <Card title="Conexiones a internet" help={oneOnly ? undefined : "La señal se reparte entre todas a la vez. Si una se cae, las demás siguen llevándola."}>
      {oneOnly ? <p role="status" className="rounded-xl bg-[#2a2310] px-4 py-3 text-sm">El servidor recibe esta señal por una sola conexión. Si se cae pasa a otra, con un corte de unos segundos. Para sumar varias a la vez hace falta la licencia, que se pone en el panel.</p> : null}
      {s.networks.length ? (
        <ul className="divide-y divide-[var(--separator)]">
          {s.networks.map((n) => {
            const Icon = ICONS[n.kind as keyof typeof ICONS] ?? NetworkIcon;
            const sending = s.air && n.on && n.state === "live";
            const text = !n.on ? "Apagada" : sending ? `${mbit(n.mbps)}, tarda ${num(n.rttMs, 0)} ms${n.loss > 1 ? `, pierde ${num(n.loss)} %` : ""}` : s.air && n.state !== "idle" ? "Sin respuesta por aquí" : n.gives ? `Da ${mbit(n.gives)}` : "Lista";
            return (
              <li key={n.id} className="flex items-center gap-3 py-2">
                <Icon size={20} aria-hidden className="shrink-0 text-[var(--muted)]" />
                <div className="min-w-0 flex-1"><Toggle label={n.name} help={`${KIND[n.kind] ?? "Red"} · ${text}`} on={n.on} onChange={(on) => set(n.extra ? { more: on ? [...o.more, n.id] : o.more.filter((x) => x !== n.id) } : { off: on ? o.off.filter((x) => x !== n.id) : [...o.off, n.id] })} /></div>
              </li>
            );
          })}
        </ul>
      ) : <p>Esta computadora no está en ninguna red.</p>}
      {s.networks.some((n) => n.extra) ? <p className="text-sm text-[var(--muted)]">Una tarjeta con varias IP sale siempre por el mismo router. Enciéndelas solo si ese router manda cada IP por un proveedor distinto.</p> : null}
      {s.lostNets?.length ? <p role="status" className="rounded-xl bg-[#2a2310] px-4 py-3 text-sm">{s.lostNets.join(", ")} {s.lostNets.length > 1 ? "son" : "es"} de otro router, y Windows usa uno solo por tarjeta. Para aprovecharlo, conéctalo con otro adaptador de red.</p> : null}
      <p className="text-sm text-[var(--muted)]">Para sumar otra, conecta un cable de red, un módem o un teléfono por USB compartiendo sus datos.</p>
    </Card>
  );
}

/** The page for a phone: it opens a port of this computer, so it is off until someone asks for it. */
function RemoteCard() {
  const [url, setUrl] = useState("");
  const turn = (on: boolean) => act<{ url: string }>("remote", { on }).then((r) => setUrl(r.url), say);
  return (
    <Card title="Mando desde el teléfono" help="Cambia de escena desde un teléfono que esté en la misma red. Solo puede manejar el programa: no ve la dirección ni las claves.">
      <Toggle label="Encender el mando" on={Boolean(url)} onChange={turn} testId="remote" />
      {url ? <><Code text={url} label="Código para abrir el mando" /><p className="text-sm text-[var(--muted)]">Escanéalo con la cámara del teléfono. Al apagar el mando, el código deja de servir.</p></> : null}
    </Card>
  );
}
