// SPDX-License-Identifier: AGPL-3.0-or-later

//! HyScribe Widget Screen, a drop-in port for Classic Widgets 0.3 (ADR 0022):
//! `use_widgets_block_editor` and the Gutenberg plugin's
//! `gutenberg_use_widgets_block_editor` answer false, as `__return_false`
//! does at the default priority, so the Widgets screen is the classic one.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value, hooks};

/// The filters the original adds `__return_false` to, in its order.
const FILTERS: [&str; 2] = [
    "gutenberg_use_widgets_block_editor",
    "use_widgets_block_editor",
];

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        ReturnFalse => return_false,
    }
}

/// `__return_false()`: false whatever it is given.
fn return_false(_: Vec<Value>) -> Result<Value, String> {
    Ok(Value::Bool(false))
}

/// The plugin.
pub struct WidgetScreen;

impl Plugin for WidgetScreen {
    /// `add_filter()` at its defaults: priority 10, one argument.
    fn init() -> Result<(), String> {
        for filter in FILTERS {
            hooks::on_filter(filter, Callback::ReturnFalse, 10, 1)
                .map_err(|error| format!("{error:?}"))?;
        }
        Ok(())
    }

    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Callback::invoke(callback, args)
    }

    fn uninstall() -> Result<(), String> {
        Ok(())
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::WidgetScreen);
}

#[cfg(test)]
mod tests;
