//! Where it goes, how it looks and what is kept. One part at a time.
use egui::{Context, Ui};
use reelstore_ui::{body, card, choice, flow, heading, icons, look, muted, row, rows, semibold, slider, small, tabs, toggle_row, Button, Dialog, Field, Icon};
use serde_json::{json, Value};

use crate::cx::Cx;
use crate::destination::Destination;
use crate::model::{Network, Output, State};
use crate::pieces::{code, note, page};
use crate::words::{mbit, num};

/// What the program carries: the same list as NOTICE.md.
const CREDITS: [(&str, &str, &str); 7] = [
    ("OBS Studio 32.2.2", "Motor de video y sus complementos, sin cambios", "GPL‑2.0 o posterior"),
    ("FFmpeg y x264", "Leer, codificar y grabar", "GPL‑3.0 y GPL‑2.0, o posteriores"),
    ("libsrt, librist, curl y zlib", "Señales por red", "MPL‑2.0, BSD, curl y zlib"),
    ("Chromium (CEF) y obs-browser", "Páginas web y gráficos", "BSD y GPL‑2.0 o posterior"),
    ("Qt 6", "Lo necesita obs-browser", "LGPL‑3.0"),
    ("gosrt, egui, AccessKit y qrcodegen", "Envío por SRT, la ventana y los códigos", "MIT y Apache‑2.0"),
    ("React, HeroUI, Lucide y qrcode", "Los gráficos, el mando del teléfono y los iconos", "MIT, Apache‑2.0 e ISC"),
];

const SIZES: [(i64, i64, &str); 4] = [(1080, 30, "1080p a 30"), (1080, 60, "1080p a 60"), (720, 30, "720p a 30"), (720, 60, "720p a 60")];

#[derive(Default)]
pub struct OutputView {
    pub destination: Destination,
    tab: &'static str,
    about: bool,
    /// The name of the program while it is being written.
    name: Option<String>,
    remote: String,
}

fn part(ui: &mut Ui, name: &str, help: &str, add: impl FnOnce(&mut Ui)) {
    card(ui, |ui| {
        ui.set_width(ui.available_width());
        ui.spacing_mut().item_spacing.y = 14.0;
        ui.vertical(|ui| {
            ui.spacing_mut().item_spacing.y = 4.0;
            ui.label(heading(name));
            if !help.is_empty() {
                ui.label(muted(help));
            }
        });
        add(ui);
    });
}

/// A switch of the output.
fn turn(ui: &mut Ui, cx: &mut Cx, label: &str, help: &str, on: bool, put: impl FnOnce(&mut Output, bool)) {
    let mut v = on;
    if toggle_row(ui, label, (!help.is_empty()).then_some(help), &mut v).changed() {
        set(cx, |o| put(o, v));
    }
}

fn set(cx: &mut Cx, f: impl FnOnce(&mut Output)) {
    let mut o = cx.s.output.clone();
    f(&mut o);
    cx.act(json!({ "do": "output", "output": o }));
}

impl OutputView {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let s = cx.s;
        let o = &s.output;
        let many = o.address.starts_with("srtla://");
        let mut names = vec!["Destino", "Imagen", "Grabación", "General"];
        if many {
            names.insert(1, "Conexiones");
        }
        page(ui, 768.0, |ui| match tabs(ui, &names, &mut self.tab) {
            "Conexiones" => networks(ui, cx),
            "Imagen" => part(ui, "Imagen", "Cómo se ve lo que sale.", |ui| {
                ui.add_enabled_ui(!s.live() && !o.light, |ui| {
                    let at = SIZES.iter().position(|x| x.0 == o.height && x.1 == o.fps);
                    if let Some(i) = choice(ui, "Tamaño de la imagen", &SIZES.map(|x| x.2), at) {
                        let (height, fps, _) = SIZES[i];
                        set(cx, |o| {
                            (o.height, o.fps, o.kbps) = (
                                height,
                                fps,
                                if height == 720 {
                                    3500
                                } else if fps == 60 {
                                    8000
                                } else {
                                    6000
                                },
                            )
                        });
                    }
                });
                if s.restart {
                    note(ui, "El tamaño nuevo se usa al abrir Nodo Estudio otra vez.");
                }
                let id = egui::Id::unique("kbps");
                if let Some((v, true)) = slider(id, "Calidad del envío", o.kbps as f32 / 1000.0, 1.0, 15.0).step(0.5).labeled(ui, |v| mbit(v as f64)) {
                    set(cx, |o| o.kbps = (v * 1000.0).round() as i64);
                }
                if many {
                    turn(ui, cx, "Bajar sola si el internet no alcanza", "Baja para no cortarse y vuelve a subir cuando hay lugar.", o.auto_quality, |o, v| o.auto_quality = v);
                }
                ui.add_enabled_ui(!s.live(), |ui| {
                    turn(ui, cx, "Modo ligero", "Para una computadora modesta: 720p a 30 cuadros y menos trabajo en pantalla.", o.light, |o, v| o.light = v);
                });
            }),
            "Grabación" => part(ui, "Grabación", "Se graba aparte, con buena calidad aunque el internet falle.", |ui| {
                turn(ui, cx, "Grabar siempre que salgas al aire", "", o.record_on_air, |o, v| o.record_on_air = v);
                ui.label(small(format!("Carpeta, con {} GB libres", num(s.free_gb, 0))));
                ui.add(egui::Label::new(body(&s.folder)).wrap());
                flow(ui, |ui| {
                    if Button::secondary("Abrir").name("Abrir la carpeta").icon(Icon::FolderOpen).clicked(ui) {
                        cx.act(json!({ "do": "openFolder" }));
                    }
                    if Button::secondary("Cambiar carpeta").enabled(s.recording.is_none() && !cx.link.busy("pick")).clicked(ui) {
                        cx.link.then(json!({ "do": "pick", "kind": "folder" }), |app, v| {
                            if let Some(path) = v["paths"][0].as_str() {
                                let mut o = app.s.output.clone();
                                o.folder = path.into();
                                app.link.act(json!({ "do": "output", "output": o }));
                            }
                        });
                    }
                });
            }),
            "General" => {
                self.rest(ui, cx);
                flow(ui, |ui| {
                    ui.label(small(format!("Nodo Estudio {} © 2026 HC Destroyer. Programa libre, sin garantía.", s.version)));
                    if Button::secondary("Acerca de").small().clicked(ui) {
                        self.about = true;
                    }
                });
            }
            _ => part(ui, "A dónde sale", "", |ui| self.destination.show(ui, cx)),
        });
    }

    fn rest(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let s = cx.s;
        let o = &s.output;
        part(ui, "Si algo falla", "", |ui| {
            turn(
                ui,
                cx,
                "Pasar a la espera si una cámara se cae",
                "Si la escena al aire se queda sin imagen, sale la pantalla de espera en vez de cortarse.",
                o.emergency_cut,
                |o, v| o.emergency_cut = v,
            );
            turn(
                ui,
                cx,
                "Seguir al aire si la computadora se reinicia",
                "Al entrar a Windows se abre solo y sigue donde iba. Si lo terminas tú, no vuelve.",
                o.startup,
                |o, v| o.startup = v,
            );
            turn(
                ui,
                cx,
                "Pausar OneDrive mientras estás al aire",
                "Así no usa tu internet durante el programa. Se vuelve a abrir solo al terminar.",
                !o.keep_sync,
                |o, v| o.keep_sync = !v,
            );
        });
        part(ui, "Nombre del programa", "", |ui| {
            let name = self.name.get_or_insert_with(|| s.name.clone());
            let r = Field::new("Nombre").help("También es el nombre de las grabaciones.").show(ui, name);
            if r.lost_focus() {
                if !name.trim().is_empty() && name.trim() != s.name {
                    cx.act(json!({ "do": "over", "name": name.trim() }));
                }
                self.name = None;
            } else if !r.has_focus() {
                self.name = None;
            }
        });
        part(
            ui,
            "Mando desde el teléfono",
            "Cambia de escena desde un teléfono que esté en la misma red. Solo puede manejar el programa: no ve la dirección ni las claves.",
            |ui| {
                let mut on = !self.remote.is_empty();
                if toggle_row(ui, "Encender el mando", None, &mut on).changed() {
                    cx.link.then(json!({ "do": "remote", "on": on }), |app, v| app.output.remote = v.get("url").and_then(Value::as_str).unwrap_or_default().to_owned());
                }
                if !self.remote.is_empty() {
                    code(ui, &self.remote, "Código para abrir el mando");
                    ui.label(muted("Escanéalo con la cámara del teléfono. Al apagar el mando, el código deja de servir."));
                }
            },
        );
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        self.destination.dialogs(ctx, cx);
        if self.about {
            self.about = about(ctx, cx);
        }
    }
}

fn about(ctx: &Context, cx: &mut Cx) -> bool {
    let mut out = false;
    let s = cx.s;
    let closed = Dialog::new("Acerca de Nodo Estudio").width(620.0).show(
        ctx,
        |ui| {
            out = Button::new("Cerrar").clicked(ui);
            if Button::secondary("Ver las licencias completas").clicked(ui) {
                cx.act(json!({ "do": "openLicences" }));
            }
        },
        |ui| {
            ui.label(heading(format!("Nodo Estudio {}", s.version)));
            ui.label(body("© 2026 HC Destroyer"));
            ui.label(muted("Programa libre con licencia GPL‑3.0 o posterior. Puedes usarlo, estudiarlo, cambiarlo y repartirlo con la misma licencia. No tiene garantía."));
            ui.label(muted("Su código: github.com/HCDestroyer/nodo-estudio"));
            ui.add_space(6.0);
            ui.label(body("Está hecho con").font(semibold(15.0)));
            rows(ui, CREDITS, |ui, (name, what, licence)| {
                ui.vertical(|ui| {
                    ui.spacing_mut().item_spacing.y = 2.0;
                    ui.label(body(name).font(semibold(14.0)));
                    ui.label(small(format!("{what}. {licence}.")));
                });
            });
            ui.label(small("Nodo Estudio es independiente: no está afiliado a estos proyectos ni cuenta con su respaldo."));
        },
    );
    !(closed || out)
}

/// How a connection is, in words.
fn network_words(n: &Network, s: &State) -> String {
    let air = s.air.is_some();
    if !n.on {
        "Apagada".into()
    } else if air && n.state == "live" {
        let loss = if n.loss > 1.0 { format!(", pierde {} %", num(n.loss, 1)) } else { String::new() };
        format!("{}, tarda {} ms{loss}", mbit(n.mbps), num(n.rtt_ms, 0))
    } else if air && n.state != "idle" {
        "Sin respuesta por aquí".into()
    } else if n.gives > 0.0 {
        format!("Da {}", mbit(n.gives))
    } else {
        "Lista".into()
    }
}

/// The connections of this computer, which srtla uses all at once.
fn networks(ui: &mut Ui, cx: &mut Cx) {
    let s = cx.s;
    let count = |f: &dyn Fn(&Network) -> bool| s.networks.iter().filter(|n| f(n)).count();
    let one_only = s.nodo.as_ref().is_some_and(|n| n.known && !n.links) && count(&|n| n.on) > 1 && count(&|n| n.state == "live") < 2;
    let help = if one_only { "" } else { "La señal se reparte entre todas a la vez. Si una se cae, las demás siguen llevándola." };
    part(ui, "Conexiones a internet", help, |ui| {
        if one_only {
            note(ui, "El servidor recibe esta señal por una sola conexión. Si se cae pasa a otra, con un corte de unos segundos. Para sumar varias a la vez hace falta la licencia, que se pone en el panel.");
        }
        if s.networks.is_empty() {
            ui.label(body("Esta computadora no está en ninguna red."));
        }
        rows(ui, &s.networks, |ui, n| {
            let (icon, kind) = match n.kind.as_str() {
                "wifi" => (Icon::Wifi, "Wi-Fi"),
                "cable" => (Icon::Cable, "Cable"),
                "mobile" => (Icon::Smartphone, "Datos de un teléfono o módem"),
                _ => (Icon::Network, "Red"),
            };
            row(
                ui,
                |_| {},
                |ui| {
                    icons::show(ui, icon, 20.0, look().muted);
                    ui.add_space(4.0);
                    let help = format!("{kind} · {}", network_words(n, s));
                    ui.vertical(|ui| {
                        turn(ui, cx, &n.name, &help, n.on, |o, on| {
                            // The usual ones are used unless they are turned off; the others, only if they are asked for.
                            let (l, there) = if n.extra { (&mut o.more, on) } else { (&mut o.off, !on) };
                            l.retain(|x| *x != n.id);
                            if there {
                                l.push(n.id.clone());
                            }
                        });
                    });
                },
            );
        });
        if s.networks.iter().any(|n| n.extra) {
            ui.label(muted("Una tarjeta con varias IP sale siempre por el mismo router. Enciéndelas solo si ese router manda cada IP por un proveedor distinto."));
        }
        if !s.lost_nets.is_empty() {
            note(
                ui,
                &format!(
                    "{} {} de otro router, y Windows usa uno solo por tarjeta. Para aprovecharlo, conéctalo con otro adaptador de red.",
                    s.lost_nets.join(", "),
                    if s.lost_nets.len() > 1 { "son" } else { "es" }
                ),
            );
        }
        ui.label(muted("Para sumar otra, conecta un cable de red, un módem o un teléfono por USB compartiendo sus datos."));
    });
}
