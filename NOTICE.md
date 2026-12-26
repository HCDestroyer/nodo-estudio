# Créditos y avisos

Nodo Estudio es un proyecto independiente. No está afiliado a los proyectos que se nombran aquí ni cuenta con su respaldo.

| Proyecto | Licencia | Relación |
|---|---|---|
| [OBS Studio](https://github.com/obsproject/obs-studio) 32.2.2 | GPL‑2.0 o posterior | Motor de video (`libobs`), sus complementos y las bibliotecas que trae, sin cambios |
| [Chromium Embedded Framework](https://github.com/chromiumembedded/cef) y Chromium, con el complemento [obs-browser](https://github.com/obsproject/obs-browser) | BSD‑3‑Clause; GPL‑2.0 o posterior | Dibuja las páginas web y los gráficos; sin cambios, como lo reparte OBS Studio |
| [Qt 6](https://www.qt.io) (Core, Gui, Widgets) | LGPL‑3.0 | Lo necesita ese complemento; bibliotecas sueltas, sin cambios |
| [gosrt](https://github.com/datarhei/gosrt) | MIT | Envío por SRT |
| [go-webview2](https://github.com/jchv/go-webview2) | MIT | La ventana |
| [atem-connection](https://github.com/Sofie-Automation/sofie-atem-connection) | MIT | Referencia del protocolo de los mezcladores ATEM por red; no hay código suyo |
| ATEM Switchers, de Blackmagic Design | Propietaria | Su componente, si está instalado, da el control por USB; no se incluye |
| [React](https://react.dev), [HeroUI](https://heroui.com), [Lucide](https://lucide.dev), [qrcode](https://github.com/soldair/node-qrcode) | MIT, Apache‑2.0, ISC, MIT | La interfaz |
| [OBS Studio Rust](https://github.com/obs-rust/obs-studio) | GPL‑2.0 o posterior | Motor alternativo, compatible con el anterior; no se incluye |
| [Midulive](https://github.com/midudev/midulive) | GPL‑3.0 | Referencia de funciones; no hay código suyo |

El instalador incluye `LICENCIAS.txt`, con el texto de la licencia de cada biblioteca de la interfaz y del programa.

## El motor

`scripts/motor.sh` toma los archivos del motor de una copia de OBS Studio para Windows tal como la reparte su proyecto.
Su código está en <https://github.com/obsproject/obs-studio/tree/32.2.2> y el de las bibliotecas que lo acompañan (FFmpeg,
x264, libsrt, librist, curl, zlib, entre otras) en <https://github.com/obsproject/obs-deps>.

## Midulive

Si se incorpora código de Midulive, aquí y en la ventana debe aparecer:

> Based on Midulive by midudev (https://github.com/midudev/midulive)

y el proyecto entero pasa a repartirse bajo GPL‑3.0 (sin «o posterior»).
