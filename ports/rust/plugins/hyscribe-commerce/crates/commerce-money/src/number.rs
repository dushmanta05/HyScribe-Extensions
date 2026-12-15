// SPDX-License-Identifier: AGPL-3.0-or-later

//! `Automattic\WooCommerce\Utilities\NumberUtil`.

use crate::php::{self, Num, RoundMode};
use crate::scalar::Scalar;

/// `WC_ROUNDING_PRECISION`.
pub const ROUNDING_PRECISION: i64 = 6;

/// `NumberUtil::normalize( $value )`: the number, rounded to six places
/// when a float, or `None` where it gives its fallback.
pub fn normalize(value: &Scalar) -> Option<Num> {
    let float = match *value {
        Scalar::Int(n) => return Some(Num::Int(n)),
        Scalar::Float(f) => f,
        Scalar::Str(text) => {
            let text = php::trim(text);
            if !php::is_numeric(text) {
                return None;
            }
            php::to_float(text)
        }
        Scalar::Null | Scalar::Bool(_) => return None,
    };
    Some(Num::Float(php::round(
        float,
        ROUNDING_PRECISION,
        RoundMode::HalfUp,
    )))
}

fn normalized(value: &Scalar) -> Num {
    normalize(value).unwrap_or(Num::Int(0))
}

/// `NumberUtil::round( $value, $precision, $mode )`.
pub fn round(value: &Scalar, precision: i64, mode: RoundMode) -> f64 {
    match normalized(value) {
        Num::Int(n) => php::round_int(n, precision, mode),
        Num::Float(f) => php::round(f, precision, mode),
    }
}

/// `NumberUtil::floor( $value )`.
pub fn floor(value: &Scalar) -> f64 {
    php::floor(normalized(value).to_f64())
}

/// `NumberUtil::ceil( $value )`.
pub fn ceil(value: &Scalar) -> f64 {
    php::ceil(normalized(value).to_f64())
}
