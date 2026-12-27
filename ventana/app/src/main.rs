#![windows_subsystem = "windows"]
//! The program of the window: it is started by the studio, that talks to it by its standard input and output.
use std::sync::mpsc::channel;

use egui::{Context, Ui, ViewportCommand};
use raw_window_handle::{HasWindowHandle, RawWindowHandle};
use serde_json::json;
use ventana::app::{dress, App};
use ventana::link::{listen, Link};

struct Window(App);

impl eframe::App for Window {
    fn logic(&mut self, ctx: &Context, _: &mut eframe::Frame) {
        self.0.turn(ctx);
        if ctx.input(|i| i.viewport().close_requested()) && !self.0.close() {
            ctx.send_viewport_cmd(ViewportCommand::CancelClose);
            ctx.send_viewport_cmd(ViewportCommand::Minimized(false));
        }
        if self.0.leave {
            ctx.send_viewport_cmd(ViewportCommand::Close);
        }
    }

    fn ui(&mut self, ui: &mut Ui, _: &mut eframe::Frame) {
        let small = ui.input(|i| i.viewport().minimized.unwrap_or(false));
        self.0.screen(ui, small);
    }

    fn persist_egui_memory(&self) -> bool {
        false
    }
}

/// For the taskbar this program and the studio are one (taskbar_windows.go).
fn name_app() {
    let id: Vec<u16> = "HCDestroyer.NodoEstudio".encode_utf16().chain([0]).collect();
    // SAFETY: the name ends in zero.
    unsafe { windows_sys::Win32::UI::Shell::SetCurrentProcessExplicitAppUserModelID(id.as_ptr()) };
}

fn main() {
    name_app();
    let icon = eframe::icon_data::from_png_bytes(include_bytes!("icon.png")).unwrap_or_default();
    let options = eframe::NativeOptions {
        viewport: egui::ViewportBuilder::default()
            .with_title("Nodo Estudio")
            .with_icon(icon)
            .with_inner_size([1280.0, 800.0])
            .with_min_inner_size([960.0, 640.0])
            .with_maximized(true),
        renderer: eframe::Renderer::Glow,
        multisampling: 0,
        ..Default::default()
    };
    let end = eframe::run_native(
        "Nodo Estudio",
        options,
        Box::new(|cc| {
            dress(&cc.egui_ctx);
            let mut link = Link::new(Box::new(std::io::stdout()));
            if let Ok(RawWindowHandle::Win32(h)) = cc.window_handle().map(|h| h.as_raw()) {
                dark(h.hwnd.get());
                link.tell(&json!({ "hello": h.hwnd.get() as u64 }));
            }
            let (to, from) = channel();
            let ctx = cc.egui_ctx.clone();
            std::thread::spawn(move || listen(std::io::stdin().lock(), &to, || ctx.request_repaint()));
            Ok(Box::new(Window(App::new(link, from))))
        }),
    );
    if let Err(e) = end {
        eprintln!("{e}");
        std::process::exit(1);
    }
}

/// The title of the window goes with the rest.
fn dark(hwnd: isize) {
    use windows_sys::Win32::Graphics::Dwm::{DwmSetWindowAttribute, DWMWA_CAPTION_COLOR, DWMWA_USE_IMMERSIVE_DARK_MODE};
    let (yes, back): (i32, u32) = (1, 0x000f0c0b);
    // SAFETY: the window is ours and the values have the size that is told.
    unsafe {
        DwmSetWindowAttribute(hwnd as _, DWMWA_USE_IMMERSIVE_DARK_MODE as u32, (&raw const yes).cast(), 4);
        DwmSetWindowAttribute(hwnd as _, DWMWA_CAPTION_COLOR as u32, (&raw const back).cast(), 4);
    }
}
