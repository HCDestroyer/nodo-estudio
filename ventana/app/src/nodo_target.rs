//! A destination of the server of Nodo: one that is added, or how one goes out.
use egui::{Context, Ui};
use reelstore_ui::{ask, body, choice, muted, row, rows, semibold, small, tabs, toggle_row, Button, Dialog, Field, Icon};
use serde_json::{json, Value};

use crate::app::App;
use crate::cx::Cx;
use crate::destination::{OTHER, PLATFORMS};
use crate::model::{Nodo, Quality, Target};
use crate::nodo_parts::quality;
use crate::pieces::{note, wrong};
use crate::words::words_for;

const WITH_KEY: &str = "Con su clave";
const SAVED: &str = "Guardados";

pub struct TargetDialog {
    /// The one that is changed; none for a new one.
    old: Option<Target>,
    tab: &'static str,
    platform: usize,
    name: String,
    url: String,
    key: String,
    title: String,
    /// Its own quality; none for the one of the broadcast.
    quality: Option<Quality>,
    wrong: String,
    /// It is asked whether to take it away, or to forget one of the saved ones: its number and its name.
    asking: Option<(String, String)>,
    /// What is asked for once the studio has done the first thing.
    next: Option<Value>,
    over: bool,
}

impl TargetDialog {
    pub fn new(n: &Nodo) -> Self {
        let tab = if n.whole && !n.saved.is_empty() { SAVED } else { WITH_KEY };
        TargetDialog {
            old: None,
            tab,
            platform: 0,
            name: String::new(),
            url: String::new(),
            key: String::new(),
            title: String::new(),
            quality: None,
            wrong: String::new(),
            asking: None,
            next: None,
            over: false,
        }
    }

    pub fn of(n: &Nodo, t: &Target) -> Self {
        let platform = PLATFORMS.iter().position(|p| p.id == t.platform && p.url == t.url).unwrap_or(OTHER);
        TargetDialog { platform, name: t.name.clone(), url: t.url.clone(), title: t.title.clone(), quality: t.quality.clone(), old: Some(t.clone()), tab: "", ..Self::new(n) }
    }

    /// What the studio answers: it is over, or there is something else to ask for, or it could not be.
    fn send(&mut self, cx: &mut Cx, v: Value) {
        self.wrong.clear();
        cx.link.answer(v, |app: &mut App, r| {
            let Some(d) = &mut app.output.destination.nodo.target else { return };
            match r {
                Err(e) => {
                    d.next = None;
                    d.wrong = words_for(&e).into();
                }
                Ok(_) => match d.next.take() {
                    Some(v) => app.link.answer(v, |app, r| {
                        if let Some(d) = &mut app.output.destination.nodo.target {
                            match r {
                                Ok(_) => d.over = true,
                                Err(e) => d.wrong = words_for(&e).into(),
                            }
                        }
                    }),
                    None => d.over = true,
                },
            }
        });
    }

    /// Says when it is over.
    pub fn show(&mut self, ctx: &Context, cx: &mut Cx, n: &Nodo) -> bool {
        if self.over {
            return true;
        }
        if let Some((id, name)) = self.asking.clone() {
            let stays = n.whole && self.old.is_some();
            let text = if stays { "Deja de salir en esta transmisión. Queda guardado para usarlo otra vez." } else { "Se borra también su clave del servidor." };
            if let Some(yes) = ask(ctx, &format!("¿Quitar «{name}»?"), text, "Quitar", true) {
                self.asking = None;
                if yes {
                    self.send(cx, if stays { json!({ "do": "nodoSet", "nodo": { "remove": [id] } }) } else { json!({ "do": "nodoServerOut", "id": id }) });
                }
            }
            return false;
        }
        let busy = ["nodoServer", "nodoSet", "nodoServerOut"].iter().any(|d| cx.link.busy(d));
        let mut names = Vec::new();
        match &self.old {
            None => {
                if n.whole && !n.saved.is_empty() {
                    names.push(SAVED);
                }
                names.push(WITH_KEY);
            }
            Some(t) => {
                if t.own {
                    names.push("Servidor");
                }
                if t.words && n.edit {
                    names.push("Título");
                }
                if n.edit {
                    names.push("Calidad");
                }
            }
        }
        if !names.contains(&self.tab) {
            self.tab = names.first().copied().unwrap_or_default();
        }
        let title = self.old.as_ref().map_or("Agregar destino".to_owned(), |t| t.name.clone());
        let (keeps, leaves) = (self.tab != SAVED && !names.is_empty(), self.old.as_ref().is_some_and(|t| t.own || n.whole));
        let (mut back, mut save, mut enter, mut out, mut panel) = (false, false, false, false, false);
        let closed = Dialog::new(&title).width(560.0).show(
            ctx,
            |ui| {
                if keeps {
                    save = Button::new("Guardar").enabled(!busy).clicked(ui);
                }
                back = Button::secondary("Volver").clicked(ui);
                if leaves {
                    out = Button::ghost("Quitar").icon(Icon::Trash2).enabled(!busy).clicked(ui);
                }
            },
            |ui| {
                ui.spacing_mut().item_spacing.y = 14.0;
                if names.len() > 1 {
                    tabs(ui, &names, &mut self.tab);
                }
                match self.tab {
                    SAVED => self.saved(ui, cx, n, busy),
                    WITH_KEY | "Servidor" => enter = self.server(ui) && !busy,
                    "Título" => {
                        Field::new("Título en este destino").hint(&n.title).help("Vacío: usa el de la transmisión.").show(ui, &mut self.title);
                    }
                    "Calidad" => {
                        let mut same = self.quality.is_none();
                        if toggle_row(ui, "La misma imagen que la transmisión", Some("Apágalo para darle otro tamaño u otra calidad."), &mut same).changed() {
                            self.quality = if same { None } else { Some(n.quality.clone()) };
                        }
                        if let Some(q) = &mut self.quality {
                            quality(ui, q);
                            if n.state != "off" {
                                note(ui, "Está encendido: al cambiar la imagen, este destino puede reconectar unos segundos.");
                            }
                        }
                    }
                    _ => {
                        ui.label(body("Este destino se creó en el panel del servidor, y allí se cambian su cuenta o su clave. Desde aquí puedes encenderlo y apagarlo."));
                    }
                }
                if self.old.as_ref().is_some_and(|t| !t.own) {
                    row(ui, |ui| panel = Button::ghost("Abrir el panel").icon(Icon::ExternalLink).small().clicked(ui), |ui| ui.label(small("Su cuenta o su clave se cambian en el panel.")));
                }
                wrong(ui, &self.wrong);
            },
        );
        if panel {
            cx.act(json!({ "do": "openNodo" }));
        }
        if out {
            self.asking = self.old.as_ref().map(|t| (t.id.clone(), t.name.clone()));
        }
        if save || enter {
            self.save(cx, n);
        }
        closed || back
    }

    /// The ones the person has in the server and are not in this broadcast.
    fn saved(&mut self, ui: &mut Ui, cx: &mut Cx, n: &Nodo, busy: bool) {
        rows(ui, &n.saved, |ui, t| {
            row(
                ui,
                |ui| {
                    if Button::secondary("Agregar").name(&format!("Agregar {}", t.name)).small().enabled(!busy).clicked(ui) {
                        self.send(cx, json!({ "do": "nodoSet", "nodo": { "add": [t.id] } }));
                    }
                    if t.own && Button::icon_only(Icon::Trash2, &format!("Borrar {}", t.name)).small().enabled(!busy).clicked(ui) {
                        self.asking = Some((t.id.clone(), t.name.clone()));
                    }
                },
                |ui| {
                    ui.vertical(|ui| {
                        ui.spacing_mut().item_spacing.y = 1.0;
                        ui.label(body(&t.name).font(semibold(14.5)));
                        let what = PLATFORMS.iter().find(|p| p.id == t.platform).map_or("Otra plataforma", |p| p.name);
                        ui.label(small(if t.words { format!("{what}, con su cuenta") } else { what.into() }));
                    });
                },
            );
        });
        if n.saved.is_empty() {
            ui.label(muted("Ya están todos en esta transmisión."));
        }
    }

    /// One given by its address and its key. The key goes to the server and is never shown. Says whether Enter was pressed.
    fn server(&mut self, ui: &mut Ui) -> bool {
        let mut touched = false;
        if let Some(i) = choice(ui, "", &PLATFORMS.each_ref().map(|p| p.name), Some(self.platform)) {
            self.platform = i;
            touched = true;
        }
        let p = &PLATFORMS[self.platform];
        let other = self.platform == OTHER;
        Field::new("Nombre").hint(if other { "" } else { p.name }).show(ui, &mut self.name);
        if other {
            touched |= Field::new("Dirección").hint("rtmp://servidor/live").help("La que da la plataforma o el servidor, sin la clave.").show(ui, &mut self.url).changed();
        }
        let mut enter = false;
        if other && is_srt(&self.url) {
            ui.label(small("En SRT la clave va en la misma dirección."));
        } else {
            let saved = self.old.as_ref().is_some_and(|t| t.has_key && t.url == self.address());
            let r = Field::new("Clave de transmisión")
                .hint(if saved { "Guardada. Escribe otra para cambiarla" } else { "" })
                .help(if other { "Se guarda en el servidor y no se vuelve a mostrar." } else { p.help })
                .secret()
                .show(ui, &mut self.key);
            touched |= r.changed();
            enter = r.lost_focus() && ui.input(|i| i.key_pressed(egui::Key::Enter));
        }
        if touched {
            self.wrong.clear();
        }
        enter
    }

    fn address(&self) -> &str {
        if self.platform == OTHER {
            self.url.trim()
        } else {
            PLATFORMS[self.platform].url
        }
    }

    fn save(&mut self, cx: &mut Cx, n: &Nodo) {
        let mut first = None;
        let own = self.old.as_ref().is_none_or(|t| t.own);
        let (url, key) = (self.address().to_owned(), self.key.trim().to_owned());
        let name = match self.name.trim() {
            "" if self.platform != OTHER => PLATFORMS[self.platform].name,
            x => x,
        }
        .to_owned();
        if own && self.old.as_ref().is_none_or(|t| t.name != name || t.url != url || !key.is_empty()) {
            let kept = self.old.as_ref().is_some_and(|t| t.has_key && t.url == url);
            let bad = problem(&name, &url, &key, self.old.as_ref()).or((self.platform != OTHER && key.is_empty() && !kept).then_some("Pega la clave de transmisión."));
            if let Some(p) = bad {
                self.tab = if self.old.is_some() { "Servidor" } else { WITH_KEY };
                self.wrong = p.into();
                return;
            }
            let mut v = json!({ "do": "nodoServer", "id": self.old.as_ref().map_or("", |t| &t.id), "text": name, "more": url });
            if n.edit {
                v["kind"] = json!(PLATFORMS[self.platform].id);
            }
            if self.old.is_none() || !key.is_empty() {
                v["key"] = json!(key);
            }
            first = Some(v);
        }
        let mut then = None;
        if let Some(t) = &self.old {
            let mut c = json!({ "id": t.id });
            if t.title != self.title {
                c["title"] = json!(self.title.trim());
            }
            if t.quality != self.quality {
                match &self.quality {
                    Some(q) => c["quality"] = json!(q),
                    None => c["same"] = json!(true),
                }
            }
            if c.as_object().is_some_and(|c| c.len() > 1) {
                then = Some(json!({ "do": "nodoSet", "nodo": { "targets": [c] } }));
            }
        }
        if first.is_some() {
            self.next = then.take();
        }
        match first.or(then) {
            Some(v) => self.send(cx, v),
            None => self.over = true,
        }
    }
}

pub fn is_srt(url: &str) -> bool {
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
