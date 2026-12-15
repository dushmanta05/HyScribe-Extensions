// SPDX-License-Identifier: AGPL-3.0-or-later

//! A stored price or an option's text through the number readers and the
//! price printer: no panic, whatever the characters, exponents and signs.

#![no_main]

use commerce_model::price::{Format, format_decimal, number_format, to_float};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = core::str::from_utf8(data) else {
        return;
    };
    let value = to_float(text);
    for decimals in [0, 2, 9] {
        let _ = format_decimal(text, decimals);
        let _ = number_format(value, decimals, text, text);
    }
    let format = Format {
        thousand: text.into(),
        ..Format::default()
    };
    let _ = format.sale_price(value, to_float(text.get(1..).unwrap_or("")));
});
