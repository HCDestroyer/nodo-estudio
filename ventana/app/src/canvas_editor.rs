//! Puts a design together layer by layer, over the picture that is on air.
use egui::{pos2, vec2, Color32, Context, CornerRadius, CursorIcon, EventFilter, Pos2, Rect, Role, Sense, Ui, WidgetInfo};
use reelstore_ui::{body, bold, card, flow, heading, look, muted, tabs, toggle_row, Button, Field, Icon, Toasts, Tone};
use serde_json::json;

use crate::cx::Cx;
use crate::designs::{layer_kind, layer_name, new_layer, FONTS, MOTIONS};
use crate::graphic_editor::{leaves, pick};
use crate::graphics::{removing, save, saving};
use crate::media::bring;
use crate::model::{Graphic, Layer};
use crate::pieces::{colours, items, page, range, range_of};
use crate::shape::{drag, resize, Handle, Lines, Place};
use crate::stage::{self, Did, Keys, Piece, Steps};
use crate::words::num;

const MOST: usize = 40;
const NEW: [(&str, &str); 5] = [("media", "Imagen o video"), ("text", "Texto"), ("box", "Fondo"), ("qr", "Código QR"), ("program", "Tu programa")];
const ALIGN: [(&str, &str); 3] = [("left", "Izquierda"), ("center", "Centro"), ("right", "Derecha")];

fn icon(kind: &str) -> Icon {
    match kind {
        "program" => Icon::MonitorPlay,
        "box" => Icon::Square,
        "media" => Icon::Image,
        "text" => Icon::Type,
        _ => Icon::QrCode,
    }
}

struct Hold {
    from: Place,
    id: String,
    handle: Option<Handle>,
    at: Pos2,
}

pub struct CanvasEditor {
    first: Graphic,
    pub g: Graphic,
    steps: Steps<Graphic>,
    pub chosen: String,
    hold: Option<Hold>,
    /// The lines that it is stuck to while it moves.
    lines: [Option<f64>; 2],
    hex: String,
    removing: bool,
    tab: &'static str,
}

fn has_program(g: &Graphic) -> Option<usize> {
    g.layers.iter().position(|l| l.kind == "program" && !l.hidden)
}

/// Whether it keeps its shape when it is stretched.
fn keeps(l: &Layer) -> bool {
    l.kind == "program" && l.fit != "cover" || l.kind == "qr"
}

impl CanvasEditor {
    pub fn new(g: Graphic) -> Self {
        let chosen = g.layers.iter().rev().find(|l| l.kind == "media").map(|l| l.id.clone()).unwrap_or_default();
        CanvasEditor { first: g.clone(), steps: Steps::new(g.clone()), g, chosen, hold: None, lines: [None; 2], hex: String::new(), removing: false, tab: "" }
    }

    fn one(&mut self) -> Option<&mut Layer> {
        self.g.layers.iter_mut().find(|l| l.id == self.chosen)
    }

    /// Puts a layer over the others and chooses it.
    pub fn add(&mut self, l: Layer) {
        self.chosen = l.id.clone();
        self.g.layers.push(l);
    }

    fn twin(&mut self, l: &Layer) {
        if l.kind != "program" && self.g.layers.len() < MOST {
            self.add(Layer { id: new_layer(&l.kind).id, x: (l.x + 3.0).min(95.0), y: (l.y + 3.0).min(95.0), ..l.clone() });
        }
    }

    fn undo(&mut self, back: bool) {
        let before = std::mem::replace(&mut self.g, self.steps.go(back));
        // What comes back is chosen again.
        if let Some(l) = self.g.layers.iter().find(|l| before.layers.iter().all(|b| b.id != l.id)) {
            self.chosen = l.id.clone();
        }
    }

    fn name(&self) -> String {
        let g = &self.g;
        match g.name.trim() {
            "" => g.layers.iter().find(|l| l.kind == "text" && !l.text.is_empty()).map_or("Diseño".into(), |l| l.text.clone()),
            n => n.into(),
        }
    }

    /// Says whether to go back to the library.
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) -> bool {
        let mut back = false;
        page(ui, 1600.0, |ui| {
            back = self.top(ui, cx);
            let wide = ui.available_width();
            if wide > 900.0 {
                let left = wide - 20.0 - (wide * 0.3).clamp(330.0, 420.0);
                ui.horizontal_top(|ui| {
                    ui.spacing_mut().item_spacing.x = 20.0;
                    ui.vertical(|ui| {
                        ui.set_width(left);
                        self.left(ui, cx);
                    });
                    ui.vertical(|ui| self.right(ui, cx));
                });
            } else {
                self.left(ui, cx);
                self.right(ui, cx);
            }
        });
        self.steps.keep(ui, &self.g);
        back
    }

    fn top(&mut self, ui: &mut Ui, cx: &mut Cx) -> bool {
        let mut back = false;
        let s = cx.s;
        let on = s.graphics.iter().any(|x| x.id == self.g.id && x.on);
        let free = !saving(cx);
        let ready = free && !self.g.layers.is_empty();
        flow(ui, |ui| {
            ui.label(body(if self.g.name.is_empty() { "Diseño nuevo" } else { &self.g.name }).font(bold(20.0)));
            ui.add_space(12.0);
            if Button::new("Guardar").enabled(ready).clicked(ui) {
                save(cx, self.g.clone(), &self.name(), false);
            }
            if !on && Button::secondary("Guardar y mostrar").enabled(ready && !s.no_web).clicked(ui) {
                save(cx, self.g.clone(), &self.name(), true);
            }
            back = Button::secondary("Volver").clicked(ui);
            if let Some(back) = self.steps.buttons(ui) {
                self.undo(back);
            }
            if Button::ghost("Guardar en mis diseños").icon(Icon::BookmarkPlus).enabled(!self.g.layers.is_empty()).clicked(ui) {
                let g = Graphic { name: self.name().chars().take(60).collect(), ..self.g.clone() };
                cx.link.then(json!({ "do": "keepDesign", "graphic": g }), |app, _| {
                    let t: &mut Toasts = &mut app.toasts;
                    t.later("Quedó en tus diseños: lo puedes usar en cualquier panel.", Tone::Good);
                });
            }
            if !self.first.id.is_empty() && Button::ghost("Quitar").icon(Icon::Trash2).enabled(free).clicked(ui) {
                self.removing = true;
            }
        });
        back
    }

    fn left(&mut self, ui: &mut Ui, cx: &mut Cx) {
        ui.spacing_mut().item_spacing.y = 14.0;
        self.stage(ui, cx);
        let full = self.g.layers.len() >= MOST;
        let program = self.g.layers.iter().any(|l| l.kind == "program");
        flow(ui, |ui| {
            for (kind, name) in NEW {
                if !Button::secondary(name).name(&format!("Agregar: {name}")).icon(icon(kind)).enabled(!full && !(kind == "program" && program)).clicked(ui) {
                    continue;
                }
                let l = new_layer(kind);
                match kind {
                    "media" => bring(cx.link, "ads", |app, items| {
                        if let Some(e) = &mut app.graphics.canvas {
                            e.add(Layer { items, ..new_layer("media") });
                        }
                    }),
                    "program" => self.add(Layer { x: 0.0, y: 0.0, w: 78.0, h: 78.0, ..l }),
                    "qr" => self.add(Layer { x: 86.0, y: 74.0, w: 11.0, h: 19.6, text: "https://".into(), ..l }),
                    _ => self.add(l),
                }
            }
        });
        let mut text = if has_program(&self.g).is_none() {
            "Este diseño va sobre la imagen. Agrega «Tu programa» si quieres que la imagen se encoja.".to_owned()
        } else {
            "Lo que está debajo de «Tu programa» en la lista se ve alrededor; lo que está encima lo tapa.".to_owned()
        };
        match self.g.layers.iter().filter(|l| l.kind == "media" && l.items.is_empty() && !l.hidden).count() {
            0 => {}
            1 => text += " Un espacio está vacío: no se verá al aire.",
            n => text += &format!(" {n} espacios están vacíos: no se verán al aire."),
        }
        ui.label(muted(text));
    }

    fn screen(&mut self, ui: &mut Ui) {
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 14.0;
            let name = self.name();
            let g = &mut self.g;
            if range(ui, "Se quita", &mut g.seconds, 0, 120, 5, leaves) && g.seconds == 0 {
                g.every_min = 0;
            }
            if g.seconds > 0 {
                range(ui, "Vuelve a salir", &mut g.every_min, 0, 60, 1, |v| if v == 0 { "Solo cuando lo enciendas".into() } else { format!("Cada {v} min, hasta que lo apagues") });
            }
            if let Some(m) = pick(ui, "Cómo entra y cambia de imagen", &MOTIONS, &g.motion) {
                g.motion = m.into();
            }
            Field::new("Nombre en la biblioteca").hint(&name).show(ui, &mut g.name);
        });
    }

    fn right(&mut self, ui: &mut Ui, cx: &mut Cx) {
        ui.spacing_mut().item_spacing.y = 14.0;
        if tabs(ui, &["Capas", "En pantalla"], &mut self.tab) == "En pantalla" {
            self.screen(ui);
            return;
        }
        card(ui, |ui| self.layers(ui));
        let Some(at) = self.g.layers.iter().position(|l| l.id == self.chosen) else { return };
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 14.0;
            ui.label(heading(layer_kind(&self.g.layers[at].kind)));
            ui.push_id(&self.chosen, |ui| fields(ui, cx, &mut self.g.layers[at], &mut self.hex));
        });
    }

    fn layers(&mut self, ui: &mut Ui) {
        ui.spacing_mut().item_spacing.y = 4.0;
        if self.g.layers.is_empty() {
            ui.label(muted("Agrega la primera capa con los botones de abajo de la imagen."));
        }
        let n = self.g.layers.len();
        for i in (0..n).rev() {
            let one = &self.g.layers[i];
            let here = one.id == self.chosen;
            let kind = one.kind.as_str();
            let piece = Piece {
                name: layer_name(one),
                icon: icon(kind),
                ink: if kind == "program" { look().accent } else { look().foreground },
                here,
                hidden: one.hidden,
                locked: one.locked,
                up: i + 1 < n,
                down: i > 0,
                twin: kind != "program" && n < MOST,
                drop: "Quitar la capa",
            };
            let Some(did) = piece.show(ui) else { continue };
            let l = &mut self.g.layers[i];
            match did {
                Did::Choose => self.chosen = l.id.clone(),
                Did::Hide => l.hidden = !l.hidden,
                Did::Lock => l.locked = !l.locked,
                Did::Up => self.g.layers.swap(i, i + 1),
                Did::Down => self.g.layers.swap(i, i - 1),
                Did::Twin => {
                    let l = l.clone();
                    self.twin(&l);
                }
                Did::Drop => {
                    self.g.layers.remove(i);
                    self.chosen.clear();
                }
            }
            return; // the rest is seen in the next turn
        }
    }

    /// The design over the picture on air: each layer is taken, moved and stretched where it is.
    fn stage(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let wide = ui.available_width();
        let (r, resp) = ui.allocate_exact_size(vec2(wide, wide * 9.0 / 16.0), Sense::click_and_drag());
        let enabled = ui.is_enabled();
        resp.widget_info(|| WidgetInfo::labeled(Role::Group, enabled, "El diseño: las flechas mueven la capa elegida, con Mayúsculas cambian su tamaño"));
        if ui.is_rect_visible(r) {
            self.paint(ui, cx, r);
        }
        let to = |q: Pos2| stage::part(r, q);
        self.pointer(ui, &resp, r, to);
        if resp.has_focus() {
            ui.memory_mut(|m| m.set_focus_lock_filter(resp.id, EventFilter { horizontal_arrows: true, vertical_arrows: true, ..Default::default() }));
            self.keys(ui);
        }
    }

    fn paint(&mut self, ui: &mut Ui, cx: &mut Cx, r: Rect) {
        let p = ui.painter().with_clip_rect(r.intersect(ui.clip_rect()));
        let cell = Some(cx.s.program_cell());
        let to = |x: f64, y: f64| r.min + vec2(x as f32, y as f32) / 100.0 * r.size();
        let place = |x: &Layer| Rect::from_min_max(to(x.x, x.y), to(x.x + x.w, x.y + x.h));
        match has_program(&self.g) {
            None => cx.pics.paint(ui, r, CornerRadius::ZERO, cell),
            Some(i) => {
                p.rect_filled(r, CornerRadius::ZERO, Color32::BLACK);
                let own = place(&self.g.layers[i]);
                let k = (own.width() / 16.0).max(own.height() / 9.0);
                let whole = if self.g.layers[i].fit == "cover" { Rect::from_center_size(own.center(), vec2(16.0, 9.0) * k) } else { own };
                cx.pics.paint_in(&p.with_clip_rect(own.intersect(p.clip_rect())), whole, CornerRadius::ZERO, cell);
            }
        }
        if !cx.s.no_web {
            if let Some((t, _)) = cx.drafts.one(ui.ctx(), cx.link, &self.g) {
                p.image(t, r, Rect::from_min_max(pos2(0.0, 0.0), pos2(1.0, 1.0)), Color32::WHITE);
            }
        }
        stage::lines(&p, r, self.lines);
        let Some(one) = self.one().filter(|l| !l.hidden) else { return };
        let b = place(one);
        stage::frame(&p, b, r, one.locked);
    }

    fn pointer(&mut self, ui: &Ui, resp: &egui::Response, r: Rect, to: impl Fn(Pos2) -> Pos2) {
        let place = |x: &Layer| Rect::from_min_size(r.min + vec2(x.x as f32, x.y as f32) / 100.0 * r.size(), vec2(x.w as f32, x.h as f32) / 100.0 * r.size());
        let over = |e: &mut Self, q: Pos2| {
            let one = e.one().filter(|l| !l.hidden && !l.locked)?;
            stage::handle(place(one), r, q)
        };
        if let (Some(q), None) = (resp.hover_pos(), &self.hold) {
            if let Some(h) = over(self, q) {
                ui.ctx().set_cursor_icon(stage::cursor(h));
            } else if self.g.layers.iter().any(|l| !l.hidden && !l.locked && place(l).contains(q)) {
                ui.ctx().set_cursor_icon(CursorIcon::Move);
            }
        }
        // Where the hand went down, and not where it is when the drag is noticed.
        let down = resp.is_pointer_button_down_on() && ui.input(|i| i.pointer.primary_pressed());
        if let Some(q) = ui.input(|i| i.pointer.press_origin()).filter(|_| down) {
            resp.request_focus();
            let handle = over(self, q);
            let hit = |l: &&Layer| !l.hidden && !l.locked && place(l).contains(q);
            let alt = ui.input(|i| i.modifiers.alt);
            let one = self.g.layers.iter().find(|l| l.id == self.chosen);
            let l = if handle.is_some() || alt && one.as_ref().is_some_and(hit) { one } else { self.g.layers.iter().rev().find(hit) };
            self.hold = l.map(|l| Hold { from: Place::of(l), id: l.id.clone(), handle, at: to(q) });
            self.chosen = l.map(|l| l.id.clone()).unwrap_or_default();
        }
        let (Some(h), Some(q)) = (&self.hold, resp.interact_pointer_pos().filter(|_| resp.dragged() || resp.drag_stopped())) else { return self.release(ui) };
        let by = to(q) - h.at;
        let (free, shift) = ui.input(|i| (i.modifiers.command, i.modifiers.shift));
        let near = (!free).then(|| Lines::of(self.g.layers.iter().filter(|o| o.id != h.id && !o.hidden).map(Place::of)));
        let Some(l) = self.g.layers.iter_mut().find(|l| l.id == h.id) else { return };
        let whole = l.kind == "program";
        let (x, y) = (by.x as f64, by.y as f64);
        let (place, lines) = match h.handle {
            Some(k) => resize(h.from, k, x, y, near.as_ref(), keeps(l) || shift, whole),
            None => drag(h.from, x, y, near.as_ref(), whole),
        };
        place.put(l);
        self.lines = lines;
        self.release(ui);
    }

    /// Nothing is held once the hand is up.
    fn release(&mut self, ui: &Ui) {
        if !ui.input(|i| i.pointer.any_down()) {
            self.hold = None;
            self.lines = [None; 2];
        }
    }

    fn keys(&mut self, ui: &Ui) {
        let Keys { by, drop, twin, shift } = stage::keys(ui);
        let Some(l) = self.one() else { return };
        if twin {
            let l = l.clone();
            self.twin(&l);
            return;
        }
        if l.locked {
            return;
        }
        if drop {
            let id = std::mem::take(&mut self.chosen);
            self.g.layers.retain(|l| l.id != id);
            return;
        }
        let Some((dx, dy)) = by else { return };
        let whole = l.kind == "program";
        if !shift {
            drag(Place::of(l), dx * 0.5, dy * 0.5, None, whole).0.put(l);
            return;
        }
        let d = dx + dy;
        let (w, h) = if keeps(l) { (l.w + d, l.h + d * l.h / l.w) } else { (l.w + dx, l.h + dy) };
        if w >= 2.0 && h >= 2.0 && (!whole || l.x + w <= 100.0 && l.y + h <= 100.0) {
            (l.w, l.h) = (w, h);
        }
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        if self.removing {
            let on = cx.s.graphics.iter().any(|x| x.id == self.g.id && x.on);
            let text = format!(
                "{} Tus archivos originales no se tocan.",
                if on { "Está en pantalla: la imagen vuelve a su tamaño." } else { "Se borra de la biblioteca de este programa." }
            );
            self.removing = removing(ctx, cx, &self.first, &text);
        }
    }
}

/// Everything about a layer.
fn fields(ui: &mut Ui, cx: &mut Cx, l: &mut Layer, hex: &mut String) {
    let kind = l.kind.clone();
    let mut fill = l.fit == "cover";
    match kind.as_str() {
        "program" => {
            ui.label(muted("Aquí va la imagen que esté al aire, con sus nombres y su reloj."));
            let help = if fill { "Puede tomar cualquier forma; lo que sobra se recorta." } else { "Se ve completa y guarda su forma." };
            if toggle_row(ui, "Llenar su espacio", Some(help), &mut fill).changed() {
                l.fit = if fill { "cover" } else { "contain" }.into();
                if !fill {
                    l.w = l.w.min(l.h);
                    l.h = l.w;
                }
            }
            return;
        }
        "media" => {
            items(ui, cx, &mut l.items);
            if Button::secondary(if l.items.is_empty() { "Elegir imágenes o videos" } else { "Agregar más" }).icon(Icon::ImagePlus).clicked(ui) {
                bring(cx.link, "ads", |app, new| {
                    if let Some(l) = app.graphics.canvas.as_mut().and_then(|e| e.one()) {
                        l.items.extend(new);
                    }
                });
            }
            ui.label(muted(format!("Medida ideal: {} × {}", (l.w * 19.2).round(), (l.h * 10.8).round())));
            if toggle_row(ui, "Llenar su espacio", Some(if fill { "Lo que sobra se recorta." } else { "Se ve completa, sin recortar." }), &mut fill).changed() {
                l.fit = if fill { "cover" } else { "contain" }.into();
            }
        }
        "qr" => {
            Field::new("Dirección que abre").hint("https://").show(ui, &mut l.text);
        }
        "text" => {
            Field::new("Texto").hint("Tu texto").show(ui, &mut l.text);
            range_of(ui, "Tamaño de letra", &mut l.size, 2.0, 40.0, 0.5, |v| format!("{} %", num(v, 1)));
            if let Some(x) = pick(ui, "Letra", &FONTS, &l.font) {
                l.font = x.into();
            }
            if let Some(x) = pick(ui, "Lugar en su espacio", &ALIGN, &l.align) {
                l.align = x.into();
            }
            toggle_row(ui, "Negrita", None, &mut l.bold);
        }
        _ => {}
    }
    if kind == "text" || kind == "box" {
        colours(ui, &mut l.color, hex);
    }
    range(ui, "Opacidad", &mut l.opacity, 10, 100, 5, |v| format!("{v} %"));
    if kind != "text" {
        range_of(ui, "Esquinas redondeadas", &mut l.radius, 0.0, 20.0, 0.5, |v| if v == 0.0 { "Rectas".into() } else { format!("{} %", num(v, 1)) });
    }
    Field::new("Nombre de la capa").hint("Para encontrarla en la lista").show(ui, &mut l.name);
}
