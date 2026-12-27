//! The moving backgrounds of the pauses: how they are chosen, and how they look while they are.
use egui::{pos2, vec2, Align2, Color32, CornerRadius, Mesh, Painter, Pos2, Rect, Sense, Shape, Stroke, Ui};
use reelstore_ui::{bold, choice, flow, look, muted, semibold, toggle_row, Button, Field, Icon};

use crate::clock::{hour, now};
use crate::cx::{colour, Cx};
use crate::media::bring;
use crate::model::Saver;
use crate::pieces::{colours, items};

const STYLES: [(&str, &str); 5] = [("aurora", "Luces suaves"), ("stars", "Estrellas"), ("bubbles", "Burbujas"), ("bounce", "Logo que rebota"), ("photos", "Fotos y videos")];
const TEXT: &str = "Volvemos en un momento";

pub struct SaverForm {
    pub v: Saver,
    hex: String,
}

impl Default for SaverForm {
    fn default() -> Self {
        SaverForm { v: Saver { style: "aurora".into(), text: TEXT.into(), color: "#b8ff3d".into(), clock: false, items: Vec::new() }, hex: String::new() }
    }
}

/// What is kept: only the files that its style uses.
fn tidy(v: &Saver) -> Saver {
    let items = match v.style.as_str() {
        "photos" => v.items.clone(),
        "bounce" => v.items.iter().filter(|i| !i.video).take(1).cloned().collect(),
        _ => Vec::new(),
    };
    Saver { items, ..v.clone() }
}

impl SaverForm {
    pub fn new(v: &Saver) -> Self {
        SaverForm { v: v.clone(), hex: String::new() }
    }

    pub fn ready(&self) -> bool {
        self.v.style != "photos" || !self.v.items.is_empty()
    }

    pub fn done(&self) -> Saver {
        tidy(&self.v)
    }

    /// `of` finds this same form when the files that were asked for come back.
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, of: fn(&mut crate::app::App) -> Option<&mut SaverForm>) {
        ui.spacing_mut().item_spacing.y = 16.0;
        view(ui, cx, &tidy(&self.v));
        let at = STYLES.iter().position(|x| x.0 == self.v.style);
        if let Some(i) = choice(ui, "", &STYLES.map(|x| x.1), at) {
            self.v.style = STYLES[i].0.into();
        }
        let get = |cx: &mut Cx, kind: &'static str| {
            bring(cx.link, kind, move |app, new| {
                if let Some(f) = of(app) {
                    if kind == "logo" {
                        f.v.items = new.into_iter().take(1).collect();
                    } else {
                        f.v.items.extend(new);
                    }
                }
            });
        };
        let logo = self.v.items.iter().any(|i| !i.video);
        match self.v.style.as_str() {
            "photos" => {
                if self.v.items.is_empty() {
                    ui.label(muted("Agrega las fotos y los videos que van a pasar uno tras otro, sin parar."));
                }
                items(ui, cx, &mut self.v.items);
                if Button::secondary("Agregar fotos y videos").icon(Icon::ImagePlus).clicked(ui) {
                    get(cx, "ads");
                }
            }
            "bounce" => flow(ui, |ui| {
                if Button::secondary(if logo { "Cambiar logo" } else { "Elegir logo" }).icon(Icon::ImagePlus).clicked(ui) {
                    get(cx, "logo");
                }
                if !logo {
                    ui.label(muted("Sin logo, rebota el texto."));
                } else if Button::ghost("Quitar logo").icon(Icon::Trash2).clicked(ui) {
                    self.v.items.retain(|i| i.video);
                }
            }),
            _ => {}
        }
        Field::new("Texto").hint(TEXT).help("Puede ir vacío.").show(ui, &mut self.v.text);
        toggle_row(ui, "Mostrar la hora", None, &mut self.v.clock);
        if self.v.style != "photos" && !(self.v.style == "bounce" && logo) {
            colours(ui, &mut self.v.color, &mut self.hex);
        }
    }
}

/// The same numbers every time, so that every place that draws it looks alike (as in ui/SaverView.tsx).
fn seed(n: f32) -> f32 {
    let x = ((n as f64 * 127.1 + 311.7).sin() * 43758.5453) as f32;
    x - x.floor()
}

/// A round light: its colours at the centre, at `mid` of the way and at its edge.
fn glow(p: &Painter, c: Pos2, from: Pos2, size: f32, mid: f32, tones: [Color32; 3]) {
    const N: u32 = 40;
    let mut m = Mesh::default();
    m.colored_vertex(from, tones[0]);
    for (k, t) in [(mid, tones[1]), (1.0, tones[2])] {
        for i in 0..N {
            let a = i as f32 / N as f32 * std::f32::consts::TAU;
            m.colored_vertex(from + ((c + vec2(a.cos(), a.sin()) * size) - from) * k, t);
        }
    }
    for i in 0..N {
        let j = (i + 1) % N;
        m.add_triangle(0, 1 + i, 1 + j);
        m.add_triangle(1 + i, 1 + N + i, 1 + N + j);
        m.add_triangle(1 + i, 1 + N + j, 1 + j);
    }
    p.add(Shape::mesh(m));
}

fn dim(c: Color32, k: f32) -> Color32 {
    let v = |x: u8| (x as f32 * k).clamp(0.0, 255.0) as u8;
    Color32::from_rgb_additive(v(c.r()), v(c.g()), v(c.b()))
}

fn aurora(p: &Painter, r: Rect, t: f32, color: Color32) {
    let (w, h) = (r.width(), r.height());
    for i in 0..6 {
        let n = i as f32;
        let x = w * (0.5 + 0.45 * (t * (0.09 + 0.03 * seed(n)) + n * 1.9).sin());
        let y = h * (0.5 + 0.42 * (t * (0.07 + 0.04 * seed(n + 9.0)) + n * 2.7).cos());
        let by = 0.16 + 0.05 * (t * 0.3 + n).sin();
        let mix = |v: u8, to: f32| if i % 2 == 1 { v as f32 * 0.35 + to * 0.65 } else { v as f32 } as u8;
        let tone = Color32::from_rgb(mix(color.r(), 30.0), mix(color.g(), 80.0), mix(color.b(), 190.0));
        let at = r.min + vec2(x, y);
        glow(p, at, at, h * (0.55 + 0.35 * seed(n + 20.0)), 0.5, [dim(tone, by * 1.6), dim(tone, by * 0.6), dim(tone, 0.0)]);
    }
}

fn stars(p: &Painter, r: Rect, t: f32, color: Color32) {
    let h = r.height();
    for i in 0..320 {
        let n = i as f32;
        let turn = t * 0.07 + seed(n + 1000.0);
        let (z, round) = (1.0 - turn.fract(), turn.floor());
        let a = seed(n * 3.0 + round * 7.0) * std::f32::consts::TAU;
        let far = 0.06 + 0.9 * seed(n * 5.0 + round * 11.0);
        let at = |k: f32| r.center() + vec2(a.cos(), a.sin()) * far * h * 0.32 / k;
        let here = at(z + 0.02);
        if r.expand(20.0).contains(here) {
            let ink = if i % 5 == 0 { color } else { Color32::WHITE };
            p.line_segment([at(z + 0.032), here], Stroke::new(((1.0 - z) * h * 0.0045).max(0.6), ink.gamma_multiply(((1.0 - z) * 1.6).min(1.0))));
        }
    }
}

fn bubbles(p: &Painter, r: Rect, t: f32, color: Color32) {
    let (w, h) = (r.width(), r.height());
    for i in 0..34 {
        let n = i as f32;
        let size = h * (0.03 + 0.12 * seed(n + 40.0).powi(2));
        let up = (t * (0.018 + 0.03 * seed(n + 70.0)) + seed(n)).fract();
        let c = r.min + vec2(w * seed(n + 100.0) + (t * 0.35 + n).sin() * h * 0.04, h + size - up * (h + size * 2.0));
        let k = (up.min(1.0 - up) * 8.0).min(1.0) * 0.8;
        glow(p, c, c - vec2(size, size) * 0.35, size, 0.3, [Color32::WHITE.gamma_multiply(0.5 * k), color.gamma_multiply(0.22 * k), color.gamma_multiply(0.5 * k)]);
    }
}

/// How it looks, as it moves.
fn view(ui: &mut Ui, cx: &mut Cx, v: &Saver) {
    let wide = ui.available_width().min(720.0);
    let (r, _) = ui.allocate_exact_size(vec2(wide, wide * 9.0 / 16.0), Sense::hover());
    if !ui.is_rect_visible(r) {
        return;
    }
    ui.ctx().request_repaint_after_secs(1.0 / 30.0);
    let t = 40.0 + ui.input(|i| i.time) as f32;
    let color = colour(&v.color, look().accent);
    let h = r.height();
    let p = ui.painter().with_clip_rect(r.intersect(ui.clip_rect()));
    p.rect_filled(r, CornerRadius::same(12), Color32::from_rgb(0x0b, 0x0c, 0x0f));
    let mut text = v.text.as_str();
    match v.style.as_str() {
        "aurora" => aurora(&p, r, t, color),
        "stars" => stars(&p, r, t, color),
        "bubbles" => bubbles(&p, r, t, color),
        "photos" => {
            let every: f32 = v.items.iter().map(|i| i.seconds.max(2) as f32).sum();
            let mut left = if every > 0.0 { t % every } else { 0.0 };
            for i in &v.items {
                let long = i.seconds.max(2) as f32;
                if left < long {
                    cx.thumbs.paint(ui, r, &i.file, i.video);
                    break;
                }
                left -= long;
            }
        }
        _ => {
            let logo = v.items.first().and_then(|i| cx.thumbs.get(ui.ctx(), &i.file)).map(|x| (x.id(), x.resolution_vec2()));
            let words = if text.is_empty() { TEXT } else { text };
            let g = p.layout(words.to_owned(), bold(h * 0.09), Color32::PLACEHOLDER, r.width() * 0.6);
            let size = logo.map_or(g.size(), |(_, s)| s * (r.width() * 0.26 / s.x).min(h * 0.26 / s.y));
            let back = |d: f32, side: f32| {
                let n = (d / side).floor();
                (if n as i64 % 2 == 1 { side - (d - n * side) } else { d - n * side }, n as i64)
            };
            let (x, a) = back(t * h * 0.17 + h * 0.3, (r.width() - size.x).max(1.0));
            let (y, b) = back(t * h * 0.12 + h * 0.2, (h - size.y).max(1.0));
            let at = r.min + vec2(x, y);
            if let Some((id, _)) = logo {
                p.image(id, Rect::from_min_size(at, size), Rect::from_min_max(pos2(0.0, 0.0), pos2(1.0, 1.0)), Color32::WHITE);
            } else {
                let mut hue: egui::ecolor::Hsva = color.into();
                hue.h = (hue.h + ((a + b) % 6) as f32 / 6.0).fract();
                p.galley(at, g, hue.into());
                text = "";
            }
        }
    }
    let low = v.style == "photos" || v.style == "bounce";
    let words = (!text.is_empty()).then(|| p.layout(text.to_owned(), semibold(h * 0.09), Color32::WHITE, r.width() * 0.84));
    let tall = words.as_ref().map_or(0.0, |g| g.size().y) + if v.clock { h * 0.08 } else { 0.0 };
    let mut y = if low { r.bottom() - h * 0.08 - tall } else { r.center().y - tall / 2.0 };
    if let Some(g) = words {
        let next = y + g.size().y;
        p.galley(pos2(r.center().x - g.size().x / 2.0, y), g, Color32::WHITE);
        y = next;
    }
    if v.clock {
        p.text(pos2(r.center().x, y + h * 0.02), Align2::CENTER_TOP, hour(now() / 1000), semibold(h * 0.06), Color32::from_white_alpha(230));
    }
}
