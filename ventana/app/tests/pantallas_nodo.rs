//! The server of Nodo, managed from the studio: joining it, its destinations, its picture and its broadcasts.
mod comun;
use comun::Studio;
use egui::{Key, Role};
use egui_kittest::kittest::Queryable;
use serde_json::{json, Value};

fn target(id: &str, name: &str, platform: &str) -> Value {
    json!({ "id": id, "name": name, "platform": platform, "off": false, "words": false, "state": "", "own": false, "url": "", "hasKey": false })
}

/// Of a person who signed in, before going on air.
fn whole(v: &mut Value) {
    v["air"] = Value::Null;
    let n = &mut v["nodo"];
    let mut own = target("t3", "Mi servidor", "custom");
    own["own"] = json!(true);
    own["url"] = json!("rtmp://10.0.0.1/live");
    own["hasKey"] = json!(true);
    let mut account = target("t1", "Canal en YouTube", "youtube");
    account["words"] = json!(true);
    account["title"] = json!("Solo aquí");
    n["targets"] = json!([account, own]);
    let mut old = target("t9", "Página vieja", "facebook");
    old["own"] = json!(true);
    n["saved"] = json!([target("t8", "Twitch de la radio", "twitch"), old]);
    n["edit"] = json!(true);
    n["whole"] = json!(true);
    n["id"] = json!("b1");
    n["state"] = json!("off");
    n["quality"] = json!({ "mode": "auto", "height": 1080 });
    n["clip"] = json!("card");
    n["text"] = json!("Ya volvemos");
    n["broadcasts"] = json!([{ "id": "b1", "name": "Noticiero", "state": "off" }, { "id": "b2", "name": "Fútbol", "state": "live" }]);
    n["channels"] = json!([{ "id": "c1", "name": "Estudio 1" }, { "id": "c2", "name": "Estudio 2" }]);
}

fn open(change: impl FnOnce(&mut Value)) -> Studio {
    let mut s = Studio::open(1400.0, 1300.0, change);
    s.click("Destino y ajustes");
    s.asked();
    s
}

/// The last one, that is the one of the dialog.
fn write(s: &mut Studio, field: &str, text: &str) {
    s.h.query_all_by_label(field).last().unwrap_or_else(|| panic!("no «{field}»")).focus();
    s.turn(2);
    s.h.key_press_modifiers(egui::Modifiers::COMMAND, Key::A);
    s.turn(1);
    s.h.query_all_by_label(field).last().unwrap().type_text(text);
    // What is written can make the dialog grow, and its buttons move.
    s.turn(4);
}

fn pick(s: &mut Studio, list: &str, name: &str) {
    s.h.query_all_by_role_and_label(Role::ComboBox, list).last().unwrap_or_else(|| panic!("no «{list}»")).click();
    s.turn(4);
    s.h.query_all_by_label(name).last().unwrap_or_else(|| panic!("no «{name}» in «{list}»")).click();
    s.turn(4);
}

fn fail(s: &mut Studio, why: &str) {
    let n = s.last();
    s.tell(&json!({ "ask": n, "error": why }));
    s.turn(3);
}

#[test]
fn signs_in_with_the_user_of_the_panel() {
    let mut s = open(|v| {
        v["nodo"] = Value::Null;
        v["air"] = Value::Null;
        v["output"]["address"] = json!("");
    });
    s.click("Varios a la vez, con un servidor Nodo");
    s.click("Conectar");
    assert!(s.asked().iter().all(|v| v["do"] != "nodoSign"), "with nothing written there is nothing to do");
    write(&mut s, "Servidor", "tv.example");
    write(&mut s, "Usuario", "ana");
    write(&mut s, "Contraseña", "una clave");
    s.picture("nodo-entrar");
    s.click("Conectar");
    let d = s.deed("nodoSign");
    assert_eq!((d["text"].as_str(), d["more"].as_str(), d["key"].as_str(), d["name"].as_str()), (Some("tv.example"), Some("ana"), Some("una clave"), Some("")));
    fail(&mut s, "nodo user");
    assert!(s.h.query_by_label("El usuario o la contraseña no son esos.").is_some());
    s.click("Conectar");
    fail(&mut s, "nodo two");
    assert!(s.h.query_by_label("El usuario o la contraseña no son esos.").is_none());
    write(&mut s, "Código de tu teléfono", "123456");
    s.picture("nodo-codigo");
    s.asked();
    s.click("Conectar");
    assert_eq!(s.deed("nodoSign")["name"], "123456");
}

/// What confused somebody in the middle of a program: the address to send to, pasted where the link goes.
#[test]
fn an_address_to_send_to_is_not_a_link() {
    let mut s = open(|v| {
        v["nodo"] = Value::Null;
        v["air"] = Value::Null;
        v["output"]["address"] = json!("");
    });
    s.click("Varios a la vez, con un servidor Nodo");
    s.click("Con un enlace");
    write(&mut s, "Enlace del panel", "srtla://tv.example:5000?streamid=a&passphrase=0123456789");
    assert!(s.button("Conectar").is_none());
    s.picture("nodo-direccion");
    s.click("Enviar a esa dirección");
    s.click("Guardar");
    assert_eq!(s.deed("output")["output"]["address"], "srtla://tv.example:5000?streamid=a&passphrase=0123456789");
}

#[test]
fn an_older_server_shows_only_what_it_can_do() {
    let mut s = open(|v| v["air"] = Value::Null);
    for name in ["Sin señal", "Transmisiones"] {
        assert!(s.button(name).is_none(), "«{name}» is not of that server");
    }
    s.click("Agregar destino");
    write(&mut s, "Clave de transmisión", "abc");
    s.click("Guardar");
    let d = s.deed("nodoServer");
    assert_eq!((d["text"].as_str(), d["key"].as_str(), d["kind"].is_null()), (Some("YouTube"), Some("abc"), true), "{d}");
}

#[test]
fn adds_and_removes_destinations() {
    let mut s = open(whole);
    s.picture("nodo-destinos");
    s.click("Agregar destino");
    s.picture("nodo-guardados");
    s.click("Agregar Twitch de la radio");
    assert_eq!(s.deed("nodoSet")["nodo"], json!({ "add": ["t8"] }));
    s.done();
    s.turn(3);
    assert!(s.button("Con su clave").is_none(), "it is over");

    s.click("Agregar destino");
    s.click("Con su clave");
    s.click("Facebook");
    s.click("Guardar");
    assert!(s.asked().iter().all(|v| v["do"] != "nodoServer"), "without its key it goes nowhere");
    assert!(s.h.query_by_label("Pega la clave de transmisión.").is_some());
    write(&mut s, "Clave de transmisión", "FB-1");
    s.picture("nodo-con-clave");
    s.click("Guardar");
    let d = s.deed("nodoServer");
    assert_eq!((d["kind"].as_str(), d["text"].as_str(), d["key"].as_str(), d["id"].as_str()), (Some("facebook"), Some("Facebook"), Some("FB-1"), Some("")));
    assert!(d["more"].as_str().unwrap().starts_with("rtmps://"));
    s.done();
    s.turn(3);

    s.click("Cambiar Mi servidor");
    s.click("Quitar");
    s.click("Quitar");
    assert_eq!(s.deed("nodoSet")["nodo"], json!({ "remove": ["t3"] }), "it stays among the saved ones");
    s.done();
    s.turn(3);
    s.click("Agregar destino");
    s.click("Borrar Página vieja");
    s.click("Quitar");
    assert_eq!(s.deed("nodoServerOut")["id"], "t9");
}

/// Two things are changed at once: the second one goes only after the first one is done.
#[test]
fn a_destination_has_its_own_picture() {
    let mut s = open(whole);
    s.click("Cambiar Mi servidor");
    write(&mut s, "Nombre", "El otro");
    s.click("Calidad");
    s.h.query_all_by_label("La misma imagen que la transmisión").last().unwrap().click();
    s.turn(3);
    pick(&mut s, "Tamaño", "720p");
    s.picture("nodo-destino-imagen");
    s.click("Guardar");
    let all = s.asked();
    assert_eq!(all.iter().filter(|v| v["do"] == "nodoServer").count(), 1);
    assert!(all.iter().all(|v| v["do"] != "nodoSet"), "not yet");
    assert!(all.iter().find(|v| v["do"] == "nodoServer").unwrap()["key"].is_null(), "its key stays");
    s.done();
    let t = s.deed("nodoSet")["nodo"]["targets"][0].clone();
    assert_eq!((t["id"].as_str(), t["quality"]["height"].as_i64(), t["quality"]["mode"].as_str(), t["title"].is_null()), (Some("t3"), Some(720), Some("auto"), true));
    s.done();
    s.turn(3);
    assert!(s.button("Quitar").is_none(), "it is over");

    s.click("Cambiar Canal en YouTube");
    assert!(s.h.query_by_label("Clave de transmisión").is_none(), "the key of an account is not here");
    write(&mut s, "Título en este destino", "Otro título");
    s.click("Guardar");
    assert_eq!(s.deed("nodoSet")["nodo"], json!({ "targets": [{ "id": "t1", "title": "Otro título" }] }));
}

#[test]
fn a_failure_is_said_and_nothing_is_lost() {
    let mut s = open(whole);
    s.click("Cambiar Mi servidor");
    write(&mut s, "Nombre", "El otro");
    s.click("Guardar");
    fail(&mut s, "nodo silent");
    assert!(s.h.query_by_label("El servidor no contesta. Revisa el enlace y el internet.").is_some());
    s.asked();
    s.click("Guardar");
    assert_eq!(s.deed("nodoServer")["text"], "El otro");
}

#[test]
fn changes_the_picture_and_what_is_seen_without_a_signal() {
    let mut s = open(whole);
    s.click("Título");
    s.click("Solo yo");
    assert_eq!(s.deed("nodoSet")["nodo"], json!({ "privacy": "private" }));
    s.picture("nodo-titulo");
    s.done();
    s.click("Calidad");
    assert!(s.button("Guardar la calidad").is_none());
    s.click("Convertir");
    pick(&mut s, "Datos por segundo", "6 Mbit/s");
    s.picture("nodo-imagen");
    s.click("Guardar la calidad");
    let q = s.deed("nodoSet")["nodo"]["quality"].clone();
    assert_eq!((q["mode"].as_str(), q["height"].as_i64(), q["kbps"].as_i64()), (Some("encode"), Some(1080), Some(6000)));
    s.done();

    s.click("Sin señal");
    s.picture("nodo-sin-senal");
    write(&mut s, "Texto del cartel", "Un momento");
    s.click("Guardar el cartel");
    assert_eq!(s.deed("nodoSet")["nodo"], json!({ "text": "Un momento" }));
    s.done();
    s.click("Una imagen");
    let n = {
        assert_eq!(s.deed("pick")["kind"], "image");
        s.last()
    };
    s.tell(&json!({ "ask": n, "ok": { "paths": ["C:/logo.png"] } }));
    s.turn(3);
    assert_eq!(s.deed("nodoClip")["files"], json!(["C:/logo.png"]));
    s.done();
    // One that was there comes back without choosing it again.
    s.state["nodo"]["clip"] = json!("0a1b2c.png");
    let v = s.state.clone();
    s.tell(&json!({ "state": v }));
    s.turn(3);
    s.click("Nada");
    assert_eq!(s.deed("nodoSet")["nodo"], json!({ "clip": "" }));
    s.done();
    s.state["nodo"]["clip"] = json!("");
    let v = s.state.clone();
    s.tell(&json!({ "state": v }));
    s.turn(3);
    s.click("Una imagen");
    assert_eq!(s.deed("nodoSet")["nodo"], json!({ "clip": "0a1b2c.png" }));
}

#[test]
fn goes_from_one_broadcast_to_another() {
    let mut s = open(whole);
    s.click("Transmisiones");
    s.picture("nodo-transmisiones");
    s.click("Usar Fútbol");
    assert_eq!(s.deed("nodoUse")["id"], "b2");
    s.done();
    s.click("Nueva transmisión");
    write(&mut s, "Nombre", "Boda");
    pick(&mut s, "Canal que recibe tu señal", "Estudio 2");
    s.click("Crear transmisión");
    let d = s.deed("nodoNew");
    assert_eq!((d["text"].as_str(), d["id"].as_str()), (Some("Boda"), Some("c2")));

    // With none chosen, that is what is asked first; on air, nothing goes away.
    let mut s = open(|v| {
        whole(v);
        for k in ["id", "name"] {
            v["nodo"][k] = json!("");
        }
    });
    s.picture("nodo-elegir");
    assert!(s.button("Agregar destino").is_none());
    s.click("Usar Noticiero");
    assert_eq!(s.deed("nodoUse")["id"], "b1");
    let mut s = open(|v| {
        let air = v["air"].clone();
        whole(v);
        v["air"] = air;
    });
    s.click("Transmisiones");
    s.click("Usar Fútbol");
    assert!(s.asked().iter().all(|v| v["do"] != "nodoUse"));
}

#[test]
fn turns_the_destinations_on_and_off() {
    let mut s = open(whole);
    s.click("Encender los destinos");
    assert_eq!(s.deed("nodoRun")["on"], true);
    s.done();
    s.state["nodo"]["state"] = json!("live");
    let v = s.state.clone();
    s.tell(&json!({ "state": v }));
    s.turn(3);
    s.click("Apagar los destinos");
    assert!(s.asked().iter().all(|v| v["do"] != "nodoRun"), "it is asked first");
    s.click("Apagar");
    assert_eq!(s.deed("nodoRun")["on"], false);
}

/// A title made as a picture, in the middle of a program: it is brought from the live page and waits to be shown.
#[test]
fn a_picture_goes_over_from_the_live_page() {
    let mut s = Studio::open(1600.0, 1500.0, |_| ());
    s.asked();
    s.click("Agregar una imagen encima");
    assert_eq!(s.deed("pick")["kind"], "over");
    let n = s.last();
    s.tell(&json!({ "ask": n, "ok": { "paths": ["C:/titulo.png"] } }));
    s.turn(3);
    assert_eq!(s.deed("media")["files"], json!(["C:/titulo.png"]));
    let n = s.last();
    s.tell(&json!({ "ask": n, "ok": [{ "file": "D:/copias/1.png", "name": "titulo.png" }] }));
    s.turn(3);
    let all = s.asked();
    let g = &all.iter().find(|v| v["do"] == "addGraphic").unwrap()["graphic"];
    assert_eq!((g["kind"].as_str(), g["name"].as_str(), g["items"][0]["file"].as_str()), (Some("logo"), Some("titulo"), Some("D:/copias/1.png")));
    assert!(all.iter().all(|v| v["do"] != "showGraphic"));
}

/// Nothing goes out of its place in a narrow window.
#[test]
fn it_fits_in_a_narrow_window() {
    let mut s = Studio::open(760.0, 1200.0, whole);
    s.click("Destino y ajustes");
    for tab in ["Destinos", "Título", "Sin señal", "Transmisiones"] {
        s.click(tab);
        s.picture(&format!("nodo-angosto-{}", tab.chars().next().unwrap()));
        for b in s.h.query_all_by_role(Role::Button) {
            assert!(b.rect().right() <= 760.0 && b.rect().left() >= 0.0, "{tab}: {:?}", b.rect());
        }
    }
}
