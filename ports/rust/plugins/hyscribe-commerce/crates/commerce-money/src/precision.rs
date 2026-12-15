// SPDX-License-Identifier: AGPL-3.0-or-later

//! Number precision and the rounding of tax and discounts.

use alloc::format;
use alloc::string::String;
use alloc::vec;
use alloc::vec::Vec;
use core::convert::Infallible;

use crate::number::{self, ROUNDING_PRECISION};
use crate::php::{self, Num, RoundMode};
use crate::scalar::Scalar;

/// PHP 8's `TypeError` for arithmetic on a string without a number.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct TypeError;

/// A value or a PHP array of them, keys kept in order, for the `_deep`
/// functions.
#[derive(Clone, Debug, PartialEq)]
pub enum Tree<K, V> {
    /// A value that is not an array.
    Leaf(V),
    /// An array.
    Array(Vec<(K, Tree<K, V>)>),
}

impl<K: Clone, V> Tree<K, V> {
    fn try_map<W, E>(&self, f: &impl Fn(&V) -> Result<W, E>) -> Result<Tree<K, W>, E> {
        Ok(match self {
            Tree::Leaf(value) => Tree::Leaf(f(value)?),
            Tree::Array(entries) => Tree::Array(
                entries
                    .iter()
                    .map(|(key, value)| Ok((key.clone(), value.try_map(f)?)))
                    .collect::<Result<_, E>>()?,
            ),
        })
    }
}

/// `wc_get_rounding_precision()` for the store's price decimals: two more,
/// and at least `WC_ROUNDING_PRECISION`.
pub fn rounding_precision(decimals: u32) -> i64 {
    (i64::from(decimals) + 2).max(ROUNDING_PRECISION)
}

/// `pow( 10, $decimals )` as PHP's int `pow()` computes it: by squaring,
/// in floats from the step that overflows, with libm's `pow()` for the rest.
fn cent_precision(decimals: u32) -> Num {
    let (mut product, mut square, mut left) = (1i64, 10i64, decimals);
    while left >= 1 {
        if left % 2 == 1 {
            left -= 1;
            let Some(next) = product.checked_mul(square) else {
                let float = product as f64 * square as f64;
                return Num::Float(float * powi(square as f64, left));
            };
            product = next;
        } else {
            left /= 2;
            let Some(next) = square.checked_mul(square) else {
                return Num::Float(product as f64 * powi(square as f64 * square as f64, left));
            };
            square = next;
        }
    }
    Num::Int(product)
}

/// `pow( $base, $n )` correctly rounded, as glibc gives it, for a base of at
/// least 2^53: the exact power, written out in decimal and read back.
fn powi(base: f64, n: u32) -> f64 {
    // A base of 1e16 or more overflows from the 20th power on.
    if n >= 20 {
        return f64::INFINITY;
    }
    let bits = base.to_bits();
    let shift = (bits >> 52) as u32 - 1075;
    let mantissa = (bits & ((1 << 52) - 1)) + (1 << 52);
    // Little-endian limbs of base 2^32.
    let mut limbs = vec![1u32];
    let mut multiply = |by: u64| {
        let mut carry = 0u128;
        for limb in &mut limbs {
            let full = u128::from(*limb) * u128::from(by) + carry;
            *limb = full as u32;
            carry = full >> 32;
        }
        while carry > 0 {
            limbs.push(carry as u32);
            carry >>= 32;
        }
    };
    for _ in 0..n {
        multiply(mantissa);
        for _ in 0..shift {
            multiply(2);
        }
    }
    let mut digits = Vec::new();
    while limbs.iter().any(|l| *l != 0) {
        let mut rest = 0u64;
        for limb in limbs.iter_mut().rev() {
            let full = (rest << 32) + u64::from(*limb);
            *limb = (full / 1_000_000_000) as u32;
            rest = full % 1_000_000_000;
        }
        digits.push(rest);
    }
    let mut text = String::from("0");
    for chunk in digits.iter().rev() {
        text.push_str(&format!("{chunk:09}"));
    }
    text.parse().unwrap_or(f64::INFINITY)
}

/// `wc_add_number_precision( $value, $round )`: the value in the smallest
/// unit, rounded to the rounding precision's digits.
pub fn add_number_precision(value: Option<f64>, round: bool, decimals: u32) -> f64 {
    let value = match value {
        Some(v) if v != 0.0 => v,
        _ => return 0.0,
    };
    let result = value * cent_precision(decimals).to_f64();
    let precision = rounding_precision(decimals);
    let precision = if round {
        precision - i64::from(decimals)
    } else {
        precision
    };
    number::round(&Scalar::Float(result), precision, RoundMode::HalfUp)
}

/// `wc_remove_number_precision( $value )`: an int where the division is
/// exact between ints, as PHP's `/` gives.
pub fn remove_number_precision(value: &Scalar, decimals: u32) -> Result<Num, TypeError> {
    let zero = Ok(Num::Float(0.0));
    let operand = match *value {
        Scalar::Null | Scalar::Bool(false) | Scalar::Int(0) | Scalar::Str("" | "0") => return zero,
        Scalar::Float(0.0) => return zero,
        Scalar::Bool(true) => Num::Int(1),
        Scalar::Int(n) => Num::Int(n),
        Scalar::Float(f) => Num::Float(f),
        Scalar::Str(text) => php::arithmetic(text).ok_or(TypeError)?,
    };
    Ok(match (operand, cent_precision(decimals)) {
        (Num::Int(a), Num::Int(b)) if a % b == 0 => Num::Int(a / b),
        (a, b) => Num::Float(a.to_f64() / b.to_f64()),
    })
}

/// `wc_add_number_precision_deep( $value, $round )`.
pub fn add_number_precision_deep<K: Clone>(
    value: &Tree<K, Scalar>,
    round: bool,
    decimals: u32,
) -> Tree<K, f64> {
    let Ok(added) = value.try_map::<_, Infallible>(&|leaf| {
        Ok(add_number_precision(Some(leaf.to_f64()), round, decimals))
    });
    added
}

/// `wc_remove_number_precision_deep( $value )`.
pub fn remove_number_precision_deep<K: Clone>(
    value: &Tree<K, Scalar>,
    decimals: u32,
) -> Result<Tree<K, Num>, TypeError> {
    value.try_map(&|leaf| remove_number_precision(leaf, decimals))
}

/// `wc_get_tax_rounding_mode()`: half down where prices include tax.
pub fn tax_rounding_mode(prices_include_tax: bool) -> RoundMode {
    if prices_include_tax {
        RoundMode::HalfDown
    } else {
        RoundMode::HalfUp
    }
}

/// `wc_round_tax_total( $value, $precision )`, the store's price decimals
/// when no precision is given.
pub fn round_tax_total(
    value: &Scalar,
    precision: Option<i64>,
    decimals: u32,
    mode: RoundMode,
) -> f64 {
    number::round(value, precision.unwrap_or(i64::from(decimals)), mode)
}

/// `wc_round_discount( $value, $precision )`, half down
/// (`WC_DISCOUNT_ROUNDING_MODE`).
pub fn round_discount(value: &Scalar, precision: i64) -> f64 {
    number::round(value, precision, RoundMode::HalfDown)
}
