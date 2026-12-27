//! The parts of a window, one at a time.
use egui::{epaint::RectShape, CornerRadius, Rect, Shape, Ui};

use crate::button::{Button, Kind};
use crate::layout::flow;
use crate::look::look;

/// Shows the names of the parts and says which one is open, that is kept in `open`. If that one is not there, it is the first.
pub fn tabs<'a>(ui: &mut Ui, names: &[&'a str], open: &mut &'a str) -> &'a str {
    if !names.contains(open) {
        *open = names.first().copied().unwrap_or_default();
    }
    let l = look();
    let back = ui.painter().add(Shape::Noop);
    let from = ui.cursor().min;
    let mut end = from;
    ui.add_space(4.0);
    ui.horizontal(|ui| {
        ui.spacing_mut().item_spacing.x = 0.0;
        ui.add_space(4.0);
        ui.vertical(|ui| {
            ui.set_max_width(ui.available_width() - 4.0);
            flow(ui, |ui| {
                ui.spacing_mut().item_spacing = egui::vec2(2.0, 2.0);
                for name in names {
                    let on = name == open;
                    let (back, ink) = if on { (l.fader, l.foreground) } else { (l.default, l.muted) };
                    let b = Button::new(name).kind(Kind::Ghost).small().rows(1).selected(on).colors(back, ink);
                    let r = b.show(ui);
                    end = end.max(r.rect.max);
                    if r.clicked() {
                        *open = name;
                    }
                }
            });
        });
    });
    ui.painter().set(back, Shape::Rect(RectShape::filled(Rect::from_min_max(from, end + egui::vec2(4.0, 4.0)), CornerRadius::same(l.radius), l.default)));
    ui.add_space(4.0);
    open
}
