//! A colour that goes away from an input, as the green cloth behind a person (as in estudio/key.go), and how two inputs that touch
//! are joined (estudio/join.go).
use egui::Ui;
use reelstore_ui::{body, choice, flow, muted, semibold, small, toggle_row, Button, Icon};
use serde::{Deserialize, Serialize};

use crate::pieces::{colours, range_of};
use crate::spot::Spot;
use crate::words::short;

#[derive(Clone, Debug, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Key {
    pub color: String,
    pub near: f64,
    pub smooth: f64,
    pub spill: f64,
}

/// The cloths that are sold.
const GREEN: &str = "#00b140";
const BLUE: &str = "#0047bb";

impl Default for Key {
    fn default() -> Self {
        Key { color: GREEN.into(), near: 45.0, smooth: 16.0, spill: 20.0 }
    }
}

/// What is being chosen of it.
#[derive(Default)]
pub struct Keying {
    typed: String,
    other: bool,
    /// The next touch on the picture says the colour.
    pub picking: bool,
}

impl Keying {
    pub fn show(&mut self, ui: &mut Ui, key: &mut Option<Key>) {
        let mut on = key.is_some();
        toggle_row(ui, "Quitar el fondo de color", Some("Para una persona delante de una tela verde o azul: la tela desaparece y se ve lo de atrás."), &mut on);
        if on != key.is_some() {
            *key = on.then(Key::default);
            (self.picking, self.other) = (false, false);
        }
        let Some(k) = key else { return };
        let at = if self.other { 2 } else { [GREEN, BLUE].iter().position(|c| *c == k.color).unwrap_or(2) };
        if let Some(i) = choice(ui, "Color de la tela", &["Verde", "Azul", "Otro"], Some(at)) {
            self.other = i == 2;
            if i < 2 {
                *k = Key { color: [GREEN, BLUE][i].into(), ..Key::default() };
            }
        }
        flow(ui, |ui| {
            let text = if self.picking { "Toca la tela en la imagen" } else { "Tomar el color de la imagen" };
            if Button::secondary(text).icon(Icon::MousePointerClick).selected(self.picking).clicked(ui) {
                self.picking = !self.picking;
            }
        });
        ui.label(small("Es lo que mejor queda: tócala cerca de la persona."));
        if self.other {
            ui.push_id("key", |ui| colours(ui, &mut k.color, &mut self.typed));
        }
        let percent = |v: f64| format!("{} %", short(v));
        range_of(ui, "Cuánto quita", &mut k.near, 0.0, 100.0, 1.0, percent);
        range_of(ui, "Suavidad del contorno", &mut k.smooth, 0.0, 100.0, 1.0, percent);
        range_of(ui, "Quitar el reflejo de la tela", &mut k.spill, 0.0, 100.0, 1.0, percent);
        ui.label(small("Si queda tela, sube «Cuánto quita». Si se come a la persona, bájalo. Una tela sin arrugas y con luz pareja da el mejor resultado."));
    }

    /// The colour that was touched. Close to it is enough, as it is the one of this cloth.
    pub fn picked(&mut self, key: &mut Option<Key>, c: [u8; 3]) {
        let k = key.get_or_insert_with(Key::default);
        k.color = format!("#{:02x}{:02x}{:02x}", c[0], c[1], c[2]);
        k.near = 30.0;
        (self.picking, self.other) = (false, true);
        self.typed.clear();
    }
}

/// How wide a joint can be (as in estudio/join.go), and the ready ones.
const MOST: f32 = 60.0;
const JOINTS: [(&str, f64); 3] = [("Corte", 0.0), ("Degradado", 12.0), ("Fusión", 40.0)];

/// Whether two inputs that can melt touch by a side.
fn touch(spots: &[Spot]) -> bool {
    let plain = |s: &&Spot| !s.hidden && s.look.is_none();
    let all: Vec<_> = spots.iter().filter(plain).map(Spot::seen).collect();
    all.iter().enumerate().any(|(i, a)| {
        all[..i].iter().any(|b| {
            let near = |p: f64, q: f64| (p - q).abs() <= 0.5;
            let shared = |p: f64, l: f64, q: f64, m: f64| (p + l).min(q + m) - p.max(q) >= 1.0;
            (near(a.x, b.x + b.w) || near(b.x, a.x + a.w)) && shared(a.y, a.h, b.y, b.h) || (near(a.y, b.y + b.h) || near(b.y, a.y + a.h)) && shared(a.x, a.w, b.x, b.w)
        })
    })
}

pub fn joint(ui: &mut Ui, blend: &mut f64, spots: &[Spot]) {
    ui.label(body("Cómo se unen las que se tocan").font(semibold(14.0)));
    let at = match *blend {
        v if v <= 0.0 => 0,
        v if v < 26.0 => 1,
        _ => 2,
    };
    if let Some(i) = choice(ui, "", &JOINTS.map(|j| j.0), Some(at)) {
        *blend = JOINTS[i].1;
    }
    if *blend > 0.0 {
        range_of(ui, "Ancho de la unión", blend, 1.0, MOST, 1.0, |v| format!("{} %", short(v)));
    }
    ui.label(small(match at {
        0 => "Cada una termina donde empieza la otra.",
        1 => "Una pasa a la otra con un degradado corto.",
        _ => "Se mezclan en una franja ancha, como si fueran una sola imagen.",
    }));
    if *blend > 0.0 && !touch(spots) {
        ui.label(muted("Ahora ninguna se toca de lado. Acomódalas con «Repartir». Las que tienen forma o borde no se mezclan."));
    }
}
