//! The groups of the scenes: which there are, their colours, and where a scene is put.
use egui::{Color32, Context, Ui};
use reelstore_ui::{body, flow, look, muted, row, rows, semibold, small, Button, Dialog, Field, Icon, Kind};
use serde_json::{json, Value};

use crate::cx::Cx;
use crate::model::{Group, State};
use crate::pieces::{swatch, COLORS};

/// The colour of a group, if it has one.
pub fn painted(g: &Group) -> Option<Color32> {
    crate::scenes::ink(&g.color)
}

fn change(list: impl Iterator<Item = (String, String, String)>) -> Value {
    json!({ "do": "groups", "groups": list.map(|(name, color, was)| json!({ "name": name, "color": color, "was": was })).collect::<Vec<_>>() })
}

/// What to ask for so that a group takes the place of another one; nothing when it is already there.
pub fn reorder(all: &[Group], name: &str, to: usize) -> Option<Value> {
    let from = all.iter().position(|g| g.name == name)?;
    let mut next: Vec<&Group> = all.iter().collect();
    let g = next.remove(from);
    next.insert(to.min(next.len()), g);
    (from != to).then(|| change(next.into_iter().map(|g| (g.name.clone(), g.color.clone(), g.name.clone()))))
}

/// In which group some scenes are put.
pub struct GroupPick {
    ids: Vec<String>,
    name: String,
}

impl GroupPick {
    pub fn new(ids: Vec<String>) -> Self {
        GroupPick { ids, name: String::new() }
    }

    /// Says when it is over, and whether they were put somewhere.
    pub fn show(&mut self, ctx: &Context, cx: &mut Cx) -> Option<bool> {
        let s = cx.s;
        let now = self.ids.first().and_then(|id| s.take(id)).map_or("", |t| t.group.as_str());
        let mut to: Option<String> = None;
        let name = self.name.trim().to_owned();
        let (mut new, mut typed) = (false, false);
        let closed = Dialog::new("Poner en un grupo").width(460.0).show(
            ctx,
            |ui| new = Button::new("Crear grupo").enabled(!name.is_empty()).clicked(ui),
            |ui| {
                ui.label(muted(match self.ids.len() {
                    1 => "Dónde va esta escena.".to_owned(),
                    n => format!("Dónde van estas {n} escenas."),
                }));
                flow(ui, |ui| {
                    for g in &s.groups {
                        let on = g.name == now;
                        if Button::new(&g.name).kind(if on { Kind::Lit } else { Kind::Secondary }).selected(on).clicked(ui) {
                            to = Some(g.name.clone());
                        }
                    }
                    if !now.is_empty() && Button::ghost("Sin grupo").clicked(ui) {
                        to = Some(String::new());
                    }
                });
                let r = Field::new("Grupo nuevo").hint("Cámaras").limit(40).show(ui, &mut self.name);
                typed = r.lost_focus() && !name.is_empty() && ui.input(|i| i.key_pressed(egui::Key::Enter));
            },
        );
        if new || typed {
            to = Some(name);
        }
        if let Some(text) = to {
            cx.act(json!({ "do": "gather", "ids": self.ids, "text": text }));
            return Some(true);
        }
        closed.then_some(false)
    }
}

struct Line {
    id: u64,
    name: String,
    color: String,
    was: String,
}

/// The list of the groups, to change it.
pub struct Groups {
    list: Vec<Line>,
    next: u64,
}

impl Groups {
    pub fn new(s: &State) -> Self {
        let mut g = Groups { list: Vec::new(), next: 0 };
        for x in &s.groups {
            g.add(&x.name, &x.color, &x.name);
        }
        if g.list.is_empty() {
            g.add("", COLORS[7], "");
        }
        g
    }

    fn add(&mut self, name: &str, color: &str, was: &str) {
        self.next += 1;
        self.list.push(Line { id: self.next, name: name.into(), color: color.into(), was: was.into() });
    }

    fn wrong(&self, i: usize) -> Option<&'static str> {
        let name = self.list[i].name.trim();
        if name.is_empty() {
            return Some("Ponle un nombre.");
        }
        self.list[..i].iter().any(|o| o.name.trim() == name).then_some("Ya hay uno que se llama así.")
    }

    fn line(&mut self, ui: &mut Ui, i: usize) -> Option<i32> {
        let n = self.list.len();
        let wrong = self.wrong(i);
        let g = &mut self.list[i];
        let name = g.name.clone();
        let mut order = None;
        ui.push_id(g.id, |ui| {
            row(
                ui,
                |ui| {
                    ui.spacing_mut().item_spacing.x = 0.0;
                    for (icon, says, by, on) in [(Icon::Trash2, "Quitar", 0, true), (Icon::ArrowDown, "Bajar", 1, i + 1 < n), (Icon::ArrowUp, "Subir", -1, i > 0)] {
                        if Button::icon_only(icon, &format!("{says} {name}")).enabled(on).clicked(ui) {
                            order = Some(by);
                        }
                    }
                },
                |ui| Field::new(&format!("Nombre del grupo {}", i + 1)).bare().hint("Cámaras").limit(40).show(ui, &mut g.name),
            );
            if let Some(w) = wrong {
                ui.label(small(w).color(crate::cx::AMBER));
            }
            flow(ui, |ui| {
                ui.spacing_mut().item_spacing.x = 4.0;
                for c in COLORS {
                    if swatch(ui, c, g.color.eq_ignore_ascii_case(c), &format!("Color {c} para {}", g.name)).clicked() {
                        g.color = if g.color.eq_ignore_ascii_case(c) { String::new() } else { c.into() };
                    }
                }
            });
        });
        order
    }

    /// Says when it is over.
    pub fn show(&mut self, ctx: &Context, cx: &mut Cx) -> bool {
        let fine = (0..self.list.len()).all(|i| self.wrong(i).is_none());
        let (mut save, mut leave) = (false, false);
        let closed = Dialog::new("Grupos de escenas").width(560.0).show(
            ctx,
            |ui| {
                save = Button::new("Guardar").enabled(fine).clicked(ui);
                leave = Button::ghost("Cancelar").clicked(ui);
            },
            |ui| {
                ui.label(muted("Cada grupo es una pestaña encima de las escenas. Para meter una escena, arrástrala hasta su pestaña. Al quitar un grupo, sus escenas se quedan."));
                let mut order = None;
                rows(ui, 0..self.list.len(), |ui, i| {
                    if let Some(by) = self.line(ui, i) {
                        order = Some((i, by));
                    }
                });
                match order {
                    Some((i, 0)) => {
                        self.list.remove(i);
                    }
                    Some((i, by)) => self.list.swap(i, (i as i32 + by) as usize),
                    None => {}
                }
                if self.list.is_empty() {
                    ui.label(body("Sin grupos: todas las escenas van juntas.").font(semibold(14.0)).color(look().muted));
                }
                if self.list.len() < 20 && Button::secondary("Agregar grupo").icon(Icon::Plus).clicked(ui) {
                    let color = COLORS.iter().rev().skip(1).find(|c| !self.list.iter().any(|g| g.color.eq_ignore_ascii_case(c))).copied().unwrap_or("");
                    self.add("", color, "");
                }
            },
        );
        if save {
            cx.act(change(self.list.iter().map(|g| (g.name.trim().to_owned(), g.color.clone(), g.was.clone()))));
        }
        save || leave || closed
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_group_takes_the_place_of_another() {
        let all: Vec<Group> = ["a", "b", "c"].map(|n| Group { name: n.into(), color: String::new() }).into();
        let names = |v: Value| v["groups"].as_array().unwrap().iter().map(|g| g["name"].as_str().unwrap().to_owned()).collect::<String>();
        assert_eq!(names(reorder(&all, "a", 2).unwrap()), "bca");
        assert_eq!(names(reorder(&all, "c", 0).unwrap()), "cab");
        assert_eq!(reorder(&all, "b", 1), None);
        assert_eq!(reorder(&all, "x", 1), None);
    }
}
