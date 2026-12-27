//! Moves and stretches the pieces of a design, that stick to the lines that are close (as in ui/graphics/shape.ts).
use crate::model::Layer;

/// In parts of a hundred of the picture.
#[derive(Clone, Copy, Debug, Default, PartialEq)]
pub struct Place {
    pub x: f64,
    pub y: f64,
    pub w: f64,
    pub h: f64,
}

impl Place {
    pub fn of(l: &Layer) -> Self {
        Place { x: l.x, y: l.y, w: l.w, h: l.h }
    }

    pub fn put(self, l: &mut Layer) {
        (l.x, l.y, l.w, l.h) = (self.x, self.y, self.w, self.h);
    }

    fn tidy(self) -> Self {
        let r = |v: f64| (v * 100.0).round() / 100.0;
        Place { x: r(self.x), y: r(self.y), w: r(self.w), h: r(self.h) }
    }

    /// The program is never out of the picture; the rest may be, but for a bit.
    fn inside(self, whole: bool) -> Self {
        let (low, high) = if whole { ([0.0, 0.0], [100.0 - self.w, 100.0 - self.h]) } else { ([1.0 - self.w, 1.0 - self.h], [99.0, 99.0]) };
        Place { x: self.x.max(low[0]).min(high[0]), y: self.y.max(low[1]).min(high[1]), ..self }
    }
}

/// A handle: which sides it takes. -1 is the left or the top.
pub type Handle = (i8, i8);
pub const HANDLES: [Handle; 8] = [(-1, -1), (0, -1), (1, -1), (1, 0), (1, 1), (0, 1), (-1, 1), (-1, 0)];
const LEAST: f64 = 2.0;
/// How close, across and down.
const REACH: [f64; 2] = [0.9, 1.4];

/// The lines a layer sticks to: the edges and the middle of the picture, and those of the other layers.
pub struct Lines([Vec<f64>; 2]);

impl Lines {
    pub fn of(others: impl Iterator<Item = Place>) -> Self {
        let mut all = [vec![0.0, 50.0, 100.0], vec![0.0, 50.0, 100.0]];
        for o in others {
            all[0].extend([o.x, o.x + o.w / 2.0, o.x + o.w]);
            all[1].extend([o.y, o.y + o.h / 2.0, o.y + o.h]);
        }
        Lines(all)
    }
}

/// How much to add so that one of the points falls on a line that is close, and which one.
fn pull(points: &[f64], lines: Option<&Lines>, axis: usize) -> (f64, Option<f64>) {
    let mut best = (0.0, None);
    let mut far = REACH[axis];
    for l in lines.map_or(&[][..], |l| &l.0[axis]) {
        for p in points {
            if (l - p).abs() < far {
                far = (l - p).abs();
                best = (l - p, Some(*l));
            }
        }
    }
    best
}

/// Where it is now, and the lines it is stuck to.
pub type Moved = (Place, [Option<f64>; 2]);

pub fn drag(from: Place, dx: f64, dy: f64, lines: Option<&Lines>, whole: bool) -> Moved {
    let b = Place { x: from.x + dx, y: from.y + dy, ..from };
    let (px, lx) = pull(&[b.x, b.x + b.w / 2.0, b.x + b.w], lines, 0);
    let (py, ly) = pull(&[b.y, b.y + b.h / 2.0, b.y + b.h], lines, 1);
    (Place { x: b.x + px, y: b.y + py, ..b }.inside(whole).tidy(), [lx, ly])
}

/// With `keep`, the shape stays: in percent, as high as wide in the same measure.
pub fn resize(from: Place, (hx, hy): Handle, dx: f64, dy: f64, lines: Option<&Lines>, keep: bool, whole: bool) -> Moved {
    let (mut left, mut top, mut right, mut bottom) = (from.x, from.y, from.x + from.w, from.y + from.h);
    let mut at = [None, None];
    let mut edge = |v: f64, axis: usize| {
        let (by, line) = pull(&[v], lines, axis);
        at[axis] = line;
        v + by
    };
    match hx {
        -1 => left = edge(left + dx, 0).min(right - LEAST),
        1 => right = edge(right + dx, 0).max(left + LEAST),
        _ => {}
    }
    match hy {
        -1 => top = edge(top + dy, 1).min(bottom - LEAST),
        1 => bottom = edge(bottom + dy, 1).max(top + LEAST),
        _ => {}
    }
    if whole {
        (left, top, right, bottom) = (left.max(0.0), top.max(0.0), right.min(100.0), bottom.min(100.0));
    }
    if keep {
        let ratio = from.h / from.w;
        let (mut w, mut h) = (right - left, bottom - top);
        if hx == 0 || hy != 0 && h / w <= ratio {
            w = h / ratio;
        } else {
            h = w * ratio;
        }
        if whole {
            let k = 1f64.min(if hx < 0 { right } else { 100.0 - left } / w).min(if hy < 0 { bottom } else { 100.0 - top } / h);
            (w, h) = (w * k, h * k);
        }
        if hx < 0 {
            left = right - w
        } else {
            right = left + w
        }
        if hy < 0 {
            top = bottom - h
        } else {
            bottom = top + h
        }
    }
    (Place { x: left, y: top, w: right - left, h: bottom - top }.tidy(), at)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::designs::{design, DESIGNS};

    const BOX: Place = Place { x: 20.0, y: 20.0, w: 40.0, h: 40.0 };

    fn place(x: f64, y: f64, w: f64, h: f64) -> Place {
        Place { x, y, w, h }
    }

    #[test]
    fn a_layer_sticks_to_the_edges_and_to_the_others() {
        let lines = Lines::of([place(70.0, 0.0, 30.0, 100.0)].into_iter());
        assert_eq!(drag(BOX, 9.6, 0.0, Some(&lines), false), (place(30.0, 20.0, 40.0, 40.0), [Some(50.0), None]));
        assert_eq!(drag(BOX, 5.0, 0.0, None, false).0.x, 25.0);
    }

    #[test]
    fn the_program_never_leaves_the_picture_and_the_rest_keeps_a_bit_inside() {
        assert_eq!(drag(BOX, 500.0, -500.0, None, true).0, place(60.0, 0.0, 40.0, 40.0));
        assert_eq!(drag(BOX, 500.0, -500.0, None, false).0, place(99.0, -39.0, 40.0, 40.0));
    }

    #[test]
    fn a_handle_moves_its_side_never_past_the_other() {
        assert_eq!(resize(BOX, (1, 0), 10.0, 99.0, None, false, false).0, place(20.0, 20.0, 50.0, 40.0));
        assert_eq!(resize(BOX, (-1, -1), 90.0, 90.0, None, false, false).0, place(58.0, 58.0, 2.0, 2.0));
    }

    #[test]
    fn it_keeps_the_shape_also_against_the_edge() {
        for h in HANDLES {
            let b = resize(BOX, h, 200.0, -200.0, None, true, true).0;
            assert!((b.h - b.w).abs() < 0.05, "{h:?} {b:?}");
            assert!(b.x.min(b.y).min(100.01 - b.x - b.w).min(100.01 - b.y - b.h) >= 0.0, "{h:?} {b:?}");
        }
    }

    #[test]
    fn the_ready_made_designs_are_inside_and_have_the_program_once_at_most() {
        for d in DESIGNS {
            let l = design(d.0).layers;
            assert!(!l.is_empty() && l.iter().filter(|x| x.kind == "program").count() < 2);
            for x in l {
                assert!(x.x.min(x.y).min(100.0 - x.x - x.w).min(100.0 - x.y - x.h) >= -0.001, "{x:?}");
            }
        }
    }
}
