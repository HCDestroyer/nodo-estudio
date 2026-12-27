//! The time: how long ago, how much is left, and what the clock of this computer says.
use std::time::{SystemTime, UNIX_EPOCH};

/// Milliseconds since 1970.
pub fn now() -> i64 {
    SystemTime::now().duration_since(UNIX_EPOCH).map_or(0, |d| d.as_millis() as i64)
}

/// 1:02:03, or 02:03 when there are no hours.
pub fn clock(seconds: f64) -> String {
    let s = seconds.max(0.0) as i64;
    let h = s / 3600;
    let rest = format!("{:02}:{:02}", s / 60 % 60, s % 60);
    if h > 0 {
        format!("{h}:{rest}")
    } else {
        rest
    }
}

/// Year, month, day, hour, minute and second of a moment, as this computer has them.
#[cfg(windows)]
pub fn local(seconds: i64) -> [u16; 6] {
    use windows_sys::Win32::Foundation::{FILETIME, SYSTEMTIME};
    use windows_sys::Win32::System::Time::{FileTimeToSystemTime, SystemTimeToTzSpecificLocalTime};
    let t = (seconds.max(0) + 11_644_473_600) as u64 * 10_000_000;
    let f = FILETIME { dwLowDateTime: t as u32, dwHighDateTime: (t >> 32) as u32 };
    // SAFETY: plain structures, all of them ours.
    let s = unsafe {
        let (mut utc, mut here): (SYSTEMTIME, SYSTEMTIME) = (std::mem::zeroed(), std::mem::zeroed());
        if FileTimeToSystemTime(&f, &mut utc) == 0 || SystemTimeToTzSpecificLocalTime(std::ptr::null(), &utc, &mut here) == 0 {
            return [0; 6];
        }
        here
    };
    [s.wYear, s.wMonth, s.wDay, s.wHour, s.wMinute, s.wSecond]
}

#[cfg(not(windows))]
pub fn local(_: i64) -> [u16; 6] {
    [0; 6]
}

pub fn hour(seconds: i64) -> String {
    let t = local(seconds);
    format!("{:02}:{:02}", t[3], t[4])
}

pub fn hour_exact(seconds: i64) -> String {
    let t = local(seconds);
    format!("{:02}:{:02}:{:02}", t[3], t[4], t[5])
}

const MONTHS: [&str; 12] = ["enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"];

/// 3 de mayo, 20:15.
pub fn day(seconds: i64) -> String {
    let t = local(seconds);
    format!("{} de {}, {:02}:{:02}", t[2], MONTHS[(t[1].clamp(1, 12) - 1) as usize], t[3], t[4])
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn says_how_long() {
        assert_eq!(clock(-3.0), "00:00");
        assert_eq!(clock(65.9), "01:05");
        assert_eq!(clock(3723.0), "1:02:03");
    }

    #[test]
    fn knows_the_day() {
        let t = local(1_700_000_000); // 14 November 2023, 22:13 UTC
        assert_eq!((t[0], t[1]), (2023, 11));
        assert!(day(1_700_000_000).contains("de noviembre"));
    }
}
