// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP values WooCommerce's money functions take where they accept
//! `mixed`.

use alloc::borrow::Cow;
use alloc::string::ToString;

use crate::php;

/// A PHP scalar or `null`.
#[derive(Clone, Copy, Debug, PartialEq)]
pub enum Scalar<'a> {
    /// `null`.
    Null,
    /// A bool.
    Bool(bool),
    /// An int.
    Int(i64),
    /// A float.
    Float(f64),
    /// A string.
    Str(&'a str),
}

impl Scalar<'_> {
    /// `(float) $value`.
    pub fn to_f64(&self) -> f64 {
        match *self {
            Scalar::Null => 0.0,
            Scalar::Bool(b) => f64::from(u8::from(b)),
            Scalar::Int(n) => n as f64,
            Scalar::Float(f) => f,
            Scalar::Str(text) => php::to_float(text),
        }
    }

    /// `(string) $value`.
    pub fn to_php_string(&self) -> Cow<'_, str> {
        match *self {
            Scalar::Null | Scalar::Bool(false) => Cow::Borrowed(""),
            Scalar::Bool(true) => Cow::Borrowed("1"),
            Scalar::Int(n) => Cow::Owned(n.to_string()),
            Scalar::Float(f) => Cow::Owned(php::float_to_string(f)),
            Scalar::Str(text) => Cow::Borrowed(text),
        }
    }
}
