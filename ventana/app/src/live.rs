//! «En vivo»: the monitors, the scenes and the panels around them, as the person arranged them.
use egui::{vec2, Context, Frame, Key, Margin, ScrollArea, Sense, Ui};
use reelstore_ui::{body, flow, icons, look, muted, semibold, Button, Icon, Kind};
use serde_json::json;

use crate::arrange::Arrange;
use crate::auto_bar;
use crate::columns::Grab;
use crate::cx::{Cx, View, AIR_TEXT};
use crate::mixer::MixerPanel;
use crate::mixer_stills::MixerStills;
use crate::model::{Space, State};
use crate::monitors::{self, Places};
use crate::pads::Pads;
use crate::prompter::PrompterPanel;
use crate::replay::{main_replay, replay_now, ReplayPanel};
use crate::scenes::Scenes;
use crate::score::Games;
use crate::songs::Songs;
use crate::sound::Sound;
use crate::space;
use crate::start;
use crate::take_editor::TakeEditor;

#[derive(Default)]
pub struct Live {
    /// The arrangement as it is being changed, until the program has it.
    pub draft: Option<Space>,
    kept: Space,
    pub grab: Option<Grab>,
    /// The panel that was opened last goes first: which one of each stack is seen.
    pub recent: Vec<String>,
    arrange: Option<Arrange>,
    scenes: Scenes,
    pub editor: Option<TakeEditor>,
    pub sound: Sound,
    pub pads: Pads,
    pub replay: ReplayPanel,
    pub games: Games,
    songs: Songs,
    pub prompter: PrompterPanel,
    mixer: MixerPanel,
}

impl Live {
    pub fn stills(&mut self) -> &mut MixerStills {
        &mut self.mixer.stills
    }

    pub fn show(&mut self, ui: &mut Ui, cx: &mut Cx, places: &mut Places) {
        if self.kept != cx.s.space {
            self.kept = cx.s.space.clone();
            self.draft = None;
        }
        let space = self.draft.clone().unwrap_or_else(|| cx.s.space.clone());
        self.keys(ui.ctx(), cx);
        ui.spacing_mut().item_spacing.y = 0.0;
        // The monitors stay where they are: only what is under them moves.
        Frame::new().inner_margin(Margin { left: 20, right: 20, top: 14, bottom: 2 }).show(ui, |ui| {
            ui.spacing_mut().item_spacing.y = 6.0;
            monitors::show(ui, cx, places, space.top);
            self.height_line(ui, cx, places, &space);
        });
        ScrollArea::vertical().id_salt("panels").auto_shrink(false).show(ui, |ui| {
            Frame::new().inner_margin(Margin { left: 20, right: 20, top: 8, bottom: 20 }).show(ui, |ui| {
                ui.spacing_mut().item_spacing.y = 12.0;
                if let Some(mut a) = self.arrange.take() {
                    let shown = |id: &str| self.has(cx.s, id);
                    let r = a.show(ui, &space, &shown);
                    if let Some(next) = r.shown {
                        self.draft = Some(next);
                    }
                    if let Some(next) = r.saved {
                        self.save(cx, next);
                    }
                    if r.first {
                        self.draft = None;
                        cx.act(json!({ "do": "setSpace", "space": Space::default() }));
                    }
                    if !r.done {
                        self.arrange = Some(a);
                    }
                }
                start::show(ui, cx, &mut self.sound);
                auto_bar::show(ui, cx, true);
                destinations(ui, cx);
                replay_now(ui, cx);
                self.columns(ui, cx, &space);
            });
        });
    }

    /// The line that makes the monitors taller, and the button to arrange the panels.
    fn height_line(&mut self, ui: &mut Ui, cx: &mut Cx, places: &mut Places, space: &Space) {
        let window = ui.ctx().content_rect().height();
        let now = places.tall / window * 100.0;
        let most = ((places.widest - 4.0) * 9.0 / 16.0 / window * 100.0).clamp(20.0, 75.0);
        let on = self.arrange.is_some();
        let mut turned = false;
        reelstore_ui::row(
            ui,
            |ui| {
                if Button::ghost("Acomodar").icon(Icon::LayoutDashboard).kind(if on { Kind::Secondary } else { Kind::Ghost }).small().selected(on).clicked(ui) {
                    turned = true;
                }
            },
            |ui| {
                // What can be started goes here, and the scenes begin as high as they can.
                ui.spacing_mut().item_spacing.x = 8.0;
                auto_bar::others(ui, cx);
                let tall = vec2((ui.available_size_before_wrap().x - 8.0).max(80.0), 20.0);
                let (r, _) = ui.allocate_exact_size(tall, Sense::hover());
                let id = ui.make_persistent_id("tall");
                let by = self.divider(ui, id, r, true, "Alto de los monitores", now);
                places.moving = by.held;
                let to = |v: f32| Space { top: v.clamp(20.0, most).round() as i64, ..space.clone() };
                if by.reset {
                    self.save(cx, Space { top: 0, ..space.clone() });
                } else if let Some(px) = by.moved {
                    self.draft = Some(to(by.from + px / window * 100.0));
                } else if let Some(n) = by.step {
                    self.save(cx, to(now + n));
                } else if by.done {
                    if let Some(d) = self.draft.clone() {
                        self.save(cx, d);
                    }
                }
            },
        );
        if turned {
            self.arrange = if on { None } else { Some(Arrange::default()) };
        }
    }

    /// Changes the arrangement here at once, and in the program.
    pub fn save(&mut self, cx: &mut Cx, space: Space) {
        self.draft = Some(space.clone());
        cx.link.answer(json!({ "do": "setSpace", "space": space }), |app, r| {
            if let Err(e) = r {
                app.live.draft = None;
                app.say(&e);
            }
        });
    }

    /// The keys that work from anywhere of this screen, while nobody writes.
    fn keys(&mut self, ctx: &Context, cx: &mut Cx) {
        if ctx.text_edit_focused() || ctx.memory(|m| m.top_modal_layer().is_some()) || egui::Popup::is_any_open(ctx) {
            return;
        }
        let pressed: Vec<Key> = ctx.input(|i| {
            i.events
                .iter()
                .filter_map(|e| match e {
                    egui::Event::Key { key, pressed: true, repeat: false, modifiers, .. } if !modifiers.ctrl && !modifiers.alt && !modifiers.command => Some(*key),
                    _ => None,
                })
                .collect()
        });
        let s = cx.s;
        for k in pressed {
            const DIGITS: [Key; 9] = [Key::Num1, Key::Num2, Key::Num3, Key::Num4, Key::Num5, Key::Num6, Key::Num7, Key::Num8, Key::Num9];
            if let Some(n) = DIGITS.iter().position(|d| *d == k) {
                if let Some(t) = self.scenes.nth(s, n) {
                    cx.act(json!({ "do": "prepare", "id": t.id }));
                }
            } else if k == Key::F {
                cx.act(json!({ "do": "go" }));
            } else if k == Key::C {
                cx.act(json!({ "do": "go", "cut": true }));
            } else if k == Key::R && s.replay.on {
                if s.again.playing.is_some() {
                    cx.act(json!({ "do": "stopReplay" }));
                } else if let Some(id) = main_replay(s) {
                    cx.act(json!({ "do": "again", "id": id, "last": s.replay.last, "speed": s.replay.speed }));
                }
            } else if let Some(b) = s.buttons.iter().find(|b| !b.key.is_empty() && b.key.eq_ignore_ascii_case(k.name())) {
                cx.act(json!({ "do": "press", "id": b.id }));
            }
        }
    }

    /// Whether a panel has something to show now.
    pub fn has(&self, s: &State, id: &str) -> bool {
        match id {
            "score" => s.graphics.iter().any(|g| g.kind == "score" && g.score.is_some() || g.kind == "timer"),
            "words" => s.graphics.iter().any(|g| g.kind == "words" && !g.pages.is_empty()),
            "prompter" => s.prompter.show,
            "mixer" => s.mixer.is_some(),
            _ => true,
        }
    }

    /// What goes next to the name of a panel.
    pub fn extra(&mut self, ui: &mut Ui, cx: &mut Cx, id: &str) {
        match id {
            "scenes" => {
                reelstore_ui::row(
                    ui,
                    |ui| {
                        if Button::secondary("Agregar escena").icon(Icon::Plus).enabled(cx.s.takes.len() < 32).clicked(ui) {
                            *cx.view = View::Add;
                        }
                    },
                    |ui| ui.add(egui::Label::new(muted("Un clic prepara, doble clic pasa al aire, arrastra para ordenar")).truncate()),
                );
            }
            "replay" if cx.s.replay.on => {
                ui.label(muted("Toca una cámara para repetirla, o la tecla R"));
            }
            _ => {}
        }
    }

    pub fn dock(&mut self, ui: &mut Ui, cx: &mut Cx, id: &str, space: &Space) {
        match id {
            "scenes" => {
                if let Some(e) = self.scenes.show(ui, cx, if space.tile > 0 { space.tile } else { space::TILE } as f32) {
                    self.editor = Some(e);
                }
            }
            "buttons" => self.pads.show(ui, cx, if space.pad > 0 { space.pad } else { space::PAD } as f32),
            "replay" => self.replay.show(ui, cx),
            "sound" => self.sound.show(ui, cx),
            "graphics" => graphics(ui, cx),
            "score" => self.games.show(ui, cx),
            "words" => self.songs.show(ui, cx),
            "prompter" => self.prompter.show(ui, cx),
            "mixer" => self.mixer.show(ui, cx),
            _ => {}
        }
    }

    /// The windows of this screen, that are over all of it.
    pub fn dialogs(&mut self, ctx: &Context, cx: &mut Cx) {
        if let Some(mut e) = self.editor.take() {
            if !e.show(ctx, cx) {
                self.editor = Some(e);
            }
        }
        self.scenes.dialogs(ctx, cx);
        self.sound.dialogs(ctx, cx);
        self.mixer.stills.dialogs(ctx, cx);
        self.pads.dialogs(ctx, cx);
        self.replay.dialogs(ctx, cx);
        self.games.dialogs(ctx, cx);
        self.prompter.dialogs(ctx, cx);
    }

}

/// What goes over the picture, turned on and off.
fn graphics(ui: &mut Ui, cx: &mut Cx) {
    let s = cx.s;
    reelstore_ui::card(ui, |ui| {
        ui.spacing_mut().item_spacing.y = 10.0;
        reelstore_ui::row(
            ui,
            |ui| {
                if Button::secondary("Cambiar").clicked(ui) {
                    *cx.view = View::Graphics;
                }
                let busy = cx.link.busy("pick") || cx.link.busy("media") || crate::graphics::saving(cx);
                if Button::ghost("Imagen").name("Agregar una imagen encima").icon(Icon::Plus).enabled(!busy && !s.no_web).clicked(ui) {
                    crate::graphics::add_picture(cx.link);
                }
            },
            |ui| ui.label(reelstore_ui::heading("Gráficos en pantalla")),
        );
        switches(ui, cx);
        let named = s.takes.iter().any(|t| !t.title.is_empty() || t.mixer.as_ref().is_some_and(|m| m.names.values().any(|n| !n.title.is_empty())));
        if s.takes.len() > 1 && !named && s.graphics.iter().any(|g| g.on && g.follow) {
            ui.label(muted("Escribe el nombre en los ajustes de cada escena, y saldrá con ella."));
        }
    });
}

pub fn switches(ui: &mut Ui, cx: &mut Cx) {
    let s = cx.s;
    if s.graphics.is_empty() {
        ui.label(muted("Agrega un logo, un tercio inferior o publicidad en Gráficos."));
        return;
    }
    if s.warming {
        ui.label(muted("Preparando los gráficos: salen en unos segundos."));
    }
    flow(ui, |ui| {
        for g in &s.graphics {
            if Button::new(&g.name).kind(if g.on { Kind::Lit } else { Kind::Secondary }).height(42.0).enabled(!s.no_web).selected(g.on).clicked(ui) {
                cx.act(json!({ "do": "showGraphic", "id": g.id, "on": !g.on }));
            }
        }
    });
}

/// The destinations of the server in one line.
fn destinations(ui: &mut Ui, cx: &mut Cx) {
    let Some(n) = cx.s.nodo.as_ref().filter(|n| n.known) else { return };
    let l = look();
    ui.scope(|ui| {
        reelstore_ui::row(
            ui,
            |ui| {
                if Button::ghost("Cambiar").name("Cambiar los destinos").icon(Icon::Pencil).small().clicked(ui) {
                    *cx.view = View::Output;
                }
            },
            |ui| {
                ui.spacing_mut().item_spacing = vec2(8.0, 6.0);
                ui.label(body(if n.title.is_empty() { &n.name } else { &n.title }).font(semibold(14.5)));
                let mut none = true;
                for t in n.targets.iter().filter(|t| !t.off) {
                    none = false;
                    let w = crate::words::target_words(t);
                    ui.add_space(10.0);
                    ui.label(body(&t.name));
                    ui.label(if w.bad { body(w.short).color(AIR_TEXT) } else { muted(w.short) });
                    if t.counted {
                        icons::show(ui, Icon::Eye, 14.0, l.muted);
                        ui.label(body(t.viewers.to_string()));
                    }
                }
                if none {
                    ui.add_space(10.0);
                    ui.label(body("Sin destinos encendidos").color(crate::cx::AMBER));
                }
            },
        );
    });
}
