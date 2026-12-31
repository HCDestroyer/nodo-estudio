//! Everything about a take: its name, what is written over it, its sound and its place.
use egui::Context;
use reelstore_ui::{ask, body, choice, flow, muted, row, semibold, small, tabs, toggle_row, Button, Dialog, Field, Icon, Kind};
use serde_json::json;

use crate::cues;
use crate::cx::Cx;
use crate::fitting;
use crate::frame_editor::{movable, FrameEditor};
use crate::mixer;
use crate::model::{Devices, State, Take};
use crate::page_view::PageView;
use crate::saver::SaverForm;
use crate::sound::WITH_SOUND;

const ZOOMS: [i64; 6] = [50, 75, 100, 125, 150, 200];

pub struct TakeEditor {
    id: String,
    t: Take,
    removing: bool,
    pub saver: Option<SaverForm>,
    /// The page of the scene, while it is used.
    pub page: Option<PageView>,
    tab: &'static str,
    camera: i64,
    /// The equipment of the computer, asked for when the sound of a camera is seen.
    found: Option<Devices>,
    asked: bool,
}

const MAIN: &str = "General";
const SCREEN: &str = "En pantalla";
const WHAT: &str = "Contenido";
const SOUND: &str = "Sonido";
const DESK: &str = "ATEM";
const GRAPHICS: &str = "Gráficos";

/// The parts that the settings of a scene have.
fn parts(s: &State, t: &Take) -> Vec<&'static str> {
    let mut all = vec![MAIN, SCREEN];
    if ["stream", "web", "video", "image", "saver", "phone"].contains(&t.kind.as_str()) {
        all.insert(1, WHAT);
    }
    if movable(t) {
        all.push(GRAPHICS);
    }
    if WITH_SOUND.contains(&t.kind.as_str()) {
        all.push(SOUND);
    }
    if t.kind == "camera" && mixer::free(s, &t.id) {
        all.push(DESK);
    }
    all
}

impl TakeEditor {
    pub fn new(t: &Take) -> Self {
        TakeEditor { id: t.id.clone(), t: t.clone(), removing: false, saver: t.saver.as_ref().map(SaverForm::new), page: None, tab: MAIN, camera: 0, found: None, asked: false }
    }

    /// Says whether it was closed.
    pub fn show(&mut self, ctx: &Context, cx: &mut Cx) -> bool {
        let s = cx.s;
        let Some(at) = s.takes.iter().position(|x| x.id == self.id) else { return true };
        let take = &s.takes[at];
        let users: Vec<&Take> = s.takes.iter().filter(|x| x.kind == "mix" && x.parts.contains(&take.id)).collect();
        if let Some(p) = &mut self.page {
            if p.show(ctx, cx, &take.name) {
                self.page = None;
            }
            return false;
        }
        if self.removing {
            let text = if users.is_empty() {
                "Puedes agregarla otra vez cuando quieras.".into()
            } else {
                format!("También se quitará {}, que la usa.", users.iter().map(|u| format!("«{}»", u.name)).collect::<Vec<_>>().join(" y "))
            };
            return match ask(ctx, &format!("¿Quitar «{}»?", take.name), &text, "Quitar", true) {
                Some(true) => {
                    cx.act(json!({ "do": "removeTake", "id": take.id }));
                    true
                }
                Some(false) => {
                    self.removing = false;
                    false
                }
                None => false,
            };
        }
        let air = s.program == take.id || users.iter().any(|u| u.id == s.program);
        let (mut back, mut save, mut arrange, mut over) = (false, false, false, false);
        let t = &mut self.t;
        let ready =
            !t.name.trim().is_empty() && !t.mixer.as_ref().is_some_and(|m| m.by == "net" && m.address.trim().is_empty()) && self.saver.as_ref().is_none_or(SaverForm::ready);
        let saver = &mut self.saver;
        let page = &mut self.page;
        let found = &self.found;
        let asked = &mut self.asked;
        let closed = Dialog::new(&take.name).show(
            ctx,
            |ui| {
                save = Button::new("Guardar").enabled(ready).clicked(ui);
                back = Button::secondary("Volver").clicked(ui);
                if take.kind != "wait" {
                    ui.with_layout(egui::Layout::left_to_right(egui::Align::Center), |ui| {
                        if Button::ghost("Quitar").icon(Icon::Trash2).enabled(!air).clicked(ui) {
                            self.removing = true;
                        }
                    });
                }
            },
            |ui| match tabs(ui, &parts(s, take), &mut self.tab) {
                SCREEN => {
                    Field::new("Nombre en pantalla")
                        .hint("Lucía Marroquín")
                        .help("Sale con «Nombre de la escena» cuando está al aire. El estilo se elige en Gráficos.")
                        .show(ui, &mut t.title);
                    Field::new("Segunda línea").hint("Conductora").show(ui, &mut t.subtitle);
                    if movable(take) {
                        if fitting::shaped(&take.kind) {
                            fitting::of_take(ui, cx, take);
                        } else {
                            ui.label(body("Su imagen").font(semibold(14.0)));
                        }
                        arrange = fitting::arrange_button(ui, ready);
                        ui.label(small("Cambia su tamaño y su lugar, o corta lo que sobra."));
                    }
                }
                WHAT => match take.kind.as_str() {
                    "stream" => {
                        Field::new("Dirección de la señal").help("Al cambiarla, la escena pasa a la señal nueva, también si está al aire.").show(ui, &mut t.url);
                    }
                    "web" => {
                        if Button::secondary("Usar la página").icon(Icon::MousePointerClick).clicked(ui) {
                            *page = Some(PageView::new(&take.id));
                        }
                        ui.label(small("Para tocarla, escribir en ella, iniciar sesión o bajar por su contenido."));
                        Field::new("Dirección").help("Al cambiarla se abre la página nueva, también si está al aire.").show(ui, &mut t.url);
                        ui.label(body("Tamaño del contenido").font(semibold(14.0)));
                        flow(ui, |ui| {
                            for z in ZOOMS {
                                let on = (if t.zoom == 0 { 100 } else { t.zoom }) == z;
                                if Button::new(&format!("{z} %")).kind(if on { Kind::Primary } else { Kind::Secondary }).small().selected(on).clicked(ui) {
                                    t.zoom = if z == 100 { 0 } else { z };
                                }
                            }
                        });
                    }
                    "video" => {
                        let help = if t.again {
                            "Al terminar empieza de nuevo."
                        } else {
                            "Empieza desde el principio cada vez que pasa al aire, y al terminar se queda en la última imagen."
                        };
                        toggle_row(ui, "Repetir sin parar", Some(help), &mut t.again);
                        over = over_button(ui, s);
                    }
                    "saver" => {
                        if let Some(f) = saver {
                            f.show(ui, cx, |app| app.live.editor.as_mut()?.saver.as_mut());
                        }
                    }
                    "image" => over = over_button(ui, s),
                    "phone" => cx.phones.guide(ui, s, cx.link, &take.id),
                    _ => {}
                },
                SOUND => {
                    toggle_row(ui, "Usar su sonido", Some("Se oye solo mientras la escena está al aire."), &mut t.sound);
                    if take.kind == "camera" && t.sound {
                        if !std::mem::replace(asked, true) {
                            cx.link.then(json!({ "get": "devices" }), |app, v| {
                                if let Some(e) = app.live.editor.as_mut() {
                                    e.found = Some(serde_json::from_value(v).unwrap_or_default());
                                }
                            });
                        }
                        camera_sound(ui, found.as_ref(), t);
                    }
                    ui.label(small("Su volumen se cambia en «Sonido», en la pantalla En vivo."));
                }
                DESK => mixer::fields(ui, s, &take.id, &mut t.mixer, &mut self.camera),
                GRAPHICS => {
                    ui.label(muted("Los que salen con esta escena, sin tocar nada."));
                    cues::fields(ui, s, &mut t.live, &mut t.next);
                }
                _ => {
                    Field::new("Nombre de la escena").show(ui, &mut t.name);
                    group_field(ui, s, &mut t.group);
                    let mut by = 0;
                    row(
                        ui,
                        |ui| {
                            if Button::icon_only(Icon::ArrowRight, "Mover después").kind(Kind::Secondary).enabled(at + 1 < s.takes.len()).clicked(ui) {
                                by = 1;
                            }
                            if Button::icon_only(Icon::ArrowLeft, "Mover antes").kind(Kind::Secondary).enabled(at > 0).clicked(ui) {
                                by = -1;
                            }
                        },
                        |ui| ui.label(body(format!("Lugar: {} de {}", at + 1, s.takes.len())).font(semibold(14.0))),
                    );
                    if by != 0 {
                        let mut ids: Vec<&str> = s.takes.iter().map(|x| x.id.as_str()).collect();
                        ids.swap(at, (at as i32 + by) as usize);
                        cx.link.act(json!({ "do": "order", "ids": ids }));
                    }
                    if air {
                        ui.label(muted("Está al aire: para quitarla, pasa antes a otra escena."));
                    }
                }
            },
        );
        if save || arrange {
            let mut t = Take { volume: take.volume, muted: take.muted, listen: take.listen, ..self.t.clone() };
            if let Some(m) = &mut t.mixer {
                m.names.retain(|_, n| !n.title.is_empty() || !n.subtitle.is_empty() || !n.live.is_empty() || !n.next.is_empty());
            }
            if let Some(f) = &self.saver {
                t.saver = Some(f.done());
            }
            if arrange {
                cx.arrange(FrameEditor::new(take));
            }
            cx.link.then(json!({ "do": "changeTake", "take": t }), |app, _| app.live.editor = None);
        }
        if over {
            crate::graphics::over_picture(cx.link, &take.file);
        }
        closed || back || over
    }
}

/// What has no background goes over the rest: as a scene, what is empty is black.
fn over_button(ui: &mut egui::Ui, s: &State) -> bool {
    ui.label(body("¿No tiene fondo?").font(semibold(14.0)));
    ui.label(small("Como escena, lo vacío se ve negro. Ponla encima y se verá tu imagen detrás. La escena se queda como está."));
    Button::secondary("Poner encima de la imagen").icon(Icon::ImagePlus).enabled(!s.no_web && s.making.is_none()).clicked(ui)
}

/// Where the sound of a camera comes from: the one of its cable, if it is known, or another.
fn camera_sound(ui: &mut egui::Ui, found: Option<&Devices>, t: &mut Take) {
    let Some(f) = found else {
        crate::add::looking(ui);
        return;
    };
    if t.audio.is_empty() {
        t.audio = f.cameras.iter().find(|c| c.id == t.device).map(|c| c.sound.clone()).unwrap_or_default();
    }
    if f.sounds.is_empty() {
        ui.label(muted("Esta computadora no tiene ninguno. Conecta el equipo y vuelve a entrar."));
        return;
    }
    let names: Vec<&str> = f.sounds.iter().map(|d| d.name.as_str()).collect();
    if let Some(i) = choice(ui, "De dónde viene", &names, f.sounds.iter().position(|d| d.id == t.audio)) {
        t.audio = f.sounds[i].id.clone();
    }
    ui.label(small(if t.audio.is_empty() { "No se encontró el suyo: elígelo." } else { "Al cambiarlo, la cámara se abre otra vez: su imagen se corta un momento." }));
}

/// In which group a take is kept: one of those there are, or a new one.
pub fn group_field(ui: &mut egui::Ui, s: &State, value: &mut String) {
    Field::new("Grupo").hint("Cámaras").show(ui, value);
    if s.groups.is_empty() {
        ui.label(small("Para encontrarla rápido cuando hay muchas. Puede ir vacío."));
        return;
    }
    flow(ui, |ui| {
        for g in s.groups.iter().map(|g| &g.name) {
            let on = g == value;
            if Button::new(g).kind(if on { Kind::Lit } else { Kind::Secondary }).small().selected(on).clicked(ui) {
                *value = if on { String::new() } else { g.clone() };
            }
        }
    });
}
