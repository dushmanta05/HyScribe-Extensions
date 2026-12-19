// SPDX-License-Identifier: AGPL-3.0-or-later

//! Any option value is read as Getwid reads it without panicking: the
//! numeric string scan, the float printed back, and the boolean readings.

#![no_main]

use hyscribe_plugin_block_kit::{php, settings};
use hyscribe_sdk::Value;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    if let Ok(text) = core::str::from_utf8(data) {
        let value = Some(Value::Text(text.into()));
        let _ = settings::section_css(value.as_ref());
        let _ = settings::sanitize_boolean(value.as_ref());
        let _ = settings::animation_css(value.as_ref());
    }
    if let Ok(bytes) = <[u8; 8]>::try_from(data) {
        let _ = php::float(f64::from_le_bytes(bytes));
    }
});
