// SPDX-License-Identifier: AGPL-3.0-or-later

//! WooCommerce's bootstrap actions, fired where PHP fires them among the
//! actions the host fires: `woocommerce_loaded` (`plugins_loaded` at -1) and
//! `woocommerce_blocks_loaded` (`plugins_loaded` at 10) before
//! `after_setup_theme`, `before_woocommerce_init` and `woocommerce_init`
//! (`init` at 0) before `widgets_init` (`init` at 1). The host fires neither
//! `plugins_loaded` nor `init` to extensions, so each pair runs first on the
//! next action it does fire.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{SdkError, Value, hooks};

use crate::{Commerce, callbacks};

/// Adds the two callbacks, in `init`.
pub fn register() -> Result<(), SdkError> {
    hooks::on_action("after_setup_theme", callbacks::LOADED, i32::MIN, 0)?;
    hooks::on_action("widgets_init", callbacks::INIT, i32::MIN, 0)
}

/// `WooCommerce::on_plugins_loaded()`, then the blocks package's `Bootstrap`.
pub fn loaded(_: Vec<Value>) -> Result<Value, String> {
    hooks::fire::<Commerce>("woocommerce_loaded", &[]);
    hooks::fire::<Commerce>("woocommerce_blocks_loaded", &[]);
    Ok(Value::Null)
}

/// `WooCommerce::init()`'s two actions.
pub fn init(_: Vec<Value>) -> Result<Value, String> {
    hooks::fire::<Commerce>("before_woocommerce_init", &[]);
    hooks::fire::<Commerce>("woocommerce_init", &[]);
    Ok(Value::Null)
}
