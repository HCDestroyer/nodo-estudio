//! The page of a scene, to use it: what is done over its picture is done in the page, in order.
use egui::{pos2, vec2, Color32, Context, CornerRadius, Event, EventFilter, Key, Modifiers, MouseWheelUnit, Pos2, Rect, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{look, muted, spinner, Button, Dialog, Icon};
use serde_json::{json, Value};

use crate::cx::Cx;

pub struct PageView {
    pub id: String,
    waiting: Vec<Value>,
    pub busy: bool,
    /// The last press: when, where, and how many in a row.
    press: (f64, Pos2, i64),
    held: bool,
    inside: bool,
    /// The last key that went down, for the letter that comes out of it.
    code: u8,
    focused: bool,
    first: bool,
}

/// The key as Windows names it.
fn code(k: Key) -> Option<u8> {
    let name = k.name();
    if let [c] = name.as_bytes() {
        if c.is_ascii_uppercase() || c.is_ascii_digit() {
            return Some(*c);
        }
    }
    if let Some(n) = name.strip_prefix('F').and_then(|n| n.parse::<u8>().ok()).filter(|n| (1..=24).contains(n)) {
        return Some(0x6f + n);
    }
    Some(match k {
        Key::Backspace => 0x08,
        Key::Tab => 0x09,
        Key::Enter => 0x0d,
        Key::Space => 0x20,
        Key::PageUp => 0x21,
        Key::PageDown => 0x22,
        Key::End => 0x23,
        Key::Home => 0x24,
        Key::ArrowLeft => 0x25,
        Key::ArrowUp => 0x26,
        Key::ArrowRight => 0x27,
        Key::ArrowDown => 0x28,
        Key::Insert => 0x2d,
        Key::Delete => 0x2e,
        _ => return None,
    })
}

/// What a key writes by itself.
fn text(k: Key) -> &'static str {
    match k {
        Key::Enter => "\r",
        Key::Tab => "\t",
        Key::Backspace => "\u{8}",
        _ => "",
    }
}

fn key(kind: &str, code: u8, text: &str, m: Modifiers) -> Value {
    let plain = !text.is_empty();
    json!({ "kind": kind, "code": code, "text": text, "shift": m.shift, "ctrl": m.ctrl && !plain, "alt": m.alt && !plain })
}

impl PageView {
    pub fn new(id: &str) -> Self {
        PageView { id: id.into(), waiting: Vec::new(), busy: false, press: (-1.0, Pos2::ZERO, 0), held: false, inside: false, code: 0, focused: false, first: true }
    }

    fn put(&mut self, v: Value) {
        if v["kind"] == "move" && self.waiting.last().is_some_and(|l| l["kind"] == "move") {
            self.waiting.pop(); // only where it is now matters
        }
        self.waiting.push(v);
    }

    fn flush(&mut self, cx: &mut Cx) {
        if self.busy || self.waiting.is_empty() {
            return;
        }
        self.busy = true;
        let touches = std::mem::take(&mut self.waiting);
        cx.link.answer(json!({ "do": "touchPage", "id": self.id, "touches": touches }), |app, r| {
            if let Some(p) = app.live.editor.as_mut().and_then(|e| e.page.as_mut()) {
                p.busy = false;
            }
            if let Err(e) = r {
                app.say(&e);
            }
        });
    }

    /// Says whether it was closed.
    pub fn show(&mut self, ctx: &Context, cx: &mut Cx, name: &str) -> bool {
        let screen = ctx.content_rect();
        let wide = ((screen.height() - 290.0) * 16.0 / 9.0).min(screen.width() - 76.0).max(320.0);
        let mut done = false;
        let mut asked = None;
        let closed = Dialog::new(name).width(wide + 44.0).show(
            ctx,
            |ui| {
                done = Button::new("Listo").clicked(ui);
                ui.with_layout(egui::Layout::left_to_right(egui::Align::Center), |ui| {
                    if Button::ghost("Ir al inicio").icon(Icon::House).clicked(ui) {
                        asked = Some("home");
                    }
                    if Button::ghost("Recargar").icon(Icon::RotateCw).clicked(ui) {
                        asked = Some("reload");
                    }
                });
            },
            |ui| {
                self.picture(ui, cx, name);
                ui.label(muted("Lo que haces aquí se ve igual en la escena. Si está al aire, lo ve el público: para escribir una contraseña, sácala antes."));
            },
        );
        if let Some(kind) = asked {
            self.put(json!({ "kind": kind }));
        }
        self.flush(cx);
        ctx.request_repaint_after_secs(0.05);
        done || closed
    }

    fn picture(&mut self, ui: &mut Ui, cx: &mut Cx, name: &str) {
        let wide = ui.available_width();
        let (r, resp) = ui.allocate_exact_size(vec2(wide, wide * 9.0 / 16.0), Sense::click_and_drag());
        let enabled = ui.is_enabled();
        resp.widget_info(|| WidgetInfo::labeled(Role::Group, enabled, format!("Página de {name}. Escape para salir.")));
        ui.painter().rect_filled(r, CornerRadius::ZERO, Color32::BLACK);
        match cx.drafts.page(cx.link, &self.id) {
            Some(t) => {
                ui.painter().image(t, r, Rect::from_min_max(pos2(0.0, 0.0), pos2(1.0, 1.0)), Color32::WHITE);
            }
            None => {
                let mut over = ui.new_child(egui::UiBuilder::new().id_salt("waiting").max_rect(Rect::from_center_size(r.center(), vec2(30.0, 30.0))));
                spinner(&mut over, 28.0);
            }
        }
        if std::mem::take(&mut self.first) {
            resp.request_focus();
        }
        let focused = resp.has_focus();
        if focused {
            ui.painter().rect_stroke(r.expand(3.0), CornerRadius::same(3), Stroke::new(2.0, look().accent), StrokeKind::Inside);
            ui.memory_mut(|m| m.set_focus_lock_filter(resp.id, EventFilter { tab: true, horizontal_arrows: true, vertical_arrows: true, escape: false }));
        }
        if focused != self.focused {
            self.focused = focused;
            self.put(json!({ "kind": if focused { "focus" } else { "blur" } }));
        }
        let over = resp.contains_pointer();
        let (events, now) = ui.input(|i| (i.events.clone(), i.time));
        for e in events {
            self.event(e, r, over, now, focused, &resp);
        }
        if over {
            ui.input_mut(|i| i.smooth_scroll_delta = egui::Vec2::ZERO); // the page moves, and not what is around it
        }
    }

    fn event(&mut self, e: Event, r: Rect, over: bool, now: f64, focused: bool, resp: &egui::Response) {
        let place = |kind: &str, p: Pos2, m: Modifiers| {
            let at = (p - r.min) / r.size();
            json!({ "kind": kind, "x": at.x, "y": at.y, "shift": m.shift, "ctrl": m.ctrl, "alt": m.alt })
        };
        let with = |mut v: Value, k: &str, x: Value| {
            v[k] = x;
            v
        };
        match e {
            Event::PointerMoved(p) if r.contains(p) || self.held => {
                self.inside = true;
                self.put(with(place("move", p, Modifiers::NONE), "held", self.held.into()));
            }
            Event::PointerMoved(_) | Event::PointerGone if self.inside => {
                self.inside = false;
                self.put(json!({ "kind": "leave" }));
            }
            Event::PointerButton { pos, button: egui::PointerButton::Primary, pressed: true, modifiers } if r.contains(pos) => {
                resp.request_focus();
                let again = now - self.press.0 < 0.5 && self.press.1.distance(pos) < 4.0;
                self.press = (now, pos, if again { self.press.2 % 3 + 1 } else { 1 });
                self.held = true;
                self.put(with(place("down", pos, modifiers), "clicks", self.press.2.into()));
            }
            Event::PointerButton { pos, button: egui::PointerButton::Primary, pressed: false, modifiers } if self.held => {
                self.held = false;
                self.put(with(place("up", pos, modifiers), "clicks", self.press.2.into()));
            }
            Event::MouseWheel { unit, delta, modifiers, .. } if over => {
                let k = match unit {
                    MouseWheelUnit::Point => 1.0,
                    MouseWheelUnit::Line => 100.0,
                    MouseWheelUnit::Page => 700.0,
                };
                let p = resp.hover_pos().unwrap_or(r.center());
                let v = with(place("wheel", p, modifiers), "dx", ((delta.x * k).round() as i64).into());
                self.put(with(v, "dy", ((delta.y * k).round() as i64).into()));
            }
            Event::Key { key: Key::Escape, .. } => {} // the way out for who only uses the keyboard
            Event::Key { key: k, pressed, modifiers: m, .. } if focused => {
                let Some(c) = code(k) else { return };
                if pressed {
                    self.code = c;
                    // Text says which letter comes out, with its accent.
                    if text(k).is_empty() && c != 0x2d && c != 0x2e && !(0x21..=0x28).contains(&c) && !(0x70..=0x87).contains(&c) && m.ctrl == m.alt {
                        return;
                    }
                }
                self.put(key(if pressed { "key" } else { "keyup" }, c, text(k), m));
            }
            Event::Text(t) if focused => {
                for c in t.chars() {
                    self.put(key("key", self.code, &c.to_string(), Modifiers::NONE));
                }
            }
            // The window reads the board by itself; the page is told of the keys, and reads it too.
            Event::Copy | Event::Cut | Event::Paste(_) if focused => {
                let c = match e {
                    Event::Copy => b'C',
                    Event::Cut => b'X',
                    _ => b'V',
                };
                self.put(key("key", c, "", Modifiers::CTRL));
                self.put(key("keyup", c, "", Modifiers::CTRL));
            }
            _ => {}
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn names_the_keys_as_windows_does() {
        for (k, want) in [(Key::A, 0x41), (Key::Num7, 0x37), (Key::F1, 0x70), (Key::F12, 0x7b), (Key::F, 0x46), (Key::Enter, 0x0d), (Key::ArrowDown, 0x28), (Key::Delete, 0x2e)] {
            assert_eq!(code(k), Some(want), "{k:?}");
        }
        assert_eq!(code(Key::Comma), None);
    }

    #[test]
    fn only_the_last_place_waits() {
        let mut p = PageView::new("a");
        for k in ["move", "move", "down", "move", "move"] {
            p.put(json!({ "kind": k }));
        }
        assert_eq!(p.waiting.iter().map(|v| v["kind"].as_str().unwrap()).collect::<Vec<_>>(), ["move", "down", "move"]);
    }
}
