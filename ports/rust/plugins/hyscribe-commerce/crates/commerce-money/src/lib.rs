// SPDX-License-Identifier: AGPL-3.0-or-later

//! WooCommerce's money primitives: PHP 8.4's `round()` and number
//! formatting as WooCommerce relies on them, `NumberUtil`, number precision,
//! `wc_format_decimal()`, `wc_price()` and the currencies.
//!
//! Hooks are the caller's: the functions take the values filters answered.

#![no_std]

extern crate alloc;

pub mod currencies;
mod format;
mod number;
pub mod php;
mod precision;
mod scalar;

pub use format::{
    Places, PriceArgs, PriceFormat, PriceSettings, clean_without_tags, currency_symbol,
    format_decimal, format_localized_decimal, format_localized_price, price, trim_zeros,
};
pub use number::{ROUNDING_PRECISION, ceil, floor, normalize, round};
pub use php::{Num, RoundMode};
pub use precision::{
    Tree, TypeError, add_number_precision, add_number_precision_deep, remove_number_precision,
    remove_number_precision_deep, round_discount, round_tax_total, rounding_precision,
    tax_rounding_mode,
};
pub use scalar::Scalar;
