// SPDX-License-Identifier: AGPL-3.0-or-later
#![no_main]

use commerce_geo::phone::{format_phone_number, is_phone_format, sanitize_phone_number};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|phone: &str| {
    let formatted = format_phone_number(phone);
    // Only dialling characters come out, and nothing for a value that is not a phone number.
    assert!(is_phone_format(phone) || formatted.is_empty());
    assert!(
        formatted
            .chars()
            .all(|c| c.is_ascii_digit() || "+-() ".contains(c))
    );
    let sanitized = sanitize_phone_number(phone);
    assert_eq!(sanitize_phone_number(&sanitized), sanitized);
});
