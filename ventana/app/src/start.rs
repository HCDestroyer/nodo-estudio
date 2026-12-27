//! What is missing the first time, in order. It goes away once there is something to see and to hear.
use egui::{vec2, Align2, Color32, CornerRadius, Sense, Ui};
use reelstore_ui::{body, card, grid, heading, icons, look, row, semibold, small, Button, Icon, Kind};

use crate::cx::{Cx, View};
use crate::sound::Sound;

pub fn show(ui: &mut Ui, cx: &mut Cx, sound: &mut Sound) {
    let s = cx.s;
    let seen = s.takes.iter().any(|t| t.kind != "wait");
    let heard = !s.mics.is_empty() || s.takes.iter().any(|t| t.sound);
    if seen && heard || s.live() {
        return;
    }
    let steps = [
        (seen, "Agrega una cámara", "O tu pantalla, un video o un teléfono", "Agregar"),
        (heard, "Elige el sonido", "Un micrófono, una consola o esta computadora", "Elegir"),
        (!s.output.address.is_empty(), "Elige a dónde sale", "YouTube, Facebook u otro. Para solo grabar no hace falta", "Elegir"),
    ];
    let next = steps.iter().position(|x| !x.0);
    let l = look();
    card(ui, |ui| {
        ui.label(heading("Para empezar"));
        grid(ui, 3, 290.0, 32.0, |ui, i| {
            let (done, title, text, go) = steps[i];
            row(
                ui,
                |ui| {
                    ui.allocate_exact_size(vec2(0.0, 36.0), Sense::hover()); // as tall as those that have a button
                    if !done && Button::new(go).kind(if next == Some(i) { Kind::Primary } else { Kind::Secondary }).name(&format!("{go}: {}", title.to_lowercase())).clicked(ui) {
                        match i {
                            0 => *cx.view = View::Add,
                            1 => sound.open(cx),
                            _ => *cx.view = View::Output,
                        }
                    }
                },
                |ui| {
                    let (r, _) = ui.allocate_exact_size(vec2(32.0, 32.0), Sense::hover());
                    ui.painter().rect_filled(r, CornerRadius::same(16), if done { l.accent } else { l.surface_tertiary });
                    if done {
                        icons::paint(ui.painter(), r.shrink(8.0), Icon::Check, l.accent_foreground);
                    } else {
                        ui.painter().text(r.center(), Align2::CENTER_CENTER, (i + 1).to_string(), semibold(14.0), Color32::WHITE);
                    }
                    ui.vertical(|ui| {
                        ui.spacing_mut().item_spacing.y = 1.0;
                        ui.label(body(title).font(semibold(14.5)));
                        ui.label(small(text));
                    });
                },
            );
        });
    });
}
