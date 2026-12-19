// SPDX-License-Identifier: AGPL-3.0-or-later

//! Getwid's settings as its front end reads them from the options.

use alloc::format;
use alloc::string::String;

use hyscribe_sdk::Value;

use crate::php;

/// `if ( $value )` of an option, none when it does not exist.
pub fn truthy(value: Option<&Value>) -> bool {
    match value {
        None | Some(Value::Null) => false,
        Some(Value::Bool(set)) => *set,
        Some(Value::Int(number)) => *number != 0,
        Some(Value::Float(number)) => *number != 0.0,
        Some(Value::Text(text)) => !text.is_empty() && text != "0",
        Some(Value::Json(json)) => json != "[]",
    }
}

/// `rest_sanitize_boolean()`, as `AbstractBlock::is_disabled()` reads a
/// block's `<name>::disabled` option.
pub fn sanitize_boolean(value: Option<&Value>) -> bool {
    match value {
        Some(Value::Text(text)) if text.eq_ignore_ascii_case("false") => false,
        other => truthy(other),
    }
}

/// `getwid_generate_section_content_width_css()`: the rule of the option
/// `getwid_section_content_width` when it is numeric and not zero. When it
/// is not numeric Getwid takes the theme's `$content_width`, which a plugin
/// cannot read here, so none is printed.
pub fn section_css(value: Option<&Value>) -> String {
    let width = match value {
        Some(Value::Int(number)) => Some(*number as f64),
        Some(Value::Float(number)) => Some(*number),
        Some(Value::Text(text)) => php::numeric(text),
        _ => None,
    };
    match width {
        Some(width) if width != 0.0 => format!(
            ".wp-block-getwid-section .wp-block-getwid-section__wrapper .wp-block-getwid-section__inner-wrapper{{max-width: {}px;}}",
            php::float(width)
        ),
        _ => String::new(),
    }
}

/// `getwid_generate_smooth_animation_css()`: the rules of the option
/// `getwid_smooth_animation` when it is set.
pub fn animation_css(value: Option<&Value>) -> &'static str {
    if truthy(value) {
        "body{overflow-x:hidden;}.getwid-anim{visibility:hidden;}"
    } else {
        ""
    }
}

#[cfg(test)]
mod tests;
