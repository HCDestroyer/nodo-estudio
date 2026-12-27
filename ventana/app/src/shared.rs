//! The memory that this program and the studio both see, with the small pictures of the takes (native_windows.go).
use egui::ColorImage;

pub const CELL: [usize; 2] = [320, 180];
pub const COLS: usize = 4;
pub const ROWS: usize = 9;
/// The size of what the studio draws for this window.
pub const LARGE: [usize; 2] = [1280, 720];
const HEAD: usize = 64;

pub struct Sheets {
    at: *const u8,
    size: [usize; 2],
}

// It is only read, and what is written meanwhile is noticed.
unsafe impl Send for Sheets {}

impl Sheets {
    #[cfg(windows)]
    pub fn open(name: &str, size: [usize; 2]) -> Option<Self> {
        use windows_sys::Win32::System::Memory::{MapViewOfFile, OpenFileMappingW, FILE_MAP_READ};
        let wide: Vec<u16> = name.encode_utf16().chain([0]).collect();
        // SAFETY: the name ends in zero; the mapping lives until this program ends.
        let at = unsafe {
            let h = OpenFileMappingW(FILE_MAP_READ, 0, wide.as_ptr());
            if h.is_null() {
                return None;
            }
            MapViewOfFile(h, FILE_MAP_READ, 0, 0, 0).Value
        };
        (!at.is_null()).then_some(Sheets { at: at.cast(), size })
    }

    #[cfg(not(windows))]
    pub fn open(_: &str, _: [usize; 2]) -> Option<Self> {
        None
    }

    /// The last picture; nothing if it was being written. With `glass`, what is see-through in it stays so.
    pub fn read(&self, glass: bool) -> Option<ColorImage> {
        use std::sync::atomic::{fence, AtomicU32, Ordering};
        let [w, most] = self.size;
        // SAFETY: the memory has the head and the room for all the rows; the count tells whether it changed while it was read.
        unsafe {
            let count = &*self.at.cast::<AtomicU32>();
            let before = count.load(Ordering::Acquire);
            let h = self.at.add(4).cast::<u32>().read_volatile() as usize;
            if before % 2 == 1 || h == 0 || h > most {
                return None;
            }
            let m = crate::link::picture(w, h, std::slice::from_raw_parts(self.at.add(HEAD), w * h * 4), glass);
            fence(Ordering::Acquire);
            (count.load(Ordering::Relaxed) == before).then_some(m)
        }
    }
}
