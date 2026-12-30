//! The panel of buttons: each one does what it was told, in one press.
use egui::{pos2, vec2, Color32, Context, CornerRadius, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{body, card, choice, fit, flow, font, grid_fixed, heading, look, muted, row, rows, semibold, slider, small, tabs, toggle_row, Button, Dialog, Field, Icon};
use serde_json::{json, Value};

use crate::cx::{colour, ink_over, Cx};
use crate::game::sport;
use crate::model::{Pad, State, Step};
use crate::pieces::colours;
use crate::words::short;

const BACK: Color32 = Color32::from_rgb(0x2a, 0x2f, 0x37);

#[derive(Default)]
pub struct Pads {
    pub open: bool,
    one: Option<Editor>,
    reel: String,
}

struct Editor {
    b: Pad,
    /// What is being added.
    next: Step,
    hex: String,
    tab: &'static str,
}

fn order(cx: &mut Cx, buttons: &[Pad]) {
    cx.act(json!({ "do": "setButtons", "buttons": buttons, "url": cx.s.reel }));
}

impl Pads {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, wide: f32) {
        let s = cx.s;
        if s.buttons.is_empty() {
            card(ui, |ui| {
                ui.spacing_mut().item_spacing.y = 12.0;
                ui.label(muted("Un botón hace varias cosas de un toque: cambiar de escena, mostrar un gráfico o pasar la repetición. También se usan desde el teléfono."));
                if Button::secondary("Crear botones").icon(Icon::Grid2x2Plus).clicked(ui) {
                    self.open = true;
                }
            });
            return;
        }
        row(
            ui,
            |ui| {
                if Button::ghost("Cambiar").name("Cambiar los botones").icon(Icon::Pencil).clicked(ui) {
                    self.open = true;
                }
            },
            |ui| ui.label(muted("Un toque, o su tecla, y hace todo lo que tenga preparado.")),
        );
        grid_fixed(ui, s.buttons.len(), wide, 12.0, |ui, i| {
            let b = &s.buttons[i];
            if pad(ui, b, s.lit.contains(&b.id)) {
                cx.act(json!({ "do": "press", "id": b.id }));
            }
        });
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        if let Some(mut e) = self.one.take() {
            if !e.show(ctx, cx) {
                self.one = Some(e);
            }
        } else if self.open {
            self.list(ctx, cx);
        }
    }

    /// All of them, to add, change, order and take away.
    fn list(&mut self, ctx: &Context, cx: &mut Cx) {
        let s = cx.s;
        let mut done = false;
        let closed = Dialog::new("Botones").width(640.0).show(
            ctx,
            |ui| done = Button::new("Listo").clicked(ui),
            |ui| {
                if s.buttons.is_empty() {
                    ui.label(muted("Un toque hace varias cosas: cambiar de escena, mostrar un gráfico, pasar la repetición."));
                }
                let mut next: Option<Vec<Pad>> = None;
                rows(ui, s.buttons.iter().enumerate(), |ui, (i, b)| {
                    row(
                        ui,
                        |ui| {
                            ui.spacing_mut().item_spacing.x = 0.0;
                            if Button::icon_only(Icon::Trash2, &format!("Quitar {}", b.name)).clicked(ui) {
                                let mut l = s.buttons.clone();
                                l.remove(i);
                                next = Some(l);
                            }
                            if Button::icon_only(Icon::Pencil, &format!("Cambiar {}", b.name)).clicked(ui) {
                                self.one = Some(Editor { b: b.clone(), next: Step::default(), hex: String::new(), tab: "" });
                            }
                            if Button::icon_only(Icon::ArrowDown, &format!("Bajar {}", b.name)).enabled(i + 1 < s.buttons.len()).clicked(ui) {
                                let mut l = s.buttons.clone();
                                l.swap(i, i + 1);
                                next = Some(l);
                            }
                            if Button::icon_only(Icon::ArrowUp, &format!("Subir {}", b.name)).enabled(i > 0).clicked(ui) {
                                let mut l = s.buttons.clone();
                                l.swap(i, i - 1);
                                next = Some(l);
                            }
                        },
                        |ui| {
                            ui.vertical(|ui| {
                                ui.spacing_mut().item_spacing.y = 2.0;
                                ui.horizontal(|ui| {
                                    let (r, _) = ui.allocate_exact_size(vec2(16.0, 16.0), Sense::hover());
                                    ui.painter().rect_filled(r, CornerRadius::same(5), colour(&b.color, BACK));
                                    ui.label(body(&b.name));
                                    if !b.key.is_empty() {
                                        crate::monitors::key(ui, &b.key);
                                    }
                                });
                                ui.label(small(b.steps.iter().map(|x| describe(s, x)).collect::<Vec<_>>().join(". ")));
                            });
                        },
                    );
                });
                if let Some(l) = next {
                    order(cx, &l);
                }
                if Button::secondary("Nuevo botón").icon(Icon::Plus).enabled(s.buttons.len() < 60).clicked(ui) {
                    self.one = Some(Editor { b: Pad::default(), next: Step::default(), hex: String::new(), tab: "" });
                }
                ui.add_space(6.0);
                ui.label(heading("Traer los de ReelStore"));
                Field::new("Enlace de control")
                    .hint("https://reelstore.example/c/…")
                    .help("Cópialo en ReelStore, en el overlay. Se crea un botón por cada escena y cada capa, y se encienden cuando están en pantalla.")
                    .show(ui, &mut self.reel);
                if Button::secondary("Traer botones").icon(Icon::Link2).enabled(!self.reel.trim().is_empty() && !cx.link.busy("reelButtons")).clicked(ui) {
                    cx.link.then(json!({ "do": "reelButtons", "url": self.reel.trim() }), |app, v| {
                        let new: Vec<Pad> = v.get("buttons").cloned().and_then(|b| serde_json::from_value(b).ok()).unwrap_or_default();
                        let reel = v.get("reel").and_then(Value::as_str).unwrap_or_default().to_owned();
                        let mut all = app.s.buttons.clone();
                        let had: Vec<String> = all.iter().flat_map(|b| b.steps.iter().map(|x| x.url.clone())).collect();
                        let before = all.len();
                        all.extend(new.into_iter().filter(|b| b.steps.first().is_some_and(|x| !had.contains(&x.url))));
                        let n = all.len() - before;
                        app.link.then(json!({ "do": "setButtons", "buttons": all, "url": reel }), move |app, _| {
                            app.live.pads.reel.clear();
                            app.toasts.later(if n > 0 { format!("Botones agregados: {n}") } else { "Ya los tenías todos".into() }, reelstore_ui::Tone::Good);
                        });
                    });
                }
                if !s.reel.is_empty() {
                    ui.label(muted(
                        "Conectado. Para que tu programa se encoja con la publicidad en L, agrega en Gráficos una página web con el enlace de salida de ese mismo overlay.",
                    ));
                }
            },
        );
        if closed || done {
            self.open = false;
        }
    }

    fn saved(&mut self) {
        self.one = None;
    }
}

fn pad(ui: &mut Ui, b: &Pad, lit: bool) -> bool {
    let back = colour(&b.color, BACK);
    let ink = ink_over(back);
    let wide = ui.available_width();
    let g = fit(ui, &b.name, semibold(15.0), wide - 16.0, 2);
    let (r, resp) = ui.allocate_exact_size(vec2(wide, 80.0), Sense::click());
    let enabled = ui.is_enabled();
    resp.widget_info(|| WidgetInfo::selected(Role::Button, enabled, lit, &b.name));
    let l = look();
    let p = ui.painter();
    let shape = if resp.is_pointer_button_down_on() { r.shrink(1.5) } else { r };
    p.rect_filled(shape, CornerRadius::same(12), if resp.hovered() { back.lerp_to_gamma(Color32::WHITE, 0.1) } else { back });
    if lit {
        p.rect_stroke(r.expand(2.0), CornerRadius::same(14), Stroke::new(3.0, l.foreground), StrokeKind::Outside);
    } else if resp.has_focus() {
        p.rect_stroke(r.expand(2.0), CornerRadius::same(14), Stroke::new(2.0, l.accent), StrokeKind::Outside);
    }
    let key = (!b.key.is_empty()).then(|| p.layout_no_wrap(b.key.clone(), font(12.0), ink));
    let tall = g.size().y + key.as_ref().map_or(0.0, |k| k.size().y + 3.0);
    let top = r.center().y - tall / 2.0;
    let below = top + g.size().y + 3.0;
    let cut = g.elided;
    p.galley(pos2(r.center().x - g.size().x / 2.0, top), g, ink);
    if let Some(k) = key {
        p.galley(pos2(r.center().x - k.size().x / 2.0, below), k, ink.gamma_multiply(0.75));
    }
    if cut {
        resp.on_hover_text(&b.name).clicked()
    } else {
        resp.clicked()
    }
}

#[derive(Clone, Copy, PartialEq, Eq)]
enum Of {
    Nothing,
    Take,
    Graphic,
    Mic,
    Game,
}

/// What a button can do (as in estudio/buttons.go), and what has to be chosen next.
const DEEDS: [(&str, &str, Of); 11] = [
    ("take", "Pasar una escena al aire", Of::Take),
    ("go", "Pasar lo que está en previa", Of::Nothing),
    ("graphic", "Mostrar u ocultar un gráfico", Of::Graphic),
    ("play", "Marcador, tiempo o letras", Of::Game),
    ("again", "Repetición", Of::Nothing),
    ("ads", "Publicidad", Of::Nothing),
    ("mic", "Silenciar un sonido", Of::Mic),
    ("record", "Grabar", Of::Nothing),
    ("pilot", "Automático", Of::Nothing),
    ("wait", "Esperar", Of::Nothing),
    ("link", "Llamar a otro programa", Of::Nothing),
];

struct Way {
    name: String,
    kind: &'static str,
    n: i64,
}

/// The ways of doing a deed; the first is the usual one.
fn ways(s: &State, x: &Step) -> Vec<Way> {
    let w = |name: &str, kind: &'static str, n: i64| Way { name: name.to_owned(), kind, n };
    match x.what.as_str() {
        "take" | "go" => vec![w("Fundiendo", "", 0), w("Cortando", "cut", 0)],
        "graphic" => vec![w("Alternar", "", 0), w("Mostrar", "show", 0), w("Ocultar", "hide", 0)],
        "mic" => vec![w("Alternar", "", 0), w("Encender", "on", 0), w("Silenciar", "off", 0)],
        "pilot" => vec![w("Escenas", "cameras", 0), w("ATEM", "mixer", 0), w("Escenas y ATEM", "both", 0), w("Canal", "channel", 0)],
        "play" => {
            let Some(g) = s.graphics.iter().find(|g| g.id == x.id) else { return Vec::new() };
            match (g.kind.as_str(), &g.score) {
                ("words", _) => vec![w("Página siguiente", "turn", 1), w("Página anterior", "turn", -1), w("Primera página", "page", 0)],
                ("timer", _) => vec![w("Echar a andar", "clock", 1), w("Parar", "clock", 0)],
                (_, Some(c)) => {
                    let side = |kind: &'static str, name: &str, other: &str| {
                        let name = if name.is_empty() { other.to_owned() } else { name.to_owned() };
                        sport(&c.sport).by.iter().map(move |n| Way { name: format!("+{n} {name}"), kind, n: *n }).collect::<Vec<_>>()
                    };
                    let mut out = side("home", &c.home.name, "Local");
                    out.extend(side("away", &c.away.name, "Visita"));
                    out.extend([w("Correr el tiempo", "clock", 1), w("Parar el tiempo", "clock", 0)]);
                    out
                }
                _ => Vec::new(),
            }
        }
        _ => Vec::new(),
    }
}

/// What a step does, in words.
pub fn describe(s: &State, x: &Step) -> String {
    let way = ways(s, x).into_iter().find(|w| w.kind == x.kind && w.n == x.n).map_or(String::new(), |w| if w.name.starts_with('+') { w.name } else { w.name.to_lowercase() });
    let gone = "algo que ya no está";
    let graphic = || s.graphics.iter().find(|g| g.id == x.id).map_or(gone, |g| &g.name);
    match x.what.as_str() {
        "take" => format!("{} a {}", if x.kind == "cut" { "Corta" } else { "Funde" }, s.take(&x.id).map_or(gone, |t| &t.name)),
        "go" => if x.kind == "cut" { "Corta a la previa" } else { "Funde a la previa" }.into(),
        "graphic" => format!(
            "{} {}",
            match x.kind.as_str() {
                "show" => "Muestra",
                "hide" => "Oculta",
                _ => "Muestra u oculta",
            },
            graphic()
        ),
        "play" => format!("{}: {way}", graphic()),
        "again" => "Pasa la repetición".into(),
        "ads" => "Pasa la publicidad".into(),
        "mic" => format!(
            "{} {}",
            match x.kind.as_str() {
                "on" => "Enciende",
                "off" => "Silencia",
                _ => "Enciende o silencia",
            },
            s.mics.iter().find(|m| m.id == x.id).map_or(gone, |m| &m.name)
        ),
        "record" => "Graba o termina de grabar".into(),
        "pilot" => format!("Automático: {way}"),
        "wait" => format!("Espera {} s", short(x.n as f64 / 10.0)),
        _ if x.kind == "reel" => "Muestra u oculta en ReelStore".into(),
        _ if x.url.contains("/do/scene/") => "Pone una escena de ReelStore".into(),
        _ => "Llama a otro programa".into(),
    }
}

/// Whether a button can have this key: a letter or F1 to F10, but those with a job of their own.
fn key_wrong(s: &State, id: &str, key: &str) -> &'static str {
    if key.is_empty() {
        return "";
    }
    let letter = key.len() == 1 && key.bytes().all(|b| b.is_ascii_uppercase());
    let f = key.strip_prefix('F').and_then(|n| n.parse::<u8>().ok()).is_some_and(|n| (1..=10).contains(&n) && n != 5);
    if !(letter || f) || ["F", "C", "R"].contains(&key) {
        return "Usa una letra o una tecla de F1 a F10. F, C, R y F5 ya tienen su función.";
    }
    if s.buttons.iter().any(|b| b.id != id && b.key == key) {
        "Esa tecla ya la usa otro botón."
    } else {
        ""
    }
}

impl Editor {
    /// Says whether it was closed.
    fn show(&mut self, ctx: &Context, cx: &mut Cx) -> bool {
        let s = cx.s;
        let key = self.b.key.trim().to_uppercase();
        let wrong = key_wrong(s, &self.b.id, &key);
        let (mut back, mut save) = (false, false);
        let ready = !self.b.steps.is_empty() && wrong.is_empty();
        let closed = Dialog::new(if self.b.id.is_empty() { "Nuevo botón" } else { "Cambiar botón" }).width(640.0).show(
            ctx,
            |ui| {
                save = Button::new("Guardar").enabled(ready).clicked(ui);
                back = Button::secondary("Volver").clicked(ui);
            },
            |ui| {
                ui.set_min_height(360.0);
                if tabs(ui, &["Qué hace", "Color y tecla"], &mut self.tab) == "Qué hace" {
                    Field::new("Nombre").hint("Gol local").show(ui, &mut self.b.name);
                    let mut change: Option<(usize, i32)> = None;
                    let n = self.b.steps.len();
                    rows(ui, self.b.steps.iter().enumerate(), |ui, (i, x)| {
                        row(
                            ui,
                            |ui| {
                                ui.spacing_mut().item_spacing.x = 0.0;
                                for (icon, says, by, on) in
                                    [(Icon::Trash2, "Quitarlo", 0, true), (Icon::ArrowDown, "Hacerlo después", 1, i + 1 < n), (Icon::ArrowUp, "Hacerlo antes", -1, i > 0)]
                                {
                                    if Button::icon_only(icon, says).enabled(on).clicked(ui) {
                                        change = Some((i, by));
                                    }
                                }
                            },
                            |ui| {
                                ui.label(muted(format!("{}.", i + 1)));
                                ui.label(body(describe(s, x)));
                            },
                        );
                    });
                    match change {
                        Some((i, 0)) => {
                            self.b.steps.remove(i);
                        }
                        Some((i, by)) => self.b.steps.swap(i, (i as i32 + by) as usize),
                        None => {}
                    }
                    if n < 8 {
                        self.adder(ui, s);
                    }
                    if !wrong.is_empty() {
                        ui.label(muted("Revisa su tecla en «Color y tecla»."));
                    }
                    return;
                }
                let mut on = !self.b.color.is_empty();
                if toggle_row(ui, "Con color", None, &mut on).changed() {
                    self.b.color = if on { "#1f6feb".into() } else { String::new() };
                }
                if on {
                    colours(ui, &mut self.b.color, &mut self.hex);
                }
                let help = if wrong.is_empty() { "Opcional. Funciona con Nodo Estudio al frente, también desde un teclado de botones." } else { "" };
                let mut f = Field::new("Tecla").hint("G").limit(3).error((!wrong.is_empty()).then_some(wrong));
                if !help.is_empty() {
                    f = f.help(help);
                }
                f.show(ui, &mut self.b.key);
            },
        );
        if save {
            let mut b = self.b.clone();
            b.key = key;
            b.name = b.name.trim().to_owned();
            if b.name.is_empty() {
                b.name = describe(s, &b.steps[0]);
            }
            let mut all = s.buttons.clone();
            match all.iter_mut().find(|x| !b.id.is_empty() && x.id == b.id) {
                Some(x) => *x = b,
                None => all.push(b),
            }
            cx.link.then(json!({ "do": "setButtons", "buttons": all, "url": s.reel }), |app, _| app.live.pads.saved());
        }
        closed || back
    }

    /// Adds one more thing to the button.
    fn adder(&mut self, ui: &mut Ui, s: &State) {
        let l = look();
        egui::Frame::new().fill(l.surface_secondary).corner_radius(CornerRadius::same(12)).inner_margin(egui::Margin::same(14)).show(ui, |ui| {
            ui.set_width(ui.available_width());
            ui.spacing_mut().item_spacing.y = 14.0;
            let x = &mut self.next;
            let usual = |x: &mut Step| {
                if let Some(w) = ways(s, x).first() {
                    x.kind = w.kind.to_owned();
                    x.n = w.n;
                }
            };
            let at = DEEDS.iter().position(|d| d.0 == x.what);
            if let Some(i) = choice(ui, "Qué hace", &DEEDS.map(|d| d.1), at) {
                *x = Step { what: DEEDS[i].0.to_owned(), n: if DEEDS[i].0 == "wait" { 20 } else { 0 }, ..Default::default() };
                usual(x);
            }
            let of = DEEDS.iter().find(|d| d.0 == x.what).map_or(Of::Nothing, |d| d.2);
            let things: Vec<(&str, &str)> = match of {
                Of::Nothing => Vec::new(),
                Of::Take => s.takes.iter().map(|t| (t.id.as_str(), t.name.as_str())).collect(),
                Of::Mic => s.mics.iter().map(|m| (m.id.as_str(), m.name.as_str())).collect(),
                Of::Graphic => s.graphics.iter().map(|g| (g.id.as_str(), g.name.as_str())).collect(),
                Of::Game => s.graphics.iter().filter(|g| ["score", "timer", "words"].contains(&g.kind.as_str())).map(|g| (g.id.as_str(), g.name.as_str())).collect(),
            };
            if of != Of::Nothing {
                if things.is_empty() {
                    ui.label(body("Todavía no hay ninguno en este panel."));
                } else {
                    let names: Vec<&str> = things.iter().map(|t| t.1).collect();
                    if let Some(i) = choice(ui, "Cuál", &names, things.iter().position(|t| t.0 == x.id)) {
                        x.id = things[i].0.to_owned();
                        usual(x);
                    }
                }
            }
            if of == Of::Nothing || !x.id.is_empty() {
                let ways = ways(s, x);
                if !ways.is_empty() {
                    let names: Vec<&str> = ways.iter().map(|w| w.name.as_str()).collect();
                    if let Some(i) = choice(ui, "Cómo", &names, ways.iter().position(|w| w.kind == x.kind && w.n == x.n)) {
                        x.kind = ways[i].kind.to_owned();
                        x.n = ways[i].n;
                    }
                }
            }
            if x.what == "wait" {
                let id = ui.make_persistent_id("wait");
                if let Some((v, _)) = slider(id, "Cuánto", x.n as f32 / 10.0, 0.5, 60.0).step(0.5).labeled(ui, |v| format!("{} s", short(v as f64))) {
                    x.n = (v * 10.0).round() as i64;
                }
            }
            if x.what == "link" {
                Field::new("Dirección").hint("https://").help("Se llama al pulsar el botón. Sirve con programas que se manejan por una dirección web.").show(ui, &mut x.url);
            }
            let url = x.url.trim();
            let ready = !x.what.is_empty()
                && (of == Of::Nothing || !x.id.is_empty())
                && (x.what != "link" || (url.starts_with("http://") || url.starts_with("https://")) && url.len() > 8 && !url.contains(char::is_whitespace));
            flow(ui, |ui| {
                if Button::secondary("Agregar al botón").enabled(ready).clicked(ui) {
                    self.b.steps.push(std::mem::take(&mut self.next));
                }
            });
        });
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::Take;

    #[test]
    fn says_what_a_button_does() {
        let s = State { takes: vec![Take { id: "a".into(), name: "Cámara 1".into(), ..Default::default() }], ..Default::default() };
        let x = |what: &str, id: &str, kind: &str, n: i64| Step { what: what.into(), id: id.into(), kind: kind.into(), n, ..Default::default() };
        assert_eq!(describe(&s, &x("take", "a", "cut", 0)), "Corta a Cámara 1");
        assert_eq!(describe(&s, &x("take", "b", "", 0)), "Funde a algo que ya no está");
        assert_eq!(describe(&s, &x("wait", "", "", 15)), "Espera 1,5 s");
        assert_eq!(describe(&s, &x("pilot", "", "channel", 0)), "Automático: canal");
    }

    #[test]
    fn some_keys_are_taken() {
        let s = State { buttons: vec![Pad { id: "1".into(), key: "G".into(), ..Default::default() }], ..Default::default() };
        assert_eq!(key_wrong(&s, "", ""), "");
        assert_eq!(key_wrong(&s, "1", "G"), "");
        assert!(!key_wrong(&s, "2", "G").is_empty());
        for bad in ["F", "R", "F5", "F11", "12", "Ñ"] {
            assert!(!key_wrong(&s, "", bad).is_empty(), "{bad}");
        }
        assert_eq!(key_wrong(&s, "", "F10"), "");
    }
}
