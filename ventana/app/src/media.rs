//! Small pictures of the files that the person chose. They are read apart, so that the window never waits for a disk.
use std::collections::HashMap;
use std::path::PathBuf;
use std::sync::mpsc::{channel, Receiver, Sender};

use egui::{pos2, vec2, Color32, ColorImage, Context, CornerRadius, Rect, TextureHandle, TextureOptions, Ui};
use reelstore_ui::{icons, look, Icon};
use serde_json::json;

use crate::app::App;
use crate::link::Link;
use crate::model::Item;

/// The size that a file is made to fit.
const SIZE: u32 = 480;

pub struct Thumbs {
    /// The folder where the studio keeps them.
    pub dir: PathBuf,
    all: HashMap<String, Option<TextureHandle>>,
    to: Sender<(String, ColorImage)>,
    from: Receiver<(String, ColorImage)>,
}

impl Default for Thumbs {
    fn default() -> Self {
        let (to, from) = channel();
        Thumbs { dir: PathBuf::new(), all: HashMap::new(), to, from }
    }
}

impl Thumbs {
    /// Takes in the ones that were read.
    pub fn turn(&mut self, ctx: &Context) {
        for (file, m) in self.from.try_iter() {
            self.all.insert(file, Some(ctx.load_texture("media", m, TextureOptions::LINEAR)));
        }
    }

    pub fn get(&mut self, ctx: &Context, file: &str) -> Option<&TextureHandle> {
        if !self.all.contains_key(file) {
            self.all.insert(file.to_owned(), None);
            // Only a name: what is somewhere else is not opened.
            if !file.is_empty() && !file.contains(['/', '\\']) {
                let (path, to, ctx, file) = (self.dir.join(file), self.to.clone(), ctx.clone(), file.to_owned());
                std::thread::spawn(move || {
                    if let Some(m) = read(&path) {
                        let _ = to.send((file, m));
                        ctx.request_repaint();
                    }
                });
            }
        }
        self.all.get(file)?.as_ref()
    }

    /// One of them inside a place, whole; a video or one that cannot be read has its sign.
    pub fn paint(&mut self, ui: &Ui, r: Rect, file: &str, video: bool) {
        ui.painter().rect_filled(r, CornerRadius::same(6), Color32::BLACK);
        let picture = if video { None } else { self.get(ui.ctx(), file) };
        match picture {
            Some(t) => {
                let size = t.resolution_vec2();
                let k = (r.width() / size.x).min(r.height() / size.y);
                ui.painter().image(t.id(), Rect::from_center_size(r.center(), size * k), Rect::from_min_max(pos2(0.0, 0.0), pos2(1.0, 1.0)), Color32::WHITE);
            }
            None => icons::paint(ui.painter(), Rect::from_center_size(r.center(), vec2(20.0, 20.0)), if video { Icon::Film } else { Icon::Image }, look().muted),
        }
    }
}

/// Asks for files of this computer, and gives them once the studio has its copies.
pub fn bring(link: &mut Link, kind: &'static str, then: impl FnOnce(&mut App, Vec<Item>) + 'static) {
    link.then(json!({ "do": "pick", "kind": kind }), move |app, v| {
        let paths = v.get("paths").cloned().unwrap_or_default();
        if paths.as_array().is_some_and(|p| !p.is_empty()) {
            app.link.then(json!({ "do": "media", "files": paths }), move |app, v| then(app, serde_json::from_value(v).unwrap_or_default()));
        }
    });
}

fn read(path: &std::path::Path) -> Option<ColorImage> {
    let mut r = image::ImageReader::open(path).ok()?.with_guessed_format().ok()?;
    let mut most = image::Limits::default();
    most.max_alloc = Some(256 << 20);
    r.limits(most);
    let m = r.decode().ok()?;
    let m = if m.width().max(m.height()) > SIZE { m.thumbnail(SIZE, SIZE) } else { m }.into_rgba8();
    Some(ColorImage::from_rgba_unmultiplied([m.width() as usize, m.height() as usize], m.as_raw()))
}
