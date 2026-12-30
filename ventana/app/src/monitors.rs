//! The two monitors. The studio draws in them with the card, in windows of its own over this one: here is where they go, and the
//! small picture that is seen when something covers them.
use egui::{pos2, vec2, Align, Color32, CornerRadius, Layout, Rect, RichText, Sense, Ui, UiBuilder, Vec2};
use reelstore_ui::{look, muted, semibold, slider, Button, Icon};
use serde_json::{json, Map, Value};

use crate::cx::{Cx, AIR, AIR_TEXT};
use crate::frame_editor::{movable, FrameEditor};
use crate::model::State;
use crate::words::num;

const BETWEEN: f32 = 136.0;
const GAP: f32 = 16.0;
const TITLE: f32 = 36.0;
const NARROWEST: f32 = 200.0;
/// What is always left for the panels under them, which move while the monitors stay. Until the person chooses how tall
/// the monitors are, there is place for a whole row of scenes.
const CONTROLS: f32 = 230.0;
const SCENES: f32 = 340.0;

/// Where the monitors are in this frame, in points; those that do not fit whole are left out.
#[derive(Default)]
pub struct Places {
    now: Vec<(&'static str, Rect)>,
    last: Value,
    /// How tall a picture is.
    pub tall: f32,
    pub widest: f32,
    /// They are being made bigger or smaller: meanwhile the small pictures are seen.
    pub moving: bool,
}

impl Places {
    pub fn begin(&mut self) {
        self.now.clear();
    }

    /// Tells the studio where they go, if it is not where they were. `over` are the things in front of them.
    /// What is under them is left out of the picture, which goes on moving around it.
    pub fn send(&mut self, cx: &mut crate::link::Link, over: &[Rect], scale: f32, hidden: bool) {
        let mut m = Map::new();
        for (name, r) in &self.now {
            if hidden || self.moving || r.width() < 8.0 || over.iter().any(|o| o.contains_rect(*r)) {
                continue;
            }
            let px = |v: f32| (v * scale).round() as i64;
            let mut v = json!({ "X": px(r.left()), "Y": px(r.top()), "W": px(r.width()), "H": px(r.height()) });
            let holes: Vec<Value> = over
                .iter()
                .filter(|o| o.intersects(*r))
                .map(|o| o.intersect(*r).translate(-r.min.to_vec2()))
                .map(|o| json!({ "X": px(o.left()), "Y": px(o.top()), "W": px(o.width()), "H": px(o.height()) }))
                .collect();
            if !holes.is_empty() {
                v["Holes"] = json!(holes);
            }
            m.insert((*name).into(), v);
        }
        let m = Value::Object(m);
        if m != self.last {
            self.last = m.clone();
            cx.act(json!({ "do": "monitors", "monitors": m }));
        }
    }

    /// Where they end, for what comes out over the page.
    pub fn bottom(&self) -> f32 {
        self.now.iter().map(|(_, r)| r.bottom()).fold(0.0, f32::max)
    }

    /// The next time they are told again: the studio has new windows for them.
    pub fn forget(&mut self) {
        self.last = Value::Null;
    }
}

/// The cell of a take in the sheet. A file of the channel is the last one.
fn cell(s: &State, id: &str) -> Option<usize> {
    s.takes.iter().position(|t| t.id == id).or((id == s.program).then_some(s.takes.len()))
}

fn name<'a>(s: &'a State, id: &str) -> &'a str {
    match s.take(id) {
        Some(t) => &t.name,
        None if id == s.program => s.pilot.as_ref().map_or("", |p| &p.name),
        None => "",
    }
}

fn screen(ui: &mut Ui, cx: &mut Cx, places: &mut Places, wide: f32, air: bool) {
    let s = cx.s;
    let (title, id, ink, edge, place) = if air {
        (if s.air.is_some() { "Al aire" } else { "Programa: lo que sale" }, &s.program, AIR_TEXT, AIR, "program")
    } else {
        ("Previa: lo que sigue", &s.preview, look().accent, look().accent, "preview")
    };
    ui.allocate_ui_with_layout(vec2(wide, TITLE - 8.0), Layout::left_to_right(Align::Center), |ui| {
        ui.set_min_height(TITLE - 8.0);
        ui.label(RichText::new(title).font(semibold(14.0)).color(ink));
        ui.with_layout(Layout::right_to_left(Align::Center), |ui| {
            if let Some(t) = s.take(id).filter(|t| !air && movable(t)) {
                if Button::ghost("").icon(Icon::Crop).name("Mover y recortar").tip("Mover y recortar lo que se ve").small().height(TITLE - 8.0).clicked(ui) {
                    cx.arrange(FrameEditor::new(t));
                }
            }
            ui.add(egui::Label::new(muted(name(s, id))).truncate());
        });
    });
    ui.add_space(8.0 - ui.spacing().item_spacing.y);
    let tall = (wide - 4.0) * 9.0 / 16.0;
    let (rect, _) = ui.allocate_exact_size(vec2(wide, tall + 4.0), Sense::hover());
    ui.painter().rect_filled(rect, CornerRadius::same(2), edge);
    // On whole pixels: the picture of the card goes exactly over it.
    let k = ui.ctx().pixels_per_point();
    let at = |v: f32| (v * k).round() / k;
    let inside = Rect::from_min_max(pos2(at(rect.left() + 2.0), at(rect.top() + 2.0)), pos2(at(rect.right() - 2.0), at(rect.bottom() - 2.0)));
    cx.pics.paint(ui, inside, CornerRadius::ZERO, cell(s, id));
    if ui.clip_rect().expand(1.0).contains_rect(inside) {
        places.now.push((place, inside));
    }
    places.tall = tall;
}

/// How wide each monitor is with this much room, `free` of it down. `top` is the height that the person chose, in % of the
/// window; 0 is as much as fits.
fn width(room: f32, free: f32, window: f32, top: i64) -> f32 {
    let under = if top > 0 { CONTROLS } else { SCENES };
    let most = ((room - BETWEEN - 2.0 * GAP) / 2.0).min((free - under - TITLE - 4.0) * 16.0 / 9.0 + 4.0).max(NARROWEST);
    let want = if top > 0 { (window * top as f32 / 100.0) * 16.0 / 9.0 } else { ((window - 400.0) * 16.0 / 9.0).max(256.0) };
    want.clamp(NARROWEST, most)
}

pub fn show(ui: &mut Ui, cx: &mut Cx, places: &mut Places, top: i64) {
    let (room, free) = (ui.available_width(), ui.available_height());
    let window = ui.ctx().content_rect().height();
    let wide = width(room, free, window, top);
    places.widest = width(room, free, window, 100);
    let tall = TITLE + (wide - 4.0) * 9.0 / 16.0 + 4.0;
    let all = 2.0 * wide + BETWEEN + 2.0 * GAP;
    let (rect, _) = ui.allocate_exact_size(vec2(room, tall), Sense::hover());
    let mut x = rect.left() + ((room - all) / 2.0).max(0.0);
    let mut part = |ui: &mut Ui, w: f32| {
        let r = Rect::from_min_size(pos2(x, rect.top()), vec2(w, tall));
        x += w + GAP;
        ui.new_child(UiBuilder::new().id_salt(("monitor", x as i32)).max_rect(r).layout(Layout::top_down(Align::Min)))
    };
    screen(&mut part(ui, wide), cx, places, wide, false);
    between(&mut part(ui, BETWEEN), cx, tall);
    screen(&mut part(ui, wide), cx, places, wide, true);
}

/// What passes the preview to the program.
fn between(ui: &mut Ui, cx: &mut Cx, tall: f32) {
    let free = cx.s.preview != cx.s.program;
    // All of it in the middle of the pictures, and smaller if they are short.
    let big = if tall > 250.0 { 72.0 } else { 52.0 };
    let need = big + 52.0 + 54.0 + 20.0;
    ui.add_space((TITLE + (tall - TITLE - need) / 2.0).max(4.0));
    ui.spacing_mut().item_spacing = Vec2::splat(10.0);
    if Button::new("Fundir").text_size(17.0).height(big).full().enabled(free).tip("Tecla F").clicked(ui) {
        cx.act(json!({ "do": "go" }));
    }
    if Button::secondary("Cortar").text_size(16.0).height(52.0).full().enabled(free).tip("Tecla C").clicked(ui) {
        cx.act(json!({ "do": "go", "cut": true }));
    }
    let id = ui.make_persistent_id("fade");
    if let Some((v, true)) = slider(id, "Duración", cx.s.fade_ms as f32 / 100.0, 2.0, 20.0).quiet().labeled(ui, |v| format!("{} s", num(v as f64 / 10.0, 1))) {
        cx.act(json!({ "do": "over", "fadeMs": (v * 100.0).round() as i64 }));
    }
}

/// A key with its letter, as it is on the keyboard.
pub fn key(ui: &mut Ui, text: &str) {
    let l = look();
    let g = ui.painter().layout_no_wrap(text.to_owned(), semibold(12.0), Color32::from_rgb(0xc9, 0xce, 0xd6));
    let (r, _) = ui.allocate_exact_size(g.size() + vec2(12.0, 4.0), Sense::hover());
    ui.painter().rect_filled(r, CornerRadius::same(5), l.surface_tertiary);
    ui.painter().galley(r.center() - g.size() / 2.0, g, l.foreground);
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn as_wide_as_there_is_room_for() {
        let free = 2000.0;
        assert_eq!(width(1400.0, free, 900.0, 0), (1400.0 - 168.0) / 2.0);
        assert_eq!(width(1900.0, free, 700.0, 0), 300.0 * 16.0 / 9.0);
        assert!((width(1900.0, free, 900.0, 30) - 480.0).abs() < 0.01);
        assert_eq!(width(500.0, free, 700.0, 0), NARROWEST);
    }

    #[test]
    fn the_panels_always_have_their_place() {
        for free in [560.0, 700.0, 900.0, 1300.0] {
            for top in [0, 20, 75, 100] {
                let tall = TITLE + (width(2400.0, free, free + 100.0, top) - 4.0) * 9.0 / 16.0 + 4.0;
                assert!(free - tall >= CONTROLS - 0.1, "{free} {top}: {tall}");
            }
        }
    }
}
