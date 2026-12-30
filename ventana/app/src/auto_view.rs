//! What the studio does by itself: it changes cameras, is a channel all day and puts ads.
use egui::{Context, Ui};
use reelstore_ui::{ask, body, bold, card, flow, grid, muted, row, rows, semibold, tabs, toggle_row, Button, Field, Icon, Kind};
use serde_json::{json, Value};

use crate::app::App;
use crate::auto_bar;
use crate::auto_plans::{self, entries, takes, Plan};
use crate::cx::Cx;
use crate::designs::new_id;
use crate::graphic_editor::pick;
use crate::model::{Auto, Block, Entry, Playlist};
use crate::pieces::{page, range, title};

const DAYS: [(i64, &str, &str); 7] =
    [(1, "Lunes", "L"), (2, "Martes", "M"), (3, "Miércoles", "X"), (4, "Jueves", "J"), (5, "Viernes", "V"), (6, "Sábado", "S"), (0, "Domingo", "D")];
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
            reelstore_ui::flow(ui, |ui| auto_bar::others(ui, cx));
            let open = tabs(ui, &["Escenas", "ATEM", "Combinado", "Canal", "Horarios", "Publicidad"], &mut self.tab);
            card(ui, |ui| match open {
                "ATEM" => auto_plans::show(ui, cx, Plan::Mixer, &mut self.a.mixer),
                "Combinado" => auto_plans::show(ui, cx, Plan::Both, &mut self.a.both),
                "Canal" => self.channel(ui, cx),
                "Horarios" => self.blocks(ui),
                "Publicidad" => self.ads(ui, cx),
                _ => auto_plans::show(ui, cx, Plan::Scenes, &mut self.a.cameras),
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
            entries(ui, s, &mut l.items, 14400, true, true);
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
        entries(ui, cx.s, &mut ads.items, 120, false, true);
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

#[cfg(test)]
mod tests {
    use super::*;
    use crate::auto_plans::is_video;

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
    fn a_file_is_an_entry_with_its_name() {
        let e = entry_of(r"C:\videos\Mi promo.v2.MP4");
        assert_eq!((e.name.as_str(), is_video(&e)), ("Mi promo.v2", true));
        assert!(!is_video(&entry_of("C:/a/mp4")));
    }
}
