//! Makes a graphic: what it says, how it looks and where it goes, over the picture that is on air.
use egui::{pos2, vec2, Color32, Context, CornerRadius, EventFilter, Key, Rect, Role, Sense, Stroke, StrokeKind, Ui, Vec2, WidgetInfo};
use reelstore_ui::{body, bold, card, choice, flow, look, muted, small, tabs, toggle_row, Button, Field, Icon};

use crate::cx::Cx;
use crate::designs::{covers, followed, kind_name, sample, styles, FONTS, MOTIONS};
use crate::graphics::{removing, save, saving};
use crate::media::bring;
use crate::model::{Graphic, State};
use crate::pieces::{colours, items, page, range, seconds};
use crate::score_fields::ScoreFields;

pub struct Editor {
    first: Graphic,
    pub g: Graphic,
    hex: String,
    /// The pages of a text, as they are written.
    words: String,
    pub score: ScoreFields,
    /// The others that are on the picture are seen too.
    others: bool,
    removing: bool,
    /// Where it was taken, from its corner.
    hold: Option<Vec2>,
    tab: &'static str,
}

const LOOKS: &str = "Estilo";
const SCREEN: &str = "En pantalla";

/// The parts of what can be changed of a graphic.
fn parts(kind: &str) -> Vec<&'static str> {
    let mut all = if kind == "score" { vec!["Equipos", "Tiempo", "Publicidad"] } else { vec!["Contenido"] };
    if has_words(kind) {
        all.push(LOOKS);
    }
    if kind != "web" {
        all.push(SCREEN);
    }
    all
}

pub fn pages_of(text: &str) -> Vec<String> {
    let mut out: Vec<String> = Vec::new();
    let mut open = false;
    for line in text.lines() {
        if line.trim().is_empty() {
            open = false;
        } else if open {
            let last = out.last_mut().expect("a page is open");
            last.push('\n');
            last.push_str(line);
        } else {
            out.push(line.to_owned());
            open = true;
        }
    }
    out.iter().map(|p| p.trim().to_owned()).collect()
}

/// A place among a few, by its name.
pub fn pick<'a>(ui: &mut Ui, label: &str, options: &[(&'a str, &str)], now: &str) -> Option<&'a str> {
    let names: Vec<&str> = options.iter().map(|o| o.1).collect();
    choice(ui, label, &names, options.iter().position(|o| o.0 == now)).map(|i| options[i].0)
}

fn has_words(kind: &str) -> bool {
    !styles(kind).is_empty()
}

/// What it is called when the person did not say.
fn usual_name(g: &Graphic) -> String {
    let or = |a: &str, b: &str| if a.is_empty() { b.to_owned() } else { a.to_owned() };
    if !g.name.trim().is_empty() {
        return g.name.trim().into();
    }
    if let Some(c) = g.score.as_ref().filter(|c| !c.home.name.is_empty() || !c.away.name.is_empty()) {
        return format!("{} – {}", or(&c.home.name, "Local"), or(&c.away.name, "Visita"));
    }
    let title = if g.kind == "lower" && !g.follow { g.title.trim() } else { "" };
    or(title, g.items.first().map_or(kind_name(&g.kind), |i| &i.name))
}

fn missing(g: &Graphic) -> bool {
    match g.kind.as_str() {
        "logo" | "ads" => g.items.is_empty(),
        "web" => g.url.trim().is_empty(),
        "ticker" => g.title.trim().is_empty(),
        "words" => g.pages.is_empty(),
        "lower" => !g.follow && g.title.trim().is_empty(),
        _ => false,
    }
}

impl Editor {
    pub fn new(g: Graphic) -> Self {
        Editor { score: ScoreFields::new(&g), words: g.pages.join("\n\n"), first: g.clone(), g, hex: String::new(), others: true, removing: false, hold: None, tab: "" }
    }

    /// Says whether to go back to the library.
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) -> bool {
        let mut back = false;
        page(ui, 1280.0, |ui| {
            back = self.top(ui, cx);
            let wide = ui.available_width();
            if wide > 900.0 {
                let left = (wide - 20.0) * 0.6;
                ui.horizontal_top(|ui| {
                    ui.spacing_mut().item_spacing.x = 20.0;
                    ui.vertical(|ui| {
                        ui.set_width(left);
                        self.place(ui, cx);
                    });
                    ui.vertical(|ui| self.fields(ui, cx));
                });
            } else {
                self.place(ui, cx);
                self.fields(ui, cx);
            }
        });
        back
    }

    fn top(&mut self, ui: &mut Ui, cx: &mut Cx) -> bool {
        let mut back = false;
        let s = cx.s;
        let g = &self.g;
        let on = s.graphics.iter().any(|x| x.id == g.id && x.on);
        let free = !saving(cx);
        let ready = free && !missing(g);
        flow(ui, |ui| {
            ui.label(body(if self.first.id.is_empty() { kind_name(&g.kind) } else { &self.first.name }).font(bold(20.0)));
            ui.add_space(12.0);
            if Button::new("Guardar").enabled(ready).clicked(ui) {
                save(cx, g.clone(), &usual_name(g), false);
            }
            if !on && Button::secondary("Guardar y mostrar").enabled(ready && !s.no_web).clicked(ui) {
                save(cx, g.clone(), &usual_name(g), true);
            }
            back = Button::secondary("Volver").clicked(ui);
            if !self.first.id.is_empty() && Button::ghost("Quitar").icon(Icon::Trash2).enabled(free).clicked(ui) {
                self.removing = true;
            }
        });
        back
    }

    fn place(&mut self, ui: &mut Ui, cx: &mut Cx) {
        ui.spacing_mut().item_spacing.y = 14.0;
        let around = around(cx.s, &self.g);
        self.stage(ui, cx, if self.others { &around } else { &[] });
        ui.label(muted("Arrástralo a donde quieras, elige un lugar o muévelo con las flechas."));
        if !matches!(self.g.kind.as_str(), "ticker" | "words") {
            places(ui, &mut self.g);
        }
        if !around.is_empty() {
            toggle_row(ui, "Ver también los que están puestos", None, &mut self.others);
        }
        let (min, max, unit) = if has_words(&self.g.kind) { (50, 200, " %") } else { (5, 100, " % del ancho") };
        range(ui, "Tamaño", &mut self.g.size, min, max, 1, |v| format!("{v}{unit}"));
    }

    /// The picture on air with the graphic over it. It is moved with the mouse or the arrows.
    fn stage(&mut self, ui: &mut Ui, cx: &mut Cx, around: &[Graphic]) {
        let s = cx.s;
        let wide = ui.available_width();
        let (r, resp) = ui.allocate_exact_size(vec2(wide, wide * 9.0 / 16.0), Sense::click_and_drag());
        let enabled = ui.is_enabled();
        resp.widget_info(|| WidgetInfo::labeled(Role::Group, enabled, "Lugar del gráfico: arrástralo, o muévelo con las flechas"));
        cx.pics.paint(ui, r, CornerRadius::ZERO, Some(s.program_cell()));
        if s.no_web || !ui.is_rect_visible(r) {
            return;
        }
        let whole = Rect::from_min_max(pos2(0.0, 0.0), pos2(1.0, 1.0));
        let p = ui.painter().with_clip_rect(r.intersect(ui.clip_rect()));
        if let Some(t) = cx.drafts.others(ui.ctx(), cx.link, around) {
            p.image(t, r, whole, Color32::WHITE);
        }
        let seen = sample(&followed(&self.g, s));
        let g = &mut self.g;
        let Some((t, Some(b))) = cx.drafts.one(ui.ctx(), cx.link, &seen) else { return };
        let size = b.size() * r.size();
        let room = r.size() - size;
        let x = if matches!(g.kind.as_str(), "ticker" | "words") { 50.0 } else { g.x as f32 };
        let at = Rect::from_min_size(r.min + room * vec2(x, g.y as f32) / 100.0, size);
        // Its shadows go a bit out of it.
        let part = b.expand2(vec2(0.03, 0.05)).intersect(whole);
        let to = |q: egui::Pos2| at.min + (q - b.min) * r.size();
        p.image(t, Rect::from_min_max(to(part.min), to(part.max)), part, Color32::WHITE);

        if resp.has_focus() {
            ui.painter().rect_stroke(r.expand(3.0), CornerRadius::same(4), Stroke::new(2.0, look().accent), StrokeKind::Inside);
            ui.memory_mut(|m| m.set_focus_lock_filter(resp.id, EventFilter { horizontal_arrows: true, vertical_arrows: true, ..Default::default() }));
            let by = ui.input(|i| if i.modifiers.shift { 5.0 } else { 1.0 });
            for (k, dx, dy) in [(Key::ArrowLeft, -by, 0.0), (Key::ArrowRight, by, 0.0), (Key::ArrowUp, 0.0, -by), (Key::ArrowDown, 0.0, by)] {
                if ui.input(|i| i.key_pressed(k)) {
                    (g.x, g.y) = ((g.x + dx).clamp(0.0, 100.0), (g.y + dy).clamp(0.0, 100.0));
                }
            }
        }
        if resp.hovered() && resp.hover_pos().is_some_and(|q| at.contains(q)) {
            ui.ctx().set_cursor_icon(egui::CursorIcon::Move);
        }
        if resp.drag_started() || resp.clicked() {
            resp.request_focus();
            self.hold = ui.input(|i| i.pointer.press_origin()).filter(|q| at.contains(*q)).map(|q| q - at.min);
        }
        if let (Some(h), Some(q)) = (self.hold, resp.interact_pointer_pos().filter(|_| resp.dragged() || resp.drag_stopped())) {
            let corner = q - h - r.min;
            (g.x, g.y) = (snap(share(corner.x, room.x), &[0.0, 4.0, 50.0, 96.0, 100.0]), snap(share(corner.y, room.y), &[0.0, 6.0, 50.0, 90.0, 100.0]));
        }
        if resp.drag_stopped() {
            self.hold = None;
        }
    }

    fn fields(&mut self, ui: &mut Ui, cx: &mut Cx) {
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 16.0;
            let names = parts(&self.g.kind);
            let open = if names.len() > 1 { tabs(ui, &names, &mut self.tab) } else { names[0] };
            if open != LOOKS && open != SCREEN {
                self.content(ui, cx, open);
                return;
            }
            let g = &mut self.g;
            if open == LOOKS {
                if let Some(x) = pick(ui, "Forma", styles(&g.kind), &g.style) {
                    g.style = x.into();
                }
                colours(ui, &mut g.color, &mut self.hex);
                toggle_row(ui, "Fondo claro", None, &mut g.light);
                if let Some(x) = pick(ui, "Letra", &FONTS, &g.font) {
                    g.font = x.into();
                }
                return;
            }
            let ads = g.kind == "ads";
            if let Some(x) = pick(ui, if ads { "Cómo cambia de una a otra" } else { "Cómo entra y sale" }, &MOTIONS, &g.motion) {
                g.motion = x.into();
            }
            if ads {
                range(ui, "Al terminar la vuelta", &mut g.every_min, 0, 60, 1, |v| if v == 0 { "Sigue sin parar".into() } else { format!("Vuelve a salir en {v} min") });
            } else {
                range(ui, "Se quita", &mut g.seconds, 0, 120, 5, leaves);
            }
        });
    }

    fn content(&mut self, ui: &mut Ui, cx: &mut Cx, open: &str) {
        let g = &mut self.g;
        let name = usual_name(&Graphic { name: String::new(), ..g.clone() });
        match g.kind.as_str() {
            "lower" => {
                toggle_row(
                    ui,
                    "Usar el nombre de cada escena",
                    Some("Cambia solo al pasar de una escena a otra. El nombre se escribe en los ajustes de la escena."),
                    &mut g.follow,
                );
                if !g.follow {
                    Field::new("Nombre").hint("Lucía Marroquín").show(ui, &mut g.title);
                    Field::new("Segunda línea").hint("Conductora").show(ui, &mut g.subtitle);
                }
            }
            "ticker" => {
                Field::new("Texto").hint("Escribe aquí tus avisos").show(ui, &mut g.title);
                Field::new("Etiqueta").hint("Avisos").help("Queda fija al principio. Puede ir vacía.").show(ui, &mut g.subtitle);
            }
            "web" => {
                Field::new("Dirección").hint("https://").help("Lo que la página deje transparente deja ver la imagen. Aquí se ve solo su lugar.").show(ui, &mut g.url);
            }
            "score" | "timer" => self.score.show(ui, cx, g, open),
            "words" => {
                if Field::new("Texto").hint("Primera estrofa\nen dos líneas\n\nSegunda estrofa").rows(10).show(ui, &mut self.words).changed() {
                    (g.pages, g.page) = (pages_of(&self.words), 0);
                }
                let many = if g.pages.len() == 1 { "1 página.".into() } else { format!("{} páginas.", g.pages.len()) };
                ui.label(small(format!("Deja una línea vacía entre una página y otra. {many} Se pasan desde En vivo o el teléfono.")));
            }
            "logo" => {
                if Button::secondary(if g.items.is_empty() { "Elegir imagen o animación" } else { "Cambiar imagen o animación" }).icon(Icon::ImagePlus).clicked(ui) {
                    bring(cx.link, "over", |app, new| {
                        if let Some(e) = &mut app.graphics.editor {
                            e.g.items = new.into_iter().take(1).collect();
                        }
                    });
                }
            }
            "ads" => {
                items(ui, cx, &mut g.items);
                if Button::secondary("Agregar imágenes y videos").icon(Icon::ImagePlus).clicked(ui) {
                    bring(cx.link, "ads", |app, new| {
                        if let Some(e) = &mut app.graphics.editor {
                            e.g.items.extend(new);
                        }
                    });
                }
            }
            _ => {}
        }
        if open != parts(&self.g.kind)[0] {
            return;
        }
        Field::new("Nombre en la biblioteca").hint(&name).show(ui, &mut self.g.name);
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        if self.removing {
            let on = cx.s.graphics.iter().any(|x| x.id == self.g.id && x.on);
            let files = if matches!(self.g.kind.as_str(), "logo" | "ads") { " Tus archivos originales no se tocan." } else { "" };
            let text = format!("{}{files}", if on { "Está en pantalla: desaparece al quitarlo." } else { "Se borra de la biblioteca de este programa." });
            self.removing = removing(ctx, cx, &self.first, &text);
        }
    }
}

/// When it leaves, in words.
pub fn leaves(v: i64) -> String {
    if v == 0 {
        "Cuando lo apagues".into()
    } else {
        format!("A los {}", seconds(v))
    }
}

/// The others that are on the picture, as they are now.
fn around(s: &State, g: &Graphic) -> Vec<Graphic> {
    let named = s.take(&s.program).is_some_and(|t| !t.title.is_empty());
    s.graphics.iter().filter(|x| x.on && x.id != g.id && !covers(x, g) && (!x.follow || named) && x.kind != "canvas").map(|x| followed(x, s)).collect()
}

/// Where it is in the room that is left.
fn share(at: f32, room: f32) -> f64 {
    if room < 2.0 {
        50.0
    } else {
        (at / room * 100.0).clamp(0.0, 100.0) as f64
    }
}

/// Close to a usual place, it goes to it.
fn snap(v: f64, usual: &[f64]) -> f64 {
    usual.iter().copied().find(|u| (u - v).abs() < 1.6).unwrap_or((v * 10.0).round() / 10.0)
}

const PLACES: [(&str, f64, f64); 9] = [
    ("Arriba a la izquierda", 4.0, 6.0),
    ("Arriba al centro", 50.0, 6.0),
    ("Arriba a la derecha", 96.0, 6.0),
    ("A la izquierda", 4.0, 50.0),
    ("Al centro", 50.0, 50.0),
    ("A la derecha", 96.0, 50.0),
    ("Abajo a la izquierda", 4.0, 90.0),
    ("Abajo al centro", 50.0, 90.0),
    ("Abajo a la derecha", 96.0, 90.0),
];

fn places(ui: &mut Ui, g: &mut Graphic) {
    let l = look();
    let (all, _) = ui.allocate_exact_size(vec2(152.0, 112.0), Sense::hover());
    for (i, (name, x, y)) in PLACES.iter().enumerate() {
        let r = Rect::from_min_size(all.min + vec2((i % 3) as f32 * 52.0, (i / 3) as f32 * 38.0), vec2(48.0, 34.0));
        let resp = ui.interact(r, ui.scope_id().with(("place", i)), Sense::click());
        let on = (g.x - x).abs() < 2.0 && (g.y - y).abs() < 2.0;
        let enabled = ui.is_enabled();
        resp.widget_info(|| WidgetInfo::selected(Role::Button, enabled, on, *name));
        let p = ui.painter();
        p.rect_filled(r, CornerRadius::same(6), if resp.hovered() { l.surface_tertiary } else { l.default });
        if resp.has_focus() {
            p.rect_stroke(r, CornerRadius::same(6), Stroke::new(2.0, l.accent), StrokeKind::Inside);
        }
        p.rect_filled(Rect::from_center_size(r.center(), vec2(14.0, 6.0)), CornerRadius::same(2), if on { l.accent } else { l.fader });
        if resp.clicked() {
            (g.x, g.y) = (*x, *y);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_pages_are_split_by_empty_lines() {
        assert_eq!(pages_of("uno\ndos\n\n \ntres\n"), ["uno\ndos", "tres"]);
        assert!(pages_of(" \n\n").is_empty());
    }

    #[test]
    fn it_goes_to_the_usual_places() {
        assert_eq!(snap(51.2, &[0.0, 50.0]), 50.0);
        assert_eq!(snap(33.333, &[0.0, 50.0]), 33.3);
        assert_eq!(share(10.0, 1.0), 50.0);
        assert_eq!(share(-10.0, 100.0), 0.0);
    }
}
