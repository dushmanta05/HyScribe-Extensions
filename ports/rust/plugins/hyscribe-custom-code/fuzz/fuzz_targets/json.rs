// SPDX-License-Identifier: GPL-3.0-only

//! Text through the option reader: no panic, and every entry casts.

#![no_main]

use hyscribe_plugin_custom_code::json::Json;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    if let Some(json) = Json::parse(text) {
        for (_, value) in json.entries() {
            let _ = (value.string(), value.truthy(), value.get("remove_comments"));
        }
    }
});
