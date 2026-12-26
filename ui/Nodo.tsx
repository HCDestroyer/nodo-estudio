import { useEffect, useState } from "react";
import { Button, Input, Label, Switch, TextArea, TextField } from "@heroui/react";
import { ExternalLink, Eye, Pencil, Plus, Unplug } from "lucide-react";
import { act, type NodoState, type NodoTarget, type State } from "./api";
import { Ask, Dialog } from "./Dialog";
import { Field, Toggle } from "./Fields";
import { ServerDialog } from "./NodoServer";
import { list, say, targetWords, wordsFor } from "./words";

const TROUBLE: Record<string, string> = {
  gone: "El panel quitó este estudio. Pide otro enlace para conectarlo de nuevo.",
  silent: "El servidor no contesta. Se sigue intentando.",
};

function Target({ t, s, onEdit }: { t: NodoTarget; s: State; onEdit: () => void }) {
  const [busy, setBusy] = useState(false);
  const w = targetWords(t);
  const turn = (on: boolean) => {
    setBusy(true);
    act("nodoTarget", { id: t.id, on }).catch(say).finally(() => setBusy(false));
  };
  return (
    <li className="flex items-center gap-1 py-1.5" data-testid="target" data-id={t.id}>
      <Switch isSelected={!t.off} isDisabled={busy || Boolean(s.nodo?.trouble)} onChange={turn} className="min-w-0 flex-1">
        <Switch.Content className="flex min-h-11 w-full flex-row items-center gap-3">
          <Switch.Control><Switch.Thumb /></Switch.Control>
          <span className="min-w-0 flex-1"><span className="block break-words text-[15px] font-medium">{t.name}</span><span className={`block break-words text-[13px] ${w.bad ? "text-[var(--air-text)]" : "text-[var(--muted)]"}`}>{w.text}</span></span>
          {t.counted ? <span className="flex shrink-0 items-center gap-1 text-sm tabular-nums" aria-label={`${t.viewers} viendo`}><Eye size={15} aria-hidden />{t.viewers}</span> : null}
        </Switch.Content>
      </Switch>
      <Button isIconOnly variant="ghost" size="sm" className="size-10 shrink-0" aria-label={`Cambiar ${t.name}`} isDisabled={Boolean(s.nodo?.trouble)} onPress={onEdit} data-testid="target-edit"><Pencil size={16} aria-hidden /></Button>
    </li>
  );
}

/** The title and the description, which the server takes to the platforms with a connected account. */
function Words({ n }: { n: NodoState }) {
  const [title, setTitle] = useState(n.title);
  const [text, setText] = useState(n.description);
  const [busy, setBusy] = useState(false);
  useEffect(() => setTitle(n.title), [n.title]);
  useEffect(() => setText(n.description), [n.description]);
  const changed = title !== n.title || text !== n.description;
  const by = n.targets.filter((t) => t.words);
  const hand = n.targets.filter((t) => !t.words);
  const save = () => {
    setBusy(true);
    act("nodoWords", { text: title, more: text }).catch(say).finally(() => setBusy(false));
  };
  return (
    <div className="flex flex-col gap-3">
      <Field label="Título" value={title} onChange={setTitle} testId="nodo-title" />
      <TextField value={text} onChange={setText}><Label>Descripción</Label><TextArea fullWidth rows={3} data-testid="nodo-description" /></TextField>
      <p className="text-[13px] text-[var(--muted)]">{by.length ? `Cambia también en vivo en ${list(by.map((t) => t.name))}.` : "Se guardan en el servidor."}{hand.length ? ` En ${list(hand.map((t) => t.name))} se escribe en la propia plataforma.` : ""}</p>
      {changed ? <Button className="self-start" isPending={busy} isDisabled={Boolean(n.trouble)} onPress={save} data-testid="nodo-words">Guardar</Button> : null}
    </div>
  );
}

/** Joins the studio to a broadcast of a server. */
export function NodoDialog({ onClose }: { onClose: () => void }) {
  const [link, setLink] = useState("");
  const [busy, setBusy] = useState(false);
  const [wrong, setWrong] = useState("");
  const go = () => {
    if (!link.trim() || busy) return;
    setBusy(true);
    act("nodoPair", { text: link.trim() }).then(() => setWrong(""), (e) => setWrong(e instanceof Error && e.message === "address" ? "Ese enlace no es del panel. Cópialo completo." : wordsFor(e))).finally(() => setBusy(false));
  };
  return (
    <Dialog open onClose={onClose} title="Conectar un servidor Nodo" footer={(
      <>
        <Button variant="secondary" onPress={onClose}>Volver</Button>
        <Button isPending={busy} isDisabled={!link.trim()} onPress={go} data-testid="nodo-connect">Conectar</Button>
      </>
    )}>
      <div className="flex flex-col gap-4">
      <ol className="flex list-decimal flex-col gap-1.5 pl-5 text-sm"><li>En el panel del servidor, abre <strong>Retransmisión</strong> y tu transmisión.</li><li>En «Nodo Estudio», toca <strong>Conectar un estudio</strong>.</li><li>Copia el enlace y pégalo aquí.</li></ol>
      <TextField value={link} onChange={setLink}>
        <Label>Enlace del panel</Label>
        <Input fullWidth autoComplete="off" spellCheck={false} placeholder="https://servidor/estudio/…" data-testid="nodo-link" onKeyDown={(e) => { if (e.key === "Enter") go(); }} />
      </TextField>
      {wrong ? <p role="alert" className="text-sm text-[var(--air-text)]">{wrong}</p> : null}
      </div>
    </Dialog>
  );
}

/** A destination that was made in the panel: its account or its key are there, and there they are changed. */
function InPanel({ t, onClose }: { t: NodoTarget; onClose: () => void }) {
  return (
    <Dialog open onClose={onClose} title={t.name} footer={(
      <>
        <Button variant="secondary" onPress={onClose}>Volver</Button>
        <Button onPress={() => act("openNodo").then(onClose, say)} data-testid="open-panel"><ExternalLink size={16} aria-hidden />Abrir el panel</Button>
      </>
    )}>
      <p>Este destino se creó en el panel del servidor, y allí se cambian su cuenta o su clave: Retransmisión, Destinos. Desde aquí puedes encenderlo y apagarlo.</p>
    </Dialog>
  );
}

/** Everything of the broadcast on the server. */
export function NodoPanel({ s }: { s: State }) {
  const [asking, setAsking] = useState(false);
  const [server, setServer] = useState<NodoTarget | null | undefined>();
  const n = s.nodo;
  if (!n) return null;
  return (
    <>
      <div className="flex items-start gap-3">
        <div className="min-w-0 flex-1"><p className="break-words text-[15px] font-medium">{n.name || "Conectando"}</p><p className="break-all text-[13px] text-[var(--muted)]">{n.server}</p></div>
        <Button variant="ghost" size="sm" className="min-h-10" isDisabled={Boolean(s.air)} onPress={() => setAsking(true)} data-testid="nodo-drop"><Unplug size={16} aria-hidden />Desconectar</Button>
      </div>
      {n.trouble ? <p role="alert" className="text-sm text-[var(--air-text)]">{TROUBLE[n.trouble]}</p> : null}
      {n.known && !n.trouble && !n.takes ? <p role="alert" className="rounded-xl bg-[#2a2310] px-4 py-3 text-sm">El canal de esta transmisión no espera una señal. En el panel, elige uno de «Recibir».</p> : null}
      {n.known ? (
        <>
          <div className="flex flex-col">
            <h4 className="text-[15px] font-medium">Sale en</h4>
            {n.targets.length ? <ul className="divide-y divide-[var(--separator)]">{n.targets.map((t) => <Target key={t.id} t={t} s={s} onEdit={() => setServer(t)} />)}</ul> : <p className="pt-1 text-sm text-[var(--muted)]">Todavía no hay ninguno.</p>}
            <Button variant="secondary" className="mt-2 self-start" isDisabled={Boolean(n.trouble)} onPress={() => setServer(null)} data-testid="server-add"><Plus size={16} aria-hidden />Agregar otro servidor</Button>
            <p className="pt-2 text-[13px] text-[var(--muted)]">Las cuentas de YouTube y Facebook se conectan en el panel.</p>
          </div>
          <Words n={n} />
          <Toggle label="Abrir y cerrar los destinos con el aire" help={n.alone ? "Se encienden y se apagan desde el panel." : "Al salir al aire se abren los encendidos, y al terminar se cierran."} on={!n.alone} onChange={(on) => act("nodoAlone", { on: !on }).catch(say)} />
        </>
      ) : null}
      {server && !server.own ? <InPanel t={server} onClose={() => setServer(undefined)} /> : server !== undefined ? <ServerDialog key={server?.id ?? "new"} target={server} onClose={() => setServer(undefined)} /> : null}
      <Ask open={asking} onClose={() => setAsking(false)} title="¿Desconectar del servidor?" yes="Desconectar" danger onYes={() => act("nodoDrop").catch(say)}>
        <p>Para volver a conectarlo hará falta otro enlace del panel.</p>
      </Ask>
    </>
  );
}

/** The destinations in one line for the live view. */
export function NodoLine({ s, onOpen }: { s: State; onOpen: () => void }) {
  const n = s.nodo;
  if (!n?.known) return null;
  const on = n.targets.filter((t) => !t.off);
  return (
    <section aria-label="Destinos" className="flex flex-wrap items-center gap-x-5 gap-y-2 rounded-2xl bg-[var(--surface)] px-4 py-2.5" data-testid="nodo-line">
      <p className="min-w-0 basis-40 grow break-words text-[15px] font-medium">{n.title || n.name}</p>
      {on.map((t) => {
        const w = targetWords(t);
        return (
          <p key={t.id} className="flex min-w-0 items-center gap-2 text-sm">
            <span className="min-w-0 break-words">{t.name}</span>
            <span className={w.bad ? "text-[var(--air-text)]" : "text-[var(--muted)]"}>{w.short}</span>
            {t.counted ? <span className="flex items-center gap-1 tabular-nums"><Eye size={14} aria-hidden />{t.viewers}</span> : null}
          </p>
        );
      })}
      {on.length ? null : <p className="text-sm text-[var(--amber)]">Sin destinos encendidos</p>}
      <Button variant="ghost" size="sm" onPress={onOpen}><ExternalLink size={15} aria-hidden />Cambiar</Button>
    </section>
  );
}
