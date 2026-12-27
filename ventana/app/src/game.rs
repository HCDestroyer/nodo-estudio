//! Sports and stopwatches (as in ui/graphics/game.ts).
use crate::model::Watch;

pub struct Sport {
    pub id: &'static str,
    pub name: &'static str,
    pub periods: Vec<Period>,
    pub timed: bool,
    pub down: bool,
    pub length: i64,
    pub by: &'static [i64],
    pub extra: &'static str,
    pub adds: bool,
}

pub struct Period {
    pub short: String,
    pub name: String,
    /// Seconds at which it begins.
    pub from: i64,
}

fn p(short: &str, name: &str, from: i64) -> Period {
    Period { short: short.into(), name: name.into(), from }
}

fn many(n: i64, short: &str, name: &str) -> Vec<Period> {
    (1..=n).map(|i| p(&format!("{short}{i}"), &format!("{name} {i}"), 0)).collect()
}

pub const SPORTS: [(&str, &str); 6] =
    [("futbol", "Fútbol"), ("basquet", "Baloncesto"), ("futsal", "Fútbol sala"), ("voleibol", "Voleibol"), ("beisbol", "Béisbol"), ("otro", "Otro")];

pub fn sport(id: &str) -> Sport {
    let base = Sport { id: "futbol", name: "Fútbol", periods: Vec::new(), timed: true, down: false, length: 0, by: &[1], extra: "", adds: false };
    match id {
        "basquet" => Sport {
            id: "basquet",
            name: "Baloncesto",
            periods: vec![p("1C", "1.er cuarto", 0), p("2C", "2.º cuarto", 0), p("3C", "3.er cuarto", 0), p("4C", "4.º cuarto", 0), p("TE", "Extra", 0)],
            down: true,
            length: 600,
            by: &[1, 2, 3],
            extra: "Faltas",
            ..base
        },
        "futsal" => Sport {
            id: "futsal",
            name: "Fútbol sala",
            periods: vec![p("1T", "Primer tiempo", 0), p("2T", "Segundo tiempo", 0), p("TE", "Extra", 0)],
            down: true,
            length: 1200,
            extra: "Faltas",
            ..base
        },
        "voleibol" => Sport { id: "voleibol", name: "Voleibol", periods: many(5, "S", "Set"), timed: false, extra: "Sets", ..base },
        "beisbol" => Sport { id: "beisbol", name: "Béisbol", periods: many(12, "E", "Entrada"), timed: false, ..base },
        "otro" => Sport { id: "otro", name: "Otro", periods: many(6, "", "Parte"), by: &[1, 5], ..base },
        _ => Sport {
            periods: vec![p("1T", "Primer tiempo", 0), p("2T", "Segundo tiempo", 2700), p("TE1", "Extra 1", 5400), p("TE2", "Extra 2", 6300), p("PEN", "Penales", 0)],
            adds: true,
            ..base
        },
    }
}

/// What a stopwatch says, in seconds: one that counts down says 0 only at the very end.
pub fn reads(w: &Watch, now: i64) -> i64 {
    let ms = if w.on { w.ms + (now - w.at).max(0) } else { w.ms };
    if w.down {
        ((w.length * 1000 - ms).max(0) + 999) / 1000
    } else {
        ms / 1000
    }
}

/// Milliseconds until it says something else.
pub fn turns_in(w: &Watch, now: i64) -> Option<u64> {
    w.on.then(|| 1005 - ((w.ms + (now - w.at).max(0)) % 1000) as u64)
}

/// 90 minutes are 90:00, as in the games.
pub fn said(s: i64) -> String {
    format!("{:02}:{:02}", s / 60, s % 60)
}

/// Minutes and seconds as someone writes them: 12:30, 12.30 or 12.
pub fn typed(text: &str) -> Option<i64> {
    let t = text.trim();
    let (m, s) = t.split_once([':', '.', ',']).unwrap_or((t, "0"));
    let digits = |x: &str, most: usize| -> Option<i64> {
        let x = x.trim();
        (!x.is_empty() && x.len() <= most && x.bytes().all(|b| b.is_ascii_digit())).then(|| x.parse().ok()).flatten()
    };
    let (m, s) = (digits(m, 4)?, digits(s, 2)?);
    (s < 60).then_some(m * 60 + s)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reads_the_time() {
        let mut w = Watch { on: true, ms: 1500, at: 1000, ..Default::default() };
        assert_eq!(reads(&w, 3000), 3);
        assert_eq!(turns_in(&w, 3000), Some(505));
        w.down = true;
        w.length = 10;
        assert_eq!(reads(&w, 3000), 7);
        assert_eq!(reads(&w, 60_000), 0);
        assert_eq!(said(5400), "90:00");
    }

    #[test]
    fn understands_what_is_written() {
        assert_eq!(typed("12:30"), Some(750));
        assert_eq!(typed(" 12.5 "), Some(725));
        assert_eq!(typed("45"), Some(2700));
        assert_eq!(typed("12:75"), None);
        assert_eq!(typed("abc"), None);
    }

    #[test]
    fn every_sport_has_periods() {
        for (id, name) in SPORTS {
            let s = sport(id);
            assert_eq!((s.id, s.name), (id, name));
            assert!(!s.periods.is_empty());
        }
    }
}
