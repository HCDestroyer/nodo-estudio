//! How the screen is arranged: columns with stacks of panels (as in ui/space.ts). The program checks it again before saving it.
use crate::model::{Column, Space};

pub const DOCKS: [(&str, &str); 9] = [
    ("scenes", "Escenas"),
    ("buttons", "Botones"),
    ("replay", "Repetición"),
    ("sound", "Sonido"),
    ("graphics", "Gráficos en pantalla"),
    ("score", "Marcador"),
    ("words", "Letras"),
    ("prompter", "Apuntador"),
    ("mixer", "ATEM"),
];
pub const MOST: usize = 3;
const NARROWEST: i64 = 20;

/// As they come, in points.
pub const TILE: i64 = 184;
pub const PAD: i64 = 108;

pub fn dock_name(id: &str) -> &'static str {
    DOCKS.iter().find(|d| d.0 == id).map_or("", |d| d.1)
}

/// Where a panel is left.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Spot {
    /// Before the stack `at` of a column.
    At { col: usize, at: usize },
    /// In a stack, with others.
    Join { col: usize, at: usize },
    /// In a column of its own, before this one.
    Side(usize),
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Step {
    Left,
    Right,
    Up,
    Down,
    Join,
    Apart,
}

fn tidy(space: &Space, cols: Vec<Column>) -> Space {
    let mut columns: Vec<Column> = cols
        .into_iter()
        .map(|mut c| {
            c.stacks.retain(|s| !s.is_empty());
            c
        })
        .filter(|c| !c.stacks.is_empty())
        .collect();
    let n = columns.len();
    if n > MOST || n == 0 {
        return space.clone();
    }
    if n != space.columns.len() {
        for c in &mut columns {
            c.width = 100 / n as i64;
        }
        columns[0].width += 100 % n as i64;
    }
    Space { columns, ..space.clone() }
}

/// The places are those of before the panel leaves its own.
pub fn put(space: &Space, id: &str, to: Spot) -> Space {
    let mut cols: Vec<Column> = space.columns.clone();
    for s in cols.iter_mut().flat_map(|c| &mut c.stacks) {
        s.retain(|x| x != id);
    }
    match to {
        Spot::Side(at) => cols.insert(at.min(cols.len()), Column { width: 0, stacks: vec![vec![id.to_owned()]] }),
        Spot::Join { col, at } => {
            if let Some(s) = cols.get_mut(col).and_then(|c| c.stacks.get_mut(at)) {
                s.push(id.to_owned());
            }
        }
        Spot::At { col, at } => {
            if let Some(c) = cols.get_mut(col) {
                c.stacks.insert(at.min(c.stacks.len()), vec![id.to_owned()]);
            }
        }
    }
    tidy(space, cols)
}

/// One step without the mouse. Nothing when there is nowhere to go.
pub fn step(space: &Space, id: &str, how: Step) -> Option<Space> {
    let has = |s: &Vec<String>| s.iter().any(|x| x == id);
    let col = space.columns.iter().position(|c| c.stacks.iter().any(has))?;
    let stacks = &space.columns[col].stacks;
    let at = stacks.iter().position(has)?;
    let shared = stacks[at].len() > 1;
    let last = space.columns.len() - 1;
    let more = space.columns.len() < MOST && (shared || stacks.len() > 1);
    let to = match how {
        Step::Left if col > 0 => Spot::At { col: col - 1, at: space.columns[col - 1].stacks.len() },
        Step::Left if more => Spot::Side(0),
        Step::Right if col < last => Spot::At { col: col + 1, at: space.columns[col + 1].stacks.len() },
        Step::Right if more => Spot::Side(last + 1),
        Step::Up if shared => Spot::At { col, at },
        Step::Up if at > 0 => Spot::At { col, at: at - 1 },
        Step::Down | Step::Apart if shared => Spot::At { col, at: at + 1 },
        Step::Down if at + 1 < stacks.len() => Spot::At { col, at: at + 2 },
        Step::Join if !shared && stacks.len() > 1 => Spot::Join { col, at: if at > 0 { at - 1 } else { 1 } },
        _ => return None,
    };
    Some(put(space, id, to))
}

/// Column `i` gets this much more, in %, from the one at its right.
pub fn widen(space: &Space, i: usize, by: f32) -> Space {
    let mut s = space.clone();
    if i + 1 < s.columns.len() {
        let (a, b) = (s.columns[i].width, s.columns[i + 1].width);
        let d = (by.round() as i64).max(NARROWEST - a).min(b - NARROWEST);
        s.columns[i].width = a + d;
        s.columns[i + 1].width = b - d;
    }
    s
}

#[cfg(test)]
mod tests {
    use super::*;

    fn first() -> Space {
        let st = |ids: &[&str]| ids.iter().map(|s| s.to_string()).collect::<Vec<_>>();
        Space {
            columns: vec![
                Column { width: 67, stacks: vec![st(&["scenes", "buttons", "replay"]), st(&["score"])] },
                Column { width: 33, stacks: vec![st(&["sound"]), st(&["graphics"])] },
            ],
            ..Default::default()
        }
    }

    fn all(s: &Space) -> usize {
        s.columns.iter().flat_map(|c| &c.stacks).map(Vec::len).sum()
    }

    #[test]
    fn moves_without_losing_any() {
        let s = first();
        for (id, _) in DOCKS.iter().filter(|d| !["words", "prompter", "mixer"].contains(&d.0)) {
            for how in [Step::Left, Step::Right, Step::Up, Step::Down, Step::Join, Step::Apart] {
                if let Some(n) = step(&s, id, how) {
                    assert_eq!(all(&n), 6, "{id} {how:?}");
                    assert_eq!(n.columns.iter().map(|c| c.width).sum::<i64>(), 100);
                    assert!(n.columns.len() <= MOST);
                }
            }
        }
    }

    #[test]
    fn goes_where_it_is_told() {
        let s = first();
        let n = step(&s, "buttons", Step::Apart).unwrap();
        assert_eq!(n.columns[0].stacks, vec![vec!["scenes", "replay"], vec!["buttons"], vec!["score"]]);
        let n = put(&s, "graphics", Spot::Join { col: 1, at: 0 });
        assert_eq!(n.columns[1].stacks, vec![vec!["sound", "graphics"]]);
        let n = put(&s, "sound", Spot::Side(0));
        assert_eq!(n.columns.iter().map(|c| c.width).collect::<Vec<_>>(), [34, 33, 33]);
        assert_eq!(step(&s, "scenes", Step::Join), None);
    }

    #[test]
    fn gives_room_with_a_limit() {
        let s = first();
        assert_eq!(widen(&s, 0, 5.4).columns[0].width, 72);
        assert_eq!(widen(&s, 0, 90.0).columns[1].width, 20);
        assert_eq!(widen(&s, 0, -90.0).columns[0].width, 20);
    }
}
