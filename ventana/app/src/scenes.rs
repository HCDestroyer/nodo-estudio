//! The scenes: their pictures, their order and their groups. They are moved with the hand, one or several at the same time.
use egui::{pos2, vec2, Color32, Context, CornerRadius, Id, Key, LayerId, Order, Pos2, Rect, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{body, context_menu, fit, flow, font, grid_fixed, icons, look, muted, row, semibold, Button, Field, Icon, Kind};
use serde_json::json;

use crate::cx::{colour, Cx, Twice, AIR, AIR_TEXT, TILE_BACK};
use crate::groups::{painted, reorder, GroupPick, Groups};
use crate::model::{State, Take};
use crate::monitors;
use crate::take_editor::TakeEditor;
use crate::words::plain;

/// Where what is being moved would fall.
#[derive(Clone, Debug, PartialEq)]
enum Drop {
    /// Next to a scene, before or after it.
    By(String, bool),
    /// In a group. Empty is out of all.
    Group(String),
}

#[derive(Default)]
struct Drag {
    ids: Vec<String>,
    to: Option<Drop>,
}

#[derive(Default)]
pub struct Scenes {
    group: String,
    words: String,
    twice: Twice,
    drag: Option<Drag>,
    /// A group that is being moved among the others, and where it would be.
    tab: Option<(String, usize)>,
    choosing: bool,
    chosen: Vec<String>,
    pick: Option<GroupPick>,
    groups: Option<Groups>,
}

const ROUND: CornerRadius = CornerRadius { nw: 10, ne: 10, sw: 0, se: 0 };

/// The order after some of them are put next to another one. They go together, as they were.
fn moved(all: &[&str], ids: &[String], by: &str, after: bool) -> Vec<String> {
    let goes = |id: &str| ids.iter().any(|x| x == id);
    let mut rest: Vec<String> = all.iter().filter(|id| !goes(id)).map(|id| (*id).to_owned()).collect();
    let block: Vec<String> = all.iter().filter(|id| goes(id)).map(|id| (*id).to_owned()).collect();
    // Dropped over one of themselves, they stay next to the one that comes before it.
    let at = match rest.iter().position(|id| id == by) {
        Some(i) => i + usize::from(after),
        None => {
            let own = all.iter().position(|id| *id == by).unwrap_or(all.len());
            all[..own].iter().filter(|id| !goes(id)).count()
        }
    };
    rest.splice(at..at, block);
    rest
}

/// How far a point is from a rectangle; nothing inside it.
fn far(r: Rect, p: Pos2) -> f32 {
    r.distance_sq_to_pos(p)
}

impl Scenes {
    /// The scenes that are seen, with their place among all.
    fn seen<'a>(&self, s: &'a State) -> Vec<(usize, &'a Take)> {
        let group = if s.groups.iter().any(|g| g.name == self.group) { self.group.as_str() } else { "" };
        let words = plain(self.words.trim());
        s.takes
            .iter()
            .enumerate()
            .filter(|(_, t)| (group.is_empty() || t.group == group) && (words.is_empty() || plain(&format!("{} {}", t.name, t.group)).contains(&words)))
            .collect()
    }

    /// The one that a number of the keyboard prepares.
    pub fn nth<'a>(&self, s: &'a State, n: usize) -> Option<&'a Take> {
        self.seen(s).get(n).map(|x| x.1)
    }

    fn order(&self, cx: &mut Cx, ids: &[String], by: &str, after: bool) {
        let all: Vec<&str> = cx.s.takes.iter().map(|t| t.id.as_str()).collect();
        let next = moved(&all, ids, by, after);
        if next != all {
            cx.act(json!({ "do": "order", "ids": next }));
        }
    }

    /// Draws them. Gives the settings of the one for which they were asked.
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, tile: f32) -> Option<TakeEditor> {
        let s = cx.s;
        if !s.groups.iter().any(|g| g.name == self.group) {
            self.group.clear();
        }
        self.chosen.retain(|id| s.take(id).is_some());
        let ctx = ui.ctx().clone();
        let hand = ctx.pointer_latest_pos();
        if let Some(d) = &mut self.drag {
            d.to = None;
            if ctx.input(|i| i.key_pressed(Key::Escape)) {
                self.drag = None;
            }
        }
        self.tabs(ui, cx, hand);
        if s.takes.len() > 8 {
            ui.scope(|ui| {
                ui.set_max_width(ui.available_width().min(360.0));
                Field::new("Buscar una escena").hint("Buscar una escena").bare().show(ui, &mut self.words);
            });
        } else {
            self.words.clear();
        }
        if self.choosing || !self.chosen.is_empty() {
            self.bar(ui, cx);
        }
        let seen = self.seen(s);
        if seen.is_empty() {
            ui.label(muted(if self.words.is_empty() { "Este grupo está vacío. En «Todas», arrastra escenas hasta su pestaña." } else { "Ninguna escena se llama así." }));
        }
        let mut edit = None;
        let mut places: Vec<(&str, Rect)> = Vec::with_capacity(seen.len());
        grid_fixed(ui, seen.len(), tile, 12.0, |ui, n| {
            let (i, t) = seen[n];
            let (rect, asked) = self.tile(ui, cx, t, i, n);
            places.push((&t.id, rect));
            if asked {
                edit = Some(TakeEditor::new(t));
            }
        });
        self.carry(ui, cx, &places, hand);
        edit
    }

    /// What is being moved: where it would fall, and what is drawn meanwhile.
    fn carry(&mut self, ui: &mut Ui, cx: &mut Cx, places: &[(&str, Rect)], hand: Option<Pos2>) {
        let Some(d) = &mut self.drag else { return };
        let l = look();
        let ctx = ui.ctx().clone();
        let Some(hand) = hand else {
            self.drag = None;
            return;
        };
        ctx.set_cursor_icon(egui::CursorIcon::Grabbing);
        ctx.request_repaint();
        let near = places.iter().filter(|p| far(p.1, hand) < 60.0 * 60.0).min_by(|a, b| far(a.1, hand).total_cmp(&far(b.1, hand)));
        if let (None, Some((id, r))) = (&d.to, near) {
            // One under another, they are told apart by their height.
            let one = places.len() > 1 && places.iter().all(|p| (p.1.left() - r.left()).abs() < 1.0);
            let after = if one { hand.y > r.center().y } else { hand.x > r.center().x };
            d.to = Some(Drop::By((*id).to_owned(), after));
            let line = if one {
                let y = if after { r.bottom() + 6.0 } else { r.top() - 6.0 };
                Rect::from_center_size(pos2(r.center().x, y), vec2(r.width(), 4.0))
            } else {
                let x = if after { r.right() + 6.0 } else { r.left() - 6.0 };
                Rect::from_center_size(pos2(x, r.center().y), vec2(4.0, r.height()))
            };
            ui.painter().rect_filled(line, CornerRadius::same(2), l.accent);
        }
        // Near an edge, what is not seen comes.
        let clip = ui.clip_rect();
        for (d, by) in [(hand.y - clip.top(), 1.0), (clip.bottom() - hand.y, -1.0)] {
            if d < 44.0 {
                ui.scroll_with_delta(vec2(0.0, by * (44.0 - d).min(60.0) * 0.4));
            }
        }
        let first = d.ids.first().and_then(|id| cx.s.takes.iter().position(|t| t.id == *id));
        let p = ctx.layer_painter(LayerId::new(Order::Tooltip, Id::unique("carried")));
        let r = Rect::from_min_size(hand + vec2(14.0, 10.0), vec2(150.0, 84.0));
        if d.ids.len() > 1 {
            p.rect_filled(r.translate(vec2(7.0, 7.0)), CornerRadius::same(10), l.border);
        }
        cx.pics.paint_in(&p, r, CornerRadius::same(10), first);
        p.rect_stroke(r, CornerRadius::same(10), Stroke::new(2.0, l.accent), StrokeKind::Outside);
        if d.ids.len() > 1 {
            let g = p.layout_no_wrap(d.ids.len().to_string(), semibold(14.0), l.accent_foreground);
            let b = Rect::from_center_size(r.right_top(), vec2(g.size().x + 14.0, 24.0));
            p.rect_filled(b, CornerRadius::same(12), l.accent);
            p.galley(b.center() - g.size() / 2.0, g, l.accent_foreground);
        }
        if ctx.input(|i| i.pointer.any_down()) {
            return;
        }
        let Some(d) = self.drag.take() else { return };
        match d.to {
            Some(Drop::By(id, after)) => self.order(cx, &d.ids, &id, after),
            Some(Drop::Group(name)) => {
                cx.act(json!({ "do": "gather", "ids": d.ids, "text": name }));
                self.leave();
            }
            None => {}
        }
    }

    fn leave(&mut self) {
        self.chosen.clear();
        self.choosing = false;
    }

    /// The groups. A scene that is dropped over one goes in it, and they are moved too.
    fn tabs(&mut self, ui: &mut Ui, cx: &mut Cx, hand: Option<Pos2>) {
        let s = cx.s;
        if s.groups.is_empty() {
            if s.takes.len() > 2 && Button::ghost("Agrupar escenas").icon(Icon::FolderOpen).small().clicked(ui) {
                self.groups = Some(Groups::new(s));
            }
            return;
        }
        let l = look();
        let mut tabs: Vec<(usize, Rect)> = Vec::new();
        flow(ui, |ui| {
            for (i, g) in std::iter::once(None).chain(s.groups.iter().map(Some)).enumerate() {
                let name = g.map_or("", |g| g.name.as_str());
                let n = if name.is_empty() { s.takes.len() } else { s.takes.iter().filter(|t| t.group == name).count() };
                let on = name == self.group;
                let text = format!("{}  {n}", if name.is_empty() { "Todas" } else { name });
                let r = Button::new(&text).kind(if on { Kind::Primary } else { Kind::Secondary }).small().rows(1).selected(on).show(ui);
                if r.clicked() {
                    self.group = name.to_owned();
                }
                if let Some(c) = g.and_then(painted) {
                    let line = Rect::from_min_max(pos2(r.rect.left() + 10.0, r.rect.bottom() - 4.0), pos2(r.rect.right() - 10.0, r.rect.bottom() - 1.0));
                    ui.painter().rect_filled(line, CornerRadius::same(2), c);
                }
                if let (Some(d), true) = (&mut self.drag, hand.is_some_and(|p| r.rect.expand(4.0).contains(p))) {
                    d.to = Some(Drop::Group(name.to_owned()));
                    ui.painter().rect_stroke(r.rect.expand(3.0), CornerRadius::same(l.radius), Stroke::new(3.0, l.accent), StrokeKind::Outside);
                }
                if i > 0 {
                    // It is over the button: a click has to come through it too.
                    let hold = ui.interact(r.rect, r.id.with("move"), Sense::click_and_drag());
                    if hold.clicked() {
                        self.group = name.to_owned();
                    }
                    if hold.drag_started() {
                        self.tab = Some((name.to_owned(), i - 1));
                    }
                    tabs.push((i - 1, r.rect));
                }
            }
            if Button::icon_only(Icon::Settings2, "Cambiar los grupos").tip("Cambiar los grupos").clicked(ui) {
                self.groups = Some(Groups::new(s));
            }
        });
        let Some((name, _)) = self.tab.clone() else { return };
        ui.ctx().set_cursor_icon(egui::CursorIcon::Grabbing);
        ui.ctx().request_repaint();
        let near = hand.and_then(|p| tabs.iter().min_by(|a, b| far(a.1, p).total_cmp(&far(b.1, p))).filter(|t| far(t.1, p) < 60.0 * 60.0));
        if let Some((i, r)) = near {
            ui.painter().rect_stroke(r.expand(3.0), CornerRadius::same(l.radius), Stroke::new(2.0, l.accent), StrokeKind::Outside);
            self.tab = Some((name.clone(), *i));
        }
        if ui.input(|i| i.pointer.any_down()) {
            return;
        }
        if let (Some((_, to)), Some(_)) = (self.tab.take(), near) {
            if let Some(v) = reorder(&s.groups, &name, to) {
                cx.act(v);
            }
        }
    }

    /// What can be done with the ones that were chosen.
    fn bar(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let n = self.chosen.len();
        let text = match n {
            0 => "Toca las escenas que quieras mover".to_owned(),
            1 => "1 escena elegida".into(),
            _ => format!("{n} escenas elegidas"),
        };
        reelstore_ui::card(ui, |ui| {
            let mut done = false;
            row(
                ui,
                |ui| done = Button::ghost("Listo").small().clicked(ui),
                |ui| ui.label(body(text).font(semibold(14.0))),
            );
            flow(ui, |ui| {
                if Button::secondary("Poner en un grupo").icon(Icon::FolderOpen).small().enabled(n > 0).clicked(ui) {
                    self.pick = Some(GroupPick::new(self.chosen.clone()));
                }
                for (text, last) in [("Al principio", false), ("Al final", true)] {
                    if Button::secondary(text).small().enabled(n > 0).clicked(ui) {
                        self.edge(cx, &self.chosen.clone(), last);
                    }
                }
            });
            if done {
                self.leave();
            }
        });
    }

    /// To the beginning or to the end of the ones that are seen.
    fn edge(&self, cx: &mut Cx, ids: &[String], last: bool) {
        let seen = self.seen(cx.s);
        let rest: Vec<&str> = seen.iter().map(|x| x.1.id.as_str()).filter(|id| !ids.iter().any(|x| x == id)).collect();
        if let Some(by) = if last { rest.last() } else { rest.first() } {
            self.order(cx, ids, by, last);
        }
    }

    fn choose(&mut self, id: &str) {
        match self.chosen.iter().position(|x| x == id) {
            Some(i) => {
                self.chosen.remove(i);
            }
            None => self.chosen.push(id.to_owned()),
        }
    }

    /// From the last one that was chosen until this one.
    fn choose_until(&mut self, s: &State, id: &str) {
        let seen = self.seen(s);
        let at = |id: &str| seen.iter().position(|x| x.1.id == id);
        let (Some(from), Some(to)) = (self.chosen.last().and_then(|x| at(x)), at(id)) else { return self.choose(id) };
        for (_, t) in &seen[from.min(to)..=from.max(to)] {
            if !self.chosen.contains(&t.id) {
                self.chosen.push(t.id.clone());
            }
        }
    }

    fn options(&mut self, cx: &mut Cx, t: &Take, picked: usize) -> bool {
        let ids = if self.chosen.contains(&t.id) { self.chosen.clone() } else { vec![t.id.clone()] };
        let seen = self.seen(cx.s);
        let at = seen.iter().position(|x| x.1.id == t.id).unwrap_or(0);
        match picked {
            0 => return true,
            1 => self.pick = Some(GroupPick::new(ids)),
            3 if at > 0 => self.order(cx, &ids, &seen[at - 1].1.id, false),
            4 if at + 1 < seen.len() => self.order(cx, &ids, &seen[at + 1].1.id, true),
            5 => self.edge(cx, &ids, false),
            6 => self.edge(cx, &ids, true),
            8 => {
                self.choosing = true;
                self.choose(&t.id);
            }
            _ => {}
        }
        false
    }

    /// One scene. Says where it is and whether its settings were asked for.
    fn tile(&mut self, ui: &mut Ui, cx: &mut Cx, t: &Take, i: usize, n: usize) -> (Rect, bool) {
        const FOOT: f32 = 40.0;
        let l = look();
        let s = cx.s;
        let air = t.id == s.program;
        let ready = t.id == s.preview && !air;
        let wide = ui.available_width();
        let tall = (wide * 9.0 / 16.0).round();
        let (rect, _) = ui.allocate_exact_size(vec2(wide, tall + FOOT), Sense::hover());
        if !ui.is_rect_visible(rect) {
            return (rect, false);
        }
        let round = CornerRadius::same(10);
        let picture = Rect::from_min_size(rect.min, vec2(wide, tall));
        let press = ui.interact(picture, ui.make_persistent_id(("take", &t.id)), Sense::click_and_drag());
        let enabled = ui.is_enabled();
        let picked = self.chosen.contains(&t.id);
        press.widget_info(|| {
            let how = match (picked, air, ready) {
                (true, ..) => ", elegida",
                (_, true, _) => ", al aire",
                (.., true) => ", en previa",
                _ => "",
            };
            WidgetInfo::selected(Role::Button, enabled, ready || picked, format!("{}{how}", t.name))
        });
        let keys = ui.input(|i| i.modifiers);
        if press.drag_started_by(egui::PointerButton::Primary) {
            let ids = if picked { self.chosen.clone() } else { vec![t.id.clone()] };
            self.drag = Some(Drag { ids, to: None });
        } else if press.clicked() {
            if keys.shift && !self.chosen.is_empty() {
                self.choose_until(s, &t.id);
            } else if keys.command || self.choosing {
                self.choose(&t.id);
            } else if self.twice.press(&t.id, ui.input(|i| i.time)) {
                cx.act(json!({ "do": "go", "id": t.id }));
            } else if !air {
                cx.act(json!({ "do": "prepare", "id": t.id }));
            }
        }
        let mut edit = false;
        if let Some(o) = context_menu(&press, &["Ajustar", "Poner en un grupo", "", "Mover antes", "Mover después", "Al principio", "Al final", "", "Elegir varias"]) {
            edit = self.options(cx, t, o);
        }
        let p = ui.painter();
        p.rect_filled(rect, round, TILE_BACK);
        cx.pics.paint(ui, picture, ROUND, Some(i));
        if press.hovered() {
            p.rect_filled(picture, ROUND, Color32::from_white_alpha(10));
        }
        if !s.has.get(&t.id).copied().unwrap_or(false) {
            let (icon, why) = match t.kind.as_str() {
                "phone" => (Icon::Smartphone, "Esperando al teléfono"),
                "stream" => (Icon::VideoOff, "Esperando la señal"),
                _ => (Icon::VideoOff, "Sin imagen"),
            };
            p.rect_filled(picture, ROUND, Color32::from_black_alpha(150));
            let g = fit(ui, why, font(13.0), wide - 12.0, 2);
            let at = picture.center();
            icons::paint(p, Rect::from_center_size(at - vec2(0.0, 12.0), vec2(20.0, 20.0)), icon, Color32::WHITE);
            p.galley(pos2(at.x - g.size().x / 2.0, at.y + 4.0), g, Color32::WHITE);
        }
        if let Some(c) = s.groups.iter().find(|g| g.name == t.group).and_then(painted) {
            p.rect_filled(Rect::from_min_size(picture.left_bottom(), vec2(wide, 3.0)), CornerRadius::ZERO, c);
        }
        if air || ready {
            let (text, ink) = if !ready { (if s.air.is_some() { "Al aire" } else { "Programa" }, AIR_TEXT) } else { ("Previa", l.accent) };
            let g = p.layout_no_wrap(text.to_owned(), semibold(12.0), ink);
            let b = Rect::from_min_size(picture.min + vec2(6.0, 6.0), g.size() + vec2(12.0, 5.0));
            p.rect_filled(b, CornerRadius::same(6), Color32::from_black_alpha(190));
            p.galley(b.min + vec2(6.0, 2.5), g, ink);
        }
        if self.choosing || picked {
            let c = Rect::from_center_size(picture.right_top() + vec2(-18.0, 18.0), vec2(24.0, 24.0));
            p.rect(c, CornerRadius::same(12), if picked { l.foreground } else { Color32::from_black_alpha(170) }, Stroke::new(1.5, Color32::WHITE), StrokeKind::Inside);
            if picked {
                icons::paint(p, c.shrink(5.0), Icon::Check, l.background);
            }
        }
        let ring = if air {
            Stroke::new(3.0, AIR)
        } else if picked {
            Stroke::new(3.0, l.foreground) // green is for what goes next
        } else if ready {
            Stroke::new(3.0, l.accent)
        } else {
            Stroke::new(1.0, l.border)
        };
        p.rect_stroke(rect, round, ring, StrokeKind::Outside);
        if press.has_focus() {
            p.rect_stroke(rect.expand(4.0), CornerRadius::same(13), Stroke::new(2.0, l.foreground), StrokeKind::Outside);
        }
        if self.drag.as_ref().is_some_and(|d| d.ids.contains(&t.id)) {
            p.rect_filled(rect, round, Color32::from_black_alpha(150));
        }
        let foot = Rect::from_min_max(pos2(rect.left() + 10.0, picture.bottom()), rect.max);
        let mut ui = ui.new_child(egui::UiBuilder::new().id_salt(("foot", &t.id)).max_rect(foot).layout(egui::Layout::right_to_left(egui::Align::Center)));
        ui.spacing_mut().item_spacing.x = 6.0;
        let says = format!("Ajustar {}", t.name);
        if Button::icon_only(Icon::Ellipsis, &says).height(36.0).clicked(&mut ui) {
            edit = true;
        }
        ui.with_layout(egui::Layout::left_to_right(egui::Align::Center), |ui| {
            if n < 9 {
                monitors::key(ui, &(n + 1).to_string());
            }
            ui.add(egui::Label::new(body(&t.name)).truncate());
        });
        (rect, edit)
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        if let Some(mut p) = self.pick.take() {
            match p.show(ctx, cx) {
                None => self.pick = Some(p),
                Some(true) => self.leave(),
                Some(false) => {}
            }
        }
        if let Some(mut g) = self.groups.take() {
            if !g.show(ctx, cx) {
                self.groups = Some(g);
            }
        }
    }
}

/// The colour of a group.
#[must_use]
pub fn ink(hex: &str) -> Option<Color32> {
    (!hex.is_empty()).then(|| colour(hex, Color32::TRANSPARENT))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn moves_one_or_several_together() {
        let all = ["a", "b", "c", "d", "e"];
        let go = |ids: &[&str], by: &str, after: bool| moved(&all, &ids.iter().map(|x| x.to_string()).collect::<Vec<_>>(), by, after).concat();
        assert_eq!(go(&["a"], "c", false), "bacde");
        assert_eq!(go(&["a"], "e", true), "bcdea");
        assert_eq!(go(&["e"], "a", false), "eabcd");
        // As they were, not as they were chosen.
        assert_eq!(go(&["d", "a"], "b", true), "badce");
        // Over themselves nothing is lost.
        assert_eq!(go(&["b"], "b", true), "abcde");
        assert_eq!(go(&["b", "d"], "d", false), "acbde");
        assert_eq!(go(&["a", "b", "c", "d", "e"], "c", false), "abcde");
        assert_eq!(go(&["a"], "gone", false), "bcdea");
    }
}
