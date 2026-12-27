//! How the pieces are placed: rows that give way, grids that fold, cards.
use crate::look::look;
use egui::{vec2, Align, CornerRadius, Frame, Layout, Margin, Rect, Sense, Ui, UiBuilder};

/// A row with something at the right and the rest for what is at the left, which is cut or folded if it does not fit.
pub fn row<X, R>(ui: &mut Ui, right: impl FnOnce(&mut Ui) -> X, left: impl FnOnce(&mut Ui) -> R) -> R {
    let height = ui.spacing().interact_size.y.min(24.0);
    row_of(ui, height, right, left)
}

/// The same when it is known how tall it is: both sides have their middle at the same height.
pub fn row_of<X, R>(ui: &mut Ui, height: f32, right: impl FnOnce(&mut Ui) -> X, left: impl FnOnce(&mut Ui) -> R) -> R {
    ui.allocate_ui_with_layout(vec2(ui.available_width(), height), Layout::right_to_left(Align::Center), |ui| {
        let spacing = ui.spacing().item_spacing;
        right(ui);
        ui.spacing_mut().item_spacing = spacing; // what is at the right may be closer together
        let room = ui.available_width();
        ui.allocate_ui_with_layout(vec2(room, height), Layout::left_to_right(Align::Center).with_main_wrap(true), |ui| {
            ui.set_width(room);
            left(ui)
        })
        .inner
    })
    .inner
}

/// How many columns of at least `min` fit, and how wide each one is.
pub fn columns(width: f32, min: f32, gap: f32, most: usize) -> (usize, f32) {
    let n = (((width + gap) / (min + gap)).floor() as usize).clamp(1, most.max(1));
    (n, (width - gap * (n as f32 - 1.0)) / n as f32)
}

/// Equal columns that fold into as many rows as needed. Each row is as tall as its tallest piece.
pub fn grid(ui: &mut Ui, n: usize, min: f32, gap: f32, mut each: impl FnMut(&mut Ui, usize)) {
    let (cols, wide) = columns(ui.available_width(), min, gap, n);
    grid_of(ui, n, cols, wide, gap, &mut each);
}

/// The same with columns that keep their width when there are few pieces.
pub fn grid_fixed(ui: &mut Ui, n: usize, min: f32, gap: f32, mut each: impl FnMut(&mut Ui, usize)) {
    let (cols, wide) = columns(ui.available_width(), min, gap, usize::MAX);
    grid_of(ui, n, cols, wide, gap, &mut each);
}

fn grid_of(ui: &mut Ui, n: usize, cols: usize, wide: f32, gap: f32, each: &mut dyn FnMut(&mut Ui, usize)) {
    let left = ui.cursor().left();
    for from in (0..n).step_by(cols) {
        let top = ui.cursor().top();
        let mut tall: f32 = 0.0;
        for i in from..(from + cols).min(n) {
            let at = egui::pos2(left + (i - from) as f32 * (wide + gap), top);
            let mut cell = ui.new_child(UiBuilder::new().id_salt(("cell", i)).max_rect(Rect::from_min_size(at, vec2(wide, f32::INFINITY))).layout(Layout::top_down(Align::Min)));
            each(&mut cell, i);
            tall = tall.max(cell.min_rect().height());
        }
        let spacing = std::mem::replace(&mut ui.spacing_mut().item_spacing.y, if from + cols < n { gap } else { 8.0 });
        ui.allocate_exact_size(vec2(wide * cols as f32 + gap * (cols as f32 - 1.0), tall), Sense::hover());
        ui.spacing_mut().item_spacing.y = spacing;
    }
}

/// A surface over the background.
pub fn card<R>(ui: &mut Ui, add: impl FnOnce(&mut Ui) -> R) -> R {
    let l = look();
    Frame::new()
        .fill(l.surface)
        .corner_radius(CornerRadius::same(l.radius_card))
        .inner_margin(Margin::same(16))
        .show(ui, |ui| {
            ui.set_width(ui.available_width());
            add(ui)
        })
        .inner
}

/// A thin line between two pieces of a list.
pub fn separator(ui: &mut Ui) {
    let (rect, _) = ui.allocate_exact_size(vec2(ui.available_width(), 1.0), Sense::hover());
    ui.painter().hline(rect.x_range(), rect.center().y, egui::Stroke::new(1.0, look().separator));
}

/// Pieces one after another, that go on in the next line when they do not fit.
pub fn flow<R>(ui: &mut Ui, add: impl FnOnce(&mut Ui) -> R) -> R {
    ui.horizontal_wrapped(|ui| {
        ui.spacing_mut().item_spacing = vec2(8.0, 8.0);
        add(ui)
    })
    .inner
}

/// The rows of a list with a line between them.
pub fn rows<T>(ui: &mut Ui, items: impl IntoIterator<Item = T>, mut each: impl FnMut(&mut Ui, T)) {
    ui.vertical(|ui| {
        ui.spacing_mut().item_spacing.y = 8.0;
        for (i, x) in items.into_iter().enumerate() {
            if i > 0 {
                separator(ui);
            }
            ui.push_id(i, |ui| each(ui, x));
        }
    });
}
