//! The library: what goes over the picture, whichever scene is on air.
use egui::{vec2, Color32, Context, CornerRadius, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{ask, body, bold, fit, font, grid_fixed, heading, look, muted, row, semibold, small, toggle, Button, Icon, Kind};
use serde_json::{json, Value};

use crate::app::App;
use crate::canvas_editor::CanvasEditor;
use crate::cx::{Cx, AIR};
use crate::designs::{copy_of, design, fresh, kind_name, sample, styles, DESIGNS, KINDS};
use crate::graphic_editor::Editor;
use crate::model::Graphic;
use crate::pieces::{note, page};

#[derive(Default)]
pub struct Graphics {
    choosing: bool,
    pub editor: Option<Editor>,
    pub canvas: Option<CanvasEditor>,
    /// One of the person's designs, that is about to be forgotten.
    dropping: Option<(String, String)>,
}

/// Keeps a graphic, shows it if it was asked for, and goes back to the library.
pub fn save(cx: &mut Cx, mut g: Graphic, name: &str, show: bool) {
    g.name = name.chars().take(60).collect();
    let id = g.id.clone();
    let what = if id.is_empty() { "addGraphic" } else { "changeGraphic" };
    cx.link.then(json!({ "do": what, "graphic": g }), move |app, v| {
        let id = v.get("id").and_then(Value::as_str).map_or(id, str::to_owned);
        if show {
            app.link.act(json!({ "do": "showGraphic", "id": id, "on": true }));
        }
        done(app);
    });
}

/// Asks for a picture or an animation and leaves it among the graphics, ready to be shown with a touch. It does not go on air by
/// itself.
pub fn add_picture(link: &mut crate::link::Link) {
    crate::media::bring(link, "over", |app, items| keep_pictures(app, items, false));
}

/// The same with the file of a scene, that covers the whole picture as the scene did.
pub fn over_picture(link: &mut crate::link::Link, file: &str) {
    link.then(json!({ "do": "media", "files": [file] }), |app, v| keep_pictures(app, serde_json::from_value(v).unwrap_or_default(), true));
}

fn keep_pictures(app: &mut App, items: Vec<crate::model::Item>, whole: bool) {
    for x in items {
        let mut g = fresh("logo", None);
        if whole || x.video {
            (g.x, g.y, g.size) = (50.0, 50.0, 100);
        }
        let name = x.name.rsplit_once('.').map_or(x.name.as_str(), |n| n.0);
        g.name = name.chars().take(60).collect();
        if g.name.trim().is_empty() {
            g.name = kind_name("logo").into();
        }
        g.items = vec![x];
        app.link.then(json!({ "do": "addGraphic", "graphic": g }), |app, _| app.toasts.later("Está en «Gráficos en pantalla». Tócala para mostrarla.", reelstore_ui::Tone::Good));
    }
}

pub fn saving(cx: &Cx) -> bool {
    cx.link.busy("addGraphic") || cx.link.busy("changeGraphic") || cx.link.busy("removeGraphic")
}

pub fn done(app: &mut App) {
    app.graphics = Graphics::default();
    app.drafts.leave();
}

/// Asks before a graphic is lost. Says whether it still has to be answered.
pub fn removing(ctx: &Context, cx: &mut Cx, g: &Graphic, text: &str) -> bool {
    match ask(ctx, &format!("¿Quitar «{}»?", g.name), text, "Quitar", true) {
        None => true,
        Some(yes) => {
            if yes {
                cx.link.then(json!({ "do": "removeGraphic", "id": g.id }), |app, _| done(app));
            }
            false
        }
    }
}

impl Graphics {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let back = if let Some(e) = &mut self.canvas {
            e.show(ui, cx)
        } else if let Some(e) = &mut self.editor {
            e.show(ui, cx)
        } else if self.choosing {
            page(ui, 1152.0, |ui| self.choose(ui, cx))
        } else {
            page(ui, 1152.0, |ui| self.library(ui, cx));
            false
        };
        if back {
            *self = Graphics::default();
            cx.drafts.leave();
        }
    }

    fn edit(&mut self, g: Graphic) {
        if g.kind == "canvas" {
            self.canvas = Some(CanvasEditor::new(g));
        } else {
            self.editor = Some(Editor::new(g));
        }
    }

    fn library(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let s = cx.s;
        row(
            ui,
            |ui| {
                if Button::new("Agregar gráfico").icon(Icon::Plus).clicked(ui) {
                    self.choosing = true;
                }
            },
            |ui| {
                ui.vertical(|ui| {
                    ui.spacing_mut().item_spacing.y = 4.0;
                    ui.label(body("Gráficos").font(bold(20.0)));
                    ui.label(muted("Lo que va encima de la imagen, sea cual sea la escena. Sale también en la grabación."));
                });
            },
        );
        if s.no_web {
            note(ui, "Falta el componente que dibuja los gráficos: no saldrán en la imagen. Instala Nodo Estudio otra vez.");
        }
        if s.graphics.is_empty() {
            ui.label(body("Aún no hay ninguno. Agrega un tercio inferior, tu logo o tu publicidad."));
        }
        let mut chosen = None;
        grid_fixed(ui, s.graphics.len(), 240.0, 14.0, |ui, i| {
            let g = &s.graphics[i];
            let l = look();
            let wide = ui.available_width();
            let back = ui.painter().add(egui::Shape::Noop);
            ui.spacing_mut().item_spacing.y = 0.0;
            let (r, _) = ui.allocate_exact_size(vec2(wide, wide * 9.0 / 16.0), Sense::hover());
            cx.drafts.small(ui, r, &sample(g), CornerRadius { nw: 10, ne: 10, sw: 0, se: 0 });
            egui::Frame::new().inner_margin(egui::Margin { left: 12, right: 6, top: 8, bottom: 8 }).show(ui, |ui| {
                row(
                    ui,
                    |ui| {
                        if Button::icon_only(Icon::Pencil, &format!("Editar {}", g.name)).clicked(ui) {
                            chosen = Some(g.clone());
                        }
                        let mut on = g.on;
                        ui.add_enabled_ui(!s.no_web, |ui| {
                            if toggle(ui, &mut on, &format!("Mostrar {}", g.name)).changed() {
                                cx.act(json!({ "do": "showGraphic", "id": g.id, "on": on }));
                            }
                        });
                    },
                    |ui| {
                        ui.vertical(|ui| {
                            ui.spacing_mut().item_spacing.y = 1.0;
                            ui.label(body(&g.name).font(semibold(14.0)));
                            ui.label(small(kind_name(&g.kind)));
                        });
                    },
                );
            });
            let all = ui.min_rect();
            let edge = if g.on { Stroke::new(3.0, AIR) } else { Stroke::new(1.0, l.border) };
            ui.painter().set(back, egui::epaint::RectShape::filled(all, CornerRadius::same(10), l.surface));
            ui.painter().rect_stroke(all, CornerRadius::same(10), edge, StrokeKind::Outside);
        });
        if let Some(g) = chosen {
            self.edit(g);
        }
    }

    /// Which kind and which look: seen before they are chosen. Says whether to go back.
    fn choose(&mut self, ui: &mut Ui, cx: &mut Cx) -> bool {
        let s = cx.s;
        let mut back = false;
        row(ui, |ui| back = Button::secondary("Volver").clicked(ui), |ui| ui.label(body("Agregar un gráfico").font(bold(20.0))));
        let mut picked = None;
        let mut part = |ui: &mut Ui, cx: &mut Cx, name: &str, all: Vec<(Graphic, &str, &str)>| {
            ui.label(heading(name));
            grid_fixed(ui, all.len(), 208.0, 12.0, |ui, i| {
                let (g, name, about) = &all[i];
                if option(ui, cx, &closer(g), name, about) {
                    picked = Some(g.clone());
                }
            });
        };
        if !s.designs.is_empty() {
            ui.label(heading("Mis diseños"));
            let mut mine = None;
            grid_fixed(ui, s.designs.len(), 208.0, 12.0, |ui, i| {
                let d = &s.designs[i];
                if option(ui, cx, d, &d.name, "") {
                    mine = Some(copy_of(d));
                }
                let corner = ui.min_rect().right_top() + vec2(-46.0, 8.0);
                let mut over = ui.new_child(egui::UiBuilder::new().id_salt("drop").max_rect(egui::Rect::from_min_size(corner, vec2(38.0, 38.0))));
                if Button::icon_only(Icon::Trash2, &format!("Quitar {} de mis diseños", d.name)).kind(Kind::Secondary).clicked(&mut over) {
                    self.dropping = Some((d.id.clone(), d.name.clone()));
                }
            });
            if let Some(g) = mine {
                self.edit(g);
                return false;
            }
        }
        part(ui, cx, "Publicidad y diseños", DESIGNS.iter().map(|d| (design(d.0), d.1, d.2)).collect());
        part(ui, cx, "Tercios inferiores", styles("lower").iter().map(|x| (fresh("lower", Some(x.0)), x.1, "")).collect());
        part(ui, cx, "Lo demás", KINDS.iter().filter(|k| k.0 != "lower" && k.0 != "canvas").map(|k| (fresh(k.0, None), k.1, k.2)).collect());
        if let Some(g) = picked {
            self.edit(g);
        }
        back
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        if let Some((id, name)) = &self.dropping {
            if let Some(yes) = ask(ctx, &format!("¿Quitar «{name}» de tus diseños?"), "Lo que ya hiciste con él se queda.", "Quitar", true) {
                if yes {
                    cx.act(json!({ "do": "dropDesign", "id": id }));
                }
                self.dropping = None;
            }
        }
        if let Some(e) = &mut self.canvas {
            e.dialogs(ctx, cx);
        }
        if let Some(e) = &mut self.editor {
            e.dialogs(ctx, cx);
        }
    }
}

/// With its words close enough to be read.
fn closer(g: &Graphic) -> Graphic {
    let mut c = sample(g);
    c.size = match g.kind.as_str() {
        "lower" if g.style == "pildora" || g.style == "centro" => 160,
        "lower" => 230,
        "words" => 200,
        "score" => 130,
        "timer" | "clock" => 260,
        "ticker" => 170,
        _ => return c,
    };
    if matches!(g.kind.as_str(), "lower" | "score" | "timer") {
        (c.x, c.y) = (50.0, 50.0);
    }
    c
}

fn option(ui: &mut Ui, cx: &mut Cx, g: &Graphic, name: &str, about: &str) -> bool {
    let l = look();
    let wide = ui.available_width();
    let picture = wide * 9.0 / 16.0;
    let title = fit(ui, name, semibold(14.0), wide - 24.0, 2);
    let more = ui.painter().layout(about.to_owned(), font(13.0), Color32::PLACEHOLDER, wide - 24.0);
    let tall = picture + 22.0 + title.size().y + if about.is_empty() { 0.0 } else { more.size().y.max(35.0) + 3.0 };
    let (r, resp) = ui.allocate_exact_size(vec2(wide, tall), Sense::click());
    let enabled = ui.is_enabled();
    resp.widget_info(|| WidgetInfo::labeled(Role::Button, enabled, name));
    let round = CornerRadius::same(10);
    ui.painter().rect_filled(r, round, if resp.hovered() { l.surface_secondary } else { l.surface });
    let top = egui::Rect::from_min_size(r.min, vec2(wide, picture));
    cx.drafts.small(ui, top, g, CornerRadius { nw: 10, ne: 10, sw: 0, se: 0 });
    let at = egui::pos2(r.left() + 12.0, top.bottom() + 10.0);
    let below = at + vec2(0.0, title.size().y + 3.0);
    let p = ui.painter();
    p.galley(at, title, l.foreground);
    p.galley(below, more, l.muted);
    let on = resp.has_focus() || resp.hovered();
    p.rect_stroke(r, round, Stroke::new(if resp.has_focus() { 2.0 } else { 1.0 }, if on { l.accent } else { l.border }), StrokeKind::Inside);
    resp.clicked()
}
