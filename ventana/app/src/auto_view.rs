//! What the studio does by itself: it changes cameras, is a channel all day and puts ads.
use egui::{Context, Ui};
use reelstore_ui::{ask, body, bold, card, flow, grid, muted, row, rows, semibold, slider, small, tabs, toggle_row, Button, Field, Icon, Kind};
use serde_json::{json, Value};

use crate::app::App;
use crate::auto_bar;
use crate::cx::Cx;
use crate::designs::new_id;
use crate::graphic_editor::pick;
use crate::model::{Auto, AutoCameras, Block, Entry, Playlist, State, Take, Voice};
use crate::pieces::{page, range, title};

const WAYS: [(&str, &str); 3] = [("", "Con el tiempo de cada una"), ("beat", "Con la música"), ("voice", "Según quién habla")];
const DAYS: [(i64, &str, &str); 7] =
    [(1, "Lunes", "L"), (2, "Martes", "M"), (3, "Miércoles", "X"), (4, "Jueves", "J"), (5, "Viernes", "V"), (6, "Sábado", "S"), (0, "Domingo", "D")];
const TIMES: [i64; 31] = [1, 2, 3, 4, 5, 6, 7, 8, 10, 12, 15, 20, 25, 30, 40, 50, 60, 90, 120, 180, 300, 600, 900, 1200, 1800, 2700, 3600, 5400, 7200, 10800, 14400];

/// Where the files that are chosen go.
#[derive(Clone)]
enum To {
    List(String),
    Ads,
}

#[derive(Default)]
pub struct AutoView {
    a: Auto,
    open: bool,
    /// When what was changed was changed for the last time: it is kept by itself a moment later.
    changed: Option<f64>,
    /// Until when what the studio says waits: it may be from before.
    wait: f64,
    list: String,
    /// The hour that is being written, and where.
    hour: Option<(usize, String)>,
    removing: bool,
    tab: &'static str,
}

/// A time as it is said: 8 s, 2 min, 1 h 30 min.
fn lasts(v: i64) -> String {
    let (h, m, s) = (v / 3600, v / 60 % 60, v % 60);
    let mut out = Vec::new();
    if h > 0 {
        out.push(format!("{h} h"));
    }
    if m > 0 {
        out.push(format!("{m} min"));
    }
    if s > 0 || out.is_empty() {
        out.push(format!("{s} s"));
    }
    out.join(" ")
}

/// An hour as it was typed, tidied: 8, 8:5, 0830 and 20:00 are all right.
fn hour(text: &str) -> Option<String> {
    let text = text.trim();
    if !text.is_ascii() {
        return None;
    }
    let (h, m) = match text.find([':', '.', ' ']) {
        Some(i) => (&text[..i], &text[i + 1..]),
        None if text.len() > 2 => text.split_at(text.len().min(4) - 2),
        None => (text, "0"),
    };
    let read = |t: &str| (matches!(t.len(), 1 | 2) && t.bytes().all(|b| b.is_ascii_digit())).then(|| t.parse::<u32>().ok()).flatten();
    let (h, m) = (read(h)?, read(m)?);
    (h < 24 && m < 60).then(|| format!("{h:02}:{m:02}"))
}

fn is_video(e: &Entry) -> bool {
    let end = e.file.rsplit('.').next().unwrap_or_default().to_lowercase();
    e.file.contains('.') && ["mp4", "webm", "mov", "mkv", "avi", "ts", "m4v"].contains(&end.as_str())
}

fn entry_of(file: &str) -> Entry {
    let name = file.rsplit(['\\', '/']).next().unwrap_or(file);
    let name = name.rsplit_once('.').map_or(name, |n| n.0);
    Entry { file: file.into(), name: name.into(), seconds: 8, ..Entry::default() }
}

/// Files of this computer, for a list or for the ads.
fn files(cx: &mut Cx, to: To) {
    cx.link.then(json!({ "do": "pick", "kind": "list" }), move |app: &mut App, v| {
        let new: Vec<Entry> = v.get("paths").and_then(Value::as_array).map(|p| p.iter().filter_map(Value::as_str).map(entry_of).collect()).unwrap_or_default();
        let v = &mut app.auto;
        if new.is_empty() || !v.open {
            return;
        }
        match &to {
            To::Ads => v.a.ads.items.extend(new),
            To::List(id) => match v.a.channel.lists.iter_mut().find(|l| l.id == *id) {
                Some(l) => l.items.extend(new),
                None => return,
            },
        }
        v.changed = Some(0.0);
    });
}

/// The buttons of the scenes, to be added with a touch.
fn takes(ui: &mut Ui, label: &str, all: &[&Take]) -> Option<String> {
    let mut picked = None;
    ui.label(body(label).font(semibold(14.0)));
    flow(ui, |ui| {
        for t in all {
            if Button::secondary(&t.name).name(&format!("Agregar {}", t.name)).clicked(ui) {
                picked = Some(t.id.clone());
            }
        }
    });
    picked
}

/// What goes on air, in its order.
fn entries(ui: &mut Ui, s: &State, list: &mut Vec<Entry>, most: i64, open: bool) {
    let n = list.len();
    let mut order = None;
    rows(ui, list.iter_mut().enumerate(), |ui, (i, e)| {
        let name = if e.take.is_empty() { e.name.clone() } else { s.take(&e.take).map(|t| t.name.clone()).unwrap_or_default() };
        let icon = if !e.take.is_empty() {
            Icon::Video
        } else if is_video(e) {
            Icon::Film
        } else {
            Icon::Image
        };
        row(
            ui,
            |ui| {
                ui.spacing_mut().item_spacing.x = 0.0;
                for (icon, says, by, on) in [(Icon::Trash2, "Quitar", 0, true), (Icon::ArrowDown, "Bajar", 1, i + 1 < n), (Icon::ArrowUp, "Subir", -1, i > 0)] {
                    if Button::icon_only(icon, &format!("{says} {name}")).enabled(on).clicked(ui) {
                        order = Some((i, by));
                    }
                }
            },
            |ui| {
                ui.label(muted(format!("{}", i + 1)));
                reelstore_ui::icons::show(ui, icon, 18.0, reelstore_ui::look().muted);
                ui.add(egui::Label::new(body(&name)).wrap()).on_hover_text(if e.file.is_empty() { &name } else { &e.file });
            },
        );
        if is_video(e) {
            ui.label(small("Lo que dura el video"));
            return;
        }
        if open && !e.take.is_empty() {
            let mut until = e.seconds == 0;
            if toggle_row(ui, "Hasta el próximo horario", None, &mut until).changed() {
                e.seconds = if until { 0 } else { 600 };
            }
        }
        if e.seconds > 0 {
            // Near the beginning each step is a second.
            let last = TIMES.iter().rposition(|t| *t <= most).unwrap_or(0);
            let near = (0..=last).min_by_key(|t| (TIMES[*t] - e.seconds).abs()).unwrap_or(0);
            let at = |v: f32| TIMES[(v.round() as usize).min(last)];
            let id = ui.make_persistent_id("time");
            let now = e.seconds;
            let says = |v: f32| lasts(if v.round() as usize == near { now } else { at(v) });
            if let Some((v, _)) = slider(id, &format!("Tiempo de {name}"), near as f32, 0.0, last as f32).step(1.0).labeled(ui, says) {
                if v.round() as usize != near {
                    e.seconds = at(v);
                }
            }
        }
    });
    match order {
        Some((i, 0)) => {
            list.remove(i);
        }
        Some((i, by)) => list.swap(i, (i as i32 + by) as usize),
        None => {}
    }
}

impl AutoView {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let now = ui.input(|i| i.time);
        if !self.open {
            *self = AutoView { a: cx.s.auto.clone(), open: true, list: cx.s.auto.channel.list.clone(), tab: self.tab, ..AutoView::default() };
        } else if self.changed.is_none() && (now > self.wait || self.a == cx.s.auto) {
            self.a = cx.s.auto.clone(); // it may have been changed from the phone
        }
        let before = self.a.clone();
        page(ui, 1024.0, |ui| {
            ui.label(body("Automático").font(bold(20.0)));
            auto_bar::show(ui, cx, false);
            let open = tabs(ui, &["Cámaras", "Canal", "Horarios", "Publicidad"], &mut self.tab);
            card(ui, |ui| match open {
                "Canal" => self.channel(ui, cx),
                "Horarios" => self.blocks(ui),
                "Publicidad" => self.ads(ui, cx),
                _ => self.cameras(ui, cx),
            });
        });
        if self.a != before {
            self.changed = Some(now);
        }
        if let Some(at) = self.changed {
            if now - at > 0.3 && !ui.input(|i| i.pointer.any_down()) {
                self.send(cx, now);
            } else {
                ui.ctx().request_repaint_after_secs(0.1);
            }
        }
    }

    fn send(&mut self, cx: &mut Cx, now: f64) {
        if self.a.channel.lists.iter().all(|l| !l.name.trim().is_empty()) {
            self.changed = None;
            self.wait = now + 2.0;
            cx.act(json!({ "do": "setAuto", "auto": self.a }));
        }
    }

    /// Another screen is seen now: nothing that was changed is lost.
    pub fn leave(&mut self, cx: &mut Cx) {
        if self.changed.is_some() {
            self.send(cx, 0.0);
        }
        *self = AutoView { tab: self.tab, ..AutoView::default() };
    }

    fn cameras(&mut self, ui: &mut Ui, cx: &mut Cx) {
        ui.spacing_mut().item_spacing.y = 14.0;
        let s = cx.s;
        let c = &mut self.a.cameras;
        title(
            ui,
            "Cambio de cámaras",
            "Pasa de una escena a otra: con el tiempo de cada una, con la música o según quién habla. Se salta las que no tengan imagen. Si cambias a mano, se detiene hasta que le digas que siga.",
            None,
        );
        if let Some(w) = pick(ui, "Cuándo cambia", &WAYS, &c.way) {
            c.way = w.into();
        }
        if !c.way.is_empty() {
            range(ui, "Cada cámara se queda al menos", &mut c.least_sec, 1, 30, 1, |v| format!("{v} s"));
        }
        if c.way == "voice" {
            voices(ui, s, c);
            return;
        }
        entries(ui, s, &mut c.steps, 600, false);
        let all: Vec<&Take> = s.takes.iter().filter(|t| t.kind != "wait").collect();
        if let Some(take) = takes(ui, if c.steps.is_empty() { "Toca las escenas en el orden en que van a salir" } else { "Agrega otra" }, &all) {
            c.steps.push(Entry { take, seconds: 8, ..Entry::default() });
        }
        if !c.steps.is_empty() {
            toggle_row(ui, "En orden al azar", None, &mut c.random);
            toggle_row(ui, "Cortar en vez de fundir", None, &mut c.cut);
        }
    }

    fn channel(&mut self, ui: &mut Ui, cx: &mut Cx) {
        ui.spacing_mut().item_spacing.y = 14.0;
        let s = cx.s;
        title(ui, "Canal", "Pasa listas de videos, imágenes y escenas todo el día, cada una a su hora. Los archivos se usan desde su carpeta: no los muevas ni los borres.", None);
        let c = &mut self.a.channel;
        flow(ui, |ui| {
            let here = c.lists.iter().find(|l| l.id == self.list).or(c.lists.first()).map(|l| l.id.clone());
            for l in &c.lists {
                let on = here.as_ref() == Some(&l.id);
                if Button::new(if l.name.is_empty() { "Sin nombre" } else { &l.name }).kind(if on { Kind::Lit } else { Kind::Secondary }).selected(on).clicked(ui) {
                    self.list = l.id.clone();
                }
            }
            if Button::ghost("Nueva lista").icon(Icon::Plus).clicked(ui) {
                let l = Playlist { id: new_id(), name: format!("Lista {}", c.lists.len() + 1), ..Playlist::default() };
                self.list = l.id.clone();
                if c.list.is_empty() {
                    c.list = l.id.clone();
                }
                c.lists.push(l);
            }
        });
        if !c.lists.iter().any(|l| l.id == self.list) {
            self.list = c.lists.first().map(|l| l.id.clone()).unwrap_or_default();
        }
        let Some(l) = c.lists.iter_mut().find(|l| l.id == self.list) else {
            ui.label(muted("Una lista son los videos, imágenes y escenas que pasan uno tras otro. Crea la primera."));
            return;
        };
        ui.push_id(&l.id, |ui| {
            Field::new("Nombre de la lista").error(l.name.trim().is_empty().then_some("Ponle un nombre para guardarla.")).show(ui, &mut l.name);
            if l.items.is_empty() {
                ui.label(muted("Está vacía. Agrega videos, imágenes o escenas: pasan en orden y vuelven a empezar."));
            }
            entries(ui, s, &mut l.items, 14400, true);
            flow(ui, |ui| {
                if Button::secondary("Agregar videos e imágenes").icon(Icon::Film).clicked(ui) {
                    files(cx, To::List(l.id.clone()));
                }
                if Button::ghost("Borrar lista").icon(Icon::Trash2).clicked(ui) {
                    self.removing = true;
                }
            });
            if let Some(take) = takes(ui, "O agrega una escena, para salir en vivo", &s.takes.iter().collect::<Vec<_>>()) {
                l.items.push(Entry { take, seconds: 600, ..Entry::default() });
            }
            toggle_row(ui, "En orden al azar", None, &mut l.random);
        });
        toggle_row(ui, "Fundir entre uno y otro", None, &mut c.fade);
    }

    fn blocks(&mut self, ui: &mut Ui) {
        ui.spacing_mut().item_spacing.y = 14.0;
        title(ui, "Horarios", "A qué hora pasa cada lista del canal.", None);
        let c = &mut self.a.channel;
        if c.lists.is_empty() {
            ui.label(muted("Todavía no hay listas. Crea la primera en «Canal» y vuelve aquí para darle su hora."));
            return;
        }
        if !c.lists.iter().any(|l| l.id == self.list) {
            self.list = c.lists[0].id.clone();
        }
        if c.blocks.is_empty() {
            let all_day = c.lists.iter().find(|l| l.id == c.list).map_or("", |l| &l.name);
            ui.label(muted(format!("Sin horarios, pasa todo el día «{all_day}».")));
            if c.lists.len() > 1 {
                let names: Vec<(&str, &str)> = c.lists.iter().map(|l| (l.id.as_str(), l.name.as_str())).collect();
                if let Some(id) = pick(ui, "Lista de todo el día", &names, &c.list) {
                    c.list = id.to_owned();
                }
            }
        } else {
            ui.label(muted("Cada lista empieza a su hora y sigue hasta el próximo horario. La hora es la de esta computadora."));
        }
        let mut names: Vec<(String, String)> = c.lists.iter().map(|l| (l.id.clone(), l.name.clone())).collect();
        names.push((String::new(), "Nada, pantalla de espera".into()));
        let mut drop = None;
        let mut sort = false;
        rows(ui, c.blocks.iter_mut().enumerate(), |ui, (i, b)| {
            let says = format!("Quitar el horario de las {}", b.at);
            row(
                ui,
                |ui| {
                    if Button::icon_only(Icon::Trash2, &says).clicked(ui) {
                        drop = Some(i);
                    }
                },
                |ui| {
                    ui.scope(|ui| {
                        ui.set_max_width(120.0);
                        let mut text = self.hour.as_ref().filter(|h| h.0 == i).map_or(b.at.clone(), |h| h.1.clone());
                        let bad = hour(&text).is_none();
                        let r = Field::new("Hora").hint("20:00").error(bad.then_some("Como 20:00")).show(ui, &mut text);
                        if r.changed() {
                            self.hour = Some((i, text.clone()));
                        }
                        if r.lost_focus() {
                            if let Some(h) = hour(&text) {
                                b.at = h;
                                sort = true;
                            }
                            self.hour = None;
                        }
                    });
                },
            );
            ui.label(body("Días").font(semibold(14.0)));
            flow(ui, |ui| {
                ui.spacing_mut().item_spacing.x = 4.0;
                for (d, name, short) in DAYS {
                    let on = b.days.contains(&d);
                    let r = Button::new(short).name(name).tip(name).min_width(42.0).kind(if on { Kind::Primary } else { Kind::Secondary }).selected(on);
                    if r.enabled(!on || b.days.len() > 1).clicked(ui) {
                        if on {
                            b.days.retain(|x| *x != d);
                        } else {
                            b.days.push(d);
                        }
                    }
                }
            });
            let all: Vec<(&str, &str)> = names.iter().map(|n| (n.0.as_str(), n.1.as_str())).collect();
            if let Some(l) = pick(ui, "Pasa", &all, &b.list) {
                b.list = l.to_owned();
            }
        });
        if let Some(i) = drop {
            c.blocks.remove(i);
            self.hour = None;
        }
        if Button::secondary("Agregar horario").icon(Icon::Plus).clicked(ui) {
            let last = c.blocks.last();
            let next = last.and_then(|b| b.at.get(..2)?.parse::<u32>().ok()).map_or("08:00".into(), |h| format!("{:02}:00", (h + 1) % 24));
            c.blocks.push(Block { days: last.map_or((0..7).collect(), |b| b.days.clone()), at: next, list: self.list.clone() });
            sort = true;
        }
        if sort {
            c.blocks.sort_by(|a, b| a.at.cmp(&b.at));
        }
        if !c.blocks.is_empty() {
            toggle_row(ui, "Empezar a la hora en punto", Some(if c.exact { "Corta lo que esté pasando." } else { "Espera a que termine lo que está pasando." }), &mut c.exact);
        }
    }

    fn ads(&mut self, ui: &mut Ui, cx: &mut Cx) {
        ui.spacing_mut().item_spacing.y = 14.0;
        title(ui, "Publicidad", "Con el botón «Publicidad» interrumpe lo que esté al aire y al terminar vuelve a donde iba. En el canal también puede salir sola.", None);
        let ads = &mut self.a.ads;
        entries(ui, cx.s, &mut ads.items, 120, false);
        if Button::secondary("Agregar anuncios").icon(Icon::Film).clicked(ui) {
            files(cx, To::Ads);
        }
        if ads.items.is_empty() {
            return;
        }
        grid(ui, 2, 260.0, 20.0, |ui, i| {
            if i == 0 {
                range(ui, "Anuncios en cada pausa", &mut ads.count, 1, 20, 1, |v| v.to_string());
            } else {
                range(ui, "En el canal, sola", &mut ads.every_min, 0, 120, 1, |v| if v == 0 { "No, solo con el botón".into() } else { format!("Cada {v} min") });
            }
        });
    }

    pub fn dialogs(&mut self, ctx: &Context) {
        if !self.removing {
            return;
        }
        let c = &mut self.a.channel;
        // It may have been taken away from another place.
        let Some(name) = c.lists.iter().find(|l| l.id == self.list).map(|l| l.name.clone()) else {
            self.removing = false;
            return;
        };
        let Some(yes) = ask(ctx, &format!("¿Borrar «{name}»?"), "También se quitan sus horarios. Tus archivos no se tocan.", "Borrar", true) else { return };
        self.removing = false;
        if yes {
            c.lists.retain(|l| l.id != self.list);
            c.blocks.retain(|b| b.list != self.list);
            if c.list == self.list {
                c.list = c.lists.first().map(|l| l.id.clone()).unwrap_or_default();
            }
            self.changed = Some(0.0);
        }
    }
}

/// Which camera shows who speaks in each microphone.
fn voices(ui: &mut Ui, s: &State, c: &mut AutoCameras) {
    let mut all: Vec<(&str, &str)> = s.takes.iter().filter(|t| t.kind != "wait").map(|t| (t.id.as_str(), t.name.as_str())).collect();
    let mics: Vec<_> = s.mics.iter().filter(|m| !m.system).collect();
    if mics.is_empty() || all.is_empty() {
        ui.label(body("Agrega una cámara por persona, y en «Sonido» un micrófono para cada una."));
        return;
    }
    all.push(("", "Ninguna"));
    for m in mics {
        let now = c.voices.iter().find(|v| v.mic == m.id).map_or("", |v| &v.take);
        if let Some(t) = pick(ui, &format!("Cuando habla {}", m.name), &all, now) {
            c.voices.retain(|v| v.mic != m.id);
            if !t.is_empty() {
                c.voices.push(Voice { mic: m.id.clone(), take: t.into() });
            }
        }
    }
    all.pop();
    all.push(("", "La que esté"));
    if let Some(t) = pick(ui, "Cuando hablan todos, o nadie", &all, &c.wide) {
        c.wide = t.into();
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reads_the_hour_as_it_is_written() {
        for (text, want) in [("8", "08:00"), ("8:5", "08:05"), ("0830", "08:30"), ("830", "08:30"), (" 20:00 ", "20:00"), ("20.15", "20:15")] {
            assert_eq!(hour(text).as_deref(), Some(want), "{text}");
        }
        for text in ["", "24:00", "8:60", "ocho", "8:", "12345", "ñ1:00", "+8"] {
            assert_eq!(hour(text), None, "{text}");
        }
    }

    #[test]
    fn says_how_long_it_lasts() {
        for (v, want) in [(0, "0 s"), (8, "8 s"), (120, "2 min"), (5400, "1 h 30 min"), (3605, "1 h 5 s")] {
            assert_eq!(lasts(v), want);
        }
    }

    #[test]
    fn a_file_is_an_entry_with_its_name() {
        let e = entry_of(r"C:\videos\Mi promo.v2.MP4");
        assert_eq!((e.name.as_str(), is_video(&e)), ("Mi promo.v2", true));
        assert!(!is_video(&entry_of("C:/a/mp4")));
    }
}
