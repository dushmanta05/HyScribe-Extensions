// SPDX-License-Identifier: AGPL-3.0-or-later

//! `NumberUtil::normalize()` and the PHP number readers over arbitrary text.

#![no_main]

use commerce_money::{Scalar, normalize, php};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|text: &str| {
    let normal = normalize(&Scalar::Str(text));
    assert_eq!(normal.is_some(), php::is_numeric(php::trim(text)));
    let _ = (
        php::to_float(text),
        php::to_int(text),
        php::arithmetic(text),
    );
});
