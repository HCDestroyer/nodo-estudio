//! The plan of the screen: each panel is a tag that is dragged to where it should be.
use egui::{
    pos2, vec2, Align, Align2, Area, Color32, CornerRadius, CursorIcon, Id, Key, Layout, Order, Pos2, Rect, Response, Role, Sense, Stroke, StrokeKind, Ui, UiBuilder, WidgetInfo,
};
use reelstore_ui::{body, card, fit, flow, font, grid, heading, icons, look, muted, semibold, separator, slider, Button, Icon};

use crate::model::Space;
use crate::space::{dock_name, put, step, Spot, Step, MOST, PAD, TILE};

#[derive(Default)]
pub struct Arrange {
    chosen: Option<String>,
    drag: Option<String>,
}

/// What the person did: shown is while something is being moved, saved is for good.
#[derive(Default)]
pub struct Done {
    pub shown: Option<Space>,
    pub saved: Option<Space>,
    /// As it came: the program knows how.
    pub first: bool,
    pub done: bool,
}

const STEPS: [(Step, &str, Icon); 6] = [
    (Step::Left, "A la izquierda", Icon::ArrowLeft),
    (Step::Right, "A la derecha", Icon::ArrowRight),
    (Step::Up, "Subir", Icon::ArrowUp),
    (Step::Down, "Bajar", Icon::ArrowDown),
    (Step::Join, "Juntar en pestañas", Icon::Combine),
    (Step::Apart, "Separar", Icon::SplitSquareVertical),
];

/// Where each piece of the plan was drawn.
#[derive(Default)]
struct Plan {
    sides: Vec<(usize, Rect)>,
    columns: Vec<(Rect, Vec<Rect>)>,
}

impl Plan {
    fn find(&self, p: Pos2) -> Option<Spot> {
        if let Some((side, _)) = self.sides.iter().find(|(_, r)| r.contains(p)) {
            return Some(Spot::Side(*side));
        }
        let (col, (_, stacks)) = self.columns.iter().enumerate().find(|(_, (r, _))| r.expand(6.0).contains(p))?;
        for (at, r) in stacks.iter().enumerate() {
            let edge = r.height() * 0.28;
            if p.y < r.top() + edge {
                return Some(Spot::At { col, at });
            }
            if p.y < r.bottom() - edge {
                return Some(Spot::Join { col, at });
            }
        }
        Some(Spot::At { col, at: stacks.len() })
    }
}

impl Arrange {
    pub fn show(&mut self, ui: &mut Ui, space: &Space, shown: &dyn Fn(&str) -> bool) -> Done {
        let mut out = Done::default();
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 14.0;
            reelstore_ui::row(
                ui,
                |ui| {
                    out.done = Button::new("Listo").clicked(ui);
                    if Button::secondary("Dejar como venía").clicked(ui) {
                        self.chosen = None;
                        out.first = true;
                    }
                },
                |ui| {
                    ui.vertical(|ui| {
                        ui.spacing_mut().item_spacing.y = 3.0;
                        ui.label(heading("Acomodar los paneles"));
                        ui.label(muted("Arrastra cada panel a donde lo quieras. Suéltalo encima de otro para juntarlos en pestañas."));
                    });
                },
            );
            self.plan(ui, space, shown, &mut out);
            if let Some(id) = self.chosen.clone() {
                flow(ui, |ui| {
                    ui.label(body(dock_name(&id)).font(semibold(14.0)));
                    for (how, name, icon) in STEPS {
                        let next = step(space, &id, how);
                        if Button::secondary(name).icon(icon).small().height(36.0).enabled(next.is_some()).clicked(ui) {
                            out.saved = next;
                        }
                    }
                });
            }
            separator(ui);
            grid(ui, 2, 280.0, 32.0, |ui, i| {
                let (name, id, now, min, max) = if i == 0 {
                    ("Tamaño de las escenas", "tile", if space.tile > 0 { space.tile } else { TILE }, 120.0, 320.0)
                } else {
                    ("Tamaño de los botones", "pad", if space.pad > 0 { space.pad } else { PAD }, 88.0, 200.0)
                };
                let id = ui.make_persistent_id(id);
                if let Some((v, done)) = slider(id, name, now as f32, min, max).step(8.0).labeled(ui, |v| format!("{v} px")) {
                    let mut s = space.clone();
                    *(if i == 0 { &mut s.tile } else { &mut s.pad }) = v as i64;
                    if done {
                        out.saved = Some(s);
                    } else {
                        out.shown = Some(s);
                    }
                }
            });
        });
        out
    }

    fn plan(&mut self, ui: &mut Ui, space: &Space, shown: &dyn Fn(&str) -> bool, out: &mut Done) {
        const SIDE: f32 = 76.0;
        const GAP: f32 = 12.0;
        let more = space.columns.len() < MOST;
        let from = ui.cursor().min;
        let room = ui.available_width();
        let free = room - GAP * (space.columns.len() - 1) as f32 - if more { 2.0 * (SIDE + GAP) } else { 0.0 };
        let all: i64 = space.columns.iter().map(|c| c.width.max(1)).sum();
        let pointer = ui.input(|i| i.pointer.interact_pos());
        // Where it would be left, with the places of the last time it was drawn.
        let key = ui.make_persistent_id("plan");
        let last: Option<std::sync::Arc<Plan>> = ui.data(|d| d.get_temp(key));
        let over = self.drag.as_ref().and(pointer).zip(last).and_then(|(p, plan)| plan.find(p));
        let mut plan = Plan::default();
        let mut x = from.x + if more { SIDE + GAP } else { 0.0 };
        let mut tall: f32 = 48.0;
        let l = look();
        for (col, c) in space.columns.iter().enumerate() {
            let wide = free * c.width.max(1) as f32 / all.max(1) as f32;
            let back = ui.painter().add(egui::Shape::Noop);
            let rect = Rect::from_min_size(pos2(x, from.y), vec2(wide, f32::INFINITY));
            let mut col_ui = ui.new_child(UiBuilder::new().id_salt(("plan", col)).max_rect(rect.shrink2(vec2(10.0, 0.0))).layout(Layout::top_down(Align::Min)));
            let u = &mut col_ui;
            u.spacing_mut().item_spacing.y = 4.0;
            u.add_space(8.0);
            let mut stacks = Vec::new();
            for (at, st) in c.stacks.iter().enumerate() {
                mark(u, over == Some(Spot::At { col, at }));
                let here = u.painter().add(egui::Shape::Noop);
                let r = u
                    .scope(|u| {
                        u.set_width(u.available_width());
                        egui::Frame::new().inner_margin(4).show(u, |u| {
                            flow(u, |u| {
                                u.spacing_mut().item_spacing = vec2(6.0, 6.0);
                                for id in st {
                                    self.tag(u, space, id, shown(id), over, out);
                                }
                            });
                            u.set_width(u.available_width());
                        });
                    })
                    .response
                    .rect;
                let edge = if over == Some(Spot::Join { col, at }) { Stroke::new(2.0, l.accent) } else { Stroke::NONE };
                u.painter().set(here, egui::epaint::RectShape::new(r, CornerRadius::same(9), l.default, edge, StrokeKind::Inside));
                stacks.push(r);
            }
            mark(u, over == Some(Spot::At { col, at: c.stacks.len() }));
            u.add_space(4.0);
            let used = Rect::from_min_size(pos2(x, from.y), vec2(wide, u.min_rect().height()));
            ui.painter().set(back, egui::epaint::RectShape::filled(used, CornerRadius::same(12), l.background));
            tall = tall.max(used.height());
            plan.columns.push((used, stacks));
            x += wide + GAP;
        }
        if more {
            for (side, x) in [(0, from.x), (space.columns.len(), from.x + room - SIDE)] {
                let r = Rect::from_min_size(pos2(x, from.y), vec2(SIDE, tall));
                let on = over == Some(Spot::Side(side));
                let ink = if on { l.accent } else { l.muted };
                ui.painter().rect_stroke(r, CornerRadius::same(12), Stroke::new(if on { 2.0 } else { 1.0 }, if on { l.accent } else { l.field_border }), StrokeKind::Inside);
                let g = fit(ui, "Otra columna", font(12.0), SIDE - 12.0, 2);
                ui.painter().galley(Align2::CENTER_CENTER.anchor_size(r.center(), g.size()).min, g, ink);
                plan.sides.push((side, r));
            }
        }
        ui.allocate_exact_size(vec2(room, tall), Sense::hover());
        ui.data_mut(|d| d.insert_temp(key, std::sync::Arc::new(plan)));

        if let (Some(id), Some(p)) = (&self.drag, pointer) {
            ui.set_cursor_icon(CursorIcon::Grabbing);
            Area::new(Id::unique("tag in the hand")).order(Order::Foreground).interactable(false).fixed_pos(p + vec2(12.0, 12.0)).show(ui.ctx(), |ui| {
                egui::Frame::new()
                    .fill(l.accent)
                    .corner_radius(CornerRadius::same(8))
                    .inner_margin(egui::Margin::symmetric(12, 8))
                    .show(ui, |ui| ui.label(body(dock_name(id)).font(semibold(14.0)).color(l.accent_foreground)));
            });
        }
    }

    fn tag(&mut self, ui: &mut Ui, space: &Space, id: &str, shown: bool, over: Option<Spot>, out: &mut Done) {
        let l = look();
        let on = self.chosen.as_deref() == Some(id);
        let text = format!("{}{}", dock_name(id), if shown { "" } else { " · sale al usarlo" });
        let g = fit(ui, &text, semibold(13.5), (ui.max_rect().width() - 46.0).max(60.0), 2);
        let (r, resp) = ui.allocate_exact_size(vec2(g.size().x + 40.0, g.size().y.max(20.0) + 18.0), Sense::click_and_drag());
        let enabled = ui.is_enabled();
        resp.widget_info(|| WidgetInfo::selected(Role::Button, enabled, on, format!("Mover {}", dock_name(id))));
        let held = self.drag.as_deref() == Some(id);
        let (back, ink): (Color32, Color32) = if on { (l.foreground, l.background) } else { (l.surface, l.foreground) };
        let dim = if held { 0.4 } else { 1.0 };
        ui.painter().rect_filled(r, CornerRadius::same(8), back.gamma_multiply(dim));
        icons::paint(ui.painter(), icons::square(pos2(r.left() + 8.0, r.center().y), 16.0), Icon::GripVertical, ink.gamma_multiply(dim));
        ui.painter().galley(pos2(r.left() + 30.0, r.center().y - g.size().y / 2.0), g, ink.gamma_multiply(dim));
        if resp.has_focus() {
            ui.painter().rect_stroke(r.expand(2.0), CornerRadius::same(10), Stroke::new(2.0, l.accent), StrokeKind::Outside);
        }
        self.hand(ui, space, id, on, &resp, over, out);
        if !held {
            resp.on_hover_cursor(CursorIcon::Grab);
        }
    }

    #[allow(clippy::too_many_arguments)]
    fn hand(&mut self, ui: &Ui, space: &Space, id: &str, on: bool, r: &Response, over: Option<Spot>, out: &mut Done) {
        if r.drag_started() {
            self.drag = Some(id.to_owned());
        }
        if r.drag_stopped() {
            self.drag = None;
            if let Some(to) = over {
                self.chosen = Some(id.to_owned());
                out.saved = Some(put(space, id, to));
            }
        } else if r.clicked() {
            self.chosen = (!on).then(|| id.to_owned());
        }
        if r.has_focus() {
            ui.memory_mut(|m| m.set_focus_lock_filter(r.id, egui::EventFilter { horizontal_arrows: true, vertical_arrows: true, ..Default::default() }));
            for (k, how) in [(Key::ArrowLeft, Step::Left), (Key::ArrowRight, Step::Right), (Key::ArrowUp, Step::Up), (Key::ArrowDown, Step::Down)] {
                if ui.input(|i| i.key_pressed(k)) {
                    self.chosen = Some(id.to_owned());
                    out.saved = step(space, id, how).or(out.saved.take());
                }
            }
        }
    }
}

/// Where it would go, between two others.
fn mark(ui: &mut Ui, on: bool) {
    let (r, _) = ui.allocate_exact_size(vec2(ui.available_width(), 4.0), Sense::hover());
    if on {
        ui.painter().rect_filled(r, CornerRadius::same(2), look().accent);
    }
}
