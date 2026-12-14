// SPDX-License-Identifier: AGPL-3.0-or-later
// Written by build.sh from crates/*/callbacks.list: edit those.

//! The plugin's callbacks, numbered.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;

/// Runs callback `number` with its arguments: there are none yet.
pub fn invoke(_number: u32, _args: Vec<Value>) -> Result<Value, String> {
    Err("no such callback".into())
}
