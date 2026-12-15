// SPDX-License-Identifier: AGPL-3.0-or-later

//! WooCommerce 11.3.2 ported to HyScribe (ADR 0022): the component, which
//! hands each part of the shop to the crate under `crates/` that holds it.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, SdkError, Value};

pub mod boot;
// Written by build.sh, which formats it itself.
#[rustfmt::skip]
pub mod callbacks;

fn why(error: SdkError) -> String {
    alloc::format!("{error:?}")
}

/// The plugin component.
pub struct Commerce;

impl Plugin for Commerce {
    fn init() -> Result<(), String> {
        boot::register().map_err(why)?;
        commerce_model::register().map_err(why)?;
        action_scheduler::init(&callbacks::NAMES).map_err(why)
    }

    fn activate() -> Result<(), String> {
        action_scheduler::activate::<Commerce>().map_err(why)?;
        commerce_install::activate().map_err(why)
    }

    fn deactivate() -> Result<(), String> {
        commerce_install::deactivate().map_err(why)
    }

    fn uninstall() -> Result<(), String> {
        commerce_install::uninstall().map_err(why)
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
