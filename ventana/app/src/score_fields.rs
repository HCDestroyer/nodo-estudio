//! The teams and the sport of a scoreboard, or what a stopwatch counts.
use egui::{vec2, Sense, Ui};
use reelstore_ui::{body, flow, semibold, toggle_row, Button, Field, Icon};

use crate::cx::Cx;
use crate::designs::watch_of;
use crate::game::{said, sport, typed, SPORTS};
use crate::graphic_editor::pick;
use crate::media::bring;
use crate::model::{Graphic, Team, Watch};
use crate::pieces::{colours, items, range};

const WAYS: [(&str, &str); 4] = [("below", "Debajo"), ("side", "Al lado"), ("turn", "Por turnos, en su lugar"), ("", "Solo al anotar")];

pub struct ScoreFields {
    hex: [String; 2],
    /// How long it counts, as it is written.
    length: String,
}

fn team(ui: &mut Ui, cx: &mut Cx, home: bool, t: &mut Team, hex: &mut String) {
    let title = if home { "Local" } else { "Visita" };
    ui.push_id(title, |ui| {
        ui.label(body(title).font(semibold(15.0)));
        Field::new("Nombre o siglas").hint(title).show(ui, &mut t.name);
        flow(ui, |ui| {
            if let Some(l) = &t.logo {
                let (r, _) = ui.allocate_exact_size(vec2(40.0, 40.0), Sense::hover());
                cx.thumbs.paint(ui, r, &l.file, false);
            }
            if Button::secondary(if t.logo.is_some() { "Cambiar escudo" } else { "Poner escudo" }).name(&format!("Escudo de {title}")).icon(Icon::ImagePlus).clicked(ui) {
                bring(cx.link, "logo", move |app, new| {
                    if let Some(c) = app.graphics.editor.as_mut().and_then(|e| e.g.score.as_mut()) {
                        if home { &mut c.home } else { &mut c.away }.logo = new.into_iter().next();
                    }
                });
            }
            if t.logo.is_some() && Button::icon_only(Icon::X, &format!("Quitar el escudo de {title}")).clicked(ui) {
                t.logo = None;
            }
        });
        colours(ui, &mut t.color, hex);
    });
}

/// Minutes and seconds, as they are written. Says the seconds when they changed.
pub fn time_field(ui: &mut Ui, label: &str, text: &mut String) -> Option<i64> {
    let bad = typed(text).is_none();
    let r = Field::new(label).error(bad.then_some("Escríbelo como 45:00")).show(ui, text);
    r.changed().then(|| typed(text)).flatten()
}

impl ScoreFields {
    pub fn new(g: &Graphic) -> Self {
        ScoreFields { hex: Default::default(), length: said(g.watch.as_ref().map_or(0, |w| w.length)) }
    }

    fn time(&mut self, ui: &mut Ui, w: &mut Watch) {
        if let Some(way) = pick(ui, "El tiempo", &[("up", "Sube desde cero"), ("down", "Baja hasta cero")], if w.down { "down" } else { "up" }) {
            let down = way == "down";
            *w = Watch {
                on: false,
                ms: 0,
                at: w.at,
                down,
                length: if !down {
                    0
                } else if w.length == 0 {
                    600
                } else {
                    w.length
                },
                rest: w.rest.clone(),
            };
            self.length = said(w.length);
        }
        if w.down {
            if let Some(v) = time_field(ui, "Empieza en", &mut self.length) {
                (w.on, w.ms, w.length) = (false, 0, v);
            }
        }
    }

    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, g: &mut Graphic, open: &str) {
        let Some(w) = &mut g.watch else { return };
        let Some(c) = &mut g.score else {
            Field::new("Texto").hint("Empezamos en").help("Va encima del tiempo. Puede ir vacío.").show(ui, &mut g.title);
            self.time(ui, w);
            return;
        };
        match open {
            "Tiempo" => {
                toggle_row(ui, "Mostrar el tiempo", None, &mut c.timed);
                if c.timed {
                    self.time(ui, w);
                }
                return;
            }
            "Publicidad" => return ads(ui, cx, g),
            _ => {}
        }
        if let Some(id) = pick(ui, "Deporte", &SPORTS, &c.sport) {
            (c.sport, c.period, c.added, c.timed) = (id.into(), 0, 0, sport(id).timed);
            *w = watch_of(id);
            self.length = said(w.length);
        }
        let [a, b] = &mut self.hex;
        team(ui, cx, true, &mut c.home, a);
        team(ui, cx, false, &mut c.away, b);
    }
}

/// The sponsors that go with the score.
fn ads(ui: &mut Ui, cx: &mut Cx, g: &mut Graphic) {
    let Some(c) = &mut g.score else { return };
    items(ui, cx, &mut g.items);
    if Button::secondary("Agregar patrocinadores").icon(Icon::ImagePlus).clicked(ui) {
        bring(cx.link, "ads", |app, new| {
            let Some(e) = &mut app.graphics.editor else { return };
            if let Some(c) = e.g.score.as_mut().filter(|c| e.g.items.is_empty() && c.ad_way.is_empty() && !new.is_empty()) {
                c.ad_way = "below".into();
            }
            e.g.items.extend(new);
        });
    }
    if g.items.is_empty() {
        return;
    }
    if let Some(way) = pick(ui, "Dónde salen", &WAYS, &c.ad_way) {
        c.ad_way = way.into();
    }
    if c.ad_way == "turn" {
        range(ui, "Tapan el marcador", &mut c.ad_every, 1, 30, 1, |v| format!("Cada {v} min"));
    }
    toggle_row(ui, "Uno aparece con cada anotación", Some("Baja del marcador unos segundos cuando un equipo suma."), &mut c.ad_goal);
    Field::new("Palabra junto al logo").hint("Patrocina").help("Puede ir vacía.").show(ui, &mut c.ad_word);
}
