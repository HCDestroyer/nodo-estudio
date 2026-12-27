//! Adds a camera, a capture card or an ATEM: its picture, its sound, or both.
use egui::Ui;
use reelstore_ui::{body, choice, row, rows, small, toggle_row, Button, Icon};
use serde_json::json;

use crate::cx::{Cx, View};
use crate::model::{Camera, Devices};
use crate::pieces::title;

pub const BRINGS: [&str; 3] = ["Imagen y sonido", "Solo imagen", "Solo sonido"];
const BOTH: usize = 0;
const PICTURE: usize = 1;
const SOUND: usize = 2;

#[derive(Default)]
pub struct AddCamera {
    brings: usize,
    /// Its sound is heard with any scene, and not only with its own.
    always: bool,
}

impl AddCamera {
    /// Says whether to look for them again.
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, found: Option<&Devices>) -> bool {
        let again = title(
            ui,
            "Conectadas a esta computadora",
            "Un mezclador ATEM o una capturadora por USB aparece aquí como una cámara. Si está abierta en otro programa, ciérralo primero.",
            Some((Icon::RefreshCw, "Buscar otra vez")),
        );
        let Some(f) = found else {
            crate::add::looking(ui);
            return again;
        };
        if f.cameras.is_empty() {
            ui.label(body("No hay ninguna. Conéctala y busca otra vez."));
            return again;
        }
        if let Some(i) = choice(ui, "Qué se agrega", &BRINGS, Some(self.brings)) {
            self.brings = i;
        }
        match self.brings {
            BOTH => {
                toggle_row(ui, "Que su sonido se oiga siempre", Some("Apagado, se oye solo mientras su escena está al aire."), &mut self.always);
            }
            SOUND => {
                ui.label(small("Se oye siempre, con cualquier escena, y no agrega ninguna imagen."));
            }
            _ => {}
        }
        rows(ui, &f.cameras, |ui, c| self.camera(ui, cx, c));
        again
    }

    fn camera(&self, ui: &mut Ui, cx: &mut Cx, c: &Camera) {
        let s = cx.s;
        let has = !c.sound.is_empty() && !c.mic.is_empty();
        let open = s.mics.iter().any(|m| m.device == c.mic);
        let there = s.takes.iter().any(|t| t.device == c.id);
        let note = match self.brings {
            PICTURE if there => "Ya está en tus escenas",
            PICTURE => "",
            SOUND if !has => "No se le encontró sonido. Búscalo en «Elegir sonido».",
            SOUND if open => "Su sonido ya se oye",
            SOUND => "",
            _ if there => "Ya está en tus escenas. Su sonido se enciende en los ajustes de la escena.",
            _ if !has => "No se le encontró sonido: entra solo la imagen. Puedes elegirlo después en los ajustes de la escena.",
            _ => "Con su sonido",
        };
        let free = !cx.link.busy("addTake") && !cx.link.busy("addMic") && (self.brings != SOUND || has && !open);
        row(
            ui,
            |ui| {
                if Button::secondary("Agregar").name(&format!("Agregar {}", c.name)).enabled(free).clicked(ui) {
                    self.add(cx, c, has, open);
                }
            },
            |ui| {
                ui.vertical(|ui| {
                    ui.spacing_mut().item_spacing.y = 1.0;
                    ui.label(body(&c.name));
                    if !note.is_empty() {
                        ui.label(small(note));
                    }
                });
            },
        );
    }

    fn add(&self, cx: &mut Cx, c: &Camera, has: bool, open: bool) {
        let mic = json!({ "do": "addMic", "mic": { "device": c.mic, "name": c.name } });
        if self.brings == SOUND {
            cx.link.then(mic, |app, _| app.view = View::Live);
            return;
        }
        let both = self.brings == BOTH && has;
        let alone = both && self.always;
        let mut take = json!({ "kind": "camera", "device": c.id, "name": c.name, "volume": 100, "sound": both && !alone });
        if both && !alone {
            take["audio"] = json!(c.sound);
        }
        cx.link.then(json!({ "do": "addTake", "take": take }), move |app, _| {
            if alone && !open {
                app.link.act(mic);
            }
            app.view = View::Live;
        });
    }
}
