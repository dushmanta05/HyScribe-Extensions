// SPDX-License-Identifier: AGPL-3.0-or-later

//! WooCommerce 11.3.2 ported to HyScribe (ADR 0022): the component, which
//! hands each part of the shop to the crate under `crates/` that holds it.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod callbacks;

/// The plugin component.
pub struct Commerce;

impl Plugin for Commerce {
    fn init() -> Result<(), String> {
        Ok(())
    }

    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        callbacks::invoke(callback, args)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::Commerce);
}

#[cfg(test)]
mod tests;
