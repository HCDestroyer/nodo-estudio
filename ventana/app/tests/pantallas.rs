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
use ventana::link::{listen, Drawn, Link, News};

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

/// The studio answers the last thing that was asked for like that.
impl Studio {
    #[track_caller]
    fn answer(&mut self, what: &str, ok: Value) {
        let v = self.deed(what);
        self.tell(&json!({ "ask": v["ask"], "ok": ok }));
        self.turn(4);
    }

    /// Everything the engine is asked to draw is drawn.
    fn draw(&mut self) {
        for _ in 0..4 {
            let Some(d) = self.asked().into_iter().rev().find(|v| v["do"] == "draft" && v["draft"]["n"].is_u64()) else { return };
            let n = d["draft"]["n"].as_u64().unwrap();
            let place = Some(egui::Rect::from_min_max(egui::pos2(0.3, 0.42), egui::pos2(0.7, 0.58)));
            let dot = |i: usize| {
                let (x, y) = (i % 1280, i / 1280);
                let inside =
                    if d["draft"]["way"] == "one" { (384..896).contains(&x) && (303..417).contains(&y) } else { x % 320 > 40 && x % 320 < 280 && y % 180 > 60 && y % 180 < 120 };
                if inside {
                    Color32::from_rgb(230, 80, 40)
                } else {
                    Color32::TRANSPARENT
                }
            };
            let picture = ColorImage::new([1280, 720], (0..1280 * 720).map(dot).collect());
            self.to.send(News::Drawn(Drawn { n, place, picture })).unwrap();
            self.turn(3);
        }
    }
}

#[test]
fn makes_a_graphic() {
    let mut s = Studio::open(1500.0, 1100.0, |_| ());
    s.click("Gráficos");
    s.draw();
    s.picture("graficos");
    s.click("Agregar gráfico");
    s.draw();
    s.picture("graficos-elegir");
    s.click("Barra");
    s.draw();
    s.picture("grafico");
    s.click("Arriba a la derecha");
    s.click("Guardar");
    assert!(!s.asked().iter().any(|v| v["do"] == "addGraphic"), "without a name there is nothing to show");
    let name = s.h.get_by_role_and_label(Role::TextInput, "Nombre");
    name.focus();
    name.type_text("Ana");
    s.turn(3);
    s.click("Guardar");
    let g = s.deed("addGraphic")["graphic"].clone();
    assert_eq!((g["kind"].as_str(), g["x"].as_f64(), g["y"].as_f64()), (Some("lower"), Some(96.0), Some(6.0)), "{g}");
}

#[test]
fn changes_a_graphic_without_losing_anything() {
    let mut s = Studio::open(1500.0, 1700.0, |_| ());
    s.click("Gráficos");
    let all = s.state["graphics"].as_array().unwrap().clone();
    for g in all {
        s.click(&format!("Editar {}", g["name"].as_str().unwrap()));
        s.draw();
        s.picture(&format!("grafico-{}", g["kind"].as_str().unwrap()));
        for tab in ["Tiempo", "Publicidad", "Estilo", "En pantalla"] {
            if s.button(tab).is_some() {
                s.click(tab);
                s.picture(&format!("grafico-{}-{}", g["kind"].as_str().unwrap(), &tab[..2]));
            }
        }
        s.click("Guardar");
        let v = s.deed("changeGraphic");
        for (k, x) in g.as_object().unwrap() {
            let same = v["graphic"][k] == *x || x.is_number() && v["graphic"][k].as_f64().unwrap_or(0.0) == x.as_f64().unwrap();
            assert!(same, "{k} of {}: {} and not {x}", g["name"], v["graphic"][k]);
        }
        s.tell(&json!({ "ask": v["ask"], "ok": null }));
        s.turn(3);
    }
}

#[test]
fn puts_a_design_together() {
    let mut s = Studio::open(1600.0, 1300.0, |_| ());
    s.click("Gráficos");
    s.click("Agregar gráfico");
    s.click("En blanco");
    s.click("Agregar: Texto");
    s.click("Agregar: Fondo");
    s.click("Agregar: Tu programa");
    s.draw();
    s.picture("diseno");
    s.click("Quitar la capa");
    s.click("Deshacer");
    s.click("Enviar atrás");
    s.click("Guardar");
    let g = s.deed("addGraphic")["graphic"].clone();
    let kinds: Vec<&str> = g["layers"].as_array().unwrap().iter().map(|l| l["kind"].as_str().unwrap()).collect();
    assert_eq!(kinds, ["text", "text", "program", "box"]);
}

#[test]
fn drags_a_layer() {
    let mut s = Studio::open(1600.0, 1300.0, |_| ());
    s.click("Gráficos");
    s.click("Agregar gráfico");
    s.click("En blanco");
    s.click("Agregar: Fondo");
    let r = s.h.get_by_label("El diseño: las flechas mueven la capa elegida, con Mayúsculas cambian su tamaño").rect();
    let at = |x: f32, y: f32| r.min + vec2(x, y) * r.size();
    // The box is born from 35 to 65; it is taken near a side, away from the handles.
    s.h.drag_at(at(0.4, 0.45));
    s.turn(2);
    s.h.hover_at(at(0.3, 0.45));
    s.turn(2);
    s.h.drop_at(at(0.2, 0.45));
    s.turn(3);
    s.h.key_press(Key::ArrowDown);
    s.turn(2);
    s.click("Guardar");
    let l = s.deed("addGraphic")["graphic"]["layers"][1].clone();
    assert!((l["x"].as_f64().unwrap() - 15.0).abs() < 1.0 && l["y"].as_f64().unwrap() > 35.0, "{l}");
}

#[test]
fn works_by_itself() {
    let mut s = Studio::open(1500.0, 2600.0, |_| ());
    s.click("Automático");
    s.click("Canal");
    s.click("Nueva lista");
    s.click("Agregar videos e imágenes");
    s.answer("pick", json!({ "paths": ["C:\\videos\\Promo.mp4", "C:/fotos/Menú del día.png"] }));
    s.turn(4);
    s.picture("automatico-canal");
    let v = s.deed("setAuto"); // the studio takes it and says so
    let mut now = s.state.clone();
    now["auto"] = v["auto"].clone();
    s.tell(&json!({ "state": now }));
    s.click("Horarios");
    s.click("Agregar horario");
    s.turn(8);
    s.picture("automatico-horarios");
    let all = s.asked();
    let v = all.iter().rfind(|v| v["do"] == "setAuto").unwrap();
    let c = &v["auto"]["channel"];
    assert_eq!((c["lists"][0]["items"][0]["name"].as_str(), c["lists"][0]["items"][1]["seconds"].as_i64()), (Some("Promo"), Some(8)));
    assert_eq!((c["blocks"][0]["at"].as_str(), &c["list"]), (Some("08:00"), &c["lists"][0]["id"]));
    assert_eq!(v["auto"]["cameras"]["steps"], s.state["auto"]["cameras"]["steps"]);
    let mut now = s.state.clone();
    now["auto"] = v["auto"].clone();
    s.tell(&json!({ "state": now }));
    s.click("Canal");
    s.click("Borrar lista");
    s.click("Borrar");
    s.click("En vivo");
    let v = s.deed("setAuto");
    assert_eq!((&v["auto"]["channel"]["lists"], &v["auto"]["channel"]["blocks"]), (&json!([]), &json!([])));
}

#[test]
fn uses_the_page_of_a_scene() {
    let mut s = Studio::open(1500.0, 1000.0, |v| v["takes"][1]["kind"] = json!("web"));
    let name = s.state["takes"][1]["name"].as_str().unwrap().to_owned();
    s.click(&format!("Ajustar {name}"));
    s.click("Contenido");
    s.picture("pagina-antes");
    s.click("Usar la página");
    s.picture("pagina-despues");
    let id = s.deed("usePage")["id"].clone();
    assert_eq!(id, s.state["takes"][1]["id"]);
    s.to.send(News::Drawn(Drawn { n: 0, place: None, picture: ColorImage::filled([1280, 720], Color32::WHITE) })).unwrap();
    s.done();
    s.picture("pagina");
    let label = format!("Página de {name}. Escape para salir.");
    let r = s.h.get_by_label(&label).rect();
    s.h.drag_at(r.center());
    s.h.drop_at(r.center());
    s.h.event(egui::Event::Text("ñ".into()));
    s.h.key_press(Key::Enter);
    s.turn(2);
    s.done();
    s.turn(2);
    let all: Vec<Value> = s.asked().iter().filter(|v| v["do"] == "touchPage").flat_map(|v| v["touches"].as_array().unwrap().clone()).collect();
    let kinds: Vec<&str> = all.iter().map(|t| t["kind"].as_str().unwrap()).collect();
    assert!(kinds.windows(2).any(|k| k == ["down", "up"]), "{kinds:?}");
    assert!(all.iter().any(|t| t["text"] == "ñ") && all.iter().any(|t| t["code"] == 13 && t["text"] == "\r"), "{all:?}");
    s.click("Listo");
    assert!(s.asked().iter().any(|v| v["do"] == "usePage" && v["id"].is_null()));
}

#[test]
fn opens_the_other_screens() {
    for (wide, tall, end) in [(1500.0, 2200.0, ""), (900.0, 1500.0, "-chico")] {
        let mut s = Studio::open(wide, tall, |_| ());
        for (button, name) in [("Agregar escena", "agregar"), ("Destino y ajustes", "ajustes"), ("Automático", "auto"), ("Gráficos", "graficos-lista")] {
            assert!(s.button(button).is_some(), "no «{button}»");
            s.click(button);
            s.picture(&format!("{name}{end}"));
            for tab in ["Conexiones", "Imagen", "Grabación", "General", "Canal", "Horarios", "Publicidad"] {
                if s.button(tab).is_some() {
                    s.click(tab);
                    s.picture(&format!("{name}-{}{end}", &tab[..3]));
                }
            }
        }
        s.click("En vivo");
        s.click("Panel Noticiero de la noche: abrir otro o crear uno");
        s.picture(&format!("paneles-dialogo{end}"));
        s.click("Crear otro");
        s.picture(&format!("paneles-crear{end}"));
    }
}

const STAGE: &str = "La escena: las flechas mueven la entrada elegida, con Mayúsculas cambian su tamaño";

/// The inputs of a scene are taken, made bigger and cut over its picture.
#[test]
fn moves_and_cuts_the_inputs() {
    let mut s = Studio::open(1500.0, 1500.0, |_| ());
    let mix = s.state["takes"].as_array().unwrap().iter().find(|t| t["kind"] == "mix").unwrap().clone();
    s.click(&format!("Ajustar {}", mix["name"].as_str().unwrap()));
    s.click("En pantalla");
    s.picture("escena-pantalla");
    s.click("Mover y recortar");
    s.done();
    let try_it = s.asked().into_iter().rev().find(|v| v["do"] == "tryPlaces").unwrap();
    assert_eq!((&try_it["id"], &try_it["ids"]), (&mix["id"], &mix["parts"]));
    s.picture("lienzo");
    let r = s.h.get_by_label(STAGE).rect();
    let at = |x: f32, y: f32| r.min + vec2(x, y) * r.size();
    let hand = |s: &mut Studio, from: (f32, f32), to: (f32, f32)| {
        s.h.drag_at(at(from.0, from.1));
        s.turn(2);
        s.h.hover_at(at((from.0 + to.0) / 2.0, (from.1 + to.1) / 2.0));
        s.turn(2);
        s.h.drop_at(at(to.0, to.1));
        s.turn(3);
    };
    s.click("Repartir");
    s.click("Cuatro"); // it has two inputs: that one is not for it
    s.click("Una en la esquina");
    // The small one goes from 70, 67.78 to 97, 94.78.
    hand(&mut s, (0.8, 0.8), (0.4, 0.4));
    hand(&mut s, (0.57, 0.5478), (0.77, 0.7478));
    hand(&mut s, (0.3, 0.5), (0.4, 0.5));
    s.picture("lienzo-recorte");
    s.click("Guardar");
    let v = s.deed("setPlaces");
    let two = &v["places"][1];
    let n = |k: &str| two[k].as_f64().unwrap();
    assert!((n("x") - 40.0).abs() < 1.6 && (n("y") - 27.8).abs() < 1.6 && (n("size") - 47.0).abs() < 1.6, "{two}");
    assert!((two["crop"][0].as_f64().unwrap() - 21.0).abs() < 4.0 && two["crop"][2] == 0.0, "{two}");
    assert_eq!(v["places"][0]["size"], 100.0);
    s.done();
    s.turn(3);
    assert!(s.asked().iter().any(|v| v["do"] == "tryPlaces" && v["id"].is_null()), "the engine is told that nobody looks");
    s.h.get_by_label("Fundir");
}

#[test]
fn makes_a_scene_by_hand() {
    let mut s = Studio::open(1500.0, 1200.0, |_| ());
    s.click("Mover y recortar"); // of the preview
    s.picture("lienzo-una");
    s.click("Combinar con otra escena");
    let first = s.state["preview"].clone();
    s.click("Agregar Cámara principal");
    s.click("Duplicar");
    s.click("Ocultar Cámara principal");
    s.click("Deshacer");
    s.click("Mitad derecha");
    s.picture("lienzo-nueva");
    s.click("Agregar escena");
    let t = s.deed("addTake")["take"].clone();
    assert_eq!((t["kind"].as_str(), &t["parts"]), (Some("mix"), &json!([first, "cam1", "cam1"])));
    assert_eq!(t["places"][2]["crop"], json!([25.0, 0.0, 25.0, 0.0]));
    assert!(t["places"][1].get("hidden").is_none(), "{t}");
}

/// The shape of an input, its neon of one or several colours, and the styles that are kept.
#[test]
fn gives_shapes_and_neon_to_the_inputs() {
    let mut s = Studio::open(1500.0, 1700.0, |v| {
        v["styles"] = json!([{ "id": "st1", "name": "El de la casa", "look": { "shape": "hexagon", "edge": 1.0, "glow": 50.0, "colors": ["#ff2d95", "#22d3ee"] } }]);
    });
    s.click("Mover y recortar");
    s.click("Forma");
    s.click("Círculo");
    s.picture("lienzo-forma");
    s.click("Borde");
    s.click("Estilos");
    s.picture("lienzo-estilos");
    s.click("Neón verde");
    s.click("Borde");
    s.click("Otro color");
    s.click("#1f6feb");
    s.click("Giran los colores");
    s.click("A los lados");
    s.picture("lienzo-borde");
    s.done();
    let tried = s.asked().into_iter().rev().find(|v| v["do"] == "tryPlaces").unwrap();
    let look = &tried["places"][0]["look"];
    assert_eq!((&look["shape"], &look["colors"], &look["motion"], &look["sides"]), (&json!("circle"), &json!(["#b8ff3d", "#1f6feb"]), &json!("spin"), &json!("sides")), "{tried}");
    s.click("Estilos");
    s.click("El de la casa");
    s.click("Forma");
    s.click("Estrella");
    s.click("Estilos");
    s.click("Guardar cambios");
    let kept = s.deed("saveStyle")["style"].clone();
    assert_eq!((&kept["id"], &kept["name"], &kept["look"]["shape"]), (&json!("st1"), &json!("El de la casa"), &json!("star")));
    s.click("Borrar");
    s.picture("lienzo-borrar");
    s.click("Volver");
    s.click("Fondo");
    s.click("#7a5cff");
    s.picture("lienzo-fondo");
    s.click("Guardar");
    let v = s.deed("setPlaces");
    assert_eq!((&v["back"], &v["places"][0]["look"]["shape"]), (&json!("#7a5cff"), &json!("star")));
}

/// The graphics that come with each camera of the ATEM, and with a scene.
#[test]
fn gives_graphics_to_the_cameras() {
    let mut s = Studio::open(1500.0, 1300.0, |_| ());
    let id = s.state["mixer"]["take"].clone();
    let take = s.state["takes"].as_array().unwrap().iter().find(|t| t["id"] == id).unwrap().clone();
    let camera = s.state["mixer"]["inputs"].as_array().unwrap().iter().filter(|i| i["camera"] == true).nth(1).unwrap().clone();
    let graphic = s.state["graphics"][0].clone();
    let name = graphic["name"].as_str().unwrap();
    s.click(&format!("Ajustar {}", take["name"].as_str().unwrap()));
    s.click("ATEM");
    s.click(camera["name"].as_str().unwrap());
    s.click(&format!("Mientras está al aire: {name}"));
    s.picture("escena-atem");
    s.click("Gráficos");
    s.click(&format!("Mientras es la siguiente: {name}"));
    s.picture("escena-graficos");
    s.click("Guardar");
    let t = s.deed("changeTake")["take"].clone();
    assert_eq!(t["mixer"]["names"][camera["id"].to_string()]["live"], json!([graphic["id"]]));
    assert_eq!((&t["next"], t.get("live")), (&json!([graphic["id"]]), None));
}

/// The buttons of a dialog are where they will be: the hand does not miss them.
#[test]
fn a_dialog_does_not_move_once_it_is_seen() {
    let mut s = Studio::open(1500.0, 1000.0, |_| ());
    s.button("Ajustar Cámara principal").unwrap().click();
    s.turn(3);
    let place = |s: &Studio| s.button("Guardar").unwrap().rect();
    let first = place(&s);
    s.turn(8);
    assert_eq!(first, place(&s));
}
