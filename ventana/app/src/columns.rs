//! The panels in their columns, with lines between them that are dragged to give more room to one side.
use egui::{pos2, vec2, Align, CornerRadius, CursorIcon, Id, Key, Layout, Rect, Sense, Stroke, StrokeKind, Ui, UiBuilder, WidgetInfo};
use reelstore_ui::{flow, heading, look, Button, Kind};

use crate::cx::Cx;
use crate::live::Live;
use crate::model::Space;
use crate::space::{dock_name, widen};

const LINE: f32 = 20.0;
/// With less than this the columns go one under another.
const NARROW: f32 = 860.0;

/// A line that is being dragged.
pub struct Grab {
    id: Id,
    at: f32,
    from: f32,
    space: Space,
}

/// What was done to a line in this frame.
#[derive(Default)]
pub struct Moved {
    pub held: bool,
    /// How far from where it was taken, and what it was worth then.
    pub moved: Option<f32>,
    pub from: f32,
    pub done: bool,
    pub step: Option<f32>,
    pub reset: bool,
}

impl Live {
    /// A line that is dragged, or moved with the arrows. Two clicks leave it as it came.
    pub fn divider(&mut self, ui: &mut Ui, id: Id, rect: Rect, rows: bool, name: &str, value: f32) -> Moved {
        let r = ui.interact(rect, id, Sense::click_and_drag());
        let enabled = ui.is_enabled();
        r.widget_info(|| WidgetInfo::slider(enabled, value as f64, name));
        let l = look();
        let hot = r.hovered() || r.dragged() || r.has_focus();
        let bar = if rows { vec2(64.0, 4.0) } else { vec2(4.0, 64.0f32.min(rect.height())) };
        ui.painter().rect_filled(Rect::from_center_size(rect.center(), bar), CornerRadius::same(2), if hot { l.accent } else { l.border });
        if r.has_focus() {
            ui.painter().rect_stroke(rect.shrink(1.0), CornerRadius::same(6), Stroke::new(2.0, l.accent), StrokeKind::Inside);
        }
        let mut out = Moved::default();
        if hot {
            ui.set_cursor_icon(if rows { CursorIcon::ResizeVertical } else { CursorIcon::ResizeHorizontal });
        }
        let at = r.interact_pointer_pos().map(|p| if rows { p.y } else { p.x });
        if r.drag_started() {
            let from = ui.input(|i| i.pointer.press_origin()).map(|p| if rows { p.y } else { p.x });
            self.grab = from.or(at).map(|at| Grab { id, at, from: value, space: self.draft.clone().unwrap_or_default() });
        }
        if let Some(g) = self.grab.as_ref().filter(|g| g.id == id) {
            out.held = true;
            out.from = g.from;
            if let Some(at) = at.filter(|_| r.dragged()) {
                out.moved = Some(at - g.at);
            }
            if r.drag_stopped() || !ui.input(|i| i.pointer.any_down()) {
                self.grab = None;
                out.held = false;
                out.moved = None;
                out.done = true;
            }
        }
        out.reset = r.double_clicked();
        if r.has_focus() {
            let filter = egui::EventFilter { horizontal_arrows: !rows, vertical_arrows: rows, ..Default::default() };
            ui.memory_mut(|m| m.set_focus_lock_filter(id, filter));
            let (less, more) = if rows { (Key::ArrowUp, Key::ArrowDown) } else { (Key::ArrowLeft, Key::ArrowRight) };
            let by = ui.input(|i| i.num_presses(more) as f32 - i.num_presses(less) as f32) * 2.0;
            out.step = (by != 0.0).then_some(by);
        }
        r.on_hover_text(format!("{name}. Doble clic: como venía"));
        out
    }

    pub fn columns(&mut self, ui: &mut Ui, cx: &mut Cx, space: &Space) {
        // A column with nothing to show leaves its room to the others.
        let seen: Vec<usize> = (0..space.columns.len()).filter(|&i| space.columns[i].stacks.iter().flatten().any(|id| self.has(cx.s, id))).collect();
        let room = ui.available_width();
        if room < NARROW {
            for i in seen {
                self.column(ui, cx, space, i);
            }
            return;
        }
        let all: i64 = seen.iter().map(|&i| space.columns[i].width.max(1)).sum();
        let free = room - LINE * (seen.len().max(1) - 1) as f32;
        let from = ui.cursor().min;
        let mut x = from.x;
        let mut tall: f32 = 0.0;
        let mut lines = Vec::new();
        for (n, &i) in seen.iter().enumerate() {
            if n > 0 {
                lines.push((i, x));
                x += LINE;
            }
            let wide = free * space.columns[i].width.max(1) as f32 / all as f32;
            let rect = Rect::from_min_size(pos2(x, from.y), vec2(wide, f32::INFINITY));
            let mut c = ui.new_child(UiBuilder::new().id_salt(("column", i)).max_rect(rect).layout(Layout::top_down(Align::Min)));
            self.column(&mut c, cx, space, i);
            tall = tall.max(c.min_rect().height());
            x += wide;
        }
        for (i, x) in lines {
            let id = ui.make_persistent_id(("wide", i));
            let rect = Rect::from_min_size(pos2(x, from.y), vec2(LINE, tall));
            let by = self.divider(ui, id, rect, false, "Ancho de los paneles", space.columns[i - 1].width as f32);
            if by.reset {
                let two = space.columns.len() == 2;
                let mut s = space.clone();
                for (n, c) in s.columns.iter_mut().enumerate() {
                    c.width = if two {
                        if n == 0 {
                            67
                        } else {
                            33
                        }
                    } else if n == 0 {
                        34
                    } else {
                        33
                    };
                }
                self.save(cx, s);
            } else if let Some(px) = by.moved {
                if let Some(g) = &mut self.grab {
                    if g.space.columns.is_empty() {
                        g.space = space.clone();
                    }
                    self.draft = Some(widen(&g.space, i - 1, px / room * 100.0));
                }
            } else if let Some(n) = by.step {
                self.save(cx, widen(space, i - 1, n));
            } else if by.done {
                if let Some(d) = self.draft.clone() {
                    self.save(cx, d);
                }
            }
        }
        ui.allocate_exact_size(vec2(room, tall), Sense::hover());
    }

    fn column(&mut self, ui: &mut Ui, cx: &mut Cx, space: &Space, i: usize) {
        ui.spacing_mut().item_spacing.y = 20.0;
        for st in &space.columns[i].stacks {
            let ids: Vec<&str> = st.iter().map(String::as_str).filter(|id| self.has(cx.s, id)).collect();
            let rank = |id: &str| self.recent.iter().position(|r| r == id).unwrap_or(self.recent.len());
            let Some(&open) = ids.iter().min_by_key(|id| rank(id)) else { continue };
            ui.push_id(st.join(" "), |ui| {
                ui.vertical(|ui| {
                    ui.spacing_mut().item_spacing.y = 12.0;
                    self.titles(ui, cx, &ids, open);
                    self.dock(ui, cx, open, space);
                });
            });
        }
    }

    /// The names of the panels of a stack, to pass from one to another; with only one, its name if it has none of its own.
    fn titles(&mut self, ui: &mut Ui, cx: &mut Cx, ids: &[&str], open: &str) {
        let titled = matches!(open, "scenes" | "buttons" | "replay");
        if ids.len() == 1 && !titled {
            return;
        }
        let mut next = None;
        let names = |ui: &mut Ui, next: &mut Option<String>| {
            if ids.len() == 1 {
                ui.label(heading(dock_name(open)));
                return;
            }
            for id in ids {
                let on = *id == open;
                if Button::new(dock_name(id)).kind(if on { Kind::Secondary } else { Kind::Ghost }).height(38.0).selected(on).clicked(ui) {
                    *next = Some((*id).to_owned());
                }
            }
        };
        // What goes next to the names has its own line when they take most of this one.
        let wide: f32 = ids.iter().map(|id| reelstore_ui::text_width(ui, dock_name(id), reelstore_ui::semibold(14.0)) + 40.0).sum();
        if ui.available_width() - wide > 460.0 {
            ui.horizontal(|ui| {
                ui.spacing_mut().item_spacing.x = 4.0;
                names(ui, &mut next);
                ui.add_space(12.0);
                self.extra(ui, cx, open);
            });
        } else {
            flow(ui, |ui| {
                ui.spacing_mut().item_spacing.x = 4.0;
                names(ui, &mut next);
            });
            self.extra(ui, cx, open);
        }
        if let Some(id) = next {
            self.recent.retain(|x| *x != id);
            self.recent.insert(0, id);
        }
    }
}
