//! The kinds of graphics, their looks and the designs to begin with (as in ui/graphics/styles.ts and designs.ts).
use std::sync::atomic::{AtomicU64, Ordering};

use crate::clock::now;
use crate::game::sport;
use crate::model::{Graphic, Layer, Score, State, Team, Watch};

pub const KINDS: [(&str, &str, &str); 10] = [
    ("lower", "Tercio inferior", "Un nombre y quién es"),
    ("logo", "Logo", "Una imagen o una animación"),
    ("ads", "Publicidad", "Imágenes y videos, uno tras otro"),
    ("ticker", "Texto que corre", "Avisos de lado a lado"),
    ("score", "Marcador", "Equipos, puntos, tiempo y periodo"),
    ("timer", "Cronómetro", "Cuenta el tiempo, o lo que falta"),
    ("words", "Letras y textos", "Canciones, versículos o preguntas, página por página"),
    ("clock", "Reloj", "La hora"),
    ("web", "Página web", "Un marcador o avisos con fondo transparente"),
    ("canvas", "Diseño por capas", "Publicidad en L y otras formas"),
];

pub const MOTIONS: [(&str, &str); 5] = [("fade", "Fundido"), ("slide-left", "De lado"), ("slide-up", "Desde abajo"), ("zoom", "Acercar"), ("none", "Sin efecto")];
pub const FONTS: [(&str, &str); 3] = [("modern", "Moderna"), ("narrow", "Estrecha"), ("serif", "Clásica")];
const BOXES: [(&str, &str); 3] = [("caja", "Caja"), ("color", "Color"), ("libre", "Libre")];

/// The looks of a kind. Each one is a class of graphics.css.
pub fn styles(kind: &str) -> &'static [(&'static str, &'static str)] {
    match kind {
        "lower" => &[
            ("barra", "Barra"),
            ("bloque", "Bloque"),
            ("limpio", "Limpio"),
            ("pildora", "Píldora"),
            ("noticia", "Noticia"),
            ("marco", "Marco"),
            ("doble", "Doble"),
            ("tarjeta", "Tarjeta"),
            ("corte", "Corte"),
            ("centro", "Centro"),
        ],
        "ticker" => &[("franja", "Franja"), ("linea", "Línea")],
        "score" => &[("barra", "Barra"), ("pila", "Dos líneas"), ("final", "Resultado")],
        "words" => &[("franja", "Franja"), ("limpio", "Limpio"), ("pantalla", "Pantalla completa")],
        "timer" | "clock" => &BOXES,
        _ => &[],
    }
}

pub fn kind_name(kind: &str) -> &'static str {
    KINDS.iter().find(|k| k.0 == kind).map_or("", |k| k.1)
}

pub fn watch_of(id: &str) -> Watch {
    let s = sport(id);
    Watch { down: s.down, length: s.length, ..Default::default() }
}

fn first_score() -> Score {
    let team = |color: &str| Team { color: color.into(), ..Default::default() };
    Score { sport: "futbol".into(), home: team("#1f6feb"), away: team("#e5383b"), timed: true, ad_every: 5, ..Default::default() }
}

/// A new one, placed where its kind usually goes.
pub fn fresh(kind: &str, style: Option<&str>) -> Graphic {
    let style = style.or(styles(kind).first().map(|s| s.0)).unwrap_or_default();
    let mut g = Graphic {
        name: kind_name(kind).into(),
        kind: kind.into(),
        style: style.into(),
        color: "#b8ff3d".into(),
        font: "modern".into(),
        x: 5.0,
        y: 90.0,
        size: 100,
        motion: "fade".into(),
        ..Default::default()
    };
    let mut at = |x: f64, y: f64, size: i64| (g.x, g.y, g.size) = (x, y, size);
    match kind {
        "lower" => {
            at(if style == "centro" { 50.0 } else { 5.0 }, 90.0, 100);
            g.name.clear();
            g.motion = "slide-left".into();
        }
        "logo" => at(4.0, 6.0, 14),
        "ads" => at(96.0, 88.0, 34),
        "ticker" => {
            at(50.0, 100.0, 100);
            g.motion = "slide-up".into();
        }
        "clock" => at(96.0, 6.0, 100),
        "score" => {
            at(4.0, 6.0, 100);
            g.name.clear();
            g.motion = "slide-left".into();
            g.score = Some(first_score());
            g.watch = Some(watch_of("futbol"));
        }
        "words" => at(50.0, if style == "pantalla" { 50.0 } else { 92.0 }, 130),
        "timer" => {
            at(50.0, 50.0, 150);
            g.watch = Some(Watch { down: true, length: 300, ..Default::default() });
        }
        "canvas" => at(50.0, 50.0, 100),
        _ => {
            at(50.0, 50.0, 100);
            g.motion = "none".into();
        }
    }
    g
}

/// Two lower thirds that want the same place: only one is seen (as in estudio/graphics.go).
pub fn covers(a: &Graphic, b: &Graphic) -> bool {
    a.id != b.id && a.kind == "lower" && b.kind == "lower" && (a.x - b.x).abs() < 15.0 && (a.y - b.y).abs() < 15.0
}

/// With words to be seen in the library when it has none.
pub fn sample(g: &Graphic) -> Graphic {
    let mut g = g.clone();
    match g.kind.as_str() {
        "lower" => {
            if g.subtitle.is_empty() && g.title.is_empty() {
                g.subtitle = "Conductora".into();
            }
            if g.title.is_empty() {
                g.title = "Lucía Marroquín".into();
            }
        }
        "words" if g.pages.is_empty() => (g.pages, g.page) = (vec!["Aquí van los versos\nde tu canción".into()], 0),
        "ticker" if g.title.is_empty() => g.title = "Escribe aquí tus avisos".into(),
        _ => {}
    }
    g
}

/// With the name of the scene that is on air, when it follows it.
pub fn followed(g: &Graphic, s: &State) -> Graphic {
    let mut g = g.clone();
    if g.follow {
        let t = s.take(&s.program);
        g.title = t.map(|t| t.title.clone()).unwrap_or_default();
        g.subtitle = t.map(|t| t.subtitle.clone()).unwrap_or_default();
    }
    g
}

/// Another one like it, that is not tied to the first.
pub fn copy_of(g: &Graphic) -> Graphic {
    Graphic { id: String::new(), on: false, ..g.clone() }
}

const LAYERS: [(&str, &str); 5] = [("program", "Tu programa"), ("box", "Fondo"), ("media", "Imágenes y videos"), ("text", "Texto"), ("qr", "Código QR")];

pub fn layer_kind(kind: &str) -> &'static str {
    LAYERS.iter().find(|k| k.0 == kind).map_or("", |k| k.1)
}

pub fn layer_name(l: &Layer) -> &str {
    match l.name.as_str() {
        "" if l.kind == "text" && !l.text.is_empty() => &l.text,
        "" => layer_kind(&l.kind),
        n => n,
    }
}

/// A name that no other has.
pub fn new_id() -> String {
    static COUNT: AtomicU64 = AtomicU64::new(0);
    format!("{:x}{:x}", now(), COUNT.fetch_add(1, Ordering::Relaxed))
}

pub fn new_layer(kind: &str) -> Layer {
    Layer {
        id: new_id(),
        kind: kind.into(),
        x: 35.0,
        y: 35.0,
        w: 30.0,
        h: 30.0,
        opacity: 100,
        color: if kind == "box" { "#12141a" } else { "#ffffff" }.into(),
        fit: "contain".into(),
        text: if kind == "text" { "Tu texto".into() } else { String::new() },
        font: "modern".into(),
        bold: true,
        align: "center".into(),
        size: 6.0,
        ..Default::default()
    }
}

fn at(kind: &str, x: f64, y: f64, w: f64, h: f64) -> Layer {
    Layer { x, y, w, h, ..new_layer(kind) }
}

fn back() -> Layer {
    Layer { name: "Fondo".into(), ..at("box", 0.0, 0.0, 100.0, 100.0) }
}

/// A place for a picture, that is filled with it.
fn art(name: &str, x: f64, y: f64, w: f64, h: f64) -> Layer {
    Layer { name: name.into(), fit: "cover".into(), ..at("media", x, y, w, h) }
}

/// A place where the whole picture is seen.
fn whole(name: &str, x: f64, y: f64, w: f64, h: f64) -> Layer {
    Layer { fit: "contain".into(), ..art(name, x, y, w, h) }
}

pub const DESIGNS: [(&str, &str, &str); 11] = [
    ("l", "Publicidad en L", "Tu programa arriba y el anuncio a un lado y abajo"),
    ("l-left", "L a la izquierda", "La misma, con el anuncio al otro lado"),
    ("l-art", "L con un solo arte", "Una imagen de 1920 × 1080: tu programa tapa su parte"),
    ("frame", "Marco completo", "El anuncio rodea a tu programa"),
    ("two", "Dos a la vez", "El anuncio grande y tu programa al lado"),
    ("corner", "Tu programa en la esquina", "El anuncio ocupa todo y sigues a la vista"),
    ("strip", "Franja inferior", "Sobre la imagen, sin encogerla"),
    ("side", "Franja lateral", "Una columna sobre la imagen"),
    ("full", "Pantalla completa", "Tapa la imagen; tu sonido sigue"),
    ("sponsor", "Presentado por", "Una tarjeta con el logo de quien patrocina"),
    ("blank", "En blanco", "Empieza de cero, capa por capa"),
];

/// A ready-made one. Each number can be changed later in the editor.
pub fn design(id: &str) -> Graphic {
    let text = |text: &str, l: Layer| Layer { text: text.into(), ..l };
    let (layers, seconds) = match id {
        "l" => (vec![back(), art("Lado", 78.0, 0.0, 22.0, 78.0), art("Abajo", 0.0, 78.0, 100.0, 22.0), at("program", 0.0, 0.0, 78.0, 78.0)], 0),
        "l-left" => (vec![back(), art("Lado", 0.0, 0.0, 22.0, 78.0), art("Abajo", 0.0, 78.0, 100.0, 22.0), at("program", 22.0, 0.0, 78.0, 78.0)], 0),
        "l-art" => (vec![art("Arte completo", 0.0, 0.0, 100.0, 100.0), at("program", 0.0, 0.0, 80.0, 80.0)], 0),
        "frame" => (vec![art("Marco", 0.0, 0.0, 100.0, 100.0), at("program", 10.0, 7.0, 80.0, 80.0)], 0),
        "two" => (vec![back(), whole("Anuncio", 3.0, 22.0, 45.5, 56.0), at("program", 51.5, 27.25, 45.5, 45.5)], 0),
        "corner" => (vec![art("Anuncio", 0.0, 0.0, 100.0, 100.0), at("program", 69.0, 66.0, 28.0, 28.0)], 0),
        "strip" => (
            vec![
                Layer { name: "Franja".into(), ..at("box", 0.0, 84.0, 100.0, 16.0) },
                whole("Logo", 3.0, 86.0, 14.0, 12.0),
                text("Tu mensaje aquí", Layer { align: "left".into(), size: 5.5, ..at("text", 19.0, 85.0, 62.0, 14.0) }),
                text("https://", at("qr", 89.5, 85.5, 7.3, 13.0)),
            ],
            0,
        ),
        "side" => (vec![art("Columna", 76.0, 0.0, 24.0, 100.0)], 0),
        "full" => (vec![art("Anuncio", 0.0, 0.0, 100.0, 100.0)], 20),
        "sponsor" => (
            vec![
                Layer { name: "Tarjeta".into(), color: "#ffffff".into(), radius: 2.0, ..at("box", 34.0, 62.0, 32.0, 28.0) },
                text("Presentado por", Layer { color: "#3a4049".into(), size: 3.4, bold: false, ..at("text", 36.0, 64.0, 28.0, 6.0) }),
                whole("Logo", 38.0, 71.0, 24.0, 16.0),
            ],
            10,
        ),
        _ => (vec![Layer { size: 9.0, ..at("text", 25.0, 40.0, 50.0, 20.0) }], 0),
    };
    let name = DESIGNS.iter().find(|d| d.0 == id && id != "blank").map_or("", |d| d.1);
    Graphic { name: name.into(), seconds, layers, ..fresh("canvas", None) }
}
