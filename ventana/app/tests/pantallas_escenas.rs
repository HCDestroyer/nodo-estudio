//! The scenes moved with the hand, their groups, the monitors that stay, and the cameras that change by themselves.
mod comun;

use comun::Studio;
use egui::{vec2, Event, Modifiers, MouseWheelUnit, Pos2, Role, TouchPhase};
use egui_kittest::kittest::Queryable;
use serde_json::{json, Value};

fn at(s: &Studio, name: &str) -> egui::Rect {
    s.button(name).unwrap_or_else(|| panic!("no «{name}»")).rect()
}

fn drag(s: &mut Studio, from: Pos2, to: Pos2) {
    s.h.drag_at(from);
    s.turn(2);
    s.h.hover_at(from.lerp(to, 0.5));
    s.turn(2);
    s.h.hover_at(to);
    s.turn(3);
}

fn wheel(s: &mut Studio, over: Pos2, y: f32) {
    s.h.hover_at(over);
    s.turn(1);
    s.h.event(Event::MouseWheel { unit: MouseWheelUnit::Point, delta: vec2(0.0, y), phase: TouchPhase::Move, source: egui::MouseWheelSource::Wheel, modifiers: Modifiers::NONE });
    s.turn(12);
}

fn write(s: &mut Studio, field: &str, text: &str) {
    s.h.get_by_role_and_label(Role::TextInput, field).focus();
    s.turn(2);
    s.h.get_by_role_and_label(Role::TextInput, field).type_text(text);
    s.turn(2);
}

fn monitors(all: &[Value]) -> Option<Value> {
    all.iter().rfind(|v| v["do"] == "monitors").map(|v| v["monitors"].clone())
}

#[test]
fn only_the_panels_scroll() {
    for (wide, tall) in [(1600.0, 900.0), (960.0, 640.0), (1920.0, 1000.0)] {
        for top in [0, 75] {
            let mut s = Studio::open(wide, tall, |v| v["space"]["top"] = json!(top));
            let m = monitors(&s.asked()).unwrap();
            assert_eq!(m.as_object().unwrap().len(), 2, "{wide} {top}: {m}");
            let low = m["program"]["Y"].as_f64().unwrap() + m["program"]["H"].as_f64().unwrap();
            assert!(low < f64::from(tall) - 180.0, "{wide} {top}: the panels have no place under {low}");
            let before = at(&s, "Fundir");
            let panel = s.h.get_by_label("Alto de los monitores").rect().center_bottom() + vec2(0.0, 100.0);
            let scene = at(&s, "Agregar escena").top();
            wheel(&mut s, panel, -400.0);
            assert!(s.h.query_by_label("Agregar escena").is_none_or(|n| n.rect().top() < scene - 100.0), "{wide} {top}: the panels move");
            assert_eq!(at(&s, "Fundir"), before);
            assert_eq!(monitors(&s.asked()), None, "{wide} {top}: the picture goes on, in the same place");
            s.picture(&format!("desplazado-{wide}-{top}"));
        }
    }
}

/// Under a menu, the picture goes on around it.
#[test]
fn a_menu_leaves_a_hole() {
    let mut s = Studio::open(1500.0, 860.0, |_| ());
    let m = monitors(&s.asked()).unwrap();
    assert!(m["preview"].get("Holes").is_none());
    s.button("Cámara principal, al aire").unwrap().click_secondary();
    s.turn(4);
    s.picture("menu-escena");
    let seen = s.h.get_by_label("Elegir varias").rect();
    let m = monitors(&s.asked());
    let over = m.as_ref().and_then(|m| m["preview"]["Holes"][0].as_object()).map(|h| h["H"].as_i64().unwrap());
    let low = s.h.get_by_label("Alto de los monitores").rect().top();
    assert_eq!(over.is_some(), seen.top() - 300.0 < low - 40.0 && m.is_some(), "{m:?}");
    if let Some(m) = &m {
        assert!(m["preview"]["W"].as_i64().unwrap() > 200, "it is still there: {m}");
    }
}

#[test]
fn moves_the_scenes_with_the_hand() {
    let mut s = Studio::open(1600.0, 1300.0, |_| ());
    s.asked();
    // The page goes before the second one.
    let to = at(&s, "Ajustar Cámara 2, lado derecho del estudio grande").center() - vec2(150.0, 60.0);
    let from = at(&s, "Página").center();
    drag(&mut s, from, to);
    s.picture("arrastrar-escena");
    assert!(!s.asked().iter().any(|v| v["do"] == "order" || v["do"] == "prepare"), "nothing until it is let go");
    s.h.drop_at(to);
    s.turn(3);
    let all = s.asked();
    assert_eq!(all.iter().find(|v| v["do"] == "order").unwrap()["ids"], json!(["wait", "cam1", "web", "cam2", "tel", "video", "mix"]));
    assert!(!all.iter().any(|v| v["do"] == "prepare" || v["do"] == "go"), "it is not a click");
    // Escape leaves it as it was.
    drag(&mut s, from, to);
    s.h.key_press(egui::Key::Escape);
    s.turn(2);
    s.h.drop_at(to);
    s.turn(3);
    assert!(!s.asked().iter().any(|v| v["do"] == "order"));
    // To a group.
    let tab = at(&s, "Videos  0").center();
    drag(&mut s, from, tab);
    s.h.drop_at(tab);
    s.turn(3);
    let v = s.deed("gather");
    assert_eq!((&v["ids"], &v["text"]), (&json!(["web"]), &json!("Videos")));
    // And a click is still a click.
    s.click("Página");
    assert_eq!(s.deed("prepare")["id"], "web");
}

#[test]
fn moves_several_at_once() {
    let mut s = Studio::open(1600.0, 1300.0, |_| ());
    s.asked();
    for name in ["Presentación", "Teléfono"] {
        s.button(name).unwrap().click_modifiers(Modifiers::COMMAND);
        s.turn(3);
    }
    s.h.get_by_label("2 escenas elegidas");
    s.picture("elegidas");
    let (from, to) = (at(&s, "Presentación, elegida").center(), at(&s, "Cámara principal, al aire").center() - vec2(60.0, 0.0));
    drag(&mut s, from, to);
    s.picture("arrastrar-varias");
    s.h.drop_at(to);
    s.turn(3);
    assert_eq!(s.deed("order")["ids"], json!(["wait", "tel", "video", "cam1", "cam2", "web", "mix"]));
    s.click("Al final");
    assert_eq!(s.deed("order")["ids"], json!(["wait", "cam1", "cam2", "web", "mix", "tel", "video"]));
    s.click("Poner en un grupo");
    s.picture("poner-en-grupo");
    write(&mut s, "Grupo nuevo", "Entradas");
    s.turn(2);
    s.click("Crear grupo");
    let v = s.deed("gather");
    assert_eq!((&v["ids"], &v["text"]), (&json!(["video", "tel"]), &json!("Entradas")));
    assert!(s.h.query_by_label("2 escenas elegidas").is_none());
    assert!(!s.asked().iter().any(|v| v["do"] == "prepare"));
}

#[test]
fn changes_the_groups() {
    let mut s = Studio::open(1600.0, 1300.0, |_| ());
    // Dragged one over the other.
    let (from, to) = (at(&s, "Cámaras  3").center(), at(&s, "Videos  0").center());
    drag(&mut s, from, to);
    s.h.drop_at(to);
    s.turn(3);
    let names = |v: &Value| v["groups"].as_array().unwrap().iter().map(|g| g["name"].as_str().unwrap().to_owned()).collect::<Vec<_>>();
    assert_eq!(names(&s.deed("groups")), ["Videos", "Cámaras"]);
    s.click("Cambiar los grupos");
    s.click("Agregar grupo");
    s.picture("grupos");
    s.click("Guardar");
    assert!(!s.asked().iter().any(|v| v["do"] == "groups"), "one has no name");
    write(&mut s, "Nombre del grupo 3", "Invitados");
    s.turn(2);
    s.click("Quitar Videos");
    s.click("Guardar");
    let v = s.deed("groups");
    assert_eq!(names(&v), ["Cámaras", "Invitados"]);
    assert_eq!((&v["groups"][0]["was"], &v["groups"][0]["color"], &v["groups"][1]["was"]), (&json!("Cámaras"), &json!("#1f6feb"), &json!("")));
    // The numbers of the keyboard are those of what is seen.
    s.click("Cámaras  3");
    s.h.key_press(egui::Key::Num2);
    s.turn(2);
    assert_eq!(s.deed("prepare")["id"], "cam2");
}

#[test]
fn changes_cameras_in_three_ways() {
    let mut s = Studio::open(1500.0, 1900.0, |_| ());
    s.click("Automático");
    s.picture("automatico-escenas");
    s.click("ATEM");
    s.click("Agregar Cámara 1 del ATEM");
    s.click("Agregar Cámara 3 del ATEM");
    s.turn(6);
    s.picture("automatico-atem");
    let v = s.asked().iter().rfind(|v| v["do"] == "setAuto").unwrap().clone();
    assert_eq!(v["auto"]["mixer"]["steps"], json!([{ "input": 1, "seconds": 8 }, { "input": 3, "seconds": 8 }]));
    assert_eq!(v["auto"]["cameras"]["steps"], s.state["auto"]["cameras"]["steps"], "the others are as they were");
    let mut now = s.state.clone();
    now["auto"] = v["auto"].clone();
    s.tell(&json!({ "state": now }));
    s.turn(3);
    s.click("Empezar: Cambio de cámaras del ATEM");
    assert_eq!(s.deed("deskPilot")["kind"], "on");
    s.done();
    s.click("Combinado");
    s.click("Agregar Presentación");
    s.click("Agregar Cámara 2 del ATEM");
    s.turn(6);
    s.picture("automatico-combinado");
    let v = s.asked().iter().rfind(|v| v["do"] == "setAuto").unwrap().clone();
    assert_eq!(v["auto"]["both"]["steps"], json!([{ "take": "video", "seconds": 8 }, { "input": 2, "seconds": 8 }]));
    // By voice, a scene or a camera of the ATEM.
    s.click("Según quién habla");
    let of = |s: &Studio, name: &str, n: usize| s.h.query_all_by_label(name).nth(n).unwrap().rect().center();
    for (name, n) in [("ATEM: Cámara 1", 0), ("Entrevista", 1)] {
        let p = of(&s, name, n);
        s.h.hover_at(p);
        s.h.drag_at(p);
        s.turn(1);
        s.h.drop_at(p);
        s.turn(8);
    }
    s.picture("automatico-voces");
    let v = s.asked().iter().rfind(|v| v["do"] == "setAuto").unwrap().clone();
    let c = &v["auto"]["both"];
    assert_eq!((c["way"].as_str(), c["voices"][0]["input"].as_i64(), c["wide"].as_str(), c["leastSec"].as_i64()), (Some("voice"), Some(1), Some("mix"), Some(3)), "{c}");
}

/// Both at the same time, each with its own buttons.
#[test]
fn follows_what_goes_by_itself() {
    let mut s = Studio::open(1500.0, 1300.0, |v| {
        v["auto"]["mixer"] = json!({ "steps": [{ "input": 1, "seconds": 5 }, { "input": 2, "seconds": 5 }], "backSec": 30 });
        v["pilot"] = json!({ "mode": "cameras", "held": false, "take": "cam1", "nextTake": "cam2", "ends": 0 });
        v["deskPilot"] = json!({ "held": true, "input": 0, "next": 0, "ends": 0 });
    });
    s.picture("solo-los-dos");
    s.click("Seguir con el ATEM");
    assert_eq!(s.deed("deskPilot")["kind"], "go");
    s.done();
    s.click("Detener el ATEM");
    assert_eq!(s.deed("deskPilot")["kind"], "off");
    s.done();
    s.click("Siguiente");
    s.deed("pilotNext");
}
