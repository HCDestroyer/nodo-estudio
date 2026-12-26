# Elección del motor

Medido el 2026-12-26 en Windows 11, i7‑8700K y GTX 1650. La misma mezcla en los tres: cuatro videos 1080p30 leídos con la
tarjeta de video, uno a pantalla completa y tres en recuadro, codificados en H.264 a 6 Mbit/s y 1080p30 con NVENC.

| | OBS Studio 32.2.2 | OBS Studio Rust 1.1.2 | Chromium (Edge 159) |
|---|---|---|---|
| Duración | 4 min | 4 min | 26 s |
| Cuadros perdidos al transmitir | 0 | 0 | 0 |
| Cuadros atrasados al dibujar | 2 de 7243 | 3 de 7236 | 0 de 780 |
| Procesador (1 = un hilo de 12) | 0,82 | 0,67 | 0,38 |
| Memoria | 1932 MB | 1956 MB | 655 MB |
| Tarjeta de video | 32 % | 33 % | 36 % |
| Arranque | 2,7 s | 2,6 s | — |

**Límites de la prueba.** El procesador se midió una sola vez en cada uno, por ciclos reales durante 30 s (14 s en
Chromium). Chromium no mezclaba sonido, ni grababa a disco, ni cargaba una interfaz completa: su cifra es la de un mínimo.
Falta probar cámaras reales, sonido y sesiones de horas.

## Decisión

**La biblioteca de OBS (`libobs`), sin su ventana.** No se elige por consumo: Chromium gasta menos en esta prueba. Se elige
por lo que trae resuelto: capturadoras y cámaras, WASAPI y ASIO, filtros, HEVC, grabación, complementos y años de arreglos.
Además corre en otro proceso que la página: un fallo de la interfaz no corta la transmisión.

**Con el OBS oficial de serie y OBS Rust como alternativa.** Los dos rindieron casi igual y comparten la interfaz C. En la
semana del 19 al 26 de diciembre, OBS Rust integró 262 cambios y recibió 151 avisos de fallo; el oficial integró 5. Para
transmitir sin cortes pesa más lo estable. Se prueba cada versión con ambos y se cambia cuando OBS Rust lo merezca.
