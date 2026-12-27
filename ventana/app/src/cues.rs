//! The graphics that come by themselves with a scene, or with a camera of the ATEM (as in estudio/cues.go).
use egui::Ui;
use reelstore_ui::{body, flow, semibold, small, Button, Icon, Kind};

use crate::model::State;

fn pick(ui: &mut Ui, s: &State, name: &str, ids: &mut Vec<String>) {
    ui.label(body(name).font(semibold(14.0)));
    ui.push_id(name, |ui| {
        flow(ui, |ui| {
            for g in &s.graphics {
                let on = ids.contains(&g.id);
                let full = format!("{name}: {}", g.name);
                let b = Button::new(&g.name).name(&full).kind(if on { Kind::Lit } else { Kind::Secondary }).small().selected(on);
                if (if on { b.icon(Icon::Check) } else { b }).clicked(ui) {
                    if on {
                        ids.retain(|x| *x != g.id);
                    } else {
                        ids.push(g.id.clone());
                    }
                }
            }
        })
    });
}

/// Which ones come while it is on air, and which ones while it is the next one.
pub fn fields(ui: &mut Ui, s: &State, live: &mut Vec<String>, next: &mut Vec<String>) {
    if s.graphics.is_empty() {
        ui.label(small("Crea primero un gráfico en «Gráficos». Después podrás hacer que salga solo aquí."));
        return;
    }
    pick(ui, s, "Mientras está al aire", live);
    pick(ui, s, "Mientras es la siguiente", next);
    ui.label(small("Entran y salen solos. Si quitas uno a mano, no vuelve hasta la próxima vez."));
}
