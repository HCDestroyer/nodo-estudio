//! Pieces that several screens share.
use egui::{vec2, Color32, CornerRadius, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{flow, icons, look, semibold, Field, Icon};

use crate::cx::{colour, ink_over};

/// The usual colours.
pub const COLORS: [&str; 10] = ["#b8ff3d", "#ffffff", "#ffc53d", "#ff7a1a", "#e5383b", "#e0457b", "#7a5cff", "#1f6feb", "#12b5a6", "#0b0c0f"];

/// One of the usual colours, or the exact one of a brand. `typed` is what is being written.
pub fn colours(ui: &mut Ui, value: &mut String, typed: &mut String) -> bool {
    let l = look();
    let before = value.clone();
    ui.vertical(|ui| {
        ui.label(egui::RichText::new("Color").font(semibold(14.0)));
        flow(ui, |ui| {
            for c in COLORS {
                let on = value.eq_ignore_ascii_case(c);
                let (r, resp) = ui.allocate_exact_size(vec2(34.0, 34.0), Sense::click());
                let enabled = ui.is_enabled();
                resp.widget_info(|| WidgetInfo::selected(Role::Button, enabled, on, c));
                let fill = colour(c, Color32::WHITE);
                ui.painter().rect(r.shrink(1.0), CornerRadius::same(17), fill, Stroke::new(1.0, l.fader), StrokeKind::Inside);
                if on {
                    icons::paint(ui.painter(), r.shrink(9.0), Icon::Check, ink_over(fill));
                }
                if resp.hovered() || resp.has_focus() {
                    ui.painter().rect_stroke(r.expand(1.0), CornerRadius::same(18), Stroke::new(2.0, l.accent), StrokeKind::Outside);
                }
                if resp.clicked() {
                    *value = c.to_owned();
                    typed.clear();
                }
            }
        });
        ui.scope(|ui| {
            ui.set_max_width(260.0);
            if Field::new("O el código de tu marca").hint(&before).limit(7).show(ui, typed).changed() {
                let hex = typed.trim().trim_start_matches('#').to_lowercase();
                if hex.len() == 6 && hex.bytes().all(|b| b.is_ascii_hexdigit()) {
                    *value = format!("#{hex}");
                }
            }
        });
    });
    *value != before
}
