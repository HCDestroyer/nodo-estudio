import { useState } from "react";
import { Button, Input, Label, TextField } from "@heroui/react";
import { act, type NodoTarget } from "./api";
import { Ask, Dialog } from "./Dialog";
import { Field } from "./Fields";
import { say, wordsFor } from "./words";

/** A server given by its address: the studio may add, change and remove it. Its key goes to the server and is never shown. */
export function ServerDialog({ target, onClose }: { target: NodoTarget | null; onClose: () => void }) {
  const [name, setName] = useState(target?.name ?? "");
  const [url, setUrl] = useState(target?.url ?? "");
  const [key, setKey] = useState("");
  const [busy, setBusy] = useState(false);
  const [wrong, setWrong] = useState("");
  const [asking, setAsking] = useState(false);
  const srt = url.trim().toLowerCase().startsWith("srt://");
  const again = Boolean(target?.hasKey && url.trim() !== target.url && !key.trim() && !srt);
  const problem = !name.trim() ? "Escribe un nombre." : !/^(rtmps?:\/\/[^/\s]+\/\S+|srt:\/\/[^/\s]+:\d+\S*)$/i.test(url.trim()) ? "La dirección empieza con rtmp://, rtmps:// o srt://, como rtmp://servidor/live." : again ? "La dirección es otra: escribe también su clave." : "";
  const save = () => {
    if (problem) return setWrong(problem);
    setBusy(true);
    act("nodoServer", { id: target?.id ?? "", text: name.trim(), more: url.trim(), ...(key.trim() || !target ? { key: key.trim() } : {}) }).then(onClose, (e) => setWrong(wordsFor(e))).finally(() => setBusy(false));
  };
  const remove = () => act("nodoServerOut", { id: target?.id ?? "" }).then(onClose, say);
  return (
    <>
      <Dialog open={!asking} onClose={() => { if (!asking) onClose(); }} title={target ? "Cambiar servidor" : "Agregar un servidor"} footer={(
        <>
          {target ? <Button variant="ghost" className="mr-auto" onPress={() => setAsking(true)} data-testid="server-remove">Quitar</Button> : null}
          <Button variant="secondary" onPress={onClose}>Volver</Button>
          <Button isPending={busy} onPress={save} data-testid="server-save">Guardar</Button>
        </>
      )}>
        <div className="flex flex-col gap-4">
          <Field label="Nombre" value={name} onChange={setName} testId="server-name" />
          <Field label="Dirección" value={url} onChange={(v) => { setUrl(v); setWrong(""); }} placeholder="rtmp://servidor/live" help="La que da la plataforma o el servidor, sin la clave." testId="server-url" />
          {srt ? <p className="text-[13px] text-[var(--muted)]">En SRT la clave va en la misma dirección.</p> : (
            <TextField value={key} onChange={setKey} type="password">
              <Label>Clave de transmisión</Label>
              <Input fullWidth autoComplete="off" placeholder={target?.hasKey ? "Guardada. Escribe otra para cambiarla" : ""} data-testid="server-key" onKeyDown={(e) => { if (e.key === "Enter") save(); }} />
              <p className="text-[13px] text-[var(--muted)]">Se guarda en el servidor y no se vuelve a mostrar.</p>
            </TextField>
          )}
          {wrong ? <p role="alert" className="text-sm text-[var(--air-text)]">{wrong}</p> : null}
        </div>
      </Dialog>
      <Ask open={asking} onClose={() => setAsking(false)} title={`¿Quitar «${target?.name ?? ""}»?`} yes="Quitar" danger onYes={remove}>
        <p>Se borra también su clave del servidor.</p>
      </Ask>
    </>
  );
}
