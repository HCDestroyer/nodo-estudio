//! The server of Nodo that this studio is joined to: its destinations, its words and how they are changed.
use egui::{Context, Ui};
use reelstore_ui::{ask, body, icons, look, muted, row, rows, semibold, small, toggle, toggle_row, Button, Dialog, Field, Icon};
use serde_json::json;

use crate::cx::{Cx, AIR_TEXT};
use crate::model::{Nodo, Target};
use crate::pieces::{note, wrong};
use crate::words::{list, target_words, words_for};

#[derive(Default)]
struct Server {
    /// The one that is changed; none for a new one.
    old: Option<Target>,
    name: String,
    url: String,
    key: String,
    wrong: String,
    asking: bool,
}

#[derive(Default)]
pub struct NodoPanel {
    joining: Option<(String, String)>,
    asking: bool,
    server: Option<Server>,
    /// One that was made in the panel of the server.
    inside: Option<String>,
    title: String,
    text: String,
    /// The words of the server, to know when they change there.
    was: (String, String),
}

impl NodoPanel {
    pub fn join(&mut self) {
        self.joining = Some(Default::default());
    }

    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let Some(n) = &cx.s.nodo else { return };
        row(
            ui,
            |ui| {
                if Button::ghost("Desconectar").icon(Icon::Unplug).small().enabled(cx.s.air.is_none()).clicked(ui) {
                    self.asking = true;
                }
            },
            |ui| {
                ui.vertical(|ui| {
                    ui.spacing_mut().item_spacing.y = 2.0;
                    ui.label(body(if n.name.is_empty() { "Conectando" } else { &n.name }).font(semibold(15.0)));
                    ui.label(small(&n.server));
                });
            },
        );
        match n.trouble.as_str() {
            "" => {}
            "gone" => wrong(ui, "El panel quitó este estudio. Pide otro enlace para conectarlo de nuevo."),
            _ => wrong(ui, "El servidor no contesta. Se sigue intentando."),
        }
        if !n.known {
            return;
        }
        if n.trouble.is_empty() && !n.takes {
            note(ui, "El canal de esta transmisión no espera una señal. En el panel, elige uno de «Recibir».");
        }
        ui.label(body("Sale en").font(semibold(15.0)));
        if n.targets.is_empty() {
            ui.label(muted("Todavía no hay ninguno."));
        }
        let free = n.trouble.is_empty();
        rows(ui, &n.targets, |ui, t| self.target(ui, cx, t, free));
        if Button::secondary("Agregar otro servidor").icon(Icon::Plus).enabled(free).clicked(ui) {
            self.server = Some(Server::default());
        }
        ui.label(small("Las cuentas de YouTube y Facebook se conectan en el panel."));
        self.words(ui, cx, n, free);
        let mut on = !n.alone;
        let help = if n.alone { "Se encienden y se apagan desde el panel." } else { "Al salir al aire se abren los encendidos, y al terminar se cierran." };
        if toggle_row(ui, "Abrir y cerrar los destinos con el aire", Some(help), &mut on).changed() {
            cx.act(json!({ "do": "nodoAlone", "on": !on }));
        }
    }

    fn target(&mut self, ui: &mut Ui, cx: &mut Cx, t: &Target, free: bool) {
        row(
            ui,
            |ui| {
                if Button::icon_only(Icon::Pencil, &format!("Cambiar {}", t.name)).enabled(free).clicked(ui) {
                    if t.own {
                        self.server = Some(Server { old: Some(t.clone()), name: t.name.clone(), url: t.url.clone(), ..Default::default() });
                    } else {
                        self.inside = Some(t.name.clone());
                    }
                }
                if t.counted {
                    ui.label(body(t.viewers.to_string()));
                    ui.add_space(4.0);
                    icons::show(ui, Icon::Eye, 15.0, look().muted);
                }
            },
            |ui| {
                let mut on = !t.off;
                ui.add_enabled_ui(free && !cx.link.busy("nodoTarget"), |ui| {
                    if toggle(ui, &mut on, &t.name).changed() {
                        cx.act(json!({ "do": "nodoTarget", "id": t.id, "on": on }));
                    }
                });
                ui.add_space(8.0);
                let w = target_words(t);
                ui.vertical(|ui| {
                    ui.spacing_mut().item_spacing.y = 1.0;
                    ui.label(body(&t.name).font(semibold(14.5)));
                    ui.label(if w.bad { small(w.text).color(AIR_TEXT) } else { small(w.text) });
                });
            },
        );
    }

    /// The title and the description, which the server takes to the platforms with a connected account.
    fn words(&mut self, ui: &mut Ui, cx: &mut Cx, n: &Nodo, free: bool) {
        if self.was != (n.title.clone(), n.description.clone()) {
            self.was = (n.title.clone(), n.description.clone());
            (self.title, self.text) = self.was.clone();
        }
        Field::new("Título").show(ui, &mut self.title);
        Field::new("Descripción").rows(3).show(ui, &mut self.text);
        let names = |by: bool| n.targets.iter().filter(|t| t.words == by).map(|t| t.name.as_str()).collect::<Vec<_>>();
        let (by, hand) = (names(true), names(false));
        let mut says = if by.is_empty() { "Se guardan en el servidor.".into() } else { format!("Cambia también en vivo en {}.", list(&by)) };
        if !hand.is_empty() {
            says += &format!(" En {} se escribe en la propia plataforma.", list(&hand));
        }
        ui.label(small(says));
        if (self.title != n.title || self.text != n.description)
            && Button::new("Guardar").name("Guardar título y descripción").enabled(free && !cx.link.busy("nodoWords")).clicked(ui)
        {
            cx.act(json!({ "do": "nodoWords", "text": self.title, "more": self.text }));
        }
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        if self.asking {
            if let Some(yes) = ask(ctx, "¿Desconectar del servidor?", "Para volver a conectarlo hará falta otro enlace del panel.", "Desconectar", true) {
                self.asking = false;
                if yes {
                    cx.act(json!({ "do": "nodoDrop" }));
                }
            }
        }
        if cx.s.nodo.is_some() {
            self.joining = None;
        }
        self.join_dialog(ctx, cx);
        self.server_dialog(ctx, cx);
        if let Some(name) = &self.inside {
            let mut out = false;
            let closed = Dialog::new(name).show(
                ctx,
                |ui| {
                    if Button::new("Abrir el panel").icon(Icon::ExternalLink).clicked(ui) {
                        cx.act(json!({ "do": "openNodo" }));
                        out = true;
                    }
                    out |= Button::secondary("Volver").clicked(ui);
                },
                |ui| {
                    ui.label(body(
                        "Este destino se creó en el panel del servidor, y allí se cambian su cuenta o su clave: Retransmisión, Destinos. Desde aquí puedes encenderlo y apagarlo.",
                    ));
                },
            );
            if closed || out {
                self.inside = None;
            }
        }
    }

    fn join_dialog(&mut self, ctx: &Context, cx: &mut Cx) {
        let Some((link, bad)) = &mut self.joining else { return };
        let (mut back, mut go, mut enter) = (false, false, false);
        let busy = cx.link.busy("nodoPair");
        let ready = !busy && !link.trim().is_empty();
        let closed = Dialog::new("Conectar un servidor Nodo").show(
            ctx,
            |ui| {
                go = Button::new(if busy { "Conectando" } else { "Conectar" }).enabled(ready).clicked(ui);
                back = Button::secondary("Volver").clicked(ui);
            },
            |ui| {
                for line in [
                    "1. En el panel del servidor, abre «Retransmisión» y tu transmisión.",
                    "2. En «Nodo Estudio», toca «Conectar un estudio».",
                    "3. Copia el enlace y pégalo aquí.",
                ] {
                    ui.label(body(line));
                }
                let r = Field::new("Enlace del panel").hint("https://servidor/estudio/…").show(ui, link);
                if r.changed() {
                    bad.clear();
                }
                enter |= ready && r.lost_focus() && ui.input(|i| i.key_pressed(egui::Key::Enter));
                wrong(ui, bad);
            },
        );
        if go || enter {
            cx.link.answer(json!({ "do": "nodoPair", "text": link.trim() }), |app, r| {
                if let (Err(e), Some(j)) = (r, &mut app.output.destination.nodo.joining) {
                    j.1 = if e == "address" { "Ese enlace no es del panel. Cópialo completo.".into() } else { words_for(&e).into() };
                }
            });
        }
        if closed || back {
            self.joining = None;
        }
    }

    /// A server given by its address. Its key goes to the server of Nodo and is never shown.
    fn server_dialog(&mut self, ctx: &Context, cx: &mut Cx) {
        let Some(d) = &mut self.server else { return };
        let done = |app: &mut crate::app::App, r: Result<serde_json::Value, String>| {
            let at = &mut app.output.destination.nodo.server;
            match r {
                Ok(_) => *at = None,
                Err(e) => {
                    if let Some(d) = at {
                        d.asking = false;
                        d.wrong = words_for(&e).into();
                    }
                }
            }
        };
        let id = d.old.as_ref().map(|t| t.id.clone()).unwrap_or_default();
        if d.asking {
            if let Some(yes) = ask(ctx, &format!("¿Quitar «{}»?", d.old.as_ref().map_or("", |t| &t.name)), "Se borra también su clave del servidor.", "Quitar", true) {
                d.asking = false;
                if yes {
                    cx.link.answer(json!({ "do": "nodoServerOut", "id": id }), done);
                }
            }
            return;
        }
        let (mut back, mut save, mut enter) = (false, false, false);
        let busy = cx.link.busy("nodoServer");
        let closed = Dialog::new(if d.old.is_some() { "Cambiar servidor" } else { "Agregar un servidor" }).show(
            ctx,
            |ui| {
                save = Button::new("Guardar").enabled(!busy).clicked(ui);
                back = Button::secondary("Volver").clicked(ui);
                if d.old.is_some() && Button::ghost("Quitar").icon(Icon::Trash2).clicked(ui) {
                    d.asking = true;
                }
            },
            |ui| {
                Field::new("Nombre").show(ui, &mut d.name);
                if Field::new("Dirección").hint("rtmp://servidor/live").help("La que da la plataforma o el servidor, sin la clave.").show(ui, &mut d.url).changed() {
                    d.wrong.clear();
                }
                if is_srt(&d.url) {
                    ui.label(small("En SRT la clave va en la misma dirección."));
                } else {
                    let saved = d.old.as_ref().is_some_and(|t| t.has_key);
                    let r = Field::new("Clave de transmisión")
                        .hint(if saved { "Guardada. Escribe otra para cambiarla" } else { "" })
                        .help("Se guarda en el servidor y no se vuelve a mostrar.")
                        .secret()
                        .show(ui, &mut d.key);
                    enter |= r.lost_focus() && ui.input(|i| i.key_pressed(egui::Key::Enter)) && !busy;
                }
                wrong(ui, &d.wrong);
            },
        );
        if save || enter {
            match problem(&d.name, &d.url, &d.key, d.old.as_ref()) {
                Some(p) => d.wrong = p.into(),
                None => {
                    let mut v = json!({ "do": "nodoServer", "id": id, "text": d.name.trim(), "more": d.url.trim() });
                    if d.old.is_none() || !d.key.trim().is_empty() {
                        v["key"] = json!(d.key.trim());
                    }
                    cx.link.answer(v, done);
                }
            }
        }
        if closed || back {
            self.server = None;
        }
    }
}

fn is_srt(url: &str) -> bool {
    url.trim().to_lowercase().starts_with("srt://")
}

/// Why a server cannot be kept as it is written.
fn problem(name: &str, url: &str, key: &str, old: Option<&Target>) -> Option<&'static str> {
    let u = url.trim();
    let rest = u.split_once("://").map_or("", |x| x.1);
    let good = !u.contains(char::is_whitespace)
        && if is_srt(u) {
            rest.split(['?', '/']).next().and_then(|h| h.rsplit_once(':')).is_some_and(|(h, p)| !h.is_empty() && p.parse::<u16>().is_ok())
        } else {
            crate::destination::is_rtmp(u) && rest.split_once('/').is_some_and(|(h, p)| !h.is_empty() && !p.is_empty())
        };
    if name.trim().is_empty() {
        Some("Escribe un nombre.")
    } else if !good {
        Some("La dirección empieza con rtmp://, rtmps:// o srt://, como rtmp://servidor/live.")
    } else if old.is_some_and(|t| t.has_key && t.url != u) && key.trim().is_empty() && !is_srt(u) {
        Some("La dirección es otra: escribe también su clave.")
    } else {
        None
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn says_what_a_server_is_missing() {
        let ok = |u: &str| problem("Uno", u, "", None).is_none();
        assert!(ok("rtmp://a.example/live") && ok("RTMPS://a.example:443/x/y") && ok("srt://a.example:9000?streamid=1"));
        assert!(!ok("rtmp://a.example") && !ok("srt://a.example") && !ok("http://a.example/b") && !ok("rtmp://a .example/b"));
        assert!(problem(" ", "rtmp://a/b", "", None).is_some());
        let old = Target { url: "rtmp://a/b".into(), has_key: true, ..Default::default() };
        assert!(problem("Uno", "rtmp://a/b", "", Some(&old)).is_none());
        assert!(problem("Uno", "rtmp://c/b", "", Some(&old)).is_some());
        assert!(problem("Uno", "rtmp://c/b", "x", Some(&old)).is_none());
    }
}
