//! Moves, sizes and cuts the inputs of a scene over its picture, which the engine draws as it will be on air.
use egui::{vec2, Color32, CornerRadius, CursorIcon, EventFilter, Pos2, Rect, Role, Sense, Ui, WidgetInfo};
use reelstore_ui::{body, bold, card, flow, heading, look, muted, tabs, Button, Icon};
use serde_json::json;

use crate::add::LAYOUTS;
use crate::border::Chooser;
use crate::cx::{Cx, View};
use crate::fitting::{self, ratio, size_of};
use crate::key::{joint, Keying};
use crate::model::{State, Take};
use crate::pieces::{colours, page, range_of};
use crate::shape::{Handle, Lines, Place};
use crate::spot::{tidy, Spot};
use crate::stage::{self, Did, Keys, Piece, Steps};
use crate::words::short;

/// How many inputs a scene can have (as in estudio/place.go).
const INPUTS: usize = 12;
/// A scene that is not made yet.
pub const NEW: &str = "new";

/// The inputs of a scene, the first one at the back, and where each one goes.
#[derive(Clone, Debug, Default, PartialEq)]
struct Setup {
    parts: Vec<String>,
    spots: Vec<Spot>,
    /// The colour behind them; without one, black.
    back: String,
    /// How those that touch are joined.
    blend: f64,
}

struct Hold {
    from: Spot,
    handle: Option<Handle>,
    at: Pos2,
}

pub struct FrameEditor {
    pub id: String,
    /// Made of other scenes. The others have one input: their own picture.
    mix: bool,
    now: Setup,
    steps: Steps<Setup>,
    chosen: Option<usize>,
    hold: Option<Hold>,
    lines: [Option<f64>; 2],
    pub chooser: Chooser,
    keying: Keying,
    typed: String,
    /// The part that is open, of the input and of the scene.
    tab: &'static str,
    below: &'static str,
}

const FIT: &str = "Ajuste";
const PLACE: &str = "Lugar";
const SHAPE: &str = "Forma";
const LINE: &str = "Borde";
const STYLES: &str = "Estilos";
const KEY: &str = "Pantalla verde";
const ADD: &str = "Agregar";
const SHARE: &str = "Repartir";
const JOIN: &str = "Unión";
const BACK: &str = "Fondo";

fn box_of(b: &[f32; 4]) -> [f64; 4] {
    b.map(|v| (v as f64 * 100_000.0).round() / 1000.0)
}

pub fn spots_of(layout: usize) -> Vec<Spot> {
    LAYOUTS[layout].2.iter().map(|b| Spot::fill(box_of(b))).collect()
}

/// Whether the inputs of a scene can be moved.
pub fn movable(t: &Take) -> bool {
    t.kind != "wait"
}

impl FrameEditor {
    pub fn new(t: &Take) -> Self {
        let mix = t.kind == "mix";
        let mut now = Setup { parts: if mix { t.parts.clone() } else { vec![t.id.clone()] }, spots: t.places.clone(), back: t.back.clone(), blend: t.blend };
        if let (true, Some(i)) = (now.spots.is_empty(), LAYOUTS.iter().position(|l| l.0 == t.layout)) {
            now.spots = spots_of(i);
        }
        now.spots.resize(now.parts.len(), Spot::default());
        Self::with(&t.id, mix, now)
    }

    /// A scene that is being made with others.
    pub fn of(parts: Vec<String>, spots: Vec<Spot>, blend: f64) -> Self {
        Self::with(NEW, true, Setup { parts, spots, back: String::new(), blend })
    }

    fn with(id: &str, mix: bool, now: Setup) -> Self {
        let chosen = now.parts.len().checked_sub(1);
        FrameEditor {
            id: id.to_owned(),
            mix,
            steps: Steps::new(now.clone()),
            now,
            chosen,
            hold: None,
            lines: [None; 2],
            chooser: Chooser::default(),
            keying: Keying::default(),
            typed: String::new(),
            tab: FIT,
            below: ADD,
        }
    }

    fn ratio(&self, s: &State, i: usize) -> f64 {
        ratio(size_of(s, &self.now.parts[i], &self.now.spots[i], self.mix))
    }

    fn one(&mut self) -> Option<&mut Spot> {
        self.now.spots.get_mut(self.chosen?)
    }

    fn put(&mut self, part: String, spot: Spot) {
        self.now.parts.push(part);
        self.now.spots.push(spot);
        self.chosen = Some(self.now.parts.len() - 1);
    }

    fn twin(&mut self, i: usize) {
        if self.mix && self.now.parts.len() < INPUTS {
            let s = Spot { locked: false, ..self.now.spots[i].clone() };
            self.put(self.now.parts[i].clone(), s.moved(3.0, 3.0, None).0);
        }
    }

    fn drop(&mut self, i: usize) {
        if self.mix {
            self.now.parts.remove(i);
            self.now.spots.remove(i);
            self.chosen = None;
        }
    }

    /// Says whether it is done with it.
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) -> bool {
        let s = cx.s;
        let title = match s.take(&self.id) {
            Some(t) => format!("Mover y recortar: {}", t.name),
            None if self.id == NEW => "Escena nueva: varias en una".to_owned(),
            None => return true,
        };
        while let Some(i) = self.now.parts.iter().position(|p| s.take(p).is_none()) {
            self.drop(i);
        }
        let mut back = false;
        page(ui, 1600.0, |ui| {
            back = self.top(ui, cx, &title);
            let wide = ui.available_width();
            if wide > 900.0 {
                let left = wide - 20.0 - (wide * 0.3).clamp(330.0, 420.0);
                ui.horizontal_top(|ui| {
                    ui.spacing_mut().item_spacing.x = 20.0;
                    ui.vertical(|ui| {
                        ui.set_width(left);
                        self.left(ui, cx);
                    });
                    ui.vertical(|ui| self.right(ui, cx));
                });
            } else {
                self.left(ui, cx);
                self.right(ui, cx);
            }
        });
        self.steps.keep(ui, &self.now);
        back
    }

    fn top(&mut self, ui: &mut Ui, cx: &mut Cx, title: &str) -> bool {
        let mut back = false;
        let busy = cx.link.busy("setPlaces") || cx.link.busy("addTake");
        let new = self.id == NEW;
        let changed = new || self.now != *self.steps.first();
        flow(ui, |ui| {
            ui.label(body(title).font(bold(20.0)));
            ui.add_space(12.0);
            if Button::new(if new { "Agregar escena" } else { "Guardar" }).enabled(changed && !busy && !self.now.parts.is_empty()).clicked(ui) {
                self.save(cx);
            }
            back = Button::secondary("Volver").clicked(ui);
            if let Some(back) = self.steps.buttons(ui) {
                self.now = self.steps.go(back);
                self.chosen = self.chosen.filter(|i| *i < self.now.parts.len());
            }
        });
        let on_air = cx.s.program == self.id || cx.s.take(&cx.s.program).is_some_and(|t| t.parts.contains(&self.id));
        if on_air {
            ui.label(muted("Está al aire. Lo que muevas aquí lo ves solo tú: al guardar, cambia también al aire, sin cortes."));
        }
        back
    }

    fn save(&mut self, cx: &mut Cx) {
        let s = cx.s;
        let Setup { parts, spots, back, blend } = &self.now;
        let done = |app: &mut crate::app::App, _| {
            app.frame = None;
            app.view = View::Live;
        };
        if self.id == NEW {
            let mut names: Vec<&str> = parts.iter().filter_map(|p| s.take(p)).map(|t| t.name.as_str()).collect();
            names.dedup();
            let name: String = names.join(" y ").chars().take(60).collect();
            cx.link.then(
                json!({ "do": "addTake", "take": { "kind": "mix", "name": name, "parts": parts, "places": spots, "back": back, "blend": blend, "volume": 100, "sound": false } }),
                done,
            );
            return;
        }
        // One that is as it came has nothing to keep.
        let plain = !self.mix && back.is_empty() && spots.iter().all(Spot::is_plain);
        cx.link
            .then(json!({ "do": "setPlaces", "id": self.id, "ids": if self.mix { &parts[..] } else { &[] }, "places": if plain { &[] } else { &spots[..] }, "back": back, "blend": blend }), done);
    }

    fn left(&mut self, ui: &mut Ui, cx: &mut Cx) {
        ui.spacing_mut().item_spacing.y = 14.0;
        self.stage(ui, cx);
        let slides = self.chosen.is_some_and(|i| self.now.spots[i].slides(self.ratio(cx.s, i)));
        ui.label(muted(if slides {
            "Arrastra la imagen para elegir qué parte se ve. Las esquinas y los lados cambian su lugar."
        } else if self.chosen.is_some_and(|i| !self.now.spots[i].fit.is_empty()) {
            "Arrastra para mover. Las esquinas cambian el tamaño; los lados, la forma de su lugar. Las líneas ayudan a cuadrar: con Ctrl no se pega a ellas."
        } else {
            "Arrastra para mover. Las esquinas cambian el tamaño; los lados recortan. Las líneas ayudan a cuadrar: con Ctrl no se pega a ellas."
        }));
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 12.0;
            match tabs(ui, if self.mix { &[ADD, SHARE, JOIN, BACK] } else { &[ADD, BACK] }, &mut self.below) {
                BACK => self.back(ui),
                SHARE => self.share(ui),
                JOIN => joint(ui, &mut self.now.blend, &self.now.spots),
                _ if self.mix => self.add(ui, cx),
                _ => {
                    ui.label(muted("Crea una escena nueva con esta y las que agregues."));
                    if Button::secondary("Combinar con otra escena").icon(Icon::LayoutGrid).clicked(ui) {
                        *self = Self::of(vec![self.id.clone()], vec![Spot { locked: false, ..self.now.spots[0].clone() }], 0.0);
                    }
                }
            }
        });
    }

    fn back(&mut self, ui: &mut Ui) {
        ui.label(muted("Se ve donde no hay ninguna entrada, y alrededor de las formas."));
        colours(ui, &mut self.now.back, &mut self.typed);
        if Button::secondary("Sin color: negro").small().enabled(!self.now.back.is_empty()).clicked(ui) {
            self.now.back.clear();
            self.typed.clear();
        }
    }

    fn add(&mut self, ui: &mut Ui, cx: &Cx) {
        let full = self.now.parts.len() >= INPUTS;
        flow(ui, |ui| {
            for t in cx.s.takes.iter().filter(|t| t.kind != "mix" && t.kind != "wait") {
                if Button::secondary(&t.name).name(&format!("Agregar {}", t.name)).icon(Icon::Plus).enabled(!full).clicked(ui) {
                    let first = self.now.parts.is_empty();
                    let x = Spot { size: 40.0, ..Default::default() }.centred();
                    let r = ratio(size_of(cx.s, &t.id, &x, true));
                    self.put(t.id.clone(), if first { Spot::default() } else { x.hug(r) });
                }
            }
        });
    }

    fn share(&mut self, ui: &mut Ui) {
        let n = self.now.parts.len();
        flow(ui, |ui| {
            for (i, (_, name, boxes)) in LAYOUTS.iter().enumerate() {
                if Button::secondary(name).enabled(n == boxes.len()).clicked(ui) {
                    for (x, to) in self.now.spots.iter_mut().zip(spots_of(i)) {
                        *x = Spot { look: x.look.take(), key: x.key.take(), ..to };
                    }
                }
            }
        });
        if ![2, 3, 4].contains(&n) {
            ui.label(muted("Con 2, 3 o 4 entradas se acomodan solas."));
        }
    }

    fn right(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let s = cx.s;
        ui.spacing_mut().item_spacing.y = 14.0;
        if self.mix {
            card(ui, |ui| self.list(ui, s));
        }
        let Some(i) = self.chosen else {
            if !self.now.parts.is_empty() {
                ui.label(muted("Toca una entrada en la imagen para moverla."));
            }
            return;
        };
        let name = s.take(&self.now.parts[i]).map_or("", |t| t.name.as_str());
        let (many, mut every) = (self.now.spots.len() > 1, false);
        let size = size_of(s, &self.now.parts[i], &self.now.spots[i], self.mix);
        if self.tab != KEY || self.now.spots[i].locked {
            self.keying.picking = false;
        }
        let spot = &mut self.now.spots[i];
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 14.0;
            ui.label(heading(name));
            if spot.locked {
                ui.label(muted("Está bloqueada: suéltala en la lista para moverla."));
                return;
            }
            let open = tabs(ui, &[FIT, PLACE, SHAPE, LINE, STYLES, KEY], &mut self.tab);
            ui.push_id((i, open), |ui| {
                match open {
                    FIT => return fitting::fields(ui, s, spot, size),
                    PLACE => return fields(ui, spot, ratio(size)),
                    KEY => return self.keying.show(ui, &mut spot.key),
                    _ => {}
                }
                let mut b = spot.look.clone().unwrap_or_default();
                match open {
                    SHAPE => self.chooser.shape(ui, &mut b),
                    LINE => self.chooser.line(ui, &mut b),
                    _ => every = self.chooser.styles(ui, cx, &mut b, many),
                }
                spot.look = (!b.is_none() || !b.colors.is_empty()).then_some(b);
            });
        });
        if every {
            let one = self.now.spots[i].look.clone();
            self.now.spots.iter_mut().for_each(|x| x.look = one.clone());
        }
    }

    fn list(&mut self, ui: &mut Ui, s: &State) {
        ui.spacing_mut().item_spacing.y = 4.0;
        ui.label(heading("Entradas"));
        let n = self.now.parts.len();
        if n == 0 {
            ui.label(muted("Agrega la primera con los botones de abajo de la imagen."));
        }
        for i in (0..n).rev() {
            let Some(t) = s.take(&self.now.parts[i]) else { continue };
            let spot = &mut self.now.spots[i];
            let piece = Piece {
                name: &t.name,
                icon: Icon::Video,
                ink: look().foreground,
                here: self.chosen == Some(i),
                hidden: spot.hidden,
                locked: spot.locked,
                up: i + 1 < n,
                down: i > 0,
                twin: n < INPUTS,
                drop: "Quitar la entrada",
            };
            // The same one may be there twice.
            let Some(did) = ui.push_id(i, |ui| piece.show(ui)).inner else { continue };
            match did {
                Did::Choose => self.chosen = Some(i),
                Did::Hide => spot.hidden = !spot.hidden,
                Did::Lock => spot.locked = !spot.locked,
                Did::Up | Did::Down => {
                    let to = if did == Did::Up { i + 1 } else { i - 1 };
                    self.now.parts.swap(i, to);
                    self.now.spots.swap(i, to);
                    self.chosen = Some(to);
                }
                Did::Twin => self.twin(i),
                Did::Drop => self.drop(i),
            }
            return; // the rest is seen in the next turn
        }
    }

    fn stage(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let wide = ui.available_width();
        // All of it is seen without going down.
        let wide = wide.min((ui.ctx().content_rect().height() - 330.0).max(200.0) * 16.0 / 9.0);
        let (r, resp) = ui.allocate_exact_size(vec2(wide, wide * 9.0 / 16.0), Sense::click_and_drag());
        let enabled = ui.is_enabled();
        resp.widget_info(|| WidgetInfo::labeled(Role::Group, enabled, "La escena: las flechas mueven la entrada elegida, con Mayúsculas cambian su tamaño"));
        if ui.is_rect_visible(r) {
            self.paint(ui, cx, r);
        }
        cx.drafts.keep(self.keying.picking);
        if self.keying.picking {
            self.pick(ui, cx, &resp, r);
        } else {
            self.pointer(ui, cx.s, &resp, r);
        }
        if resp.has_focus() {
            ui.memory_mut(|m| m.set_focus_lock_filter(resp.id, EventFilter { horizontal_arrows: true, vertical_arrows: true, ..Default::default() }));
            self.keys(ui, cx.s);
        }
    }

    /// The next touch on the input says which colour goes away.
    fn pick(&mut self, ui: &Ui, cx: &Cx, resp: &egui::Response, r: Rect) {
        let Some(x) = self.chosen.and_then(|i| self.now.spots.get_mut(i)).filter(|x| !x.hidden) else {
            self.keying.picking = false;
            return;
        };
        let place = on(r, x.seen()).intersect(r);
        let Some(q) = resp.hover_pos().filter(|q| place.contains(*q)) else { return };
        ui.ctx().set_cursor_icon(CursorIcon::Crosshair);
        if !resp.clicked() {
            return;
        }
        let at = (q - r.min) / r.size();
        if let Some(c) = cx.drafts.colour_at(at.x, at.y) {
            self.keying.picked(&mut x.key, c);
        }
    }

    fn paint(&mut self, ui: &mut Ui, cx: &mut Cx, r: Rect) {
        let p = ui.painter().with_clip_rect(r.intersect(ui.clip_rect()));
        p.rect_filled(r, CornerRadius::ZERO, Color32::BLACK);
        let mut now = self.now.clone();
        if let Some(x) = self.chosen.filter(|_| self.keying.picking).and_then(|i| now.spots.get_mut(i)) {
            x.key = None; // the cloth is seen while its colour is taken
        }
        let Setup { parts, spots, back, blend } = &now;
        let own = if self.mix { &parts[..] } else { &[] };
        match cx.drafts.places(ui.ctx(), cx.link, &self.id, own, spots, back, *blend) {
            Some(t) => {
                p.image(t, r, Rect::from_min_max(Pos2::ZERO, egui::pos2(1.0, 1.0)), Color32::WHITE);
            }
            None => {
                // Until the engine draws it, the small pictures say what is there.
                for (id, x) in parts.iter().zip(spots).filter(|x| !x.1.hidden) {
                    let cell = cx.s.takes.iter().position(|t| t.id == *id);
                    cx.pics.paint_in(&p.with_clip_rect(on(r, x.seen()).intersect(p.clip_rect())), on(r, x.whole()), CornerRadius::ZERO, cell);
                }
            }
        }
        stage::lines(&p, r, self.lines);
        let shape = self.chosen.map_or(1.0, |i| self.ratio(cx.s, i));
        let Some(x) = self.one().filter(|x| !x.hidden) else { return };
        let (all, b) = (x.picture(shape), x.seen());
        if all.x < b.x - 0.05 || all.y < b.y - 0.05 || all.x + all.w > b.x + b.w + 0.05 || all.y + all.h > b.y + b.h + 0.05 {
            stage::dashes(&p, on(r, all), 1.0, 110); // what is cut
        }
        stage::frame(&p, on(r, x.seen()), r, x.locked);
    }

    fn pointer(&mut self, ui: &Ui, s: &State, resp: &egui::Response, r: Rect) {
        let over = |e: &Self, q: Pos2| {
            let x = e.now.spots.get(e.chosen?).filter(|x| !x.hidden && !x.locked)?;
            stage::handle(on(r, x.seen()), r, q)
        };
        let hit = |x: &Spot, q: Pos2| !x.hidden && !x.locked && on(r, x.seen()).contains(q);
        if let (Some(q), None) = (resp.hover_pos(), &self.hold) {
            if let Some(h) = over(self, q) {
                ui.ctx().set_cursor_icon(stage::cursor(h));
            } else if self.now.spots.iter().any(|x| hit(x, q)) {
                ui.ctx().set_cursor_icon(CursorIcon::Move);
            }
        }
        let alt = ui.input(|i| i.modifiers.alt);
        // Where the hand went down, and not where it is when the drag is noticed.
        let down = resp.is_pointer_button_down_on() && ui.input(|i| i.pointer.primary_pressed());
        if let Some(q) = ui.input(|i| i.pointer.press_origin()).filter(|_| down) {
            resp.request_focus();
            let handle = over(self, q);
            let same = self.chosen.filter(|i| handle.is_some() || alt && hit(&self.now.spots[*i], q));
            self.chosen = same.or_else(|| self.now.spots.iter().rposition(|x| hit(x, q)));
            self.hold = self.chosen.map(|i| Hold { from: self.now.spots[i].clone(), handle, at: stage::part(r, q) });
        }
        if let (Some(h), Some(q), Some(i)) = (&self.hold, resp.interact_pointer_pos().filter(|_| resp.dragged() || resp.drag_stopped()), self.chosen) {
            let shape = self.ratio(s, i);
            let by = stage::part(r, q) - h.at;
            let (x, y) = (by.x as f64, by.y as f64);
            let free = ui.input(|i| i.modifiers.command);
            let near = (!free).then(|| Lines::of(self.now.spots.iter().enumerate().filter(|o| o.0 != i && !o.1.hidden).map(|o| o.1.seen())));
            let (spot, lines) = match h.handle {
                None if h.from.slides(shape) => (h.from.slid(x, y, shape), [None; 2]),
                None => h.from.moved(x, y, near.as_ref()),
                Some(k) if k.0 != 0 && k.1 != 0 && !alt => h.from.sized(k, x, y, near.as_ref()),
                Some(k) => h.from.cut(k, x, y, near.as_ref()),
            };
            (self.now.spots[i], self.lines) = (spot.inside(), lines);
        }
        if !ui.input(|i| i.pointer.any_down()) {
            self.hold = None;
            self.lines = [None; 2];
        }
    }

    fn keys(&mut self, ui: &Ui, s: &State) {
        let Keys { by, drop, twin, shift } = stage::keys(ui);
        let Some(i) = self.chosen else { return };
        if twin {
            self.twin(i);
            return;
        }
        let shape = self.ratio(s, i);
        let x = &mut self.now.spots[i];
        if x.locked {
            return;
        }
        if drop {
            self.drop(i);
            return;
        }
        if let Some((dx, dy)) = by {
            *x = if shift {
                x.with_size(x.size + dx - dy)
            } else if x.slides(shape) {
                x.slid(dx, dy, shape)
            } else {
                x.moved(dx * 0.5, dy * 0.5, None).0
            };
        }
    }
}

/// A place in the picture that is seen.
fn on(r: Rect, p: Place) -> Rect {
    Rect::from_min_size(r.min + vec2(p.x as f32, p.y as f32) / 100.0 * r.size(), vec2(p.w as f32, p.h as f32) / 100.0 * r.size())
}

fn fields(ui: &mut Ui, x: &mut Spot, ratio: f64) {
    let percent = |v: f64| format!("{} %", short(v));
    let hand = x.fit.is_empty();
    if hand {
        let mut size = x.size;
        let most = size.max(300.0) as f32; // one much bigger than the program is seen as it is
        if range_of(ui, "Tamaño", &mut size, 5.0, most, 1.0, percent) {
            *x = x.with_size(size);
        }
    } else {
        let b = x.seen();
        let (mut w, mut h) = (tidy(b.w), tidy(b.h));
        if range_of(ui, "Ancho", &mut w, 2.0, 100.0, 0.5, percent) | range_of(ui, "Alto", &mut h, 2.0, 100.0, 0.5, percent) {
            *x = x.with_sides(w, h);
        }
    }
    flow(ui, |ui| {
        for (name, at) in [("Toda la pantalla", [0.0, 0.0, 100.0, 100.0]), ("Mitad izquierda", [0.0, 0.0, 50.0, 100.0]), ("Mitad derecha", [50.0, 0.0, 50.0, 100.0])] {
            if Button::secondary(name).small().clicked(ui) {
                *x = x.in_box(at);
            }
        }
        if Button::secondary("Centrar").small().clicked(ui) {
            *x = x.centred();
        }
    });
    if !hand {
        ui.label(muted("Es el lugar que ocupa. Para recortar la imagen, elige «A mano» en «Ajuste»."));
        return;
    }
    let plain = Spot { crop: [0.0; 4], ..x.uncut() }.hug(ratio);
    ui.label(heading("Recorte"));
    for (name, side) in [("Izquierda", 0), ("Derecha", 2), ("Arriba", 1), ("Abajo", 3)] {
        let mut v = x.crop[side];
        if range_of(ui, name, &mut v, 0.0, 98.0, 0.5, percent) {
            *x = x.with_cut(side, v).inside();
        }
    }
    flow(ui, |ui| {
        if Button::secondary("Quitar el recorte").small().enabled(x.crop != plain.crop).clicked(ui) {
            *x = plain;
        }
    });
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_layouts_cover_their_boxes() {
        for (i, (_, _, boxes)) in LAYOUTS.iter().enumerate() {
            for (s, b) in spots_of(i).iter().zip(*boxes) {
                let (p, b) = (s.seen(), box_of(b));
                assert!((p.w - b[2]).abs() < 0.02 && (p.h - b[3]).abs() < 0.02, "{p:?} {b:?}");
            }
        }
    }
}
