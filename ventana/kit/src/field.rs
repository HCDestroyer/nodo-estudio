//! What is written or chosen from a list.
use crate::icons::{self, Icon};
use crate::look::{fit, font, look, semibold, small};
use egui::{
    pos2, vec2, CornerRadius, Frame, Margin, Popup, PopupCloseBehavior, Response, RichText, Role, Sense, Stroke, StrokeKind, TextEdit, Ui, ViewportCommand, WidgetInfo,
};

/// A text field with its words, its help and what is wrong with it.
#[must_use = "call show()"]
pub struct Field<'a> {
    label: &'a str,
    hint: &'a str,
    help: Option<&'a str>,
    error: Option<&'a str>,
    secret: bool,
    rows: usize,
    bare: bool,
    limit: usize,
    focus: bool,
}

impl<'a> Field<'a> {
    pub fn new(label: &'a str) -> Self {
        Field { label, hint: "", help: None, error: None, secret: false, rows: 1, bare: false, limit: 0, focus: false }
    }

    pub fn hint(mut self, hint: &'a str) -> Self {
        self.hint = hint;
        self
    }

    pub fn help(mut self, help: &'a str) -> Self {
        self.help = Some(help);
        self
    }

    pub fn error(mut self, error: Option<&'a str>) -> Self {
        self.error = error;
        self
    }

    /// Hidden, with an eye to see it.
    pub fn secret(mut self) -> Self {
        self.secret = true;
        self
    }

    pub fn rows(mut self, rows: usize) -> Self {
        self.rows = rows;
        self
    }

    /// Without its words above: they are only for who cannot see it.
    pub fn bare(mut self) -> Self {
        self.bare = true;
        self
    }

    pub fn limit(mut self, limit: usize) -> Self {
        self.limit = limit;
        self
    }

    /// Ready to write in when it appears.
    pub fn focus(mut self, focus: bool) -> Self {
        self.focus = focus;
        self
    }

    pub fn show(self, ui: &mut Ui, value: &mut String) -> Response {
        ui.vertical(|ui| {
            ui.spacing_mut().item_spacing.y = 5.0;
            if !self.bare {
                ui.label(RichText::new(self.label).font(semibold(14.0)));
            }
            let l = look();
            let eye = ui.make_persistent_id(("eye", self.label));
            let shown = self.secret && ui.data(|d| d.get_temp::<bool>(eye)).unwrap_or(false);
            let edit_id = ui.make_persistent_id(("edit", self.label));
            let focused = ui.memory(|m| m.has_focus(edit_id));
            let stroke = if self.error.is_some() {
                Stroke::new(1.5, l.danger_text)
            } else if focused {
                Stroke::new(1.5, l.accent)
            } else {
                Stroke::new(1.0, l.field_border)
            };
            let response = Frame::new()
                .fill(l.field)
                .stroke(stroke)
                .corner_radius(CornerRadius::same(l.radius))
                .inner_margin(Margin::symmetric(11, 7))
                .show(ui, |ui| {
                    ui.spacing_mut().interact_size.y = 21.0;
                    ui.horizontal(|ui| {
                        let room = ui.available_width() - if self.secret { 30.0 } else { 0.0 };
                        let edit = if self.rows > 1 { TextEdit::multiline(value).desired_rows(self.rows) } else { TextEdit::singleline(value) };
                        let mut edit = edit
                            .id(edit_id)
                            .frame(Frame::NONE)
                            .margin(Margin::ZERO)
                            .font(font(14.0))
                            .hint_text(RichText::new(self.hint).color(l.muted.gamma_multiply(0.7)))
                            .text_color(l.foreground)
                            .password(self.secret && !shown)
                            .desired_width(room)
                            .min_size(vec2(0.0, 21.0));
                        if self.limit > 0 {
                            edit = edit.char_limit(self.limit);
                        }
                        let r = ui.add(edit).accessible_name(self.label);
                        edit_menu(ui, &r, self.secret && !shown);
                        if self.secret {
                            let (rect, see) = ui.allocate_exact_size(vec2(22.0, 21.0), Sense::click());
                            icons::paint(
                                ui.painter(),
                                rect.shrink(2.0),
                                if shown { Icon::EyeOff } else { Icon::Eye },
                                if see.hovered() || see.has_focus() { l.foreground } else { l.muted },
                            );
                            let enabled = ui.is_enabled();
                            see.widget_info(|| WidgetInfo::labeled(Role::Button, enabled, if shown { "Ocultar" } else { "Mostrar" }));
                            if see.clicked() {
                                ui.data_mut(|d| d.insert_temp(eye, !shown));
                            }
                        }
                        r
                    })
                    .inner
                })
                .inner;
            if self.focus {
                let once = edit_id.with("once");
                if !ui.data(|d| d.get_temp::<bool>(once)).unwrap_or(false) {
                    response.request_focus();
                    ui.data_mut(|d| d.insert_temp(once, true));
                }
            }
            if let Some(e) = self.error {
                ui.label(small(e).color(l.danger_text));
            }
            if let Some(h) = self.help {
                ui.label(small(h));
            }
            response
        })
        .inner
    }
}

/// The menu of the right button. What is hidden is not copied.
fn edit_menu(ui: &Ui, field: &Response, hidden: bool) {
    let l = look();
    Popup::context_menu(field)
        .width(170.0)
        .close_behavior(PopupCloseBehavior::CloseOnClick)
        .frame(Frame::popup(ui.style()).fill(l.overlay).inner_margin(Margin::same(5)))
        .show(|ui| {
            ui.spacing_mut().item_spacing.y = 1.0;
            let mut ask = |name: &str, command: ViewportCommand| {
                if option(ui, name, false).clicked() {
                    field.request_focus();
                    ui.ctx().send_viewport_cmd(command);
                }
            };
            ask("Pegar", ViewportCommand::RequestPaste);
            if !hidden {
                ask("Copiar", ViewportCommand::RequestCopy);
                ask("Cortar", ViewportCommand::RequestCut);
            }
        });
}

/// A number that is written: only digits, kept between two values when the person leaves the field.
pub fn number_text(ui: &mut Ui, label: &str, help: Option<&str>, value: &mut i64, min: i64, max: i64) -> bool {
    let id = ui.make_persistent_id(("number", label));
    let mut text = ui.data(|d| d.get_temp::<String>(id)).unwrap_or_else(|| value.to_string());
    let mut f = Field::new(label).limit(9);
    if let Some(h) = help {
        f = f.help(h);
    }
    let r = f.show(ui, &mut text);
    if r.changed() {
        text.retain(|c| c.is_ascii_digit());
        ui.data_mut(|d| d.insert_temp(id, text.clone()));
    }
    if r.lost_focus() {
        ui.data_mut(|d| d.remove::<String>(id));
        let v = text.parse::<i64>().unwrap_or(*value).clamp(min, max);
        if v != *value {
            *value = v;
            return true;
        }
    }
    false
}

/// A list that drops down. The options are pairs of what they are and what they say.
#[must_use = "call show()"]
pub struct Select<'a> {
    label: &'a str,
    hint: &'a str,
    help: Option<&'a str>,
    bare: bool,
}

/// A choice among several, by its position.
pub fn select<'a>(label: &'a str) -> Select<'a> {
    Select { label, hint: "Elegir", help: None, bare: false }
}

impl<'a> Select<'a> {
    pub fn hint(mut self, hint: &'a str) -> Self {
        self.hint = hint;
        self
    }

    pub fn help(mut self, help: &'a str) -> Self {
        self.help = Some(help);
        self
    }

    pub fn bare(mut self) -> Self {
        self.bare = true;
        self
    }

    /// The position chosen now, if the person chose another.
    pub fn show<S: AsRef<str>>(self, ui: &mut Ui, options: &[S], chosen: Option<usize>) -> Option<usize> {
        ui.vertical(|ui| {
            ui.spacing_mut().item_spacing.y = 5.0;
            if !self.bare {
                ui.label(RichText::new(self.label).font(semibold(14.0)));
            }
            let l = look();
            let width = ui.available_width();
            let (rect, response) = ui.allocate_exact_size(vec2(width, 36.0), Sense::click());
            let now = chosen.and_then(|i| options.get(i)).map(AsRef::as_ref);
            let enabled = ui.is_enabled();
            response.widget_info(|| {
                let mut w = WidgetInfo::labeled(Role::ComboBox, enabled, self.label);
                w.current_text_value = Some(now.unwrap_or(self.hint).to_owned());
                w
            });
            let edge = if response.has_focus() { Stroke::new(1.5, l.accent) } else { Stroke::new(1.0, if response.hovered() { l.muted } else { l.field_border }) };
            let p = ui.painter();
            p.rect(rect, CornerRadius::same(l.radius), l.field, edge, StrokeKind::Inside);
            let text = fit(ui, now.unwrap_or(self.hint), font(14.0), width - 46.0, 1);
            p.galley(pos2(rect.left() + 12.0, rect.center().y - text.size().y / 2.0), text, if now.is_some() { l.foreground } else { l.muted });
            icons::paint(p, icons::square(pos2(rect.right() - 28.0, rect.center().y), 16.0), Icon::ChevronDown, l.muted);
            let mut picked = None;
            Popup::menu(&response)
                .width(width)
                .gap(4.0)
                .close_behavior(PopupCloseBehavior::CloseOnClick)
                .frame(Frame::popup(ui.style()).fill(l.overlay).inner_margin(Margin::same(5)))
                .show(|ui| {
                    ui.spacing_mut().item_spacing.y = 1.0;
                    egui::ScrollArea::vertical().max_height(320.0).show(ui, |ui| {
                        for (i, o) in options.iter().enumerate() {
                            if option(ui, o.as_ref(), Some(i) == chosen).clicked() && Some(i) != chosen {
                                picked = Some(i);
                            }
                        }
                    });
                });
            if let Some(h) = self.help {
                ui.label(small(h));
            }
            picked
        })
        .inner
    }
}

/// One line of a list that drops down.
pub(crate) fn option(ui: &mut Ui, text: &str, chosen: bool) -> Response {
    let l = look();
    let width = ui.available_width();
    let galley = fit(ui, text, font(14.0), width - 44.0, 3);
    let (rect, response) = ui.allocate_exact_size(vec2(width, galley.size().y.max(20.0) + 14.0), Sense::click());
    let enabled = ui.is_enabled();
    response.widget_info(|| WidgetInfo::selected(Role::ListBoxOption, enabled, chosen, text));
    if response.hovered() || response.has_focus() {
        ui.painter().rect_filled(rect, CornerRadius::same(l.radius - 3), l.default);
    }
    ui.painter().galley(pos2(rect.left() + 10.0, rect.center().y - galley.size().y / 2.0), galley, l.foreground);
    if chosen {
        icons::paint(ui.painter(), icons::square(pos2(rect.right() - 26.0, rect.center().y), 16.0), Icon::Check, l.accent);
    }
    response
}
