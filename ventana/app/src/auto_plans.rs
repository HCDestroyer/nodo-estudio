//! The three ways in which cameras change by themselves: the scenes, the cameras of the ATEM, or both in the same list.
use egui::Ui;
use reelstore_ui::{body, flow, muted, row, rows, semibold, slider, small, toggle_row, Button, Icon};
use serde_json::json;

use crate::cx::Cx;
use crate::graphic_editor::pick;
use crate::mixer;
use crate::model::{AutoCameras, Entry, State, Take, Voice};
use crate::pieces::{note, range, title};

#[derive(Clone, Copy, PartialEq, Eq)]
pub enum Plan {
    Scenes,
    Mixer,
    Both,
}

const WAYS: [(&str, &str); 3] = [("", "Con el tiempo de cada una"), ("beat", "Con la música"), ("voice", "Según quién habla")];
const TIMES: [i64; 31] = [1, 2, 3, 4, 5, 6, 7, 8, 10, 12, 15, 20, 25, 30, 40, 50, 60, 90, 120, 180, 300, 600, 900, 1200, 1800, 2700, 3600, 5400, 7200, 10800, 14400];
/// Seconds, as they are written in the buttons.
const BACK: [(&str, &str); 5] = [("0", "Esperar a que le diga"), ("10", "Seguir a los 10 s"), ("30", "A los 30 s"), ("60", "Al minuto"), ("300", "A los 5 min")];
const REST: [(&str, &str); 4] = [("0", "No"), ("15", "Cada 15 s"), ("30", "Cada 30 s"), ("60", "Cada minuto")];

/// A time as it is said: 8 s, 2 min, 1 h 30 min.
fn lasts(v: i64) -> String {
    let (h, m, s) = (v / 3600, v / 60 % 60, v % 60);
    let mut out = Vec::new();
    if h > 0 {
        out.push(format!("{h} h"));
    }
    if m > 0 {
        out.push(format!("{m} min"));
    }
    if s > 0 || out.is_empty() {
        out.push(format!("{s} s"));
    }
    out.join(" ")
}

pub fn is_video(e: &Entry) -> bool {
    let end = e.file.rsplit('.').next().unwrap_or_default().to_lowercase();
    e.file.contains('.') && ["mp4", "webm", "mov", "mkv", "avi", "ts", "m4v"].contains(&end.as_str())
}

/// What a camera of the ATEM is called.
pub fn input_name(s: &State, input: i64) -> String {
    let all = s.mixer.as_ref().map_or(&[][..], |m| &m.inputs);
    all.iter().find(|i| i.id == input).map_or_else(|| format!("Cámara {input}"), |i| mixer::name(i, all))
}

/// The name of something that goes on air.
pub fn entry_name(s: &State, e: &Entry) -> String {
    match () {
        _ if e.input != 0 => input_name(s, e.input),
        _ if !e.take.is_empty() => s.take(&e.take).map(|t| t.name.clone()).unwrap_or_default(),
        _ => e.name.clone(),
    }
}

/// Whether it has enough to change from one to another.
pub fn ready(c: &AutoCameras) -> bool {
    if c.way == "voice" {
        return c.voices.len() + usize::from(!c.wide.is_empty() || c.wide_input != 0) > 1;
    }
    c.steps.len() > 1
}

pub fn uses_mixer(c: &AutoCameras) -> bool {
    if c.way == "voice" {
        return c.wide_input != 0 || c.voices.iter().any(|v| v.input != 0);
    }
    c.steps.iter().any(|e| e.input != 0)
}

/// The buttons of what can be added, with a touch.
pub fn takes(ui: &mut Ui, label: &str, all: &[&Take]) -> Option<String> {
    let mut picked = None;
    ui.label(body(label).font(semibold(14.0)));
    flow(ui, |ui| {
        for t in all {
            if Button::secondary(&t.name).name(&format!("Agregar {}", t.name)).clicked(ui) {
                picked = Some(t.id.clone());
            }
        }
    });
    picked
}

/// The nearest of the usual times.
fn near(v: i64, most: i64) -> (usize, usize) {
    let last = TIMES.iter().rposition(|t| *t <= most).unwrap_or(0);
    ((0..=last).min_by_key(|t| (TIMES[*t] - v).abs()).unwrap_or(0), last)
}

/// A slider of times: near the beginning each step is a second.
fn time(ui: &mut Ui, name: &str, now: i64, most: i64) -> Option<i64> {
    let (here, last) = near(now, most);
    let at = |v: f32| TIMES[(v.round() as usize).min(last)];
    let id = ui.make_persistent_id(("time", name));
    let says = |v: f32| lasts(if v.round() as usize == here { now } else { at(v) });
    let (v, _) = slider(id, name, here as f32, 0.0, last as f32).step(1.0).labeled(ui, says)?;
    (v.round() as usize != here).then(|| at(v))
}

/// What goes on air, in its order.
pub fn entries(ui: &mut Ui, s: &State, list: &mut Vec<Entry>, most: i64, open: bool, timed: bool) {
    let n = list.len();
    let mut order = None;
    rows(ui, list.iter_mut().enumerate(), |ui, (i, e)| {
        let name = entry_name(s, e);
        let icon = match () {
            _ if e.input != 0 => Icon::Camera,
            _ if !e.take.is_empty() => Icon::Video,
            _ if is_video(e) => Icon::Film,
            _ => Icon::Image,
        };
        row(
            ui,
            |ui| {
                ui.spacing_mut().item_spacing.x = 0.0;
                for (icon, says, by, on) in [(Icon::Trash2, "Quitar", 0, true), (Icon::ArrowDown, "Bajar", 1, i + 1 < n), (Icon::ArrowUp, "Subir", -1, i > 0)] {
                    if Button::icon_only(icon, &format!("{says} {name}")).enabled(on).clicked(ui) {
                        order = Some((i, by));
                    }
                }
            },
            |ui| {
                ui.spacing_mut().item_spacing.x = 8.0;
                ui.label(muted(format!("{}", i + 1)));
                reelstore_ui::icons::show(ui, icon, 18.0, reelstore_ui::look().muted);
                ui.add(egui::Label::new(body(&name)).wrap()).on_hover_text(if e.file.is_empty() { &name } else { &e.file });
                if e.input != 0 {
                    ui.label(small("ATEM"));
                }
            },
        );
        if is_video(e) {
            ui.label(small("Lo que dura el video"));
            return;
        }
        if !timed {
            return;
        }
        if open && !e.take.is_empty() {
            let mut until = e.seconds == 0;
            if toggle_row(ui, "Hasta el próximo horario", None, &mut until).changed() {
                e.seconds = if until { 0 } else { 600 };
            }
        }
        if e.seconds > 0 {
            if let Some(v) = time(ui, &format!("Tiempo de {name}"), e.seconds, most) {
                e.seconds = v;
            }
        }
    });
    match order {
        Some((i, 0)) => {
            list.remove(i);
        }
        Some((i, by)) => list.swap(i, (i as i32 + by) as usize),
        None => {}
    }
}

fn number(ui: &mut Ui, label: &str, options: &[(&str, &str)], value: &mut i64) {
    if let Some(v) = pick(ui, label, options, &value.to_string()) {
        *value = v.parse().unwrap_or(0);
    }
}

/// The cameras of the ATEM that can be in a plan.
fn cameras(s: &State) -> Vec<i64> {
    s.mixer.as_ref().map_or(Vec::new(), |m| m.inputs.iter().filter(|i| i.id > 0 && (i.camera || i.kind == "still")).map(|i| i.id).collect())
}

/// One of the plans, to change it, to start it and to stop it.
pub fn show(ui: &mut Ui, cx: &mut Cx, which: Plan, c: &mut AutoCameras) {
    ui.spacing_mut().item_spacing.y = 14.0;
    let s = cx.s;
    let (name, help, kind) = match which {
        Plan::Scenes => ("Cambio de escenas", "Pasa de una escena a otra del estudio. Se salta las que no tengan imagen.", "cameras"),
        Plan::Mixer => ("Cambio de cámaras del ATEM", "El ATEM pasa de una cámara a otra, sin importar qué escena esté al aire. Puede andar a la vez que el cambio de escenas o que el canal.", "mixer"),
        Plan::Both => ("Escenas y ATEM en una sola lista", "Mezcla en un mismo orden las escenas del estudio y las cámaras del ATEM. Cada cámara del ATEM sale en su escena, ya cambiada.", "both"),
    };
    title(ui, name, help, None);
    if which != Plan::Scenes && s.mixer.is_none() {
        note(ui, "Todavía no hay un ATEM. Agrega su cámara como escena y, en sus ajustes, abre la pestaña «ATEM» para conectarlo.");
        return;
    }
    let on = if which == Plan::Mixer { s.desk_pilot.is_some() } else { s.pilot.as_ref().is_some_and(|p| p.mode == kind) };
    flow(ui, |ui| {
        let act = |on: bool| match which {
            Plan::Mixer => json!({ "do": "deskPilot", "kind": if on { "on" } else { "off" } }),
            _ => json!({ "do": "pilot", "kind": if on { kind } else { "" } }),
        };
        if on {
            if Button::secondary("Detener").icon(Icon::Square).name(&format!("Detener: {name}")).clicked(ui) {
                cx.act(act(false));
            }
        } else if Button::new("Empezar").icon(Icon::Play).name(&format!("Empezar: {name}")).enabled(ready(c)).clicked(ui) {
            cx.act(act(true));
        }
        if which == Plan::Both && s.desk_pilot.is_some() && !on {
            ui.label(small("Al empezar, se detiene el cambio propio del ATEM."));
        }
    });
    if let Some(w) = pick(ui, "Cuándo cambia", &WAYS, &c.way) {
        c.way = w.into();
        c.least_sec = if c.least_sec == 0 { 3 } else { c.least_sec };
    }
    if !c.way.is_empty() {
        range(ui, "Cada cámara se queda al menos", &mut c.least_sec, 1, 30, 1, |v| format!("{v} s"));
    }
    if c.way == "voice" {
        voices(ui, s, which, c);
    } else {
        steps(ui, s, which, c);
    }
    if !ready(c) {
        return;
    }
    number(ui, "Si alguien cambia a mano", &BACK, &mut c.back_sec);
    toggle_row(ui, "Cortar en vez de fundir", None, &mut c.cut);
}

fn steps(ui: &mut Ui, s: &State, which: Plan, c: &mut AutoCameras) {
    let timed = c.way.is_empty();
    if timed && c.steps.len() > 1 {
        let first = c.steps[0].seconds;
        let same = c.steps.iter().all(|e| e.seconds == first);
        if let Some(v) = time(ui, if same { "Tiempo de todas" } else { "Tiempo de todas (ahora son distintos)" }, first, 600) {
            c.steps.iter_mut().for_each(|e| e.seconds = v);
        }
    }
    entries(ui, s, &mut c.steps, 600, false, timed);
    let seconds = c.steps.last().map_or(8, |e| e.seconds.max(1));
    let empty = c.steps.is_empty();
    if which != Plan::Mixer {
        let own = s.mixer.as_ref().map_or("", |m| m.take.as_str());
        let all: Vec<&Take> = s.takes.iter().filter(|t| t.kind != "wait" && (which == Plan::Scenes || t.id != own)).collect();
        if let Some(take) = takes(ui, if empty { "Toca las escenas en el orden en que van a salir" } else { "Agrega otra escena" }, &all) {
            c.steps.push(Entry { take, seconds, ..Entry::default() });
        }
    }
    if which != Plan::Scenes {
        let all = cameras(s);
        ui.label(body(if empty { "Toca las cámaras del ATEM en el orden en que van a salir" } else { "Agrega otra cámara del ATEM" }).font(semibold(14.0)));
        if all.is_empty() {
            ui.label(muted("El ATEM no responde ahora. Sus cámaras aparecen aquí cuando se conecte."));
        }
        flow(ui, |ui| {
            for input in &all {
                let name = input_name(s, *input);
                if Button::secondary(&name).icon(Icon::Camera).name(&format!("Agregar {name} del ATEM")).clicked(ui) {
                    c.steps.push(Entry { input: *input, seconds, ..Entry::default() });
                }
            }
        });
    }
    if ready(c) {
        toggle_row(ui, "En orden al azar", Some("Sin repetir hasta que salgan todas."), &mut c.random);
        if timed {
            toggle_row(ui, "Tiempos naturales", Some("Cada vez dura un poco más o un poco menos, como si cambiara una persona."), &mut c.vary);
        }
    }
}

/// How a place is written in the buttons: a scene, or a camera of the ATEM.
fn key(take: &str, input: i64) -> String {
    if input != 0 {
        format!("#{input}")
    } else {
        take.to_owned()
    }
}

fn place(key: &str) -> (String, i64) {
    match key.strip_prefix('#').and_then(|n| n.parse().ok()) {
        Some(n) => (String::new(), n),
        None => (key.to_owned(), 0),
    }
}

/// Which camera shows who speaks in each microphone.
fn voices(ui: &mut Ui, s: &State, which: Plan, c: &mut AutoCameras) {
    let mut all: Vec<(String, String)> = Vec::new();
    if which != Plan::Mixer {
        let own = s.mixer.as_ref().map_or("", |m| m.take.as_str());
        all.extend(s.takes.iter().filter(|t| t.kind != "wait" && (which == Plan::Scenes || t.id != own)).map(|t| (t.id.clone(), t.name.clone())));
    }
    if which != Plan::Scenes {
        all.extend(cameras(s).into_iter().map(|i| (key("", i), if which == Plan::Both { format!("ATEM: {}", input_name(s, i)) } else { input_name(s, i) })));
    }
    let mics: Vec<_> = s.mics.iter().filter(|m| !m.system).collect();
    if mics.is_empty() || all.is_empty() {
        ui.label(body("Agrega una cámara por persona, y en «Sonido» un micrófono para cada una."));
        return;
    }
    let mut options: Vec<(&str, &str)> = all.iter().map(|x| (x.0.as_str(), x.1.as_str())).collect();
    options.push(("", "Ninguna"));
    for m in mics {
        let now = c.voices.iter().find(|v| v.mic == m.id).map_or(String::new(), |v| key(&v.take, v.input));
        if let Some(t) = pick(ui, &format!("Cuando habla {}", m.name), &options, &now) {
            c.voices.retain(|v| v.mic != m.id);
            if !t.is_empty() {
                let (take, input) = place(t);
                c.voices.push(Voice { mic: m.id.clone(), take, input });
            }
        }
    }
    options.pop();
    options.push(("", "La que esté"));
    if let Some(t) = pick(ui, "Cuando hablan todos, o nadie", &options, &key(&c.wide, c.wide_input)) {
        (c.wide, c.wide_input) = place(t);
    }
    if !c.wide.is_empty() || c.wide_input != 0 {
        number(ui, "Si la misma persona habla mucho, mostrar a todos un momento", &REST, &mut c.rest_sec);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn says_how_long_it_lasts() {
        for (v, want) in [(0, "0 s"), (8, "8 s"), (120, "2 min"), (5400, "1 h 30 min"), (3605, "1 h 5 s")] {
            assert_eq!(lasts(v), want);
        }
    }

    #[test]
    fn a_place_is_a_scene_or_a_camera() {
        for (take, input) in [("cam1", 0), ("", 3), ("", 3010), ("", 0)] {
            assert_eq!(place(&key(take, input)), (take.to_owned(), input));
        }
    }
}
