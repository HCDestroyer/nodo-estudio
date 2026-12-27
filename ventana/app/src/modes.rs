//! What a new panel begins with (as Setup in estudio/prompter.go). Each one turns on only what it uses.
use serde_json::{json, Value};

use crate::designs::{design, fresh};
use crate::model::Graphic;

pub struct Mode {
    pub id: &'static str,
    pub name: &'static str,
    pub about: &'static str,
    pub then: &'static str,
}

const fn mode(id: &'static str, name: &'static str, about: &'static str, then: &'static str) -> Mode {
    Mode { id, name, about, then }
}

pub const MODES: [Mode; 7] = [
    mode(
        "deportes",
        "Deportes",
        "Marcador, tiempo, repetición y publicidad en L",
        "Escribe los equipos en Gráficos. Para que la cámara lenta se vea suave, pon 60 cuadros en Destino y ajustes.",
    ),
    mode("noticias", "Noticias", "Apuntador, titulares, avisos que corren y reloj", "Escribe el texto del apuntador y ábrelo en la pantalla que está frente a la cámara."),
    mode("canal", "Canal", "Listas de videos a su hora, con reloj y avisos", "Arma tus listas y horarios en Automático."),
    mode("irl", "En la calle", "Teléfonos como cámaras y varias conexiones a la vez", "Agrega el teléfono como escena y enciende el mando para manejar todo desde la mano."),
    mode("concierto", "Concierto", "Las cámaras cambian con la música, y la letra en pantalla", "Agrega tus cámaras y el sonido, y elígelas en Automático."),
    mode("entrevista", "Entrevista o podcast", "La cámara sigue a quien habla", "Agrega una cámara y un micrófono por persona, y únelos en Automático."),
    mode(
        "iglesia",
        "Iglesia o conferencia",
        "Letras y versículos página por página, y diapositivas",
        "Pega las letras en Gráficos. Las diapositivas se agregan como escena: captura la ventana de tu presentación.",
    ),
];

fn one(kind: &str, style: &str, name: &str) -> Graphic {
    Graphic { name: name.into(), ..fresh(kind, Some(style)) }
}

fn names(style: &str) -> Graphic {
    Graphic { follow: true, on: true, ..one("lower", style, "Nombre de la escena") }
}

fn soon() -> Graphic {
    Graphic { title: "Empezamos en".into(), ..one("timer", "libre", "Cuenta regresiva") }
}

fn notices(style: &str, tag: &str) -> Graphic {
    Graphic { title: "Escribe aquí tus avisos".into(), subtitle: tag.into(), ..one("ticker", style, "Avisos") }
}

fn pages(style: &str, name: &str, pages: &[&str]) -> Graphic {
    Graphic { pages: pages.iter().map(|p| (*p).into()).collect(), ..one("words", style, name) }
}

fn named(id: &str, name: &str) -> Graphic {
    Graphic { name: name.into(), ..design(id) }
}

pub fn setup(id: &str) -> Value {
    let (graphics, replay, prompter, way) = match id {
        "deportes" => (vec![one("score", "barra", "Marcador"), named("l", "Publicidad en L"), names("corte"), soon()], true, false, ""),
        "noticias" => (vec![names("noticia"), notices("franja", "Última hora"), one("clock", "caja", "Reloj"), named("two", "Dos a la vez")], false, true, ""),
        "canal" => (vec![Graphic { on: true, ..one("clock", "libre", "Reloj") }, notices("linea", ""), named("l", "Publicidad en L")], false, false, ""),
        "irl" => (vec![names("pildora"), one("clock", "libre", "Reloj"), soon()], false, false, ""),
        "concierto" => {
            let song = Graphic { title: "Nombre de la canción".into(), subtitle: "Artista".into(), seconds: 10, ..one("lower", "limpio", "Canción") };
            (vec![song, pages("limpio", "Letra", &["Primera estrofa", "Segunda estrofa"]), soon()], false, false, "beat")
        }
        "entrevista" => (vec![names("tarjeta"), pages("franja", "Preguntas", &["Primera pregunta", "Segunda pregunta"])], false, false, "voice"),
        _ => (
            vec![
                pages("franja", "Letras", &["Primera estrofa", "Segunda estrofa"]),
                pages("pantalla", "Versículo", &["Escribe aquí el versículo"]),
                names("limpio"),
                named("two", "Presentación y cámara"),
                soon(),
            ],
            false,
            false,
            "",
        ),
    };
    json!({ "graphics": graphics, "replay": replay, "prompter": prompter, "way": way })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_mode_has_what_it_says() {
        for m in &MODES {
            let v = setup(m.id);
            let all = v["graphics"].as_array().unwrap();
            assert!(all.len() > 1, "{}", m.id);
            for g in all {
                assert!(!g["name"].as_str().unwrap().is_empty() && !g["style"].is_null(), "{g}");
                assert_eq!(g["kind"] == "canvas", g.get("layers").is_some(), "{g}");
            }
        }
        assert_eq!(setup("deportes")["replay"], true);
        assert_eq!(setup("entrevista")["way"], "voice");
    }
}
