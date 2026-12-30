//! Where the program goes: nothing yet, one place, or everything that a server of Nodo gives.
use egui::{vec2, Align2, Context, CornerRadius, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{ask, body, choice, font, icons, look, row, semibold, separator, small, Button, Dialog, Field, Icon};
use serde_json::json;

use crate::cx::Cx;
use crate::nodo::NodoPanel;
use crate::pieces::wrong;
use crate::words::words_for;

pub struct Platform {
    pub name: &'static str,
    /// As a server of Nodo calls it.
    pub id: &'static str,
    pub url: &'static str,
    host: &'static str,
    pub help: &'static str,
}

/// The platforms a program can go to with a key. The others give their own address: the last one.
pub const PLATFORMS: [Platform; 4] = [
    Platform { name: "YouTube", id: "youtube", url: "rtmps://a.rtmps.youtube.com:443/live2", host: "youtube.com", help: "En YouTube Studio: Crear, Emitir en directo, «Clave de emisión»." },
    Platform {
        name: "Facebook",
        id: "facebook",
        url: "rtmps://live-api-s.facebook.com:443/rtmp",
        host: "facebook.com",
        help: "En Facebook: Video en vivo, Software de streaming, «Clave de transmisión».",
    },
    Platform { name: "Twitch", id: "twitch", url: "rtmp://live.twitch.tv/app", host: "twitch.tv", help: "En Twitch: Panel de control, Configuración, Stream, «Clave principal»." },
    Platform { name: "Otro servidor", id: "custom", url: "", host: "-", help: "" },
];
pub const OTHER: usize = 3;

struct Place<'a> {
    platform: usize,
    url: &'a str,
    key: &'a str,
}

pub fn is_rtmp(url: &str) -> bool {
    let u = url.trim().to_lowercase();
    u.starts_with("rtmp://") || u.starts_with("rtmps://")
}

fn host(address: &str) -> String {
    let rest = address.trim().split_once("://").map_or("", |x| x.1);
    let all = rest.split(['/', '?']).next().unwrap_or_default();
    all.rsplit('@').next().unwrap_or_default().split(':').next().unwrap_or_default().to_lowercase()
}

/// What an address is made of. The key of RTMP is its last part.
fn place(address: &str) -> Place<'_> {
    let a = address.trim();
    let h = host(a);
    let platform = PLATFORMS.iter().position(|p| h == p.host || h.strip_suffix(p.host).is_some_and(|x| x.ends_with('.'))).unwrap_or(OTHER);
    match a.rsplit_once('/') {
        Some((url, key)) if is_rtmp(a) => Place { platform, url, key },
        _ => Place { platform, url: a, key: "" },
    }
}

/// The whole address, or why it cannot be. `old` is the one that was there: its key is kept while the server is the same.
fn address(platform: usize, url: &str, key: &str, old: &str) -> Result<String, &'static str> {
    let url = if platform == OTHER { url.trim() } else { PLATFORMS[platform].url };
    let before = place(old);
    let same = if platform == OTHER { before.url == url } else { before.platform == platform };
    let key = match key.trim() {
        "" if same => before.key,
        k => k,
    };
    if url.is_empty() {
        return Err("Escribe la dirección.");
    }
    if !is_rtmp(url) {
        return Ok(url.into());
    }
    if !key.is_empty() {
        return Ok(format!("{}/{key}", if same { before.url } else { url.trim_end_matches('/') }));
    }
    if platform != OTHER {
        return Err("Pega la clave de transmisión.");
    }
    if before.key.is_empty() {
        Ok(url.into())
    } else {
        Err("La dirección es otra: escribe también su clave.")
    }
}

/// An address as it can be shown: without its key or its password.
fn shown(address: &str) -> (String, String) {
    let p = place(address);
    if p.platform != OTHER {
        return (PLATFORMS[p.platform].name.into(), "Con clave guardada".into());
    }
    let kind = address.trim().split(':').next().unwrap_or_default().to_uppercase();
    (host(address), format!("Por {}", if kind.starts_with("HTTP") { "HLS" } else { &kind }))
}

struct One {
    platform: usize,
    url: String,
    key: String,
    wrong: String,
}

#[derive(Default)]
pub struct Destination {
    one: Option<One>,
    out: bool,
    pub nodo: NodoPanel,
}

/// A big answer: its sign, what it is and what it is for.
fn big(ui: &mut Ui, icon: Icon, name: &str, text: &str) -> bool {
    let l = look();
    let wide = ui.available_width();
    let g = ui.painter().layout(text.to_owned(), font(13.5), l.muted, wide - 80.0);
    let (r, resp) = ui.allocate_exact_size(vec2(wide, 50.0 + g.size().y), Sense::click());
    let enabled = ui.is_enabled();
    resp.widget_info(|| WidgetInfo::labeled(Role::Button, enabled, name));
    let p = ui.painter();
    p.rect_filled(r, CornerRadius::same(12), if resp.hovered() { l.surface_tertiary } else { l.default });
    if resp.has_focus() {
        p.rect_stroke(r, CornerRadius::same(12), Stroke::new(2.0, l.accent), StrokeKind::Inside);
    }
    icons::paint(p, icons::square(egui::pos2(r.left() + 32.0, r.center().y), 24.0), icon, l.accent);
    p.text(egui::pos2(r.left() + 62.0, r.top() + 14.0), Align2::LEFT_TOP, name, semibold(15.0), l.foreground);
    p.galley(egui::pos2(r.left() + 62.0, r.top() + 35.0), g, l.muted);
    resp.clicked()
}

impl Destination {
    fn open(&mut self, old: &str) {
        let p = place(old);
        let platform = if old.is_empty() { 0 } else { p.platform };
        self.one = Some(One { platform, url: if platform == OTHER { p.url.into() } else { String::new() }, key: String::new(), wrong: String::new() });
    }

    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let s = cx.s;
        let o = &s.output;
        self.nodo.show(ui, cx);
        if o.address.is_empty() {
            if s.nodo.is_none() {
                if big(ui, Icon::Radio, "Una plataforma o un servidor", "YouTube, Facebook, Twitch u otro, con su clave.") {
                    self.open("");
                }
                if big(ui, Icon::Server, "Varios a la vez, con un servidor Nodo", "Envías una sola señal y el servidor la reparte.") {
                    self.nodo.join();
                }
            }
            return;
        }
        let (name, how) = shown(&o.address);
        if s.nodo.is_some() {
            separator(ui);
        }
        let free = s.air.is_none();
        row(
            ui,
            |ui| {
                if s.nodo.is_none() && Button::icon_only(Icon::Trash2, &format!("Quitar {name}")).enabled(free).clicked(ui) {
                    self.out = true;
                }
                if Button::secondary("Cambiar").name("Cambiar destino").icon(Icon::Pencil).enabled(free).clicked(ui) {
                    self.open(&o.address);
                }
            },
            |ui| {
                ui.vertical(|ui| {
                    ui.spacing_mut().item_spacing.y = 2.0;
                    ui.label(body(if s.nodo.is_some() { format!("La señal va a {name}") } else { name.clone() }).font(semibold(15.0)));
                    ui.label(small(if !free {
                        "Se puede cambiar al terminar la transmisión."
                    } else if s.nodo.as_ref().is_some_and(|n| n.takes) {
                        "La puso el servidor. Cámbiala solo si desde aquí se llega por otra."
                    } else {
                        &how
                    }));
                });
            },
        );
        if s.nodo.is_none() && Button::ghost("Salir en varios a la vez con un servidor Nodo").icon(Icon::Server).enabled(free).clicked(ui) {
            self.nodo.join();
        }
    }

    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        self.nodo.dialogs(ctx, cx);
        if let Some(url) = self.nodo.instead.take() {
            self.one = Some(One { platform: OTHER, url, key: String::new(), wrong: String::new() });
        }
        let s = cx.s;
        if self.out {
            if let Some(yes) = ask(ctx, &format!("¿Quitar {}?", shown(&s.output.address).0), "Se borra también su clave. Podrás elegir otro destino.", "Quitar", true) {
                self.out = false;
                if yes {
                    let mut o = s.output.clone();
                    o.address.clear();
                    cx.act(json!({ "do": "output", "output": o }));
                }
            }
        }
        let Some(d) = &mut self.one else { return };
        let old = s.output.address.as_str();
        let (mut back, mut save, mut enter) = (false, false, false);
        let busy = cx.link.busy("output");
        let closed = Dialog::new(if old.is_empty() { "Elegir destino" } else { "Cambiar destino" }).show(
            ctx,
            |ui| {
                save = Button::new("Guardar").enabled(!busy).clicked(ui);
                back = Button::secondary("Volver").clicked(ui);
            },
            |ui| {
                ui.spacing_mut().item_spacing.y = 16.0;
                if let Some(i) = choice(ui, "", &PLATFORMS.each_ref().map(|p| p.name), Some(d.platform)) {
                    d.platform = i;
                    d.wrong.clear();
                }
                let mut touched = false;
                let other = d.platform == OTHER;
                if other {
                    touched |= Field::new("Dirección")
                        .hint("rtmp://servidor/live")
                        .help("La que te da el servidor. Acepta rtmp, srtla, srt, udp, rtp y HLS (.m3u8).")
                        .show(ui, &mut d.url)
                        .changed();
                }
                if !other || d.url.trim().is_empty() || is_rtmp(&d.url) {
                    let before = place(old);
                    let saved = !before.key.is_empty() && before.platform == d.platform;
                    let r = Field::new("Clave de transmisión")
                        .hint(if saved { "Guardada. Escribe otra para cambiarla" } else { "" })
                        .help(PLATFORMS[d.platform].help)
                        .secret()
                        .show(ui, &mut d.key);
                    touched |= r.changed();
                    enter |= r.lost_focus() && ui.input(|i| i.key_pressed(egui::Key::Enter)) && !busy;
                }
                if touched {
                    d.wrong.clear();
                }
                wrong(ui, &d.wrong);
            },
        );
        if save || enter {
            match address(d.platform, &d.url, &d.key, old) {
                Err(e) => d.wrong = e.into(),
                Ok(a) => {
                    let mut o = s.output.clone();
                    o.address = a;
                    cx.link.answer(json!({ "do": "output", "output": o }), |app, r| {
                        let one = &mut app.output.destination.one;
                        match r {
                            Ok(_) => *one = None,
                            Err(e) => {
                                if let Some(d) = one {
                                    d.wrong = words_for(&e).into();
                                }
                            }
                        }
                    });
                }
            }
        }
        if closed || back {
            self.one = None;
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const YT: &str = "rtmps://a.rtmps.youtube.com:443/live2/aaaa-bbbb";

    #[test]
    fn a_platform_is_only_its_key() {
        assert_eq!(address(0, "", " aaaa-bbbb ", "").as_deref(), Ok(YT));
        let p = place(YT);
        assert_eq!((p.platform, p.url, p.key), (0, "rtmps://a.rtmps.youtube.com:443/live2", "aaaa-bbbb"));
        assert!(address(0, "", "", "").is_err());
        assert!(address(2, "", "", YT).is_err(), "the key of another platform is not used");
        assert_eq!(place("rtmp://notyoutube.com/a/b").platform, OTHER);
    }

    #[test]
    fn the_key_stays_only_for_the_same_server() {
        assert_eq!(address(0, "", "", YT).as_deref(), Ok(YT));
        assert_eq!(address(0, "", "nueva", YT).as_deref(), Ok("rtmps://a.rtmps.youtube.com:443/live2/nueva"));
        let own = "rtmp://10.0.0.1/live/uno";
        assert_eq!(address(OTHER, "rtmp://10.0.0.1/live", "", own).as_deref(), Ok(own));
        assert!(address(OTHER, "rtmp://10.0.0.2/live", "", own).is_err());
        assert_eq!(address(OTHER, "rtmp://10.0.0.2/live/", "dos", own).as_deref(), Ok("rtmp://10.0.0.2/live/dos"));
    }

    #[test]
    fn the_others_go_as_they_are_and_are_shown_without_secrets() {
        let srt = "srtla://tv.example:5000?streamid=a&passphrase=0123456789";
        assert_eq!(address(OTHER, &format!(" {srt} "), "", "").as_deref(), Ok(srt));
        assert_eq!(address(OTHER, "rtmp://10.0.0.1/live/uno", "", "").as_deref(), Ok("rtmp://10.0.0.1/live/uno"));
        assert!(address(OTHER, " ", "", "").is_err());
        assert_eq!(shown(srt), ("tv.example".into(), "Por SRTLA".into()));
        assert_eq!(shown(YT), ("YouTube".into(), "Con clave guardada".into()));
        assert_eq!(shown("https://u:clave@tv.example/a.m3u8"), ("tv.example".into(), "Por HLS".into()));
    }
}
