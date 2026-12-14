// SPDX-License-Identifier: AGPL-3.0-or-later

//! Option values a site stored, read as activation reads them: no panic in
//! the setup list, the truthiness or the schema versions.

#![no_main]

use commerce_install as install;
use hyscribe_sdk::Value;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let text = String::from_utf8_lossy(data).into_owned();
    for value in [Value::Json(text.clone()), Value::Text(text.clone())] {
        let _ = install::has_setup(Some(&value));
        let _ = install::truthy(Some(&value));
        let _ = install::schema_outdated(Some(&value), 8);
    }
});
