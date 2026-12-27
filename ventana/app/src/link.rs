//! The other end: the studio, that is the program that opened this one. One line of JSON each way.
use std::collections::HashMap;
use std::io::{BufRead, Write};
use std::sync::mpsc::Sender;

use egui::{pos2, vec2, Color32, ColorImage, Rect};
use serde_json::{json, Value};

use crate::app::App;
use crate::model::State;
use crate::shared::{Sheets, CELL, COLS, LARGE, ROWS};

pub type Levels = HashMap<String, f32>;

/// What was asked to be drawn, and where the graphic is in it.
pub struct Drawn {
    pub n: u64,
    pub place: Option<Rect>,
    pub picture: ColorImage,
}

/// What comes from the studio.
pub enum News {
    State(Box<State>),
    Levels(Levels),
    Sheet(ColorImage),
    Drawn(Drawn),
    Answer(u64, Result<Value, String>),
    /// The engine is open. `page` is whether there is a page for a browser.
    Open {
        page: bool,
        media: String,
    },
    Fail {
        text: String,
        detail: String,
    },
    Quit,
    /// Nobody is at the other end any more.
    Lost,
}

/// Reads the lines until there are no more. It is run on a thread of its own.
pub fn listen(from: impl BufRead, to: &Sender<News>, wake: impl Fn()) {
    let mut sheets = [None, None];
    for line in from.lines() {
        let Ok(line) = line else { break };
        for n in read(&line, &mut sheets) {
            if to.send(n).is_err() {
                return;
            }
        }
        wake();
    }
    let _ = to.send(News::Lost);
    wake();
}

fn read(line: &str, [small, large]: &mut [Option<Sheets>; 2]) -> Vec<News> {
    let Ok(Value::Object(mut m)) = serde_json::from_str::<Value>(line) else { return Vec::new() };
    let mut out = Vec::new();
    if let Some(n) = m.get("ask").and_then(Value::as_u64) {
        let r = match m.get("error").and_then(Value::as_str) {
            Some(e) => Err(e.to_owned()),
            None => Ok(m.remove("ok").unwrap_or(Value::Null)),
        };
        out.push(News::Answer(n, r));
    }
    if let Some(name) = m.get("sheets").and_then(Value::as_str) {
        *small = Sheets::open(name, [CELL[0] * COLS, CELL[1] * ROWS]);
        *large = m.get("large").and_then(Value::as_str).and_then(|n| Sheets::open(n, LARGE));
        out.push(News::Open { page: m.get("page").and_then(Value::as_bool).unwrap_or(false), media: m.get("media").and_then(Value::as_str).unwrap_or_default().to_owned() });
    }
    if let Some(s) = m.remove("state") {
        match serde_json::from_value(s) {
            Ok(s) => out.push(News::State(Box::new(s))),
            Err(e) => eprintln!("state: {e}"),
        }
    }
    if let Some(l) = m.remove("levels") {
        out.push(News::Levels(serde_json::from_value(l).unwrap_or_default()));
    }
    if m.contains_key("sheet") {
        out.extend(small.as_ref().and_then(|s| s.read(false)).map(News::Sheet));
    }
    if let Some(d) = m.get("drawn") {
        let n = d.get("n").and_then(Value::as_u64).unwrap_or_default();
        let place: Vec<f32> = d.get("box").and_then(|b| serde_json::from_value(b.clone()).ok()).unwrap_or_default();
        let place = place.as_array().map(|[x, y, w, h]| Rect::from_min_size(pos2(x / 100.0, y / 100.0), vec2(w / 100.0, h / 100.0)));
        out.extend(large.as_ref().and_then(|s| s.read(true)).map(|picture| News::Drawn(Drawn { n, place, picture })));
    }
    if let Some(f) = m.get("fail") {
        let word = |k: &str| f.get(k).and_then(Value::as_str).unwrap_or_default().to_owned();
        out.push(News::Fail { text: word("text"), detail: word("detail") });
    }
    if m.contains_key("quit") {
        out.push(News::Quit);
    }
    out
}

/// What is done with an answer.
type After = Box<dyn FnOnce(&mut App, Result<Value, String>)>;

struct Waiting {
    what: String,
    after: Option<After>,
}

/// What is asked to the studio, and what is still waiting for an answer.
pub struct Link {
    out: Box<dyn Write>,
    n: u64,
    waiting: HashMap<u64, Waiting>,
}

impl Link {
    pub fn new(out: Box<dyn Write>) -> Self {
        Link { out, n: 0, waiting: HashMap::new() }
    }

    /// The number of the last thing that was asked for.
    pub fn last(&self) -> u64 {
        self.n
    }

    /// Says something that has no answer.
    pub fn tell(&mut self, v: &Value) {
        let _ = writeln!(self.out, "{v}").and_then(|()| self.out.flush());
    }

    fn send(&mut self, mut v: Value, after: Option<After>) {
        self.n += 1;
        let what = v.get("do").or(v.get("get")).and_then(Value::as_str).unwrap_or_default().to_owned();
        v["ask"] = json!(self.n);
        self.waiting.insert(self.n, Waiting { what, after });
        self.tell(&v);
    }

    /// Asks for something. If it cannot be, it is said in words.
    pub fn act(&mut self, v: Value) {
        self.send(v, None);
    }

    /// The same, and goes on once it is done.
    pub fn then(&mut self, v: Value, after: impl FnOnce(&mut App, Value) + 'static) {
        self.send(
            v,
            Some(Box::new(|app, r| match r {
                Ok(v) => after(app, v),
                Err(e) => app.say(&e),
            })),
        );
    }

    /// The same, whatever the answer is.
    pub fn answer(&mut self, v: Value, after: impl FnOnce(&mut App, Result<Value, String>) + 'static) {
        self.send(v, Some(Box::new(after)));
    }

    /// Whether something like that was asked and there is no answer yet.
    pub fn busy(&self, what: &str) -> bool {
        self.waiting.values().any(|w| w.what == what)
    }

    pub(crate) fn take(&mut self, n: u64) -> Option<After> {
        let w = self.waiting.remove(&n)?;
        Some(w.after.unwrap_or_else(|| {
            Box::new(|app, r| {
                if let Err(e) = r {
                    app.say(&e)
                }
            })
        }))
    }
}

/// The picture of bytes as they come from the card, already multiplied by what is see-through in them.
pub fn picture(w: usize, h: usize, bytes: &[u8], glass: bool) -> ColorImage {
    let pixels = bytes.as_chunks::<4>().0.iter().take(w * h).map(|p| Color32::from_rgba_premultiplied(p[0], p[1], p[2], if glass { p[3] } else { 255 })).collect();
    ColorImage::new([w, h], pixels)
}
