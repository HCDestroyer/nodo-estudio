//! What is copied in other programs is pasted here: by its keys and with the right button.
mod comun;

use comun::Studio;
use egui::{Event, Role, ViewportCommand};
use egui_kittest::kittest::Queryable;

const FAR: &str = "srtla://tv.example:5000?streamid=a&passphrase=0123456789";

/// Without the clipboard of Windows the library gives an empty text, and only what was copied in the same window is pasted.
/// It is only read: the one of the person stays as it is.
#[test]
fn the_window_has_the_clipboard_of_windows() {
    // SAFETY: there is no display handle to keep.
    let mut c = unsafe { egui_winit::clipboard::Clipboard::new(None) };
    assert_ne!(c.get().as_deref(), Some(""), "the window was built without the feature «clipboard» of eframe");
}

fn choosing() -> Studio {
    let mut s = Studio::open(1500.0, 1000.0, |v| {
        v["output"]["address"] = "".into();
        v["nodo"] = serde_json::Value::Null;
    });
    s.click("Destino y ajustes");
    s.click("Una plataforma o un servidor");
    s.click("Otro servidor");
    s
}

#[test]
fn pastes_the_address_of_a_server() {
    let mut s = choosing();
    s.h.get_by_role_and_label(Role::TextInput, "Dirección").focus();
    s.turn(2);
    s.h.event(Event::Paste(format!("{FAR}\n")));
    s.turn(3);
    s.click("Guardar");
    assert_eq!(s.deed("output")["output"]["address"].as_str(), Some(FAR));
}

#[test]
fn pastes_with_the_right_button() {
    let mut s = choosing();
    s.h.get_by_role_and_label(Role::TextInput, "Dirección").click_secondary();
    s.turn(3);
    s.h.get_by_label("Pegar").click();
    s.h.step();
    let mut asked = false;
    for _ in 0..3 {
        asked |= s.h.output().viewport_output.values().any(|v| v.commands.contains(&ViewportCommand::RequestPaste));
        s.h.step();
    }
    assert!(asked, "the window was not asked to paste");
    s.h.event(Event::Paste(FAR.into()));
    s.turn(3);
    s.click("Guardar");
    assert_eq!(s.deed("output")["output"]["address"].as_str(), Some(FAR));
}
