# Arquitectura

Para quien lo usa es una sola app. Por dentro tiene partes que pueden fallar sin arrastrar a las demás:

| Carpeta | Qué hace |
|---|---|
| `motor/` | Usa la biblioteca de OBS (`libobs`) desde Go, sin su ventana: captura, mezcla, comprime y graba. |
| `estudio/` | El programa: tomas, sonido, rótulos, aire, grabación, revisión y lo que la página puede pedir. |
| `uplink/` | Reparte la señal entre las redes de la computadora. |
| `ui/` | La interfaz, una página. Vive en otro proceso de Windows. |
| `main.go`, `window_windows.go`, `desk_windows.go` | La ventana, los dos monitores nativos y los diálogos de Windows. |

## Reglas

- **El video no pasa por la página.** El motor dibuja la previa y el programa con la tarjeta de video, en dos ventanas puestas
  encima de la página. Las miniaturas van en una sola hoja JPEG, a 6 por segundo.
- **La red está fuera del motor.** El motor entrega la señal a un puerto de `127.0.0.1` y un mensajero propio la lleva por SRT.
  La salida SRT de OBS podía quedarse colgada para siempre al reconectar; con esto, un servidor caído no toca al motor.
- **Nunca se espera a la red con el estudio detenido.** Abrir y cerrar una salida puede tardar segundos: las tomas siguen
  cambiando. Hay un solo intento de conexión a la vez.
- **La grabación tiene su propio codificador:** cuando baja la calidad del envío, el archivo no lo nota.
- **Si la página se cae**, la ventana la abre otra vez y la transmisión sigue. Cerrar la ventana al aire pide confirmación.
- El motor se usa por la interfaz C pública de `libobs`. Así se puede cambiar entre OBS y OBS Rust sin rehacer la app.
- El programa no comprueba licencias. Un servidor decide si acepta una señal que llega por varias conexiones, y un problema
  de licencia nunca corta una transmisión en curso.

## Seguridad

- La página solo se sirve en `127.0.0.1`, con una clave que cambia en cada arranque.
- El mando del teléfono está apagado de serie. Encendido, solo puede preparar y cambiar tomas: no recibe direcciones, claves,
  archivos ni dispositivos.
- Un teléfono que quiera ser cámara necesita la clave que va en su código QR; la señal viaja cifrada.
- El registro (`%APPDATA%\NodoEstudio\registro.txt`) guarda las claves tapadas.

## Hilos

Todo lo del motor corre en un solo hilo (`Engine.Do`). Orden de los cerrojos: primero el del estudio y después el motor.
Los monitores se abren desde un hilo que no sea el de la ventana, porque el motor le habla mientras los crea.
