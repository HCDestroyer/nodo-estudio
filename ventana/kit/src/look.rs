//! Colours, measures and letters. One look at a time, the same for every window of the program.
use std::cell::Cell;
use std::sync::Arc;

use egui::epaint::text::{FontData, FontDefinitions, FontTweak, LayoutJob};
use egui::{Color32, Context, CornerRadius, FontFamily, FontId, Galley, RichText, Stroke, Ui};

/// The tokens of HeroUI with the values of a program.
#[derive(Clone, Debug, PartialEq)]
pub struct Look {
    pub dark: bool,
    pub background: Color32,
    pub foreground: Color32,
    pub surface: Color32,
    pub surface_secondary: Color32,
    pub surface_tertiary: Color32,
    pub overlay: Color32,
    pub field: Color32,
    pub field_border: Color32,
    /// The back of a quiet button.
    pub default: Color32,
    pub border: Color32,
    pub separator: Color32,
    pub muted: Color32,
    pub accent: Color32,
    pub accent_foreground: Color32,
    pub danger: Color32,
    pub danger_foreground: Color32,
    pub danger_text: Color32,
    pub warning: Color32,
    pub warning_soft: Color32,
    /// The part of a slider that is behind the handle, when it is not the accent.
    pub fader: Color32,
    pub radius: u8,
    pub radius_card: u8,
}

const fn rgb(v: u32) -> Color32 {
    Color32::from_rgb((v >> 16) as u8, (v >> 8) as u8, v as u8)
}

impl Look {
    /// A dark room: the pictures are the brightest thing on the screen.
    pub const NODO: Look = Look {
        dark: true,
        background: rgb(0x0b0c0f),
        foreground: rgb(0xf3f4f6),
        surface: rgb(0x14161a),
        surface_secondary: rgb(0x1f2228),
        surface_tertiary: rgb(0x2b2f37),
        overlay: rgb(0x1a1c21),
        field: rgb(0x1f2228),
        field_border: rgb(0x3a3f48),
        default: rgb(0x262a31),
        border: rgb(0x2b2f37),
        separator: rgb(0x22252b),
        muted: rgb(0xa9b0bb),
        accent: rgb(0xb8ff3d),
        accent_foreground: rgb(0x0b0c0f),
        danger: rgb(0xcf2a2e),
        danger_foreground: Color32::WHITE,
        danger_text: rgb(0xff7b7d),
        warning: rgb(0xffc53d),
        warning_soft: rgb(0x2a2310),
        fader: rgb(0x6f7682),
        radius: 10,
        radius_card: 14,
    };

    /// The "Cine" look of ReelStore, dark.
    pub const CINE: Look = Look {
        dark: true,
        background: rgb(0x0a0a12),
        foreground: rgb(0xf4f3ff),
        surface: rgb(0x13131f),
        surface_secondary: rgb(0x1d1d2e),
        surface_tertiary: rgb(0x26263a),
        overlay: rgb(0x13131f),
        field: rgb(0x1d1d2e),
        field_border: rgb(0x3a3a55),
        default: rgb(0x1d1d2e),
        border: rgb(0x26263a),
        separator: rgb(0x20202f),
        muted: rgb(0xa09fbf),
        accent: rgb(0x5b4bf0),
        accent_foreground: Color32::WHITE,
        danger: rgb(0xd6204a),
        danger_foreground: Color32::WHITE,
        danger_text: rgb(0xff8aa3),
        warning: rgb(0xf59e0b),
        warning_soft: rgb(0x2c2210),
        fader: rgb(0x7a79a0),
        radius: 14,
        radius_card: 24,
    };
}

thread_local!(static LOOK: Cell<&'static Look> = const { Cell::new(&Look::NODO) });

/// The look in use.
pub fn look() -> &'static Look {
    LOOK.get()
}

pub fn set_look(look: &'static Look) {
    LOOK.set(look);
}

const STRONG: &str = "strong";
const HEAVY: &str = "heavy";

pub fn font(size: f32) -> FontId {
    FontId::proportional(size)
}

pub fn semibold(size: f32) -> FontId {
    FontId::new(size, FontFamily::Name(STRONG.into()))
}

pub fn bold(size: f32) -> FontId {
    FontId::new(size, FontFamily::Name(HEAVY.into()))
}

pub fn heading(text: impl Into<String>) -> RichText {
    RichText::new(text).font(semibold(16.0))
}

pub fn body(text: impl Into<String>) -> RichText {
    RichText::new(text).font(font(14.0))
}

pub fn muted(text: impl Into<String>) -> RichText {
    body(text).color(look().muted)
}

pub fn small(text: impl Into<String>) -> RichText {
    RichText::new(text).font(font(12.5)).color(look().muted)
}

/// A text laid out to fit a width: at most `rows` lines, with an ellipsis if there is more. Its colour is given when it is painted.
pub fn fit(ui: &Ui, text: &str, font: FontId, width: f32, rows: usize) -> Arc<Galley> {
    let mut job = LayoutJob::simple(text.to_owned(), font, Color32::PLACEHOLDER, width.max(8.0));
    job.wrap.max_rows = rows;
    job.wrap.break_anywhere = rows == 1;
    ui.painter().layout_job(job)
}

pub fn text_width(ui: &Ui, text: &str, font: FontId) -> f32 {
    ui.painter().layout_no_wrap(text.to_owned(), font, Color32::PLACEHOLDER).size().x
}

/// Puts the look and the letters in a window. `fonts` are the files of the regular, semibold and bold letters, the first that can be
/// read of each; without them the ones of egui are used.
pub fn install(ctx: &Context, fonts: [&[&str]; 3]) {
    let mut defs = FontDefinitions::default();
    let fallback = defs.families.get(&FontFamily::Proportional).cloned().unwrap_or_default();
    let mut regular = None;
    for (name, files) in ["regular", STRONG, HEAVY].into_iter().zip(fonts) {
        let read = files.iter().find_map(|f| std::fs::read(f).ok());
        let mut family = Vec::new();
        if let Some(bytes) = read {
            defs.font_data.insert(name.to_owned(), Arc::new(FontData::from_owned(bytes).tweak(FontTweak { y_offset_factor: -0.09, ..Default::default() })));
            family.push(name.to_owned());
            if name == "regular" {
                regular = Some(name.to_owned());
            }
        } else {
            family.extend(regular.clone());
        }
        family.extend(fallback.iter().cloned());
        let key = if name == "regular" { FontFamily::Proportional } else { FontFamily::Name(name.into()) };
        defs.families.insert(key, family);
    }
    ctx.set_fonts(defs);

    let l = look();
    let theme = if l.dark { egui::Theme::Dark } else { egui::Theme::Light };
    ctx.set_theme(theme);
    ctx.style_mut_of(theme, |s| {
        s.animation_time = 0.12;
        s.spacing.item_spacing = egui::vec2(8.0, 8.0);
        s.spacing.interact_size = egui::vec2(36.0, 36.0);
        s.spacing.scroll = egui::style::ScrollStyle::thin();
        s.interaction.selectable_labels = false;
        s.interaction.tooltip_delay = 0.4;
        s.text_styles.insert(egui::TextStyle::Body, font(14.0));
        s.text_styles.insert(egui::TextStyle::Button, font(14.0));
        s.text_styles.insert(egui::TextStyle::Small, font(12.5));
        let v = &mut s.visuals;
        v.panel_fill = l.background;
        v.window_fill = l.overlay;
        v.extreme_bg_color = l.field;
        v.faint_bg_color = l.surface_secondary;
        v.override_text_color = None;
        v.hyperlink_color = l.accent;
        v.selection.bg_fill = l.accent.gamma_multiply(0.32);
        v.selection.stroke = Stroke::new(1.0, l.foreground);
        v.text_cursor.stroke = Stroke::new(1.5, l.accent);
        v.window_stroke = Stroke::new(1.0, l.border);
        v.window_corner_radius = CornerRadius::same(l.radius_card);
        v.menu_corner_radius = CornerRadius::same(l.radius);
        for (w, fill) in [
            (&mut v.widgets.noninteractive, l.surface),
            (&mut v.widgets.inactive, l.default),
            (&mut v.widgets.hovered, l.surface_tertiary),
            (&mut v.widgets.active, l.surface_tertiary),
            (&mut v.widgets.open, l.surface_secondary),
        ] {
            w.bg_fill = fill;
            w.weak_bg_fill = fill;
            w.corner_radius = CornerRadius::same(l.radius);
            w.fg_stroke.color = l.foreground;
        }
        v.widgets.noninteractive.bg_stroke = Stroke::new(1.0, l.separator);
    });
}
