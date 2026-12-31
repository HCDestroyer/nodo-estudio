//! The top of the window: the panel, the sections, how it goes, and the buttons of the recording and of the air.
use egui::{vec2, Align, Color32, CornerRadius, Layout, Rect, RichText, Sense, Ui};
use reelstore_ui::{ask, body, fit, font, icons, look, semibold, Button, Icon, Kind};
use serde_json::json;

use crate::clock::clock;
use crate::cx::{Cx, View, AIR, AIR_TEXT, AMBER};
use crate::words::{health, Tone};

#[derive(Default)]
pub struct Header {
    ending: bool,
    pub panels: bool,
}

/// The mark of Nodo: three signals that become one.
pub fn mark(ui: &mut Ui, size: f32) {
    let (r, _) = ui.allocate_exact_size(vec2(size, size), Sense::hover());
    let k = size / 120.0;
    let at = |x: f32, y: f32| r.min + vec2(x * k, y * k);
    let l = look();
    let ink = l.accent_foreground;
    let p = ui.painter();
    p.rect_filled(r, CornerRadius::same((28.0 * k) as u8), l.accent);
    let line = egui::Stroke::new(9.0 * k, ink);
    for y in [30.0, 90.0] {
        p.add(egui::epaint::CubicBezierShape::from_points_stroke([at(24.0, y), at(52.0, y), at(52.0, 60.0), at(74.0, 60.0)], false, Color32::TRANSPARENT, line));
    }
    p.line_segment([at(24.0, 60.0), at(74.0, 60.0)], line);
    for y in [30.0, 60.0, 90.0] {
        p.circle_filled(at(24.0, y), 8.0 * k, ink);
    }
    p.circle_filled(at(88.0, 60.0), 17.0 * k, ink);
    p.circle_filled(at(88.0, 60.0), 6.5 * k, l.accent);
}

fn since(cx: &Cx, at: i64) -> String {
    clock(cx.now as f64 / 1000.0 - at as f64)
}

impl Header {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let one = ui.available_width() > 1180.0;
        ui.allocate_ui_with_layout(vec2(ui.available_width(), 44.0), Layout::left_to_right(Align::Center), |ui| {
            ui.spacing_mut().item_spacing.x = 10.0;
            mark(ui, 28.0);
            let who = cx.s.name.as_str();
            let room = if one { 230.0 } else { (ui.available_width() - if cx.s.air.is_some() { 500.0 } else { 390.0 }).max(120.0) };
            ui.allocate_ui_with_layout(vec2(room, 44.0), Layout::left_to_right(Align::Center), |ui| {
                let says = format!("Panel {who}: abrir otro o crear uno");
                if Button::ghost(who).after(Icon::ChevronDown).text_size(16.0).height(40.0).rows(1).name(&says).clicked(ui) {
                    self.panels = true;
                }
                if !one {
                    ui.set_width(room);
                }
            });
            if one {
                sections(ui, cx);
            }
            ui.with_layout(Layout::right_to_left(Align::Center), |ui| {
                ui.spacing_mut().item_spacing.x = 10.0;
                self.buttons(ui, cx);
                if one {
                    state(ui, cx);
                }
            });
        });
        if !one {
            ui.allocate_ui_with_layout(vec2(ui.available_width(), 38.0), Layout::left_to_right(Align::Center), |ui| {
                sections(ui, cx);
                ui.with_layout(Layout::right_to_left(Align::Center), |ui| state(ui, cx));
            });
        }
    }

    fn buttons(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let s = cx.s;
        if let Some(a) = &s.air {
            if Button::new(if a.ending { "Terminando" } else { "Terminar" }).kind(Kind::Danger).height(40.0).enabled(!a.ending && !cx.link.busy("stopAir")).clicked(ui) {
                self.ending = true;
            }
            ui.label(RichText::new(format!("Al aire {}", since(cx, a.since))).font(semibold(14.0)).color(AIR_TEXT));
        } else if Button::new("Salir al aire").height(40.0).rows(1).clicked(ui) {
            *cx.view = View::Review;
            cx.act(json!({ "do": "check" }));
        }
        let text = s.recording.as_ref().map_or("Grabar".into(), |r| format!("Detener grabación {}", since(cx, r.since)));
        let free = !s.recording.as_ref().is_some_and(|r| r.ending) && !cx.link.busy("startRecording") && !cx.link.busy("stopRecording");
        let r = Button::secondary(&text).icon(Icon::Circle).height(40.0).rows(1).enabled(free).show(ui);
        if s.recording.is_some() {
            // The dot is full while it records.
            let at = Rect::from_min_size(r.rect.left_center() + vec2(16.0, -8.0), vec2(16.0, 16.0));
            ui.painter().circle_filled(at.center(), 7.0, AIR);
        }
        if r.clicked() {
            cx.act(json!({ "do": if s.recording.is_some() { "stopRecording" } else { "startRecording" } }));
        }
    }

    pub fn dialogs(&mut self, ctx: &egui::Context, cx: &mut Cx) {
        if !self.ending {
            return;
        }
        if cx.s.air.is_none() {
            self.ending = false;
            return;
        }
        let more = if cx.s.recording.is_some() { " La grabación sigue hasta que la detengas." } else { "" };
        if let Some(yes) = ask(ctx, "¿Terminar la transmisión?", &format!("Quien la esté viendo dejará de recibirla.{more}"), "Terminar", true) {
            self.ending = false;
            if yes {
                cx.act(json!({ "do": "stopAir" }));
            }
        }
    }
}

fn sections(ui: &mut Ui, cx: &mut Cx) {
    ui.spacing_mut().item_spacing.x = 4.0;
    for (v, name, also) in [
        (View::Live, "En vivo", View::Add),
        (View::Graphics, "Gráficos", View::Graphics),
        (View::Auto, "Automático", View::Auto),
        (View::Output, "Destino y ajustes", View::Review),
    ] {
        let on = *cx.view == v || *cx.view == also || v == View::Live && *cx.view == View::Frame;
        if Button::new(name).kind(if on { Kind::Secondary } else { Kind::Ghost }).selected(on).clicked(ui) {
            *cx.view = v;
        }
    }
}

/// One line that says whether something needs care.
fn state(ui: &mut Ui, cx: &mut Cx) {
    let s = cx.s;
    ui.add_space(8.0);
    if s.output.address.is_empty() && s.air.is_none() && !s.save_error && !s.nodo.as_ref().is_some_and(|n| n.closing) && (s.late <= 5.0 || s.warming) {
        if Button::ghost("Elegir a dónde sale").icon(Icon::AlertTriangle).clicked(ui) {
            *cx.view = View::Output;
        }
        return;
    }
    let (tone, text) = health(s);
    let (icon, color) = match tone {
        Tone::Good => (Icon::Check, look().accent),
        Tone::Warn => (Icon::AlertTriangle, AMBER),
        Tone::Bad => (Icon::AlertTriangle, AIR_TEXT),
    };
    let g = fit(ui, &text, font(14.0), (ui.available_width() - 24.0).max(40.0), 2);
    let (r, seen) = ui.allocate_exact_size(vec2(g.size().x + 24.0, g.size().y), Sense::hover());
    ui.painter().galley(r.right_top() - vec2(g.size().x, 0.0), g, look().muted);
    icons::paint(ui.painter(), icons::square(r.left_center(), 16.0), icon, color);
    let enabled = ui.is_enabled();
    seen.widget_info(|| egui::WidgetInfo::labeled(egui::Role::Status, enabled, &text));
}

/// A strip under the header with something to know, and what to do about it. Gives back which button was pressed.
pub fn strip(ui: &mut Ui, text: &str, buttons: &[&str]) -> Option<usize> {
    let l = look();
    let mut pressed = None;
    egui::Frame::new().fill(l.warning_soft).inner_margin(egui::Margin::symmetric(20, 8)).show(ui, |ui| {
        reelstore_ui::row(
            ui,
            |ui| {
                for (i, b) in buttons.iter().enumerate().rev() {
                    let main = i + 1 == buttons.len() && i > 0; // alone, there is nothing to choose
                    if Button::new(b).kind(if main { Kind::Primary } else { Kind::Secondary }).small().clicked(ui) {
                        pressed = Some(i);
                    }
                }
            },
            |ui| ui.add(egui::Label::new(body(text)).wrap()),
        );
    });
    pressed
}
