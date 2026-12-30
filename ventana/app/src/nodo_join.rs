//! How a studio is joined to a server of Nodo: with the name and the password of the panel, or with a link that somebody gave.
use egui::Context;
use reelstore_ui::{body, muted, tabs, Button, Dialog, Field};
use serde_json::json;

use crate::app::App;
use crate::cx::Cx;
use crate::pieces::wrong;
use crate::words::words_for;

const USER: &str = "Con tu usuario";
const LINK: &str = "Con un enlace";

/// The ways a signal is sent. An address that begins like this is a place to send to, not a panel.
const SIGNALS: [&str; 6] = ["srt://", "srtla://", "rtmp://", "rtmps://", "udp://", "rtp://"];

pub fn is_signal(text: &str) -> bool {
    let t = text.trim().to_lowercase();
    SIGNALS.iter().any(|s| t.starts_with(s))
}

#[derive(Default)]
pub struct Join {
    tab: &'static str,
    link: String,
    server: String,
    user: String,
    password: String,
    /// The code of the phone, once the server asks for it.
    code: Option<String>,
    wrong: String,
    pub instead: Option<String>,
}

impl Join {
    fn failed(app: &mut App, e: &str, text: &str) {
        if let Some(j) = &mut app.output.destination.nodo.joining {
            if e == "nodo two" {
                j.code = Some(String::new());
                j.wrong.clear();
            } else {
                j.wrong = if e == "address" { text.into() } else { words_for(e).into() };
            }
        }
    }

    /// Says whether it was closed.
    pub fn show(&mut self, ctx: &Context, cx: &mut Cx) -> bool {
        let (mut back, mut go, mut enter, mut signal) = (false, false, false, false);
        let busy = cx.link.busy("nodoPair") || cx.link.busy("nodoSign");
        if self.tab.is_empty() {
            self.tab = USER;
        }
        let by_link = self.tab == LINK;
        let written = if by_link { &self.link } else { &self.server };
        let other = is_signal(written);
        let ready = !busy
            && !other
            && !written.trim().is_empty()
            && (by_link || !self.user.trim().is_empty() && !self.password.is_empty() && self.code.as_ref().is_none_or(|c| !c.trim().is_empty()));
        let closed = Dialog::new("Conectar un servidor Nodo").show(
            ctx,
            |ui| {
                if other {
                    signal = Button::new("Enviar a esa dirección").clicked(ui);
                } else {
                    go = Button::new(if busy { "Conectando" } else { "Conectar" }).enabled(ready).clicked(ui);
                }
                back = Button::secondary("Volver").clicked(ui);
            },
            |ui| {
                ui.spacing_mut().item_spacing.y = 14.0;
                tabs(ui, &[USER, LINK], &mut self.tab);
                let mut touched = false;
                let mut field = |ui: &mut egui::Ui, f: Field, text: &mut String| {
                    let r = f.show(ui, text);
                    touched |= r.changed();
                    enter |= ready && r.lost_focus() && ui.input(|i| i.key_pressed(egui::Key::Enter));
                };
                if self.tab == LINK {
                    ui.label(muted("Para manejar solo una transmisión. En el panel, abre «Retransmisión», tu transmisión y «Nodo Estudio», toca «Conectar un estudio» y copia el enlace."));
                    field(ui, Field::new("Enlace del panel").hint("https://servidor/estudio/…"), &mut self.link);
                } else {
                    ui.label(muted("Los mismos del panel. Verás tus transmisiones y tus destinos, y podrás cambiarlos desde aquí. La contraseña no se guarda."));
                    field(ui, Field::new("Servidor").hint("https://servidor"), &mut self.server);
                    field(ui, Field::new("Usuario"), &mut self.user);
                    field(ui, Field::new("Contraseña").secret(), &mut self.password);
                    if let Some(c) = &mut self.code {
                        field(ui, Field::new("Código de tu teléfono").help("El de seis números de tu aplicación de códigos."), c);
                    }
                }
                if touched {
                    self.wrong.clear();
                }
                if other {
                    ui.label(body("Esa es una dirección para enviar la señal, no la de un panel. Puedes usarla como destino."));
                }
                wrong(ui, &self.wrong);
            },
        );
        if signal {
            self.instead = Some(if by_link { &self.link } else { &self.server }.trim().to_owned());
        }
        if (go || enter) && by_link {
            cx.link.answer(json!({ "do": "nodoPair", "text": self.link.trim() }), |app, r| {
                if let Err(e) = r {
                    Self::failed(app, &e, "Ese enlace no es del panel. Cópialo completo.");
                }
            });
        } else if go || enter {
            let v = json!({ "do": "nodoSign", "text": self.server.trim(), "more": self.user.trim(), "key": self.password, "name": self.code.as_deref().unwrap_or_default().trim() });
            cx.link.answer(v, |app, r| {
                if let Err(e) = r {
                    Self::failed(app, &e, "Esa no es la dirección de un servidor. Es la misma con que abres el panel.");
                }
            });
        }
        closed || back
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_signal_is_not_a_panel() {
        assert!(is_signal(" SRTLA://tv.example:5000?streamid=a") && is_signal("rtmp://tv.example/live/a"));
        assert!(!is_signal("https://tv.example/estudio/ABCD2345") && !is_signal("tv.example"));
    }
}
