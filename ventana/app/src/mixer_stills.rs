//! The pictures that the ATEM keeps: which one is its Still, and whether it goes over its cameras.
use egui::{Context, Ui};
use reelstore_ui::{ask, body, choice, flow, muted, row, rows, slider, small, toggle_row, Button, Icon, Kind};
use serde_json::json;

use crate::cx::{Cx, AMBER};
use crate::model::{Kept, MixerState};

const PLACES: [(&str, &str); 6] = [
    ("full", "Pantalla completa"),
    ("center", "Centro"),
    ("topleft", "Arriba a la izquierda"),
    ("topright", "Arriba a la derecha"),
    ("bottomleft", "Abajo a la izquierda"),
    ("bottomright", "Abajo a la derecha"),
];

/// A picture that was chosen in the computer and has not gone yet.
struct Picture {
    file: String,
    name: String,
    place: usize,
    size: f32,
}

#[derive(Default)]
pub struct MixerStills {
    new: Option<Picture>,
    leaving: Option<Kept>,
}

fn name(k: &Kept) -> String {
    if k.name.is_empty() {
        format!("Imagen {}", k.n + 1)
    } else {
        k.name.clone()
    }
}

impl MixerStills {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, m: &MixerState) {
        let st = &m.stills;
        if st.sending >= 0 {
            ui.label(body(format!("Enviando la imagen al ATEM: {} %", st.sending)));
        } else if st.failed {
            ui.label(body("La imagen no llegó al ATEM. Cierra el programa de Blackmagic si está abierto y envíala otra vez.").color(AMBER));
        }
        if self.new.is_some() {
            self.form(ui, cx);
            return;
        }
        let mut over = st.over;
        let help = "Con fondo transparente, la cámara se ve detrás. Sale también por el HDMI del ATEM.";
        ui.add_enabled_ui(st.chosen >= 0, |ui| {
            if toggle_row(ui, "Sobreponer a las cámaras", Some(help), &mut over).clicked() {
                cx.act(json!({ "do": "mixStill", "text": "over", "on": over }));
            }
        });
        if st.kept.is_empty() {
            ui.label(muted("El ATEM no tiene ninguna imagen."));
        }
        rows(ui, &st.kept, |ui, k| {
            let (name, chosen) = (name(k), k.n == st.chosen);
            row(
                ui,
                |ui| {
                    if Button::icon_only(Icon::Trash2, &format!("Quitar {name}")).enabled(!(chosen && (st.over || m.program == 3010))).clicked(ui) {
                        self.leaving = Some(k.clone());
                    }
                    let kind = if chosen { Kind::Lit } else { Kind::Secondary };
                    if Button::new(if chosen { "Elegida" } else { "Elegir" }).name(&format!("Elegir {name}")).kind(kind).selected(chosen).clicked(ui) && !chosen {
                        cx.act(json!({ "do": "mixStill", "text": "choose", "input": k.n }));
                    }
                },
                |ui| ui.add(egui::Label::new(body(&name)).truncate()),
            );
        });
        let full = st.kept.len() as i64 >= st.room;
        flow(ui, |ui| {
            let free = !full && st.sending < 0 && !cx.link.busy("pick");
            if Button::secondary("Agregar imagen").icon(Icon::ImagePlus).enabled(free).clicked(ui) {
                cx.link.then(json!({ "do": "pick", "kind": "image" }), |app, v| {
                    let Some(path) = v["paths"][0].as_str() else { return };
                    let name = path.rsplit(['/', '\\']).next().unwrap_or_default();
                    let name = name.rsplit_once('.').map_or(name, |n| n.0);
                    app.live.stills().new = Some(Picture { file: path.into(), name: name.into(), place: 0, size: 25.0 });
                });
            }
        });
        ui.label(small(if full {
            "El ATEM ya no tiene espacio. Quita una para agregar otra.".into()
        } else {
            format!("Usa {} de {} espacios. Solo guarda imágenes, no videos. Para verla a pantalla completa, toca «Still» en Cámaras.", st.kept.len(), st.room)
        }));
    }

    fn form(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let Some(p) = &mut self.new else { return };
        ui.label(body(&p.name));
        let names: Vec<&str> = PLACES.iter().map(|x| x.1).collect();
        if let Some(i) = choice(ui, "Dónde va", &names, Some(p.place)) {
            p.place = i;
        }
        if p.place > 0 {
            row(ui, |ui| ui.label(muted(format!("{} %", p.size))), |ui| ui.label(body("Ancho en la pantalla")));
            let id = ui.make_persistent_id("size");
            if let Some((v, _)) = slider(id, "Ancho en la pantalla", p.size, 5.0, 100.0).quiet().show(ui) {
                p.size = v;
            }
        } else {
            ui.label(small("Entra completa, sin deformarse. Lo que no cubre queda transparente."));
        }
        let (mut go, mut back) = (false, false);
        flow(ui, |ui| {
            go = Button::new("Enviar al ATEM").enabled(!cx.link.busy("mixStill")).clicked(ui);
            back = Button::secondary("Volver").clicked(ui);
        });
        if go {
            let deed = json!({ "do": "mixStill", "text": "load", "files": [p.file], "name": p.name, "kind": PLACES[p.place].0, "n": p.size as i64 });
            cx.link.then(deed, |app, _| app.live.stills().new = None);
        } else if back {
            self.new = None;
        }
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        let Some(k) = &self.leaving else { return };
        let said = ask(ctx, &format!("¿Quitar «{}» del ATEM?", name(k)), "Se borra de la memoria del ATEM. El archivo de tu computadora no se toca.", "Quitar", true);
        if said == Some(true) {
            cx.act(json!({ "do": "mixStill", "text": "drop", "input": k.n }));
        }
        if said.is_some() {
            self.leaving = None;
        }
    }
}
