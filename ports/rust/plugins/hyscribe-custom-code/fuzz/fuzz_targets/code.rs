// SPDX-License-Identifier: GPL-3.0-only

//! A snippet's code and file names through every matcher: no panic, and
//! what each answers holds together.

#![no_main]

use hyscribe_plugin_custom_code::code::{
    has_script_tag, intval, mentions_jquery, replace_default_comment, saved_file, short_name,
    strip_comments,
};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Ok(text) = std::str::from_utf8(data) else {
        return;
    };
    assert!(strip_comments(text).len() <= text.len());
    let replaced = replace_default_comment(text);
    assert_eq!(replace_default_comment(&replaced), replaced);
    let _ = (has_script_tag(text), mentions_jquery(text), intval(text));
    assert!(short_name(text).len() <= text.len());
    for language in ["css", "js"] {
        assert!(saved_file(language, text, "fr_FR").ends_with("<!-- end Simple Custom CSS and JS -->\n"));
    }
});
