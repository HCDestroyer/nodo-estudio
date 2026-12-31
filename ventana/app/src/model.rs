//! What the studio tells: the same names as in estudio/state_windows.go. What the window does not know of a thing it changes is kept
//! in `rest` and goes back as it came.
use std::collections::HashMap;

pub use crate::model_nodo::{Nodo, Other, Quality, Target};

pub use crate::mixer_model::{Kept, MixerInput, MixerSound, MixerState, Stills};
use serde::{Deserialize, Deserializer, Serialize};
use serde_json::{Map, Value};

pub type Rest = Map<String, Value>;

use crate::border::Style;
use crate::spot::Spot;

/// Go writes an empty list as null.
pub fn list<'de, D: Deserializer<'de>, T: Deserialize<'de>>(d: D) -> Result<Vec<T>, D::Error> {
    Ok(Option::<Vec<T>>::deserialize(d)?.unwrap_or_default())
}

fn is_false(b: &bool) -> bool {
    !*b
}

fn is_zero(n: &i64) -> bool {
    *n == 0
}

fn no_width(n: &f64) -> bool {
    *n == 0.0
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Take {
    pub id: String,
    pub name: String,
    pub kind: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub group: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub device: String,
    /// Of a camera: the equipment that has its sound.
    #[serde(skip_serializing_if = "String::is_empty")]
    pub audio: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub file: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub url: String,
    #[serde(skip_serializing_if = "is_zero")]
    pub zoom: i64,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub layout: String,
    #[serde(deserialize_with = "list", skip_serializing_if = "Vec::is_empty")]
    pub parts: Vec<String>,
    #[serde(deserialize_with = "list", skip_serializing_if = "Vec::is_empty")]
    pub places: Vec<Spot>,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub back: String,
    /// How wide the place is where two inputs that touch go one into the other.
    #[serde(skip_serializing_if = "no_width")]
    pub blend: f64,
    #[serde(skip_serializing_if = "Vec::is_empty", deserialize_with = "list")]
    pub live: Vec<String>,
    #[serde(skip_serializing_if = "Vec::is_empty", deserialize_with = "list")]
    pub next: Vec<String>,
    #[serde(rename = "loop", skip_serializing_if = "is_false")]
    pub again: bool,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub title: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub subtitle: String,
    pub sound: bool,
    #[serde(skip_serializing_if = "is_false")]
    pub listen: bool,
    pub volume: i64,
    pub muted: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub mixer: Option<Mixer>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub saver: Option<Saver>,
    #[serde(flatten)]
    pub rest: Rest,
}

/// The ATEM that sends a camera.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Mixer {
    pub by: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub address: String,
    #[serde(skip_serializing_if = "HashMap::is_empty", deserialize_with = "names")]
    pub names: HashMap<String, Named>,
}

fn names<'de, D: Deserializer<'de>>(d: D) -> Result<HashMap<String, Named>, D::Error> {
    Ok(Option::deserialize(d)?.unwrap_or_default())
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Named {
    pub title: String,
    pub subtitle: String,
    #[serde(skip_serializing_if = "Vec::is_empty", deserialize_with = "list")]
    pub live: Vec<String>,
    #[serde(skip_serializing_if = "Vec::is_empty", deserialize_with = "list")]
    pub next: Vec<String>,
}

/// A moving background.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Saver {
    pub style: String,
    pub text: String,
    pub color: String,
    pub clock: bool,
    #[serde(deserialize_with = "list")]
    pub items: Vec<Item>,
}

/// A picture or a video of the advertising.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Item {
    pub file: String,
    pub name: String,
    pub video: bool,
    pub seconds: i64,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Mic {
    pub id: String,
    pub name: String,
    pub device: String,
    #[serde(skip_serializing_if = "is_false")]
    pub system: bool,
    pub volume: i64,
    pub muted: bool,
    #[serde(rename = "delayMs")]
    pub delay_ms: i64,
    #[serde(skip_serializing_if = "is_false")]
    pub listen: bool,
    #[serde(flatten)]
    pub rest: Rest,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Ears {
    pub device: String,
    pub name: String,
    pub program: bool,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Output {
    pub address: String,
    pub kbps: i64,
    pub height: i64,
    pub fps: i64,
    pub record_on_air: bool,
    pub folder: String,
    #[serde(deserialize_with = "list")]
    pub off: Vec<String>,
    #[serde(deserialize_with = "list")]
    pub more: Vec<String>,
    pub startup: bool,
    pub auto_quality: bool,
    pub emergency_cut: bool,
    pub light: bool,
    pub keep_sync: bool,
    #[serde(flatten)]
    pub rest: Rest,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Step {
    #[serde(rename = "do")]
    pub what: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub id: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub kind: String,
    #[serde(skip_serializing_if = "is_zero")]
    pub n: i64,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub url: String,
}

/// A button of the panel of buttons.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Pad {
    pub id: String,
    pub name: String,
    pub color: String,
    pub key: String,
    #[serde(deserialize_with = "list")]
    pub steps: Vec<Step>,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Replay {
    pub on: bool,
    pub seconds: i64,
    #[serde(deserialize_with = "list")]
    pub sources: Vec<String>,
    pub last: i64,
    pub speed: i64,
    pub tag: bool,
    #[serde(flatten)]
    pub rest: Rest,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Clip {
    pub id: String,
    pub name: String,
    pub at: i64,
    pub kept: bool,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Playing {
    pub name: String,
    pub ends: i64,
}

/// What is kept in memory to be seen again.
#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Again {
    pub held: HashMap<String, i64>,
    #[serde(deserialize_with = "list")]
    pub failed: Vec<String>,
    pub busy: String,
    pub playing: Option<Playing>,
    #[serde(deserialize_with = "list")]
    pub clips: Vec<Clip>,
    pub most: i64,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Panel {
    pub id: String,
    pub name: String,
    pub takes: i64,
    pub used: i64,
    pub open: bool,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Air {
    pub since: i64,
    pub mbps: f64,
    pub kbps: i64,
    pub broken: i64,
    pub why: String,
    pub ending: bool,
    pub many: bool,
    pub behind_sec: f64,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Recording {
    pub since: i64,
    pub ending: bool,
}

/// A connection of this computer.
#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Network {
    pub id: String,
    pub name: String,
    pub kind: String,
    pub extra: bool,
    pub on: bool,
    pub state: String,
    pub mbps: f64,
    pub gives: f64,
    pub rtt_ms: f64,
    pub loss: f64,
    pub share: f64,
    pub mb: f64,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Check {
    pub id: String,
    pub state: String,
    pub why: String,
    #[serde(deserialize_with = "list")]
    pub about: Vec<String>,
    pub value: f64,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Review {
    pub checks: Option<Vec<Check>>,
    pub at: i64,
    pub running: bool,
}

/// Something that goes on air by itself: a file, or a take.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Entry {
    #[serde(skip_serializing_if = "String::is_empty")]
    pub take: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub file: String,
    #[serde(skip_serializing_if = "String::is_empty")]
    pub name: String,
    /// A camera of the ATEM.
    #[serde(skip_serializing_if = "is_zero")]
    pub input: i64,
    pub seconds: i64,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Playlist {
    pub id: String,
    pub name: String,
    pub random: bool,
    #[serde(deserialize_with = "list")]
    pub items: Vec<Entry>,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Block {
    #[serde(deserialize_with = "list")]
    pub days: Vec<i64>,
    pub at: String,
    pub list: String,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Voice {
    pub mic: String,
    pub take: String,
    #[serde(skip_serializing_if = "is_zero")]
    pub input: i64,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct AutoCameras {
    #[serde(deserialize_with = "list")]
    pub steps: Vec<Entry>,
    pub random: bool,
    pub cut: bool,
    pub way: String,
    #[serde(deserialize_with = "list")]
    pub voices: Vec<Voice>,
    pub wide: String,
    pub least_sec: i64,
    #[serde(skip_serializing_if = "is_zero")]
    pub wide_input: i64,
    /// When the same one speaks for so long, everyone is seen for a moment.
    pub rest_sec: i64,
    /// After a change by hand, it goes on by itself.
    pub back_sec: i64,
    pub vary: bool,
    #[serde(flatten)]
    pub rest: Rest,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct AutoChannel {
    #[serde(deserialize_with = "list")]
    pub lists: Vec<Playlist>,
    pub list: String,
    #[serde(deserialize_with = "list")]
    pub blocks: Vec<Block>,
    pub exact: bool,
    pub fade: bool,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct AutoAds {
    #[serde(deserialize_with = "list")]
    pub items: Vec<Entry>,
    pub every_min: i64,
    pub count: i64,
}

/// What the studio does by itself.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Auto {
    pub cameras: AutoCameras,
    /// The cameras of the ATEM, on their own.
    pub mixer: AutoCameras,
    /// Scenes and cameras of the ATEM in one list.
    pub both: AutoCameras,
    pub channel: AutoChannel,
    pub ads: AutoAds,
    pub on: bool,
    #[serde(flatten)]
    pub rest: Rest,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Pilot {
    pub mode: String,
    pub held: bool,
    pub ads: bool,
    pub take: String,
    pub name: String,
    pub next: String,
    pub next_take: String,
    pub input: i64,
    pub next_input: i64,
    pub ends: i64,
    pub list: String,
    pub block: i64,
    pub skipped: String,
}

/// The cameras of the ATEM, that change by themselves.
#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct DeskPilot {
    pub held: bool,
    pub wait: bool,
    pub input: i64,
    pub next: i64,
    pub ends: i64,
}

/// A place for scenes that go together.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Group {
    pub name: String,
    pub color: String,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Prompter {
    pub show: bool,
    pub text: String,
    pub on: bool,
    pub pos: f64,
    pub at: i64,
    pub speed: i64,
    pub size: i64,
    pub mirror: bool,
    #[serde(flatten)]
    pub rest: Rest,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Team {
    pub name: String,
    pub color: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub logo: Option<Item>,
    pub points: i64,
    pub extra: i64,
    #[serde(flatten)]
    pub rest: Rest,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Score {
    pub sport: String,
    pub home: Team,
    pub away: Team,
    pub period: i64,
    pub added: i64,
    pub timed: bool,
    pub ad_way: String,
    pub ad_word: String,
    pub ad_every: i64,
    pub ad_goal: bool,
    #[serde(flatten)]
    pub rest: Rest,
}

/// The time of a match or of a stopwatch: what it had when it was last touched, and when that was.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Watch {
    pub on: bool,
    pub ms: i64,
    pub at: i64,
    pub down: bool,
    pub length: i64,
    #[serde(flatten)]
    pub rest: Rest,
}

/// A piece of a design, in parts of a hundred of the picture.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Layer {
    pub id: String,
    pub name: String,
    pub kind: String,
    pub x: f64,
    pub y: f64,
    pub w: f64,
    pub h: f64,
    pub hidden: bool,
    pub locked: bool,
    pub opacity: i64,
    pub radius: f64,
    pub color: String,
    pub fit: String,
    #[serde(deserialize_with = "list")]
    pub items: Vec<Item>,
    pub text: String,
    pub font: String,
    pub bold: bool,
    pub align: String,
    pub size: f64,
    #[serde(flatten)]
    pub rest: Rest,
}

/// Something that goes over the picture.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Graphic {
    pub id: String,
    pub name: String,
    pub kind: String,
    pub on: bool,
    pub style: String,
    pub title: String,
    pub subtitle: String,
    pub follow: bool,
    pub color: String,
    pub light: bool,
    pub font: String,
    pub x: f64,
    pub y: f64,
    pub size: i64,
    pub motion: String,
    pub seconds: i64,
    pub every_min: i64,
    #[serde(deserialize_with = "list")]
    pub items: Vec<Item>,
    pub url: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub score: Option<Score>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub watch: Option<Watch>,
    #[serde(deserialize_with = "list", skip_serializing_if = "Vec::is_empty")]
    pub pages: Vec<String>,
    #[serde(skip_serializing_if = "is_zero")]
    pub page: i64,
    #[serde(deserialize_with = "list", skip_serializing_if = "Vec::is_empty")]
    pub layers: Vec<Layer>,
    #[serde(flatten)]
    pub rest: Rest,
}

#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Column {
    pub width: i64,
    #[serde(deserialize_with = "list")]
    pub stacks: Vec<Vec<String>>,
}

/// How the person arranged the screen.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Space {
    pub top: i64,
    pub tile: i64,
    pub pad: i64,
    #[serde(deserialize_with = "list")]
    pub columns: Vec<Column>,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct State {
    pub panel: String,
    pub name: String,
    pub takes: Vec<Take>,
    #[serde(deserialize_with = "list")]
    pub groups: Vec<Group>,
    pub mics: Vec<Mic>,
    pub preview: String,
    pub program: String,
    pub fade_ms: i64,
    /// How the next takes will be in the picture.
    pub fit: String,
    #[serde(deserialize_with = "list")]
    pub graphics: Vec<Graphic>,
    #[serde(deserialize_with = "list")]
    pub designs: Vec<Graphic>,
    #[serde(deserialize_with = "list")]
    pub styles: Vec<Style>,
    pub output: Output,
    pub ears: Ears,
    pub space: Space,
    pub auto: Auto,
    pub replay: Replay,
    pub prompter: Prompter,
    #[serde(deserialize_with = "list")]
    pub buttons: Vec<Pad>,
    pub reel: String,
    pub has: HashMap<String, bool>,
    /// Of the picture of each take, as it comes.
    pub sizes: HashMap<String, [i64; 2]>,
    pub air: Option<Air>,
    pub nodo: Option<Nodo>,
    #[serde(deserialize_with = "list")]
    pub panels: Vec<Panel>,
    pub cut: bool,
    #[serde(deserialize_with = "list")]
    pub lost_nets: Vec<String>,
    pub pilot: Option<Pilot>,
    pub desk_pilot: Option<DeskPilot>,
    #[serde(deserialize_with = "list")]
    pub lit: Vec<String>,
    pub mixer: Option<MixerState>,
    pub recording: Option<Recording>,
    #[serde(deserialize_with = "list")]
    pub networks: Vec<Network>,
    pub review: Review,
    pub encoder: String,
    pub folder: String,
    #[serde(rename = "freeGB")]
    pub free_gb: f64,
    pub late: f64,
    pub notice: String,
    pub again: Again,
    pub save_error: bool,
    pub ears_held: bool,
    pub version: String,
    pub restart: bool,
    pub closing: bool,
    pub no_web: bool,
    pub warming: bool,
    pub making: Option<Making>,
}

/// An animation that is being made for the graphics.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Making {
    pub name: String,
    pub percent: i64,
}

impl State {
    pub fn take(&self, id: &str) -> Option<&Take> {
        self.takes.iter().find(|t| t.id == id)
    }

    /// Which of the small pictures is the one of the program.
    pub fn program_cell(&self) -> usize {
        self.takes.iter().position(|t| t.id == self.program).unwrap_or(self.takes.len())
    }

    pub fn live(&self) -> bool {
        self.air.is_some() || self.recording.is_some()
    }
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Use {
    pub cpu: f64,
    pub mb: f64,
    pub gpu: f64,
    pub encode: f64,
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Machine {
    pub all: Use,
    pub own: Use,
    #[serde(rename = "totalMB")]
    pub total_mb: f64,
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Stats {
    pub ready: bool,
    pub machine: Machine,
    pub fps: f64,
    #[serde(rename = "drawMs")]
    pub draw_ms: f64,
    #[serde(rename = "lostPct")]
    pub lost_pct: f64,
    #[serde(rename = "recMB")]
    pub rec_mb: f64,
    #[serde(rename = "recLeft")]
    pub rec_left: f64,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Device {
    pub id: String,
    pub name: String,
}

/// A camera and the sound that comes by its cable: to open it with the picture, or alone.
#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Camera {
    pub id: String,
    pub name: String,
    pub sound: String,
    pub mic: String,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Devices {
    #[serde(deserialize_with = "list")]
    pub cameras: Vec<Camera>,
    #[serde(deserialize_with = "list")]
    pub sounds: Vec<Device>,
    #[serde(deserialize_with = "list")]
    pub screens: Vec<Device>,
    #[serde(deserialize_with = "list")]
    pub windows: Vec<Device>,
    #[serde(deserialize_with = "list")]
    pub mics: Vec<Device>,
    #[serde(deserialize_with = "list")]
    pub speakers: Vec<Device>,
    pub playing: String,
}
