// SPDX-License-Identifier: AGPL-3.0-or-later

//! JSON as the option, the settings form or a hook's arguments hand it
//! over, through the upgrade, the form's save, the settings page and the
//! front end: no panic.

#![no_main]

use hyscribe_plugin_page_scroll::settings::{Stored, upgrade, validate};
use hyscribe_plugin_page_scroll::val::Val;
use hyscribe_plugin_page_scroll::{admin, front};
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Some(given) = std::str::from_utf8(data).ok().and_then(Val::parse_json) else {
        return;
    };
    let _ = validate(&given, &mut |text: &str| text.to_string());
    let stored = Stored {
        version: given.get("version").cloned(),
        instances: Some(given.clone()),
        old: Vec::new(),
    };
    let _ = upgrade(&stored);
    let (_, fields) = admin::registrations(Some(&given));
    for field in &fields {
        let _ = admin::field_html(&field.args);
    }
    let _ = front::params(Some(&given));
    let _ = front::First::of(Some(&given)).unbind_selector();
    let _ = front::menu_attributes(given.clone(), &given);
    let _ = admin::links(&given, "u");
    let _ = given.json();
});
