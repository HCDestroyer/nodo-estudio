//! What the places where things are moved by hand share: the handles, the lines, the keys, the list and going back.
use egui::{pos2, vec2, Color32, CornerRadius, CursorIcon, Key, Painter, Pos2, Rect, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{fit, font, icons, look, row_of, Button, Icon};

use crate::shape::{Handle, HANDLES};

/// Where a point is in the picture, in parts of a hundred.
pub fn part(r: Rect, q: Pos2) -> Pos2 {
    pos2((q.x - r.left()) / r.width() * 100.0, (q.y - r.top()) / r.height() * 100.0)
}

/// The lines that something is stuck to while it moves.
pub fn lines(p: &Painter, r: Rect, at: [Option<f64>; 2]) {
    let line = Stroke::new(1.0, look().accent);
    if let Some(x) = at[0] {
        p.vline(r.left() + x as f32 / 100.0 * r.width(), r.y_range(), line);
    }
    if let Some(y) = at[1] {
        p.hline(r.x_range(), r.top() + y as f32 / 100.0 * r.height(), line);
    }
}

pub fn dashes(p: &Painter, b: Rect, width: f32, alpha: u8) {
    let c = [b.left_top(), b.right_top(), b.right_bottom(), b.left_bottom(), b.left_top()];
    p.extend(egui::Shape::dashed_line(&c, Stroke::new(width, Color32::from_white_alpha(alpha)), 6.0, 5.0));
}

/// Around what is chosen, with its handles.
pub fn frame(p: &Painter, b: Rect, all: Rect, locked: bool) {
    if locked {
        dashes(p, b, 2.0, 180);
        return;
    }
    let l = look();
    p.rect_stroke(b, CornerRadius::ZERO, Stroke::new(2.0, l.accent), StrokeKind::Middle);
    for h in HANDLES {
        p.circle(handle_at(b, all, h), 5.5, l.accent, Stroke::new(1.0, Color32::BLACK));
    }
}

/// The handle under the hand, if any.
pub fn handle(b: Rect, all: Rect, q: Pos2) -> Option<Handle> {
    HANDLES.into_iter().map(|h| (handle_at(b, all, h).distance(q), h)).filter(|x| x.0 < 13.0).min_by(|a, b| a.0.total_cmp(&b.0)).map(|x| x.1)
}

/// Where a handle is: always inside the picture, to be taken.
fn handle_at(b: Rect, all: Rect, (x, y): Handle) -> Pos2 {
    let at = b.center() + vec2(x as f32 * b.width() / 2.0, y as f32 * b.height() / 2.0);
    all.shrink(6.0).clamp(at)
}

pub fn cursor(h: Handle) -> CursorIcon {
    match h {
        (0, _) => CursorIcon::ResizeVertical,
        (_, 0) => CursorIcon::ResizeHorizontal,
        (a, b) if a == b => CursorIcon::ResizeNwSe,
        _ => CursorIcon::ResizeNeSw,
    }
}

pub struct Keys {
    /// To where, by the arrows.
    pub by: Option<(f64, f64)>,
    pub drop: bool,
    pub twin: bool,
    pub shift: bool,
}

pub fn keys(ui: &Ui) -> Keys {
    ui.input(|i| {
        let of = |k: Key| i.key_pressed(k);
        let arrows = [(Key::ArrowLeft, (-1.0, 0.0)), (Key::ArrowRight, (1.0, 0.0)), (Key::ArrowUp, (0.0, -1.0)), (Key::ArrowDown, (0.0, 1.0))];
        Keys {
            by: arrows.into_iter().find(|k| of(k.0)).map(|k| k.1),
            drop: of(Key::Delete) || of(Key::Backspace),
            twin: i.modifiers.command && of(Key::D),
            shift: i.modifiers.shift,
        }
    })
}

/// Everything that was done to something, to be undone.
pub struct Steps<T> {
    all: Vec<T>,
    at: usize,
}

impl<T: Clone + PartialEq> Steps<T> {
    pub fn new(first: T) -> Self {
        Steps { all: vec![first], at: 0 }
    }

    pub fn first(&self) -> &T {
        &self.all[0]
    }

    pub fn go(&mut self, back: bool) -> T {
        self.at = if back { self.at.saturating_sub(1) } else { (self.at + 1).min(self.all.len() - 1) };
        self.all[self.at].clone()
    }

    /// What was done is a step once the hand lets it go.
    pub fn keep(&mut self, ui: &Ui, now: &T) {
        let busy = ui.input(|i| i.pointer.any_down()) || ui.ctx().text_edit_focused();
        if !busy && *now != self.all[self.at] {
            self.all.truncate(self.at + 1);
            self.all.push(now.clone());
            if self.all.len() > 60 {
                self.all.remove(1); // the first one stays: it is what there was
            }
            self.at = self.all.len() - 1;
        }
    }

    /// To go back and ahead, also with the keys. Says whether it is back.
    pub fn buttons(&self, ui: &mut Ui) -> Option<bool> {
        let keys = ui.input(|i| i.modifiers.command && !i.pointer.any_down()) && !ui.ctx().text_edit_focused();
        let pressed = |k: Key, shift: bool| keys && ui.input(|i| i.key_pressed(k) && i.modifiers.shift == shift);
        let (z, y) = (pressed(Key::Z, false), pressed(Key::Z, true) || pressed(Key::Y, false));
        let back = Button::icon_only(Icon::Undo2, "Deshacer").enabled(self.at > 0).clicked(ui) || z;
        let ahead = Button::icon_only(Icon::Redo2, "Rehacer").enabled(self.at + 1 < self.all.len()).clicked(ui) || y;
        (back || ahead).then_some(back)
    }
}

/// One of the things that are over the picture, in the list: the first is over the others.
pub struct Piece<'a> {
    pub name: &'a str,
    pub icon: Icon,
    pub ink: Color32,
    pub here: bool,
    pub hidden: bool,
    pub locked: bool,
    pub up: bool,
    pub down: bool,
    pub twin: bool,
    /// What it says to take it away; empty if it cannot be.
    pub drop: &'a str,
}

#[derive(Clone, Copy, PartialEq, Eq)]
pub enum Did {
    Choose,
    Hide,
    Lock,
    Up,
    Down,
    Twin,
    Drop,
}

impl Piece<'_> {
    pub fn show(self, ui: &mut Ui) -> Option<Did> {
        let l = look();
        let Piece { name, icon, ink, here, hidden, locked, .. } = self;
        let mut did = None;
        let back = ui.painter().add(egui::Shape::Noop);
        let top = ui.cursor().min;
        let mut chosen = false;
        row_of(
            ui,
            36.0,
            |ui| {
                ui.spacing_mut().item_spacing.x = 0.0;
                let says = |a: &str| format!("{a} {name}");
                if Button::icon_only(if locked { Icon::Lock } else { Icon::LockOpen }, &says(if locked { "Soltar" } else { "Bloquear" })).clicked(ui) {
                    did = Some(Did::Lock);
                }
                if Button::icon_only(if hidden { Icon::EyeOff } else { Icon::Eye }, &says(if hidden { "Mostrar" } else { "Ocultar" })).clicked(ui) {
                    did = Some(Did::Hide);
                }
            },
            |ui| {
                let wide = ui.available_width();
                let (r, resp) = ui.allocate_exact_size(vec2(wide, 36.0), Sense::click());
                let enabled = ui.is_enabled();
                resp.widget_info(|| WidgetInfo::selected(Role::Button, enabled, here, name));
                let p = ui.painter();
                icons::paint(p, icons::square(pos2(r.left() + 10.0, r.center().y), 17.0), icon, ink);
                let g = fit(ui, name, font(14.0), wide - 42.0, 2);
                p.galley(pos2(r.left() + 38.0, r.center().y - g.size().y / 2.0), g, if hidden || !resp.hovered() && !here { l.muted } else { l.foreground });
                if resp.has_focus() {
                    p.rect_stroke(r, CornerRadius::same(8), Stroke::new(2.0, l.accent), StrokeKind::Inside);
                }
                chosen = resp.clicked();
            },
        );
        if chosen && !here {
            did = Some(Did::Choose);
        }
        if !here {
            return did;
        }
        ui.horizontal(|ui| {
            ui.spacing_mut().item_spacing.x = 0.0;
            for (icon, says, on, what) in [
                (Icon::ArrowUp, "Traer adelante", self.up, Did::Up),
                (Icon::ArrowDown, "Enviar atrás", self.down, Did::Down),
                (Icon::Copy, "Duplicar", self.twin, Did::Twin),
                (Icon::Trash2, self.drop, !self.drop.is_empty(), Did::Drop),
            ] {
                if !says.is_empty() && Button::icon_only(icon, says).enabled(on).clicked(ui) {
                    did = Some(what);
                }
            }
        });
        let all = Rect::from_min_max(top, pos2(ui.max_rect().right(), ui.cursor().top()));
        ui.painter().set(back, egui::epaint::RectShape::filled(all, CornerRadius::same(10), l.surface_tertiary));
        did
    }
}
