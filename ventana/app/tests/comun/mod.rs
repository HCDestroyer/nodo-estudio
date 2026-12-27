//! The window without a window: what the studio says goes in by the same lines as always, and what the window asks for is looked at.
//! With `FOTOS=folder` each screen is also left there as a picture; then use `-- --test-threads 1`, for they share the graphics card.
#![allow(dead_code)]
use std::io::{Cursor, Write};
use std::sync::mpsc::{channel, Sender};
use std::sync::{Arc, Mutex};

use egui::{vec2, Color32, ColorImage, Role};
use egui_kittest::kittest::Queryable;
use egui_kittest::Harness;
use serde_json::{json, Value};
use ventana::app::{dress, App};
use ventana::link::{listen, Link, News};

#[derive(Clone, Default)]
struct Said(Arc<Mutex<Vec<u8>>>);

impl Write for Said {
    fn write(&mut self, b: &[u8]) -> std::io::Result<usize> {
        self.0.lock().unwrap().extend_from_slice(b);
        Ok(b.len())
    }
    fn flush(&mut self) -> std::io::Result<()> {
        Ok(())
    }
}

pub struct Studio {
    pub h: Harness<'static, App>,
    said: Said,
    pub to: Sender<News>,
    pub state: Value,
}

impl Studio {
    pub fn open(wide: f32, tall: f32, change: impl FnOnce(&mut Value)) -> Self {
        let mut state: Value = serde_json::from_str(include_str!("../estado.json")).unwrap();
        change(&mut state);
        let said = Said::default();
        let (to, from) = channel();
        let app = App::new(Link::new(Box::new(said.clone())), from);
        let mut dressed = false;
        let h = Harness::builder().with_size(vec2(wide, tall)).with_step_dt(0.1).with_max_steps(4).build_ui_state(
            move |ui, app: &mut App| {
                if !dressed {
                    dressed = true;
                    dress(ui.ctx());
                    ui.ctx().request_repaint();
                    return;
                }
                app.turn(ui.ctx());
                app.screen(ui, false);
            },
            app,
        );
        let mut s = Studio { h, said, to, state };
        s.tell(&json!({ "sheets": "", "page": true }));
        let state = s.state.clone();
        s.tell(&json!({ "state": state, "levels": { "mic1": -9.5, "mic2": -30, "cam1": -22, "video": -70 } }));
        s.to.send(News::Sheet(pictures(8))).unwrap();
        s.turn(4);
        s
    }

    pub fn tell(&mut self, v: &Value) {
        let (to, from) = channel();
        listen(Cursor::new(format!("{v}\n")), &to, || ());
        for n in from.try_iter().filter(|n| !matches!(n, News::Lost)) {
            self.to.send(n).unwrap();
        }
    }

    pub fn turn(&mut self, n: usize) {
        for _ in 0..n {
            self.h.step();
        }
    }

    /// What was asked for since the last time.
    pub fn asked(&mut self) -> Vec<Value> {
        let b = std::mem::take(&mut *self.said.0.lock().unwrap());
        String::from_utf8(b).unwrap().lines().map(|l| serde_json::from_str(l).unwrap()).collect()
    }

    #[track_caller]
    pub fn deed(&mut self, what: &str) -> Value {
        let all = self.asked();
        let found = all.iter().find(|v| v["do"] == what).cloned();
        assert!(found.is_some(), "no «{what}» in {all:?}");
        found.unwrap()
    }

    /// The number of the last thing that was asked for.
    pub fn last(&self) -> u64 {
        self.h.state().link.last()
    }

    /// Everything that was asked for is done.
    pub fn done(&mut self) {
        for n in 1..=self.last() {
            self.tell(&json!({ "ask": n, "ok": null }));
        }
        self.turn(1);
    }

    /// The last button with that name: with a dialog open, it is the one of the dialog.
    pub fn button<'a>(&'a self, name: &'a str) -> Option<egui_kittest::Node<'a>> {
        self.h.query_all_by_role_and_label(Role::Button, name).last()
    }

    #[track_caller]
    pub fn click(&mut self, name: &str) {
        let found = self.button(name).map(|b| b.click());
        assert!(found.is_some(), "no «{name}»");
        self.turn(6);
    }

    pub fn picture(&mut self, name: &str) {
        let Ok(dir) = std::env::var("FOTOS") else { return };
        self.turn(4);
        self.h.render().unwrap().save(format!("{dir}/{name}.png")).unwrap();
    }
}

pub fn pictures(n: usize) -> ColorImage {
    let (w, h) = (1280, 180 * n.div_ceil(4));
    let dot = |i: usize| {
        let (x, y) = (i % w, i / w);
        let cell = (y / 180 * 4 + x / 320) as u8;
        Color32::from_rgb((x % 320 / 3) as u8, cell * 28, 150 - (y % 180 / 2) as u8)
    };
    ColorImage::new([w, h], (0..w * h).map(dot).collect())
}
