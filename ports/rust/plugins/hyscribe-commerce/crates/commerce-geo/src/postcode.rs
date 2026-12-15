// SPDX-License-Identifier: AGPL-3.0-or-later

//! `wc_normalize_postcode()`, `wc_format_postcode()` and
//! `WC_Validation::is_postcode()` without its `woocommerce_validate_postcode`
//! and `woocommerce_format_postcode` filters.

use crate::data::POSTCODE_RULES;
use crate::pattern::Pattern;
use crate::php::{insert_at, is_space, trim, trim_bytes, wc_strtoupper};
use crate::{Normalization, PostcodeRule};

/// `wc_normalize_postcode()`: upper case, trimmed, with whitespace and hyphens removed.
pub fn normalize_postcode(postcode: &str) -> String {
    trim(&wc_strtoupper(postcode))
        .chars()
        .filter(|&c| c != '-' && !u8::try_from(c).is_ok_and(is_space))
        .collect()
}

/// `wc_format_postcode()` before its filter. PHP cuts the string at byte
/// offsets, so a multi-byte letter can be split: the result is bytes.
pub fn format_postcode(postcode: &str, country: &str) -> Vec<u8> {
    let code = normalize_postcode(postcode).into_bytes();
    let formatted = match country {
        "SE" => insert_at(&code, b' ', -2),
        "CA" | "GB" => insert_at(&code, b' ', -3),
        "IE" => insert_at(&code, b' ', 3),
        "BR" | "PL" => insert_at(&code, b'-', -3),
        "JP" => insert_at(&code, b'-', 3),
        "PT" => insert_at(&code, b'-', 4),
        "PR" | "US" | "MN" => {
            let mut dashed = insert_at(&code, b'-', 5);
            while dashed.last() == Some(&b'-') {
                dashed.pop();
            }
            dashed
        }
        "NL" => insert_at(&code, b' ', 4),
        "LV" => prefixed_number(&code, b"LV", false),
        "CZ" | "SK" => insert_at(&prefixed_number(&code, country.as_bytes(), true), b' ', -2),
        "DK" => dk_prefix(&code),
        _ => code,
    };
    trim_bytes(&formatted).to_vec()
}

/// `preg_replace( '/^(LV)?-?(\d+)$/', 'LV-${2}' )`, and for `required` a prefix
/// `/^(CZ)-?(\d+)$/` to `CZ-${2}`; the code holds no hyphens or newlines by now.
fn prefixed_number(code: &[u8], prefix: &[u8], required: bool) -> Vec<u8> {
    let rest = match code.strip_prefix(prefix) {
        Some(rest) => rest,
        None if required => return code.to_vec(),
        None => code,
    };
    if rest.is_empty() || !rest.iter().all(u8::is_ascii_digit) {
        return code.to_vec();
    }
    [prefix, b"-", rest].concat()
}

/// `preg_replace( '/^(DK)(.+)$/', '${1}-${2}' )`.
fn dk_prefix(code: &[u8]) -> Vec<u8> {
    match code.strip_prefix(b"DK") {
        Some(rest) if !rest.is_empty() => [b"DK-", rest].concat(),
        _ => code.to_vec(),
    }
}

/// The rule for a country, if the rules file has one.
pub fn rule(country: &str) -> Option<&'static PostcodeRule> {
    POSTCODE_RULES.iter().find(|r| r.country == country)
}

/// `PostcodeValidation::validate()`: `None` when the country has no usable rule.
pub fn validate(postcode: &str, country: &str) -> Option<bool> {
    validate_rule(postcode, rule(country)?)
}

/// `PostcodeValidation::validate()` over a given rule: `None` when its pattern cannot be read.
pub fn validate_rule(postcode: &str, rule: &PostcodeRule) -> Option<bool> {
    let bytes = postcode.as_bytes();
    let normalized: Vec<u8> = match rule.normalization {
        Normalization::None => bytes.to_vec(),
        Normalization::RemoveSpaces => bytes.iter().copied().filter(|&b| b != b' ').collect(),
        Normalization::RemoveSpacesAndHyphens => trim_bytes(bytes)
            .iter()
            .copied()
            .filter(|&b| b != b'-' && !is_space(b))
            .collect(),
    };
    let pattern = Pattern::new(rule.pattern, rule.caseless).ok()?;
    Some(pattern.matches(&normalized))
}

/// `WC_Validation::is_postcode()` before its filter.
pub fn is_postcode(postcode: &str, country: &str) -> bool {
    // Only whitespace, hyphens, ASCII letters and digits (and NUL, which trim() drops) pass.
    let plain = |b: u8| b == 0 || b == b'-' || is_space(b) || b.is_ascii_alphanumeric();
    postcode.bytes().all(plain) && validate(postcode, country).unwrap_or(true)
}
