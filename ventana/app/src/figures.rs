//! The numbers of the bar: the computer, this program and what it sends, each one with its own.
use reelstore_ui::Icon;

use crate::clock::clock;
use crate::model::{Network, State, Stats};
use crate::words::{mbit, num, Tone};

/// The bar has only the brief ones and those that go wrong; the rest come out with the mouse or a click.
pub struct Figure {
    pub icon: Icon,
    pub name: String,
    pub value: String,
    pub more: String,
    pub tone: Tone,
    pub brief: bool,
}

pub struct Group {
    pub name: &'static str,
    pub short: &'static str,
    pub figures: Vec<Figure>,
}

fn level(v: f64, warn: f64, bad: f64) -> Tone {
    if v >= bad {
        Tone::Bad
    } else if v >= warn {
        Tone::Warn
    } else {
        Tone::Good
    }
}

fn percent(v: f64) -> String {
    format!("{} %", num(v, 0))
}

fn gigas(mb: f64) -> String {
    if mb < 1000.0 {
        format!("{} MB", num(mb, 0))
    } else {
        format!("{} GB", num(mb / 1024.0, 1))
    }
}

fn fig(icon: Icon, name: &str, value: String) -> Figure {
    Figure { icon, name: name.to_owned(), value, more: String::new(), tone: Tone::Good, brief: false }
}

impl Figure {
    fn brief(mut self) -> Self {
        self.brief = true;
        self
    }

    fn tone(mut self, tone: Tone) -> Self {
        self.tone = tone;
        self
    }

    fn more(mut self, more: impl Into<String>) -> Self {
        self.more = more.into();
        self
    }
}

pub fn groups(s: &State, n: Option<&Stats>, now: i64) -> [Group; 3] {
    let none = || "–".to_owned();
    let ready = n.filter(|n| n.ready);
    let (all, own) = (ready.map(|n| n.machine.all), ready.map(|n| n.machine.own));
    let total = n.map_or(0.0, |n| n.machine.total_mb).max(1.0);

    let mut pc = vec![
        fig(Icon::Cpu, "Procesador", all.map_or_else(none, |u| percent(u.cpu))).tone(all.map_or(Tone::Good, |u| level(u.cpu, 80.0, 93.0))).brief(),
        fig(Icon::MemoryStick, "Memoria", all.map_or_else(none, |u| percent(u.mb * 100.0 / total)))
            .more(all.map_or(String::new(), |u| format!("{} de {} GB", num(u.mb / 1024.0, 1), num(total / 1024.0, 0))))
            .tone(all.map_or(Tone::Good, |u| level(u.mb * 100.0 / total, 88.0, 95.0)))
            .brief(),
    ];
    if let Some(u) = all.filter(|u| u.gpu >= 0.0) {
        pc.push(fig(Icon::Gpu, "Tarjeta de video", percent(u.gpu)).tone(if s.late > 0.0 { level(u.gpu, 85.0, 95.0) } else { Tone::Good }).brief());
    }
    let left = n.filter(|n| n.rec_left >= 0.0).map_or(String::new(), |n| {
        if n.rec_left < 1.0 {
            "Alcanza para menos de 1 h de grabación".into()
        } else {
            format!("Alcanza para {} h de grabación", num(n.rec_left, 0))
        }
    });
    pc.push(fig(Icon::HardDrive, "Disco libre", format!("{} GB", num(s.free_gb, 0))).more(left).tone(if s.free_gb < 2.0 {
        Tone::Bad
    } else if s.free_gb < 10.0 {
        Tone::Warn
    } else {
        Tone::Good
    }));

    let mut app =
        vec![fig(Icon::Cpu, "Procesador", own.map_or_else(none, |u| percent(u.cpu))).brief(), fig(Icon::MemoryStick, "Memoria", own.map_or_else(none, |u| gigas(u.mb))).brief()];
    if let Some(u) = own.filter(|u| u.gpu >= 0.0) {
        app.push(fig(Icon::Gpu, "Tarjeta de video", percent(u.gpu)));
    }
    let (fps, want) = (n.map_or(0.0, |n| n.fps), s.output.fps as f64);
    let slow = if fps == 0.0 || s.restart {
        Tone::Good
    } else if fps < want * 0.8 {
        Tone::Bad
    } else if fps < want * 0.95 {
        Tone::Warn
    } else {
        Tone::Good
    };
    app.push(fig(Icon::Film, "Cuadros por segundo", if fps > 0.0 { num(fps, 0) } else { none() }).more(format!("De {}", s.output.fps)).tone(slow).brief());
    app.push(fig(Icon::Hourglass, "Cuadros atrasados", percent_1(s.late)).more("Los que no se dibujaron a tiempo").tone(level(s.late, 1.0, 5.0)));

    let mut air = Vec::new();
    if let Some(a) = &s.air {
        let lost = n.map_or(0.0, |n| n.lost_pct);
        air.push(fig(Icon::Radio, "Al aire", clock(now as f64 / 1000.0 - a.since as f64)).brief());
        air.push(
            fig(Icon::Upload, "Envía", if a.broken != 0 { "nada".into() } else { mbit(a.mbps) })
                .more(if a.kbps > 0 { format!("Imagen a {}", mbit(a.kbps as f64 / 1000.0)) } else { String::new() })
                .tone(if a.broken != 0 { Tone::Bad } else { Tone::Good })
                .brief(),
        );
        air.push(fig(Icon::PackageX, "Perdido", percent_1(lost)).tone(level(lost, 0.5, 3.0)).brief());
        if a.many {
            // By several connections (srtla): each one with its own numbers.
            let used: Vec<&Network> = s.networks.iter().filter(|x| x.on).collect();
            let live = used.iter().filter(|x| x.state == "live").count();
            air.push(fig(Icon::Network, "Conexiones enviando", format!("{live} de {}", used.len())).tone(if live > 0 { Tone::Good } else { Tone::Bad }));
            air.push(fig(Icon::Timer, "Espera por falta de internet", format!("{} s", num(a.behind_sec, 1))).tone(level(a.behind_sec, 0.5, 1.5)));
            for (i, x) in used.iter().enumerate() {
                let mut f = connection(x);
                f.brief = i < 4;
                air.push(f);
            }
        }
    }
    if let Some(r) = &s.recording {
        air.push(
            fig(Icon::CircleDot, "Grabación", clock(now as f64 / 1000.0 - r.since as f64)).more(n.filter(|n| n.rec_mb >= 1.0).map_or(String::new(), |n| gigas(n.rec_mb))).brief(),
        );
    }
    if air.is_empty() {
        air.push(fig(Icon::CirclePause, "Estado", "Fuera del aire".into()).brief());
    }
    [
        Group { name: "Computadora", short: "PC", figures: pc },
        Group { name: "Nodo Estudio", short: "App", figures: app },
        Group { name: "Transmisión", short: "Aire", figures: air },
    ]
}

fn percent_1(v: f64) -> String {
    format!("{} %", num(v, 1))
}

/// How a connection goes. One that is ready and sends nothing is waiting for its turn: that is no fault.
fn connection(x: &Network) -> Figure {
    let icon = match x.kind.as_str() {
        "wifi" => Icon::Wifi,
        "mobile" => Icon::Smartphone,
        _ => Icon::Cable,
    };
    let f = |value: String| fig(icon, &x.name, value);
    match x.state.as_str() {
        "live" => f(mbit(x.mbps))
            .more(format!("{} % de la señal, demora {} ms, pierde {} %, lleva {}", num(x.share, 0), num(x.rtt_ms, 0), num(x.loss, 1), gigas(x.mb)))
            .tone(level(x.loss, 3.0, 10.0)),
        "idle" => f("en reserva".into()).more(if x.rtt_ms > 0.0 { format!("Demora {} ms", num(x.rtt_ms, 0)) } else { String::new() }),
        "connecting" => f("conectando".into()),
        _ => f("sin respuesta".into()).tone(Tone::Bad),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::{Air, Machine, Use};

    #[test]
    fn each_part_has_its_own() {
        let mut s = State { free_gb: 5.0, ..Default::default() };
        s.output.fps = 30;
        let n = Stats {
            ready: true,
            fps: 20.0,
            machine: Machine { all: Use { cpu: 95.0, mb: 8192.0, gpu: -1.0, encode: 0.0 }, own: Use { cpu: 4.0, mb: 1500.0, gpu: 3.0, encode: 0.0 }, total_mb: 16384.0 },
            ..Default::default()
        };
        let g = groups(&s, Some(&n), 0);
        assert_eq!(g[0].figures[0].value, "95 %");
        assert_eq!(g[0].figures[0].tone, Tone::Bad);
        assert_eq!(g[0].figures[1].more, "8,0 de 16 GB");
        assert_eq!(g[0].figures.last().unwrap().tone, Tone::Warn);
        assert!(g[1].figures.iter().any(|f| f.name == "Cuadros por segundo" && f.tone == Tone::Bad));
        assert_eq!(g[2].figures[0].value, "Fuera del aire");

        s.air = Some(Air { since: 10, mbps: 4.0, many: true, ..Default::default() });
        s.networks = vec![
            Network { name: "Wi-Fi".into(), kind: "wifi".into(), on: true, state: "live".into(), mbps: 4.0, share: 100.0, ..Default::default() },
            Network { on: false, ..Default::default() },
        ];
        let g = groups(&s, None, 75_000);
        assert_eq!(g[2].figures[0].value, "01:05");
        assert!(g[2].figures.iter().any(|f| f.value == "1 de 1"));
    }
}
