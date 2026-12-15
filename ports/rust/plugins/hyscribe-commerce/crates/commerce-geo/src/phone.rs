// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WC_Validation::is_phone()`, `wc_format_phone_number()` and
//! `wc_sanitize_phone_number()` without their filters.

use crate::php::is_space;

/// `WC_Validation::is_phone_format()`, which is also `is_phone()` before its filter.
pub fn is_phone_format(phone: &str) -> bool {
    // What the pattern leaves must trim() to nothing: only NUL does.
    phone
        .bytes()
        .all(|b| b == 0 || is_space(b) || b.is_ascii_digit() || b"#_-+/().".contains(&b))
}

/// `wc_format_phone_number()` before its filter: empty for a value that is not a phone number.
pub fn format_phone_number(phone: &str) -> String {
    if !is_phone_format(phone) {
        return String::new();
    }
    phone
        .chars()
        .filter(|c| !c.is_ascii_control())
        .map(|c| {
            if c.is_ascii_digit() || "+-() ".contains(c) {
                c
            } else {
                '-'
            }
        })
        .collect()
}

/// `wc_sanitize_phone_number()`: digits and plus signs only.
pub fn sanitize_phone_number(phone: &str) -> String {
    phone
        .chars()
        .filter(|&c| c.is_ascii_digit() || c == '+')
        .collect()
}
