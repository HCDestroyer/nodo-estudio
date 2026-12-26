import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { SaverView, type Saver } from "./SaverView";

/** The page the engine opens for a saver. It asks now and then how it has to be: a change is seen without starting again. */
function Page() {
  const [v, setV] = useState<Saver | null>(null);
  useEffect(() => {
    const id = new URLSearchParams(location.search).get("id") ?? "";
    let last = "";
    const look = async () => {
      try {
        const r = await fetch(`saver/${id}`);
        const body = r.ok ? await r.text() : last;
        if (body !== last) {
          last = body;
          setV(JSON.parse(body) as Saver);
        }
      } catch {
        // The program is closing.
      }
    };
    void look();
    const t = setInterval(() => void look(), 700);
    return () => clearInterval(t);
  }, []);
  return v ? <SaverView v={v} files="file/" style={{ width: "100vw", height: "100vh" }} /> : null;
}

document.documentElement.style.background = "#0b0c0f";
document.body.style.cssText = "margin:0;overflow:hidden";
createRoot(document.getElementById("root")!).render(<Page />);
