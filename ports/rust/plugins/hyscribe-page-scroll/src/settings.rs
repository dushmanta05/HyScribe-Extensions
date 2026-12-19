// SPDX-License-Identifier: AGPL-3.0-or-later

//! The instances option, `page_scroll_to_id_instances`: its fields with
//! their defaults (`plugin_options_array()`), the upgrade `upgrade_plugin()`
//! makes on `admin_init`, and the array `validate_plugin_settings()` makes
//! of the settings form.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use crate::val::{Key, Val, addslashes, int_less_than, stripslashes};

/// The option holding every instance and its settings.
pub const OPTION: &str = "page_scroll_to_id_instances";

/// The option holding the version the option was last upgraded to.
pub const VERSION_OPTION: &str = "page_scroll_to_id_version";

/// The plugin's version.
pub const VERSION: &str = "1.7.9";

/// The settings page's slug, also its option group.
pub const SLUG: &str = "page-scroll-to-id";

/// The prefix of the form's field names.
pub const PREFIX: &str = "page_scroll_to_id_";

/// The options of versions before 1.5, each with the field it fills and
/// the value it stands for when empty.
pub const OLD: [(&str, &str); 7] = [
    ("malihu_pagescroll2id_sel", "selector"),
    ("malihu_pagescroll2id_scrollSpeed", "scrollSpeed"),
    ("malihu_pagescroll2id_autoScrollSpeed", "autoScrollSpeed"),
    ("malihu_pagescroll2id_scrollEasing", "scrollEasing"),
    ("malihu_pagescroll2id_scrollingEasing", "scrollingEasing"),
    (
        "malihu_pagescroll2id_pageEndSmoothScroll",
        "pageEndSmoothScroll",
    ),
    ("malihu_pagescroll2id_layout", "layout"),
];

/// The most instances a form makes: PHP loops for as many as it is sent.
const MOST_INSTANCES: i64 = 100;

/// Each field: its key and its default, title, type, labels and texts.
fn fields() -> Vec<(Key, Val)> {
    let listed = Val::parse_json(include_str!("fields.json")).unwrap_or(Val::Null);
    let pair = |(_, entry): &(Key, Val)| {
        let key = entry.get("0").map(Val::text).unwrap_or_default();
        (Key::Str(key), entry.get("1").cloned().unwrap_or(Val::Null))
    };
    listed.entries().iter().map(pair).collect()
}

/// `mPS2id_instance_{$i}`.
pub fn instance_key(i: i64) -> String {
    format!("mPS2id_instance_{i}")
}

/// `plugin_options_array()` of instance `i`, each field's value given by
/// `value( $key, $default )`, or an error where PHP stops with one.
fn options_array<E>(i: i64, mut value: impl FnMut(&str, &Val) -> Result<Val, E>) -> Result<Val, E> {
    let mut instance = Vec::new();
    for (key, meta) in fields() {
        let key = key.text();
        let default = meta.get("value").cloned().unwrap_or(Val::Null);
        let mut field = Vec::new();
        for (name, held) in meta.entries() {
            if name.text() == "field_type" {
                let id = format!("{PREFIX}{i}_{key}");
                field.push((Key::of("id"), Val::Str(id)));
            }
            let held = match name.text() == "value" {
                true => value(&key, &default)?,
                false => held.clone(),
            };
            field.push((name.clone(), held));
        }
        instance.push((Key::Str(key), Val::Arr(field)));
    }
    Ok(Val::Arr(instance))
}

/// `plugin_options_array( 'defaults', $i )`.
pub fn defaults(i: i64) -> Val {
    let unchanged: Result<Val, ()> = options_array(i, |_, default| Ok(default.clone()));
    unchanged.unwrap_or(Val::Null)
}

/// The plugin's `$this->default`: one instance of the defaults.
pub fn default_instances() -> Val {
    Val::Arr(Vec::from([(Key::Str(instance_key(0)), defaults(0))]))
}

/// What the stored options hold, as `upgrade_plugin()` reads them.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Stored {
    /// `page_scroll_to_id_version`, none when not stored.
    pub version: Option<Val>,
    /// `page_scroll_to_id_instances`, none when not stored.
    pub instances: Option<Val>,
    /// Each option of [`OLD`], none when not stored.
    pub old: Vec<Option<Val>>,
}

/// The writes `upgrade_plugin()` makes, in its order.
#[derive(Clone, Debug, Default, PartialEq)]
pub struct Upgrade {
    /// `add_site_option( 'page_scroll_to_id_version', '1.7.9' )`.
    pub add_version: bool,
    /// `delete_plugin_old_db_options()`.
    pub delete_old: bool,
    /// `update_option( 'page_scroll_to_id_instances', … )`.
    pub instances: Option<Val>,
    /// `update_site_option( 'page_scroll_to_id_version', '1.7.9' )`.
    pub update_version: bool,
}

/// PHP stopped with a fatal error: reading an offset of a string.
#[derive(Debug)]
struct Fatal;

/// `$j[ $key ]['value']` where `isset( $j[ $key ] )`, else none.
fn held(j: &Val, key: &str) -> Result<Option<Val>, Fatal> {
    match j.get(key) {
        None | Some(Val::Null) => Ok(None),
        Some(Val::Str(_)) => Err(Fatal),
        Some(field) => Ok(Some(field.get("value").cloned().unwrap_or(Val::Null))),
    }
}

/// `upgrade_plugin()` over what is stored.
pub fn upgrade(stored: &Stored) -> Upgrade {
    let mut done = Upgrade::default();
    let current = stored.version.as_ref();
    let old = match current.is_none_or(|version| !version.truthy()) {
        true => {
            done.add_version = true;
            done.delete_old = true;
            Some(&stored.old)
        }
        false => None,
    };
    if current == Some(&Val::str(VERSION)) {
        return done;
    }
    let instances = stored.instances.clone().unwrap_or_else(default_instances);
    let count = match &instances {
        Val::Arr(entries) => entries.len(),
        _ => 1,
    };
    let mut update = Vec::new();
    for i in 0..count as i64 {
        let key = instance_key(i);
        let j = match &instances {
            Val::Arr(_) => instances.get(&key).cloned().unwrap_or(Val::Null),
            Val::Str(_) => return done,
            _ => Val::Null,
        };
        let fill = |field: &str, default: &Val| -> Result<Val, Fatal> {
            let at = OLD.iter().position(|(_, filled)| *filled == field);
            if let (Some(old), Some(at)) = (old, at) {
                let stored = old.get(at).cloned().flatten();
                return Ok(stored
                    .filter(Val::truthy)
                    .unwrap_or_else(|| default.clone()));
            }
            Ok(held(&j, field)?.unwrap_or_else(|| default.clone()))
        };
        match options_array(i, fill) {
            Ok(instance) => update.push((Key::Str(key), instance)),
            Err(Fatal) => return done,
        }
    }
    // `update_option( $name, null )`, nothing having been made, stores ''.
    done.instances = Some(match update.is_empty() {
        true => Val::str(""),
        false => Val::Arr(update),
    });
    done.update_version = true;
    done
}

/// How a field is read from the form.
enum Kind {
    /// `isset()`: `'true'` or `'false'`.
    Checkbox,
    /// `sanitize_input( 'text' )`, its default when empty.
    Text,
    /// `sanitize_input( 'number' )`: its digits.
    Number,
    /// `sanitize_input( 'class' )`.
    Class,
    /// As sent.
    Raw,
}

fn kind(key: &str, field_type: &str) -> Kind {
    match field_type {
        "checkbox" => Kind::Checkbox,
        "text-integer" => Kind::Number,
        "select" | "radio" => Kind::Raw,
        _ if key.ends_with("Class") => Kind::Class,
        _ => Kind::Text,
    }
}

/// `sanitize_html_class( $class, $fallback )`.
pub fn sanitize_html_class(class: &str, fallback: &str) -> String {
    let mut kept = String::new();
    let mut rest = class;
    while let Some(c) = rest.chars().next() {
        let pair = rest
            .get(1..3)
            .filter(|pair| pair.bytes().all(|b| b.is_ascii_hexdigit()));
        match (c, pair) {
            ('%', Some(_)) => rest = rest.get(3..).unwrap_or_default(),
            _ => {
                if c.is_ascii_alphanumeric() || c == '_' || c == '-' {
                    kept.push(c);
                }
                rest = rest.get(c.len_utf8()..).unwrap_or_default();
            }
        }
    }
    match kept.is_empty() && !fallback.is_empty() {
        true => sanitize_html_class(fallback, ""),
        false => kept,
    }
}

/// `(int) preg_replace( '/\D/', '', $val )`.
fn digits(value: Option<&Val>) -> Val {
    let text = match value {
        Some(Val::Arr(entries)) => return Val::Int(i64::from(!entries.is_empty())),
        Some(value) => value.text(),
        None => String::new(),
    };
    let kept: String = text.chars().filter(char::is_ascii_digit).collect();
    // PHP's cast stops at the largest integer.
    match kept.is_empty() {
        true => Val::Int(0),
        false => Val::Int(kept.parse().unwrap_or(i64::MAX)),
    }
}

/// One instance of the form, as `plugin_options_array( 'validate', $i )`
/// reads `$_POST` and `options.php` then unslashes it.
fn validate_instance(i: i64, post: &Val, sanitize: &mut dyn FnMut(&str) -> String) -> Val {
    let types: Vec<(String, String)> = fields()
        .into_iter()
        .map(|(key, meta)| {
            let field_type = meta.get("field_type").map(Val::text).unwrap_or_default();
            (key.text(), field_type)
        })
        .collect();
    let read = |key: &str, default: &Val| -> Result<Val, ()> {
        let field_type = types
            .iter()
            .find(|(k, _)| k == key)
            .map(|(_, t)| t.as_str());
        let sent = post.get(&format!("{PREFIX}{i}_{key}"));
        Ok(match kind(key, field_type.unwrap_or_default()) {
            Kind::Checkbox => Val::str(match sent.is_some_and(|v| *v != Val::Null) {
                true => "true",
                false => "false",
            }),
            Kind::Number => digits(sent),
            Kind::Raw => sent.cloned().unwrap_or(Val::Null),
            Kind::Text => match sent {
                Some(Val::Arr(entries)) if !entries.is_empty() => Val::str(""),
                Some(sent) if sent.truthy() => {
                    Val::Str(stripslashes(&sanitize(&addslashes(&sent.text()))))
                }
                _ => default.clone(),
            },
            Kind::Class => {
                let fallback = default.text();
                match sent {
                    Some(Val::Arr(entries)) => Val::Arr(
                        entries
                            .iter()
                            .map(|(k, v)| (k.clone(), Val::Str(sanitize_html_class(&v.text(), ""))))
                            .collect(),
                    ),
                    sent => {
                        let sent = sent.map(Val::text).unwrap_or_default();
                        Val::Str(sanitize_html_class(&sent, &fallback))
                    }
                }
            }
        })
    };
    options_array(i, read).unwrap_or(Val::Null)
}

/// What `validate_plugin_settings()` leaves in
/// `$_POST['page_scroll_to_id_instances']` for the unslashed form `post`:
/// none when it leaves it as sent, `null` when it unsets it.
pub fn validate(post: &Val, sanitize: &mut dyn FnMut(&str) -> String) -> Option<Val> {
    if post.get(&format!("{PREFIX}reset")) == Some(&Val::str("true")) {
        return Some(default_instances());
    }
    let total = post.get(&format!("{PREFIX}total_instances"))?;
    // An integer is always less than an array.
    let below = |i: i64| matches!(total, Val::Arr(_)) || int_less_than(i, &total.text());
    let mut update = Vec::new();
    let mut i = 0;
    while i < MOST_INSTANCES && below(i) {
        update.push((
            Key::Str(instance_key(i)),
            validate_instance(i, post, sanitize),
        ));
        i += 1;
    }
    Some(match update.is_empty() {
        true => Val::Null,
        false => Val::Arr(update),
    })
}

#[cfg(test)]
mod tests;
