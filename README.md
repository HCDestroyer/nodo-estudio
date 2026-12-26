# Nodo Estudio

Programa libre para producir en vivo desde la computadora: cámaras, capturadoras, mezcladores, sonido y teléfonos como
cámaras, con vista previa y programa.

> **Estado:** la versión 0.4.0 funciona en Windows 10 y 11 de 64 bits, todavía sin publicar.

## Qué hace

- **Todo es una toma.** Una cámara, una capturadora, un teléfono, una señal por red, la pantalla, un video, una imagen, una página web o varias juntas. Un clic
  la prepara en la previa y «Fundir» o «Cortar» la pasa al aire. Doble clic la pasa directo.
- **Hasta 32 tomas en orden:** grupos con nombre y un buscador. Las teclas `1` a `9` siguen a las que se ven.
- **Cambio automático:** pasa de una cámara a otra con el tiempo de cada una y se salta las que no tengan imagen. Si alguien
  cambia a mano, espera hasta que le digan que siga.
- **Canal automático:** listas de videos, imágenes y tomas, cada una a su hora y en sus días, con publicidad cada cierto tiempo
  o con un botón. Un video interrumpido sigue donde iba.
- **Paneles:** el estudio entero (tomas, sonido, gráficos y programación) se guarda con un nombre. Se crean, copian y abren.
- **Ventanas, videos que se repiten y salvapantallas** como tomas.
- **Gráficos encima de la imagen**, con su biblioteca: tercios inferiores en diez estilos, logo, publicidad (imágenes y
  videos con su orden, tiempo y transición), texto que corre, reloj y páginas web con fondo transparente. Cada uno se
  arrastra a donde haga falta y se enciende con un botón. El nombre de la toma al aire puede salir solo.
- **Sonido** de consolas, micrófonos, tomas y de la propia computadora, con medidor, volumen, silencio y retraso por canal.
- **Teléfonos como cámaras** con un código QR, y **mando desde el teléfono** para cambiar de toma.
- **Revisión antes de salir:** tomas, sonido, destino, conexiones, tarjeta de video y disco.
- **Señales por red como tomas:** SRT (llamando o esperando), UDP y RTP (también multicast), HLS, RTSP y RTMP, con su sonido.
- **Transmite** por SRT, RTMP, HLS, UDP o RTP a cualquier servidor. Si se corta, vuelve a conectar solo y las tomas siguen cambiando.
- **Varias conexiones a la vez** (cable, Wi‑Fi y datos móviles) hacia un servidor que lo admita, bajando la calidad cuando
  no alcanza y subiéndola cuando hay lugar.
- **Un servidor Nodo, desde aquí:** se conecta con un enlace del panel. Título, descripción y destinos se manejan desde el
  estudio, también los servidores RTMP propios, y «Salir al aire» los abre todos.
- **Control de un ATEM**, por USB o por red: elegir cámara, cortar y fundir, ver cuál está al aire y poner en pantalla el
  nombre de quien está en ella. Su imagen entra como una cámara más.
- **Graba aparte** en la computadora, con buena calidad aunque el internet falle.
- **Pantalla de espera automática** si la toma al aire se queda sin imagen.

El programa es completo y gratuito. Un servidor Nodo con licencia añade lo que se hace fuera de la computadora: juntar
varias conexiones, seguir al aire si la computadora se apaga y repartir la señal a las plataformas.

## Teclas

| Tecla | Hace |
|---|---|
| `1` a `9` | Prepara esa toma |
| `F` | Fundir |
| `C` | Cortar |

## Construirlo

Hacen falta Go, Node, Docker (para el instalador) y una copia de OBS Studio 32.2.2 para Windows, descomprimida.

```bash
OBS=/ruta/a/obs bash build.sh 0.4.0
```

Deja el programa en `build/Nodo Estudio` y el instalador al lado. Se instala para la persona que lo usa, sin permisos de
administrador. Los ajustes quedan en `%APPDATA%\NodoEstudio`.

Pruebas: `npm test`, `go test ./uplink ./mixer` y `scripts/probar.sh`, que usa el motor de verdad. `go run ./scripts/atem-simulado` hace
de ATEM para probar el control sin uno.

## Documentos

- [Arquitectura](docs/arquitectura.md)
- [Elección del motor](docs/motor.md)
- [Etapas](docs/etapas.md)
- [Créditos y avisos](NOTICE.md)

## Licencia

[GPL‑3.0 o posterior](LICENSE). Puedes usarlo, estudiarlo, cambiarlo y repartirlo con la misma licencia.
