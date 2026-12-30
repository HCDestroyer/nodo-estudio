//! The server of Nodo that this studio is joined to: its destinations, its words and everything else of the broadcast that
//! goes out from it, so that nobody has to open the panel in the middle of a program.
use egui::{Context, Ui};
use reelstore_ui::{ask, body, choice, flow, icons, look, muted, row, rows, semibold, small, tabs, toggle, toggle_row, Button, Field, Icon};
use serde_json::json;

use crate::cx::{Cx, AIR_TEXT};
use crate::model::{Nodo, Target};
use crate::nodo_join::Join;
use crate::nodo_parts::{Choose, Picture, Waiting};
use crate::nodo_target::TargetDialog;
use crate::pieces::{note, wrong};
use crate::words::{list, target_words};

const PRIVACIES: [(&str, &str); 3] = [("public", "Todos"), ("unlisted", "Quien tenga el enlace"), ("private", "Solo yo")];

#[derive(Default)]
pub struct NodoPanel {
    pub joining: Option<Join>,
    /// An address that was given in the place of a link: it is a destination of its own.
    pub instead: Option<String>,
    pub target: Option<TargetDialog>,
    asking: bool,
    stopping: bool,
    tab: &'static str,
    title: String,
    text: String,
    /// The words of the server, to know when they change there.
    was: (String, String),
    picture: Picture,
    waiting: Waiting,
    pub choose: Choose,
}

impl NodoPanel {
    pub fn join(&mut self) {
        self.joining = Some(Join::default());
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
                    let name = match () {
                        _ if !n.known => "Conectando",
                        _ if n.name.is_empty() => "Elige una transmisión",
                        _ => &n.name,
                    };
                    ui.label(body(name).font(semibold(15.0)));
                    ui.label(small(&n.server));
                });
            },
        );
        match n.trouble.as_str() {
            "" => {}
            "gone" => wrong(ui, "El panel quitó este estudio. Desconéctalo y vuelve a entrar."),
            _ => wrong(ui, "El servidor no contesta. Se sigue intentando."),
        }
        if !n.known {
            return;
        }
        let free = n.trouble.is_empty();
        if n.whole && n.id.is_empty() {
            self.choose.show(ui, cx, n, free);
            return;
        }
        if free && !n.takes {
            note(ui, "El canal de esta transmisión no espera una señal. En el panel, elige uno de «Recibir».");
        }
        let mut names = vec!["Destinos", "Título"];
        if n.edit {
            names.extend(["Calidad", "Sin señal"]);
        }
        if n.whole {
            names.push("Transmisiones");
        }
        match tabs(ui, &names, &mut self.tab) {
            "Título" => self.words(ui, cx, n, free),
            "Calidad" => self.picture.show(ui, cx, n, free),
            "Sin señal" => self.waiting.show(ui, cx, n, free),
            "Transmisiones" => self.choose.show(ui, cx, n, free),
            _ => self.targets(ui, cx, n, free),
        }
    }

    fn targets(&mut self, ui: &mut Ui, cx: &mut Cx, n: &Nodo, free: bool) {
        if n.targets.is_empty() {
            ui.label(muted("Todavía no hay ninguno."));
        }
        rows(ui, &n.targets, |ui, t| self.target(ui, cx, t, free));
        let on = n.state != "off" && !n.state.is_empty();
        flow(ui, |ui| {
            if Button::secondary("Agregar destino").icon(Icon::Plus).enabled(free).clicked(ui) {
                self.target = Some(TargetDialog::new(n));
            }
            let busy = cx.link.busy("nodoRun");
            if on {
                if Button::secondary("Apagar los destinos").icon(Icon::Square).enabled(free && !busy).clicked(ui) {
                    self.stopping = true;
                }
            } else if Button::secondary("Encender los destinos").icon(Icon::Play).enabled(free && !busy && n.targets.iter().any(|t| !t.off)).clicked(ui) {
                cx.act(json!({ "do": "nodoRun", "on": true }));
            }
        });
        if !on && n.edit && cx.s.air.is_none() {
            ui.label(small(if n.clip.is_empty() {
                "Encendidos antes de salir al aire, esperan tu señal. En «Sin señal» eliges qué ven mientras tanto."
            } else {
                "Encendidos antes de salir al aire, muestran lo que elegiste en «Sin señal»."
            }));
        }
        ui.label(small("Las cuentas de YouTube y Facebook se conectan en el panel."));
        let mut with = !n.alone;
        let help = if n.alone { "Se encienden y se apagan a mano, aquí o en el panel." } else { "Al salir al aire se abren los encendidos, y al terminar se cierran." };
        if toggle_row(ui, "Abrir y cerrar los destinos con el aire", Some(help), &mut with).changed() {
            cx.act(json!({ "do": "nodoAlone", "on": !with }));
        }
    }

    fn target(&mut self, ui: &mut Ui, cx: &mut Cx, t: &Target, free: bool) {
        row(
            ui,
            |ui| {
                if Button::icon_only(Icon::Pencil, &format!("Cambiar {}", t.name)).enabled(free).clicked(ui) {
                    self.target = cx.s.nodo.as_ref().map(|n| TargetDialog::of(n, t));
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
        if n.edit && !by.is_empty() {
            let at = PRIVACIES.iter().position(|p| p.0 == n.privacy).unwrap_or(0);
            ui.add_enabled_ui(free, |ui| {
                if let Some(i) = choice(ui, "Quién puede verlo", &PRIVACIES.map(|p| p.1), Some(at)) {
                    cx.act(json!({ "do": "nodoSet", "nodo": { "privacy": PRIVACIES[i].0 } }));
                }
            });
            ui.label(small("En YouTube vale desde la próxima vez que empiece. En Facebook, lo que no es «Todos» queda sin publicar."));
        }
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        if self.asking {
            if let Some(yes) = ask(ctx, "¿Desconectar del servidor?", "Para volver a conectarlo hará falta entrar otra vez con tu usuario, o con otro enlace del panel.", "Desconectar", true) {
                self.asking = false;
                if yes {
                    cx.act(json!({ "do": "nodoDrop" }));
                }
            }
        }
        if self.stopping {
            if let Some(yes) = ask(ctx, "¿Apagar los destinos?", "La transmisión termina en todas las plataformas, aunque el estudio siga al aire.", "Apagar", true) {
                self.stopping = false;
                if yes {
                    cx.act(json!({ "do": "nodoRun", "on": false }));
                }
            }
        }
        if let Some(n) = &cx.s.nodo {
            self.joining = None;
            if self.target.as_mut().is_some_and(|d| d.show(ctx, cx, n)) {
                self.target = None;
            }
        } else {
            self.target = None;
        }
        if let Some(j) = &mut self.joining {
            let closed = j.show(ctx, cx);
            self.instead = j.instead.take();
            if closed || self.instead.is_some() {
                self.joining = None;
            }
        }
    }
}
