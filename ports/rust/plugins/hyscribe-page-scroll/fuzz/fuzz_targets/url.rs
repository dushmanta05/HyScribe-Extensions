// SPDX-License-Identifier: AGPL-3.0-or-later

//! A shortcode's link, which an author writes, through `esc_url_raw()`:
//! no panic.

#![no_main]

use hyscribe_plugin_page_scroll::url::esc_url_raw;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    let _ = esc_url_raw(text);
});
