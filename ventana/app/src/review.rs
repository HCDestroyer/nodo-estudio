//! Looks at everything before the air: what fails is seen here and not by the audience.
use egui::{vec2, Sense, Ui};
use reelstore_ui::{body, bold, card, flow, icons, look, muted, row, rows, semibold, spinner, Button, Icon};
use serde_json::json;

use crate::cx::{Cx, View, AIR_TEXT, AMBER};
use crate::pieces::page;
use crate::sound::Sound;
use crate::words::{check_words, Fix};

pub fn show(ui: &mut Ui, cx: &mut Cx, sound: &mut Sound) {
    let s = cx.s;
    let none = Vec::new();
    let checks = s.review.checks.as_ref().unwrap_or(&none);
    let any = |state: &str| checks.iter().any(|c| c.state == state);
    // A server that does not answer now may answer in a while, and the program keeps calling: only what cannot start stops it.
    let cannot = checks.iter().any(|c| c.id == "server" && (c.why == "none" || c.why == "address"));
    let head = if s.review.running {
        "Revisando todo"
    } else if checks.is_empty() {
        "Revisión"
    } else if any("bad") {
        "Hay algo que arreglar"
    } else if any("warn") {
        "Puedes salir, pero mira esto"
    } else {
        "Todo listo para salir"
    };
    page(ui, 768.0, |ui| {
        ui.label(body(head).font(bold(23.0)));
        card(ui, |ui| {
            rows(ui, checks, |ui, c| {
                let (title, text, fix) = check_words(c, s);
                row(
                    ui,
                    |ui| {
                        let Some(fix) = fix.filter(|_| c.state != "ok") else { return };
                        let says = match fix {
                            _ if c.id == "server" || c.id == "platforms" => "Elegir destino",
                            Fix::Live => "Ver las escenas",
                            Fix::Sound => "Elegir sonido",
                            Fix::Output => "Abrir ajustes",
                            Fix::Add => "Agregar escena",
                            Fix::Windows => "Abrir en Windows",
                        };
                        if Button::secondary(says).clicked(ui) {
                            if fix == Fix::Windows {
                                cx.act(json!({ "do": "openWindows", "id": c.id }));
                                return;
                            }
                            *cx.view = match fix {
                                Fix::Output => View::Output,
                                Fix::Add => View::Add,
                                _ => View::Live,
                            };
                            if fix == Fix::Sound {
                                sound.open(cx);
                            }
                        }
                    },
                    |ui| {
                        let (icon, ink) = match c.state.as_str() {
                            "ok" => (Icon::CheckCircle2, look().accent),
                            "warn" => (Icon::AlertTriangle, AMBER),
                            _ => (Icon::CircleX, AIR_TEXT),
                        };
                        if c.state == "busy" {
                            spinner(ui, 24.0);
                        } else {
                            let (r, _) = ui.allocate_exact_size(vec2(24.0, 24.0), Sense::hover());
                            icons::paint(ui.painter(), r, icon, ink);
                        }
                        ui.add_space(4.0);
                        ui.vertical(|ui| {
                            ui.spacing_mut().item_spacing.y = 2.0;
                            ui.label(body(title).font(semibold(15.0)));
                            ui.label(muted(text));
                        });
                    },
                );
            });
        });
        flow(ui, |ui| {
            let go = |cx: &mut Cx, what: &str| cx.link.then(json!({ "do": what }), |app, _| app.view = View::Live);
            let text = if s.review.running && !cannot { "Salir sin esperar" } else { "Salir al aire" };
            if Button::new(text).text_size(16.0).height(52.0).enabled(!cx.link.busy("startAir") && !cannot && s.air.is_none() && !checks.is_empty()).clicked(ui) {
                go(cx, "startAir");
            }
            if s.recording.is_none() && Button::secondary("Ensayar sin publicar").height(52.0).clicked(ui) {
                go(cx, "startRecording");
            }
            if Button::ghost("Revisar otra vez").height(52.0).enabled(!s.review.running).clicked(ui) {
                cx.act(json!({ "do": "check" }));
            }
            if Button::ghost("Volver").height(52.0).clicked(ui) {
                *cx.view = View::Live;
            }
        });
        ui.label(muted("El ensayo solo graba en esta computadora: nadie lo ve."));
    });
}
