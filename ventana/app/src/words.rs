//! What the program says, in words.
use crate::model::{Check, State, Target};

/// A number as it is written in Spanish.
pub fn num(v: f64, digits: usize) -> String {
    let s = format!("{:.*}", digits, v);
    let (sign, s) = s.strip_prefix('-').map_or(("", s.as_str()), |r| ("-", r));
    let (whole, part) = s.split_once('.').unwrap_or((s, ""));
    let mut big = String::new();
    for (i, c) in whole.chars().enumerate() {
        if whole.len() > 4 && i > 0 && (whole.len() - i) % 3 == 0 {
            big.push('.');
        }
        big.push(c);
    }
    let zero = whole.chars().chain(part.chars()).all(|c| c == '0');
    format!("{}{big}{}{part}", if zero { "" } else { sign }, if part.is_empty() { "" } else { "," })
}

/// Without the zeros at the end: 0,5 and 2.
pub fn short(v: f64) -> String {
    let s = num(v, 1);
    s.strip_suffix(",0").map(str::to_owned).unwrap_or(s)
}

pub fn mbit(v: f64) -> String {
    format!("{} Mbit/s", num(v, 1))
}

/// Why something could not be done.
pub fn words_for(code: &str) -> &'static str {
    match code {
        "on air" => "Está al aire: pasa antes a otra escena.",
        "not found" => "Ya no está. Puede que lo hayan quitado o movido.",
        "full" => "Ya no caben más. Quita uno para agregar otro.",
        "too big" => "Esa imagen es demasiado grande. Redúcela y agrégala otra vez.",
        "file" => "Ese archivo no sirve o está dañado. Usa imágenes PNG, JPG, GIF o WebP y videos MP4, WebM, MOV, MKV, AVI o TS.",
        "too long" => "Dura demasiado para ir sobre la imagen: el máximo es de 10 minutos. Agrégalo como escena.",
        "moving" => "Esa imagen se mueve y como escena no se vería. Agrégala en Gráficos, donde sí se mueve.",
        "invalid" => "Falta algún dato o no es válido.",
        "cannot open" => "No se pudo abrir. Mira si otro programa lo está usando.",
        "address" => "Esa dirección no es válida. Cópiala completa: empieza con srtla://, srt://, rtmp://, udp:// u otra de las que se admiten.",
        "srtla in" => "Las señales por varias conexiones (srtla) las recibe un servidor Nodo. Pon aquí la dirección SRT o HLS con que él entrega esa señal.",
        "reel" => "Ese no es un enlace de control de ReelStore. Es el que lleva /c/ en medio.",
        "link silent" => "El otro programa no contesta. Revisa que esté abierto y la dirección.",
        "link refused" => "El otro programa no aceptó la orden. Puede que el enlace haya cambiado.",
        "empty" => "Todavía no hay nada que pasar. Agrégalo en Automático.",
        "busy" => "Ya está en uso.",
        "no ears" => "Elige primero en qué audífonos escuchar.",
        "memory" => "No hay memoria libre para tanto. Elige menos cámaras o menos segundos.",
        "no connection" => "Esta computadora no está en ninguna red.",
        "no mixer" => "El ATEM no está conectado.",
        "nodo gone" => "El panel quitó este estudio. Pide otro enlace.",
        "nodo code" => "El enlace venció o ya se usó. Pide otro en el panel.",
        "nodo silent" => "El servidor no contesta. Revisa el enlace y el internet.",
        "nodo wait" => "Demasiados intentos. Espera un minuto.",
        "nodo user" => "El usuario o la contraseña no son esos.",
        "nodo wrong" => "Ese código no es, o ya pasó su tiempo. Escribe el que se ve ahora.",
        "nodo role" => "Tu usuario no puede manejar transmisiones. Pídelo a quien administra el panel.",
        "nodo old" => "Ese servidor es de una versión anterior: conéctalo con un enlace del panel.",
        "nodo target" => "No se pudo encender: revisa que haya algún destino activo.",
        "nodo on" => "Está en vivo: apágalo antes de quitarlo.",
        "lost" => "Nodo Estudio no responde.",
        _ => "No se pudo hacer. Inténtalo otra vez.",
    }
}

fn why(code: &str) -> &'static str {
    match code {
        "password" => "El servidor no acepta la clave de la dirección.",
        "refused" => "El servidor no acepta esta señal.",
        "name" => "No se encuentra el servidor: revisa la dirección o el internet.",
        "silent" => "El servidor no contesta.",
        "cut" => "Se cortó la conexión con el servidor.",
        _ => "La señal no está llegando.",
    }
}

fn target_why(code: &str) -> &'static str {
    match code {
        "rejected" => "La plataforma no aceptó el envío: revisa su clave en el panel.",
        "unreachable" => "La plataforma no responde.",
        "dns" => "No se encuentra ese servidor.",
        "dropped" => "La plataforma cortó la conexión.",
        _ => "",
    }
}

pub struct TargetWords {
    pub text: String,
    pub short: &'static str,
    pub bad: bool,
}

/// How a destination is, in a line and in a word.
pub fn target_words(t: &Target) -> TargetWords {
    if t.off {
        return TargetWords { text: "Apagado".into(), short: "Apagado", bad: false };
    }
    let short = match t.state.as_str() {
        "busy" => "En uso por otra transmisión",
        "waiting" => "Esperando la señal",
        "connecting" => "Conectando",
        "live" => "En vivo",
        "retrying" => "Reintentando",
        _ => "Listo",
    };
    let text = if !t.error.is_empty() && t.state != "live" { format!("{short}. {}", target_why(&t.error)).trim_end().to_owned() } else { short.to_owned() };
    TargetWords { text, short, bad: t.state == "retrying" || t.state == "busy" }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Tone {
    Good,
    Warn,
    Bad,
}

/// How many minutes are left before Facebook ends the video, in the last half hour of the 8 hours it lets one be.
fn facebook_left(s: &State, since: i64, now: i64) -> Option<i64> {
    let there = match &s.nodo {
        Some(n) => n.targets.iter().any(|t| !t.off && t.platform == "facebook"),
        None => s.output.address.contains("facebook.com"),
    };
    let left = 8 * 60 - (now - since) / 60;
    (there && since > 0 && (-60..=30).contains(&left)).then_some(left)
}

/// One line that says whether something needs care, and what.
pub fn health(s: &State) -> (Tone, String) {
    let warn = |t: &str| (Tone::Warn, t.to_owned());
    let warn_of = |t: String| (Tone::Warn, t);
    if let Some(a) = &s.air {
        if a.ending {
            return (Tone::Good, "Terminando de enviar".into());
        }
        if a.broken != 0 {
            return (Tone::Bad, format!("{} Reintentando.", why(&a.why)));
        }
    }
    if s.late > 5.0 && !s.warming {
        return warn(if s.output.light {
            "Esta computadora no alcanza a dibujar todo: cierra otros programas"
        } else {
            "Esta computadora no alcanza a dibujar todo: usa el modo ligero, en Destino y ajustes"
        });
    }
    if let Some(a) = &s.air {
        if a.mbps == 0.0 {
            return warn("Conectando con el servidor");
        }
        if (a.kbps as f64) < s.output.kbps as f64 * 0.7 {
            return (Tone::Warn, format!("Internet justo: la calidad bajó a {}", mbit(a.kbps as f64 / 1000.0)));
        }
        if let Some(n) = &s.nodo {
            if !n.trouble.is_empty() && n.opening {
                return warn("El servidor no contesta: los destinos siguen cerrados");
            }
            if !n.alone && !n.targets.is_empty() && n.targets.iter().all(|t| t.off) {
                return warn("No hay ningún destino encendido");
            }
            if let Some(t) = n.targets.iter().find(|t| target_words(t).bad) {
                return (Tone::Warn, format!("{}: {}", t.name, target_words(t).short.to_lowercase()));
            }
        }
        if let Some(left) = facebook_left(s, a.since, crate::clock::now() / 1000) {
            return warn_of(if left > 0 {
                format!("Facebook corta los videos a las 8 horas: le quedan {left} min")
            } else {
                "Facebook corta los videos a las 8 horas: puede cortar en cualquier momento".into()
            });
        }
        let live = s.networks.iter().filter(|n| n.on && n.state == "live").count();
        let by = match live {
            _ if !a.many => String::new(),
            1 => " por 1 conexión".into(),
            n => format!(" por {n} conexiones"),
        };
        return (Tone::Good, format!("Todo bien: {}{by}", mbit(a.mbps)));
    }
    if s.nodo.as_ref().is_some_and(|n| n.closing) {
        return warn("Los destinos siguen abiertos: el servidor no contesta");
    }
    // The people already see something, and it is not this program: easy to believe that one is on air.
    if s.nodo.as_ref().is_some_and(|n| n.trouble.is_empty() && !matches!(n.state.as_str(), "" | "off")) {
        return warn("Los destinos están encendidos, pero tú aún no sales al aire");
    }
    if s.save_error {
        return warn("No se pueden guardar los cambios en este disco");
    }
    if s.output.address.is_empty() {
        return warn("Falta decir a dónde sale");
    }
    (Tone::Good, "Listo para salir".into())
}

fn plural(n: f64, one: &str, many: &str) -> String {
    if n == 1.0 {
        format!("1 {one}")
    } else {
        format!("{} {many}", num(n, 0))
    }
}

/// Ana, Luis y Eva.
pub fn list(names: &[&str]) -> String {
    match names {
        [] => String::new(),
        [one] => (*one).to_owned(),
        [first @ .., last] => format!("{} y {last}", first.join(", ")),
    }
}

/// Where something that a check found is put right.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Fix {
    Live,
    Output,
    Sound,
    Add,
    Windows,
}

/// What each check found, in words, and where to put it right.
pub fn check_words(c: &Check, s: &State) -> (&'static str, String, Option<Fix>) {
    let named = |id: &String| s.take(id).map(|t| t.name.as_str()).or_else(|| s.mics.iter().find(|m| m.id == *id).map(|m| m.name.as_str()));
    let names = list(&c.about.iter().filter_map(named).collect::<Vec<_>>());
    let v = c.value;
    let busy = c.state == "busy";
    let why = c.why.as_str();
    match c.id.as_str() {
        "cameras" => match why {
            "none" => ("Escenas", "Solo está la pantalla de espera.".into(), Some(Fix::Add)),
            "dark" => ("Escenas", format!("Sin imagen: {names}."), Some(Fix::Live)),
            _ => ("Escenas", format!("{} con imagen.", plural(v, "escena", "escenas")), (!why.is_empty()).then_some(Fix::Live)),
        },
        "sound" => match why {
            "none" => ("Sonido", "No hay ningún sonido encendido.".into(), Some(Fix::Sound)),
            "silent" => ("Sonido", "No se ha oído nada en los últimos segundos. Habla al micrófono y revisa otra vez.".into(), Some(Fix::Live)),
            "gone" => ("Sonido", format!("No llega el sonido de {names}. Apágalo y enciéndelo, o revisa su cable."), Some(Fix::Sound)),
            "loud" => ("Sonido", format!("Demasiado fuerte, se oirá distorsionado: {names}."), Some(Fix::Live)),
            _ => ("Sonido", "Se oye bien.".into(), None),
        },
        "server" => match why {
            _ if busy => ("Destino", "Llamando al servidor.".into(), None),
            "none" => ("Destino", "Falta elegir a dónde sale.".into(), Some(Fix::Output)),
            "address" => ("Destino", "La dirección no es válida.".into(), Some(Fix::Output)),
            "unknown" => ("Destino", "Este servidor solo contesta al salir al aire: no se puede comprobar antes.".into(), None),
            "mute" => ("Destino", "Por UDP y RTP nadie contesta: revisa en el otro equipo que llegue.".into(), None),
            _ if c.state == "bad" => ("Destino", "El servidor no contesta. Revisa la dirección y el internet.".into(), Some(Fix::Output)),
            _ => ("Destino", format!("El servidor contesta. Sale en {}p a {} cuadros.", s.output.height, s.output.fps), None),
        },
        "connections" => match why {
            _ if busy => ("Conexiones", "Midiendo cuánto dan.".into(), None),
            "none" => ("Conexiones", "No hay ninguna conexión encendida.".into(), Some(Fix::Output)),
            "tight" => ("Conexiones", format!("Dan {}, justo para la calidad elegida. Agrega otra o baja la calidad.", mbit(v)), Some(Fix::Output)),
            "unknown" => ("Conexiones", format!("{}.", plural(v, "conexión lista", "conexiones listas")), None),
            _ => ("Conexiones", format!("Dan {} entre todas: hay de sobra.", mbit(v)), None),
        },
        "platforms" => match why {
            "gone" => ("Plataformas", "El panel quitó este estudio: los destinos no se abrirán.".into(), Some(Fix::Output)),
            "silent" => ("Plataformas", "El servidor no contesta: los destinos se abrirán cuando vuelva.".into(), Some(Fix::Output)),
            "none" => ("Plataformas", "No hay ningún destino encendido.".into(), Some(Fix::Output)),
            "alone" => ("Plataformas", "Los destinos se encienden desde el panel.".into(), None),
            _ => {
                let title = s.nodo.as_ref().map_or("", |n| if n.title.is_empty() { &n.name } else { &n.title });
                ("Plataformas", format!("Se abre{} {}: «{title}».", if v == 1.0 { "" } else { "n" }, plural(v, "destino", "destinos")), None)
            }
        },
        "mixer" => ("Sonido del ATEM", "Todas sus entradas están apagadas: no manda ningún sonido. Enciéndelas en «Sonido», dentro de sus cámaras.".into(), Some(Fix::Live)),
        "power" => ("Batería", format!("Está sin cargador, al {} %. Conéctalo antes de salir.", num(v, 0)), Some(Fix::Windows)),
        "updates" => ("Windows", "Tiene una actualización esperando reiniciar. Reinicia antes del programa, o pausa las actualizaciones.".into(), Some(Fix::Windows)),
        "data" => {
            let names: Vec<&str> = c.about.iter().map(|id| s.networks.iter().find(|n| n.id == *id).map_or(id.as_str(), |n| n.name.as_str())).collect();
            ("Datos", format!("Windows puede usar {} para descargar actualizaciones. Enciende «Conexión de uso medido» en sus propiedades.", list(&names)), Some(Fix::Windows))
        }
        "card" => match why {
            "processor" => ("Tarjeta de video", "No hay una que comprima video: lo hará el procesador.".into(), None),
            "busy" => ("Tarjeta de video", "Está muy ocupada. Cierra otros programas o usa 720p.".into(), None),
            _ => ("Tarjeta de video", "Lista y con margen.".into(), None),
        },
        _ => match why {
            "off" => ("Grabación", "No se grabará al salir al aire.".into(), Some(Fix::Output)),
            "full" => ("Grabación", "El disco está lleno: no se podrá grabar.".into(), Some(Fix::Output)),
            _ => ("Grabación", format!("Caben unas {} horas más.", num(v, 1)), (why == "tight").then_some(Fix::Output)),
        },
    }
}

/// What was left to tell when the program was opened.
pub fn notice(code: &str) -> Option<&'static str> {
    Some(match code {
        "back" => "Nodo Estudio se cerró de golpe y ya volvió donde estaba. Revisa que todo se vea bien.",
        "back failed" => "Nodo Estudio se cerró de golpe y no pudo volver al aire. Revisa a dónde sale y toca «Salir al aire».",
        "settings" => "El archivo de ajustes estaba dañado. Se recuperó la última copia: revisa que las escenas, los gráficos y la salida estén como los dejaste.",
        "settings lost" => "El archivo de ajustes estaba dañado y no había copia. El estudio empezó de cero; el archivo dañado se guardó aparte.",
        "recording" => "La grabación se detuvo o no pudo empezar. Revisa que haya espacio en el disco y que la carpeta exista.",
        _ => return None,
    })
}

/// Words as they are looked for: without accents or capitals.
pub fn plain(s: &str) -> String {
    s.to_lowercase()
        .chars()
        .map(|c| match c {
            'á' | 'à' | 'ä' | 'â' | 'ã' => 'a',
            'é' | 'è' | 'ë' | 'ê' => 'e',
            'í' | 'ì' | 'ï' | 'î' => 'i',
            'ó' | 'ò' | 'ö' | 'ô' | 'õ' => 'o',
            'ú' | 'ù' | 'ü' | 'û' => 'u',
            'ñ' => 'n',
            'ç' => 'c',
            c => c,
        })
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn writes_numbers_in_spanish() {
        assert_eq!(num(1234.5, 1), "1234,5");
        assert_eq!(num(12345.0, 0), "12.345");
        assert_eq!(num(-0.04, 1), "0,0");
        assert_eq!(short(2.0), "2");
        assert_eq!(short(0.5), "0,5");
    }

    #[test]
    fn joins_names() {
        assert_eq!(list(&["Ana", "Luis", "Eva"]), "Ana, Luis y Eva");
        assert_eq!(list(&["Ana"]), "Ana");
        assert_eq!(plain("Cámara ÑÚ"), "camara nu");
    }

    #[test]
    fn tells_before_facebook_ends_the_video() {
        let mut s = State::default();
        s.output.address = "rtmps://live-api-s.facebook.com:443/rtmp/x".into();
        assert_eq!(facebook_left(&s, 1000, 1000 + 7 * 3600), None);
        assert_eq!(facebook_left(&s, 1000, 1000 + 7 * 3600 + 45 * 60), Some(15));
        assert_eq!(facebook_left(&s, 1000, 1000 + 8 * 3600 + 60), Some(-1));
        s.nodo = Some(crate::model::Nodo { targets: vec![Target { platform: "facebook".into(), off: true, ..Default::default() }], ..Default::default() });
        assert_eq!(facebook_left(&s, 1000, 1000 + 8 * 3600), None);
        s.nodo.as_mut().unwrap().state = "live".into();
        assert_eq!(health(&s).1, "Los destinos están encendidos, pero tú aún no sales al aire");
    }

    #[test]
    fn tells_what_needs_care() {
        let mut s = State::default();
        assert_eq!(health(&s), (Tone::Warn, "Falta decir a dónde sale".into()));
        s.output.address = "rtmp://10.0.0.1/live".into();
        assert_eq!(health(&s).0, Tone::Good);
        s.output.kbps = 6000;
        s.air = Some(crate::model::Air { mbps: 6.2, kbps: 6000, ..Default::default() });
        assert_eq!(health(&s), (Tone::Good, "Todo bien: 6,2 Mbit/s".into()));
        s.air.as_mut().unwrap().kbps = 3000;
        assert_eq!(health(&s).1, "Internet justo: la calidad bajó a 3,0 Mbit/s");
        s.air.as_mut().unwrap().broken = 5;
        s.air.as_mut().unwrap().why = "password".into();
        assert_eq!(health(&s), (Tone::Bad, "El servidor no acepta la clave de la dirección. Reintentando.".into()));
    }
}
