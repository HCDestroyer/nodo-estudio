//! Adds a scene: a camera, a phone, a signal, a screen, a file, a page or several at once.
use egui::{pos2, vec2, Align2, Color32, CornerRadius, Rect, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{body, bold, card, choice, flow, font, grid_fixed, icons, look, muted, row, rows, semibold, small, spinner, toggle_row, Button, Field, Icon, Kind};
use serde_json::{json, Value};

use crate::cx::{Cx, View};
use crate::frame_editor::{spots_of, FrameEditor};
use crate::model::{Device, Devices};
use crate::pieces::{note, page, title, wrong};
use crate::saver::SaverForm;
use crate::words::words_for;

const WAYS: [(Icon, &str); 8] = [
    (Icon::Camera, "Cámara o capturadora"),
    (Icon::Smartphone, "Teléfono"),
    (Icon::RadioTower, "Señal por red"),
    (Icon::Monitor, "Pantalla o programa"),
    (Icon::Image, "Imagen o video"),
    (Icon::Sparkles, "Salvapantallas"),
    (Icon::Globe, "Página web"),
    (Icon::LayoutGrid, "Varias en una"),
];

/// Where each scene goes: left, top, width and height, in parts of the picture.
pub const LAYOUTS: [(&str, &str, &[[f32; 4]]); 4] = [
    ("side", "Lado a lado", &[[0.0, 0.0, 0.5, 1.0], [0.5, 0.0, 0.5, 1.0]]),
    ("corner", "Una en la esquina", &[[0.0, 0.0, 1.0, 1.0], [0.7, 0.6778, 0.27, 0.27]]),
    ("three", "Una grande y dos", &[[0.0, 0.0, 0.65625, 1.0], [0.65625, 0.0, 0.34375, 0.5], [0.65625, 0.5, 0.34375, 0.5]]),
    ("four", "Cuatro", &[[0.0, 0.0, 0.5, 0.5], [0.5, 0.0, 0.5, 0.5], [0.0, 0.5, 0.5, 0.5], [0.5, 0.5, 0.5, 0.5]]),
];

const SIGNALS: [(&str, &str, &str); 5] = [
    ("SRT", "srt://192.168.1.50:9000", "La mejor para otro estudio, un codificador o un servidor. Con srt://:9000 esta computadora espera a que el otro equipo envíe."),
    ("UDP o RTP", "udp://239.1.1.1:5000", "Para la red local: unicast o multicast. Con varias redes, agrega ?localaddr= y la dirección de la que recibe."),
    ("HLS", "https://servidor/canal/index.m3u8", "Señales de internet que terminan en .m3u8. Llegan con varios segundos de retraso."),
    ("RTSP", "rtsp://usuario:clave@192.168.1.60/stream", "Cámaras de red y grabadores."),
    ("RTMP", "rtmp://servidor/live/clave", "Se toma de un servidor que ya la tiene."),
];

#[derive(Default)]
pub struct AddView {
    way: usize,
    asked: bool,
    found: Option<Devices>,
    /// The phone that was just added.
    phone: String,
    signal: usize,
    url: String,
    name: String,
    sound: bool,
    wrong: String,
    layout: usize,
    parts: Vec<String>,
    pub saver: SaverForm,
}

/// Whether this computer waits for that signal, instead of going for it.
fn waits(url: &str) -> bool {
    let u = url.trim().to_lowercase();
    u.starts_with("udp:")
        || u.starts_with("rtp:")
        || u.starts_with("srt://:")
        || u.starts_with("srt://0.0.0.0")
        || u.starts_with("srt:") && (u.contains("?mode=listener") || u.contains("&mode=listener"))
}

/// A name for an address, without the password that it may have.
fn name_of(url: &str) -> String {
    let Some((scheme, rest)) = url.trim().split_once("://") else { return "Señal por red".into() };
    let host = rest.split(['/', '?']).next().unwrap_or_default();
    let host = host.rsplit('@').next().unwrap_or_default();
    format!("{} {host}", scheme.to_uppercase()).trim().chars().take(40).collect()
}

/// The name of a window, without that of its program.
fn window_name(name: &str) -> String {
    let n = match name.strip_prefix('[').and_then(|r| r.split_once(']')) {
        Some((_, r)) => r.trim_start_matches(':').trim_start(),
        None => name,
    };
    let n: String = n.chars().take(40).collect();
    if n.is_empty() {
        "Programa".into()
    } else {
        n
    }
}

fn add(cx: &mut Cx, mut take: Value) {
    if take.get("volume").is_none() {
        take["volume"] = json!(100);
    }
    if take.get("sound").is_none() {
        take["sound"] = json!(false);
    }
    cx.link.then(json!({ "do": "addTake", "take": take }), |app, _| app.view = View::Live);
}

fn looking(ui: &mut Ui) {
    ui.horizontal(|ui| {
        spinner(ui, 18.0);
        ui.label(body("Buscando"));
    });
}

/// One that was found, and its button.
fn found(ui: &mut Ui, cx: &mut Cx, name: &str, note: &str, take: Value) {
    let free = !cx.link.busy("addTake");
    row(
        ui,
        |ui| {
            if Button::secondary("Agregar").name(&format!("Agregar {name}")).enabled(free).clicked(ui) {
                add(cx, take);
            }
        },
        |ui| {
            ui.vertical(|ui| {
                ui.spacing_mut().item_spacing.y = 1.0;
                ui.label(body(name));
                if !note.is_empty() {
                    ui.label(small(note));
                }
            });
        },
    );
}

impl AddView {
    fn look_for(&mut self, cx: &mut Cx) {
        self.asked = true;
        self.found = None;
        cx.link.then(json!({ "get": "devices" }), |app, v| app.add.found = Some(serde_json::from_value(v).unwrap_or_default()));
    }

    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        if !self.asked {
            self.look_for(cx);
        }
        page(ui, 1024.0, |ui| {
            row(
                ui,
                |ui| {
                    if Button::secondary("Volver").clicked(ui) {
                        *cx.view = View::Live;
                    }
                },
                |ui| ui.label(body("Agregar una escena").font(bold(20.0))),
            );
            let wide = ui.available_width() > 720.0;
            let side = if wide { 250.0 } else { ui.available_width() };
            let ways = |ui: &mut Ui, way: &mut usize| {
                ui.set_width(side);
                ui.spacing_mut().item_spacing.y = 6.0;
                for (i, (icon, name)) in WAYS.iter().enumerate() {
                    if way_button(ui, *icon, name, *way == i) {
                        *way = i;
                    }
                }
            };
            if wide {
                ui.horizontal_top(|ui| {
                    ui.spacing_mut().item_spacing.x = 24.0;
                    ui.vertical(|ui| ways(ui, &mut self.way));
                    ui.vertical(|ui| card(ui, |ui| self.body(ui, cx)));
                });
            } else {
                ways(ui, &mut self.way);
                card(ui, |ui| self.body(ui, cx));
            }
        });
    }

    fn body(&mut self, ui: &mut Ui, cx: &mut Cx) {
        ui.spacing_mut().item_spacing.y = 16.0;
        let s = cx.s;
        let busy = cx.link.busy("addTake");
        match self.way {
            0 => {
                if title(
                    ui,
                    "Conectadas a esta computadora",
                    "Un mezclador ATEM o una capturadora por USB aparece aquí como una cámara. Si está abierta en otro programa, ciérralo primero.",
                    Some((Icon::RefreshCw, "Buscar otra vez")),
                ) {
                    self.look_for(cx);
                }
                match &self.found {
                    None => looking(ui),
                    Some(f) if f.cameras.is_empty() => {
                        ui.label(body("No hay ninguna. Conéctala y busca otra vez."));
                    }
                    Some(f) => rows(ui, &f.cameras, |ui, d| {
                        let note = if s.takes.iter().any(|t| t.device == d.id) { "Ya está en tus escenas" } else { "" };
                        found(ui, cx, &d.name, note, json!({ "kind": "camera", "device": d.id, "name": d.name }));
                    }),
                }
            }
            1 => {
                title(ui, "Usa un teléfono como cámara", if self.phone.is_empty() { "Llega por la red Wi-Fi, con su sonido. Puedes agregar varios." } else { "" }, None);
                if self.phone.is_empty() {
                    if Button::new("Mostrar el código").enabled(!busy).clicked(ui) {
                        cx.link.then(json!({ "do": "addTake", "take": { "kind": "phone", "name": "Teléfono", "volume": 100, "sound": false } }), |app, v| {
                            app.add.phone = v.get("id").and_then(Value::as_str).unwrap_or_default().to_owned();
                        });
                    }
                } else {
                    cx.phones.guide(ui, cx.s, cx.link, &self.phone);
                    let here = s.has.get(&self.phone).copied().unwrap_or(false);
                    if Button::new(if here { "Listo" } else { "Seguir en las escenas" }).clicked(ui) {
                        *cx.view = View::Live;
                    }
                }
            }
            2 => self.signal(ui, cx, busy),
            3 => self.screens(ui, cx),
            4 => {
                title(ui, "Un archivo de esta computadora", "El video empieza de nuevo al terminar. Puedes cambiarlo en los ajustes de la escena.", None);
                flow(ui, |ui| {
                    for (icon, text, kind) in [(Icon::Image, "Elegir imagen", "image"), (Icon::Film, "Elegir video", "video")] {
                        if Button::secondary(text).icon(icon).enabled(!busy && !cx.link.busy("pick")).clicked(ui) {
                            cx.link.then(json!({ "do": "pick", "kind": kind }), move |app, v| {
                                let Some(path) = v["paths"][0].as_str() else { return };
                                let name = path.rsplit(['/', '\\']).next().unwrap_or_default();
                                let name = name.rsplit_once('.').map_or(name, |n| n.0);
                                let video = kind == "video";
                                let take =
                                    json!({ "kind": kind, "file": path, "name": if name.is_empty() { "Archivo" } else { name }, "loop": video, "sound": video, "volume": 100 });
                                app.link.then(json!({ "do": "addTake", "take": take }), |app, _| app.view = View::Live);
                            });
                        }
                    }
                });
            }
            5 if s.no_web => {
                title(ui, "Un salvapantallas", "Falta el componente que lo dibuja. Instala Nodo Estudio otra vez.", None);
            }
            5 => {
                title(ui, "Una imagen en movimiento para las pausas", "Se mueve sin parar mientras está al aire. No lleva sonido.", None);
                self.saver.show(ui, cx, |app| Some(&mut app.add.saver));
                if Button::new("Agregar").enabled(!busy && self.saver.ready()).clicked(ui) {
                    add(cx, json!({ "kind": "saver", "name": "Salvapantallas", "saver": self.saver.done() }));
                }
            }
            6 if s.no_web => {
                title(ui, "Una página web", "Falta el componente que abre páginas web. Instala Nodo Estudio otra vez.", None);
            }
            6 => {
                title(
                    ui,
                    "Una página web",
                    "Se abre dentro del estudio, del tamaño de la imagen. Sirve para un marcador, un mapa, una presentación o la pantalla de publicidad de otro programa.",
                    None,
                );
                Field::new("Dirección").hint("https://").show(ui, &mut self.url);
                Field::new("Nombre").hint("Marcador").show(ui, &mut self.name);
                toggle_row(ui, "Usar su sonido", Some("Se oye solo mientras la escena está al aire."), &mut self.sound);
                let url = self.url.trim();
                if Button::new("Agregar").enabled(!busy && !url.is_empty()).clicked(ui) {
                    let host: String = url.split_once("://").map_or(url, |x| x.1).split('/').next().unwrap_or_default().chars().take(40).collect();
                    let name = [self.name.trim(), &host, "Página web"].into_iter().find(|n| !n.is_empty()).unwrap_or_default().to_owned();
                    add(cx, json!({ "kind": "web", "url": url, "name": name, "sound": self.sound }));
                }
            }
            _ => self.mix(ui, cx, busy),
        }
    }

    fn signal(&mut self, ui: &mut Ui, cx: &mut Cx, busy: bool) {
        title(ui, "Una señal que llega por la red", "De otro estudio, un codificador, una cámara de red, un servidor o internet, con su sonido.", None);
        if let Some(i) = choice(ui, "", &SIGNALS.map(|x| x.0), Some(self.signal)) {
            self.signal = i;
        }
        let (_, example, help) = SIGNALS[self.signal];
        ui.label(muted(help));
        if Field::new("Dirección").hint(example).help("Se reconoce sola por cómo empieza. La clave de SRT va en la misma dirección: ?passphrase=").show(ui, &mut self.url).changed()
        {
            self.wrong.clear();
        }
        Field::new("Nombre").hint("Cámara del estadio").show(ui, &mut self.name);
        if waits(&self.url) {
            note(ui, "Esta computadora esperará la señal. La primera vez, Windows puede preguntar si la dejas entrar por la red.");
        }
        wrong(ui, &self.wrong);
        if Button::new("Agregar").enabled(!busy && !self.url.trim().is_empty()).clicked(ui) {
            self.wrong.clear();
            let name = if self.name.trim().is_empty() { name_of(&self.url) } else { self.name.trim().to_owned() };
            cx.link.answer(json!({ "do": "addTake", "take": { "kind": "stream", "url": self.url.trim(), "name": name, "sound": true, "volume": 100 } }), |app, r| match r {
                Ok(_) => app.view = View::Live,
                Err(e) => app.add.wrong = words_for(&e).into(),
            });
        }
    }

    fn screens(&mut self, ui: &mut Ui, cx: &mut Cx) {
        if title(ui, "Pantallas", "", Some((Icon::RefreshCw, "Buscar otra vez"))) {
            self.look_for(cx);
        }
        let Some(f) = &self.found else {
            looking(ui);
            return;
        };
        let many = f.screens.len() > 1;
        rows(ui, f.screens.iter().enumerate(), |ui, (i, d): (usize, &Device)| {
            let name = format!("Pantalla {}", i + 1);
            found(ui, cx, if many { &name } else { "Esta pantalla" }, &d.name, json!({ "kind": "screen", "device": d.id, "name": if many { &name } else { "Pantalla" } }));
        });
        title(ui, "Programas abiertos", "Solo sale esa ventana, aunque la tape otra, pero no la minimices. Su sonido se enciende en los ajustes de la escena.", None);
        if f.windows.is_empty() {
            ui.label(body("No hay ninguno abierto."));
        }
        rows(ui, &f.windows, |ui, d| found(ui, cx, &d.name, "", json!({ "kind": "window", "device": d.id, "name": window_name(&d.name) })));
    }

    /// Puts scenes together: first the places, then who goes in each one.
    fn mix(&mut self, ui: &mut Ui, cx: &mut Cx, busy: bool) {
        let s = cx.s;
        title(ui, "Elige cómo se reparten", "Después toca las escenas en orden: la primera va en el lugar 1. Luego puedes mover, agrandar y recortar cada una.", None);
        grid_fixed(ui, LAYOUTS.len(), 136.0, 12.0, |ui, i| {
            if layout_button(ui, i, self.layout == i) {
                self.layout = i;
            }
        });
        let (id, _, boxes) = LAYOUTS[self.layout];
        self.parts.retain(|p| s.take(p).is_some());
        self.parts.truncate(boxes.len());
        let usable: Vec<_> = s.takes.iter().filter(|t| t.kind != "mix").collect();
        flow(ui, |ui| {
            for t in &usable {
                let at = self.parts.iter().position(|p| *p == t.id);
                let text = at.map_or(t.name.clone(), |n| format!("{}  {}", n + 1, t.name));
                if Button::new(&text).name(&t.name).kind(if at.is_some() { Kind::Lit } else { Kind::Secondary }).selected(at.is_some()).clicked(ui) {
                    match at {
                        Some(n) => {
                            self.parts.remove(n);
                        }
                        None => {
                            if self.parts.len() == boxes.len() {
                                self.parts.remove(0);
                            }
                            self.parts.push(t.id.clone());
                        }
                    }
                }
            }
        });
        flow(ui, |ui| {
            let left = boxes.len() - self.parts.len();
            if Button::new("Agregar escena").enabled(!busy && left == 0).clicked(ui) {
                let names: Vec<&str> = self.parts.iter().filter_map(|p| s.take(p)).map(|t| t.name.as_str()).collect();
                let name: String = names.join(" y ").chars().take(60).collect();
                add(cx, json!({ "kind": "mix", "layout": id, "parts": self.parts, "name": name }));
            }
            if Button::secondary("Mover y recortar antes").icon(Icon::Crop).enabled(!busy && left == 0).clicked(ui) {
                cx.arrange(FrameEditor::of(self.parts.clone(), spots_of(self.layout)));
            }
            if usable.len() < boxes.len() {
                ui.label(muted(format!("Primero agrega {} escenas.", boxes.len())));
            } else if left > 0 {
                ui.label(muted(format!("Faltan {left} por elegir.")));
            }
        });
    }
}

fn way_button(ui: &mut Ui, icon: Icon, name: &str, on: bool) -> bool {
    let l = look();
    let (r, resp) = ui.allocate_exact_size(vec2(ui.available_width(), 48.0), Sense::click());
    let enabled = ui.is_enabled();
    resp.widget_info(|| WidgetInfo::selected(Role::Button, enabled, on, name));
    let p = ui.painter();
    if on || resp.hovered() {
        p.rect_filled(r, CornerRadius::same(l.radius), if on { l.default } else { l.surface });
    }
    if resp.has_focus() {
        p.rect_stroke(r, CornerRadius::same(l.radius), Stroke::new(2.0, l.accent), StrokeKind::Inside);
    }
    icons::paint(p, Rect::from_center_size(pos2(r.left() + 24.0, r.center().y), vec2(20.0, 20.0)), icon, if on { l.accent } else { l.foreground });
    p.text(pos2(r.left() + 46.0, r.center().y), Align2::LEFT_CENTER, name, semibold(14.5), l.foreground);
    resp.clicked()
}

fn layout_button(ui: &mut Ui, i: usize, on: bool) -> bool {
    let (_, name, boxes) = LAYOUTS[i];
    let l = look();
    let wide = ui.available_width();
    let (r, resp) = ui.allocate_exact_size(vec2(wide, (wide - 16.0) * 9.0 / 16.0 + 42.0), Sense::click());
    let enabled = ui.is_enabled();
    resp.widget_info(|| WidgetInfo::selected(Role::Button, enabled, on, name));
    let p = ui.painter();
    p.rect(
        r,
        CornerRadius::same(12),
        if resp.hovered() { l.surface_secondary } else { Color32::TRANSPARENT },
        Stroke::new(if on { 2.0 } else { 1.0 }, if on { l.accent } else { l.border }),
        StrokeKind::Inside,
    );
    let screen = Rect::from_min_size(r.min + vec2(8.0, 8.0), vec2(wide - 16.0, (wide - 16.0) * 9.0 / 16.0));
    p.rect_filled(screen, CornerRadius::same(6), Color32::BLACK);
    for (n, [x, y, w, h]) in boxes.iter().enumerate() {
        let b = Rect::from_min_size(screen.min + vec2(x * screen.width(), y * screen.height()), vec2(w * screen.width(), h * screen.height()));
        p.rect(b.shrink(1.0), CornerRadius::same(4), l.surface_tertiary, Stroke::new(1.0, Color32::BLACK), StrokeKind::Inside);
        p.text(b.center(), Align2::CENTER_CENTER, (n + 1).to_string(), semibold(12.0), l.foreground);
    }
    p.text(pos2(r.center().x, r.bottom() - 17.0), Align2::CENTER_CENTER, name, font(13.5), l.foreground);
    resp.clicked()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn names_a_signal_without_its_password() {
        assert_eq!(name_of("rtsp://ana:secreto@10.0.0.9:554/a"), "RTSP 10.0.0.9:554");
        assert_eq!(name_of("srt://:9000?passphrase=x"), "SRT :9000");
        assert_eq!(name_of("algo"), "Señal por red");
    }

    #[test]
    fn knows_who_calls() {
        for u in ["udp://239.1.1.1:5000", "srt://:9000", "SRT://0.0.0.0:9", "srt://a:1?x=1&mode=listener"] {
            assert!(waits(u), "{u}");
        }
        assert!(!waits("srt://10.0.0.1:9000") && !waits("rtmp://a/b"));
    }

    #[test]
    fn a_window_goes_without_its_program() {
        assert_eq!(window_name("[a.exe]: Mi documento"), "Mi documento");
        assert_eq!(window_name("[a.exe]:"), "Programa");
        assert_eq!(window_name("Solo"), "Solo");
    }
}
