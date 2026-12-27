//! The bar of numbers at the bottom: each part opens over it with the mouse, or stays with a click.
use egui::{pos2, vec2, Align, Area, Color32, CornerRadius, Frame, Id, Layout, Margin, Order, Rect, RichText, Role, Sense, Stroke, Ui, WidgetInfo};
use reelstore_ui::{font, icons, look, semibold, small};
use serde_json::json;

use crate::cx::{Cx, AIR_TEXT, AMBER};
use crate::figures::{groups, Figure, Group};
use crate::model::Stats;
use crate::words::Tone;

#[derive(Default)]
pub struct Bar {
    pub now: Option<Stats>,
    asked: Option<f64>,
    held: Option<usize>,
}

fn color(t: Tone) -> Color32 {
    match t {
        Tone::Good => look().foreground,
        Tone::Warn => AMBER,
        Tone::Bad => AIR_TEXT,
    }
}

fn quiet(t: Tone) -> Color32 {
    if t == Tone::Good {
        look().muted
    } else {
        color(t)
    }
}

impl Bar {
    /// `free` is where the monitors end: with the mouse alone nothing goes over them, the air has to be seen.
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, free: f32) {
        let time = ui.input(|i| i.time);
        if self.asked.is_none_or(|t| time - t > 1.9) && !cx.link.busy("stats") {
            self.asked = Some(time);
            cx.link.answer(json!({ "get": "stats" }), |app, r| app.stats.now = r.ok().and_then(|v| serde_json::from_value(v).ok()));
        }
        ui.ctx().request_repaint_after_secs(1.0);
        let g = groups(cx.s, self.now.as_ref(), cx.now);
        let mut rects = Vec::new();
        let room = ui.available_width();
        ui.horizontal_wrapped(|ui| {
            ui.spacing_mut().item_spacing = vec2(8.0, 0.0);
            let wide: Vec<f32> = g.iter().map(|g| width(ui, g)).collect();
            let gap = ((room - wide.iter().sum::<f32>()) / 2.0 - 8.0).max(0.0);
            for (i, x) in g.iter().enumerate() {
                if i > 0 && gap > 0.0 {
                    ui.add_space(gap - 1.0);
                }
                rects.push(part(ui, x, wide[i].min(room), self.held == Some(i)));
            }
        });
        for (i, (rect, over, pressed)) in rects.into_iter().enumerate() {
            if pressed {
                self.held = if self.held == Some(i) { None } else { Some(i) };
            }
            let held = self.held == Some(i);
            if held || over {
                let (r, tall) = card(ui, i, &g[i], rect, held || rect.top() - self.tall(ui, i) - 8.0 > free);
                ui.data_mut(|d| d.insert_temp(Id::unique(("stats tall", i)), tall));
                let away =
                    ui.input(|k| k.key_pressed(egui::Key::Escape) || k.pointer.any_pressed() && k.pointer.interact_pos().is_some_and(|p| !r.contains(p) && !rect.contains(p)));
                if held && away {
                    self.held = None;
                }
            }
        }
    }

    fn tall(&self, ui: &Ui, i: usize) -> f32 {
        ui.data(|d| d.get_temp(Id::unique(("stats tall", i)))).unwrap_or(330.0)
    }
}

fn brief(g: &Group) -> impl Iterator<Item = &Figure> {
    g.figures.iter().filter(|f| f.brief || f.tone != Tone::Good)
}

fn width(ui: &Ui, g: &Group) -> f32 {
    let word = |t: &str| reelstore_ui::text_width(ui, t, font(12.0));
    16.0 + word(g.short) + brief(g).map(|f| 14.0 + 20.0 + word(&f.value)).sum::<f32>()
}

/// An icon and its number for each of the brief ones.
fn part(ui: &mut Ui, g: &Group, wide: f32, held: bool) -> (Rect, bool, bool) {
    let l = look();
    let (r, resp) = ui.allocate_exact_size(vec2(wide, 30.0), Sense::click());
    let enabled = ui.is_enabled();
    resp.widget_info(|| {
        let all = brief(g).map(|f| format!("{} {}", f.name, f.value)).collect::<Vec<_>>().join(", ");
        WidgetInfo::selected(Role::Button, enabled, held, format!("{}: {all}", g.name))
    });
    let p = ui.painter().with_clip_rect(r);
    if resp.hovered() || held || resp.has_focus() {
        p.rect_filled(r, CornerRadius::same(8), l.default);
    }
    let mid = r.center().y;
    let mut x = r.left() + 8.0;
    let word = |x: &mut f32, t: &str, c: Color32| {
        let g = ui.painter().layout_no_wrap(t.to_owned(), font(12.0), c);
        let w = g.size().x;
        p.galley(pos2(*x, mid - g.size().y / 2.0), g, c);
        *x += w;
    };
    word(&mut x, g.short, l.muted);
    for f in brief(g) {
        x += 14.0;
        icons::paint(&p, icons::square(pos2(x, mid), 14.0), f.icon, quiet(f.tone));
        x += 20.0;
        word(&mut x, &f.value, color(f.tone));
    }
    (r, resp.hovered(), resp.clicked())
}

/// All the numbers of a part, over the bar.
fn card(ui: &Ui, i: usize, g: &Group, at: Rect, seen: bool) -> (Rect, f32) {
    if !seen {
        return (at, 330.0f32.min(at.top()));
    }
    let l = look();
    let screen = ui.ctx().content_rect();
    let two = g.figures.len() > 6 && screen.width() > 760.0;
    let wide = if two { 640.0 } else { 320.0f32 }.min(screen.width() - 24.0);
    let x = (at.center().x - wide / 2.0).clamp(12.0, (screen.right() - wide - 12.0).max(12.0));
    let r = Area::new(Id::unique(("stats", i))).order(Order::Foreground).pivot(egui::Align2::LEFT_BOTTOM).fixed_pos(pos2(x, at.top() - 6.0)).constrain(true).show(ui.ctx(), |ui| {
        Frame::new().fill(l.overlay).stroke(Stroke::new(1.0, l.border)).corner_radius(CornerRadius::same(l.radius_card)).inner_margin(Margin::same(16)).show(ui, |ui| {
            ui.set_width(wide - 32.0);
            ui.label(RichText::new(g.name).font(semibold(14.0)));
            ui.add_space(4.0);
            egui::ScrollArea::vertical().max_height(screen.height() * 0.6).show(ui, |ui| {
                if two {
                    let half = g.figures.len().div_ceil(2);
                    reelstore_ui::grid(ui, 2, 200.0, 28.0, |ui, k| {
                        for f in g.figures.iter().skip(k * half).take(half) {
                            line(ui, f)
                        }
                    });
                } else {
                    for f in &g.figures {
                        line(ui, f);
                    }
                }
            });
        });
    });
    (r.response.rect, r.response.rect.height())
}

fn line(ui: &mut Ui, f: &Figure) {
    ui.with_layout(Layout::right_to_left(Align::Min), |ui| {
        ui.label(RichText::new(&f.value).font(semibold(14.0)).color(color(f.tone)));
        ui.with_layout(Layout::left_to_right(Align::Min), |ui| {
            icons::show(ui, f.icon, 16.0, quiet(f.tone));
            ui.vertical(|ui| {
                ui.spacing_mut().item_spacing.y = 1.0;
                ui.label(&f.name);
                if !f.more.is_empty() {
                    ui.label(small(&f.more));
                }
            });
        });
    });
}
