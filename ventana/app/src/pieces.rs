//! Pieces that several screens share.
use egui::{vec2, Color32, ColorImage, CornerRadius, Frame, Margin, Role, ScrollArea, Sense, Stroke, StrokeKind, TextureHandle, TextureOptions, Ui, WidgetInfo};
use reelstore_ui::{body, flow, heading, icons, look, muted, row, row_of, semibold, slider, Button, Field, Icon};

use crate::cx::{colour, ink_over, Cx, AIR_TEXT};
use crate::model::Item;

/// A screen that is read from top to bottom, never wider than it is comfortable.
pub fn page<R>(ui: &mut Ui, width: f32, add: impl FnOnce(&mut Ui) -> R) -> R {
    let out = ScrollArea::vertical().auto_shrink(false).show(ui, |ui| {
        let room = ui.available_width();
        let wide = width.min(room - 40.0);
        ui.horizontal(|ui| {
            ui.spacing_mut().item_spacing.x = 0.0;
            ui.add_space((room - wide) / 2.0);
            ui.vertical(|ui| {
                ui.set_width(wide);
                ui.spacing_mut().item_spacing.y = 20.0;
                ui.add_space(12.0);
                let r = add(ui);
                ui.add_space(20.0);
                r
            })
            .inner
        })
        .inner
    });
    out.inner
}

/// The name of a part, what it is for, and maybe a button at its right that was pressed.
pub fn title(ui: &mut Ui, name: &str, help: &str, button: Option<(Icon, &str)>) -> bool {
    let mut pressed = false;
    row(
        ui,
        |ui| {
            if let Some((icon, text)) = button {
                pressed = Button::ghost(text).icon(icon).small().clicked(ui);
            }
        },
        |ui| {
            ui.vertical(|ui| {
                ui.spacing_mut().item_spacing.y = 4.0;
                ui.label(heading(name));
                if !help.is_empty() {
                    ui.label(muted(help));
                }
            });
        },
    );
    pressed
}

/// Something to know, over a colour that is seen.
pub fn note(ui: &mut Ui, text: &str) {
    Frame::new().fill(look().warning_soft).corner_radius(CornerRadius::same(12)).inner_margin(Margin::symmetric(16, 12)).show(ui, |ui| {
        ui.set_width(ui.available_width());
        ui.label(body(text));
    });
}

/// Why something cannot be.
pub fn wrong(ui: &mut Ui, text: &str) {
    if !text.is_empty() {
        ui.label(body(text).color(AIR_TEXT));
    }
}

pub fn seconds(v: i64) -> String {
    match (v / 60, v % 60) {
        (0, s) => format!("{s} s"),
        (m, 0) => format!("{m} min"),
        (m, s) => format!("{m} min {s} s"),
    }
}

/// The same for a value with halves.
pub fn range_of(ui: &mut Ui, name: &str, value: &mut f64, min: f32, max: f32, step: f32, says: impl Fn(f64) -> String) -> bool {
    let id = ui.make_persistent_id(("range", name));
    match slider(id, name, *value as f32, min, max).step(step).labeled(ui, |v| says(v as f64)) {
        Some((v, _)) if v as f64 != *value => {
            *value = v as f64;
            true
        }
        _ => false,
    }
}

/// A value on its slider, with its words. Says whether it changed.
pub fn range(ui: &mut Ui, name: &str, value: &mut i64, min: i64, max: i64, step: i64, says: impl Fn(i64) -> String) -> bool {
    let id = ui.make_persistent_id(("range", name));
    match slider(id, name, *value as f32, min as f32, max as f32).step(step as f32).labeled(ui, |v| says(v.round() as i64)) {
        Some((v, _)) if v.round() as i64 != *value => {
            *value = v.round() as i64;
            true
        }
        _ => false,
    }
}

/// The pictures and videos of something, in their order. Says whether they changed.
pub fn items(ui: &mut Ui, cx: &mut Cx, list: &mut Vec<Item>) -> bool {
    let n = list.len();
    let mut changed = false;
    let mut order: Option<(usize, i32)> = None;
    reelstore_ui::rows(ui, list.iter_mut().enumerate(), |ui, (i, it)| {
        ui.push_id((i, &it.file), |ui| {
            row_of(
                ui,
                46.0,
                |ui| {
                    ui.spacing_mut().item_spacing.x = 0.0;
                    for (icon, says, by, on) in [(Icon::Trash2, "Quitar", 0, true), (Icon::ArrowDown, "Bajar", 1, i + 1 < n), (Icon::ArrowUp, "Subir", -1, i > 0)] {
                        if Button::icon_only(icon, &format!("{says} {}", it.name)).enabled(on).clicked(ui) {
                            order = Some((i, by));
                        }
                    }
                },
                |ui| {
                    let (r, _) = ui.allocate_exact_size(vec2(80.0, 46.0), Sense::hover());
                    cx.thumbs.paint(ui, r, &it.file, it.video);
                    ui.add(egui::Label::new(body(&it.name)).wrap());
                },
            );
            if it.video {
                ui.label(reelstore_ui::small("Dura lo que dura el video. Va sin sonido."));
            } else {
                changed |= range(ui, "Tiempo en pantalla", &mut it.seconds, 2, 60, 1, seconds);
            }
        });
    });
    match order {
        Some((i, 0)) => {
            list.remove(i);
        }
        Some((i, by)) => list.swap(i, (i as i32 + by) as usize),
        None => return changed,
    }
    true
}

/// A code to be read with the camera of a phone.
pub fn code(ui: &mut Ui, text: &str, name: &str) {
    let id = egui::Id::unique(("code", text));
    let kept: Option<TextureHandle> = ui.data(|d| d.get_temp(id));
    let picture = kept.or_else(|| {
        let q = qrcodegen::QrCode::encode_text(text, qrcodegen::QrCodeEcc::Low).ok()?;
        let n = q.size() + 4;
        let dots = (0..n * n).map(|i| if q.get_module(i % n - 2, i / n - 2) { Color32::BLACK } else { Color32::WHITE }).collect();
        let t = ui.ctx().load_texture("code", ColorImage::new([n as usize, n as usize], dots), TextureOptions::NEAREST);
        ui.data_mut(|d| d.insert_temp(id, t.clone()));
        Some(t)
    });
    let side = ui.available_width().min(280.0);
    let (r, resp) = ui.allocate_exact_size(vec2(side, side), Sense::hover());
    let enabled = ui.is_enabled();
    resp.widget_info(|| WidgetInfo::labeled(Role::Image, enabled, name));
    ui.painter().rect_filled(r, CornerRadius::same(12), Color32::WHITE);
    if let Some(t) = picture {
        ui.painter().image(t.id(), r.shrink(8.0), egui::Rect::from_min_max(egui::Pos2::ZERO, egui::pos2(1.0, 1.0)), Color32::WHITE);
    }
}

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
