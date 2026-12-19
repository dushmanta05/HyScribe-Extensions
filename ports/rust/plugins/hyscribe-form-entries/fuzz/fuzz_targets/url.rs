// SPDX-License-Identifier: AGPL-3.0-or-later

//! A request URI, which a visitor writes, through the URL reader the list
//! links are built from: no panic.

#![no_main]

use hyscribe_plugin_form_entries::url::{Url, esc_url, urldecode};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    let url = Url::parse(text).with(&[("paged", "2")]).without(&["s"]);
    let _ = esc_url(&url.text());
    let _ = urldecode(text);
});
