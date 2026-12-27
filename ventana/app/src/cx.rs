//! What every part of the screen is given to draw itself and to ask for things.
use std::collections::HashMap;

use egui::epaint::RectShape;
use egui::{pos2, Color32, Context, CornerRadius, Rect, TextureHandle, Ui};
use reelstore_ui::{Toasts, Tone};
use serde_json::Value;

use crate::drafts::Drafts;
use crate::frame_editor::FrameEditor;
use crate::link::{Levels, Link};
use crate::media::Thumbs;
use crate::model::State;
use crate::phone::Phones;
use crate::shared::{CELL, COLS};

pub const AIR: Color32 = Color32::from_rgb(0xe5, 0x38, 0x3b);
pub const AIR_TEXT: Color32 = Color32::from_rgb(0xff, 0x7b, 0x7d);
pub const AMBER: Color32 = Color32::from_rgb(0xff, 0xc5, 0x3d);
/// The back of a scene.
pub const TILE_BACK: Color32 = Color32::from_rgb(0x18, 0x1b, 0x20);

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub enum View {
    #[default]
    Live,
    Graphics,
    Auto,
    Output,
    Add,
    /// The inputs of a scene, to move them.
    Frame,
    Review,
}

pub struct Cx<'a> {
    pub s: &'a State,
    pub link: &'a mut Link,
    pub toasts: &'a mut Toasts,
    pub pics: &'a Pics,
    pub meters: &'a mut Meters,
    /// Milliseconds since 1970.
    pub now: i64,
    pub view: &'a mut View,
    pub thumbs: &'a mut Thumbs,
    pub drafts: &'a mut Drafts,
    pub phones: &'a mut Phones,
    pub frame: &'a mut Option<FrameEditor>,
}

impl Cx<'_> {
    pub fn act(&mut self, v: Value) {
        self.link.act(v);
    }

    /// Opens the place where the inputs of a scene are moved. What was left without saving there is still as it was.
    pub fn arrange(&mut self, e: FrameEditor) {
        if self.frame.as_ref().is_none_or(|f| f.id != e.id || f.id == crate::frame_editor::NEW) {
            *self.frame = Some(e);
        }
        *self.view = View::Frame;
    }

    pub fn tell(&mut self, ctx: &Context, text: &str) {
        self.toasts.say(ctx, text, Tone::Good);
    }
}

/// The small pictures of the takes, all in one.
#[derive(Default)]
pub struct Pics {
    pub sheet: Option<TextureHandle>,
}

impl Pics {
    /// Draws the picture of a cell. In black when there is none.
    pub fn paint(&self, ui: &Ui, rect: Rect, round: CornerRadius, cell: Option<usize>) {
        self.paint_in(ui.painter(), rect, round, cell);
    }

    pub fn paint_in(&self, p: &egui::Painter, rect: Rect, round: CornerRadius, cell: Option<usize>) {
        let Some((t, cell)) = self.sheet.as_ref().zip(cell) else {
            p.rect_filled(rect, round, Color32::BLACK);
            return;
        };
        let rows = t.resolution()[1] / CELL[1];
        let (x, y) = (cell % COLS, cell / COLS);
        if y >= rows {
            p.rect_filled(rect, round, Color32::BLACK);
            return;
        }
        let (w, h) = (1.0 / COLS as f32, 1.0 / rows as f32);
        // Half a point inside: the neighbour does not show at the edge.
        let (dx, dy) = (0.5 / t.resolution()[0] as f32, 0.5 / t.resolution()[1] as f32);
        let uv = Rect::from_min_max(pos2(x as f32 * w + dx, y as f32 * h + dy), pos2((x + 1) as f32 * w - dx, (y + 1) as f32 * h - dy));
        p.add(RectShape::filled(rect, round, Color32::WHITE).with_texture(t.id(), uv));
    }
}

/// One press prepares and two, close together, go to the air.
#[derive(Default)]
pub struct Twice(Option<(String, f64)>);

impl Twice {
    /// Whether this press is the second one.
    pub fn press(&mut self, what: &str, time: f64) -> bool {
        let second = self.0.as_ref().is_some_and(|(w, at)| w == what && time - at < 0.35);
        self.0 = (!second).then(|| (what.to_owned(), time));
        second
    }
}

/// Black or white, what is read over a colour.
pub fn ink_over(back: Color32) -> Color32 {
    let c = |v: u8| {
        let v = v as f32 / 255.0;
        if v <= 0.04045 {
            v / 12.92
        } else {
            ((v + 0.055) / 1.055).powf(2.4)
        }
    };
    if 0.2126 * c(back.r()) + 0.7152 * c(back.g()) + 0.0722 * c(back.b()) > 0.35 {
        Color32::from_rgb(0x0b, 0x0c, 0x0f)
    } else {
        Color32::WHITE
    }
}

pub fn colour(hex: &str, other: Color32) -> Color32 {
    Color32::from_hex(hex).unwrap_or(other)
}

pub const FLOOR: f32 = -60.0;

/// The meters: they rise at once and fall slowly, to be read. Their numbers change three times a second.
#[derive(Default)]
pub struct Meters {
    now: Levels,
    shown: HashMap<String, f32>,
    read: HashMap<String, f32>,
    last: f64,
    said: f64,
}

impl Meters {
    pub fn set(&mut self, l: Levels) {
        self.now = l;
    }

    /// Moves them to this moment. Says whether they still have to move.
    pub fn turn(&mut self, time: f64) -> bool {
        let fall = ((time - self.last) as f32 * 30.0).clamp(0.0, 12.0);
        self.last = time;
        self.shown.retain(|id, _| self.now.contains_key(id));
        let mut moving = false;
        for (id, &v) in &self.now {
            let s = self.shown.entry(id.clone()).or_insert(FLOOR);
            *s = v.max(*s - fall).max(FLOOR);
            moving |= *s > v.max(FLOOR) + 0.05;
        }
        if time - self.said > 0.29 {
            self.said = time;
            self.read.clone_from(&self.shown);
        }
        moving
    }

    /// From 0 to 1.
    pub fn height(&self, id: &str) -> f32 {
        1.0 - self.shown.get(id).copied().unwrap_or(FLOOR) / FLOOR
    }

    pub fn words(&self, id: &str) -> String {
        let v = self.read.get(id).copied().unwrap_or(FLOOR);
        if v <= FLOOR {
            return "−∞ dB".into();
        }
        let r = v.round() as i32;
        format!(
            "{}{} dB",
            if r > 0 {
                "+"
            } else if v < -0.5 {
                "−"
            } else {
                ""
            },
            r.abs()
        )
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn two_presses_close_together() {
        let mut t = Twice::default();
        assert!(!t.press("a", 1.0));
        assert!(t.press("a", 1.2));
        assert!(!t.press("a", 1.3));
        assert!(!t.press("b", 1.4));
        assert!(!t.press("b", 2.0));
    }

    #[test]
    fn meters_rise_at_once_and_fall_slowly() {
        let mut m = Meters::default();
        m.set([("a".to_owned(), -6.0)].into());
        m.turn(1.0);
        assert!((m.height("a") - 0.9).abs() < 0.001);
        assert_eq!(m.words("a"), "−6 dB");
        m.set([("a".to_owned(), -100.0)].into());
        assert!(m.turn(1.1));
        assert!((m.height("a") - 0.85).abs() < 0.001);
        for i in 0..40 {
            m.turn(1.2 + i as f64 * 0.1);
        }
        assert!(!m.turn(6.0));
        assert_eq!(m.height("a"), 0.0);
        assert_eq!(m.words("a"), "−∞ dB");
        m.set(Levels::new());
        m.turn(6.1);
        assert!(m.shown.is_empty());
    }
}
