// SPDX-License-Identifier: AGPL-3.0-or-later

//! Cron expressions as `as_schedule_cron_action()` reads them: no panic in
//! the parser or the next run search, from any start.

#![no_main]

use action_scheduler::Cron;
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    let Some((start, expression)) = data.split_first_chunk::<8>() else {
        return;
    };
    let start = i64::from_le_bytes(*start);
    if let Ok(cron) = Cron::factory(&String::from_utf8_lossy(expression)) {
        let _ = cron.next_run(start, start % 2 == 0);
    }
});
