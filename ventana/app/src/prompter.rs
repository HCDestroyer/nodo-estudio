//! The text that who speaks reads in front of the camera.
use egui::{pos2, vec2, Color32, Context, CornerRadius, Sense, Stroke, Ui};
use reelstore_ui::{card, flow, heading, look, muted, row, semibold, slider, toggle_row, Button, Dialog, Field, Icon, Kind};
use serde_json::json;

use crate::cx::Cx;
use crate::model::Prompter;

#[derive(Default)]
pub struct PrompterPanel {
    editing: Option<Prompter>,
    /// Where it is seen, that goes after where it should be.
    shown: f64,
}

/// Where it is, in heights of its letter (as in estudio/prompter.go).
pub fn place(p: &Prompter, now: i64) -> f64 {
    if p.on {
        p.pos + (now - p.at).max(0) as f64 / 10_000.0 * p.speed as f64
    } else {
        p.pos
    }
}

fn prompt(cx: &mut Cx, kind: &str, n: i64) {
    cx.act(json!({ "do": "prompt", "kind": kind, "n": n }));
}

impl PrompterPanel {
    pub fn edit(&mut self, p: &Prompter) {
        self.editing = Some(Prompter { show: true, ..p.clone() });
    }

    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let p = &cx.s.prompter;
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 12.0;
            row(
                ui,
                |ui| {
                    if Button::ghost("Texto").icon(Icon::Pencil).clicked(ui) {
                        self.edit(p);
                    }
                    if Button::ghost("Abrir en otra pantalla").icon(Icon::ExternalLink).clicked(ui) {
                        cx.act(json!({ "do": "openPrompter" }));
                    }
                },
                |ui| ui.label(heading("Apuntador")),
            );
            self.running(ui, p, cx.now);
            flow(ui, |ui| {
                let (text, icon, kind) = if p.on { ("Parar", Icon::Pause, Kind::Secondary) } else { ("Correr", Icon::Play, Kind::Primary) };
                if Button::new(text).icon(icon).kind(kind).height(46.0).enabled(!p.text.is_empty()).clicked(ui) {
                    prompt(cx, "run", i64::from(!p.on));
                }
                if Button::icon_only(Icon::ChevronsUp, "Subir unas líneas").kind(Kind::Secondary).height(46.0).clicked(ui) {
                    prompt(cx, "step", -3);
                }
                if Button::icon_only(Icon::ChevronsDown, "Bajar unas líneas").kind(Kind::Secondary).height(46.0).clicked(ui) {
                    prompt(cx, "step", 3);
                }
                if Button::secondary("Más lento").height(46.0).enabled(p.speed > 2).clicked(ui) {
                    prompt(cx, "speed", -1);
                }
                if Button::secondary("Más rápido").height(46.0).enabled(p.speed < 40).clicked(ui) {
                    prompt(cx, "speed", 1);
                }
                if Button::ghost("Al principio").icon(Icon::RotateCcw).height(46.0).clicked(ui) {
                    prompt(cx, "start", 0);
                }
            });
        });
    }

    /// The text that runs. It is drawn thirty times a second, and only while it moves.
    fn running(&mut self, ui: &mut Ui, p: &Prompter, now: i64) {
        let wide = ui.available_width();
        let (r, _) = ui.allocate_exact_size(vec2(wide, wide / 3.0), Sense::hover());
        let paint = ui.painter().with_clip_rect(r.intersect(ui.clip_rect()));
        paint.rect_filled(r, CornerRadius::same(8), Color32::BLACK);
        let em = r.height() * p.size.max(16) as f32 / 100.0;
        let text = if p.text.is_empty() { "Escribe el texto." } else { &p.text };
        let mut job = egui::text::LayoutJob::simple(text.to_owned(), semibold(em), Color32::WHITE, wide * 0.9);
        for s in &mut job.sections {
            s.format.line_height = Some(em * 1.35);
        }
        let g = ui.painter().layout_job(job);
        let want = place(p, now);
        let far = (want - self.shown).abs();
        self.shown = if far > 12.0 { want } else { self.shown + (want - self.shown) * 0.35 };
        if p.on || far > 0.01 {
            ui.ctx().request_repaint_after_secs(1.0 / 30.0);
        }
        let top = r.top() + r.height() * 0.3;
        let up = (self.shown as f32 * em).min((g.size().y - em).max(0.0));
        paint.galley(pos2(r.left() + wide * 0.05, top - up), g, Color32::WHITE);
        paint.hline(r.x_range(), top, Stroke::new(2.0, look().accent.gamma_multiply(0.6)));
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        let Some(mut p) = self.editing.take() else { return };
        let had = cx.s.prompter.show;
        let (mut save, mut other) = (false, false);
        let closed = Dialog::new("Apuntador").width(640.0).show(
            ctx,
            |ui| {
                save = Button::new("Guardar").clicked(ui);
                other = Button::secondary(if had { "Quitar" } else { "Volver" }).clicked(ui);
            },
            |ui| {
                Field::new("Texto que se lee").rows(12).show(ui, &mut p.text);
                let id = ui.make_persistent_id("size");
                if let Some((v, _)) = slider(id, "Tamaño de letra", p.size as f32, 5.0, 25.0).labeled(ui, |v| format!("{v} %")) {
                    p.size = v as i64;
                }
                toggle_row(ui, "Al revés, para un vidrio frente a la cámara", None, &mut p.mirror);
                ui.label(muted(
                    "Ábrelo en otra pantalla de esta computadora, o en una tableta: enciende el mando (en Destino y ajustes, Más ajustes), escanea el código y toca «Apuntador».",
                ));
            },
        );
        let off = other && had;
        if save || off {
            let p = Prompter { show: save, ..p.clone() };
            cx.link.then(json!({ "do": "setPrompter", "prompter": p }), |app, _| app.live.prompter.editing = None);
        }
        if !(closed || other && !off) {
            self.editing = Some(p);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn runs_by_itself() {
        let mut p = Prompter { pos: 4.0, at: 1000, speed: 8, ..Default::default() };
        assert_eq!(place(&p, 11_000), 4.0);
        p.on = true;
        assert_eq!(place(&p, 11_000), 12.0);
        assert_eq!(place(&p, 500), 4.0);
    }
}
