// SPDX-License-Identifier: AGPL-3.0-or-later

//! Post content an author writes, through the shortcodes' own
//! `do_shortcode()` and attribute reader: no panic.

#![no_main]

use hyscribe_plugin_page_scroll::shortcode::{do_shortcode, parse_atts};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    let _ = do_shortcode(text);
    let _ = parse_atts(text);
});
