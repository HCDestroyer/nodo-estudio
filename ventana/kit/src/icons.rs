//! The icons, as strokes: sharp at any size, without a font.
use crate::icons_gen::lines;
pub use crate::icons_gen::Icon;
use egui::{pos2, vec2, Color32, Painter, Pos2, Rect, Shape, Stroke, Ui, Vec2};

/// Draws an icon inside a square centred in `rect`.
pub fn paint(painter: &Painter, rect: Rect, icon: Icon, color: Color32) {
    let size = rect.width().min(rect.height());
    let k = size / 24.0;
    let from = rect.center() - Vec2::splat(size / 2.0);
    let stroke = Stroke::new((2.0 * k).max(1.2), color);
    for line in lines(icon) {
        let points: Vec<Pos2> = line.iter().map(|&(x, y)| from + vec2(x * k, y * k)).collect();
        if points.len() == 2 && points[0].distance(points[1]) < 0.5 * k {
            painter.circle_filled(points[0], stroke.width * 0.6, color); // a dot, drawn as a very short line
            continue;
        }
        painter.add(Shape::line(points, stroke));
    }
}

/// An icon that takes its place among the texts.
pub fn show(ui: &mut Ui, icon: Icon, size: f32, color: Color32) {
    let (rect, _) = ui.allocate_exact_size(Vec2::splat(size), egui::Sense::hover());
    paint(ui.painter(), rect, icon, color);
}

/// The square of an icon whose left side is at `at`.
pub fn square(at: Pos2, size: f32) -> Rect {
    Rect::from_min_size(pos2(at.x, at.y - size / 2.0), Vec2::splat(size))
}
