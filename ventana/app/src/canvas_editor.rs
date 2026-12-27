//! Puts a design together layer by layer, over the picture that is on air.
use egui::{pos2, vec2, Color32, Context, CornerRadius, CursorIcon, EventFilter, Key, Pos2, Rect, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{body, bold, card, fit, flow, font, heading, icons, look, muted, row_of, toggle_row, Button, Field, Icon, Toasts, Tone};
use serde_json::json;

use crate::cx::Cx;
use crate::designs::{layer_kind, layer_name, new_layer, FONTS, MOTIONS};
use crate::graphic_editor::{leaves, pick};
use crate::graphics::{removing, save, saving};
use crate::media::bring;
use crate::model::{Graphic, Layer};
use crate::pieces::{colours, items, page, range, range_of};
use crate::shape::{drag, resize, Handle, Lines, Place, HANDLES};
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
    /// Everything that was done to it, to be undone.
    steps: Vec<Graphic>,
    at: usize,
    pub chosen: String,
    hold: Option<Hold>,
    /// The lines that it is stuck to while it moves.
    lines: [Option<f64>; 2],
    hex: String,
    removing: bool,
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
        CanvasEditor { first: g.clone(), steps: vec![g.clone()], g, at: 0, chosen, hold: None, lines: [None; 2], hex: String::new(), removing: false }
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
        self.at = if back { self.at.saturating_sub(1) } else { (self.at + 1).min(self.steps.len() - 1) };
        let before = std::mem::replace(&mut self.g, self.steps[self.at].clone());
        // What comes back is chosen again.
        if let Some(l) = self.g.layers.iter().find(|l| before.layers.iter().all(|b| b.id != l.id)) {
            self.chosen = l.id.clone();
        }
    }

    /// What was done is a step once the hand lets it go.
    fn keep(&mut self, ui: &Ui) {
        let busy = ui.input(|i| i.pointer.any_down()) || ui.ctx().text_edit_focused();
        if !busy && self.g != self.steps[self.at] {
            self.steps.truncate(self.at + 1);
            self.steps.push(self.g.clone());
            if self.steps.len() > 60 {
                self.steps.remove(0);
            }
            self.at = self.steps.len() - 1;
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
        self.keep(ui);
        back
    }

    fn top(&mut self, ui: &mut Ui, cx: &mut Cx) -> bool {
        let mut back = false;
        let s = cx.s;
        let on = s.graphics.iter().any(|x| x.id == self.g.id && x.on);
        let free = !saving(cx);
        let ready = free && !self.g.layers.is_empty();
        let keys = ui.input(|i| i.modifiers.command && !i.pointer.any_down()) && !ui.ctx().text_edit_focused();
        let pressed = |k: Key, shift: bool| keys && ui.input(|i| i.key_pressed(k) && i.modifiers.shift == shift);
        let (z, y) = (pressed(Key::Z, false), pressed(Key::Z, true) || pressed(Key::Y, false));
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
            if Button::icon_only(Icon::Undo2, "Deshacer").enabled(self.at > 0).clicked(ui) || z {
                self.undo(true);
            }
            if Button::icon_only(Icon::Redo2, "Rehacer").enabled(self.at + 1 < self.steps.len()).clicked(ui) || y {
                self.undo(false);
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
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 14.0;
            ui.label(heading("En pantalla"));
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
        ui.label(heading("Capas"));
        if self.g.layers.is_empty() {
            ui.label(muted("Agrega la primera capa con los botones de abajo de la imagen."));
        }
        let n = self.g.layers.len();
        let l = look();
        for i in (0..n).rev() {
            let one = &self.g.layers[i];
            let here = one.id == self.chosen;
            let (name, kind, hidden, locked) = (layer_name(one).to_owned(), one.kind.clone(), one.hidden, one.locked);
            let mut toggled = None;
            let back = ui.painter().add(egui::Shape::Noop);
            let top = ui.cursor().min;
            row_of(
                ui,
                36.0,
                |ui| {
                    ui.spacing_mut().item_spacing.x = 0.0;
                    let says = |a: &str| format!("{a} {name}");
                    if Button::icon_only(if locked { Icon::Lock } else { Icon::LockOpen }, &says(if locked { "Soltar" } else { "Bloquear" })).clicked(ui) {
                        toggled = Some(false);
                    }
                    if Button::icon_only(if hidden { Icon::EyeOff } else { Icon::Eye }, &says(if hidden { "Mostrar" } else { "Ocultar" })).clicked(ui) {
                        toggled = Some(true);
                    }
                },
                |ui| {
                    let wide = ui.available_width();
                    let (r, resp) = ui.allocate_exact_size(vec2(wide, 36.0), Sense::click());
                    let enabled = ui.is_enabled();
                    resp.widget_info(|| WidgetInfo::selected(Role::Button, enabled, here, &name));
                    let p = ui.painter();
                    icons::paint(p, icons::square(pos2(r.left() + 10.0, r.center().y), 17.0), icon(&kind), if kind == "program" { l.accent } else { l.foreground });
                    let g = fit(ui, &name, font(14.0), wide - 42.0, 2);
                    p.galley(pos2(r.left() + 38.0, r.center().y - g.size().y / 2.0), g, if hidden || !resp.hovered() && !here { l.muted } else { l.foreground });
                    if resp.has_focus() {
                        p.rect_stroke(r, CornerRadius::same(8), Stroke::new(2.0, l.accent), StrokeKind::Inside);
                    }
                    if resp.clicked() {
                        self.chosen = self.g.layers[i].id.clone();
                    }
                },
            );
            match toggled {
                Some(true) => self.g.layers[i].hidden = !hidden,
                Some(false) => self.g.layers[i].locked = !locked,
                None => {}
            }
            if here {
                let mut order = None;
                ui.horizontal(|ui| {
                    ui.spacing_mut().item_spacing.x = 0.0;
                    if Button::icon_only(Icon::ArrowUp, "Traer adelante").enabled(i + 1 < n).clicked(ui) {
                        order = Some(i + 1);
                    }
                    if Button::icon_only(Icon::ArrowDown, "Enviar atrás").enabled(i > 0).clicked(ui) {
                        order = Some(i - 1);
                    }
                    if Button::icon_only(Icon::Copy, "Duplicar").enabled(kind != "program" && n < MOST).clicked(ui) {
                        let l = self.g.layers[i].clone();
                        self.twin(&l);
                    }
                    if Button::icon_only(Icon::Trash2, "Quitar la capa").clicked(ui) {
                        self.g.layers.remove(i);
                        self.chosen.clear();
                    }
                });
                if let Some(to) = order {
                    self.g.layers.swap(i, to);
                }
                let all = Rect::from_min_max(top, pos2(ui.max_rect().right(), ui.cursor().top()));
                ui.painter().set(back, egui::epaint::RectShape::filled(all, CornerRadius::same(10), l.surface_tertiary));
                if order.is_some() || self.g.layers.len() != n {
                    return; // the rest is seen in the next turn
                }
            }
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
        let to = |q: Pos2| pos2((q.x - r.left()) / r.width() * 100.0, (q.y - r.top()) / r.height() * 100.0);
        self.pointer(ui, &resp, r, to);
        if resp.has_focus() {
            ui.memory_mut(|m| m.set_focus_lock_filter(resp.id, EventFilter { horizontal_arrows: true, vertical_arrows: true, ..Default::default() }));
            self.keys(ui);
        }
    }

    fn paint(&mut self, ui: &mut Ui, cx: &mut Cx, r: Rect) {
        let l = look();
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
        let line = Stroke::new(1.0, l.accent);
        if let Some(x) = self.lines[0] {
            p.vline(to(x, 0.0).x, r.y_range(), line);
        }
        if let Some(y) = self.lines[1] {
            p.hline(r.x_range(), to(0.0, y).y, line);
        }
        let Some(one) = self.one().filter(|l| !l.hidden) else { return };
        let b = place(one);
        if one.locked {
            let c = [b.left_top(), b.right_top(), b.right_bottom(), b.left_bottom(), b.left_top()];
            p.extend(egui::Shape::dashed_line(&c, Stroke::new(2.0, Color32::from_white_alpha(180)), 6.0, 5.0));
            return;
        }
        p.rect_stroke(b, CornerRadius::ZERO, Stroke::new(2.0, l.accent), StrokeKind::Middle);
        for h in HANDLES {
            p.circle(handle_at(b, r, h), 5.5, l.accent, Stroke::new(1.0, Color32::BLACK));
        }
    }

    fn pointer(&mut self, ui: &Ui, resp: &egui::Response, r: Rect, to: impl Fn(Pos2) -> Pos2) {
        let place = |x: &Layer| Rect::from_min_size(r.min + vec2(x.x as f32, x.y as f32) / 100.0 * r.size(), vec2(x.w as f32, x.h as f32) / 100.0 * r.size());
        let over = |e: &mut Self, q: Pos2| {
            let one = e.one().filter(|l| !l.hidden && !l.locked)?;
            let b = place(one);
            HANDLES.into_iter().map(|h| (handle_at(b, r, h).distance(q), h)).filter(|x| x.0 < 13.0).min_by(|a, b| a.0.total_cmp(&b.0)).map(|x| x.1)
        };
        if let (Some(q), None) = (resp.hover_pos(), &self.hold) {
            if let Some(h) = over(self, q) {
                ui.ctx().set_cursor_icon(cursor(h));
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
        let (pressed, shift, ctrl) = ui.input(|i| {
            let of = |k: Key| i.key_pressed(k);
            let by =
                [(Key::ArrowLeft, -1.0, 0.0), (Key::ArrowRight, 1.0, 0.0), (Key::ArrowUp, 0.0, -1.0), (Key::ArrowDown, 0.0, 1.0)].into_iter().find(|k| of(k.0)).map(|k| (k.1, k.2));
            ((by, of(Key::Delete) || of(Key::Backspace), of(Key::D)), i.modifiers.shift, i.modifiers.command)
        });
        let (by, drop, twin) = pressed;
        let Some(l) = self.one() else { return };
        if ctrl && twin {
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

/// Where a handle is: always inside the picture, to be taken.
fn handle_at(b: Rect, all: Rect, (x, y): Handle) -> Pos2 {
    let at = b.center() + vec2(x as f32 * b.width() / 2.0, y as f32 * b.height() / 2.0);
    all.shrink(6.0).clamp(at)
}

fn cursor(h: Handle) -> CursorIcon {
    match h {
        (0, _) => CursorIcon::ResizeVertical,
        (_, 0) => CursorIcon::ResizeHorizontal,
        (a, b) if a == b => CursorIcon::ResizeNwSe,
        _ => CursorIcon::ResizeNeSw,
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
