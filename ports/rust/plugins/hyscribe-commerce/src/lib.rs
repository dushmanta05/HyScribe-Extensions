// SPDX-License-Identifier: AGPL-3.0-or-later

//! WooCommerce 11.3.2 ported to HyScribe (ADR 0022), one module per part of
//! the shop.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value};

pub mod admin;
pub mod cart;
pub mod catalog;
pub mod checkout;
pub mod coupons;
pub mod emails;
pub mod install;
pub mod orders;
pub mod rest;
pub mod scheduler;
pub mod shipping;
pub mod tax;

/// `WC_VERSION`.
pub const VERSION: &str = "11.3.2";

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

    fn invoke(_callback: u32, _args: Vec<Value>) -> Result<Value, String> {
        Ok(Value::Null)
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
