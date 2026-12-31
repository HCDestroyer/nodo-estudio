//! The shape of an input and the line and the light around it (as in estudio/look.go), and how they are chosen.
use egui::{epaint::PathShape, pos2, vec2, Color32, CornerRadius, Painter, Pos2, Rect, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{ask, body, choice, fit, flow, grid_fixed, look, muted, semibold, separator, small, Button, Field, Icon};
use serde::{Deserialize, Serialize};
use serde_json::json;

use crate::cx::{colour, Cx, TILE_BACK};
use crate::model::list;
use crate::pieces::{colours, range_of, swatch, COLORS};
use crate::words::short;

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Border {
    pub shape: String,
    pub round: f64,
    /// Its edge goes little by little into what is behind.
    #[serde(skip_serializing_if = "none")]
    pub soft: f64,
    pub edge: f64,
    #[serde(deserialize_with = "list")]
    pub colors: Vec<String>,
    pub glow: f64,
    pub motion: String,
    pub sides: String,
}

fn none(v: &f64) -> bool {
    *v == 0.0
}

/// A look that is kept with a name.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Style {
    pub id: String,
    pub name: String,
    pub look: Border,
}

/// How many colours a line can have, and the one it has when none was chosen.
const MANY: usize = 6;
const FIRST: &str = "#b8ff3d";

type Points = &'static [(f32, f32)];
const BOX: Points = &[(0.0, 0.0), (1.0, 0.0), (1.0, 1.0), (0.0, 1.0)];
const SHAPES: [(&str, &str, Points); 8] = [
    ("", "Recuadro", BOX),
    ("circle", "Círculo", BOX),
    ("triangle", "Triángulo", &[(0.5, 0.0), (1.0, 1.0), (0.0, 1.0)]),
    ("down", "Hacia abajo", &[(0.0, 0.0), (1.0, 0.0), (0.5, 1.0)]),
    ("diamond", "Rombo", &[(0.5, 0.0), (1.0, 0.5), (0.5, 1.0), (0.0, 0.5)]),
    ("hexagon", "Hexágono", &[(0.25, 0.0), (0.75, 0.0), (1.0, 0.5), (0.75, 1.0), (0.25, 1.0), (0.0, 0.5)]),
    ("slant", "Inclinado", &[(0.18, 0.0), (1.0, 0.0), (0.82, 1.0), (0.0, 1.0)]),
    (
        "star",
        "Estrella",
        &[(0.5, 0.0), (0.629, 0.322), (0.976, 0.345), (0.709, 0.568), (0.794, 0.905), (0.5, 0.72), (0.206, 0.905), (0.291, 0.568), (0.024, 0.345), (0.371, 0.322)],
    ),
];

type Ready = (&'static str, f64, f64, &'static [&'static str], &'static str, &'static str);
/// Its name, how wide the line is, its light, its colours, how it moves and where it is.
const READY: [Ready; 9] = [
    ("Marco blanco", 0.6, 0.0, &["#ffffff"], "", ""),
    ("Neón verde", 0.5, 60.0, &["#b8ff3d"], "", ""),
    ("Neón rosa", 0.5, 60.0, &["#ff2d95"], "pulse", ""),
    ("Neón azul", 0.5, 60.0, &["#22d3ee"], "", ""),
    ("Dos colores", 0.5, 60.0, &["#ff2d95", "#22d3ee"], "spin", ""),
    ("Arcoíris", 0.6, 45.0, &["#ff3b30", "#ffd60a", "#34c759", "#22d3ee", "#3b82f6", "#d946ef"], "spin", ""),
    ("Luz que corre", 0.5, 70.0, &["#22d3ee"], "run", ""),
    ("A los lados", 0.8, 70.0, &["#b8ff3d"], "", "sides"),
    ("Arriba y abajo", 0.8, 70.0, &["#ff9500"], "", "ends"),
];

impl Border {
    pub fn is_none(&self) -> bool {
        self.shape.is_empty() && self.round == 0.0 && self.soft == 0.0 && self.edge == 0.0 && self.glow == 0.0
    }

    fn of(r: &Ready, was: &Border) -> Self {
        Border { edge: r.1, glow: r.2, colors: r.3.iter().map(|c| c.to_string()).collect(), motion: r.4.into(), sides: r.5.into(), ..was.clone() }
    }

    fn color(&self, turn: f32) -> Color32 {
        let of = |i: usize| colour(self.colors.get(i).map_or(FIRST, |c| c), Color32::WHITE);
        let n = self.colors.len().max(1);
        let u = turn.rem_euclid(1.0) * n as f32;
        of(u as usize % n).lerp_to_gamma(of((u as usize + 1) % n), u.fract())
    }
}

/// Draws a border as it will be, but still.
fn paint(p: &Painter, r: Rect, b: &Border) {
    let mut r = r;
    if b.shape == "circle" {
        r = Rect::from_center_size(r.center(), egui::Vec2::splat(r.height()));
    }
    let corners = SHAPES.iter().find(|s| s.0 == b.shape).map_or(BOX, |s| s.2);
    let all: Vec<Pos2> = if b.shape == "circle" {
        (0..48).map(|i| r.center() + egui::Vec2::angled(i as f32 / 48.0 * std::f32::consts::TAU) * r.height() / 2.0).collect()
    } else {
        let round = if b.shape.is_empty() { b.round as f32 / 100.0 * r.height() / 2.0 } else { 0.0 };
        let at = |i: usize| r.min + vec2(corners[i % corners.len()].0, corners[i % corners.len()].1) * r.size();
        let mut out = Vec::new();
        for i in 0..corners.len() {
            let (a, c, e) = (at(i + corners.len() - 1), at(i), at(i + 1));
            let (from, to) = (c + (a - c).normalized() * round, c + (e - c).normalized() * round);
            for k in 0..=6 * usize::from(round > 0.0) {
                let t = k as f32 / 6.0;
                out.push(from.lerp(c, t).lerp(c.lerp(to, t), t));
            }
            let next = e + (c - e).normalized() * round;
            out.extend((1..10).map(|k| to.lerp(next, k as f32 / 10.0)));
        }
        out
    };
    let light = b.glow as f32 / 100.0;
    let line = if b.edge > 0.0 { 1.5 + b.edge as f32 } else { 0.0 };
    for (wide, much) in [(line + 14.0 * light, 0.12), (line + 7.0 * light, 0.25), (line, 1.0)] {
        if wide <= 0.0 || much < 1.0 && light == 0.0 {
            continue;
        }
        for i in 0..all.len() {
            let (a, c) = (all[i], all[(i + 1) % all.len()]);
            let q = (a.lerp(c, 0.5) - r.center()) / (r.size() / 2.0);
            let (x, y) = (q.x.abs(), q.y.abs());
            let (side, end) = if b.shape.is_empty() { (x > 0.97, y > 0.97) } else { (x > y, y > x) };
            if b.sides == "sides" && !side || b.sides == "ends" && !end {
                continue;
            }
            let turn = q.y.atan2(q.x) / std::f32::consts::TAU + 0.5;
            p.line_segment([a, c], Stroke::new(wide, b.color(turn).gamma_multiply(much)));
        }
    }
    if line == 0.0 && light == 0.0 {
        p.add(PathShape::closed_line(all, Stroke::new(1.5, look().muted)));
    }
}

/// A button with a picture of what it does.
fn tile(ui: &mut Ui, name: &str, on: bool, draw: impl FnOnce(&Painter, Rect)) -> bool {
    let l = look();
    let g = fit(ui, name, semibold(13.0), ui.available_width() - 8.0, 2);
    let (r, resp) = ui.allocate_exact_size(vec2(ui.available_width(), 100.0), Sense::click());
    let enabled = ui.is_enabled();
    resp.widget_info(|| WidgetInfo::selected(Role::Button, enabled, on, name));
    let p = ui.painter();
    p.rect_filled(r, CornerRadius::same(10), if resp.hovered() { l.surface_secondary } else { TILE_BACK });
    if on || resp.has_focus() {
        p.rect_stroke(r, CornerRadius::same(10), Stroke::new(2.0, if on { l.accent } else { l.foreground }), StrokeKind::Outside);
    }
    draw(p, Rect::from_center_size(pos2(r.center().x, r.top() + 34.0), vec2(56.0, 34.0)));
    let at = pos2(r.center().x - g.size().x / 2.0, r.top() + 79.0 - g.size().y / 2.0);
    p.galley(at, g, l.foreground);
    resp.clicked()
}

/// What is being chosen.
#[derive(Default)]
pub struct Chooser {
    pick: usize,
    typed: String,
    /// The style that is being changed, and the name it will have.
    style: String,
    name: String,
    dropping: Option<String>,
}

impl Chooser {
    pub fn shape(&mut self, ui: &mut Ui, b: &mut Border) {
        grid_fixed(ui, SHAPES.len(), 88.0, 10.0, |ui, i| {
            let (id, name, _) = SHAPES[i];
            if tile(ui, name, b.shape == id, |p, r| paint(p, r, &Border { shape: id.into(), ..Default::default() })) {
                b.shape = id.into();
            }
        });
        if b.shape != "circle" {
            range_of(ui, "Esquinas redondeadas", &mut b.round, 0.0, 100.0, 1.0, |v| format!("{} %", short(v)));
        }
        range_of(ui, "Bordes difuminados", &mut b.soft, 0.0, 100.0, 1.0, |v| if v == 0.0 { "Sin difuminar".into() } else { format!("{} %", short(v)) });
        ui.label(small("La imagen se corta con la forma: lo que queda fuera deja ver lo de atrás. Para elegir qué parte se ve, usa el recorte de «Lugar»."));
    }

    pub fn line(&mut self, ui: &mut Ui, b: &mut Border) {
        range_of(ui, "Ancho de la línea", &mut b.edge, 0.0, 6.0, 0.1, |v| if v == 0.0 { "Sin línea".into() } else { short(v) });
        range_of(ui, "Luz de neón", &mut b.glow, 0.0, 100.0, 1.0, |v| if v == 0.0 { "Apagada".into() } else { format!("{} %", short(v)) });
        if b.edge == 0.0 && b.glow == 0.0 {
            ui.label(muted("Dale ancho o luz para ver el borde, o empieza con uno de «Estilos»."));
            return;
        }
        separator(ui);
        if b.colors.is_empty() {
            b.colors.push(FIRST.into());
        }
        self.pick = self.pick.min(b.colors.len() - 1);
        ui.label(body(if b.colors.len() > 1 { "Sus colores" } else { "Su color" }).font(semibold(14.0)));
        flow(ui, |ui| {
            if b.colors.len() > 1 {
                for (i, c) in b.colors.iter().enumerate() {
                    if swatch(ui, c, i == self.pick, &format!("Cambiar el color {}", i + 1)).clicked() {
                        self.pick = i;
                        self.typed.clear();
                    }
                }
            }
            if Button::secondary("Otro color").icon(Icon::Plus).small().enabled(b.colors.len() < MANY).clicked(ui) {
                let next = COLORS.iter().find(|c| !b.colors.iter().any(|x| x.eq_ignore_ascii_case(c))).unwrap_or(&FIRST);
                b.colors.push(next.to_string());
                self.pick = b.colors.len() - 1;
                self.typed.clear();
            }
            if b.colors.len() > 1 && Button::ghost("Quitar este").small().clicked(ui) {
                b.colors.remove(self.pick);
                self.pick = self.pick.min(b.colors.len() - 1);
            }
        });
        if b.colors.len() > 1 {
            ui.label(small("Van uno tras otro alrededor. Toca uno para cambiarlo."));
        }
        ui.push_id("colour", |ui| colours(ui, &mut b.colors[self.pick], &mut self.typed));
        separator(ui);
        let moves = ["", "pulse", "run", "spin"];
        let names = ["Quieta", "Late", "Da vueltas", "Giran los colores"];
        let n = if b.colors.len() > 1 { 4 } else { 3 };
        if let Some(i) = choice(ui, "Movimiento de la luz", &names[..n], moves[..n].iter().position(|m| *m == b.motion).or(Some(0))) {
            b.motion = moves[i].into();
        }
        let sides = ["", "sides", "ends"];
        if let Some(i) = choice(ui, "Dónde va", &["Todo alrededor", "A los lados", "Arriba y abajo"], sides.iter().position(|m| *m == b.sides)) {
            b.sides = sides[i].into();
        }
    }

    /// Says whether every input is to have this one.
    pub fn styles(&mut self, ui: &mut Ui, cx: &mut Cx, b: &mut Border, many: bool) -> bool {
        let s = cx.s;
        ui.label(body("Listos para usar").font(semibold(14.0)));
        grid_fixed(ui, READY.len(), 100.0, 10.0, |ui, i| {
            let v = Border::of(&READY[i], b);
            if tile(ui, READY[i].0, *b == v, |p, r| paint(p, r, &v)) {
                *b = v;
                self.style.clear();
                self.name.clear();
            }
        });
        flow(ui, |ui| {
            if Button::secondary("Quitar el borde").small().enabled(b.edge > 0.0 || b.glow > 0.0).clicked(ui) {
                (b.edge, b.glow) = (0.0, 0.0);
            }
        });
        let all = many && Button::secondary("Usar en todas las entradas").small().clicked(ui);
        separator(ui);
        ui.label(body("Tus estilos").font(semibold(14.0)));
        if s.styles.is_empty() {
            ui.label(small("Arma la forma y el borde como te gusten y guárdalos aquí con un nombre, para usarlos en cualquier escena."));
        }
        grid_fixed(ui, s.styles.len(), 100.0, 10.0, |ui, i| {
            let x = &s.styles[i];
            if tile(ui, &x.name, self.style == x.id, |p, r| paint(p, r, &x.look)) {
                *b = x.look.clone();
                (self.style, self.name) = (x.id.clone(), x.name.clone());
            }
        });
        let own = s.styles.iter().find(|x| x.id == self.style);
        Field::new(if own.is_some() { "Nombre del estilo" } else { "Nombre del estilo nuevo" }).hint("Neón de la entrevista").limit(60).show(ui, &mut self.name);
        let ready = !self.name.trim().is_empty() && !b.is_none();
        flow(ui, |ui| {
            let mut save = |id: &str| {
                let v = json!({ "do": "saveStyle", "style": { "id": id, "name": self.name.trim(), "look": b } });
                cx.link.then(v, |app, v| {
                    if let (Some(f), Some(id)) = (&mut app.frame, v["id"].as_str()) {
                        f.chooser.style = id.to_owned();
                    }
                });
            };
            if let Some(x) = own {
                if Button::new("Guardar cambios").small().enabled(ready && (x.look != *b || x.name != self.name.trim())).clicked(ui) {
                    save(&x.id);
                }
                if Button::secondary("Guardar como otro").small().enabled(ready).clicked(ui) {
                    save("");
                }
                if Button::ghost("Borrar").icon(Icon::Trash2).small().clicked(ui) {
                    self.dropping = Some(x.id.clone());
                }
            } else if Button::new("Guardar estilo").small().enabled(ready).clicked(ui) {
                save("");
            }
        });
        if own.is_some() {
            ui.label(small("Cambia lo que quieras en «Forma» y «Borde», y guarda aquí los cambios. Las entradas que ya lo usan se quedan como están."));
        }
        if let Some(x) = self.dropping.as_ref().and_then(|id| s.styles.iter().find(|x| x.id == *id)) {
            if let Some(yes) = ask(ui.ctx(), &format!("¿Borrar «{}»?", x.name), "Las entradas que ya lo usan se quedan como están.", "Borrar", true) {
                if yes {
                    cx.link.act(json!({ "do": "dropStyle", "id": x.id }));
                    self.style.clear();
                    self.name.clear();
                }
                self.dropping = None;
            }
        }
        all
    }
}
