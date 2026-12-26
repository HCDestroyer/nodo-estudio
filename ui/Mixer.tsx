import { useRef, useState } from "react";
import { Button, Label, ToggleButton, ToggleButtonGroup } from "@heroui/react";
import { act, type Mixer, type MixerInput, type State } from "./api";
import { Field } from "./Fields";
import { say } from "./words";

/** One press prepares and two, close together, go to the air. */
export function useTwice(once: () => void, twice: () => void) {
  const last = useRef(0);
  return () => {
    const now = performance.now();
    const second = now - last.current < 350;
    last.current = second ? 0 : now;
    (second ? twice : once)();
  };
}

const WHY: Record<string, { usb: string; net: string }> = {
  none: { usb: "No se encuentra. Revisa que esté encendido y con su cable USB en esta computadora.", net: "No responde. Revisa que esté encendido y que la dirección sea la suya." },
  driver: { usb: "Falta el programa ATEM Software Control de Blackmagic. Instálalo, o conecta el ATEM por red.", net: "" },
  other: { usb: "El ATEM y el programa de Blackmagic son de versiones distintas. Actualiza los dos.", net: "Respondió, pero no se entiende. Actualiza el ATEM con el programa de Blackmagic." },
  lost: { usb: "Se perdió el control. Volviendo a conectar. La imagen no depende de esto.", net: "Se perdió el control. Volviendo a conectar. La imagen no depende de esto." },
};

/** Its own names, and in Spanish those that have a button on every ATEM. */
function nameOf(i: MixerInput, all: MixerInput[]) {
  if (i.kind === "black") return "Negro";
  if (i.kind !== "still") return i.name;
  const stills = all.filter((x) => x.kind === "still");
  return stills.length > 1 ? `Still ${stills.indexOf(i) + 1}` : "Still";
}

const order = (text: string, input = 0) => void act("mix", { text, input }).catch(say);

function Camera({ s, m, i }: { s: State; m: NonNullable<State["mixer"]>; i: MixerInput }) {
  const take = s.takes.find((t) => t.id === m.take);
  const who = take?.mixer?.names?.[i.id]?.title;
  const chosen = i.id === m.program;
  const program = s.takes.find((t) => t.id === s.program);
  const air = chosen && (s.program === m.take || Boolean(program?.parts?.includes(m.take)));
  const ready = i.id === m.preview && !chosen;
  const press = useTwice(() => { if (!chosen) order("preview", i.id); }, () => order("take", i.id));
  const ring = air ? "0 0 0 3px var(--air)" : chosen ? "0 0 0 3px #f4f5f7" : ready ? "0 0 0 3px var(--accent)" : "0 0 0 1px var(--border)";
  const how = air ? (s.air ? "Al aire" : "Programa") : chosen ? "Elegida" : ready ? "Siguiente" : "";
  return (
    <Button variant="ghost" className="big-button flex min-h-16 w-full flex-col items-start justify-center gap-0.5 rounded-[10px] bg-[#181b20] px-3 py-2 text-left" style={{ boxShadow: ring }} onPress={press} aria-pressed={chosen} data-testid="mixer-input" data-id={i.id} data-how={how}>
      <span className="w-full break-words text-[15px] font-semibold">{who || nameOf(i, m.inputs)}</span>
      <span className="flex w-full flex-wrap gap-x-2 text-xs font-normal text-[var(--muted)]">
        {who ? <span>{i.name}</span> : null}
        {how ? <span className={`font-semibold ${air ? "text-[var(--air-text)]" : ready ? "text-[var(--accent)]" : "text-[#f4f5f7]"}`}>{how}</span> : null}
      </span>
    </Button>
  );
}

/** The cameras of the ATEM and its two buttons. */
export function MixerPanel({ s }: { s: State }) {
  const m = s.mixer;
  const [all, setAll] = useState(false);
  if (!m) return null;
  const cameras = [...m.inputs.filter((i) => i.camera), ...m.inputs.filter((i) => i.kind === "still"), ...m.inputs.filter((i) => i.kind === "black")];
  const others = m.inputs.filter((i) => !cameras.includes(i));
  const other = others.find((i) => i.id === m.program || i.id === m.preview);
  const seen = all ? [...cameras, ...others] : other ? [...cameras, other] : cameras;
  const still = m.moving || m.preview === m.program;
  return (
    <section aria-labelledby="mixer" className="flex shrink-0 flex-col gap-3 rounded-2xl bg-[var(--surface)] p-4" data-testid="mixer" data-on={m.on}>
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
        <h2 id="mixer" className="text-base font-semibold">{m.on && m.model ? m.model : "ATEM"}</h2>
        <p className="min-w-0 flex-1 basis-48 text-sm text-[var(--muted)]">{m.on ? "Un clic prepara, doble clic pasa al aire" : m.why ? WHY[m.why]?.[m.by] ?? WHY.lost?.[m.by] : "Conectando"}</p>
        {m.on && others.length ? <Button variant="ghost" size="sm" className="min-h-10" onPress={() => setAll(!all)} aria-expanded={all}>{all ? "Menos entradas" : "Más entradas"}</Button> : null}
      </div>
      {m.on ? (
        <div className="flex flex-wrap items-stretch gap-3">
          <div className="grid min-w-0 flex-[4_1_16rem] grid-cols-[repeat(auto-fill,minmax(8rem,1fr))] gap-3">{seen.map((i) => <Camera key={i.id} s={s} m={m} i={i} />)}</div>
          <div className="grid min-w-0 flex-[1_1_15rem] grid-cols-2 gap-3">
            <Button variant="secondary" className="big-button min-h-16 w-full rounded-xl text-base font-semibold" isDisabled={m.preview === m.program} onPress={() => order("cut")} data-testid="mixer-cut">Cortar cámara</Button>
            <Button variant="secondary" className="big-button min-h-16 w-full rounded-xl text-base font-semibold" isDisabled={still} onPress={() => order("auto")} data-testid="mixer-auto">{m.moving ? "Pasando" : "Fundir cámara"}</Button>
          </div>
        </div>
      ) : null}
    </section>
  );
}

/** In the settings of a camera: whether an ATEM sends it, how to reach it, and who is in each of its cameras. */
export function MixerFields({ s, take, mixer, onChange }: { s: State; take: string; mixer?: Mixer; onChange: (m: Mixer | undefined) => void }) {
  const other = s.takes.find((t) => t.mixer && t.id !== take);
  const live = s.mixer?.take === take && s.mixer.on ? s.mixer.inputs.filter((i) => i.camera) : [];
  if (other) return null;
  const name = (id: number, c: { title?: string; subtitle?: string }) => {
    if (!mixer) return;
    onChange({ ...mixer, names: { ...mixer.names, [id]: { ...(mixer.names?.[id] ?? { title: "", subtitle: "" }), ...c } } });
  };
  return (
    <fieldset className="flex flex-col gap-3" data-testid="mixer-fields">
      <Label className="text-[15px] font-medium">Controlar un ATEM con esta cámara</Label>
      <ToggleButtonGroup aria-label="Controlar un ATEM" selectionMode="single" disallowEmptySelection selectedKeys={[mixer?.by ?? "no"]} className="flex flex-wrap" onSelectionChange={(k) => {
        const by = String([...k][0] ?? "no");
        onChange(by === "no" ? undefined : { ...mixer, by: by as Mixer["by"] });
      }}>
        <ToggleButton id="no" className="min-h-11">No</ToggleButton>
        <ToggleButton id="usb" className="min-h-11" data-testid="mixer-usb">Por USB</ToggleButton>
        <ToggleButton id="net" className="min-h-11" data-testid="mixer-net">Por red</ToggleButton>
      </ToggleButtonGroup>
      {mixer?.by === "usb" ? <p className="text-[13px] text-[var(--muted)]">Usa el mismo cable de la imagen. Necesita el programa ATEM Software Control de Blackmagic en esta computadora.</p> : null}
      {mixer?.by === "net" ? <Field label="Dirección del ATEM" value={mixer.address ?? ""} onChange={(address) => onChange({ ...mixer, address })} placeholder="192.168.1.240" help="La muestra el programa ATEM Setup. No hace falta instalar nada más." testId="mixer-address" /> : null}
      {mixer && live.length ? (
        <>
          <p className="text-[13px] text-[var(--muted)]">El nombre en pantalla cambia con la cámara del ATEM. Sin nombre, sale el de la escena.</p>
          {live.map((i) => (
            <div key={i.id} className="flex flex-wrap gap-3">
              <div className="min-w-0 flex-1 basis-40"><Field label={i.name} value={mixer.names?.[i.id]?.title ?? ""} onChange={(title) => name(i.id, { title })} placeholder="Nombre" testId={`mixer-name-${i.id}`} /></div>
              <div className="min-w-0 flex-1 basis-40"><Field label="Segunda línea" value={mixer.names?.[i.id]?.subtitle ?? ""} onChange={(subtitle) => name(i.id, { subtitle })} placeholder="Cargo" /></div>
            </div>
          ))}
        </>
      ) : mixer ? <p className="text-[13px] text-[var(--muted)]">Guarda y, cuando conecte, aquí podrás poner el nombre de quien está en cada cámara.</p> : null}
    </fieldset>
  );
}
