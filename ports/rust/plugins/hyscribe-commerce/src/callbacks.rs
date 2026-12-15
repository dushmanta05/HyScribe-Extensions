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

/// The callbacks' names, by number.
pub const NAMES: [&str; 2] = [
    "loaded",
    "init",
];

type Callback = fn(Vec<Value>) -> Result<Value, String>;

const TABLE: [Callback; 2] = [
    crate::boot::loaded,
    crate::boot::init,
];

/// Runs callback `number` with its arguments.
pub fn invoke(number: u32, args: Vec<Value>) -> Result<Value, String> {
    let call = usize::try_from(number).ok().and_then(|number| TABLE.get(number));
    call.map_or_else(|| Err("no such callback".into()), |call| call(args))
}
