import { useState } from "react";
import { Button, Input, Label, TextField, ToggleButton, ToggleButtonGroup } from "@heroui/react";
import { Pencil, Radio, Server, Trash2 } from "lucide-react";
import { act, type State } from "./api";
import { Ask, Dialog } from "./Dialog";
import { addressOf, placeOf, PLATFORMS, shown, type PlatformId } from "./destination";
import { Field } from "./Fields";
import { NodoDialog, NodoPanel } from "./Nodo";
import { say, wordsFor } from "./words";

/** One destination: a platform with its key, or the address of any server. */
function DestinationDialog({ s, onClose }: { s: State; onClose: () => void }) {
  const old = s.output.address;
  const first = placeOf(old);
  const [platform, setPlatform] = useState<PlatformId>(old ? first.platform : "youtube");
  const [url, setUrl] = useState(first.platform === "other" ? first.url : "");
  const [key, setKey] = useState("");
  const [wrong, setWrong] = useState("");
  const [busy, setBusy] = useState(false);
  const p = PLATFORMS.find((x) => x.id === platform);
  const other = platform === "other";
  const saved = Boolean(first.key) && first.platform === platform;
  const save = () => {
    const a = addressOf({ platform, url, key }, old);
    if ("wrong" in a) return setWrong(a.wrong);
    setBusy(true);
    act("output", { output: { ...s.output, address: a.address } }).then(onClose, (e) => setWrong(wordsFor(e))).finally(() => setBusy(false));
  };
  return (
    <Dialog open onClose={onClose} title={old ? "Cambiar destino" : "Elegir destino"} footer={(
      <>
        <Button variant="secondary" onPress={onClose}>Volver</Button>
        <Button isPending={busy} onPress={save} data-testid="destination-save">Guardar</Button>
      </>
    )}>
      <div className="flex flex-col gap-5">
        <ToggleButtonGroup aria-label="A dónde sale" selectionMode="single" disallowEmptySelection isDetached selectedKeys={[platform]} className="flex flex-wrap gap-2" onSelectionChange={(k) => { setPlatform(String([...k][0] ?? platform) as PlatformId); setWrong(""); }}>
          {PLATFORMS.map((x) => <ToggleButton key={x.id} id={x.id} className="min-h-11">{x.name}</ToggleButton>)}
        </ToggleButtonGroup>
        {other ? <Field label="Dirección" value={url} onChange={(v) => { setUrl(v); setWrong(""); }} placeholder="rtmp://servidor/live" help="La que te da el servidor. Acepta rtmp, srtla, srt, udp, rtp y HLS (.m3u8)." testId="address" /> : null}
        {!other || !url.trim() || /^rtmps?:/i.test(url.trim()) ? (
          <TextField value={key} onChange={(v) => { setKey(v); setWrong(""); }} type="password">
            <Label>Clave de transmisión</Label>
            <Input fullWidth autoComplete="off" placeholder={saved ? "Guardada. Escribe otra para cambiarla" : ""} data-testid="destination-key" onKeyDown={(e) => { if (e.key === "Enter") save(); }} />
            {p?.where ? <p className="text-[13px] text-[var(--muted)]">{p.where}</p> : null}
          </TextField>
        ) : null}
        {wrong ? <p role="alert" className="text-sm text-[var(--air-text)]">{wrong}</p> : null}
      </div>
    </Dialog>
  );
}

/** Where the program goes: nothing yet, one place, or everything a Nodo server gives. */
export function DestinationPanel({ s }: { s: State }) {
  const [open, setOpen] = useState<"" | "one" | "nodo" | "out">("");
  const o = s.output;
  const at = shown(o.address);
  const close = () => setOpen("");
  const choice = (icon: typeof Radio, title: string, text: string, what: "one" | "nodo") => {
    const Icon = icon;
    return (
      <Button variant="secondary" className="big-button h-auto min-h-18 w-full justify-start gap-4 whitespace-normal rounded-xl px-5 py-4 text-left" onPress={() => setOpen(what)} data-testid={`choose-${what}`}>
        <Icon size={24} aria-hidden className="shrink-0 text-[var(--accent)]" />
        <span className="min-w-0"><span className="block text-[15px] font-semibold">{title}</span><span className="block text-sm font-normal text-[var(--muted)]">{text}</span></span>
      </Button>
    );
  };
  return (
    <>
      {s.nodo ? <NodoPanel s={s} /> : null}
      {o.address ? (
        <div className={`flex flex-wrap items-center gap-x-3 gap-y-2 ${s.nodo ? "border-t border-[var(--separator)] pt-4" : ""}`} data-testid="destination">
          <div className="min-w-0 flex-1 basis-48">
            <p className="break-words text-[15px] font-medium">{s.nodo ? "La señal va a " : ""}{at.name}</p>
            <p className="text-[13px] text-[var(--muted)]">{s.air ? "Se puede cambiar al terminar la transmisión." : s.nodo?.takes ? "La puso el servidor. Cámbiala solo si desde aquí se llega por otra." : at.where}</p>
          </div>
          <Button variant="secondary" isDisabled={Boolean(s.air)} onPress={() => setOpen("one")} data-testid="destination-edit"><Pencil size={16} aria-hidden />Cambiar</Button>
          {s.nodo ? null : <Button isIconOnly variant="ghost" isDisabled={Boolean(s.air)} aria-label={`Quitar ${at.name}`} onPress={() => setOpen("out")} data-testid="destination-remove"><Trash2 size={18} aria-hidden /></Button>}
        </div>
      ) : s.nodo ? null : choice(Radio, "Una plataforma o un servidor", "YouTube, Facebook, Twitch u otro, con su clave.", "one")}
      {s.nodo ? null : o.address
        ? <Button variant="ghost" className="self-start" isDisabled={Boolean(s.air)} onPress={() => setOpen("nodo")} data-testid="choose-nodo"><Server size={16} aria-hidden />Salir en varios a la vez con un servidor Nodo</Button>
        : choice(Server, "Varios a la vez, con un servidor Nodo", "Envías una sola señal y el servidor la reparte.", "nodo")}
      {open === "one" ? <DestinationDialog s={s} onClose={close} /> : null}
      {open === "nodo" && !s.nodo ? <NodoDialog onClose={close} /> : null}
      <Ask open={open === "out"} onClose={close} title={`¿Quitar ${at.name}?`} yes="Quitar" danger onYes={() => act("output", { output: { ...o, address: "" } }).catch(say)}>
        <p>Se borra también su clave. Podrás elegir otro destino.</p>
      </Ask>
    </>
  );
}
