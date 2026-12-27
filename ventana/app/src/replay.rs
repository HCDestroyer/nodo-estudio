//! What just happened, seen again.
use egui::{pos2, vec2, Context, CornerRadius, Rect, Role, Sense, Ui, WidgetInfo};
use reelstore_ui::{body, card, checkbox, fit, flow, font, grid, icons, look, muted, row, rows, semibold, slider, tabs, toggle_row, Button, Dialog, Icon, Kind};
use serde_json::json;

use crate::clock::{clock, hour_exact};
use crate::cx::{Cx, AMBER};
use crate::model::{Replay, State};

const LASTS: [i64; 3] = [4, 8, 15];
const SPEEDS: [(i64, &str); 3] = [(100, "Normal"), (50, "Lenta"), (25, "Muy lenta")];
const MOVES: [&str; 8] = ["camera", "phone", "stream", "screen", "window", "video", "web", "mix"];

#[derive(Default)]
pub struct ReplayPanel {
    setup: Option<Replay>,
    tab: &'static str,
}

/// The source that a key repeats: what is on air, when it is kept, or the first that is.
pub fn main_replay(s: &State) -> Option<&str> {
    let mut held = s.replay.sources.iter().filter(|id| s.again.held.get(*id).copied().unwrap_or(0) > 1);
    held.clone().find(|id| **id == s.program).or_else(|| held.next()).map(String::as_str)
}

fn name<'a>(s: &'a State, id: &str) -> &'a str {
    if id == "program" {
        "Programa"
    } else {
        s.take(id).map_or("", |t| &t.name)
    }
}

/// What is being repeated, and the way back: it is seen wherever the person is.
pub fn replay_now(ui: &mut Ui, cx: &mut Cx) {
    let Some(p) = &cx.s.again.playing else { return };
    let rest = if p.ends > 0 { format!(". Vuelve en {}", clock(((p.ends - cx.now).max(0) as f64 / 1000.0).ceil())) } else { ". Preparando".into() };
    let text = p.name.clone();
    row(
        ui,
        |ui| {
            if Button::new("Volver ya").icon(Icon::Undo2).height(46.0).clicked(ui) {
                cx.act(json!({ "do": "stopReplay" }));
            }
        },
        |ui| {
            ui.spacing_mut().item_spacing.x = 0.0;
            ui.label(body(format!("Repitiendo {text}")).font(semibold(14.0)));
            ui.label(muted(rest));
        },
    );
}

impl ReplayPanel {
    fn set(&self, cx: &mut Cx, r: &Replay) {
        cx.act(json!({ "do": "setReplay", "replay": r }));
    }

    fn open(&mut self, s: &State) {
        self.setup = Some(Replay { on: true, ..s.replay.clone() });
    }

    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let s = cx.s;
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 12.0;
            if !s.replay.on {
                ui.label(muted("Guarda los últimos segundos de las cámaras que elijas y los pasa otra vez al aire, más lento si quieres. Al terminar vuelve solo."));
                if Button::secondary("Activar repetición").icon(Icon::History).clicked(ui) {
                    self.open(s);
                }
                return;
            }
            flow(ui, |ui| {
                ui.spacing_mut().item_spacing.x = 4.0;
                for v in LASTS.into_iter().filter(|v| *v <= s.replay.seconds) {
                    let on = s.replay.last == v;
                    if Button::new(&format!("{v} s")).kind(if on { Kind::Primary } else { Kind::Secondary }).small().height(36.0).selected(on).clicked(ui) {
                        self.set(cx, &Replay { last: v, ..s.replay.clone() });
                    }
                }
                ui.add_space(8.0);
                for (v, name) in SPEEDS {
                    let on = s.replay.speed == v;
                    if Button::new(name).kind(if on { Kind::Primary } else { Kind::Secondary }).small().height(36.0).selected(on).clicked(ui) {
                        self.set(cx, &Replay { speed: v, ..s.replay.clone() });
                    }
                }
                if Button::icon_only(Icon::Settings2, "Ajustar la repetición").clicked(ui) {
                    self.open(s);
                }
            });
            grid(ui, s.replay.sources.len(), 160.0, 8.0, |ui, i| source(ui, cx, &s.replay.sources[i]));
            let ask = |id: &str| json!({ "do": "playClip", "id": id, "last": s.replay.last, "speed": s.replay.speed });
            rows(ui, s.again.clips.iter().take(8), |ui, c| {
                row(
                    ui,
                    |ui| {
                        if Button::ghost(if c.kept { "Guardada" } else { "Guardar" }).icon(if c.kept { Icon::Check } else { Icon::Download }).small().enabled(!c.kept).clicked(ui) {
                            cx.link.then(json!({ "do": "keepClip", "id": c.id }), |app, _| app.toasts.later("Quedó en la carpeta de tus grabaciones.", reelstore_ui::Tone::Good));
                        }
                        if Button::ghost("Pasar otra vez").icon(Icon::Play).small().clicked(ui) {
                            cx.act(ask(&c.id));
                        }
                    },
                    |ui| {
                        ui.label(body(&c.name));
                        ui.label(muted(hour_exact(c.at)));
                    },
                );
            });
        });
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        let Some(mut r) = self.setup.take() else { return };
        let s = cx.s;
        let (mut save, mut other) = (false, false);
        let ready = !r.sources.is_empty();
        let closed = Dialog::new("Repetición").show(
            ctx,
            |ui| {
                save = Button::new(if s.replay.on { "Guardar" } else { "Encender" }).enabled(ready).clicked(ui);
                other = Button::secondary(if s.replay.on { "Apagar" } else { "Volver" }).clicked(ui);
            },
            |ui| {
                ui.set_min_height(280.0);
                if tabs(ui, &["Qué repetir", "Cómo sale"], &mut self.tab) == "Qué repetir" {
                    ui.label(muted("El estudio guarda en memoria los últimos segundos de lo que elijas. Tocas su botón y sale al aire; al terminar, vuelve solo a la cámara."));
                    ui.vertical(|ui| {
                        ui.spacing_mut().item_spacing.y = 2.0;
                        ui.label(body(format!("Qué se puede repetir (hasta {})", s.again.most)).font(semibold(14.0)));
                        let moving = s.takes.iter().filter(|t| MOVES.contains(&t.kind.as_str())).map(|t| (t.id.as_str(), t.name.as_str()));
                        for (id, name) in std::iter::once(("program", "Programa: lo que estaba al aire")).chain(moving) {
                            let mut on = r.sources.iter().any(|x| x == id);
                            let free = on || (r.sources.len() as i64) < s.again.most;
                            ui.add_enabled_ui(free, |ui| {
                                if checkbox(ui, &mut on, name).changed() {
                                    r.sources.retain(|x| x != id);
                                    if on {
                                        r.sources.push(id.to_owned());
                                    }
                                }
                            });
                        }
                    });
                    return;
                }
                let id = ui.make_persistent_id("kept");
                if let Some((v, _)) = slider(id, "Cuánto se guarda de cada una", r.seconds as f32, 10.0, 60.0).step(5.0).labeled(ui, |v| format!("{v} s")) {
                    r.seconds = v as i64;
                }
                toggle_row(ui, "Poner «REPETICIÓN» sobre la imagen", None, &mut r.tag);
                let memory = (r.sources.len() as f64 * r.seconds as f64 * 1.65).round();
                let smooth = if s.output.fps < 60 { " La cámara lenta se ve más suave si el programa va a 60 cuadros (Destino y ajustes) y la cámara también." } else { "" };
                ui.label(muted(format!("Usa unos {memory} MB de memoria.{smooth} Se repite sin sonido. Con el teclado: R repite la que está al aire.")));
            },
        );
        let off = other && s.replay.on;
        if save || off {
            let r = Replay { on: save, ..r.clone() };
            cx.link.then(json!({ "do": "setReplay", "replay": r }), |app, _| app.live.replay.setup = None);
        }
        if !(closed || other && !off) {
            self.setup = Some(r);
        }
    }
}

/// One of those that are kept: a press and it goes on air.
fn source(ui: &mut Ui, cx: &mut Cx, id: &str) {
    let s = cx.s;
    let held = s.again.held.get(id).copied().unwrap_or(0);
    let bad = s.again.failed.iter().any(|x| x == id);
    let note = if s.again.busy == id && !id.is_empty() {
        "Preparando".into()
    } else if bad {
        "Esta computadora no da para más".into()
    } else if held >= s.replay.seconds {
        format!("Últimos {} s listos", s.replay.seconds)
    } else {
        format!("Guardando: {held} de {} s", s.replay.seconds)
    };
    let l = look();
    let free = held >= 2 && s.again.busy.is_empty();
    let wide = ui.available_width();
    let (r, resp) = ui.allocate_exact_size(vec2(wide, 58.0), if free { Sense::click() } else { Sense::hover() });
    resp.widget_info(|| WidgetInfo::labeled(Role::Button, free, format!("Repetir {}: {note}", name(s, id))));
    let dim = if free { 1.0 } else { 0.55 };
    let title = fit(ui, name(s, id), semibold(14.0), wide - 54.0, 1);
    let under = fit(ui, &note, font(13.0), wide - 28.0, 1);
    let p = ui.painter();
    p.rect_filled(r, CornerRadius::same(l.radius), if resp.hovered() && free { l.surface_tertiary } else { l.default }.gamma_multiply(dim));
    if resp.has_focus() {
        p.rect_stroke(r.expand(2.0), CornerRadius::same(l.radius + 2), egui::Stroke::new(2.0, l.accent), egui::StrokeKind::Outside);
    }
    icons::paint(p, Rect::from_min_size(r.min + vec2(14.0, 11.0), vec2(16.0, 16.0)), Icon::RotateCcw, l.foreground.gamma_multiply(dim));
    p.galley(pos2(r.left() + 38.0, r.top() + 9.0), title, l.foreground.gamma_multiply(dim));
    p.galley(pos2(r.left() + 14.0, r.top() + 32.0), under, if bad { AMBER } else { l.muted });
    if resp.clicked() {
        cx.act(json!({ "do": "again", "id": id, "last": s.replay.last, "speed": s.replay.speed }));
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn repeats_what_is_on_air() {
        let mut s = State { program: "b".into(), ..Default::default() };
        s.replay.sources = vec!["a".into(), "b".into()];
        assert_eq!(main_replay(&s), None);
        s.again.held.insert("a".into(), 9);
        assert_eq!(main_replay(&s), Some("a"));
        s.again.held.insert("b".into(), 9);
        assert_eq!(main_replay(&s), Some("b"));
    }
}
