//! What the studio tells of the server of Nodo it is joined to.
use serde::{Deserialize, Serialize};

use crate::model::list;

/// A destination of the server this studio is connected to.
#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default, rename_all = "camelCase")]
pub struct Target {
    pub id: String,
    pub name: String,
    pub platform: String,
    pub off: bool,
    pub words: bool,
    pub title: String,
    pub state: String,
    pub error: String,
    pub viewers: i64,
    pub counted: bool,
    pub watch: String,
    pub own: bool,
    pub url: String,
    pub has_key: bool,
    /// Its own quality, when it is not the one of the broadcast.
    pub quality: Option<Quality>,
}

/// How the server of Nodo sends the picture. What is zero is as it comes.
#[derive(Clone, Debug, Default, PartialEq, Serialize, Deserialize)]
#[serde(default)]
pub struct Quality {
    pub mode: String,
    pub height: i64,
    pub kbps: i64,
    pub fps: i64,
    pub vertical: bool,
}

/// A broadcast or a channel of the server.
#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Other {
    pub id: String,
    pub name: String,
    pub state: String,
}

#[derive(Clone, Debug, Default, PartialEq, Deserialize)]
#[serde(default)]
pub struct Nodo {
    pub server: String,
    pub alone: bool,
    pub trouble: String,
    pub known: bool,
    pub name: String,
    pub title: String,
    pub description: String,
    pub state: String,
    pub error: String,
    #[serde(deserialize_with = "list")]
    pub targets: Vec<Target>,
    pub links: bool,
    pub takes: bool,
    pub opening: bool,
    pub closing: bool,
    /// What follows can be changed from here.
    pub edit: bool,
    pub id: String,
    pub quality: Quality,
    pub privacy: String,
    pub clip: String,
    pub text: String,
    /// The person signed in: all of their broadcasts are here.
    pub whole: bool,
    #[serde(deserialize_with = "list")]
    pub broadcasts: Vec<Other>,
    #[serde(deserialize_with = "list")]
    pub saved: Vec<Target>,
    #[serde(deserialize_with = "list")]
    pub channels: Vec<Other>,
}
