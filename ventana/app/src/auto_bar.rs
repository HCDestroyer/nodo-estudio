//! What the studio does by itself, now and next, and the buttons to stop it or to start it.
use egui::{CornerRadius, Frame, Margin, Ui};
use reelstore_ui::{body, flow, look, muted, row, semibold, Button, Icon};
use serde_json::json;

use crate::clock::{clock, hour};
use crate::cx::{Cx, View, AMBER};

pub fn show(ui: &mut Ui, cx: &mut Cx, change: bool) {
    let s = cx.s;
    let c = &s.auto.cameras;
    let ads = !s.auto.ads.items.is_empty();
    let Some(p) = &s.pilot else {
        let cameras = if c.way == "voice" { c.voices.len() + usize::from(!c.wide.is_empty()) > 1 } else { c.steps.len() > 1 };
        let channel = s.auto.channel.lists.iter().any(|l| !l.items.is_empty());
        if !cameras && !channel && !ads {
            return;
        }
        flow(ui, |ui| {
            let text = match c.way.as_str() {
                "beat" => "Cámaras con la música",
                "voice" => "Seguir a quien habla",
                _ => "Cambiar cámaras solo",
            };
            if cameras && Button::secondary(text).icon(Icon::Repeat).clicked(ui) {
                cx.act(json!({ "do": "pilot", "kind": "cameras" }));
            }
            if channel && Button::secondary("Poner el canal").icon(Icon::Play).clicked(ui) {
                cx.act(json!({ "do": "pilot", "kind": "channel" }));
            }
            if ads && Button::secondary("Publicidad").icon(Icon::Megaphone).clicked(ui) {
                cx.act(json!({ "do": "playAds", "on": true }));
            }
        });
        return;
    };
    let what = if p.ads {
        "Publicidad".to_owned()
    } else if p.mode == "channel" {
        if p.list.is_empty() {
            "Canal".into()
        } else {
            format!("Canal: {}", p.list)
        }
    } else {
        match c.way.as_str() {
            "beat" => "Cámaras con la música",
            "voice" => "La cámara sigue a quien habla",
            _ => "Cambio de cámaras",
        }
        .into()
    };
    let name = |take: &str, file: &str| s.take(take).map_or(file.to_owned(), |t| t.name.clone());
    let (now, next) = (name(&p.take, &p.name), name(&p.next_take, &p.next));
    let mut rest = String::new();
    if !now.is_empty() {
        rest.push_str(&format!(". {now}"));
        if p.ends > 0 {
            rest.push_str(&format!(", quedan {}", clock(((p.ends - cx.now).max(0) as f64 / 1000.0).ceil())));
        }
    } else if p.mode == "channel" {
        rest.push_str(". En espera");
    }
    if !next.is_empty() {
        rest.push_str(&format!(". Sigue {next}"));
    }
    let l = look();
    Frame::new().fill(l.surface).corner_radius(CornerRadius::same(l.radius_card)).inner_margin(Margin::symmetric(16, 12)).show(ui, |ui| {
        ui.set_width(ui.available_width());
        let mut buttons = |ui: &mut Ui| {
            // From right to left.
            if change && Button::ghost("Ajustar").clicked(ui) {
                *cx.view = View::Auto;
            }
            if !p.mode.is_empty() && Button::secondary("Detener").icon(Icon::Square).clicked(ui) {
                cx.link.act(json!({ "do": "pilot", "kind": "" }));
            }
            if !p.held && Button::secondary("Siguiente").icon(Icon::SkipForward).clicked(ui) {
                cx.link.act(json!({ "do": "pilotNext" }));
            }
            if p.ads {
                if Button::secondary("Terminar publicidad").clicked(ui) {
                    cx.link.act(json!({ "do": "playAds", "on": false }));
                }
            } else if ads && Button::secondary("Publicidad").icon(Icon::Megaphone).clicked(ui) {
                cx.link.act(json!({ "do": "playAds", "on": true }));
            }
            if p.held && Button::new("Seguir").icon(Icon::Play).clicked(ui) {
                cx.link.act(json!({ "do": "pilotOn" }));
            }
        };
        let words = |ui: &mut Ui| {
            ui.vertical(|ui| {
                ui.spacing_mut().item_spacing.y = 2.0;
                ui.horizontal_wrapped(|ui| {
                    ui.spacing_mut().item_spacing.x = 0.0;
                    ui.label(body(&what).font(semibold(14.0)));
                    ui.label(if p.held { body(". En pausa: cambiaste a mano.").color(AMBER) } else { muted(&rest) });
                });
                if p.block > 0 {
                    ui.label(muted(format!("Próximo horario: {}", hour(p.block))));
                }
                if !p.skipped.is_empty() {
                    ui.label(body(format!("No se pudo pasar «{}». Revisa que el archivo siga en su carpeta.", p.skipped)).color(AMBER));
                }
            });
        };
        if ui.available_width() > 760.0 {
            row(ui, buttons, words);
        } else {
            words(ui);
            ui.with_layout(egui::Layout::right_to_left(egui::Align::Center), |ui| buttons(ui));
        }
    });
}
