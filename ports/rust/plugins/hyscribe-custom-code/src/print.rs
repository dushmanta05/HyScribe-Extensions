// SPDX-License-Identifier: GPL-3.0-only

//! `CustomCSSandJS::__call()`: what each tree key prints; an internal file
//! is rebuilt from the snippet's code, as a component reads no files.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Value, context, format as fmt, hooks, options, query, urls};

use crate::code;
use crate::json::{Json, truthy};
use crate::{CustomCode, tree};

/// `ccj_settings`' `remove_comments`.
fn remove_comments() -> bool {
    let held = options::get("ccj_settings").ok().flatten();
    let Some(Value::Json(text)) = held else {
        return false;
    };
    Json::parse(&text)
        .and_then(|settings| settings.get("remove_comments").map(Json::truthy))
        .unwrap_or(false)
}

/// The snippet `file` names, as the save wrote it; empty when there is no
/// such file.
fn saved_file(file: &str) -> String {
    let Some((id, language)) = file.split_once('.') else {
        return String::new();
    };
    let id = id.parse::<u64>().ok().filter(|n| format!("{n}") == id);
    let post = id.and_then(|id| query::get_post(id).ok().flatten());
    let locale = context::get_locale().unwrap_or_default();
    match (post, language) {
        (Some(post), "css" | "js") => code::saved_file(language, &post.content, &locale),
        _ => String::new(),
    }
}

/// `CCJ_UPLOAD_URL . '/'`, the scheme left out unless
/// `ccj_default_url_protocol` says otherwise.
fn upload_url(absolute: bool) -> String {
    let dir = urls::wp_upload_dir(None).ok();
    let base = match dir {
        Some(Value::Json(text)) => Json::parse(&text)
            .and_then(|dir| dir.get("baseurl").map(Json::string))
            .unwrap_or_default(),
        _ => String::new(),
    };
    let url = format!("{base}/custom-css-js");
    match absolute {
        true => url + "/",
        false => url.replace("https://", "//").replace("http://", "//") + "/",
    }
}

/// What the key `key` prints for its files.
pub fn key(key: &str, files: &Json) -> String {
    let external = key.contains("external");
    let kind = ["html", "js", "css"]
        .into_iter()
        .find(|kind| key.contains(kind));
    let supports = |feature| context::current_theme_supports("html5", &[feature]).unwrap_or(false);
    let type_attr = match kind {
        Some("js") if !supports("script") => " type=\"text/javascript\"",
        Some("css") if !supports("style") => " type=\"text/css\"",
        _ => "",
    };
    let absolute = hooks::filter::<CustomCode>("ccj_default_url_protocol", Value::Bool(false), &[]);
    let absolute = truthy(&absolute);
    let remove = remove_comments();
    let mut out = String::new();
    for (_, file) in files.entries() {
        let file = file.string();
        if !external {
            let mut saved = saved_file(&file);
            if remove {
                saved = saved.replace(code::START, "").replace(code::END, "");
            }
            if type_attr.is_empty() {
                saved = saved
                    .replace(" type=\"text/javascript\"", "")
                    .replace(" type=\"text/css\"", "");
            }
            out.push_str(&saved);
        }
        if external && matches!(kind, Some("js" | "css")) {
            let url = fmt::esc_url(&(upload_url(absolute) + &file), None).unwrap_or_default();
            out.push_str(&match kind {
                Some("js") => format!("<script{type_attr} src=\"{url}\"></script>\n"),
                _ => format!(
                    "<link rel=\"stylesheet\" id=\"{}-css\" href=\"{url}\"{type_attr} media=\"all\" />\n",
                    fmt::esc_attr(&code::short_name(&file))
                ),
            });
        }
        if kind == Some("html") {
            let id = u64::try_from(code::intval(&file)).ok().filter(|id| *id > 0);
            let post = id.and_then(|id| query::get_post(id).ok().flatten());
            if let Some(post) = post.filter(|post| !post.content.is_empty() && post.content != "0")
            {
                out.push_str(&post.content);
            }
        }
    }
    out
}

/// The callback on each action a tree key prints on: the keys of the
/// action that fired, in the tree's order.
pub fn print(_: Vec<Value>) -> Result<Value, String> {
    let fired = hooks::current().unwrap_or_default();
    let mut out = String::new();
    for (name, files) in tree::read() {
        if tree::action(&name).is_some_and(|(action, _)| action == fired) {
            out.push_str(&key(&name, &files));
        }
    }
    Ok(Value::Text(out))
}
