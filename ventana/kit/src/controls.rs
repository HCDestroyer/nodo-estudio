//! What is moved or turned on: switches, boxes, sliders and meters.
use crate::icons::{self, Icon};
use crate::look::{body, fit, font, look};
use egui::{lerp, pos2, remap_clamp, vec2, Color32, CornerRadius, Id, Key, Rect, Response, Role, Sense, Stroke, StrokeKind, Ui, Vec2, WidgetInfo};

fn ring(ui: &Ui, rect: Rect, round: u8, response: &Response) {
    if response.has_focus() {
        ui.painter().rect_stroke(rect.expand(2.0), CornerRadius::same(round), Stroke::new(2.0, look().accent), StrokeKind::Outside);
    }
}

/// A switch. Grey when off, the accent when on.
pub fn toggle(ui: &mut Ui, on: &mut bool, name: &str) -> Response {
    let (rect, mut response) = ui.allocate_exact_size(vec2(42.0, 24.0), Sense::click());
    flip(ui, rect, &mut response, on, name);
    response
}

fn flip(ui: &Ui, rect: Rect, response: &mut Response, on: &mut bool, name: &str) {
    if response.clicked() {
        *on = !*on;
        response.mark_changed();
    }
    let enabled = ui.is_enabled();
    response.widget_info(|| WidgetInfo::selected(Role::Switch, enabled, *on, name));
    let l = look();
    let how = ui.ctx().animate_bool_responsive(response.id, *on);
    let p = ui.painter();
    p.rect_filled(rect, CornerRadius::same(12), l.field_border.lerp_to_gamma(l.accent, how));
    let x = lerp(rect.left() + 12.0..=rect.right() - 12.0, how);
    p.circle_filled(pos2(x, rect.center().y), 9.0, l.foreground.lerp_to_gamma(l.accent_foreground, how));
    ring(ui, rect, 14, response);
}

/// A switch with its words: all of it can be pressed. The help goes below.
pub fn toggle_row(ui: &mut Ui, label: &str, help: Option<&str>, on: &mut bool) -> Response {
    let width = ui.available_width();
    let text = fit(ui, label, font(14.0), width - 54.0, 4);
    let more = help.map(|h| fit(ui, h, font(12.5), width - 54.0, 8));
    let tall = text.size().y + more.as_ref().map_or(0.0, |m| m.size().y + 3.0);
    let (rect, mut response) = ui.allocate_exact_size(vec2(width, tall.max(24.0) + 8.0), Sense::click());
    let top = rect.center().y - tall / 2.0;
    let below = top + text.size().y + 3.0;
    ui.painter().galley(pos2(rect.left(), top), text, look().foreground);
    if let Some(m) = more {
        ui.painter().galley(pos2(rect.left(), below), m, look().muted);
    }
    let knob = Rect::from_center_size(pos2(rect.right() - 21.0, rect.center().y), vec2(42.0, 24.0));
    flip(ui, knob, &mut response, on, label);
    response
}

/// A box to mark, with its words.
pub fn checkbox(ui: &mut Ui, on: &mut bool, label: &str) -> Response {
    let width = ui.available_width();
    let text = fit(ui, label, font(14.0), width - 32.0, 4);
    let (rect, mut response) = ui.allocate_exact_size(vec2(width.min(text.size().x + 32.0), text.size().y.max(20.0) + 14.0), Sense::click());
    if response.clicked() {
        *on = !*on;
        response.mark_changed();
    }
    let enabled = ui.is_enabled();
    response.widget_info(|| WidgetInfo::selected(Role::CheckBox, enabled, *on, label));
    let l = look();
    let square = Rect::from_center_size(pos2(rect.left() + 10.0, rect.center().y), Vec2::splat(20.0));
    let p = ui.painter();
    if *on {
        p.rect_filled(square, CornerRadius::same(6), l.accent);
        icons::paint(p, square.shrink(3.0), Icon::Check, l.accent_foreground);
    } else {
        p.rect(square, CornerRadius::same(6), l.field, Stroke::new(1.5, if response.hovered() { l.muted } else { l.field_border }), StrokeKind::Inside);
    }
    p.galley(pos2(square.right() + 12.0, rect.center().y - text.size().y / 2.0), text, l.foreground);
    ring(ui, square, 8, &response);
    response
}

/// A slider that keeps its own value while it is held, so that what comes from outside does not pull the hand.
#[must_use = "call show()"]
pub struct Slider<'a> {
    id: Id,
    value: f32,
    min: f32,
    max: f32,
    step: f32,
    name: &'a str,
    quiet: bool,
}

/// A slider of whole numbers.
pub fn slider<'a>(id: Id, name: &'a str, value: f32, min: f32, max: f32) -> Slider<'a> {
    Slider { id, value, min, max, step: 1.0, name, quiet: false }
}

impl Slider<'_> {
    pub fn step(mut self, step: f32) -> Self {
        self.step = step;
        self
    }

    /// In grey, next to something that has the colour.
    pub fn quiet(mut self) -> Self {
        self.quiet = true;
        self
    }

    /// What it says when nobody holds it: the value that was just left, until the program has taken it.
    fn settled(&self, ui: &Ui) -> f32 {
        let id = self.id.with("left");
        match ui.data(|d| d.get_temp::<(f32, f32, f64)>(id)) {
            Some((left, old, at)) if old == self.value && ui.input(|i| i.time) - at < 1.0 => left,
            Some(_) => {
                ui.data_mut(|d| d.remove::<(f32, f32, f64)>(id));
                self.value
            }
            None => self.value,
        }
    }

    fn settle(&self, ui: &Ui, value: f32) {
        let now = ui.input(|i| i.time);
        ui.data_mut(|d| d.insert_temp(self.id.with("left"), (value, self.value, now)));
    }

    /// The value under the hand and whether it was let go; nothing if it did not move.
    pub fn show(self, ui: &mut Ui) -> Option<(f32, bool)> {
        let l = look();
        let (rect, _) = ui.allocate_exact_size(vec2(ui.available_width().max(48.0), 28.0), Sense::hover());
        let response = ui.interact(rect, self.id, Sense::click_and_drag());
        let held = ui.data(|d| d.get_temp::<f32>(self.id));
        let mut value = held.unwrap_or_else(|| self.settled(ui)).clamp(self.min, self.max);
        let before = value;
        let track = Rect::from_center_size(rect.center(), vec2(rect.width(), 14.0));
        let (from, to) = (track.left() + 11.0, track.right() - 11.0);
        let snap = |v: f32| ((v - self.min) / self.step).round() * self.step + self.min;
        let mut out = None;
        if response.dragged() || response.is_pointer_button_down_on() {
            if let Some(at) = response.interact_pointer_pos() {
                value = snap(remap_clamp(at.x, from..=to, self.min..=self.max));
                ui.data_mut(|d| d.insert_temp(self.id, value));
                if value != before || held.is_none() {
                    out = Some((value, false));
                }
            }
        } else if held.is_some() {
            ui.data_mut(|d| d.remove::<f32>(self.id));
            self.settle(ui, value);
            out = Some((value, true));
        }
        if response.has_focus() {
            let filter = egui::EventFilter { horizontal_arrows: true, ..Default::default() };
            ui.memory_mut(|m| m.set_focus_lock_filter(self.id, filter));
            let by = ui.input(|i| i.num_presses(Key::ArrowRight) as f32 - i.num_presses(Key::ArrowLeft) as f32);
            if by != 0.0 {
                value = snap((value + by * self.step).clamp(self.min, self.max));
                self.settle(ui, value);
                out = Some((value, true));
            }
        }
        let enabled = ui.is_enabled();
        response.widget_info(|| WidgetInfo::slider(enabled, value as f64, self.name));
        let x = remap_clamp(value, self.min..=self.max, from..=to);
        let (fill, dot) = if self.quiet { (l.fader, l.fader) } else { (l.accent, l.accent) };
        let p = ui.painter();
        p.rect_filled(track, CornerRadius::same(7), l.default);
        p.rect_filled(Rect::from_min_max(track.min, pos2(x + 9.0, track.bottom())), CornerRadius::same(7), fill);
        p.rect_filled(Rect::from_center_size(pos2(x, rect.center().y), vec2(20.0, 14.0)), CornerRadius::same(7), dot);
        p.rect_filled(Rect::from_center_size(pos2(x, rect.center().y), vec2(14.0, 9.0)), CornerRadius::same(5), if self.quiet { l.foreground } else { l.accent_foreground });
        ring(ui, track, 9, &response);
        out
    }

    /// The same with its words above and the value at the right.
    pub fn labeled(self, ui: &mut Ui, says: impl Fn(f32) -> String) -> Option<(f32, bool)> {
        let now = ui.data(|d| d.get_temp::<f32>(self.id)).unwrap_or_else(|| self.settled(ui));
        ui.vertical(|ui| {
            ui.spacing_mut().item_spacing.y = 2.0;
            let name = self.name.to_owned();
            crate::layout::row(
                ui,
                |ui| {
                    ui.label(body(says(now)));
                },
                |ui| {
                    ui.label(body(name));
                },
            );
            self.show(ui)
        })
        .inner
    }
}

/// The level of a sound, from 0 to 1: the colours stay still and are uncovered.
pub fn meter(ui: &mut Ui, size: Vec2, level: f32) {
    let (rect, _) = ui.allocate_exact_size(size, Sense::hover());
    let l = look();
    let p = ui.painter();
    let round = CornerRadius::same((size.y / 2.0) as u8);
    p.rect_filled(rect, round, l.border);
    let to = rect.left() + rect.width() * level.clamp(0.0, 1.0);
    let mut from = rect.left();
    for (part, color) in [(0.7, l.accent), (0.9, l.warning), (1.0, Color32::from_rgb(0xe5, 0x38, 0x3b))] {
        let end = (rect.left() + rect.width() * part).min(to);
        if end > from {
            let first = from == rect.left();
            let r = if first { CornerRadius { nw: round.nw, sw: round.sw, ne: 0, se: 0 } } else { CornerRadius::ZERO };
            p.rect_filled(Rect::from_min_max(pos2(from, rect.top()), pos2(end, rect.bottom())), r, color);
            from = end;
        }
    }
}

/// How much of something is done.
pub fn progress(ui: &mut Ui, how: f32) {
    let (rect, _) = ui.allocate_exact_size(vec2(ui.available_width(), 6.0), Sense::hover());
    let l = look();
    ui.painter().rect_filled(rect, CornerRadius::same(3), l.default);
    let mut done = rect;
    done.set_width(rect.width() * how.clamp(0.0, 1.0));
    ui.painter().rect_filled(done, CornerRadius::same(3), l.accent);
}

/// Something is being waited for. It draws ten times a second, no more.
pub fn spinner(ui: &mut Ui, size: f32) {
    let (rect, _) = ui.allocate_exact_size(Vec2::splat(size), Sense::hover());
    let turn = (ui.input(|i| i.time) * 10.0).floor() as f32 / 10.0 * std::f32::consts::TAU;
    let r = size / 2.0 - 1.5;
    let points = (0..=18).map(|i| rect.center() + r * Vec2::angled(turn + i as f32 / 18.0 * 4.4)).collect();
    ui.painter().line(points, Stroke::new(2.0, look().accent));
    ui.ctx().request_repaint_after_secs(0.1);
}

/// One among several, all of them seen: the position of the one that was pressed, if it was not the chosen one already.
pub fn choice<S: AsRef<str>>(ui: &mut Ui, label: &str, options: &[S], chosen: Option<usize>) -> Option<usize> {
    let mut picked = None;
    ui.vertical(|ui| {
        ui.spacing_mut().item_spacing = vec2(8.0, 8.0);
        if !label.is_empty() {
            ui.label(egui::RichText::new(label).font(crate::look::semibold(14.0)));
        }
        ui.horizontal_wrapped(|ui| {
            for (i, o) in options.iter().enumerate() {
                let on = Some(i) == chosen;
                let b = crate::Button::new(o.as_ref()).kind(if on { crate::Kind::Lit } else { crate::Kind::Secondary }).selected(on);
                if b.clicked(ui) && !on {
                    picked = Some(i);
                }
            }
        });
    });
    picked
}
