//! The parts of a broadcast of the server of Nodo: how its picture goes out, what is seen without a signal, and which one it is.
use egui::Ui;
use reelstore_ui::{body, choice, flow, muted, row, rows, select, semibold, separator, small, toggle_row, Button, Field, Icon};
use serde_json::json;

use crate::cx::Cx;
use crate::model::{Nodo, Quality};
use crate::pieces::note;

const MODES: [(&str, &str, &str); 3] = [
    ("auto", "Automático", "Sale tal cual si las plataformas lo aceptan, y se convierte solo si hace falta."),
    ("encode", "Convertir", "Siempre se convierte en el servidor. Es lo más estable, y le da más trabajo."),
    ("copy", "Sin convertir", "Sale como la envías, con su tamaño completo. Algunas plataformas pueden rechazarla."),
];
const HEIGHTS: [i64; 8] = [0, 2160, 1440, 1080, 720, 540, 480, 360];
const RATES: [i64; 6] = [0, 24, 25, 30, 50, 60];
const KBPS: [i64; 10] = [0, 1500, 2500, 4000, 6000, 9000, 13000, 20000, 35000, 51000];

fn pick(ui: &mut Ui, label: &str, all: &[i64], value: &mut i64, says: impl Fn(i64) -> String) {
    let mut all = all.to_vec();
    if !all.contains(value) {
        all.push(*value); // one that was chosen in the panel
    }
    let names: Vec<String> = all.iter().map(|v| says(*v)).collect();
    if let Some(i) = select(label).show(ui, &names, all.iter().position(|v| v == value)) {
        *value = all[i];
    }
}

/// The fields of a quality.
pub fn quality(ui: &mut Ui, q: &mut Quality) {
    let at = MODES.iter().position(|m| m.0 == q.mode).unwrap_or(0);
    if let Some(i) = choice(ui, "Cómo sale", &MODES.map(|m| m.1), Some(at)) {
        q.mode = MODES[i].0.into();
    }
    ui.label(small(MODES[at].2));
    if q.mode == "copy" {
        return;
    }
    pick(ui, "Tamaño", &HEIGHTS, &mut q.height, |v| match v {
        0 => "El que llega, hasta 1080p".into(),
        2160 => "2160p (UHD)".into(),
        v => format!("{v}p"),
    });
    pick(ui, "Cuadros por segundo", &RATES, &mut q.fps, |v| if v == 0 { "Los que llegan".into() } else { v.to_string() });
    pick(ui, "Datos por segundo", &KBPS, &mut q.kbps, |v| {
        if v == 0 {
            "Los que convienen al tamaño".into()
        } else {
            format!("{} Mbit/s", (v as f64 / 1000.0).to_string().replace('.', ","))
        }
    });
    toggle_row(ui, "Vertical (9:16)", Some("Para el teléfono: la imagen al centro, sobre un fondo difuminado."), &mut q.vertical);
}

#[derive(Default)]
pub struct Picture {
    now: Quality,
    was: Quality,
}

impl Picture {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, n: &Nodo, free: bool) {
        if self.was != n.quality {
            self.was = n.quality.clone();
            self.now = n.quality.clone();
        }
        ui.label(muted("Cómo envía el servidor a todos los destinos. Con el lápiz de un destino le das otra solo a él."));
        quality(ui, &mut self.now);
        if self.now == n.quality {
            return;
        }
        if n.state != "off" {
            note(ui, "Está encendida: al cambiar la imagen, las plataformas pueden reconectar unos segundos.");
        }
        flow(ui, |ui| {
            if Button::new("Guardar").name("Guardar la calidad").enabled(free && !cx.link.busy("nodoSet")).clicked(ui) {
                cx.act(json!({ "do": "nodoSet", "nodo": { "quality": self.now } }));
            }
            if Button::ghost("Deshacer").clicked(ui) {
                self.now = n.quality.clone();
            }
        });
    }
}

/// What the platforms get while there is no signal.
#[derive(Default)]
pub struct Waiting {
    text: String,
    was: String,
    /// The last file it had, to go back to it: which broadcast, and which file.
    kept: (String, String),
}

impl Waiting {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, n: &Nodo, free: bool) {
        if self.was != n.text {
            self.was = n.text.clone();
            self.text = n.text.clone();
        }
        let file = !matches!(n.clip.as_str(), "" | "card");
        if file || self.kept.0 != n.id {
            self.kept = (n.id.clone(), if file { n.clip.clone() } else { String::new() });
        }
        ui.label(muted("Si se corta tu internet o todavía no sales al aire, el servidor sigue enviando esto y nadie ve caer la transmisión."));
        let free = free && !cx.link.busy("nodoSet") && !cx.link.busy("nodoClip") && !cx.link.busy("pick");
        ui.add_enabled_ui(free, |ui| {
            let at = if file { 2 } else { usize::from(n.clip == "card") };
            match choice(ui, "Sin señal, mostrar", &["Nada", "Un cartel con texto", "Una imagen"], Some(at)) {
                Some(2) if self.kept.1.is_empty() => picture(cx),
                Some(i) => {
                    let clip = ["", "card", &self.kept.1][i];
                    cx.act(json!({ "do": "nodoSet", "nodo": { "clip": clip } }));
                }
                None => {}
            }
        });
        if file {
            row(
                ui,
                |ui| {
                    if Button::secondary("Cambiar").name("Cambiar la imagen sin señal").icon(Icon::Image).enabled(free).clicked(ui) {
                        picture(cx);
                    }
                },
                |ui| ui.label(body("Hay una imagen o un video puesto en el servidor.")),
            );
        }
        if n.clip == "card" {
            Field::new("Texto del cartel").hint("Volvemos en un momento").show(ui, &mut self.text);
            if self.text != n.text && Button::new("Guardar").name("Guardar el cartel").enabled(free).clicked(ui) {
                cx.act(json!({ "do": "nodoSet", "nodo": { "text": self.text.trim() } }));
            }
        }
        ui.label(small("Un video de espera se sube en el panel."));
    }
}

fn picture(cx: &mut Cx) {
    cx.link.then(json!({ "do": "pick", "kind": "image" }), |app, v| {
        if let Some(file) = v["paths"][0].as_str() {
            app.link.then(json!({ "do": "nodoClip", "files": [file] }), |_, _| {});
        }
    });
}

/// Which of the broadcasts of the person goes out from here.
#[derive(Default)]
pub struct Choose {
    name: String,
    /// The one whose name is written, and the name it had.
    was: (String, String),
    fresh: String,
    channel: usize,
    adding: bool,
}

impl Choose {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, n: &Nodo, free: bool) {
        let still = cx.s.air.is_none();
        let free = free && !["nodoUse", "nodoNew", "nodoSet"].iter().any(|d| cx.link.busy(d));
        if !still {
            ui.label(small("Para pasar a otra, termina primero la transmisión."));
        }
        if n.broadcasts.is_empty() {
            ui.label(muted("Todavía no tienes ninguna transmisión en este servidor."));
        }
        rows(ui, &n.broadcasts, |ui, b| {
            row(
                ui,
                |ui| {
                    if b.id == n.id {
                        ui.label(small("Es esta"));
                    } else if Button::secondary("Usar").name(&format!("Usar {}", b.name)).small().enabled(free && still).clicked(ui) {
                        cx.act(json!({ "do": "nodoUse", "id": b.id }));
                    }
                },
                |ui| {
                    ui.vertical(|ui| {
                        ui.spacing_mut().item_spacing.y = 1.0;
                        ui.label(body(&b.name).font(semibold(14.5)));
                        ui.label(small(if matches!(b.state.as_str(), "" | "off") { "Apagada" } else { "Encendida" }));
                    });
                },
            );
        });
        if !n.id.is_empty() {
            if self.was != (n.id.clone(), n.name.clone()) {
                self.was = (n.id.clone(), n.name.clone());
                self.name = n.name.clone();
            }
            Field::new("Nombre de esta transmisión").limit(80).show(ui, &mut self.name);
            let name = self.name.trim();
            if name != n.name && Button::new("Guardar").name("Guardar el nombre").enabled(free && !name.is_empty()).clicked(ui) {
                cx.act(json!({ "do": "nodoSet", "nodo": { "name": name } }));
            }
            separator(ui);
        }
        if !self.adding && !n.broadcasts.is_empty() {
            if Button::secondary("Nueva transmisión").icon(Icon::Plus).enabled(free && still).clicked(ui) {
                self.adding = true;
            }
            return;
        }
        if n.channels.is_empty() {
            note(ui, "El servidor no tiene ningún canal que espere una señal. Crea uno en el panel, en «Recibir».");
            return;
        }
        ui.label(body("Nueva transmisión").font(semibold(15.0)));
        Field::new("Nombre").limit(80).show(ui, &mut self.fresh);
        self.channel = self.channel.min(n.channels.len() - 1);
        let names: Vec<&str> = n.channels.iter().map(|c| c.name.as_str()).collect();
        if let Some(i) = select("Canal que recibe tu señal").show(ui, &names, Some(self.channel)) {
            self.channel = i;
        }
        flow(ui, |ui| {
            if Button::new("Crear").name("Crear transmisión").enabled(free && still && !self.fresh.trim().is_empty()).clicked(ui) {
                let v = json!({ "do": "nodoNew", "text": self.fresh.trim(), "id": n.channels[self.channel].id });
                cx.link.then(v, |app, _| {
                    let c = &mut app.output.destination.nodo.choose;
                    (c.adding, c.fresh) = (false, String::new());
                });
            }
            if self.adding && Button::ghost("Cancelar").clicked(ui) {
                self.adding = false;
            }
        });
    }
}
