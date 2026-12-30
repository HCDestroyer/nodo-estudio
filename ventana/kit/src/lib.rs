//! Interface components for egui: the ones of ReelStore, taken from HeroUI's measures, with the look of each program.
//!
//! A program picks its [`Look`], calls [`install`] once and draws with the pieces of this crate. Nothing here knows about any program.
mod button;
mod controls;
mod field;
pub mod icons;
#[allow(clippy::approx_constant)] // they are points of the drawings
#[rustfmt::skip]
mod icons_gen;
mod layers;
pub mod layout;
pub mod look;
mod tabs;

pub use button::{Button, Kind};
pub use controls::{checkbox, choice, meter, progress, slider, spinner, toggle, toggle_row, Slider};
pub use field::{number_text, select, Field, Select};
pub use icons::Icon;
pub use layers::{ask, context_menu, menu, toasts, Dialog, Toasts, Tone};
pub use layout::{card, flow, grid, grid_fixed, row, row_of, rows, separator};
pub use look::{body, bold, fit, font, heading, install, look, muted, semibold, set_look, small, text_width, Look};
pub use tabs::tabs;
