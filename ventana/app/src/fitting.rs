//! How an input is in its place (as in estudio/fit.go): whole, filling it, stretched, or by hand with its own shape. A picture may be
//! bigger than the program, and of any shape: its ratio is how wide it is for each part of its height, when the program has 1.
use egui::Ui;
use reelstore_ui::{choice, flow, muted, small, Button, Icon};
use serde_json::json;

use crate::cx::Cx;
use crate::model::{State, Take};
use crate::pieces::range_of;
use crate::shape::Place;
use crate::spot::{tidy, Spot, MOST};
use crate::words::short;

pub const WHOLE: &str = "whole";
pub const COVER: &str = "cover";
pub const STRETCH: &str = "stretch";
const WAYS: [&str; 4] = [WHOLE, COVER, STRETCH, ""];
const NAMES: [&str; 4] = ["Completa", "Llenar", "Estirar", "A mano"];

/// What has a shape of its own. The rest is drawn as big as the program.
pub fn shaped(kind: &str) -> bool {
    ["camera", "phone", "screen", "window", "image", "video", "stream"].contains(&kind)
}

/// The size of the program.
fn program(s: &State) -> [f64; 2] {
    let h = if s.output.height > 0 { s.output.height as f64 } else { 1080.0 };
    [h * 16.0 / 9.0, h]
}

/// The size of the picture of an input, if it is known. In a mix, one that was moved in its own scene comes as that scene.
pub fn size_of(s: &State, id: &str, spot: &Spot, mix: bool) -> Option<[f64; 2]> {
    let t = s.take(id)?;
    let own = !mix || t.places.is_empty() || !spot.fit.is_empty() && t.back.is_empty() && t.places[0].only_fits();
    if !own {
        return Some(program(s));
    }
    s.sizes.get(id).filter(|z| z[0] > 0 && z[1] > 0).map(|z| [z[0] as f64, z[1] as f64])
}

pub fn ratio(size: Option<[f64; 2]>) -> f64 {
    size.map_or(1.0, |[w, h]| w / h * 9.0 / 16.0)
}

fn inside(b: Place, ratio: f64) -> Place {
    let h = b.h.min(b.w / ratio);
    let w = h * ratio;
    Place { x: b.x + (b.w - w) / 2.0, y: b.y + (b.h - h) / 2.0, w, h }
}

impl Spot {
    /// As big as the program, and neither cut nor with anything around it.
    pub fn only_fits(&self) -> bool {
        Spot { fit: String::new(), focus: [0.0; 2], locked: false, ..self.clone() } == Spot::default()
    }

    /// All its picture, with what is not seen of it.
    pub fn picture(&self, ratio: f64) -> Place {
        let b = self.seen();
        match self.fit.as_str() {
            WHOLE => inside(b, ratio),
            STRETCH => b,
            COVER => {
                let w = b.w.max(b.h * ratio);
                let h = w / ratio;
                Place { x: b.x - (w - b.w) * (100.0 + self.focus[0]) / 200.0, y: b.y - (h - b.h) * (100.0 + self.focus[1]) / 200.0, w, h }
            }
            _ => inside(self.whole(), ratio),
        }
    }

    /// Whether the hand moves the picture inside its place, and not the place: when that is all the program.
    pub fn slides(&self, ratio: f64) -> bool {
        let (b, p) = (self.seen(), self.picture(ratio));
        self.fit == COVER && b.x <= 0.01 && b.y <= 0.01 && b.x + b.w >= 99.99 && b.y + b.h >= 99.99 && (p.w > b.w + 0.05 || p.h > b.h + 0.05)
    }

    /// Another part of the picture is seen.
    pub fn slid(&self, dx: f64, dy: f64, ratio: f64) -> Spot {
        let (b, p) = (self.seen(), self.picture(ratio));
        let to = |focus: f64, over: f64, by: f64| if over < 0.05 { focus } else { tidy((focus - by * 200.0 / over).clamp(-100.0, 100.0)) };
        Spot { focus: [to(self.focus[0], p.w - b.w, dx), to(self.focus[1], p.h - b.h, dy)], ..self.clone() }
    }

    /// Its place is all this. It is in it as it was, or covers it if it was put by hand.
    pub fn in_box(&self, b: [f64; 4]) -> Spot {
        let to = Spot::fill(b);
        let (fit, focus) = if self.fit.is_empty() { (to.fit, to.focus) } else { (self.fit.clone(), self.focus) };
        Spot { fit, focus, x: to.x, y: to.y, size: to.size, crop: to.crop, ..self.clone() }
    }

    /// Another width or height around the same middle.
    pub fn with_sides(&self, w: f64, h: f64) -> Spot {
        let b = self.seen();
        self.in_box([b.x + (b.w - w) / 2.0, b.y + (b.h - h) / 2.0, w, h]).inside()
    }

    /// By hand, without the empty sides that its shape leaves.
    pub fn hug(&self, ratio: f64) -> Spot {
        let p = inside(self.whole(), ratio);
        let (x, y) = (tidy((100.0 - p.w / self.size * 100.0) / 2.0), tidy((100.0 - p.h / self.size * 100.0) / 2.0));
        let mut to = self.clone();
        for (side, least) in [x, y, x, y].into_iter().enumerate() {
            if to.crop[side] < least {
                to = to.with_cut(side, least);
            }
        }
        to
    }

    /// In another way. By hand, it stays as it is seen.
    pub fn in_way(&self, way: &str, ratio: f64) -> Spot {
        if self.fit == way {
            return self.clone();
        }
        if way.is_empty() {
            let (b, p) = (self.seen(), if self.fit == STRETCH { inside(self.seen(), ratio) } else { self.picture(ratio) });
            let size = p.w.max(p.h).min(MOST);
            let (x, y) = (p.x + (p.w - size) / 2.0, p.y + (p.h - size) / 2.0);
            let part = |v: f64| tidy((v / size * 100.0).clamp(0.0, 98.0));
            let crop = [part(b.x.max(p.x) - x), part(b.y.max(p.y) - y), part(x + size - (b.x + b.w).min(p.x + p.w)), part(y + size - (b.y + b.h).min(p.y + p.h))];
            return Spot { x: tidy(x + crop[0] * size / 100.0), y: tidy(y + crop[1] * size / 100.0), size: tidy(size), crop, fit: String::new(), focus: [0.0; 2], ..self.clone() };
        }
        let mut to = Spot { fit: way.into(), focus: [0.0; 2], ..self.clone() };
        if self.fit.is_empty() {
            let (b, p) = (self.seen(), self.picture(ratio));
            let cut = b.x > p.x + 0.1 || b.y > p.y + 0.1 || b.x + b.w < p.x + p.w - 0.1 || b.y + b.h < p.y + p.h - 0.1;
            if self.size > 100.0 {
                to = to.in_box([0.0, 0.0, 100.0, 100.0]); // it was bigger than the program
            } else if !cut {
                to = to.uncut();
            }
        }
        to
    }

    /// Each pixel of it is one of the program.
    fn natural(&self, [w, h]: [f64; 2], program: [f64; 2]) -> Spot {
        let size = (w / program[0]).max(h / program[1]) * 100.0;
        let to = Spot { fit: String::new(), focus: [0.0; 2], crop: [0.0; 4], size: tidy(size.clamp(2.0, MOST)), ..self.clone() };
        to.hug(w / h * program[1] / program[0]).centred()
    }
}

/// How it is in its place, and which part of it is seen.
pub fn fields(ui: &mut Ui, s: &State, x: &mut Spot, size: Option<[f64; 2]>) {
    let r = ratio(size);
    if let Some(i) = choice(ui, "Cómo se acomoda", &NAMES, WAYS.iter().position(|w| *w == x.fit)) {
        *x = x.in_way(WAYS[i], r).inside();
    }
    ui.label(muted(match x.fit.as_str() {
        WHOLE => "Se ve entera, sin cortar nada. Si su forma es otra, quedan espacios a los lados o arriba.",
        COVER => "Llena todo su lugar, sin espacios. Lo que no cabe queda fuera: elige qué parte se ve.",
        STRETCH => "Llena su lugar con toda la imagen. Si su forma es otra, se ve deformada.",
        _ => "Tú decides su tamaño, su lugar y su recorte. Puede ser más grande que el lienzo.",
    }));
    if x.fit == COVER {
        let (b, p) = (x.seen(), x.picture(r));
        let says = |low: &'static str, high: &'static str| {
            move |v: f64| match v {
                0.0 => "Centro".to_owned(),
                v if v < 0.0 => format!("{} % hacia {low}", short(-v)),
                v => format!("{} % hacia {high}", short(v)),
            }
        };
        if p.w > b.w + 0.05 {
            range_of(ui, "Parte que se ve, de lado", &mut x.focus[0], -100.0, 100.0, 1.0, says("la izquierda", "la derecha"));
        }
        if p.h > b.h + 0.05 {
            range_of(ui, "Parte que se ve, de alto", &mut x.focus[1], -100.0, 100.0, 1.0, says("arriba", "abajo"));
        }
        if x.focus != [0.0; 2] {
            flow(ui, |ui| {
                if Button::secondary("Ver el centro").small().clicked(ui) {
                    x.focus = [0.0; 2];
                }
            });
        }
    }
    let Some([w, h]) = size else {
        ui.label(small("Su tamaño se sabrá cuando tenga imagen."));
        return;
    };
    let [pw, ph] = program(s);
    ui.label(small(format!("Mide {w} × {h}. El lienzo mide {} × {ph}.", pw.round())));
    flow(ui, |ui| {
        if Button::secondary("Tamaño original").small().clicked(ui) {
            *x = x.natural([w, h], [pw, ph]);
        }
    });
}

/// The way of a scene that is not a mix, without opening its picture.
pub fn of_take(ui: &mut Ui, cx: &mut Cx, t: &Take) {
    let way = t.places.first().map_or(WHOLE, |p| p.fit.as_str());
    let on = WAYS[..3].iter().position(|w| *w == way);
    if let Some(i) = choice(ui, "Cómo se acomoda en la pantalla", &NAMES[..3], on) {
        let was = t.places.first().cloned().unwrap_or_default();
        let to = was.in_way(WAYS[i], ratio(size_of(cx.s, &t.id, &was, false)));
        cx.link.act(json!({ "do": "setPlaces", "id": t.id, "ids": [], "places": [to], "back": t.back }));
    }
    ui.label(small(if on.is_none() {
        "Ahora está acomodada a mano. Al elegir una, cambia al momento."
    } else {
        "«Llenar» quita los espacios y recorta lo que sobra. Cambia al momento, también al aire, y se guarda con la escena."
    }));
}

/// The way for the ones that will be added: the last that was chosen stays.
pub fn of_new(ui: &mut Ui, cx: &mut Cx) {
    let way = if cx.s.fit.is_empty() { WHOLE } else { cx.s.fit.as_str() };
    if let Some(i) = choice(ui, "Cómo se acomodan las nuevas", &NAMES[..3], WAYS[..3].iter().position(|w| *w == way)) {
        cx.link.act(json!({ "do": "fit", "how": WAYS[i] }));
    }
    ui.label(small("Para las que no tienen la forma del lienzo o son más grandes. Se recuerda para las próximas, y cada escena puede tener el suyo."));
}

/// The button of the place where it is all done by hand.
pub fn arrange_button(ui: &mut Ui, ready: bool) -> bool {
    Button::secondary("Mover y recortar").icon(Icon::Crop).enabled(ready).clicked(ui)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn close(a: Place, b: Place) -> bool {
        (a.x - b.x).abs() + (a.y - b.y).abs() + (a.w - b.w).abs() + (a.h - b.h).abs() < 0.15
    }
    const FULL: Place = Place { x: 0.0, y: 0.0, w: 100.0, h: 100.0 };
    /// A telephone held upright.
    const TALL: f64 = 1080.0 / 1920.0 * 9.0 / 16.0;

    #[test]
    fn a_way_and_back_by_hand_looks_the_same() {
        for r in [TALL, 0.75, 1.0, 2.5, 6.0] {
            for x in [Spot::default(), Spot::fill([50.0, 0.0, 50.0, 100.0]), Spot::fill([10.0, 20.0, 30.0, 25.0])] {
                for way in [WHOLE, COVER] {
                    let a = Spot { fit: way.into(), focus: if way == COVER { [-60.0, 40.0] } else { [0.0; 2] }, ..x.clone() };
                    let b = a.in_way("", r);
                    if a.picture(r).w.max(a.picture(r).h) > MOST {
                        continue;
                    }
                    assert!(close(a.picture(r), b.picture(r)), "{r} {way}: {:?} {:?}", a.picture(r), b.picture(r));
                    let seen = if way == COVER { a.seen() } else { a.picture(r) };
                    assert!(close(seen, b.seen()), "{r} {way}: {seen:?} {:?}", b.seen());
                }
            }
        }
    }

    #[test]
    fn one_that_was_bigger_or_as_it_came_fills_the_program() {
        for x in [Spot::default(), Spot::default().hug(TALL), Spot::default().natural([8000.0, 6000.0], [1920.0, 1080.0])] {
            assert!(close(x.in_way(COVER, TALL).seen(), FULL), "{x:?}");
        }
        let small = Spot { x: 10.0, y: 10.0, size: 40.0, ..Default::default() }.hug(TALL);
        assert!(close(small.in_way(COVER, TALL).seen(), Place { x: 10.0, y: 10.0, w: 40.0, h: 40.0 }));
    }

    #[test]
    fn in_its_size_it_is_bigger_than_the_program() {
        let x = Spot::default().natural([3840.0, 2160.0], [1920.0, 1080.0]);
        assert!(close(x.seen(), Place { x: -50.0, y: -50.0, w: 200.0, h: 200.0 }), "{x:?}");
        let x = Spot::default().natural([960.0, 1080.0], [1920.0, 1080.0]);
        assert!(close(x.seen(), Place { x: 25.0, y: 0.0, w: 50.0, h: 100.0 }), "{x:?}");
    }

    #[test]
    fn the_hand_chooses_which_part_is_seen() {
        let x = Spot { fit: COVER.into(), ..Default::default() };
        assert!(x.slides(TALL) && !x.slides(1.0));
        let top = x.slid(0.0, 1000.0, TALL);
        assert_eq!(top.focus, [0.0, -100.0]);
        assert!(top.picture(TALL).y.abs() < 0.01);
        let by = x.slid(0.0, 10.0, TALL);
        assert!((by.picture(TALL).y - x.picture(TALL).y - 10.0).abs() < 0.1);
        assert!(!Spot { fit: COVER.into(), ..Spot::fill([0.0, 0.0, 50.0, 100.0]) }.slides(TALL));
    }
}
