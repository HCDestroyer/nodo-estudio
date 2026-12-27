//! What the studio says of the ATEM.
use serde::Deserialize;

use crate::model::list;

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct MixerInput {
    pub id: i64,
    pub name: String,
    pub camera: bool,
    pub kind: String,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct MixerState {
    pub take: String,
    pub by: String,
    pub on: bool,
    pub why: String,
    pub model: String,
    #[serde(deserialize_with = "list")]
    pub inputs: Vec<MixerInput>,
    pub program: i64,
    pub preview: i64,
    pub moving: bool,
    #[serde(deserialize_with = "list")]
    pub sounds: Vec<MixerSound>,
    pub stills: Stills,
}

/// What an input adds to the sound of the ATEM. The microphones have a number for a name.
#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct MixerSound {
    pub input: i64,
    pub name: String,
    pub mic: bool,
    pub how: String,
    pub follows: bool,
    pub volume: f64,
}

/// The pictures that it keeps. Its media player shows one, that is a camera more or goes over the others.
#[derive(Clone, Debug, PartialEq, Deserialize)]
#[serde(default)]
pub struct Stills {
    /// How many fit: none if it does not say.
    pub room: i64,
    #[serde(deserialize_with = "list")]
    pub kept: Vec<Kept>,
    pub chosen: i64,
    pub over: bool,
    /// How much of the one that is going, in hundredths; -1 is that none is.
    pub sending: i64,
    pub failed: bool,
}

impl Default for Stills {
    fn default() -> Self {
        Stills { room: 0, kept: Vec::new(), chosen: -1, over: false, sending: -1, failed: false }
    }
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Kept {
    pub n: i64,
    pub name: String,
}
