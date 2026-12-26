# Arquitectura

Para quien lo usa es una sola app. Por dentro tiene tres partes, y cada una puede fallar sin arrastrar a las demás:

| Parte | Qué hace |
|---|---|
| **Motor** | Captura, mezcla, codifica, graba y transmite. Usa la biblioteca de OBS (`libobs`) sin su ventana. |
| **Interfaz** | Escenas, previa y programa, sonido y ajustes. Si se cierra, el motor sigue transmitiendo. |
| **Varias conexiones** | Reparte la señal entre las redes de la computadora. |

## Reglas

- El video no pasa por la interfaz: el motor dibuja la previa y el programa directamente en la ventana.
- El motor se usa por la interfaz C pública de `libobs`. Así se puede cambiar entre OBS y OBS Rust sin rehacer la app.
- El programa no comprueba licencias. Un servidor decide si acepta una señal que llega por varias conexiones.
- Un problema de licencia nunca corta una transmisión en curso.
