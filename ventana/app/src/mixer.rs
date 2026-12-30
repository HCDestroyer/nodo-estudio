//! The cameras of an ATEM and its two buttons, and the settings of the camera that it sends.
use egui::{pos2, vec2, Color32, CornerRadius, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{card, choice, fit, font, grid, grid_fixed, heading, look, muted, row, semibold, small, tabs, Button, Field};
use serde_json::json;

use crate::cues;
use crate::cx::{Cx, Twice, AIR, AIR_TEXT, TILE_BACK};
use crate::mixer_sound::{mute, warning, MixerSounds};
use crate::mixer_stills::MixerStills;
use crate::model::{Mixer, MixerInput, MixerState, State};

#[derive(Default)]
pub struct MixerPanel {
    all: bool,
    twice: Twice,
    tab: &'static str,
    sounds: MixerSounds,
    pub stills: MixerStills,
}

const CAMERAS: &str = "Cámaras";
const SOUNDS: &str = "Sonido";
const STILLS: &str = "Imágenes";

fn why(m: &MixerState) -> &'static str {
    let net = m.by == "net";
    match m.why.as_str() {
        "" => "Conectando",
        "none" if net => "No responde. Revisa que esté encendido y que la dirección sea la suya.",
        "none" => "No se encuentra. Revisa que esté encendido y con su cable USB en esta computadora.",
        "driver" => "Falta el programa ATEM Software Control de Blackmagic. Instálalo, o conecta el ATEM por red.",
        "other" if net => "Respondió, pero no se entiende. Actualiza el ATEM con el programa de Blackmagic.",
        "other" => "El ATEM y el programa de Blackmagic son de versiones distintas. Actualiza los dos.",
        _ => "Se perdió el control. Volviendo a conectar. La imagen no depende de esto.",
    }
}

/// Its own names, and in Spanish those that have a button on every ATEM.
pub fn name(i: &MixerInput, all: &[MixerInput]) -> String {
    match i.kind.as_str() {
        "black" => "Negro".into(),
        "still" => {
            let stills: Vec<i64> = all.iter().filter(|x| x.kind == "still").map(|x| x.id).collect();
            if stills.len() > 1 {
                format!("Still {}", stills.iter().position(|x| *x == i.id).unwrap_or(0) + 1)
            } else {
                "Still".into()
            }
        }
        _ => i.name.clone(),
    }
}

fn order(cx: &mut Cx, text: &str, input: i64) {
    cx.act(json!({ "do": "mix", "text": text, "input": input }));
}

impl MixerPanel {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let Some(m) = &cx.s.mixer else { return };
        let kind = |k: &'static str| m.inputs.iter().filter(move |i| i.kind == k);
        let mut seen: Vec<&MixerInput> = m.inputs.iter().filter(|i| i.camera).chain(kind("still")).chain(kind("black")).collect();
        let others: Vec<&MixerInput> = m.inputs.iter().filter(|i| !seen.iter().any(|x| x.id == i.id)).collect();
        let mut tabs_of = vec![CAMERAS];
        if !m.sounds.is_empty() {
            tabs_of.push(SOUNDS);
        }
        if m.stills.room > 0 {
            tabs_of.push(STILLS);
        }
        let away = m.on && self.tab != CAMERAS && tabs_of.contains(&self.tab);
        card(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 12.0;
            row(
                ui,
                |ui| {
                    if m.on && !away && !others.is_empty() && Button::ghost(if self.all { "Menos entradas" } else { "Más entradas" }).selected(self.all).clicked(ui) {
                        self.all = !self.all;
                    }
                },
                |ui| {
                    ui.label(heading(if m.on && !m.model.is_empty() { &m.model } else { "ATEM" }));
                    ui.label(muted(match () {
                        _ if !m.on => why(m),
                        _ if away => "",
                        _ => "Un clic prepara, doble clic pasa al aire",
                    }));
                },
            );
            if !m.on {
                return;
            }
            if tabs_of.len() > 1 {
                match tabs(ui, &tabs_of, &mut self.tab) {
                    SOUNDS => return self.sounds.show(ui, cx, m),
                    STILLS => return self.stills.show(ui, cx, m),
                    _ => {}
                }
            }
            if mute(m) && cx.s.take(&m.take).is_some_and(|t| t.sound) {
                warning(ui);
            }
            if self.all {
                seen.extend(&others);
            } else {
                seen.extend(others.iter().find(|i| i.id == m.program || i.id == m.preview));
            }
            grid_fixed(ui, seen.len(), 128.0, 12.0, |ui, i| self.camera(ui, cx, m, seen[i]));
            grid(ui, 2, 130.0, 12.0, |ui, i| {
                if i == 0 {
                    if Button::secondary("Cortar cámara").text_size(16.0).height(58.0).full().enabled(m.preview != m.program).clicked(ui) {
                        order(cx, "cut", 0);
                    }
                } else if Button::secondary(if m.moving { "Pasando" } else { "Fundir cámara" })
                    .text_size(16.0)
                    .height(58.0)
                    .full()
                    .enabled(!m.moving && m.preview != m.program)
                    .clicked(ui)
                {
                    order(cx, "auto", 0);
                }
            });
        });
    }

    fn camera(&mut self, ui: &mut Ui, cx: &mut Cx, m: &MixerState, i: &MixerInput) {
        let s = cx.s;
        let who = s.take(&m.take).and_then(|t| t.mixer.as_ref()).and_then(|x| x.names.get(&i.id.to_string())).map_or("", |n| &n.title);
        let chosen = i.id == m.program;
        let air = chosen && s.take(&s.program).is_some_and(|p| p.id == m.take || p.parts.contains(&m.take));
        let ready = i.id == m.preview && !chosen;
        let l = look();
        let light = Color32::from_rgb(0xf4, 0xf5, 0xf7);
        let (how, ink, ring) = if air {
            (if s.air.is_some() { "Al aire" } else { "Programa" }, AIR_TEXT, Stroke::new(3.0, AIR))
        } else if chosen {
            ("Elegida", light, Stroke::new(3.0, light))
        } else if ready {
            ("Siguiente", l.accent, Stroke::new(3.0, l.accent))
        } else {
            ("", l.muted, Stroke::new(1.0, l.border))
        };
        let title = if who.is_empty() { name(i, &m.inputs) } else { who.to_owned() };
        let wide = ui.available_width();
        let (r, resp) = ui.allocate_exact_size(vec2(wide, 64.0), Sense::click());
        let enabled = ui.is_enabled();
        resp.widget_info(|| WidgetInfo::selected(Role::Button, enabled, chosen, format!("{title} {how}")));
        if resp.clicked() {
            if self.twice.press(&i.id.to_string(), ui.input(|x| x.time)) {
                order(cx, "take", i.id);
            } else if !chosen {
                order(cx, "preview", i.id);
            }
        }
        let g = fit(ui, &title, semibold(15.0), wide - 24.0, 2);
        let p = ui.painter();
        p.rect_filled(r, CornerRadius::same(10), if resp.hovered() { l.surface_secondary } else { TILE_BACK });
        p.rect_stroke(r, CornerRadius::same(10), ring, StrokeKind::Outside);
        if resp.has_focus() {
            p.rect_stroke(r.expand(4.0), CornerRadius::same(13), Stroke::new(2.0, l.foreground), StrokeKind::Outside);
        }
        let second = !who.is_empty() || !how.is_empty();
        let tall = g.size().y + if second { 18.0 } else { 0.0 };
        let top = r.center().y - tall / 2.0;
        let y = top + g.size().y + 2.0;
        p.galley(pos2(r.left() + 12.0, top), g, l.foreground);
        let mut x = r.left() + 12.0;
        if !who.is_empty() {
            x = p.text(pos2(x, y), egui::Align2::LEFT_TOP, &i.name, font(12.0), l.muted).right() + 8.0;
        }
        if !how.is_empty() {
            p.text(pos2(x, y), egui::Align2::LEFT_TOP, how, semibold(12.0), ink);
        }
    }
}

/// In the settings of a camera: whether an ATEM sends it, how to reach it, and who is in each of its cameras.
/// Only one scene is of an ATEM.
pub fn free(s: &State, take: &str) -> bool {
    !s.takes.iter().any(|t| t.mixer.is_some() && t.id != take)
}

/// camera is the one whose settings are open.
pub fn fields(ui: &mut Ui, s: &State, take: &str, mixer: &mut Option<Mixer>, camera: &mut i64) {
    let at = match mixer.as_ref().map(|m| m.by.as_str()) {
        None => 0,
        Some("usb") => 1,
        _ => 2,
    };
    if let Some(i) = choice(ui, "Controlar un ATEM con esta cámara", &["No", "Por USB", "Por red"], Some(at)) {
        match i {
            0 => *mixer = None,
            i => mixer.get_or_insert_with(Mixer::default).by = if i == 1 { "usb" } else { "net" }.into(),
        }
    }
    let Some(m) = mixer else { return };
    if m.by == "usb" {
        ui.label(small("Usa el mismo cable de la imagen. Necesita el programa ATEM Software Control de Blackmagic en esta computadora."));
    } else {
        Field::new("Dirección del ATEM").hint("192.168.1.240").help("La muestra el programa ATEM Setup. No hace falta instalar nada más.").show(ui, &mut m.address);
    }
    let mut all: Vec<(i64, String)> = s.mixer.iter().filter(|x| x.take == take && x.on).flat_map(|x| &x.inputs).filter(|i| i.camera).map(|i| (i.id, i.name.clone())).collect();
    if all.is_empty() {
        // It is not connected now: those that were set before.
        all = m.names.keys().filter_map(|k| k.parse().ok()).map(|n: i64| (n, format!("Cámara {n}"))).collect();
        all.sort();
    }
    if all.is_empty() {
        ui.label(small("Guarda y, cuando conecte, aquí podrás decir quién está en cada cámara y qué gráficos salen con ella."));
        return;
    }
    let at = all.iter().position(|i| i.0 == *camera).unwrap_or(0);
    let names: Vec<&str> = all.iter().map(|i| i.1.as_str()).collect();
    *camera = all[choice(ui, "Qué pasa con cada cámara", &names, Some(at)).unwrap_or(at)].0;
    let n = m.names.entry(camera.to_string()).or_default();
    ui.push_id(*camera, |ui| {
        grid(ui, 2, 170.0, 12.0, |ui, k| {
            if k == 0 {
                Field::new("Quién está").hint("Nombre").show(ui, &mut n.title);
            } else {
                Field::new("Segunda línea").hint("Cargo").show(ui, &mut n.subtitle);
            }
        });
        ui.label(small("Es el nombre en pantalla mientras esta cámara está al aire. Vacío, sale el de la escena."));
        ui.add_space(6.0);
        cues::fields(ui, s, &mut n.live, &mut n.next);
    });
}
