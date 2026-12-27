//! The studios that are kept: each one with its scenes, its sound, its graphics and what it does by itself.
use egui::Context;
use reelstore_ui::{ask, body, choice, flow, muted, row, rows, semibold, small, tabs, Button, Dialog, Field, Icon};
use serde_json::{json, Value};

use crate::clock::day;
use crate::cx::Cx;
use crate::modes::{setup, MODES};

#[derive(Default)]
pub struct Panels {
    mine: Option<String>,
    name: String,
    mode: usize,
    removing: Option<(String, String)>,
    tab: &'static str,
}

fn run(cx: &mut Cx, v: Value) {
    cx.link.then(v, |app, _| {
        app.panels = Panels::default();
        app.header.panels = false;
    });
}

impl Panels {
    /// Says whether it goes on open.
    pub fn show(&mut self, ctx: &Context, cx: &mut Cx) -> bool {
        let s = cx.s;
        if let Some((id, name)) = &self.removing {
            let text = "Se borran sus escenas, sus gráficos y su programación. No se puede deshacer. Tus videos y fotos originales no se tocan.";
            if let Some(yes) = ask(ctx, &format!("¿Borrar «{name}»?"), text, "Borrar", true) {
                if yes {
                    cx.act(json!({ "do": "removePanel", "id": id }));
                }
                self.removing = None;
            }
            return true;
        }
        let busy = cx.link.busy("openPanel") || cx.link.busy("newPanel");
        let live = s.live();
        let mut back = false;
        let closed = Dialog::new("Paneles").width(620.0).show(
            ctx,
            |ui| back = Button::secondary("Volver").clicked(ui),
            |ui| {
                ui.spacing_mut().item_spacing.y = 12.0;
                ui.set_min_height(300.0);
                if tabs(ui, &["Guardados", "Crear otro"], &mut self.tab) == "Guardados" {
                    let mine = self.mine.get_or_insert_with(|| s.name.clone());
                    let r = Field::new("Nombre de este panel").help("Se guarda solo, con todo lo que cambias.").show(ui, mine);
                    if r.lost_focus() && !mine.trim().is_empty() && mine.trim() != s.name {
                        cx.act(json!({ "do": "over", "name": mine.trim() }));
                    } else if !r.has_focus() && !cx.link.busy("over") {
                        self.mine = None;
                    }
                    if s.panels.len() > 1 {
                        ui.label(body("Abrir otro").font(semibold(15.0)));
                        if live {
                            ui.label(muted("Para abrir otro, termina antes la transmisión y la grabación."));
                        }
                        rows(ui, s.panels.iter().filter(|p| !p.open), |ui, p| {
                            row(
                                ui,
                                |ui| {
                                    if Button::secondary("Abrir").name(&format!("Abrir {}", p.name)).enabled(!busy && !live).clicked(ui) {
                                        run(cx, json!({ "do": "openPanel", "id": p.id }));
                                    }
                                    if Button::icon_only(Icon::Trash2, &format!("Borrar {}", p.name)).enabled(!busy).clicked(ui) {
                                        self.removing = Some((p.id.clone(), p.name.clone()));
                                    }
                                },
                                |ui| {
                                    ui.vertical(|ui| {
                                        ui.spacing_mut().item_spacing.y = 1.0;
                                        ui.label(body(&p.name));
                                        let many = if p.takes == 1 { "1 escena".into() } else { format!("{} escenas", p.takes) };
                                        ui.label(small(format!("{many}. {}", day(p.used))));
                                    });
                                },
                            );
                        });
                    }
                    return;
                }
                let chosen = self.mode.checked_sub(1).map(|i| &MODES[i]);
                Field::new("Nombre").hint(chosen.map_or("Noticiero de la noche", |m| m.name)).show(ui, &mut self.name);
                let names: Vec<&str> = std::iter::once("Vacío").chain(MODES.iter().map(|m| m.name)).collect();
                if let Some(i) = choice(ui, "Para qué", &names, Some(self.mode)) {
                    self.mode = i;
                }
                if let Some(m) = chosen {
                    ui.label(body(format!("{}.", m.about)));
                    ui.label(muted(m.then));
                }
                let name = self.name.trim();
                flow(ui, |ui| {
                    if Button::secondary("Crear").icon(Icon::FilePlus2).enabled(!busy && !live && (chosen.is_some() || !name.is_empty())).clicked(ui) {
                        let text = if name.is_empty() { chosen.map_or("", |m| m.name) } else { name };
                        let mut v = json!({ "do": "newPanel", "text": text });
                        if let Some(m) = chosen {
                            v["setup"] = setup(m.id);
                        }
                        run(cx, v);
                    }
                    if Button::secondary("Copiar este").icon(Icon::Copy).enabled(!busy && !name.is_empty()).clicked(ui) {
                        run(cx, json!({ "do": "newPanel", "text": name, "on": true }));
                    }
                });
                ui.label(muted("El que tienes abierto queda guardado. A dónde sale la transmisión es igual en todos."));
            },
        );
        !(closed || back)
    }
}
