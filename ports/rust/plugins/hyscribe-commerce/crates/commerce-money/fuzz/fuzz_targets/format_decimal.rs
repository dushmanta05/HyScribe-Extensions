// SPDX-License-Identifier: AGPL-3.0-or-later

//! `wc_format_decimal()` over arbitrary text, separators and places.

#![no_main]

use commerce_money::{Places, PriceSettings, Scalar, format_decimal};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|input: (&str, &str, u8, i8)| {
    let (text, separator, decimals, places) = input;
    let settings = PriceSettings::from_options(
        None,
        None,
        Some(&decimals.to_string()),
        Some(separator),
        None,
    );
    for places in [
        Places::Unrounded,
        Places::Store,
        Places::Fixed(i64::from(places)),
    ] {
        for trim in [false, true] {
            let clean = &mut commerce_money::clean_without_tags;
            if let Some(out) = format_decimal(&Scalar::Str(text), places, trim, &settings, clean) {
                assert!(
                    out.bytes()
                        .all(|b| b.is_ascii_digit() || b == b'.' || b == b'-')
                );
            }
        }
    }
});
