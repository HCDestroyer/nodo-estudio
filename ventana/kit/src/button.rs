//! The button: every kind and size that the programs use, with the words whole.
use crate::icons::{self, Icon};
use crate::look::{fit, font, look, semibold};
use egui::{lerp, pos2, vec2, Color32, CornerRadius, Response, Role, Sense, Stroke, StrokeKind, Ui, WidgetInfo};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Kind {
    /// The one thing to press.
    Primary,
    Secondary,
    Ghost,
    Danger,
    /// Chosen among several, or lit: light on dark.
    Lit,
}

#[must_use = "call show()"]
pub struct Button<'a> {
    text: &'a str,
    name: Option<&'a str>,
    icon: Option<Icon>,
    after: Option<Icon>,
    kind: Kind,
    height: f32,
    min_width: f32,
    size: f32,
    pad: f32,
    icon_size: f32,
    strong: bool,
    full: bool,
    rows: usize,
    enabled: bool,
    selected: Option<bool>,
    colors: Option<(Color32, Color32)>,
    tip: Option<&'a str>,
}

impl<'a> Button<'a> {
    pub fn new(text: &'a str) -> Self {
        Button {
            text,
            name: None,
            icon: None,
            after: None,
            kind: Kind::Primary,
            height: 36.0,
            min_width: 0.0,
            size: 14.0,
            pad: 16.0,
            icon_size: 16.0,
            strong: true,
            full: false,
            rows: 3,
            enabled: true,
            selected: None,
            colors: None,
            tip: None,
        }
    }

    pub fn secondary(text: &'a str) -> Self {
        Self::new(text).kind(Kind::Secondary)
    }

    pub fn ghost(text: &'a str) -> Self {
        Self::new(text).kind(Kind::Ghost)
    }

    /// Only an icon: `name` is what it says to who cannot see it, and the help under the pointer.
    pub fn icon_only(icon: Icon, name: &'a str) -> Self {
        let mut b = Self::new("").kind(Kind::Ghost).icon(icon);
        b.name = Some(name);
        b.tip = Some(name);
        b.icon_size = 18.0;
        b
    }

    pub fn kind(mut self, kind: Kind) -> Self {
        self.kind = kind;
        self
    }

    pub fn icon(mut self, icon: Icon) -> Self {
        self.icon = Some(icon);
        self
    }

    pub fn after(mut self, icon: Icon) -> Self {
        self.after = Some(icon);
        self
    }

    /// What it does, when the text alone does not say it.
    pub fn name(mut self, name: &'a str) -> Self {
        self.name = Some(name);
        self
    }

    pub fn tip(mut self, tip: &'a str) -> Self {
        self.tip = Some(tip);
        self
    }

    pub fn small(mut self) -> Self {
        self.height = 32.0;
        self.pad = 12.0;
        self
    }

    pub fn big(mut self) -> Self {
        self.height = 56.0;
        self.size = 17.0;
        self.pad = 22.0;
        self.icon_size = 21.0;
        self
    }

    pub fn height(mut self, height: f32) -> Self {
        self.height = height;
        self
    }

    pub fn text_size(mut self, size: f32) -> Self {
        self.size = size;
        self
    }

    pub fn min_width(mut self, width: f32) -> Self {
        self.min_width = width;
        self
    }

    /// Takes all the width there is.
    pub fn full(mut self) -> Self {
        self.full = true;
        self
    }

    pub fn rows(mut self, rows: usize) -> Self {
        self.rows = rows;
        self
    }

    pub fn enabled(mut self, enabled: bool) -> Self {
        self.enabled = enabled;
        self
    }

    /// One that stays pressed.
    pub fn selected(mut self, on: bool) -> Self {
        self.selected = Some(on);
        self
    }

    pub fn colors(mut self, back: Color32, ink: Color32) -> Self {
        self.colors = Some((back, ink));
        self
    }

    fn paints(&self) -> (Color32, Color32, Color32) {
        let l = look();
        if let Some((back, ink)) = self.colors {
            return (back, back.lerp_to_gamma(Color32::WHITE, 0.12), ink);
        }
        match self.kind {
            Kind::Primary => (l.accent, l.accent.lerp_to_gamma(Color32::WHITE, 0.25), l.accent_foreground),
            Kind::Secondary => (l.default, l.surface_tertiary.lerp_to_gamma(Color32::WHITE, 0.05), l.foreground),
            Kind::Ghost => (Color32::TRANSPARENT, l.default, l.foreground),
            Kind::Danger => (l.danger, l.danger.lerp_to_gamma(Color32::WHITE, 0.12), l.danger_foreground),
            Kind::Lit => (l.foreground, Color32::WHITE, l.background),
        }
    }

    pub fn clicked(self, ui: &mut Ui) -> bool {
        self.show(ui).clicked()
    }

    pub fn show(self, ui: &mut Ui) -> Response {
        let bare = self.text.is_empty();
        let gap = if bare { 0.0 } else { 8.0 };
        let icons = [self.icon, self.after].iter().flatten().count() as f32 * (self.icon_size + gap);
        let pad = if bare { (self.height - self.icon_size) / 2.0 } else { self.pad };
        let room = if ui.layout().is_horizontal() { ui.max_rect().width() } else { ui.available_width() };
        let letter = if self.strong { semibold(self.size) } else { font(self.size) };
        let galley = fit(ui, self.text, letter, (room - 2.0 * pad - icons).max(24.0), self.rows);
        let natural = galley.size().x + icons + 2.0 * pad - if bare { gap } else { 0.0 };
        let width = if self.full { ui.available_width() } else { natural.max(self.min_width) };
        let size = vec2(width, self.height.max(galley.size().y + 12.0));
        let enabled = self.enabled && ui.is_enabled();
        let (rect, mut response) = ui.allocate_exact_size(size, if enabled { Sense::click() } else { Sense::hover() });
        let name = self.name.unwrap_or(self.text);
        response.widget_info(|| match self.selected {
            Some(on) => WidgetInfo::selected(Role::Button, enabled, on, name),
            None => WidgetInfo::labeled(Role::Button, enabled, name),
        });
        if ui.is_rect_visible(rect) {
            let (back, over, ink) = self.paints();
            let dim = if enabled { 1.0 } else { 0.45 };
            let heat = ui.ctx().animate_bool(response.id.with("over"), enabled && response.hovered());
            let press = if response.is_pointer_button_down_on() { 0.985 } else { 1.0 };
            let shape = egui::Rect::from_center_size(rect.center(), rect.size() * press);
            let round = CornerRadius::same(look().radius.min((self.height / 2.0) as u8));
            let fill = Color32::from_rgba_premultiplied(
                lerp(back.r() as f32..=over.r() as f32, heat) as u8,
                lerp(back.g() as f32..=over.g() as f32, heat) as u8,
                lerp(back.b() as f32..=over.b() as f32, heat) as u8,
                lerp(back.a() as f32..=over.a() as f32, heat) as u8,
            );
            let p = ui.painter();
            p.rect_filled(shape, round, fill.gamma_multiply(dim));
            if response.has_focus() {
                p.rect_stroke(shape.expand(2.0), CornerRadius::same(look().radius + 2), Stroke::new(2.0, look().accent), StrokeKind::Outside);
            }
            let ink = ink.gamma_multiply(dim);
            let inner = galley.size().x + icons - if bare { gap } else { 0.0 };
            let mut x = (rect.center().x - inner / 2.0).max(rect.left() + pad.min(8.0));
            let mid = rect.center().y;
            if let Some(icon) = self.icon {
                icons::paint(p, icons::square(pos2(x, mid), self.icon_size), icon, ink);
                x += self.icon_size + gap;
            }
            let after = x + galley.size().x + gap;
            p.galley(pos2(x, mid - galley.size().y / 2.0), galley, ink);
            if let Some(icon) = self.after {
                icons::paint(p, icons::square(pos2(after, mid), self.icon_size), icon, ink);
            }
        }
        if let Some(tip) = self.tip {
            response = if enabled { response.on_hover_text(tip) } else { response.on_disabled_hover_text(tip) };
        }
        response
    }
}
