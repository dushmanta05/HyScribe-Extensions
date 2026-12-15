// SPDX-License-Identifier: AGPL-3.0-or-later

//! A schedule column as a site stored it: no panic reading it, and one
//! read writes back as the port reads it again.

#![no_main]

use action_scheduler::Schedule;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    if let Some(schedule) = Schedule::unserialize(data, 1_900_000_000) {
        let again = Schedule::unserialize(schedule.serialize().as_bytes(), 0);
        assert_eq!(again.map(|again| again.serialize()), Some(schedule.serialize()));
    }
});
