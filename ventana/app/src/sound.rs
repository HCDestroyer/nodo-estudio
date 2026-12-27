//! The mixer of sound, the equipment it takes and the headphones.
use egui::{vec2, Context, CornerRadius, Frame, Margin, Ui};
use reelstore_ui::{ask, body, card, heading, look, meter, muted, row, rows, slider, small, spinner, tabs, toggle_row, Button, Dialog, Icon, Kind};
use serde_json::{json, Value};

use crate::cx::{Cx, AMBER};
use crate::model::{Device, Devices, Mic, State, Take};

/// The takes that can bring sound of their own.
pub const WITH_SOUND: [&str; 6] = ["camera", "phone", "window", "video", "web", "stream"];

#[derive(Default)]
pub struct Sound {
    sent: f64,
    leaving: Option<(String, String, bool)>,
    /// The equipment dialog is open.
    pub choosing: bool,
    ears: Option<Ears>,
    pub found: Option<Devices>,
    asked: bool,
    tab: &'static str,
}

/// What the headphones are asked for: only to choose them, or to listen to one sound as soon as they are chosen.
struct Ears {
    hear: Option<String>,
}

enum Channel<'a> {
    Mic(&'a Mic),
    Take(&'a Take),
}

impl Channel<'_> {
    fn id(&self) -> &str {
        match self {
            Channel::Mic(m) => &m.id,
            Channel::Take(t) => &t.id,
        }
    }

    fn name(&self) -> &str {
        match self {
            Channel::Mic(m) => &m.name,
            Channel::Take(t) => &t.name,
        }
    }

    /// Volume, silence and whether it is heard in the headphones.
    fn how(&self) -> (i64, bool, bool) {
        match self {
            Channel::Mic(m) => (m.volume, m.muted, m.listen),
            Channel::Take(t) => (t.volume, t.muted, t.listen),
        }
    }

    fn with(&self, volume: i64, muted: bool) -> Value {
        match self {
            Channel::Mic(m) => json!({ "do": "changeMic", "mic": Mic { volume, muted, ..(*m).clone() } }),
            Channel::Take(t) => json!({ "do": "changeTake", "take": Take { volume, muted, ..(*t).clone() } }),
        }
    }
}

/// A line in a dialog: something and its button at the right.
fn one(ui: &mut Ui, name: &str, note: &str, button: &str, says: &str) -> bool {
    let mut pressed = false;
    row(
        ui,
        |ui| pressed = Button::secondary(button).name(says).small().clicked(ui),
        |ui| {
            ui.vertical(|ui| {
                ui.spacing_mut().item_spacing.y = 1.0;
                ui.label(body(name));
                if !note.is_empty() {
                    ui.label(small(note));
                }
            });
        },
    );
    pressed
}

fn searching(ui: &mut Ui) {
    ui.horizontal(|ui| {
        spinner(ui, 18.0);
        ui.label(body("Buscando equipos"));
    });
}

impl Sound {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let s = cx.s;
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 14.0;
            let mut buttons = |ui: &mut Ui| {
                if Button::secondary("Elegir sonido").clicked(ui) {
                    self.open(cx);
                }
                let on = !s.ears.device.is_empty() && (s.ears.program || s.mics.iter().any(|m| m.listen) || s.takes.iter().any(|t| t.listen));
                let mut b = Button::secondary("Audífonos").icon(Icon::Headphones).selected(on);
                if on {
                    b = b.colors(look().default, look().accent);
                }
                if b.clicked(ui) {
                    self.open_ears(cx, None);
                }
            };
            if ui.available_width() > 340.0 {
                row(ui, buttons, |ui| ui.label(heading("Sonido")));
            } else {
                ui.label(heading("Sonido"));
                reelstore_ui::flow(ui, |ui| buttons(ui));
            }
            if s.ears_held {
                Frame::new().fill(look().warning_soft).corner_radius(CornerRadius::same(12)).inner_margin(Margin::same(12)).show(ui, |ui| {
                    ui.label(body("En los audífonos no se oye nada: «Lo que suena en esta computadora» ya los está tomando, y todo saldría doble al aire. Escucha en otro equipo, o quita esa entrada."));
                    if Button::secondary("Elegir otro").small().clicked(ui) {
                        self.open_ears(cx, None);
                    }
                });
            }
            let program = s.take(&s.program);
            let on_air = |id: &str| program.is_some_and(|p| p.id == id || p.parts.iter().any(|x| x == id));
            let channels: Vec<Channel> = s.mics.iter().map(Channel::Mic).chain(s.takes.iter().filter(|t| t.sound).map(Channel::Take)).collect();
            if channels.is_empty() {
                ui.label(muted("Aún no se oye nada."));
            }
            for c in &channels {
                let note = if matches!(c, Channel::Take(t) if !on_air(&t.id)) { "Se oye cuando pasa al aire" } else { "" };
                ui.push_id(c.id(), |ui| self.channel(ui, cx, c, note));
            }
        });
    }

    fn channel(&mut self, ui: &mut Ui, cx: &mut Cx, c: &Channel, note: &str) {
        let (volume, off, listen) = c.how();
        let silent = off && !listen;
        ui.vertical(|ui| {
            ui.spacing_mut().item_spacing.y = 5.0;
            row(
                ui,
                |ui| ui.label(muted(if silent { "Silenciado".into() } else { cx.meters.words(c.id()) })),
                |ui| {
                    ui.vertical(|ui| {
                        ui.spacing_mut().item_spacing.y = 0.0;
                        ui.add(egui::Label::new(body(c.name())).truncate());
                        if !note.is_empty() {
                            ui.label(small(note));
                        }
                    });
                },
            );
            meter(ui, vec2(ui.available_width(), 8.0), if silent { 0.0 } else { cx.meters.height(c.id()) });
            let moved = row(
                ui,
                |ui| {
                    ui.spacing_mut().item_spacing.x = 4.0;
                    if Button::icon_only(Icon::Trash2, &format!("Quitar {}", c.name())).height(40.0).clicked(ui) {
                        self.leaving = Some((c.id().to_owned(), c.name().to_owned(), matches!(c, Channel::Take(_))));
                    }
                    let says = format!("{} {}", if off { "Activar" } else { "Silenciar" }, c.name());
                    if Button::icon_only(if off { Icon::VolumeX } else { Icon::Volume2 }, &says)
                        .kind(if off { Kind::Lit } else { Kind::Secondary })
                        .height(40.0)
                        .selected(off)
                        .clicked(ui)
                    {
                        cx.act(c.with(volume, !off));
                    }
                    let says = format!("{} {}", if listen { "Dejar de escuchar" } else { "Escuchar" }, c.name());
                    if Button::icon_only(Icon::Headphones, &says).kind(if listen { Kind::Primary } else { Kind::Ghost }).height(40.0).selected(listen).clicked(ui) {
                        if cx.s.ears.device.is_empty() {
                            self.open_ears(cx, Some(c.id().to_owned()));
                        } else {
                            cx.act(json!({ "do": "listen", "id": c.id(), "on": !listen }));
                        }
                    }
                },
                |ui| {
                    ui.set_max_width(ui.available_width() - 6.0);
                    let id = ui.make_persistent_id("volume");
                    slider(id, &format!("Volumen: {}", c.name()), volume as f32, 0.0, 100.0).quiet().show(ui)
                },
            );
            if let Some((v, done)) = moved {
                let now = ui.input(|i| i.time);
                if done || now - self.sent > 0.08 {
                    self.sent = now;
                    cx.act(c.with(v as i64, off));
                }
            }
        });
    }

    fn look_for(&mut self, cx: &mut Cx) {
        self.found = None;
        self.asked = true;
        cx.link.then(json!({ "get": "devices" }), |app, v| app.live.sound.found = Some(serde_json::from_value(v).unwrap_or_default()));
    }

    pub fn open(&mut self, cx: &mut Cx) {
        self.choosing = true;
        self.look_for(cx);
    }

    fn open_ears(&mut self, cx: &mut Cx, hear: Option<String>) {
        self.ears = Some(Ears { hear });
        self.look_for(cx);
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        if self.choosing {
            self.equipment(ctx, cx);
        }
        if let Some(e) = self.ears.take() {
            if !self.headphones(ctx, cx, &e) {
                self.ears = Some(e);
            }
        }
        if let Some((id, name, take)) = self.leaving.clone() {
            let text = format!("{} Puedes volver a agregarlo en «Elegir sonido».", if take { "La escena se queda, pero ya no se oye." } else { "Deja de oírse en el programa." });
            if let Some(yes) = ask(ctx, &format!("Quitar el sonido de {name}"), &text, "Quitar", true) {
                self.leaving = None;
                match cx.s.take(&id) {
                    Some(t) if yes => cx.act(json!({ "do": "changeTake", "take": Take { sound: false, ..t.clone() } })),
                    None if yes => cx.act(json!({ "do": "removeMic", "id": id })),
                    _ => {}
                }
            }
        }
    }

    /// Which microphones and desks are open, and how late each one goes to match the picture.
    fn equipment(&mut self, ctx: &Context, cx: &mut Cx) {
        let s = cx.s;
        let mut done = false;
        let closed = Dialog::new("Equipos de sonido").show(
            ctx,
            |ui| done = Button::new("Listo").clicked(ui),
            |ui| {
                ui.set_min_height(300.0);
                let open = tabs(ui, &["Micrófonos", "Escenas", "Esta computadora", "En uso"], &mut self.tab);
                if open == "En uso" {
                    if s.mics.is_empty() {
                        ui.label(muted("Todavía no hay ninguno. Agrégalo en «Micrófonos»."));
                    }
                    rows(ui, &s.mics, |ui, m| {
                        row(
                            ui,
                            |ui| {
                                if Button::icon_only(Icon::Trash2, &format!("Quitar {}", m.name)).clicked(ui) {
                                    cx.act(json!({ "do": "removeMic", "id": m.id }));
                                }
                            },
                            |ui| ui.label(body(&m.name)),
                        );
                        let id = ui.make_persistent_id(("late", &m.id));
                        if let Some((v, true)) =
                            slider(id, "Atrasar, si la voz va antes que la imagen", m.delay_ms as f32, 0.0, 500.0).step(10.0).quiet().labeled(ui, |v| format!("{v} ms"))
                        {
                            cx.act(json!({ "do": "changeMic", "mic": Mic { delay_ms: v as i64, ..m.clone() } }));
                        }
                    });
                    return;
                }
                if open == "Escenas" {
                    let mute: Vec<&Take> = s.takes.iter().filter(|t| WITH_SOUND.contains(&t.kind.as_str()) && !t.sound).collect();
                    ui.label(muted(if mute.is_empty() { "No hay más escenas con sonido." } else { "El sonido de una escena se oye solo mientras está al aire." }));
                    rows(ui, mute, |ui, t| {
                        if one(ui, &t.name, "", "Agregar", &format!("Agregar el sonido de {}", t.name)) {
                            cx.act(json!({ "do": "changeTake", "take": Take { sound: true, ..t.clone() } }));
                        }
                    });
                    return;
                }
                let Some(found) = &self.found else {
                    searching(ui);
                    return;
                };
                fn free<'a>(s: &State, list: &'a [Device], system: bool) -> Vec<&'a Device> {
                    list.iter().filter(|d| !s.mics.iter().any(|m| m.device == d.id && m.system == system)).collect()
                }
                let mut add = |ui: &mut Ui, d: &Device, system: bool| {
                    if one(ui, &d.name, "", "Agregar", &format!("Agregar {}", d.name)) {
                        cx.act(json!({ "do": "addMic", "mic": { "name": if system { "Esta computadora" } else { &d.name }, "device": d.id, "system": system } }));
                    }
                };
                if open == "Micrófonos" {
                    let mics = free(s, &found.mics, false);
                    ui.label(muted(if mics.is_empty() { "No hay más micrófonos ni consolas conectados." } else { "Micrófonos y consolas conectados a esta computadora." }));
                    rows(ui, mics, |ui, d| add(ui, d, false));
                    return;
                }
                let speakers = free(s, &found.speakers, true);
                ui.label(muted(if speakers.is_empty() { "Ya está todo agregado." } else { "Lo que suena en esta computadora: música, llamadas o un video." }));
                rows(ui, speakers, |ui, d| add(ui, d, true));
            },
        );
        if closed || done {
            self.choosing = false;
        }
    }

    /// Where the person listens. Nothing here changes the program. Says whether it was closed.
    fn headphones(&mut self, ctx: &Context, cx: &mut Cx, e: &Ears) -> bool {
        let s = cx.s;
        let mut done = false;
        let closed = Dialog::new("Escuchar en los audífonos").show(
            ctx,
            |ui| done |= Button::new("Listo").clicked(ui),
            |ui| {
                ui.label(muted("Lo que escuches aquí no cambia lo que sale al aire. Usa audífonos: con bocinas, el micrófono volvería a tomar el sonido."));
                ui.label(heading("Dónde escuchar"));
                match &self.found {
                    None => searching(ui),
                    Some(found) => {
                        let mut list: Vec<&Device> = found.speakers.iter().filter(|d| d.id != "default").collect();
                        let same = |d: &Device| d.id.eq_ignore_ascii_case(&found.playing);
                        list.sort_by_key(|d| !same(d));
                        if list.is_empty() {
                            ui.label(muted("Esta computadora no tiene dónde reproducir sonido."));
                        }
                        let gone = !s.ears.device.is_empty() && !list.iter().any(|d| d.id == s.ears.device);
                        rows(ui, list, |ui, d| {
                            let note = if same(d) { "Donde suena esta computadora ahora" } else { "" };
                            if d.id == s.ears.device {
                                row(ui, |ui| ui.label(body("En uso").color(look().accent)), |ui| ui.label(body(&d.name)));
                            } else if one(ui, &d.name, note, "Elegir", &format!("Escuchar en {}", d.name)) {
                                let hear = e.hear.clone();
                                cx.link.then(json!({ "do": "setEars", "ears": { "device": d.id, "name": d.name, "program": s.ears.program } }), move |app, _| {
                                    if let Some(id) = hear {
                                        app.link.act(json!({ "do": "listen", "id": id, "on": true }));
                                        app.live.sound.ears = None;
                                    }
                                });
                            }
                        });
                        if gone {
                            ui.label(body(format!("{} no está conectado.", s.ears.name)).color(AMBER));
                        }
                    }
                }
                if !s.ears.device.is_empty() {
                    let mut all = s.ears.program;
                    if toggle_row(ui, "Escuchar todo lo que sale", Some("Los micrófonos encendidos y la escena que está al aire."), &mut all).changed() {
                        cx.act(json!({ "do": "setEars", "ears": { "device": s.ears.device, "name": s.ears.name, "program": all } }));
                    }
                    if Button::secondary("Dejar de escuchar").clicked(ui) {
                        cx.act(json!({ "do": "setEars", "ears": { "device": "", "name": "", "program": false } }));
                    }
                }
            },
        );
        closed || done
    }
}
