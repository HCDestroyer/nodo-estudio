//! What goes over the rest: dialogs, questions, menus and short notices.
use crate::button::{Button, Kind};
use crate::field::option;
use crate::icons::{self, Icon};
use crate::look::{body, bold, look};
use egui::{vec2, Align, Align2, Area, Color32, Context, CornerRadius, Frame, Id, Layout, Margin, Modal, Order, Popup, Response, RichText, ScrollArea, Shadow, Stroke, Ui};

/// A window over the program. The page behind waits.
#[must_use = "call show()"]
pub struct Dialog<'a> {
    title: &'a str,
    width: f32,
}

impl<'a> Dialog<'a> {
    pub fn new(title: &'a str) -> Self {
        Dialog { title, width: 520.0 }
    }

    pub fn width(mut self, width: f32) -> Self {
        self.width = width;
        self
    }

    /// Draws it. The buttons of `footer` go from right to left. Says whether the person closed it.
    pub fn show(self, ctx: &Context, footer: impl FnOnce(&mut Ui), content: impl FnOnce(&mut Ui)) -> bool {
        let l = look();
        let screen = ctx.content_rect();
        let width = self.width.min(screen.width() - 32.0);
        let mut closed = false;
        let frame = Frame::new().fill(l.overlay).stroke(Stroke::new(1.0, l.border)).corner_radius(CornerRadius::same(l.radius_card + 2)).shadow(Shadow {
            offset: [0, 12],
            blur: 40,
            spread: 0,
            color: Color32::from_black_alpha(150),
        });
        let r = Modal::new(Id::unique(("dialog", self.title))).backdrop_color(Color32::from_black_alpha(150)).frame(frame).show(ctx, |ui| {
            ui.set_width(width);
            ui.spacing_mut().item_spacing.y = 0.0;
            Frame::new().inner_margin(Margin { left: 22, right: 14, top: 16, bottom: 10 }).show(ui, |ui| {
                crate::layout::row(
                    ui,
                    |ui| closed |= Button::icon_only(Icon::X, "Cerrar").clicked(ui),
                    |ui| {
                        ui.label(RichText::new(self.title).font(bold(18.0)));
                    },
                );
            });
            // As tall as it needs from the first turn: otherwise it grows a bit in each one, and its buttons run away from the hand.
            let most = (screen.height() - 190.0).max(120.0);
            ScrollArea::vertical().max_height(most).min_scrolled_height(most).auto_shrink([false, true]).show(ui, |ui| {
                Frame::new().inner_margin(Margin { left: 22, right: 22, top: 4, bottom: 12 }).show(ui, |ui| {
                    ui.spacing_mut().item_spacing.y = 14.0;
                    ui.set_width(ui.available_width());
                    content(ui);
                });
            });
            Frame::new().inner_margin(Margin { left: 22, right: 22, top: 12, bottom: 18 }).show(ui, |ui| {
                ui.allocate_ui_with_layout(vec2(ui.available_width(), 36.0), Layout::right_to_left(Align::Center), footer);
            });
        });
        closed || r.should_close()
    }
}

/// A question with one way ahead. `Some(true)` is yes, `Some(false)` is to leave it.
pub fn ask(ctx: &Context, title: &str, text: &str, yes: &str, danger: bool) -> Option<bool> {
    let mut said = None;
    let closed = Dialog::new(title).width(440.0).show(
        ctx,
        |ui| {
            if Button::new(yes).kind(if danger { Kind::Danger } else { Kind::Primary }).clicked(ui) {
                said = Some(true);
            }
            if Button::secondary("Volver").clicked(ui) {
                said = Some(false);
            }
        },
        |ui| {
            ui.label(body(text));
        },
    );
    said.or(closed.then_some(false))
}

/// A menu under a button: the position of what was chosen. An empty text is a line between groups.
pub fn menu(button: &Response, options: &[&str]) -> Option<usize> {
    choices(Popup::menu(button), button, options)
}

/// The same, with the other button of the mouse over something.
pub fn context_menu(over: &Response, options: &[&str]) -> Option<usize> {
    choices(Popup::context_menu(over), over, options)
}

fn choices(popup: Popup, button: &Response, options: &[&str]) -> Option<usize> {
    let l = look();
    let mut picked = None;
    let width =
        options.iter().map(|o| button.ctx.fonts_mut(|f| f.layout_no_wrap((*o).to_owned(), crate::look::font(14.0), Color32::WHITE).size().x)).fold(150.0f32, f32::max) + 54.0;
    popup
        .width(width)
        .gap(4.0)
        .frame(Frame::new().fill(l.overlay).stroke(Stroke::new(1.0, l.border)).corner_radius(CornerRadius::same(l.radius)).inner_margin(Margin::same(5)))
        .show(|ui| {
            ui.spacing_mut().item_spacing.y = 1.0;
            for (i, o) in options.iter().enumerate() {
                if o.is_empty() {
                    crate::layout::separator(ui);
                } else if option(ui, o, false).clicked() {
                    picked = Some(i);
                }
            }
        });
    picked
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Tone {
    Good,
    Bad,
}

/// The short notices at the bottom.
#[derive(Default)]
pub struct Toasts {
    list: Vec<(String, Tone, f64)>,
    waiting: Vec<(String, Tone)>,
}

impl Toasts {
    pub fn say(&mut self, ctx: &Context, text: impl Into<String>, tone: Tone) {
        let text = text.into();
        let until = ctx.input(|i| i.time) + if tone == Tone::Bad { 7.0 } else { 4.0 };
        self.list.retain(|t| t.0 != text);
        self.list.push((text, tone, until));
        if self.list.len() > 3 {
            self.list.remove(0);
        }
        ctx.request_repaint();
    }

    /// The same, from where there is no window at hand: it is seen the next time they are drawn.
    pub fn later(&mut self, text: impl Into<String>, tone: Tone) {
        self.waiting.push((text.into(), tone));
    }

    pub fn last(&self) -> Option<&str> {
        self.list.last().map(|t| t.0.as_str())
    }
}

pub fn toasts(ctx: &Context, t: &mut Toasts) {
    for (text, tone) in std::mem::take(&mut t.waiting) {
        t.say(ctx, text, tone);
    }
    let now = ctx.input(|i| i.time);
    t.list.retain(|x| x.2 > now);
    let Some(next) = t.list.iter().map(|x| x.2).reduce(f64::min) else { return };
    ctx.request_repaint_after_secs((next - now) as f32 + 0.02);
    let l = look();
    let width = (ctx.content_rect().width() - 32.0).min(440.0);
    let mut gone = None;
    Area::new(Id::unique("toasts")).order(Order::Tooltip).anchor(Align2::CENTER_BOTTOM, vec2(0.0, -18.0)).show(ctx, |ui| {
        for (i, (text, tone, _)) in t.list.iter().enumerate() {
            Frame::new()
                .fill(l.surface_tertiary)
                .stroke(Stroke::new(1.0, l.field_border))
                .corner_radius(CornerRadius::same(l.radius_card))
                .inner_margin(Margin::symmetric(14, 8))
                .shadow(Shadow { offset: [0, 6], blur: 22, spread: 0, color: Color32::from_black_alpha(130) })
                .show(ui, |ui| {
                    ui.set_width(width);
                    crate::layout::row(
                        ui,
                        |ui| {
                            if Button::icon_only(Icon::X, "Cerrar aviso").small().clicked(ui) {
                                gone = Some(i);
                            }
                        },
                        |ui| {
                            ui.horizontal(|ui| {
                                let (icon, color) = if *tone == Tone::Bad { (Icon::CircleAlert, l.warning) } else { (Icon::Check, l.accent) };
                                icons::show(ui, icon, 18.0, color);
                                ui.add(egui::Label::new(body(text.as_str())).wrap());
                            });
                        },
                    );
                });
        }
    });
    if let Some(i) = gone {
        t.list.remove(i);
    }
}
