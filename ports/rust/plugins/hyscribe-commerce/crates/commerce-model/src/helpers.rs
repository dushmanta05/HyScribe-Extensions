// SPDX-License-Identifier: AGPL-3.0-or-later

//! The small functions of `wc-formatting-functions.php` and
//! `wc-core-functions.php` that every model takes.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{SdkError, Value, users, wp};

use crate::php::{html_entity_decode, htmlspecialchars};
use crate::prop::Prop;

/// `wc_string_to_bool()`: `yes`, `true` and `1` in any case, the integer 1
/// and `true`; an array is none (PHP throws).
pub fn wc_string_to_bool(value: &Prop) -> Option<bool> {
    match value {
        Prop::Null => Some(false),
        Prop::Bool(b) => Some(*b),
        Prop::Int(n) => Some(*n == 1),
        Prop::Float(_) => Some(false),
        Prop::Text(text) => Some(matches!(
            text.to_ascii_lowercase().as_str(),
            "yes" | "true" | "1"
        )),
        Prop::Array(_) | Prop::Date(_) => None,
    }
}

/// `wc_bool_to_string()`.
pub fn wc_bool_to_string(value: &Prop) -> Option<&'static str> {
    wc_string_to_bool(value).map(|yes| if yes { "yes" } else { "no" })
}

/// `wc_strtolower()`: `mb_strtolower()`.
pub fn wc_strtolower(text: &str) -> String {
    text.to_lowercase()
}

/// `wc_clean()` with the cleaner `clean` for each scalar: arrays are walked
/// and other values kept. A scalar crosses as the text PHP makes of it.
pub fn wc_clean_with(
    value: &Prop,
    clean: &mut dyn FnMut(&str) -> Result<String, SdkError>,
) -> Result<Prop, SdkError> {
    let scalar = match value {
        Prop::Array(items) => {
            let mut cleaned = Vec::with_capacity(items.len());
            for (key, item) in items {
                cleaned.push((key.clone(), wc_clean_with(item, clean)?));
            }
            return Ok(Prop::Array(cleaned));
        }
        Prop::Null | Prop::Date(_) => return Ok(value.clone()),
        Prop::Bool(b) => String::from(if *b { "1" } else { "" }),
        Prop::Int(n) => alloc::format!("{n}"),
        Prop::Float(f) => crate::date::float_text(*f),
        Prop::Text(text) => text.clone(),
    };
    clean(&scalar).map(Prop::Text)
}

/// `wc_clean()` with the host's `sanitize_text_field()`.
pub fn wc_clean(value: &Prop) -> Result<Prop, SdkError> {
    wc_clean_with(value, &mut |text| wp::sanitize_text_field(text))
}

/// `wc_sanitize_textarea()` with `clean` for each line.
pub fn wc_sanitize_textarea_with(
    text: &str,
    clean: &mut dyn FnMut(&str) -> Result<String, SdkError>,
) -> Result<String, SdkError> {
    let mut lines = Vec::new();
    for line in text.split('\n') {
        lines.push(clean(line)?);
    }
    Ok(lines.join("\n"))
}

/// `wc_sanitize_textarea()`.
pub fn wc_sanitize_textarea(text: &str) -> Result<String, SdkError> {
    wc_sanitize_textarea_with(text, &mut |line| wp::sanitize_text_field(line))
}

/// The tags `wc_sanitize_tooltip()` lets through, as `wp_kses()` takes them.
const TOOLTIP_TAGS: &str =
    r#"{"br":{},"em":{},"strong":{},"small":{},"span":{},"ul":{},"li":{},"ol":{},"p":{}}"#;

/// `wc_sanitize_tooltip()` with `kses` for `wp_kses()`.
pub fn wc_sanitize_tooltip_with(
    text: &str,
    kses: &dyn Fn(&str, &str) -> Result<String, SdkError>,
) -> Result<String, SdkError> {
    kses(&html_entity_decode(text), TOOLTIP_TAGS).map(|safe| htmlspecialchars(&safe))
}

/// `wc_sanitize_tooltip()`.
pub fn wc_sanitize_tooltip(text: &str) -> Result<String, SdkError> {
    wc_sanitize_tooltip_with(text, &wp::wp_kses)
}

/// `wc_rand_hash( $prefix, $max_length )`: 40 hexadecimal digits from the
/// host's random numbers, cut to `max_length` when that is above 0.
pub fn wc_rand_hash(prefix: &str, max_length: Option<i64>) -> Result<String, SdkError> {
    let mut hash = String::from(prefix);
    let keep = max_length
        .filter(|max| *max > 0)
        .map_or(40, |max| usize::try_from(max).unwrap_or(40).min(40));
    for _ in 0..keep {
        let digit = users::wp_rand(0, 15)?;
        hash.push(char::from_digit(u32::try_from(digit).unwrap_or(0) & 15, 16).unwrap_or('0'));
    }
    Ok(hash)
}

/// `(bool) $value`, for a value from the host.
pub fn truthy(value: &Value) -> bool {
    !Prop::from_value(value).is_empty()
}
