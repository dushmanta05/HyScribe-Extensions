// SPDX-License-Identifier: GPL-3.0-only

//! The option `custom-css-js-tree`: active snippets' files by place
//! (`<side>-<language>-<type>-<linking>`), and `jquery` when one uses it.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{ObjectKind, SdkError, Value, json, meta, options, query, users};

use crate::code;
use crate::json::Json;

/// The option's name.
pub const OPTION: &str = "custom-css-js-tree";

/// The tree's entries in order, none when the option is missing or not an
/// array.
pub fn read() -> Vec<(String, Json)> {
    let held = options::get(OPTION).ok().flatten();
    let Some(Value::Json(text)) = held else {
        return Vec::new();
    };
    let tree = Json::parse(&text).unwrap_or(Json::Null);
    let entries = tree.entries().into_iter();
    entries.map(|(key, value)| (key, value.clone())).collect()
}

/// `print_code_actions()`: the action a key prints on and its priority,
/// none for the block editor's keys.
pub fn action(key: &str) -> Option<(String, i32)> {
    if key.contains("block") {
        return None;
    }
    let mut action = String::from(match (key.contains("admin"), key.contains("login")) {
        (_, true) => "login_",
        (true, false) => "admin_",
        (false, false) => "wp_",
    });
    action.push_str(match (key.contains("header"), key.contains("body_open")) {
        (true, _) => "head",
        (false, true) => "body_open",
        (false, false) => "footer",
    });
    let priority = if action == "wp_footer" { 40 } else { 10 };
    Some((action, priority))
}

/// The first value of a snippet's meta `key`: an array, or a string.
fn first_meta(post: u64, key: &str) -> Option<Json> {
    let values = meta::get(ObjectKind::Post, post, key).ok()?;
    match values.into_iter().next()? {
        Value::Json(text) => Json::parse(&text),
        Value::Text(text) => Some(Json::Text(text)),
        _ => None,
    }
}

/// A snippet's options as `get_options()` reads them: the defaults when it
/// has none, an empty field for one an unreadable array lacks.
fn snippet_options(post: u64) -> [String; 4] {
    let Some(stored) = first_meta(post, "options") else {
        return ["css", "header", "internal", "frontend"].map(String::from);
    };
    ["language", "type", "linking", "side"]
        .map(|field| stored.get(field).map(Json::string).unwrap_or_default())
}

/// A tree as JSON, PHP's array in order (a list when it is empty, as
/// `wp_json_encode()` writes it), `jquery` at its place among the branches.
fn encode(branches: &[(String, Vec<String>)], jquery: Option<usize>) -> String {
    let mut entries: Vec<(&str, String)> = branches
        .iter()
        .map(|(key, files)| {
            let files: Vec<String> = files.iter().map(|file| json::string(file)).collect();
            (key.as_str(), format!("[{}]", files.join(",")))
        })
        .collect();
    if let Some(at) = jquery {
        entries.insert(at, ("jquery", "true".into()));
    }
    if entries.is_empty() {
        return "[]".into();
    }
    let pairs: Vec<(&str, &str)> = entries.iter().map(|(k, v)| (*k, v.as_str())).collect();
    json::object(&pairs)
}

/// `build_search_tree()`: the published snippets' file names by place, in
/// query order; the block editor's files it also writes are left out.
pub fn rebuild() -> Result<(), SdkError> {
    let found = query::Query::new()
        .var("post_type", "\"custom-css-js\"")
        .var("post_status", "\"publish\"")
        .var("nopaging", "true")
        .posts()?;
    let mut branches: Vec<(String, Vec<String>)> = Vec::new();
    let mut jquery = None;
    for post in found.posts {
        if first_meta(post.id, "_active").is_some_and(|active| active.string() == "no") {
            continue;
        }
        let [language, kind, linking, side] = snippet_options(post.id);
        let mut file = format!("{}.{language}", post.id);
        if linking == "external" {
            let version = users::wp_rand(1, 10000)?;
            file.push_str(&format!("?v={version}"));
        }
        for side in side.split(',') {
            let key = format!("{side}-{language}-{kind}-{linking}");
            match branches.iter_mut().find(|(held, _)| *held == key) {
                Some((_, files)) => files.push(file.clone()),
                None => branches.push((key, Vec::from([file.clone()]))),
            }
        }
        let front = side.contains("frontend") || side.contains("block");
        let code = code::replace_default_comment(&post.content);
        if language == "js" && front && jquery.is_none() && code::mentions_jquery(&code) {
            jquery = Some(branches.len());
        }
    }
    options::set(OPTION, &Value::Json(encode(&branches, jquery)), None).map(|_| ())
}
