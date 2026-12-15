// SPDX-License-Identifier: AGPL-3.0-or-later
// Written by build.sh from the callbacks.list files: edit those.

//! The plugin's callbacks, numbered.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;

/// `crate::boot::loaded`.
pub const LOADED: u32 = 0;
/// `crate::boot::init`.
pub const INIT: u32 = 1;
/// `action_scheduler::run_queue::<crate::Commerce>`.
pub const ACTION_SCHEDULER_RUN_QUEUE: u32 = 2;

/// The callbacks' names, by number.
pub const NAMES: [&str; 3] = [
    "loaded",
    "init",
    "action_scheduler_run_queue",
];

type Callback = fn(Vec<Value>) -> Result<Value, String>;

const TABLE: [Callback; 3] = [
    crate::boot::loaded,
    crate::boot::init,
    action_scheduler::run_queue::<crate::Commerce>,
];

/// Runs callback `number` with its arguments.
pub fn invoke(number: u32, args: Vec<Value>) -> Result<Value, String> {
    let call = usize::try_from(number).ok().and_then(|number| TABLE.get(number));
    call.map_or_else(|| Err("no such callback".into()), |call| call(args))
}
