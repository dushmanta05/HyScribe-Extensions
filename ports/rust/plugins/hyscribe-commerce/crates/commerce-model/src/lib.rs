// SPDX-License-Identifier: AGPL-3.0-or-later

//! WooCommerce's data objects, data stores and queries: the `WC_Data` base,
//! `WC_Meta_Data`, `WC_DateTime`, and the helpers every model takes.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

pub mod data;
pub mod date;
mod entities;
pub mod helpers;
pub mod pages;
pub mod php;
pub mod prop;
pub mod shapes;

#[cfg(test)]
mod tests;
