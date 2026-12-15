// SPDX-License-Identifier: AGPL-3.0-or-later
#![no_main]

use commerce_model::date::{Iso, strtotime};
use commerce_model::php::gmdate;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|text: &str| {
    if let Some(iso) = Iso::parse(text) {
        let _ = gmdate("Y-m-d H:i:s", iso.timestamp());
    }
    if let Some(seconds) = strtotime(text) {
        let _ = gmdate(text, seconds);
    }
});
