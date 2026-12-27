//! The words of songs, page by page.
use egui::{RichText, Ui};
use reelstore_ui::{card, font, grid, heading, muted, row, Button, Icon, Kind};
use serde_json::json;

use crate::cx::Cx;
use crate::score::shown;

#[derive(Default)]
pub struct Songs {
    /// The one with all its pages open.
    all: String,
}

impl Songs {
    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx) {
        let s = cx.s;
        ui.spacing_mut().item_spacing.y = 12.0;
        for g in s.graphics.iter().filter(|g| g.kind == "words" && !g.pages.is_empty()) {
            let at = g.page.clamp(0, g.pages.len() as i64 - 1) as usize;
            let go = |cx: &mut Cx, kind: &str, n: i64| cx.act(json!({ "do": "play", "id": g.id, "kind": kind, "n": n, "sec": -1 }));
            ui.push_id(&g.id, |ui| {
                card(ui, |ui| {
                    ui.spacing_mut().item_spacing.y = 12.0;
                    let all = self.all == g.id;
                    row(
                        ui,
                        |ui| {
                            shown(ui, cx, g);
                            if Button::ghost("Todas").icon(Icon::List).height(40.0).selected(all).clicked(ui) {
                                self.all = if all { String::new() } else { g.id.clone() };
                            }
                        },
                        |ui| {
                            ui.label(heading(&g.name));
                            ui.label(muted(format!("{} de {}", at + 1, g.pages.len())));
                        },
                    );
                    ui.label(RichText::new(&g.pages[at]).font(font(18.0)));
                    if let Some(next) = g.pages.get(at + 1) {
                        ui.label(muted(format!("Sigue: {next}")));
                    }
                    grid(ui, 2, 120.0, 8.0, |ui, i| {
                        if i == 0 {
                            if Button::secondary("Anterior").icon(Icon::ChevronLeft).height(54.0).full().enabled(at > 0).clicked(ui) {
                                go(cx, "turn", -1);
                            }
                        } else if Button::new("Siguiente").after(Icon::ChevronRight).height(54.0).full().enabled(at + 1 < g.pages.len()).clicked(ui) {
                            go(cx, "turn", 1);
                        }
                    });
                    if all {
                        for (i, p) in g.pages.iter().enumerate() {
                            if Button::new(p).kind(if i == at { Kind::Secondary } else { Kind::Ghost }).full().rows(8).selected(i == at).clicked(ui) {
                                go(cx, "page", i as i64);
                            }
                        }
                    }
                })
            });
        }
    }
}
