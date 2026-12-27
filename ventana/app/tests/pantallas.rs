//! The window without a window: what the studio says goes in by the same lines as always, and what the window asks for is looked at.
//! With `FOTOS=folder` each screen is also left there as a picture; then use `-- --test-threads 1`, for they share the graphics card.
use std::io::{Cursor, Write};
use std::sync::mpsc::{channel, Sender};
use std::sync::{Arc, Mutex};

use egui::{vec2, Color32, ColorImage, Key, Role};
use egui_kittest::kittest::Queryable;
use egui_kittest::Harness;
use serde_json::{json, Value};
use ventana::app::{dress, App};
use ventana::link::{listen, Link, News};

#[derive(Clone, Default)]
struct Said(Arc<Mutex<Vec<u8>>>);

impl Write for Said {
    fn write(&mut self, b: &[u8]) -> std::io::Result<usize> {
        self.0.lock().unwrap().extend_from_slice(b);
        Ok(b.len())
    }
    fn flush(&mut self) -> std::io::Result<()> {
        Ok(())
    }
}

struct Studio {
    h: Harness<'static, App>,
    said: Said,
    to: Sender<News>,
    state: Value,
}

impl Studio {
    fn open(wide: f32, tall: f32, change: impl FnOnce(&mut Value)) -> Self {
        let mut state: Value = serde_json::from_str(include_str!("estado.json")).unwrap();
        change(&mut state);
        let said = Said::default();
        let (to, from) = channel();
        let app = App::new(Link::new(Box::new(said.clone())), from);
        let mut dressed = false;
        let h = Harness::builder().with_size(vec2(wide, tall)).with_step_dt(0.1).with_max_steps(4).build_ui_state(
            move |ui, app: &mut App| {
                if !dressed {
                    dressed = true;
                    dress(ui.ctx());
                    ui.ctx().request_repaint();
                    return;
                }
                app.turn(ui.ctx());
                app.screen(ui, false);
            },
            app,
        );
        let mut s = Studio { h, said, to, state };
        s.tell(&json!({ "sheets": "", "page": true }));
        let state = s.state.clone();
        s.tell(&json!({ "state": state, "levels": { "mic1": -9.5, "mic2": -30, "cam1": -22, "video": -70 } }));
        s.to.send(News::Sheet(pictures(8))).unwrap();
        s.turn(4);
        s
    }

    fn tell(&mut self, v: &Value) {
        let (to, from) = channel();
        listen(Cursor::new(format!("{v}\n")), &to, || ());
        for n in from.try_iter().filter(|n| !matches!(n, News::Lost)) {
            self.to.send(n).unwrap();
        }
    }

    fn turn(&mut self, n: usize) {
        for _ in 0..n {
            self.h.step();
        }
    }

    /// What was asked for since the last time.
    fn asked(&mut self) -> Vec<Value> {
        let b = std::mem::take(&mut *self.said.0.lock().unwrap());
        String::from_utf8(b).unwrap().lines().map(|l| serde_json::from_str(l).unwrap()).collect()
    }

    #[track_caller]
    fn deed(&mut self, what: &str) -> Value {
        let all = self.asked();
        let found = all.iter().find(|v| v["do"] == what).cloned();
        assert!(found.is_some(), "no «{what}» in {all:?}");
        found.unwrap()
    }

    /// The number of the last thing that was asked for.
    fn last(&self) -> u64 {
        self.h.state().link.last()
    }

    /// Everything that was asked for is done.
    fn done(&mut self) {
        for n in 1..=self.last() {
            self.tell(&json!({ "ask": n, "ok": null }));
        }
        self.turn(1);
    }

    /// The last button with that name: with a dialog open, it is the one of the dialog.
    fn button<'a>(&'a self, name: &'a str) -> Option<egui_kittest::Node<'a>> {
        self.h.query_all_by_role_and_label(Role::Button, name).last()
    }

    #[track_caller]
    fn click(&mut self, name: &str) {
        let found = self.button(name).map(|b| b.click());
        assert!(found.is_some(), "no «{name}»");
        self.turn(6);
    }

    fn picture(&mut self, name: &str) {
        let Ok(dir) = std::env::var("FOTOS") else { return };
        self.turn(4);
        self.h.render().unwrap().save(format!("{dir}/{name}.png")).unwrap();
    }
}

fn pictures(n: usize) -> ColorImage {
    let (w, h) = (1280, 180 * n.div_ceil(4));
    let dot = |i: usize| {
        let (x, y) = (i % w, i / w);
        let cell = (y / 180 * 4 + x / 320) as u8;
        Color32::from_rgb((x % 320 / 3) as u8, cell * 28, 150 - (y % 180 / 2) as u8)
    };
    ColorImage::new([w, h], (0..w * h).map(dot).collect())
}

#[test]
fn shows_the_live_view() {
    let mut s = Studio::open(1600.0, 1000.0, |_| ());
    s.picture("vivo");
    let all = s.asked();
    let m = all.iter().rfind(|v| v["do"] == "monitors").unwrap();
    assert!(m["monitors"]["preview"]["W"].as_i64().unwrap() > 400 && m["monitors"]["program"]["X"].as_i64().unwrap() > 800, "{m}");
    assert!(all.iter().any(|v| v["look"] == true));
    assert!(all.iter().any(|v| v["get"] == "stats"));
}

#[test]
fn fits_in_a_small_window() {
    let mut s = Studio::open(960.0, 640.0, |v| v["air"] = Value::Null);
    s.picture("vivo-chico");
}

#[test]
fn starts_with_the_first_steps() {
    let mut s = Studio::open(1280.0, 800.0, |v| {
        v["takes"] = json!([v["takes"][0]]);
        for k in ["mics", "graphics", "buttons"] {
            v[k] = json!([]);
        }
        for k in ["air", "recording", "nodo", "mixer"] {
            v[k] = Value::Null;
        }
        v["preview"] = json!("wait");
        v["program"] = json!("wait");
        v["replay"]["on"] = json!(false);
        v["output"]["address"] = json!("");
    });
    s.picture("primeros-pasos");
    s.click("Elegir: elige el sonido");
    assert!(s.asked().iter().any(|v| v["get"] == "devices"));
    s.picture("sonido-buscando");
}

#[test]
fn passes_takes_to_the_air() {
    let mut s = Studio::open(1600.0, 1200.0, |_| ());
    s.click("Presentación");
    assert_eq!(s.deed("prepare")["id"], "video");
    s.turn(6);
    s.click("Presentación");
    s.asked();
    s.button("Entrevista").unwrap().click();
    s.button("Entrevista").unwrap().click();
    s.turn(5);
    assert_eq!(s.deed("go")["id"], "mix");
    s.click("Cámara principal, al aire");
    assert!(!s.asked().iter().any(|v| v["do"] == "prepare"), "what is on air is not prepared");
    s.done();
    s.click("Fundir");
    assert!(s.deed("go")["cut"].is_null());
    s.click("Cortar");
    assert_eq!(s.deed("go")["cut"], true);
    s.done();
    for (k, what, id) in [(Key::Num2, "prepare", "cam1"), (Key::F, "go", ""), (Key::R, "again", "cam1"), (Key::G, "press", "b1")] {
        s.h.key_press(k);
        s.turn(2);
        assert_eq!(s.deed(what)["id"].as_str().unwrap_or_default(), id);
    }
}

#[test]
fn keeps_what_it_does_not_know() {
    let mut s = Studio::open(1600.0, 1000.0, |_| ());
    s.click("Ajustar Cámara principal");
    s.picture("escena");
    s.h.key_press(Key::Num3);
    s.turn(2);
    assert!(!s.asked().iter().any(|v| v["do"] == "prepare"), "the keys wait while a dialog is open");
    s.click("Guardar");
    let t = s.deed("changeTake")["take"].clone();
    assert_eq!(t, s.state["takes"][1]);
}

#[test]
fn mixes_the_sound() {
    let mut s = Studio::open(1600.0, 1400.0, |_| ());
    s.click("Silenciar Micrófono de la conductora");
    let mut want = s.state["mics"][0].clone();
    want["muted"] = json!(true);
    assert_eq!(s.deed("changeMic")["mic"], want);
    s.click("Escuchar Presentación");
    assert_eq!(s.deed("listen"), json!({ "do": "listen", "id": "video", "on": true, "ask": s.last() }));
    s.click("Quitar Presentación");
    s.picture("quitar-sonido");
    s.click("Quitar");
    assert_eq!(s.deed("changeTake")["take"]["sound"], false);
    s.click("Elegir sonido");
    let n = s.asked().iter().find(|v| v["get"] == "devices").unwrap()["ask"].clone();
    s.tell(&json!({ "ask": n, "ok": { "mics": [{ "id": "c", "name": "Consola USB" }], "speakers": [{ "id": "spk", "name": "Audífonos" }], "playing": "spk" } }));
    s.turn(6);
    s.picture("equipos");
    s.click("Agregar Consola USB");
    assert_eq!(s.deed("addMic")["mic"]["device"], "c");
}

#[test]
fn arranges_the_panels() {
    let mut s = Studio::open(1600.0, 1400.0, |v| v["nodo"] = Value::Null);
    s.click("Acomodar");
    s.click("Mover Botones");
    s.picture("acomodar");
    s.click("Separar");
    let space = s.deed("setSpace")["space"].clone();
    assert_eq!(space["columns"][0]["stacks"], json!([["scenes", "replay"], ["buttons"], ["score", "words"]]));
    // It is seen at once, and let go if the studio does not take it.
    s.click("Dejar como venía");
    let v = s.deed("setSpace");
    assert_eq!(v["space"]["columns"], json!([]));
    s.tell(&json!({ "ask": v["ask"], "error": "invalid" }));
    s.turn(3);
    s.h.get_by_label("Mover Sonido");
}

#[test]
fn keeps_the_score() {
    let mut s = Studio::open(1600.0, 1700.0, |v| v["nodo"] = Value::Null);
    s.click("Marcador");
    s.picture("paneles");
    s.click("Sumar 2 a Leones");
    let v = s.deed("play");
    assert_eq!((v["id"].as_str(), v["kind"].as_str(), v["n"].as_i64()), (Some("game"), Some("home"), Some(2)));
    s.click("Poner el tiempo a mano");
    s.picture("poner-tiempo");
    s.click("Poner");
    assert_eq!(s.deed("play")["sec"], 415);
    s.click("Partido nuevo");
    s.click("Poner en cero");
    assert_eq!(s.deed("play")["sec"], 600);
}

#[test]
fn makes_buttons_and_replays() {
    let mut s = Studio::open(1600.0, 1500.0, |v| v["nodo"] = Value::Null);
    s.click("Repetición");
    s.picture("repeticion");
    s.click("Ajustar la repetición");
    s.picture("repeticion-ajustes");
    s.click("Apagar");
    assert_eq!(s.deed("setReplay")["replay"]["on"], false);
    s.click("Cerrar");
    s.click("Botones");
    s.picture("botones");
    s.click("Cambiar los botones");
    s.picture("botones-lista");
    s.click("Nuevo botón");
    s.click("Pasar una escena al aire");
    s.picture("boton-nuevo");
    s.click("Teléfono");
    s.click("Agregar al botón");
    s.click("Guardar");
    let v = s.deed("setButtons");
    assert_eq!(v["buttons"].as_array().unwrap().len(), 4);
    assert_eq!(v["buttons"][0], s.state["buttons"][0]);
    assert_eq!((v["buttons"][3]["name"].as_str(), v["buttons"][3]["steps"][0]["id"].as_str()), (Some("Funde a Teléfono"), Some("tel")));
}

#[test]
fn does_not_close_on_air_without_a_yes() {
    let mut s = Studio::open(1280.0, 800.0, |_| ());
    assert!(!s.h.state_mut().close());
    s.turn(3);
    s.picture("cerrar");
    s.click("Cerrar Nodo Estudio");
    assert_eq!(s.deed("closing")["on"], true);
    s.tell(&json!({ "quit": true }));
    s.turn(1);
    assert!(s.h.state().leave);
    assert!(s.h.state_mut().close());
}

#[test]
fn says_why_not() {
    let mut s = Studio::open(1280.0, 800.0, |v| v["notice"] = json!("back"));
    s.picture("aviso");
    s.click("Entendido");
    let v = s.deed("dismiss");
    s.tell(&json!({ "ask": v["ask"], "error": "on air" }));
    s.turn(2);
    s.picture("error");
    assert!(s.h.state().toasts.last().is_some());
}
