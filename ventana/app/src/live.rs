//! «En vivo»: the monitors, the scenes and the panels around them, as the person arranged them.
use egui::{pos2, vec2, Context, CornerRadius, Frame, Key, Margin, Rect, Role, ScrollArea, Sense, Stroke, StrokeKind, Ui, WidgetInfo};
use reelstore_ui::{body, fit, flow, font, grid_fixed, icons, look, muted, semibold, Button, Field, Icon, Kind};
use serde_json::json;

use crate::arrange::Arrange;
use crate::auto_bar;
use crate::columns::Grab;
use crate::cx::{Cx, Twice, View, AIR, AIR_TEXT, TILE_BACK};
use crate::mixer::MixerPanel;
use crate::mixer_stills::MixerStills;
use crate::model::{Space, State, Take};
use crate::monitors::{self, Places};
use crate::pads::Pads;
use crate::prompter::PrompterPanel;
use crate::replay::{main_replay, replay_now, ReplayPanel};
use crate::score::Games;
use crate::songs::Songs;
use crate::sound::Sound;
use crate::space;
use crate::start;
use crate::take_editor::TakeEditor;
use crate::words::plain;

#[derive(Default)]
pub struct Live {
    /// The arrangement as it is being changed, until the program has it.
    pub draft: Option<Space>,
    kept: Space,
    pub grab: Option<Grab>,
    /// The panel that was opened last goes first: which one of each stack is seen.
    pub recent: Vec<String>,
    arrange: Option<Arrange>,
    group: String,
    words: String,
    twice: Twice,
    pub editor: Option<TakeEditor>,
    pub sound: Sound,
    pub pads: Pads,
    pub replay: ReplayPanel,
    pub games: Games,
    songs: Songs,
    pub prompter: PrompterPanel,
    mixer: MixerPanel,
}

/// The groups in use, in the order in which their takes are.
pub fn groups_of(takes: &[Take]) -> Vec<&str> {
    let mut out: Vec<&str> = Vec::new();
    for t in takes {
        if !t.group.is_empty() && !out.contains(&t.group.as_str()) {
            out.push(&t.group);
        }
    }
    out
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
        ScrollArea::vertical().auto_shrink(false).show(ui, |ui| {
            Frame::new().inner_margin(Margin { left: 20, right: 20, top: 14, bottom: 20 }).show(ui, |ui| {
                ui.spacing_mut().item_spacing.y = 6.0;
                monitors::show(ui, cx, places, space.top);
                self.height_line(ui, cx, places, &space);
                ui.spacing_mut().item_spacing.y = 16.0;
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
                let tall = vec2(ui.available_width() - 8.0, 20.0);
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

    /// The scenes that are seen, with their place among all.
    fn seen<'a>(&self, s: &'a State) -> Vec<(usize, &'a Take)> {
        let group = if groups_of(&s.takes).contains(&self.group.as_str()) { self.group.as_str() } else { "" };
        let words = plain(self.words.trim());
        s.takes
            .iter()
            .enumerate()
            .filter(|(_, t)| (group.is_empty() || t.group == group) && (words.is_empty() || plain(&format!("{} {}", t.name, t.group)).contains(&words)))
            .collect()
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
                if let Some((_, t)) = self.seen(s).get(n) {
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
                    |ui| ui.add(egui::Label::new(muted("Un clic prepara, doble clic pasa al aire")).truncate()),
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
            "scenes" => self.scenes(ui, cx, if space.tile > 0 { space.tile } else { space::TILE } as f32),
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
        self.sound.dialogs(ctx, cx);
        self.mixer.stills.dialogs(ctx, cx);
        self.pads.dialogs(ctx, cx);
        self.replay.dialogs(ctx, cx);
        self.games.dialogs(ctx, cx);
        self.prompter.dialogs(ctx, cx);
    }

    fn scenes(&mut self, ui: &mut Ui, cx: &mut Cx, tile: f32) {
        let s = cx.s;
        let groups = groups_of(&s.takes);
        if !groups.iter().any(|g| *g == self.group) {
            self.group.clear();
        }
        if !groups.is_empty() {
            flow(ui, |ui| {
                for g in std::iter::once("").chain(groups.iter().copied()) {
                    let n = if g.is_empty() { s.takes.len() } else { s.takes.iter().filter(|t| t.group == g).count() };
                    let on = g == self.group;
                    let text = format!("{}  {n}", if g.is_empty() { "Todas" } else { g });
                    if Button::new(&text).kind(if on { Kind::Primary } else { Kind::Secondary }).small().rows(1).selected(on).clicked(ui) {
                        self.group = g.to_owned();
                    }
                }
            });
        }
        if s.takes.len() > 8 {
            ui.scope(|ui| {
                ui.set_max_width(ui.available_width().min(360.0));
                Field::new("Buscar una escena").hint("Buscar una escena").bare().show(ui, &mut self.words);
            });
        } else {
            self.words.clear();
        }
        let seen = self.seen(s);
        if seen.is_empty() {
            ui.label(muted("Ninguna escena se llama así."));
        }
        let mut edit = None;
        grid_fixed(ui, seen.len(), tile, 12.0, |ui, n| {
            let (i, t) = seen[n];
            if self.tile(ui, cx, t, i, n) {
                edit = Some(TakeEditor::new(t));
            }
        });
        if edit.is_some() {
            self.editor = edit;
        }
    }

    /// One scene. Says whether its settings were asked for.
    fn tile(&mut self, ui: &mut Ui, cx: &mut Cx, t: &Take, i: usize, n: usize) -> bool {
        const FOOT: f32 = 40.0;
        let l = look();
        let s = cx.s;
        let air = t.id == s.program;
        let ready = t.id == s.preview && !air;
        let wide = ui.available_width();
        let tall = (wide * 9.0 / 16.0).round();
        let (rect, _) = ui.allocate_exact_size(vec2(wide, tall + FOOT), Sense::hover());
        if !ui.is_rect_visible(rect) {
            return false;
        }
        let round = CornerRadius::same(10);
        let picture = Rect::from_min_size(rect.min, vec2(wide, tall));
        let press = ui.interact(picture, ui.make_persistent_id(("take", &t.id)), Sense::click());
        let enabled = ui.is_enabled();
        press.widget_info(|| {
            WidgetInfo::selected(
                Role::Button,
                enabled,
                ready,
                format!(
                    "{}{}",
                    t.name,
                    if air {
                        ", al aire"
                    } else if ready {
                        ", en previa"
                    } else {
                        ""
                    }
                ),
            )
        });
        if press.clicked() {
            if self.twice.press(&t.id, ui.input(|i| i.time)) {
                cx.act(json!({ "do": "go", "id": t.id }));
            } else if !air {
                cx.act(json!({ "do": "prepare", "id": t.id }));
            }
        }
        let p = ui.painter();
        p.rect_filled(rect, round, TILE_BACK);
        cx.pics.paint(ui, picture, CornerRadius { nw: 10, ne: 10, sw: 0, se: 0 }, Some(i));
        if press.hovered() {
            p.rect_filled(picture, CornerRadius { nw: 10, ne: 10, sw: 0, se: 0 }, egui::Color32::from_white_alpha(10));
        }
        if !s.has.get(&t.id).copied().unwrap_or(false) {
            let (icon, why) = match t.kind.as_str() {
                "phone" => (Icon::Smartphone, "Esperando al teléfono"),
                "stream" => (Icon::VideoOff, "Esperando la señal"),
                _ => (Icon::VideoOff, "Sin imagen"),
            };
            p.rect_filled(picture, CornerRadius { nw: 10, ne: 10, sw: 0, se: 0 }, egui::Color32::from_black_alpha(150));
            let g = fit(ui, why, font(13.0), wide - 12.0, 2);
            let at = picture.center();
            icons::paint(p, Rect::from_center_size(at - vec2(0.0, 12.0), vec2(20.0, 20.0)), icon, egui::Color32::WHITE);
            p.galley(pos2(at.x - g.size().x / 2.0, at.y + 4.0), g, egui::Color32::WHITE);
        }
        if air || ready {
            let (text, ink) = if !ready { (if s.air.is_some() { "Al aire" } else { "Programa" }, AIR_TEXT) } else { ("Previa", l.accent) };
            let g = p.layout_no_wrap(text.to_owned(), semibold(12.0), ink);
            let b = Rect::from_min_size(picture.min + vec2(6.0, 6.0), g.size() + vec2(12.0, 5.0));
            p.rect_filled(b, CornerRadius::same(6), egui::Color32::from_black_alpha(190));
            p.galley(b.min + vec2(6.0, 2.5), g, ink);
        }
        let ring = if air {
            Stroke::new(3.0, AIR)
        } else if ready {
            Stroke::new(3.0, l.accent)
        } else {
            Stroke::new(1.0, l.border)
        };
        p.rect_stroke(rect, round, ring, StrokeKind::Outside);
        if press.has_focus() {
            p.rect_stroke(rect.expand(4.0), CornerRadius::same(13), Stroke::new(2.0, l.foreground), StrokeKind::Outside);
        }
        let foot = Rect::from_min_max(pos2(rect.left() + 10.0, picture.bottom()), rect.max);
        let mut edit = false;
        let mut ui = ui.new_child(egui::UiBuilder::new().id_salt(("foot", &t.id)).max_rect(foot).layout(egui::Layout::right_to_left(egui::Align::Center)));
        ui.spacing_mut().item_spacing.x = 6.0;
        let says = format!("Ajustar {}", t.name);
        if Button::icon_only(Icon::Ellipsis, &says).height(36.0).clicked(&mut ui) {
            edit = true;
        }
        ui.with_layout(egui::Layout::left_to_right(egui::Align::Center), |ui| {
            if n < 9 {
                monitors::key(ui, &(n + 1).to_string());
            }
            ui.add(egui::Label::new(body(&t.name)).truncate());
        });
        edit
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
    Frame::new().fill(l.surface).corner_radius(CornerRadius::same(l.radius_card)).inner_margin(Margin::symmetric(16, 8)).show(ui, |ui| {
        ui.set_width(ui.available_width());
        reelstore_ui::row(
            ui,
            |ui| {
                if Button::ghost("Cambiar").icon(Icon::ExternalLink).small().clicked(ui) {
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
