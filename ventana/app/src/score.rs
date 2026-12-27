//! The scoreboards and stopwatches of the library, under the hand of who keeps the score.
use egui::{vec2, Context, CornerRadius, Frame, Margin, Sense, Ui};
use reelstore_ui::{ask, body, bold, card, flow, grid, heading, look, muted, row, semibold, Button, Dialog, Field, Icon, Kind};
use serde_json::json;

use crate::cx::{colour, Cx};
use crate::game::{reads, said, sport, turns_in, typed, Sport};
use crate::model::{Graphic, Score, Team, Watch};

#[derive(Default)]
pub struct Games {
    /// The time being put by hand: of which one, and what is written.
    time: Option<(String, String)>,
    /// The one that would start again, and the second it would start from.
    zero: Option<(String, i64)>,
}

fn play(cx: &mut Cx, id: &str, kind: &str, n: i64, sec: i64) {
    cx.act(json!({ "do": "play", "id": id, "kind": kind, "n": n, "sec": sec }));
}

/// The button that puts a graphic on the picture or takes it away.
pub fn shown(ui: &mut Ui, cx: &mut Cx, g: &Graphic) {
    if Button::new(if g.on { "En pantalla" } else { "Mostrar" }).kind(if g.on { Kind::Lit } else { Kind::Secondary }).height(40.0).enabled(!cx.s.no_web).selected(g.on).clicked(ui)
    {
        cx.act(json!({ "do": "showGraphic", "id": g.id, "on": !g.on }));
    }
}

impl Games {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let s = cx.s;
        ui.spacing_mut().item_spacing.y = 12.0;
        for g in s.graphics.iter().filter(|g| g.kind == "score" && g.score.is_some() || g.kind == "timer") {
            ui.push_id(&g.id, |ui| {
                card(ui, |ui| {
                    ui.spacing_mut().item_spacing.y = 12.0;
                    row(ui, |ui| shown(ui, cx, g), |ui| ui.label(heading(&g.name)));
                    if let Some(c) = &g.score {
                        self.game(ui, cx, g, c);
                    } else {
                        flow(ui, |ui| {
                            self.watch(ui, cx, g);
                            if Button::ghost("Desde el principio").icon(Icon::RotateCcw).height(40.0).clicked(ui) {
                                play(cx, &g.id, "time", 0, g.watch.as_ref().map_or(0, |w| if w.down { w.length } else { 0 }));
                            }
                        });
                    }
                })
            });
        }
    }

    /// The time, to run it, to stop it and to put it by hand.
    fn watch(&mut self, ui: &mut Ui, cx: &mut Cx, g: &Graphic) {
        let Some(w) = &g.watch else { return };
        if let Some(ms) = turns_in(w, cx.now) {
            ui.ctx().request_repaint_after(std::time::Duration::from_millis(ms));
        }
        let t = ui.painter().layout_no_wrap(said(reads(w, cx.now)), bold(24.0), look().foreground);
        let (r, _) = ui.allocate_exact_size(vec2(t.size().x.max(76.0), 44.0), Sense::hover());
        ui.painter().galley(egui::pos2(r.left(), r.center().y - t.size().y / 2.0), t, look().foreground);
        let (text, icon, kind) = if w.on { ("Parar", Icon::Pause, Kind::Secondary) } else { ("Correr", Icon::Play, Kind::Primary) };
        if Button::new(text).icon(icon).kind(kind).height(44.0).clicked(ui) {
            play(cx, &g.id, "clock", i64::from(!w.on), -1);
        }
        if Button::icon_only(Icon::Pencil, "Poner el tiempo a mano").height(44.0).clicked(ui) {
            self.time = Some((g.id.clone(), said(reads(w, cx.now))));
        }
    }

    fn game(&mut self, ui: &mut Ui, cx: &mut Cx, g: &Graphic, c: &Score) {
        let sp = sport(&c.sport);
        grid(ui, 2, 190.0, 12.0, |ui, i| {
            if i == 0 {
                side(ui, cx, g, &c.home, "home", &sp, "Local");
            } else {
                side(ui, cx, g, &c.away, "away", &sp, "Visita");
            }
        });
        let start = |from: i64| match &g.watch {
            Some(Watch { down: true, length, .. }) => *length,
            _ => from,
        };
        flow(ui, |ui| {
            if c.timed {
                self.watch(ui, cx, g);
                ui.add_space(8.0);
            }
            for (i, p) in sp.periods.iter().enumerate() {
                let on = i as i64 == c.period;
                if Button::new(&p.short).kind(if on { Kind::Primary } else { Kind::Secondary }).small().height(38.0).name(&p.name).tip(&p.name).selected(on).clicked(ui) && !on {
                    play(cx, &g.id, "period", i as i64, start(p.from));
                }
            }
            if sp.adds {
                ui.add_space(8.0);
                ui.label(muted("Añadido"));
                if Button::icon_only(Icon::Minus, "Un minuto menos").enabled(c.added > 0).clicked(ui) {
                    play(cx, &g.id, "added", -1, -1);
                }
                ui.label(body(format!("+{}", c.added)).font(semibold(14.0)));
                if Button::icon_only(Icon::Plus, "Un minuto más").clicked(ui) {
                    play(cx, &g.id, "added", 1, -1);
                }
            }
            if Button::ghost("Partido nuevo").icon(Icon::RotateCcw).height(38.0).clicked(ui) {
                self.zero = Some((g.id.clone(), start(0)));
            }
        });
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        if let Some((id, from)) = self.zero.clone() {
            if let Some(yes) = ask(ctx, "¿Poner todo en cero?", "Se borran los puntos y el tiempo. Los equipos se quedan.", "Poner en cero", true) {
                self.zero = None;
                if yes {
                    play(cx, &id, "zero", 0, from);
                }
            }
        }
        let Some((id, text)) = &mut self.time else { return };
        let (mut back, mut put, mut entered) = (false, false, false);
        let sec = typed(text);
        let closed = Dialog::new("Poner el tiempo").width(400.0).show(
            ctx,
            |ui| {
                put = Button::new("Poner").enabled(sec.is_some()).clicked(ui);
                back = Button::secondary("Volver").clicked(ui);
            },
            |ui| {
                let r = Field::new("Minutos y segundos")
                    .hint("12:30")
                    .limit(8)
                    .focus(true)
                    .error((sec.is_none() && !text.is_empty()).then_some("Escríbelo así: 12:30."))
                    .show(ui, text);
                entered = r.lost_focus() && ui.input(|i| i.key_pressed(egui::Key::Enter)) && sec.is_some();
            },
        );
        put |= entered;
        if let (true, Some(sec)) = (put, sec) {
            play(cx, id, "time", 0, sec);
        }
        if put || back || closed {
            self.time = None;
        }
    }
}

/// A team with its points, big enough to be pressed without looking.
fn side(ui: &mut Ui, cx: &mut Cx, g: &Graphic, t: &Team, which: &str, sp: &Sport, title: &str) {
    let l = look();
    let name = if t.name.is_empty() { title } else { &t.name };
    Frame::new().fill(l.surface_secondary).corner_radius(CornerRadius::same(12)).inner_margin(Margin::same(12)).show(ui, |ui| {
        ui.set_width(ui.available_width());
        row(
            ui,
            |ui| ui.label(body(t.points.to_string()).font(bold(28.0))),
            |ui| {
                let (r, _) = ui.allocate_exact_size(vec2(6.0, 20.0), Sense::hover());
                ui.painter().rect_filled(r, CornerRadius::same(3), colour(&t.color, l.muted));
                ui.label(body(name).font(semibold(14.5)));
            },
        );
        ui.horizontal(|ui| {
            let n = sp.by.len() as f32;
            let wide = (ui.available_width() - 56.0 - 8.0 * (n - 1.0)) / n;
            for by in sp.by {
                if Button::new(&format!("+{by}")).name(&format!("Sumar {by} a {name}")).text_size(18.0).height(48.0).min_width(wide).clicked(ui) {
                    play(cx, &g.id, which, *by, -1);
                }
            }
            if Button::icon_only(Icon::Minus, &format!("Restar 1 a {name}")).kind(Kind::Secondary).height(48.0).enabled(t.points > 0).clicked(ui) {
                play(cx, &g.id, which, -1, -1);
            }
        });
        if !sp.extra.is_empty() {
            let more = format!("{which}Extra");
            row(
                ui,
                |ui| {
                    if Button::icon_only(Icon::Plus, &format!("Sumar 1 a {} de {name}", sp.extra.to_lowercase())).clicked(ui) {
                        play(cx, &g.id, &more, 1, -1);
                    }
                    ui.label(body(t.extra.to_string()).font(semibold(14.0)));
                    if Button::icon_only(Icon::Minus, &format!("Quitar 1 a {} de {name}", sp.extra.to_lowercase())).enabled(t.extra > 0).clicked(ui) {
                        play(cx, &g.id, &more, -1, -1);
                    }
                },
                |ui| ui.label(muted(sp.extra)),
            );
        }
    });
}
