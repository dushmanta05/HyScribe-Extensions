// SPDX-License-Identifier: AGPL-3.0-or-later

//! WooCommerce's data objects, data stores and queries: for now the product
//! catalogue's registrations, prices and price HTML.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

mod options;
pub mod price;
pub mod product;
pub mod registration;
pub mod shapes;
mod symbols;

use hyscribe_sdk::SdkError;

/// Registers the product post types and taxonomies, in `init`. The global
/// attributes are not registered here: they live in a table this does not read yet.
pub fn register() -> Result<(), SdkError> {
    registration::register(&registration::Settings::read()?, &[])
}

#[cfg(test)]
mod tests;
