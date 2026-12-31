//! The window: what comes from the studio, which screen is seen and what goes over all of them.
use std::sync::mpsc::Receiver;
use std::sync::Arc;

use egui::{Context, Frame, Margin, Order, Rect, TextureOptions, Ui};
use reelstore_ui::{ask, body, heading, look, toasts, Toasts, Tone};
use serde_json::json;

use crate::add::AddView;
use crate::auto_view::AutoView;
use crate::clock::now;
use crate::cx::{Cx, Meters, Pics, View};
use crate::drafts::Drafts;
use crate::frame_editor::FrameEditor;
use crate::graphics::Graphics;
use crate::header::{strip, Header};
use crate::link::{Link, News};
use crate::live::Live;
use crate::media::Thumbs;
use crate::model::State;
use crate::monitors::Places;
use crate::output::OutputView;
use crate::panels::Panels;
use crate::phone::Phones;
use crate::review;
use crate::stats::Bar;
use crate::words::{notice, words_for};

pub struct App {
    pub s: Arc<State>,
    /// The first state came.
    ready: bool,
    fail: Option<(String, String)>,
    pub link: Link,
    news: Receiver<News>,
    pub toasts: Toasts,
    pics: Pics,
    meters: Meters,
    pub view: View,
    places: Places,
    pub live: Live,
    pub header: Header,
    pub stats: Bar,
    pub add: AddView,
    pub output: OutputView,
    pub phones: Phones,
    pub panels: Panels,
    thumbs: Thumbs,
    pub drafts: Drafts,
    pub auto: AutoView,
    pub graphics: Graphics,
    pub frame: Option<FrameEditor>,
    /// The person wants to close it, and it is on air.
    closing: bool,
    /// It was said, and it can go.
    pub leave: bool,
    looking: Option<bool>,
}

impl App {
    pub fn new(link: Link, news: Receiver<News>) -> Self {
        App {
            s: Arc::default(),
            ready: false,
            fail: None,
            link,
            news,
            toasts: Toasts::default(),
            pics: Pics::default(),
            meters: Meters::default(),
            view: View::default(),
            places: Places::default(),
            live: Live::default(),
            header: Header::default(),
            stats: Bar::default(),
            add: AddView::default(),
            output: OutputView::default(),
            phones: Phones::default(),
            panels: Panels::default(),
            thumbs: Thumbs::default(),
            drafts: Drafts::default(),
            auto: AutoView::default(),
            graphics: Graphics::default(),
            frame: None,
            closing: false,
            leave: false,
            looking: None,
        }
    }

    /// Says in words why something could not be done.
    pub fn say(&mut self, code: &str) {
        if code != "stopped" {
            // that one, the person asked for
            self.toasts.later(words_for(code), Tone::Bad);
        }
    }

    /// Takes in what has come since the last time.
    pub fn turn(&mut self, ctx: &Context) {
        self.thumbs.turn(ctx);
        while let Ok(n) = self.news.try_recv() {
            match n {
                News::State(s) => {
                    self.s = Arc::new(*s);
                    self.ready = true;
                }
                News::Levels(l) => self.meters.set(l),
                News::Sheet(m) => match &mut self.pics.sheet {
                    Some(t) => t.set(m, TextureOptions::LINEAR),
                    None => self.pics.sheet = Some(ctx.load_texture("takes", m, TextureOptions::LINEAR)),
                },
                News::Drawn(d) => self.drafts.take(ctx, d),
                News::Answer(n, r) => {
                    if let Some(f) = self.link.take(n) {
                        f(self, r);
                    }
                }
                News::Open { media, .. } => {
                    self.thumbs.dir = media.into();
                    self.places.forget();
                }
                News::Fail { text, detail } => self.fail = Some((text, detail)),
                News::Quit | News::Lost => self.leave = true,
            }
        }
    }

    /// The person wants to close the window. True when it can go now.
    pub fn close(&mut self) -> bool {
        if self.leave || !self.s.live() {
            self.link.tell(&json!({ "bye": true }));
            return true;
        }
        self.closing = true;
        false
    }

    /// Draws all of it. `small` is that the window is minimised.
    pub fn screen(&mut self, ui: &mut Ui, small: bool) {
        let ctx = ui.ctx().clone();
        self.places.begin();
        ui.painter().rect_filled(ctx.content_rect(), 0.0, look().background);
        if let Some((text, detail)) = &self.fail {
            centred(ui, |ui| {
                ui.label(heading("Nodo Estudio no pudo abrir"));
                ui.label(body(text));
                ui.label(reelstore_ui::small(detail));
            });
            return;
        }
        if !self.ready {
            centred(ui, |ui| {
                reelstore_ui::spinner(ui, 26.0);
                ui.label(body("Abriendo el estudio"));
            });
            return;
        }
        if self.meters.turn(ctx.input(|i| i.time)) {
            ctx.request_repaint_after_secs(0.05);
        }
        let s = self.s.clone();
        let before = self.view;
        let mut cx = Cx {
            s: &s,
            link: &mut self.link,
            toasts: &mut self.toasts,
            pics: &self.pics,
            meters: &mut self.meters,
            now: now(),
            view: &mut self.view,
            thumbs: &mut self.thumbs,
            drafts: &mut self.drafts,
            phones: &mut self.phones,
            frame: &mut self.frame,
        };
        if s.air.is_some() || s.recording.is_some() || s.pilot.is_some() || s.again.playing.is_some() {
            ctx.request_repaint_after_secs(0.25);
        }
        ui.spacing_mut().item_spacing.y = 0.0;
        Frame::new().inner_margin(Margin::symmetric(20, 8)).show(ui, |ui| self.header.show(ui, &mut cx));
        reelstore_ui::separator(ui);
        notices(ui, &mut cx);
        // The bar of numbers has its place at the bottom; the screen has the rest.
        let all = ui.available_rect_before_wrap();
        let kept = egui::Id::unique("stats height");
        let line = ctx.data(|d| d.get_temp(kept)).unwrap_or(35.0f32);
        let (top, bottom) = all.split_top_bottom_at_y(all.bottom() - line);
        let mut page = ui.new_child(egui::UiBuilder::new().id_salt("page").max_rect(top));
        page.set_clip_rect(top);
        page.spacing_mut().item_spacing.y = 8.0;
        match before {
            View::Live => self.live.show(&mut page, &mut cx, &mut self.places),
            View::Add => self.add.show(&mut page, &mut cx),
            View::Output => self.output.show(&mut page, &mut cx),
            View::Graphics => self.graphics.show(&mut page, &mut cx),
            View::Review => review::show(&mut page, &mut cx, &mut self.live.sound),
            View::Auto => self.auto.show(&mut page, &mut cx),
            View::Frame => match cx.frame.take() {
                Some(mut f) => {
                    if f.show(&mut page, &mut cx) {
                        *cx.view = View::Live;
                    } else {
                        *cx.frame = Some(f);
                    }
                }
                None => *cx.view = View::Live,
            },
        }
        let mut foot = ui.new_child(egui::UiBuilder::new().id_salt("foot").max_rect(bottom));
        reelstore_ui::separator(&mut foot);
        let free = if before == View::Live { self.places.bottom() } else { all.top() };
        let used = Frame::new().inner_margin(Margin::symmetric(12, 2)).show(&mut foot, |ui| self.stats.show(ui, &mut cx, free)).response.rect.height() + 1.0;
        ctx.data_mut(|d| d.insert_temp(kept, used));

        self.header.dialogs(&ctx, &mut cx);
        self.live.dialogs(&ctx, &mut cx);
        self.output.dialogs(&ctx, &mut cx);
        if before == View::Graphics {
            self.graphics.dialogs(&ctx, &mut cx);
        }
        if before == View::Auto {
            self.auto.dialogs(&ctx);
            if *cx.view != before {
                self.auto.leave(&mut cx);
            }
        }
        cx.drafts.turn(cx.link, ctx.input(|i| i.time), s.no_web || small);
        if self.header.panels {
            self.header.panels = self.panels.show(&ctx, &mut cx);
        }
        if self.closing {
            self.closing = closing(&ctx, &mut cx);
        }
        toasts(&ctx, &mut self.toasts);
        let looking = !small && self.view == View::Live;
        if self.looking != Some(looking) {
            self.looking = Some(looking);
            self.link.tell(&json!({ "look": looking }));
        }
        self.places.send(&mut self.link, &over(&ctx), ctx.pixels_per_point(), small);
    }
}

fn centred(ui: &mut Ui, add: impl FnOnce(&mut Ui)) {
    ui.vertical_centered(|ui| {
        ui.add_space(ui.available_height() * 0.42);
        ui.set_max_width(520.0);
        ui.spacing_mut().item_spacing.y = 14.0;
        add(ui);
    });
}

/// What is in front of the page: dialogs, lists that dropped down and what is being dragged. The helps under the pointer and the
/// short notices do not count: the air is not hidden for them.
fn over(ctx: &Context) -> Vec<Rect> {
    ctx.memory(|m| m.areas().visible_layer_ids().iter().filter(|l| matches!(l.order, Order::Middle | Order::Foreground)).filter_map(|l| m.area_rect(l.id)).collect())
}

fn notices(ui: &mut Ui, cx: &mut Cx) {
    let s = cx.s;
    if s.cut {
        if let Some(i) = strip(ui, "La última vez se cortó mientras transmitías o grababas.", &["Dejarlo así", "Seguir donde iba"]) {
            cx.act(json!({ "do": if i == 0 { "leaveCut" } else { "comeBack" } }));
        }
    }
    let lost =
        s.notice.strip_prefix("lost:").and_then(|id| s.take(id)).map(|t| format!("«{}» se quedó sin imagen. Pasó la pantalla de espera para no cortar la transmisión.", t.name));
    if let Some(text) = lost.as_deref().or(notice(&s.notice)) {
        if strip(ui, text, &["Entendido"]).is_some() {
            cx.act(json!({ "do": "dismiss" }));
        }
    }
    if let Some(m) = &s.making {
        if strip(ui, &format!("Preparando «{}» para que se vea sobre la imagen: {}\u{a0}%", m.name, m.percent), &["Cancelar"]).is_some() {
            cx.act(json!({ "do": "stopMedia" }));
        }
    }
}

/// The X was pressed while on air or recording: nothing is cut without a yes. Says whether it still has to be answered.
fn closing(ctx: &Context, cx: &mut Cx) -> bool {
    let s = cx.s;
    if !s.live() {
        return false; // it ended by itself meanwhile
    }
    let what = match (s.air.is_some(), s.recording.is_some()) {
        (true, true) => "la transmisión y la grabación se cortan",
        (true, false) => "la transmisión se corta",
        _ => "la grabación termina",
    };
    let text = format!(
        "{}: si cierras, {what}.{}",
        if s.air.is_some() { "Estás al aire" } else { "Estás grabando" },
        if s.recording.is_some() { " Lo grabado hasta ahora se guarda." } else { "" }
    );
    match ask(ctx, "¿Cerrar de todos modos?", &text, "Cerrar Nodo Estudio", true) {
        Some(true) => {
            cx.act(json!({ "do": "closing", "on": true }));
            false
        }
        Some(false) => false,
        None => true,
    }
}

/// The letters of Windows, and the look.
pub fn dress(ctx: &Context) {
    reelstore_ui::install(ctx, [&["C:/Windows/Fonts/segoeui.ttf"], &["C:/Windows/Fonts/seguisb.ttf"], &["C:/Windows/Fonts/segoeuib.ttf"]]);
}
