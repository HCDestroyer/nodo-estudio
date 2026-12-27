//! The sound of each input of the ATEM: closed, open or only with its camera, and its volume.
use egui::Ui;
use reelstore_ui::{body, choice, muted, row, rows, semibold, slider};
use serde_json::json;

use crate::cx::{Cx, AMBER};
use crate::model::{MixerSound, MixerState};
use crate::words::num;

const HOWS: [(&str, &str); 3] = [("off", "Apagado"), ("on", "Encendido"), ("follow", "Sigue a su cámara")];
const LOWEST: f64 = -60.0;
const HIGHEST: f64 = 10.0;

#[derive(Default)]
pub struct MixerSounds {
    sent: f64,
}

/// Whether it sends its picture without any sound.
pub fn mute(m: &MixerState) -> bool {
    m.on && !m.sounds.is_empty() && m.sounds.iter().all(|x| x.how == "off" || x.volume <= LOWEST)
}

pub fn warning(ui: &mut Ui) {
    ui.label(body("Todas sus entradas de sonido están apagadas: el ATEM no manda ningún sonido.").color(AMBER));
}

fn name(x: &MixerSound) -> String {
    if x.mic {
        format!("Micrófono {}", x.name)
    } else {
        x.name.clone()
    }
}

fn volume(db: f64) -> String {
    if db <= LOWEST {
        "Sin volumen".into()
    } else {
        format!("{} dB", num(db, 1))
    }
}

impl MixerSounds {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, m: &MixerState) {
        if mute(m) {
            warning(ui);
        }
        rows(ui, &m.sounds, |ui, x| {
            let name = name(x);
            ui.spacing_mut().item_spacing.y = 8.0;
            row(ui, |ui| ui.label(muted(volume(x.volume))), |ui| ui.label(body(&name).font(semibold(14.5))));
            let ways = if x.follows { &HOWS[..] } else { &HOWS[..2] };
            let texts: Vec<&str> = ways.iter().map(|w| w.1).collect();
            if let Some(i) = choice(ui, "", &texts, ways.iter().position(|w| w.0 == x.how)) {
                if ways[i].0 != x.how {
                    cx.act(json!({ "do": "mixSound", "input": x.input, "how": ways[i].0 }));
                }
            }
            let id = ui.make_persistent_id("volume");
            let moved = slider(id, &format!("Volumen: {name}"), x.volume.clamp(LOWEST, HIGHEST) as f32, LOWEST as f32, HIGHEST as f32).quiet().show(ui);
            if let Some((v, done)) = moved {
                let now = ui.input(|i| i.time);
                if done || now - self.sent > 0.08 {
                    self.sent = now;
                    cx.act(json!({ "do": "mixSound", "input": x.input, "db": v }));
                }
            }
        });
        ui.label(muted("Es la mezcla del propio ATEM: también cambia en sus otros programas y en lo que transmite o graba él mismo."));
    }
}
