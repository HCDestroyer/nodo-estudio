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

## Nodo Estudio frente a OBS (0.5.0)

La misma escena en los dos: cuatro videos 1080p30, fundido cada 4 s entre uno y los cuatro juntos, un rótulo con reloj hecho
con una página, vista previa y programa a la vista, y grabación a 12 Mbit/s. Rondas alternadas de 16 s, por ciclos de
procesador; mediana de cada uno, sin dos rondas en las que la computadora estaba ocupada con otra cosa.

| | Nodo Estudio 0.5.0 | OBS Studio 32.2.2 |
|---|---|---|
| Con la tarjeta codificando (1 = un hilo de 12) | 0,64 | 0,49 |
| Sin la tarjeta y con 2 núcleos | 1,71 | 1,56 |
| Igual, en modo ligero (720p) | 0,90 | sin medir a 720p |
| Memoria | 1,53 GB | 1,21 GB |

El motor es el mismo y cuesta lo mismo. Lo que Nodo gasta de más es su ventana, que es una página (unas 0,07 y 300 MB, los del
navegador de Windows), las miniaturas en JPEG y sus vigilantes. Pasar las miniaturas sin comprimir no ayudó: lo que ahorra el
programa lo gasta la ventana.

## Con la ventana nativa (0.7.0)

La misma prueba, en la misma computadora y el mismo día, con la tarjeta codificando. El motor es el mismo en las dos columnas de
Nodo: solo cambia la ventana.

| | Ventana nativa | Ventana de página | OBS Studio 32.2.2 |
|---|---|---|---|
| Procesador (1 = un hilo de 12), mediana | 0,61 (de 0,57 a 0,64) | 0,69 (de 0,67 a 0,70) | 0,51 (de 0,49 a 0,58) |
| De eso, la ventana | 0,04 | 0,07 | — |
| Memoria | 1,26 GB | 1,54 GB | 1,20 GB |

Rondas de 16 s: cuatro, cuatro y tres. La primera medida salió peor que la página (0,84): Windows frenaba al motor porque la
ventana ya no era suya. Se arregló con `fullSpeed`.

## Decisión

**La biblioteca de OBS (`libobs`), sin su ventana.** No se elige por consumo: Chromium gasta menos en esta prueba. Se elige
por lo que trae resuelto: capturadoras y cámaras, WASAPI y ASIO, filtros, HEVC, grabación, complementos y años de arreglos.
Además corre en otro proceso que la página: un fallo de la interfaz no corta la transmisión.

**Con el OBS oficial de serie y OBS Rust como alternativa.** OBS Rust gastó menos procesador en esa única
medición (0,67 frente a 0,82) y los dos comparten la interfaz C. En la semana del 19 al 26 de diciembre, OBS Rust integró
262 cambios y recibió 151 avisos de fallo; el oficial integró 5. Para transmitir sin cortes pesa más lo estable. Se prueba cada versión con ambos y se cambia cuando OBS Rust lo merezca.
