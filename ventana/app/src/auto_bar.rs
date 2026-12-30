//! What the studio does by itself, now and next, and the buttons to stop it or to start it.
use egui::{CornerRadius, Frame, Margin, Ui};
use reelstore_ui::{body, look, muted, row, semibold, Button, Icon};
use serde_json::json;

use crate::auto_plans::{input_name, ready, uses_mixer};
use crate::clock::{clock, hour};
use crate::cx::{Cx, View, AMBER};
use crate::model::AutoCameras;

/// How a plan is called where it is started and while it goes.
fn called(what: &str, c: &AutoCameras) -> String {
    match c.way.as_str() {
        "beat" => format!("{what} con la música"),
        "voice" => format!("{what} según quién habla"),
        _ => format!("{what} por tiempo"),
    }
}

const SCENES: &str = "Escenas";
const MIXER: &str = "ATEM";
const BOTH: &str = "Escenas y ATEM";

/// One that is going: what it is, how it goes, and what can be done.
fn line(ui: &mut Ui, what: &str, says: &str, held: Option<i64>, more: impl FnOnce(&mut Ui), buttons: impl FnOnce(&mut Ui)) {
    let l = look();
    Frame::new().fill(l.surface).corner_radius(CornerRadius::same(l.radius_card)).inner_margin(Margin::symmetric(16, 10)).show(ui, |ui| {
        ui.set_width(ui.available_width());
        let words = |ui: &mut Ui| {
            ui.vertical(|ui| {
                ui.spacing_mut().item_spacing.y = 2.0;
                ui.horizontal_wrapped(|ui| {
                    ui.spacing_mut().item_spacing.x = 0.0;
                    ui.label(body(what).font(semibold(14.0)));
                    ui.label(match held {
                        Some(0) => body(". En pausa: cambiaste a mano.").color(AMBER),
                        Some(v) => body(format!(". En pausa: cambiaste a mano. Sigue solo a los {v} s de tu último cambio.")).color(AMBER),
                        None => muted(says),
                    });
                });
                more(ui);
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

fn says(now: &str, ends: i64, next: &str, clock_now: i64) -> String {
    let mut out = String::new();
    if !now.is_empty() {
        out.push_str(&format!(". {now}"));
        if ends > 0 {
            out.push_str(&format!(", quedan {}", clock(((ends - clock_now).max(0) as f64 / 1000.0).ceil())));
        }
    }
    if !next.is_empty() {
        out.push_str(&format!(". Sigue {next}"));
    }
    out
}

/// What is going, one line each.
pub fn show(ui: &mut Ui, cx: &mut Cx, change: bool) {
    if cx.s.pilot.is_none() && cx.s.desk_pilot.is_none() {
        return;
    }
    ui.scope(|ui| {
        ui.spacing_mut().item_spacing.y = 10.0;
        scenes(ui, cx, change);
        mixer(ui, cx, change);
    });
}

fn scenes(ui: &mut Ui, cx: &mut Cx, change: bool) {
    let s = cx.s;
    let Some(p) = &s.pilot else { return };
    let ads = !s.auto.ads.items.is_empty();
    let plan = if p.mode == "both" { &s.auto.both } else { &s.auto.cameras };
    let what = match p.mode.as_str() {
        _ if p.ads => "Publicidad".to_owned(),
        "channel" if p.list.is_empty() => "Canal".into(),
        "channel" => format!("Canal: {}", p.list),
        "both" => called(BOTH, plan),
        _ => called(SCENES, plan),
    };
    let name = |take: &str, input: i64, file: &str| {
        if input != 0 {
            return input_name(s, input);
        }
        s.take(take).map_or(file.to_owned(), |t| t.name.clone())
    };
    let now = name(&p.take, p.input, &p.name);
    let now = if now.is_empty() && p.mode == "channel" { "En espera".to_owned() } else { now };
    let text = says(&now, p.ends, &name(&p.next_take, p.next_input, &p.next), cx.now);
    let back = if p.mode == "channel" { 0 } else { plan.back_sec };
    let (link, view) = (&mut *cx.link, &mut *cx.view);
    line(
        ui,
        &what,
        &text,
        p.held.then_some(back),
        |ui| {
            if p.block > 0 {
                ui.label(muted(format!("Próximo horario: {}", hour(p.block))));
            }
            if !p.skipped.is_empty() {
                ui.label(body(format!("No se pudo pasar «{}». Revisa que el archivo siga en su carpeta.", p.skipped)).color(AMBER));
            }
        },
        |ui| {
            // From right to left.
            if change && Button::ghost("Ajustar").clicked(ui) {
                *view = View::Auto;
            }
            if !p.mode.is_empty() && Button::secondary("Detener").icon(Icon::Square).clicked(ui) {
                link.act(json!({ "do": "pilot", "kind": "" }));
            }
            if !p.held && Button::secondary("Siguiente").icon(Icon::SkipForward).clicked(ui) {
                link.act(json!({ "do": "pilotNext" }));
            }
            if p.ads {
                if Button::secondary("Terminar publicidad").clicked(ui) {
                    link.act(json!({ "do": "playAds", "on": false }));
                }
            } else if ads && Button::secondary("Publicidad").icon(Icon::Megaphone).clicked(ui) {
                link.act(json!({ "do": "playAds", "on": true }));
            }
            if p.held && Button::new("Seguir").icon(Icon::Play).clicked(ui) {
                link.act(json!({ "do": "pilotOn" }));
            }
        },
    );
}

fn mixer(ui: &mut Ui, cx: &mut Cx, change: bool) {
    let s = cx.s;
    let Some(p) = &s.desk_pilot else { return };
    let c = &s.auto.mixer;
    let name = |i: i64| if i == 0 { String::new() } else { input_name(s, i) };
    let text = if p.wait { ". El ATEM no responde: sigue en cuanto vuelva.".to_owned() } else { says(&name(p.input), p.ends, &name(p.next), cx.now) };
    let (link, view) = (&mut *cx.link, &mut *cx.view);
    let mut act = |kind: &str| link.act(json!({ "do": "deskPilot", "kind": kind }));
    line(
        ui,
        &called(MIXER, c),
        &text,
        p.held.then_some(c.back_sec),
        |_| (),
        |ui| {
            if change && Button::ghost("Ajustar").name("Ajustar el ATEM").clicked(ui) {
                *view = View::Auto;
            }
            if Button::secondary("Detener").name("Detener el ATEM").icon(Icon::Square).clicked(ui) {
                act("off");
            }
            if p.held {
                if Button::new("Seguir").name("Seguir con el ATEM").icon(Icon::Play).clicked(ui) {
                    act("go");
                }
            } else if !p.wait && Button::secondary("Siguiente").name("Siguiente cámara del ATEM").icon(Icon::SkipForward).clicked(ui) {
                act("next");
            }
        },
    );
}

/// The buttons of what can be started besides what is going, one after another.
pub fn others(ui: &mut Ui, cx: &mut Cx) {
    let s = cx.s;
    let a = &s.auto;
    let mode = s.pilot.as_ref().map_or("", |p| p.mode.as_str());
    let desk = s.mixer.is_some();
    let mut all = Vec::new();
    if mode != "cameras" && ready(&a.cameras) {
        all.push((called(SCENES, &a.cameras), Icon::Repeat, json!({ "do": "pilot", "kind": "cameras" })));
    }
    if desk && s.desk_pilot.is_none() && ready(&a.mixer) && !(mode == "both" && uses_mixer(&a.both)) {
        all.push((called(MIXER, &a.mixer), Icon::Camera, json!({ "do": "deskPilot", "kind": "on" })));
    }
    if desk && mode != "both" && ready(&a.both) {
        all.push((called(BOTH, &a.both), Icon::Combine, json!({ "do": "pilot", "kind": "both" })));
    }
    if mode != "channel" && a.channel.lists.iter().any(|l| !l.items.is_empty()) {
        all.push(("Poner el canal".into(), Icon::Play, json!({ "do": "pilot", "kind": "channel" })));
    }
    if s.pilot.is_none() && !a.ads.items.is_empty() {
        all.push(("Publicidad".into(), Icon::Megaphone, json!({ "do": "playAds", "on": true })));
    }
    for (text, icon, v) in all {
        if Button::secondary(&text).icon(icon).small().clicked(ui) {
            cx.act(v);
        }
    }
}
