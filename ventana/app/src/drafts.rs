//! The graphics as the engine draws them, for this window to show them (estudio/draft_windows.go).
use std::collections::HashMap;

use egui::{pos2, vec2, Color32, ColorImage, Context, CornerRadius, Rect, TextureHandle, TextureOptions, Ui};
use reelstore_ui::{icons, look, Icon};
use serde_json::{json, Value};

use crate::link::{Drawn, Link};
use crate::model::Graphic;
use crate::shared::CELL;
use crate::spot::Spot;

const WHOLE: Rect = Rect { min: pos2(0.0, 0.0), max: pos2(1.0, 1.0) };
/// So many small ones in a picture.
const BATCH: usize = 16;
/// The studio is asked again when it says nothing in this time.
const PATIENCE: f64 = 12.0;

#[derive(Clone, Debug, PartialEq)]
enum Asked {
    Nothing,
    /// Which small ones.
    Many(Vec<String>),
    One(String),
    /// The others that are on the picture.
    Still(String),
    /// The page of a scene, that is being used.
    Page(String),
    /// The inputs of a scene in other places.
    Places(String),
}

pub struct Drafts {
    n: u64,
    asked: Asked,
    at: f64,
    small: HashMap<String, TextureHandle>,
    /// Those that are seen now and are not drawn yet.
    missing: Vec<(String, Value)>,
    one: Option<(TextureHandle, Option<Rect>)>,
    /// The last picture of the inputs, to take a colour from it.
    seen: Option<ColorImage>,
    still: Option<(String, TextureHandle)>,
    /// Somebody looked at one in this turn.
    used: bool,
    /// The studio has something to draw.
    open: bool,
    /// The first number of the one that is being made: what comes from before is another thing.
    first: u64,
    /// The last one that came.
    got: u64,
}

impl Default for Drafts {
    fn default() -> Self {
        Drafts { n: 0, asked: Asked::Nothing, at: 0.0, small: HashMap::new(), missing: Vec::new(), one: None, seen: None, still: None, used: false, open: false, first: 0, got: 0 }
    }
}

/// What of a graphic changes its picture.
fn drawing(g: &Graphic, placed: bool) -> Value {
    let mut g = Graphic { id: "g".into(), on: false, name: if g.kind == "web" { g.name.clone() } else { String::new() }, follow: false, seconds: 0, ..g.clone() };
    // A design that is only being offered is new each time.
    for (i, l) in g.layers.iter_mut().enumerate() {
        l.id = i.to_string();
        l.name.clear();
        l.locked = false;
    }
    if !placed && g.kind != "canvas" {
        (g.x, g.y) = (50.0, 50.0);
    }
    json!(g)
}

impl Drafts {
    fn ask(&mut self, link: &mut Link, now: f64, what: Asked, way: &str, cells: Vec<Value>) {
        self.n += 1;
        self.at = now;
        self.open = true;
        if !matches!((&self.asked, &what), (Asked::One(_), Asked::One(_))) {
            self.first = self.n;
        }
        self.asked = what;
        link.act(json!({ "do": "draft", "draft": { "n": self.n, "way": way, "cells": cells } }));
    }

    /// Takes in what was drawn.
    pub fn take(&mut self, ctx: &Context, d: Drawn) {
        // While it is being changed, any of its pictures is better than the one before.
        if !matches!(self.asked, Asked::Page(_) | Asked::Places(_)) && (d.n < self.first || d.n > self.n) {
            return;
        }
        self.got = d.n;
        match &self.asked {
            Asked::Nothing => {}
            Asked::Many(keys) => {
                for (i, k) in keys.iter().enumerate() {
                    let m = d.picture.region_by_pixels([i % 4 * CELL[0], i / 4 * CELL[1]], CELL);
                    self.small.insert(k.clone(), ctx.load_texture("graphic", m, TextureOptions::LINEAR));
                }
                self.asked = Asked::Nothing;
            }
            Asked::Still(k) => {
                self.still = Some((k.clone(), ctx.load_texture("others", d.picture, TextureOptions::LINEAR)));
                self.asked = Asked::Nothing;
            }
            Asked::One(_) | Asked::Page(_) | Asked::Places(_) => {
                if let Some(kept) = &mut self.seen {
                    *kept = d.picture.clone();
                }
                match &mut self.one {
                    Some((t, place)) => {
                        t.set(d.picture, TextureOptions::LINEAR);
                        *place = d.place;
                    }
                    None => self.one = Some((ctx.load_texture("draft", d.picture, TextureOptions::LINEAR), d.place)),
                }
            }
        }
    }

    /// A small one, in its place: with a sign until it is drawn.
    pub fn small(&mut self, ui: &Ui, r: Rect, g: &Graphic, round: CornerRadius) {
        self.used = true;
        let v = drawing(g, true);
        let key = v.to_string();
        let p = ui.painter();
        match self.small.get(&key) {
            Some(t) => {
                p.add(egui::epaint::RectShape::filled(r, round, Color32::WHITE).with_texture(t.id(), WHOLE));
            }
            None => {
                p.rect_filled(r, round, look().surface_tertiary);
                let icon = match g.kind.as_str() {
                    "logo" => Icon::Image,
                    "ads" => Icon::GalleryHorizontalEnd,
                    "web" => Icon::Globe,
                    "canvas" => Icon::LayoutDashboard,
                    _ => Icon::Type,
                };
                icons::paint(p, Rect::from_center_size(r.center(), vec2(26.0, 26.0)), icon, look().muted);
                if ui.is_rect_visible(r) && !self.missing.iter().any(|m| m.0 == key) {
                    self.missing.push((key, v));
                }
            }
        }
    }

    /// The one that is being made, and where it is in its picture. It moves while somebody looks at it.
    pub fn one(&mut self, ctx: &Context, link: &mut Link, g: &Graphic) -> Option<(egui::TextureId, Option<Rect>)> {
        self.used = true;
        let v = drawing(g, false);
        let key = v.to_string();
        let now = ctx.input(|i| i.time);
        // While it is dragged, the next change waits for the one before to be drawn.
        let still = self.got < self.n && now - self.at < 0.1;
        if still {
            ctx.request_repaint_after_secs(0.03);
        }
        let free = match &self.asked {
            Asked::One(k) => *k != key && !still || now - self.at > PATIENCE && self.one.is_none(),
            Asked::Nothing => true,
            _ => now - self.at > PATIENCE, // the others come first: they are drawn once
        };
        if free {
            self.ask(link, now, Asked::One(key), "one", vec![v]);
        }
        self.one.as_ref().map(|(t, r)| (t.id(), *r))
    }

    /// The others that are on the picture, together.
    pub fn others(&mut self, ctx: &Context, link: &mut Link, all: &[Graphic]) -> Option<egui::TextureId> {
        let now = ctx.input(|i| i.time);
        if all.is_empty() {
            return None;
        }
        let cells: Vec<Value> = all.iter().map(|g| drawing(g, true)).collect();
        let key = json!(cells).to_string();
        if self.still.as_ref().is_none_or(|s| s.0 != key) && (!matches!(self.asked, Asked::Still(_)) || now - self.at > PATIENCE) {
            self.one = None;
            self.ask(link, now, Asked::Still(key), "still", cells);
        }
        self.still.as_ref().map(|s| s.1.id())
    }

    /// The page of a scene as it is now.
    pub fn page(&mut self, link: &mut Link, id: &str) -> Option<egui::TextureId> {
        self.used = true;
        if !matches!(&self.asked, Asked::Page(p) if p == id) {
            self.asked = Asked::Page(id.to_owned());
            self.one = None;
            self.open = true;
            link.act(json!({ "do": "usePage", "id": id }));
        }
        self.one.as_ref().map(|(t, _)| t.id())
    }

    /// A scene with its inputs in these places, as it is now.
    pub fn places(&mut self, ctx: &Context, link: &mut Link, id: &str, parts: &[String], places: &[Spot], back: &str, blend: f64) -> Option<egui::TextureId> {
        self.used = true;
        let v = json!({ "do": "tryPlaces", "id": id, "ids": parts, "places": places, "back": back, "blend": blend });
        let key = v.to_string();
        let now = ctx.input(|i| i.time);
        match &self.asked {
            Asked::Places(k) if *k == key => {}
            // While it is dragged the studio is told so many times a second.
            Asked::Places(_) if now - self.at < 0.03 => ctx.request_repaint_after_secs(0.03),
            was => {
                if !matches!(was, Asked::Places(_)) {
                    self.one = None;
                }
                (self.asked, self.at, self.open) = (Asked::Places(key), now, true);
                link.act(v);
            }
        }
        self.one.as_ref().map(|(t, _)| t.id())
    }

    /// Keeps the pictures that come while a colour is being taken from them.
    pub fn keep(&mut self, on: bool) {
        if on != self.seen.is_some() {
            self.seen = on.then(ColorImage::default);
        }
    }

    /// The colour at a place of the picture, from 0 to 1: that of a small square, for a cloth is never even.
    pub fn colour_at(&self, x: f32, y: f32) -> Option<[u8; 3]> {
        let m = self.seen.as_ref()?;
        let [w, h] = m.resolution();
        if w == 0 || h == 0 {
            return None;
        }
        let (cx, cy) = (((x * w as f32) as usize).min(w - 1), ((y * h as f32) as usize).min(h - 1));
        let (mut sum, mut n) = ([0u32; 3], 0);
        for v in cy.saturating_sub(4)..(cy + 5).min(h) {
            for u in cx.saturating_sub(4)..(cx + 5).min(w) {
                let c = m.pixels()[v * w + u];
                for (s, c) in sum.iter_mut().zip([c.r(), c.g(), c.b()]) {
                    *s += c as u32;
                }
                n += 1;
            }
        }
        Some(sum.map(|s| (s / n) as u8))
    }

    /// The end of a turn: asks for the small ones that are missing, or says that nobody looks any more.
    pub fn turn(&mut self, link: &mut Link, now: f64, off: bool) {
        let used = std::mem::take(&mut self.used) && !off;
        let missing = std::mem::take(&mut self.missing);
        if !used {
            if self.open {
                self.open = false;
                let end = match self.asked {
                    Asked::Page(_) => "usePage",
                    Asked::Places(_) => "tryPlaces",
                    _ => "draft",
                };
                self.asked = Asked::Nothing;
                (self.one, self.still) = (None, None);
                link.act(json!({ "do": end }));
            }
            return;
        }
        let waiting = !matches!(self.asked, Asked::Nothing | Asked::One(_)) && now - self.at < PATIENCE;
        if !missing.is_empty() && !waiting {
            if self.small.len() > 400 {
                self.small.clear(); // each change leaves one behind
            }
            let (keys, cells) = missing.into_iter().take(BATCH).unzip();
            self.ask(link, now, Asked::Many(keys), "many", cells);
        }
    }

    /// The editor is closed: what it had is not worth anything.
    pub fn leave(&mut self) {
        (self.one, self.still) = (None, None);
        if matches!(self.asked, Asked::One(_) | Asked::Still(_)) {
            self.asked = Asked::Nothing;
        }
    }
}
