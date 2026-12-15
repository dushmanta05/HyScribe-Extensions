// SPDX-License-Identifier: AGPL-3.0-or-later

//! An action's arguments column as a site stored it: no panic decoding
//! it, and what it encodes to decodes again.

#![no_main]

use action_scheduler::Json;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    if let Some(encoded) = Json::decode(data).and_then(|args| args.encode()) {
        assert!(Json::decode(encoded.as_bytes()).is_some());
    }
});
