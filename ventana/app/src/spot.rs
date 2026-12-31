//! Where an input goes in the picture of a scene and how much of it is seen (as in estudio/place.go). An input is as wide and as
//! high as the picture is, in parts of a hundred, so its shape is never changed: it is made bigger or smaller, and cut.
use serde::{Deserialize, Serialize};

use crate::border::Border;
use crate::shape::{drag, resize, Handle, Lines, Moved, Place};

#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Spot {
    /// The corner of what is seen of it.
    pub x: f64,
    pub y: f64,
    /// Of the whole input: with 100 it is as big as the picture.
    pub size: f64,
    /// What is cut: left, top, right and bottom.
    pub crop: [f64; 4],
    #[serde(skip_serializing_if = "std::ops::Not::not")]
    pub hidden: bool,
    #[serde(skip_serializing_if = "std::ops::Not::not")]
    pub locked: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub look: Option<Border>,
    /// The colour that goes away from it.
    #[serde(skip_serializing_if = "Option::is_none")]
    pub key: Option<crate::key::Key>,
    /// How it is in that (see fitting.rs). Then the cut is only of its place, and not of its picture.
    #[serde(skip_serializing_if = "String::is_empty")]
    pub fit: String,
    /// Of one that covers its place, which part is seen: from -100, its left or its top, to 100.
    #[serde(skip_serializing_if = "middle")]
    pub focus: [f64; 2],
}

fn middle(v: &[f64; 2]) -> bool {
    *v == [0.0; 2]
}

/// How much is always left of an input, and how big it can be.
const LEFT: f64 = 2.0;
pub const MOST: f64 = 1000.0;

impl Default for Spot {
    fn default() -> Self {
        Spot { x: 0.0, y: 0.0, size: 100.0, crop: [0.0; 4], hidden: false, locked: false, look: None, key: None, fit: String::new(), focus: [0.0; 2] }
    }
}

pub fn tidy(v: f64) -> f64 {
    (v * 100.0).round() / 100.0
}

impl Spot {
    /// Covers a box: what does not fit is cut by the same amount at both sides.
    pub fn fill([x, y, w, h]: [f64; 4]) -> Self {
        let size = w.max(h);
        let (a, b) = (tidy((1.0 - w / size) * 50.0), tidy((1.0 - h / size) * 50.0));
        Spot { x: tidy(x), y: tidy(y), size: tidy(size), crop: [a, b, a, b], fit: crate::fitting::COVER.into(), ..Default::default() }
    }

    /// What is seen of it.
    pub fn seen(&self) -> Place {
        let [l, t, r, b] = self.crop;
        Place { x: self.x, y: self.y, w: self.size * (100.0 - l - r) / 100.0, h: self.size * (100.0 - t - b) / 100.0 }
    }

    /// All of it, with what is cut.
    pub fn whole(&self) -> Place {
        Place { x: self.x - self.crop[0] * self.size / 100.0, y: self.y - self.crop[1] * self.size / 100.0, w: self.size, h: self.size }
    }

    pub fn is_cut(&self) -> bool {
        self.crop != [0.0; 4]
    }

    /// As it comes: nothing was done to it.
    pub fn is_plain(&self) -> bool {
        Spot { locked: false, ..self.clone() } == Spot::default()
    }

    pub fn moved(&self, dx: f64, dy: f64, lines: Option<&Lines>) -> (Spot, [Option<f64>; 2]) {
        let (p, at): Moved = drag(self.seen(), dx, dy, lines, false);
        (Spot { x: p.x, y: p.y, ..self.clone() }, at)
    }

    /// From a corner it changes its size.
    pub fn sized(&self, h: Handle, dx: f64, dy: f64, lines: Option<&Lines>) -> (Spot, [Option<f64>; 2]) {
        let was = self.seen();
        let (p, at) = resize(was, h, dx, dy, lines, true, false);
        let size = tidy((self.size * p.w / was.w).clamp(LEFT, MOST));
        let to = Spot { size, ..self.clone() };
        let now = to.seen();
        // The other corner stays where it is.
        let x = if h.0 < 0 { was.x + was.w - now.w } else { was.x };
        let y = if h.1 < 0 { was.y + was.h - now.h } else { was.y };
        (Spot { x: tidy(x), y: tidy(y), ..to }, at)
    }

    /// From a side it is cut, or what was cut comes back. What is seen of it stays where it is. If it was not put by hand, its place
    /// is what gets another shape.
    pub fn cut(&self, h: Handle, dx: f64, dy: f64, lines: Option<&Lines>) -> (Spot, [Option<f64>; 2]) {
        let was = self.seen();
        let (p, at) = resize(was, h, dx, dy, lines, false, false);
        if !self.fit.is_empty() {
            return (self.in_box([p.x, p.y, p.w, p.h]), at);
        }
        let part = |v: f64| v / self.size * 100.0;
        let mut to = self.clone();
        for (side, by) in [(h.0, [part(p.x - was.x), part(was.x + was.w - p.x - p.w)]), (h.1, [part(p.y - was.y), part(was.y + was.h - p.y - p.h)])].iter().enumerate().flat_map(
            |(axis, (h, by))| match h {
                -1 => Some((axis, by[0])),
                1 => Some((axis + 2, by[1])),
                _ => None,
            },
        ) {
            to = to.with_cut(side, self.crop[side] + by);
        }
        (to, at)
    }

    /// Cuts so much of one side: left, top, right or bottom.
    pub fn with_cut(&self, side: usize, v: f64) -> Spot {
        let mut to = self.clone();
        let most = (100.0 - LEFT - self.crop[(side + 2) % 4]).max(0.0);
        to.crop[side] = tidy(v.clamp(0.0, most));
        let by = tidy((to.crop[side] - self.crop[side]) * self.size / 100.0);
        match side {
            0 => to.x = tidy(self.x + by),
            1 => to.y = tidy(self.y + by),
            _ => {}
        }
        to
    }

    /// Another size around the same middle.
    pub fn with_size(&self, size: f64) -> Spot {
        let was = self.seen();
        let to = Spot { size: tidy(size.clamp(LEFT, MOST)), ..self.clone() };
        let now = to.seen();
        Spot { x: tidy(was.x + (was.w - now.w) / 2.0), y: tidy(was.y + (was.h - now.h) / 2.0), ..to }.inside()
    }

    pub fn centred(&self) -> Spot {
        let p = self.seen();
        Spot { x: tidy((100.0 - p.w) / 2.0), y: tidy((100.0 - p.h) / 2.0), ..self.clone() }
    }

    pub fn uncut(&self) -> Spot {
        let p = self.whole();
        Spot { x: tidy(p.x), y: tidy(p.y), crop: [0.0; 4], ..self.clone() }.inside()
    }

    /// A bit of it is always in the picture.
    pub fn inside(self) -> Spot {
        self.moved(0.0, 0.0, None).0
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_grows_without_changing_its_shape() {
        let s = Spot { x: 10.0, y: 10.0, size: 50.0, crop: [20.0, 0.0, 20.0, 0.0], ..Default::default() };
        let (big, _) = s.sized((1, 1), 30.0, 50.0, None);
        assert_eq!((big.x, big.y, big.size, big.crop), (10.0, 10.0, 100.0, s.crop));
        let (small, _) = s.sized((-1, -1), 15.0, 25.0, None);
        assert_eq!((small.size, small.x, small.y), (25.0, 25.0, 35.0));
        assert_eq!(s.sized((1, 1), -90.0, -90.0, None).0.crop, s.crop);
        assert_eq!(s.with_size(100.0).seen(), Place { x: -5.0, y: -15.0, w: 60.0, h: 100.0 });
    }

    #[test]
    fn a_side_cuts_and_gives_back() {
        let s = Spot { x: 10.0, y: 10.0, size: 50.0, ..Default::default() };
        let (a, _) = s.cut((-1, 0), 10.0, 40.0, None);
        assert_eq!((a.x, a.crop), (20.0, [20.0, 0.0, 0.0, 0.0]));
        assert_eq!(a.whole(), s.whole());
        assert_eq!(a.cut((-1, 0), -30.0, 0.0, None).0, s, "there is no more to give back");
        let (b, _) = s.cut((1, 1), -10.0, -100.0, None);
        assert_eq!((b.x, b.y, b.crop[2]), (10.0, 10.0, 20.0));
        assert!(b.seen().h >= 1.0);
        assert_eq!(b.uncut(), s);
    }

    #[test]
    fn it_covers_a_box() {
        let s = Spot::fill([50.0, 0.0, 50.0, 100.0]);
        assert_eq!((s.size, s.crop), (100.0, [25.0, 0.0, 25.0, 0.0]));
        assert_eq!(s.seen(), Place { x: 50.0, y: 0.0, w: 50.0, h: 100.0 });
        assert!(Spot::fill([0.0, 0.0, 100.0, 100.0]).only_fits());
        let (wide, _) = s.cut((-1, 0), -40.0, 0.0, None);
        assert_eq!(wide.seen(), Place { x: 10.0, y: 0.0, w: 90.0, h: 100.0 }, "a place grows without an end");
    }

    #[test]
    fn it_never_leaves_the_picture() {
        let s = Spot { size: 20.0, ..Default::default() };
        assert_eq!(s.moved(500.0, -500.0, None).0.seen(), Place { x: 99.0, y: -19.0, w: 20.0, h: 20.0 });
    }
}
