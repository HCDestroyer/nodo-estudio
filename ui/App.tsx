import { useEffect, useState } from "react";
import { Button, Spinner, Toast } from "@heroui/react";
import { act, connect, useConnected, useStudio } from "./api";
import { AddTake } from "./AddTake";
import { Closing } from "./Closing";
import { Library } from "./graphics/Library";
import { PrompterScreen } from "./Prompter";
import { skew } from "./graphics/game";
import { Header, type View } from "./Header";
import { Live } from "./Live";
import { OutputView } from "./Output";
import { Remote } from "./Remote";
import { Review } from "./Review";
import { StatsBar } from "./Stats";
import { AutoView } from "./auto/AutoView";
import { say } from "./words";

const NOTICES: Record<string, string> = {
  back: "Nodo Estudio se cerró de golpe y ya volvió donde estaba. Revisa que todo se vea bien.",
  "back failed": "Nodo Estudio se cerró de golpe y no pudo volver al aire. Revisa a dónde sale y toca «Salir al aire».",
  settings: "El archivo de ajustes estaba dañado. Se recuperó la última copia: revisa que las escenas, los gráficos y la salida estén como los dejaste.",
  "settings lost": "El archivo de ajustes estaba dañado y no había copia. El estudio empezó de cero; el archivo dañado se guardó aparte.",
  recording: "La grabación se detuvo o no pudo empezar. Revisa que haya espacio en el disco y que la carpeta exista.",
};

export function App() {
  const s = useStudio();
  const connected = useConnected();
  const [view, setView] = useState<View>("live");
  const phone = location.hash === "#mando";
  useEffect(connect, []);
  useEffect(() => {
    const t = Date.now();
    if (connected) act<number>("now").then((ms) => { skew.ms = ms - (t + Date.now()) / 2; }, () => undefined);
  }, [connected]);
  if (!s) {
    return (
      <div className="grid h-full place-items-center p-6 text-center">
        <div className="flex flex-col items-center gap-4"><Spinner /><p>Abriendo el estudio</p></div>
      </div>
    );
  }
  const lost = s.notice.startsWith("lost:") ? s.takes.find((t) => t.id === s.notice.slice(5))?.name ?? "" : "";
  const notice = lost ? `«${lost}» se quedó sin imagen. Pasó la pantalla de espera para no cortar la transmisión.` : NOTICES[s.notice];
  if (location.hash === "#apuntador") return <PrompterScreen s={s} />;
  return (
    <div className="flex h-full min-h-0 flex-col">
      {connected ? null : <p role="alert" className="bg-[var(--amber)] px-5 py-2 text-sm font-medium text-black">Sin conexión con Nodo Estudio. Volverá sola.</p>}
      {phone ? <Remote s={s} /> : (
        <>
          <Header s={s} view={view} onView={setView} />
          {s.cut ? (
            <div role="alert" className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-[var(--separator)] bg-[#2a2310] px-5 py-2 text-sm" data-testid="was-cut">
              <p className="min-w-0 flex-1 basis-72">La última vez se cortó mientras transmitías o grababas.</p>
              <div className="flex flex-wrap gap-2">
                <Button size="sm" variant="secondary" onPress={() => act("leaveCut").catch(say)}>Dejarlo así</Button>
                <Button size="sm" onPress={() => act("comeBack").catch(say)} data-testid="come-back">Seguir donde iba</Button>
              </div>
            </div>
          ) : null}
          {notice ? (
            <div role="alert" className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-[var(--separator)] bg-[#2a2310] px-5 py-2 text-sm">
              <p className="min-w-0 flex-1 basis-72">{notice}</p>
              <Button size="sm" variant="secondary" onPress={() => act("dismiss").catch(say)}>Entendido</Button>
            </div>
          ) : null}
          {s.making ? (
            <div role="status" className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-[var(--separator)] bg-[#2a2310] px-5 py-2 text-sm" data-testid="making">
              <p className="min-w-0 flex-1 basis-72 break-words">Preparando «{s.making.name}» para que se vea sobre la imagen: {s.making.percent} %</p>
              <Button size="sm" variant="secondary" onPress={() => act("stopMedia").catch(say)}>Cancelar</Button>
            </div>
          ) : null}
          {view === "live" ? <Live s={s} onView={setView} /> : null}
          {view === "graphics" ? <Library s={s} /> : null}
          {view === "auto" ? <AutoView key={s.panel} s={s} /> : null}
          {view === "add" ? <AddTake s={s} onDone={() => setView("live")} /> : null}
          {view === "output" ? <OutputView s={s} /> : null}
          {view === "review" ? <Review s={s} onView={setView} /> : null}
          <StatsBar s={s} />
          <Closing s={s} />
        </>
      )}
      <Toast.Provider placement="bottom" />
    </div>
  );
}
