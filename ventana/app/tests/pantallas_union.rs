//! Inputs that go one into the other, soft edges and a cloth that goes away.
mod comun;

use comun::Studio;
use egui::{pos2, vec2, Color32, ColorImage, Rect};
use egui_kittest::kittest::Queryable;
use serde_json::{json, Value};
use ventana::link::{Drawn, News};

fn open_mix(s: &mut Studio) -> Value {
    let mix = s.state["takes"].as_array().unwrap().iter().find(|t| t["kind"] == "mix").unwrap().clone();
    s.click(&format!("Ajustar {}", mix["name"].as_str().unwrap()));
    s.click("En pantalla");
    s.click("Mover y recortar");
    s.done();
    mix
}

fn stage(s: &Studio) -> Rect {
    s.h.get_by_label_contains("La escena: las flechas").rect()
}

fn cloth(s: &mut Studio) {
    s.h.get_by_role_and_label(egui::Role::Switch, "Quitar el fondo de color").click();
    s.turn(6);
}

fn last_try(s: &mut Studio) -> Value {
    s.turn(3);
    s.asked().into_iter().rev().find(|v| v["do"] == "tryPlaces").expect("the engine is asked to draw it")
}

#[test]
fn two_cameras_go_one_into_the_other() {
    let mut s = Studio::open(1500.0, 1500.0, |_| ());
    open_mix(&mut s);
    s.click("Repartir");
    s.click("Lado a lado");
    s.click("Unión");
    assert_eq!(last_try(&mut s)["blend"], 0.0);
    s.click("Degradado");
    assert_eq!(last_try(&mut s)["blend"], 12.0, "it is seen before it is kept");
    s.picture("union-degradado");
    s.click("Fusión");
    s.picture("union-fusion");
    s.click("Guardar");
    let v = s.deed("setPlaces");
    assert_eq!((&v["blend"], v["places"].as_array().unwrap().len()), (&json!(40.0), 2));
}

/// One in the corner of the other has no side to be joined by: it is said, instead of looking broken.
#[test]
fn says_when_none_touch() {
    let mut s = Studio::open(1500.0, 1500.0, |_| ());
    open_mix(&mut s);
    s.click("Repartir");
    s.click("Una en la esquina");
    s.click("Unión");
    s.click("Fusión");
    assert!(s.h.query_by_label_contains("ninguna se toca de lado").is_some());
    s.click("Corte");
    assert!(s.h.query_by_label_contains("ninguna se toca de lado").is_none());
}

/// What is kept with the scene comes back when it is opened again, and stays if other things are changed.
#[test]
fn keeps_what_the_scene_has() {
    let key = json!({ "color": "#1450c8", "near": 33.0, "smooth": 12.0, "spill": 8.0 });
    let kept = key.clone();
    let mut s = Studio::open(1500.0, 1500.0, move |v| {
        let mix = v["takes"].as_array_mut().unwrap().iter_mut().find(|t| t["kind"] == "mix").unwrap();
        mix["blend"] = json!(22.0);
        mix["places"] = json!([{ "x": 0, "y": 0, "size": 100, "crop": [25, 0, 25, 0], "fit": "cover", "focus": [0, 0], "key": kept },
            { "x": 50, "y": 0, "size": 100, "crop": [25, 0, 25, 0], "fit": "cover", "focus": [0, 0], "look": { "soft": 40 } }]);
    });
    open_mix(&mut s);
    s.click("Fondo");
    s.click("#ffffff");
    s.click("Guardar");
    let v = s.deed("setPlaces");
    assert_eq!((&v["blend"], &v["back"]), (&json!(22.0), &json!("#ffffff")));
    assert_eq!((&v["places"][0]["key"], &v["places"][1]["look"]["soft"]), (&key, &json!(40.0)));
}

/// The colour of the cloth is taken from the picture, where it is seen as it comes meanwhile.
#[test]
fn takes_the_colour_of_the_cloth() {
    for wide in [960.0, 1500.0] {
        let mut s = Studio::open(wide, 2200.0, |_| ());
        s.click("Mover y recortar"); // of the preview
        s.click("Pantalla verde");
        cloth(&mut s);
        assert_eq!(last_try(&mut s)["places"][0]["key"]["color"], "#00b140");
        s.picture(&format!("tela-{wide}"));
        s.click("Azul");
        assert_eq!(last_try(&mut s)["places"][0]["key"]["color"], "#0047bb");
        s.click("Tomar el color de la imagen");
        assert!(last_try(&mut s)["places"][0]["key"].is_null(), "the cloth is seen while its colour is taken");
        // Green at the left and red at the right.
        let m = ColorImage::new([1280, 720], (0..1280 * 720).map(|i| if i % 1280 < 640 { Color32::from_rgb(34, 180, 60) } else { Color32::from_rgb(200, 30, 30) }).collect());
        s.to.send(News::Drawn(Drawn { n: 0, picture: m, place: None })).unwrap();
        s.turn(3);
        let r = stage(&s);
        let q = pos2(r.left(), r.top()) + vec2(r.width() * 0.2, r.height() * 0.3);
        s.h.hover_at(q);
        s.turn(1);
        s.h.drag_at(q);
        s.turn(1);
        s.h.drop_at(q);
        s.turn(3);
        let k = last_try(&mut s)["places"][0]["key"].clone();
        assert_eq!((&k["color"], &k["near"]), (&json!("#22b43c"), &json!(30.0)));
        s.click("Guardar");
        let v = s.deed("setPlaces");
        assert_eq!((&v["places"][0]["key"]["color"], &v["places"][0]["x"]), (&json!("#22b43c"), &json!(0.0)), "the touch did not move it");
    }
}

#[test]
fn takes_the_cloth_back() {
    let mut s = Studio::open(1500.0, 1500.0, |_| ());
    s.click("Mover y recortar");
    s.click("Pantalla verde");
    cloth(&mut s);
    cloth(&mut s);
    assert!(last_try(&mut s)["places"][0]["key"].is_null());
    s.click("Forma");
    assert!(s.h.query_by_role_and_label(egui::Role::Slider, "Bordes difuminados").is_some());
}

/// Chosen when the scene is made, without going into the canvas.
#[test]
fn a_new_scene_has_its_joint() {
    let mut s = Studio::open(1500.0, 1500.0, |_| ());
    s.click("Agregar escena");
    s.click("Varias en una");
    s.click("Lado a lado");
    s.click("Cámara principal");
    s.click("Presentación");
    s.click("Fusión");
    s.picture("union-nueva");
    s.click("Agregar escena");
    let t = s.deed("addTake")["take"].clone();
    assert_eq!((&t["layout"], &t["blend"]), (&json!("side"), &json!(40.0)));
}
