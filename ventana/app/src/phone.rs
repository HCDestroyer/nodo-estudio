//! How to make a phone a camera: the code sets its program up by itself.
use std::collections::HashMap;

use egui::Ui;
use reelstore_ui::{body, icons, look, muted, small, spinner, Icon};
use serde_json::json;

use crate::link::Link;
use crate::model::State;
use crate::pieces::code;

/// The address of each phone, and the code that carries it: none while it is asked for.
#[derive(Default)]
pub struct Phones(HashMap<String, Option<(String, String)>>);

impl Phones {
    pub fn guide(&mut self, ui: &mut Ui, s: &State, link: &mut Link, id: &str) {
        let known = self.0.entry(id.to_owned()).or_insert_with(|| {
            let key = id.to_owned();
            link.then(json!({ "do": "phone", "id": id }), move |app, v| {
                let word = |k: &str| v.get(k).and_then(|x| x.as_str()).unwrap_or_default().to_owned();
                app.phones.0.insert(key, Some((word("url"), word("link"))));
            });
            None
        });
        let known = &*known;
        let steps = |ui: &mut Ui| {
            ui.spacing_mut().item_spacing.y = 10.0;
            for line in [
                "1. Conecta el teléfono a la misma red que esta computadora.",
                "2. Instala Moblin en el iPhone, si no lo tiene, y escanea el código con la cámara.",
                "3. Acepta abrirlo en Moblin y pulsa transmitir.",
            ] {
                ui.label(body(line));
            }
            ui.horizontal(|ui| {
                if s.has.get(id).copied().unwrap_or(false) {
                    let (r, _) = ui.allocate_exact_size(egui::vec2(18.0, 18.0), egui::Sense::hover());
                    icons::paint(ui.painter(), r, Icon::Check, look().accent);
                    ui.label(body("El teléfono ya se ve"));
                } else {
                    spinner(ui, 18.0);
                    ui.label(body("Esperando al teléfono"));
                }
            });
            ui.label(muted("La primera vez, Windows pregunta si permite la conexión: acéptala en redes privadas."));
            if let Some((url, _)) = known {
                ui.label(small("Con otro programa que envíe por SRT, como Larix en Android, usa esta dirección:"));
                ui.add(egui::Label::new(small(url.as_str()).monospace()).wrap().selectable(true));
            }
        };
        let picture = |ui: &mut Ui| match known {
            Some((_, link)) => code(ui, link, "Código para el teléfono"),
            None => spinner(ui, 24.0),
        };
        if ui.available_width() > 560.0 {
            ui.horizontal_top(|ui| {
                ui.spacing_mut().item_spacing.x = 24.0;
                ui.vertical(|ui| {
                    ui.set_width(280.0);
                    picture(ui);
                });
                ui.vertical(steps);
            });
        } else {
            picture(ui);
            steps(ui);
        }
    }
}
