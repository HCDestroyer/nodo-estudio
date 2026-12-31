# Arquitectura

Para quien lo usa es una sola app. Por dentro tiene partes que pueden fallar sin arrastrar a las demás:

| Carpeta | Qué hace |
|---|---|
| `motor/` | Usa la biblioteca de OBS (`libobs`) desde Go, sin su ventana: captura, mezcla, comprime y graba. |
| `estudio/` | El programa: escenas, sonido, gráficos, aire, grabación, revisión y lo que la página puede pedir. |
| `uplink/` | Reparte la señal entre las redes de la computadora. |
| `mixer/` | Controla un ATEM. Por red habla su protocolo; por USB usa el componente de Blackmagic. `mixer/sim` hace de ATEM en las pruebas. |
| `ventana/app` | La ventana, en Rust con egui. Es otro programa: `nodo-estudio-ventana.exe`. |
| `ventana/kit` | Sus botones, campos, listas y diálogos (`reelstore-ui`), con el aspecto de HeroUI. No sabe nada del estudio. |
| `ui/` | Lo que se dibuja con páginas: los gráficos que van al aire y el mando del teléfono. También la interfaz de repuesto. |
| `main.go`, `native_windows.go`, `desk_windows.go` | Abren la ventana, ponen en ella los dos monitores y los diálogos de Windows. |

## Reglas

- **El video no pasa por la ventana.** El motor dibuja la previa y el programa con la tarjeta de video, en dos ventanas puestas
  encima de la otra. Las miniaturas van en una sola hoja, a 5 o 6 por segundo, y se
  dibujan en el mismo instante que los medidores de sonido: cada vez que la ventana se redibuja cuesta.
- **La red está fuera del motor.** El motor entrega la señal a un puerto de `127.0.0.1` y un mensajero propio la lleva por SRT.
  La salida SRT de OBS podía quedarse colgada para siempre al reconectar; con esto, un servidor caído no toca al motor.
- **Nunca se espera a la red con el estudio detenido.** Abrir y cerrar una salida puede tardar segundos: las escenas siguen
  cambiando. Hay un solo intento de conexión a la vez.
- **El control del ATEM no toca la imagen.** Su imagen entra como una cámara; si el control se pierde, nada se corta. Por
  USB corre en un proceso aparte (`nodo-estudio atem`): un fallo del componente de Blackmagic no llega al programa.
- **Un saludo a la vez, y con el camino abierto.** SRT saluda una sola vez y espera: si se pierde, se paga la espera entera.
  Por eso el mensajero espera a que haya una conexión, y sus primeros intentos son cortos.
- **Las señales que entran** las abre FFmpeg dentro del motor, y solo con los tipos de `estudio/stream.go`: así una dirección
  no puede abrir archivos. RIST queda fuera: la biblioteca que trae el motor cierra el programa si su puerto está ocupado.
  Una señal que deja de llegar se nota a los 3 segundos (`still`) y se abre otra vez.
- **Por UDP y RTP** la señal la pone en la red el propio programa (`estudio/wire.go`), con la red y el alcance del multicast.
- **Los archivos del canal** son escenas escondidas (`roll-…`): se abren unos segundos antes, se dejan quietos en su primer cuadro
  y al salir solo se suelta la pausa. Reiniciar un video que ya se ve deja un cuadro negro (`TestNoEmptyPicture` lo vigila).
- **Un disco de red que no contesta no detiene el estudio:** el canal pregunta por cada archivo aparte (`reach`), se lo salta y
  lo dice.
- **Paneles:** el abierto vive en los ajustes; los demás, en `paneles/`. Un archivo de la biblioteca se borra solo si ningún
  panel lo usa. A dónde sale la señal es de la computadora, igual para todos.
- **La grabación tiene su propio codificador:** cuando baja la calidad del envío, el archivo no lo nota.
- **Si la ventana se cae**, el estudio la abre otra vez en menos de un segundo y la transmisión sigue. Cerrar la ventana al aire pide confirmación.
- El motor se usa por la interfaz C pública de `libobs`. Así se puede cambiar entre OBS y OBS Rust sin rehacer la app.
- El programa no comprueba licencias. Un servidor decide si acepta una señal que llega por varias conexiones, y un problema
  de licencia nunca corta una transmisión en curso.

## La ventana

El estudio abre la ventana y le habla por su entrada y su salida, una línea de JSON cada vez: le manda el estado, y ella pide lo
mismo que pediría la página (`{"do": "go", "id": …}`), con un número para saber de qué es cada respuesta. No hay puertos ni claves.

- **Las imágenes van por memoria compartida**, sin comprimir: la hoja de miniaturas, y otra de 1280×720 para lo que se está
  haciendo o usando.
- **Los gráficos los dibuja el motor**, con la misma página que sale al aire (`capa.html?draft`), también en la biblioteca y al
  editarlos: lo que se ve es lo que sale. La ventana solo pone encima las asas y las líneas.
- **Nada espera al estudio.** Un botón cambia al pulsarlo y vuelve atrás si la respuesta es que no.
- **Una prueba vigila que se entiendan:** `estudio/contract_test.go` escribe un estado con todos los campos y
  `ventana/app/tests/contrato.rs` comprueba que la ventana los lee todos.
- **Si se cae tres veces seguidas**, se abre la página en el navegador. Con `NODO_ESTUDIO_PAGINA=1`, o si falta su archivo, se
  usa la ventana de antes (WebView2).
- **A toda velocidad:** Windows ahorra energía con los programas que no tienen una ventana a la vista, y el motor ya no la tiene.
  Por eso pide que no se haga con él (`fullSpeed`); sin eso gastaba un 40 % más de procesador.

## Seguridad

- La página solo se sirve en `127.0.0.1`, con una clave que cambia en cada arranque.
- El mando del teléfono está apagado de serie. Encendido, solo maneja lo que ya está preparado (escenas, gráficos, marcador,
  apuntador, repeticiones, publicidad y botones): no recibe direcciones, claves, enlaces, archivos ni dispositivos.
- Un teléfono que quiera ser cámara necesita la clave que va en su código QR; la señal viaja cifrada.
- La clave que da un servidor Nodo sirve para una sola transmisión y se guarda en los ajustes; la página y el teléfono no la
  reciben. Las claves de los destinos se guardan en el servidor y no vuelven.
- El registro (`%APPDATA%\NodoEstudio\registro.txt`) guarda las claves tapadas.

## Hilos

Todo lo del motor corre en un solo hilo (`Engine.Do`). Orden de los cerrojos: primero el del estudio y después el motor.
Los monitores se abren desde un hilo que no sea el de la ventana, porque el motor le habla mientras los crea.

## El lienzo

Cada entrada de una escena tiene su lugar (`estudio/place.go`): esquina, tamaño y recorte de cada lado, en porcentaje de la
imagen, así que sirve igual a 720p que a 1080p. Los repartos preparados (lado a lado, esquina…) son solo lugares ya puestos.

- **Mover no toca el aire:** mientras se arrastra, el motor arma una escena aparte con lo que se está probando (`TryPlaces`) y la
  manda solo a la ventana. El programa cambia una vez, al guardar, y lo nuevo se pone antes de quitar lo viejo.
- **Una entrada repetida se oye una sola vez**, y una oculta no se oye.
- **La ventana** usa las mismas asas, líneas y teclas para los gráficos y para las entradas (`stage.rs`).
- **Cada ventana va por partes**, con `tabs` de la librería: se ve una a la vez y solo las que esa escena o ese destino tiene.

### Ajuste

Un lugar dice también cómo va la imagen dentro de él (`estudio/fit.go`): completa, llenándolo, estirada o a mano. Las cuentas
salen del tamaño real de la imagen, y la ventana hace las mismas (`fitting.rs`) para las asas y el contorno de lo que no se ve.

- **El motor vuelve a acomodar cada entrada cuando su imagen cambia de tamaño** (`motor/seat_windows.go`), antes de dibujar ese
  cuadro: un teléfono que gira al aire no deja franjas ni un cuadro negro.
- **Se usa la imagen como viene**, sin encogerla antes al tamaño del programa: al acercar una de 4K no pierde detalle. Dentro de una
  mezcla se usa la escena de la entrada solo si en ella se movió o se recortó.
- **Fotos y videos de teléfono:** el motor no lee cómo se sostuvo. De una foto se guarda una copia derecha en `fotos`, sin tocar la
  original (`photo.go`); un video se gira al dibujarlo (`film.go`).
- Una imagen de más de 16 384 píxeles por lado no la acepta la tarjeta: se avisa al agregarla.

### Formas y bordes

Un lugar puede llevar una forma con su línea y su luz (`estudio/look.go`). La dibuja un filtro propio (`motor/shape_windows.go`)
que el programa registra en el motor: la tarjeta calcula, en cada punto, la distancia a la figura, y de ahí salen el corte, la
línea y la luz, sin archivos ni complementos.

- La entrada va dentro de una escena propia del tamaño de la imagen, y el filtro va en esa escena: así la luz sale del recorte.
  Las entradas sin forma ni borde no pasan por ahí y no cuestan nada.
- Las cuentas se hacen en luz lineal, como mezcla el motor. En valores de pantalla la luz del neón se apagaba enseguida.
- Los estilos guardados son copias: cambiar uno no cambia las entradas que lo usan.

### Uniones y pantalla verde

Una mezcla guarda el ancho de sus uniones (`Take.Blend`, `estudio/join.go`). En cada lado donde dos entradas se tocan, las dos
crecen hasta media franja y la que está encima entra poco a poco; la de abajo sigue entera, así que nunca se ve el fondo entre
ellas. Los lugares guardados no cambian: al volver a «Corte» todo queda como estaba. Las que tienen forma o borde no se unen.

El color que se quita (`Place.Key`, `estudio/key.go`) lo hace el filtro del motor, puesto antes de la forma. Los números van de 0
a 100 y llegan solo a la mitad de la escala del filtro: más allá se va también la piel. Al tomar el color de la imagen, el
editor la pide sin el filtro, y usa el promedio de un cuadro pequeño, porque ninguna tela es pareja.

Las imágenes con transparencia se mezclan en luz lineal, como todo lo demás. Sin eso, lo medio transparente quedaba con un
borde oscuro.

### Gráficos que salen solos

Una escena y cada cámara del ATEM pueden llevar gráficos para cuando están al aire y para cuando son las siguientes
(`estudio/cues.go`). Solo cuentan los cambios: lo que alguien quita a mano no vuelve hasta que esa cámara salga otra vez, y lo que
alguien había puesto se queda cuando la cámara se va. El ATEM avisa al momento, sin esperar a la vuelta del reloj.

## Los gráficos

Todo lo que va encima de la imagen lo dibuja una sola página transparente, del tamaño de la imagen (`ui/capa.html`), que el
motor abre como una fuente más. El programa la sirve en 127.0.0.1, en una dirección con una clave que cambia en cada
arranque, y le dice qué dibujar cada vez que cambia algo. La biblioteca y el editor usan el mismo dibujante
(`ui/graphics/Graphic.tsx`), con medidas relativas al alto de la imagen: lo que se ve al editar es lo que sale.

- El lugar de un gráfico es la parte del espacio libre que queda a su izquierda y encima (0 a 100): nunca se sale.
- Los archivos se copian a `%APPDATA%\NodoEstudio\graficos` y se borran con el último gráfico que los usa.
- La página no sabe abrir los videos sin fondo que guardan los programas de edición (MOV con Animation, ProRes 4444, PNG o
  CineForm). Al agregarlos, `film/` los vuelve a escribir en VP9 con su transparencia, con las bibliotecas de FFmpeg que ya trae
  el motor, en un proceso aparte y de menor prioridad: un archivo dañado acaba con ese proceso y no con el aire. Los sitios de
  las estructuras de esas bibliotecas están en `film/film_windows.go`; al cambiar de versión del motor hay que revisarlos, y
  `go test ./film` con `NODO_MOTOR` lo dice.
- Las páginas web de la biblioteca son fuentes aparte, cada una en su lugar, por debajo de esa capa.
- Si el proceso que dibuja la capa se cae, deja de verse enseguida y se abre de nuevo; la imagen y el aire siguen.

## El regreso tras una caída

Mientras corre, el programa tiene un vigilante: el mismo ejecutable en otro proceso, que recibe un latido cada segundo. Si el
programa cae estando al aire, o pasa 25 segundos sin latir, el vigilante lo abre otra vez y sigue donde iba. Tras cinco
regresos seguidos se queda cerrado, y al abrirlo pregunta. Lo que la persona cierra no se reabre.

- **Ajustes dañados:** se escriben en otro archivo que luego toma el nombre, y cada diez minutos se deja una copia
  (`estudio-copia.json`). Si el archivo no se puede leer, se abre la copia, se avisa, el dañado se aparta con el nombre
  `estudio-danado.json` y no se borra nada de la biblioteca. Una copia nunca sale al aire por sí sola.
- **Los programas auxiliares pueden morir** (la página de la ventana, los gráficos, sus procesos de la tarjeta y de la red): se
  abren otra vez en 2 a 4 segundos y la señal no lo nota. Si no vuelve la ventana, su página se abre en el navegador.

## Lo que gasta

- Las miniaturas se dibujan solo si alguna página las pidió en los últimos 3 segundos, y se comprimen una vez para todas.
- Una fuente que ya tiene el tamaño de la imagen no se escala. Si no lo tiene, se usa bicúbico, o promedio de área si se
  reduce a poco más de la mitad o menos. En modo ligero, siempre el de la tarjeta.
- La barra de estadísticas (`machine/`) mide solo mientras se ve, cada 2 segundos, y cuenta ciclos del procesador: los tiempos
  que da Windows no ven casi nada de lo que trabaja a ratos muy cortos.
- Si la computadora se atrasa, bajan las miniaturas por segundo antes que nada de lo que sale al aire.
