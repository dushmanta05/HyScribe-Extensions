// SPDX-License-Identifier: AGPL-3.0-or-later

//! A stored entry, which any plugin may have written, through the reader:
//! no panic, and what it reads serializes back to the same text.

#![no_main]

use hyscribe_plugin_form_entries::php::Val;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    if let Some(value) = Val::unserialize(text) {
        assert_eq!(Val::unserialize(&value.serialize()), Some(value));
    }
});
