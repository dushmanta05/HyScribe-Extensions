// SPDX-License-Identifier: AGPL-3.0-or-later
#![no_main]

use commerce_geo::data::POSTCODE_RULES;
use commerce_geo::postcode::{format_postcode, is_postcode, normalize_postcode, validate};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|input: (u8, &str)| {
    let (pick, postcode) = input;
    let country = POSTCODE_RULES
        .get(usize::from(pick))
        .map_or("US", |rule| rule.country);
    let normalized = normalize_postcode(postcode);
    // Neither hyphens nor spaces survive normalizing, and formatting never panics.
    assert!(!normalized.contains(['-', ' ', '\t', '\n']));
    let _ = format_postcode(postcode, country);
    // What is_postcode accepts, the rule accepts.
    if is_postcode(postcode, country) {
        assert_ne!(validate(postcode, country), Some(false));
    }
});
