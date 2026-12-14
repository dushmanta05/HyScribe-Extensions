// SPDX-License-Identifier: AGPL-3.0-or-later
#![no_main]

use commerce_model::helpers::{wc_clean_with, wc_sanitize_textarea_with};
use commerce_model::prop::Prop;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|text: &str| {
    if let Some(prop) = Prop::from_json(text) {
        let cleaned = wc_clean_with(&prop, &mut |scalar| Ok(scalar.trim().to_string()));
        if let Ok(cleaned) = cleaned {
            let json = cleaned.to_json();
            assert!(Prop::from_json(&json).is_some());
        }
    }
    let _ = wc_sanitize_textarea_with(text, &mut |line| Ok(line.trim().to_string()));
});
