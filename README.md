# Nodo Estudio

Programa libre para producir en vivo desde la computadora: cámaras, capturadoras, mezcladores, sonido y teléfonos como
cámaras, con vista previa y programa.

> **Estado:** 0.10.0, para Windows 10 y 11 de 64 bits. Está en
> [Releases](https://github.com/HCDestroyer/nodo-estudio/releases). Haz un ensayo con tus equipos antes de usarla en un
> programa importante: las notas de la versión dicen qué falta por probar.

## Qué hace

- **Todo es una escena.** Una cámara, una capturadora, un teléfono, una señal por red, la pantalla, un video, una imagen, una página web o varias juntas. Un clic
  la prepara en la previa y «Fundir» o «Cortar» la pasa al aire. Doble clic la pasa directo.
- **Mover, agrandar y recortar** las entradas de una escena con el ratón, sobre la imagen en vivo y sin complementos:
  encimadas, duplicadas, ocultas o fijas, con líneas que ayudan a cuadrar. Lo que está al aire no cambia hasta guardar.
- **Cualquier tamaño y forma:** una imagen o un video más grande que el lienzo, vertical o panorámico se ve completo, llena la
  pantalla (y se elige qué parte se ve), se estira o se acomoda a mano, también a su tamaño original y con todo su detalle. Cada
  escena recuerda el suyo, y las nuevas entran con el último elegido. Las fotos y los videos de un teléfono entran derechos.
- **Formas, bordes y neón:** cada entrada puede ser un recuadro con esquinas redondeadas, círculo, triángulo, rombo, hexágono,
  inclinada o estrella, con línea y luz de uno a seis colores, quieta, que late, que da vueltas o con los colores girando, alrededor
  o solo a los lados. Hay estilos listos y se pueden crear, guardar y modificar los propios. La escena puede tener color de fondo.
- **Cámaras unidas sin corte (en el código, sin publicar):** las que se tocan de lado terminan en corte, en un degradado corto o fundidas en una franja ancha,
  del ancho que se elija. Cada entrada puede llevar también los bordes difuminados.
- **Pantalla verde (en el código, sin publicar):** quita una tela verde, azul o de otro color, tomado con un toque de la propia imagen. Lo que ya viene sin
  fondo se respeta sin hacer nada.
- **Gráficos que salen solos** con una escena o con cada cámara del ATEM, mientras está al aire o mientras es la siguiente.
- **Hasta 32 escenas en orden:** se arrastran para ordenarlas y para juntarlas en grupos con nombre, y hay un buscador. Las
  teclas `1` a `9` siguen a las que se ven.
- **Cambio automático:** pasa de una cámara a otra con el tiempo de cada una y se salta las que no tengan imagen: entre las
  escenas, entre las cámaras del ATEM o entre todas. Si alguien cambia a mano, espera hasta que le digan que siga.
- **Canal automático:** listas de videos, imágenes y escenas, cada una a su hora y en sus días, con publicidad cada cierto tiempo
  o con un botón. Un video interrumpido sigue donde iba.
- **Cámaras por música o por voz:** cambian con los golpes de la música, o muestran a quien habla.
- **Paneles:** el estudio entero (escenas, sonido, gráficos y programación) se guarda con un nombre. Al crear uno se elige para
  qué es: Deportes, Noticias, Canal, En la calle, Concierto, Entrevista o podcast, e Iglesia o conferencia. Llega con sus
  escenas, gráficos y botones preparados.
- **Repeticiones:** guarda los últimos segundos y los pasa otra vez, más lento si se quiere, y vuelve a la escena de antes.
- **Marcador deportivo** con cronómetro y cuenta atrás, que se lleva también desde el teléfono. Los patrocinadores salen debajo,
  al lado, por turnos en su lugar o en cada anotación.
- **Panel de botones** propio: cada botón hace uno o varios pasos (escena, gráfico, repetición, publicidad, sonido, grabación,
  enlace), con color y tecla, y se usa también desde el teléfono.
- **ReelStore:** su salida va encima de la imagen, sus capas se encienden con los botones y el programa se acomoda solo en el
  hueco de una publicidad en L.
- **Apuntador** en otra pantalla y **letras de canciones** por páginas.
- **Ventanas, videos que se repiten y salvapantallas** como escenas.
- **Gráficos encima de la imagen**, con su biblioteca: tercios inferiores en diez estilos, logo, publicidad (imágenes y
  videos con su orden, tiempo y transición), texto que corre, reloj y páginas web con fondo transparente. Cada uno se
  arrastra a donde haga falta y se enciende con un botón. El nombre de la escena al aire puede salir solo.
- **Animaciones sin fondo** de los programas de edición (MOV con canal alfa, WebM, GIF, PNG animado) encima de la imagen.
- **Sonido** de consolas, micrófonos, escenas y de la propia computadora, con medidor, volumen, silencio y retraso por canal.
- **Audífonos para quien dirige:** escucha una entrada, aunque esté silenciada o fuera del aire, o todo lo que sale. Nada de
  eso pasa al programa.
- **Pantalla a tu gusto:** los paneles se mueven, se juntan en pestañas y cambian de ancho; los monitores, las escenas y los
  botones, de tamaño.
- **Teléfonos como cámaras** con un código QR, y **mando desde el teléfono** para cambiar de escena.
- **Barra de estadísticas** siempre a la vista: la computadora, el programa y la transmisión, con cada conexión
  por separado cuando sale por varias. El detalle aparece al pasar el ratón o con un clic, y en color lo que va mal.
- **Revisión antes de salir:** escenas, sonido, destino, conexiones, tarjeta de video y disco.
- **Señales por red como escenas:** SRT (llamando o esperando), UDP y RTP (también multicast), HLS, RTSP y RTMP, con su sonido.
- **Transmite** por SRT, RTMP, HLS, UDP o RTP a cualquier servidor. Si se corta, vuelve a conectar solo y las escenas siguen cambiando.
- **Varias conexiones a la vez** (cable, Wi‑Fi, datos móviles o varias direcciones de una misma tarjeta) hacia un servidor que lo admita, bajando la calidad cuando
  no alcanza y subiéndola cuando hay lugar.
- **Un servidor Nodo, desde aquí:** con tu usuario del panel se manejan todas tus transmisiones, sus destinos, la calidad y la
  pantalla de espera; con un enlace, solo esa. También los servidores RTMP propios, y «Salir al aire» los abre todos.
- **Control de un ATEM**, por USB o por red: elegir cámara, cortar y fundir, ver cuál está al aire y poner en pantalla el
  nombre de quien está en ella. Su imagen entra como una cámara más, con su sonido, sin él o solo el sonido. También se
  manejan el sonido de cada una de sus entradas y sus imágenes: cargarlas, ponerlas como Still o sobreponerlas.
- **Graba aparte** en la computadora, con buena calidad aunque el internet falle.
- **Pantalla de espera automática** si la escena al aire se queda sin imagen.
- **Vuelve sola al aire** si el programa se cierra por un fallo o se congela, y al encender la computadora si se le pide.
- **Computadoras modestas:** el modo ligero trabaja a 720p y 30 cuadros, y las miniaturas solo se dibujan cuando alguien las mira.

El programa es completo y gratuito. Un servidor Nodo con licencia añade lo que se hace fuera de la computadora: juntar
varias conexiones, seguir al aire si la computadora se apaga y repartir la señal a las plataformas.

## Teclas

| Tecla | Hace |
|---|---|
| `1` a `9` | Prepara esa escena |
| `F` | Fundir |
| `C` | Cortar |

## Construirlo

Hacen falta Go, Node, Rust, Docker (para el instalador) y una copia de OBS Studio 32.2.2 para Windows, descomprimida.

```bash
OBS=/ruta/a/obs bash build.sh 0.10.0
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

© 2026 HC Destroyer. [GPL‑3.0 o posterior](LICENSE). Puedes usarlo, estudiarlo, cambiarlo y repartirlo con la misma licencia.
