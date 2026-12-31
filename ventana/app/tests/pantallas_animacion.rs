//! An animation without background: how it gets over the picture, and what is seen while it is being made.
mod comun;

use comun::Studio;
use egui_kittest::kittest::Queryable;
use serde_json::{json, Value};

fn answer(s: &mut Studio, asked: &Value, ok: &Value) {
    s.tell(&json!({ "ask": asked["ask"], "ok": ok }));
    s.turn(2);
}

#[test]
fn an_animation_goes_over_the_picture() {
    let mut s = Studio::open(1500.0, 1700.0, |_| ());
    s.click("Agregar una imagen encima");
    let pick = s.deed("pick");
    assert_eq!(pick["kind"], "over");
    answer(&mut s, &pick, &json!({ "paths": ["C:/x/logo.mov"] }));
    let media = s.deed("media");
    assert_eq!(media["files"], json!(["C:/x/logo.mov"]));
    answer(&mut s, &media, &json!([{ "file": "abc.webm", "name": "logo", "video": true, "seconds": 8 }]));
    let g = s.deed("addGraphic")["graphic"].clone();
    assert_eq!((&g["kind"], &g["name"], &g["size"], &g["x"], &g["y"]), (&json!("logo"), &json!("logo"), &json!(100), &json!(50.0), &json!(50.0)), "it has its place already: {g}");
}

/// Who put it as a scene sees it over black: from there it is one touch away.
#[test]
fn a_scene_goes_over_the_picture() {
    let mut s = Studio::open(1500.0, 1700.0, |v| {
        for t in v["takes"].as_array_mut().unwrap() {
            if t["id"] == "video" {
                t["file"] = json!("C:/x/animacion.mov");
            }
        }
    });
    s.click("Ajustar Presentación");
    s.click("Contenido");
    s.picture("animacion-escena");
    s.click("Poner encima de la imagen");
    let media = s.deed("media");
    assert_eq!(media["files"], json!(["C:/x/animacion.mov"]));
    answer(&mut s, &media, &json!([{ "file": "abc.webm", "name": "animacion", "video": true, "seconds": 8 }]));
    assert_eq!(s.deed("addGraphic")["graphic"]["size"], 100);
}

#[test]
fn says_how_far_it_is_and_can_be_left() {
    for wide in [960.0, 1500.0] {
        let mut s = Studio::open(wide, 800.0, |v| v["making"] = json!({ "name": "Una animación con un nombre bastante largo para una sola línea de la ventana", "percent": 42 }));
        assert!(s.h.query_by_label_contains("42\u{a0}%").is_some());
        s.picture(&format!("animacion-preparando-{wide}"));
        s.click("Cancelar");
        let stop = s.deed("stopMedia");
        assert_eq!(stop["do"], "stopMedia");
    }
}

/// Whoever left it knows it already.
#[test]
fn nothing_is_said_of_what_was_left() {
    let mut s = Studio::open(1500.0, 1700.0, |_| ());
    for (code, said) in [("stopped", false), ("too long", true)] {
        s.click("Agregar una imagen encima");
        let pick = s.deed("pick");
        answer(&mut s, &pick, &json!({ "paths": ["C:/x/logo.mov"] }));
        let media = s.deed("media");
        s.tell(&json!({ "ask": media["ask"], "error": code }));
        s.turn(3);
        assert_eq!(s.h.query_by_label_contains("10 minutos").is_some(), said, "{code}");
        assert!(s.h.query_by_label_contains("No se pudo").is_none(), "{code}");
    }
}
