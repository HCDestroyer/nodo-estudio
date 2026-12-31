# Créditos y avisos

Nodo Estudio © 2026 HC Destroyer. Programa libre con licencia GPL‑3.0 o posterior, sin garantía.

Es un proyecto independiente. No está afiliado a los proyectos que se nombran aquí ni cuenta con su respaldo.

| Proyecto | Licencia | Para qué |
|---|---|---|
| [OBS Studio](https://github.com/obsproject/obs-studio) 32.2.2 | GPL‑2.0 o posterior | Motor de video (`libobs`) y sus complementos, sin cambios |
| [FFmpeg](https://ffmpeg.org) y [x264](https://www.videolan.org/developers/x264.html) | GPL‑3.0 o posterior y GPL‑2.0 o posterior | Leer, codificar y grabar; vienen con el motor |
| [libvpx](https://chromium.googlesource.com/webm/libvpx) | BSD‑3‑Clause | Guardar las animaciones sin fondo; viene con el motor |
| [libsrt](https://github.com/Haivision/srt), [librist](https://code.videolan.org/rist/librist), [curl](https://curl.se) y [zlib](https://zlib.net) | MPL‑2.0, BSD‑2‑Clause, curl y zlib | Señales por red; vienen con el motor |
| [Chromium Embedded Framework](https://github.com/chromiumembedded/cef) y Chromium, con [obs-browser](https://github.com/obsproject/obs-browser) | BSD‑3‑Clause; GPL‑2.0 o posterior | Páginas web y gráficos; sin cambios, como los reparte OBS Studio |
| [Qt 6](https://www.qt.io) (Core, Gui, Widgets) | LGPL‑3.0 | Lo necesita obs-browser; bibliotecas sueltas, sin cambios |
| [gosrt](https://github.com/datarhei/gosrt) | MIT | Envío por SRT |
| [egui](https://github.com/emilk/egui) (con eframe, epaint y sus letras), [winit](https://github.com/rust-windowing/winit), [glow](https://github.com/grovesNL/glow), [glutin](https://github.com/rust-windowing/glutin) y [AccessKit](https://github.com/AccessKit/accesskit) | MIT, Apache‑2.0, OFL‑1.1 y UFL‑1.0 | La ventana |
| [serde](https://serde.rs), [image](https://github.com/image-rs/image) y [qrcodegen](https://www.nayuki.io/page/qr-code-generator-library) | MIT o Apache‑2.0 | Los datos, las imágenes y los códigos de la ventana |
| [arboard](https://github.com/1Password/arboard) y [clipboard-win](https://github.com/DoumanAsh/clipboard-win) | MIT o Apache‑2.0, y BSL‑1.0 | Copiar y pegar con otros programas |
| [golang.org/x/image](https://pkg.go.dev/golang.org/x/image) | BSD‑3‑Clause | Preparar las imágenes que se cargan en el ATEM |
| [go-webview2](https://github.com/jchv/go-webview2) | MIT | La ventana de repuesto, si falta la otra |
| [React](https://react.dev), [HeroUI](https://heroui.com), [Lucide](https://lucide.dev), [qrcode](https://github.com/soldair/node-qrcode) | MIT, Apache‑2.0, ISC, MIT | Los gráficos, el mando del teléfono y los iconos |
| [atem-connection](https://github.com/Sofie-Automation/sofie-atem-connection) | MIT | Referencia del protocolo de los mezcladores ATEM; no hay código suyo |

`LICENCIAS.txt`, que se instala con el programa, trae el texto de cada licencia, también el de las bibliotecas que van dentro de
las del motor. `AUTORES-OBS.txt` nombra a quienes hacen OBS Studio.

ATEM y Blackmagic Design son marcas de su dueño. Si su componente está instalado, el estudio lo usa para el control por USB; no se
incluye.

## El código del motor

`scripts/motor.sh` toma los archivos del motor de una copia de OBS Studio para Windows tal como la reparte su proyecto.
Su código está en <https://github.com/obsproject/obs-studio/tree/32.2.2>, y el de las bibliotecas que lo acompañan, con la forma
de construirlas, en <https://github.com/obsproject/obs-deps>.
