// SPDX-License-Identifier: AGPL-3.0-or-later
#![no_main]

use commerce_model::php::{html_entity_decode, htmlspecialchars};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|text: &str| {
    let _ = htmlspecialchars(&html_entity_decode(text));
});
