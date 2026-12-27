//! The studio writes a state with something in every field (estudio/contract_test.go). Here nothing of it may be missing:
//! what this window calls by another name would stay empty, without any other sign.
use serde_json::Value;
use ventana::model::State;

#[test]
fn every_field_of_the_window_is_filled_by_the_studio() {
    let all: Value = serde_json::from_str(include_str!("contrato.json")).unwrap();
    let state: State = serde_json::from_value(all).expect("the window cannot read the state");
    let seen = format!("{state:#?}");
    let mut path: Vec<&str> = Vec::new();
    let mut empty = Vec::new();
    for line in seen.lines() {
        let deep = (line.len() - line.trim_start().len()) / 4;
        path.truncate(deep);
        let text = line.trim().trim_end_matches(',');
        let (name, value) = text.split_once(": ").unwrap_or((text, ""));
        path.push(name);
        if matches!(value, "0" | "0.0" | "false" | "\"\"" | "None" | "[]" | "{}") && name != "rest" {
            empty.push(path.join(" "));
        }
    }
    assert!(empty.is_empty(), "the studio does not send these:\n{}", empty.join("\n"));
}
