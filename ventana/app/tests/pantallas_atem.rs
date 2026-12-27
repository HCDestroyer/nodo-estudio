//! The screens of the cameras and the ATEM: its sound, its pictures and its graphics.
mod comun;

use comun::Studio;
use egui::Role;
use egui_kittest::kittest::Queryable;
use serde_json::json;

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

/// A camera comes in with its sound, without it, or only its sound.
#[test]
fn adds_a_camera_with_its_sound() {
    let mut s = Studio::open(1300.0, 1000.0, |_| ());
    let found = json!({ "cameras": [{ "id": "atem", "name": "Blackmagic Design", "sound": "snd", "mic": "wasapi" }, { "id": "old", "name": "Cámara sin micrófono" }], "sounds": [{ "id": "snd", "name": "Micrófono (Blackmagic Design)" }] });
    let look = |s: &mut Studio| {
        s.click("Agregar escena");
        let asked = s.asked();
        if let Some(q) = asked.iter().find(|v| v["get"] == "devices") {
            s.tell(&json!({ "ask": q["ask"], "ok": found }));
            s.turn(6);
        }
    };
    look(&mut s);
    s.picture("agregar-camara");
    s.click("Agregar Blackmagic Design");
    let t = s.deed("addTake")["take"].clone();
    assert_eq!((&t["device"], &t["sound"], &t["audio"]), (&json!("atem"), &json!(true), &json!("snd")));
    s.done();
    look(&mut s);
    s.click("Agregar Cámara sin micrófono");
    let t = s.deed("addTake")["take"].clone();
    assert_eq!((&t["sound"], t.get("audio")), (&json!(false), None), "it has none");
    s.done();
    look(&mut s);
    s.h.get_by_role_and_label(Role::Switch, "Que su sonido se oiga siempre").click();
    s.turn(4);
    s.click("Agregar Blackmagic Design");
    let t = s.deed("addTake")["take"].clone();
    assert_eq!((&t["sound"], t.get("audio")), (&json!(false), None), "it is a sound apart");
    s.done();
    assert_eq!(s.deed("addMic")["mic"], json!({ "device": "wasapi", "name": "Blackmagic Design" }));
    s.done();
    look(&mut s);
    s.click("Solo imagen");
    s.click("Agregar Blackmagic Design");
    assert_eq!(s.deed("addTake")["take"]["sound"], false);
    s.done();
    look(&mut s);
    s.click("Solo sonido");
    s.picture("agregar-solo-sonido");
    s.click("Agregar Blackmagic Design");
    let all = s.asked();
    assert!(all.iter().any(|v| v["do"] == "addMic" && v["mic"]["device"] == "wasapi") && !all.iter().any(|v| v["do"] == "addTake"), "{all:?}");
}

/// The sound of a camera that was already there.
#[test]
fn chooses_the_sound_of_a_camera() {
    let mut s = Studio::open(1300.0, 1000.0, |v| v["takes"][1]["sound"] = json!(true));
    s.click("Ajustar Cámara principal");
    s.click("Sonido");
    let q = s.asked().iter().find(|v| v["get"] == "devices").expect("nobody looked for the sounds")["ask"].clone();
    s.tell(&json!({ "ask": q, "ok": { "cameras": [{ "id": "x", "name": "Cam", "sound": "a" }], "sounds": [{ "id": "a", "name": "Micrófono (Cam)" }, { "id": "b", "name": "Entrada de línea" }] } }));
    s.turn(6);
    s.picture("escena-sonido");
    s.click("Entrada de línea");
    s.click("Guardar");
    assert_eq!(s.deed("changeTake")["take"]["audio"], "b");
}

/// Each input of the ATEM: closed, open or with its camera.
#[test]
fn opens_the_sounds_of_the_mixer() {
    let mut s = Studio::open(1600.0, 3000.0, |_| ());
    s.click("Sonido");
    s.picture("atem-sonido");
    let ways = |s: &Studio, name: &str| s.h.query_all_by_role_and_label(Role::Button, name).count();
    assert_eq!((ways(&s, "Encendido"), ways(&s, "Sigue a su cámara")), (5, 3), "a microphone has no camera to follow");
    s.click("Sigue a su cámara"); // of the last camera
    let d = s.deed("mixSound");
    assert_eq!((&d["input"], &d["how"]), (&json!(3), &json!("follow")));
    let mut quiet = s.state.clone();
    for x in quiet["mixer"]["sounds"].as_array_mut().unwrap() {
        x["how"] = json!("off");
    }
    s.tell(&json!({ "state": quiet }));
    s.turn(4);
    assert!(s.h.query_by_label_contains("no manda ningún sonido").is_some());
    s.picture("atem-mudo");
}

/// The pictures of the ATEM: one is chosen, goes over the cameras, and others are sent.
#[test]
fn sends_pictures_to_the_mixer() {
    let mut s = Studio::open(1600.0, 3000.0, |_| ());
    s.click("Imágenes");
    s.picture("atem-imagenes");
    s.click("Elegir Volvemos pronto");
    let d = s.deed("mixStill");
    assert_eq!((&d["text"], &d["input"]), (&json!("choose"), &json!(1)));
    s.done();
    s.h.get_by_role_and_label(Role::Switch, "Sobreponer a las cámaras").click();
    s.turn(4);
    assert_eq!(s.deed("mixStill")["on"], true);
    s.done();
    s.click("Quitar Imagen 5");
    s.click("Quitar");
    assert_eq!(s.deed("mixStill")["input"], 4);
    s.done();
    s.click("Agregar imagen");
    let q = s.deed("pick")["ask"].clone();
    s.tell(&json!({ "ask": q, "ok": { "paths": ["C:\\fotos\\Logo nuevo.png"] } }));
    s.turn(4);
    s.click("Arriba a la derecha");
    s.picture("atem-imagen-nueva");
    s.click("Enviar al ATEM");
    let d = s.deed("mixStill");
    assert_eq!((&d["name"], &d["kind"], &d["n"], &d["files"].as_array().unwrap().len()), (&json!("Logo nuevo"), &json!("topright"), &json!(25), &1));
    s.done();
    let mut going = s.state.clone();
    going["mixer"]["stills"]["sending"] = json!(40);
    s.tell(&json!({ "state": going }));
    s.turn(4);
    assert!(s.h.query_by_label_contains("40 %").is_some());
}
