// SPDX-License-Identifier: AGPL-3.0-or-later

//! PHP 8's scalars as Action Scheduler and its cron library use them:
//! numeric strings, loose comparison, `+` and `%`, and how floats print.

use alloc::format;
use alloc::string::{String, ToString};
use core::cmp::Ordering;

/// A PHP scalar of the kinds the cron fields compare.
#[derive(Clone, Debug, PartialEq)]
pub(crate) enum Php {
    Int(i64),
    Float(f64),
    Str(String),
}

/// A number a string holds.
#[derive(Clone, Copy, Debug, PartialEq)]
pub(crate) enum Number {
    Int(i64),
    Float(f64),
}

impl Number {
    fn float(self) -> f64 {
        match self {
            Number::Int(n) => n as f64,
            Number::Float(f) => f,
        }
    }
}

const SPACE: [u8; 6] = [b' ', b'\t', b'\n', b'\r', 0x0b, 0x0c];

/// `_is_numeric_string_ex()`: the number `text` starts with, after
/// whitespace, and whether anything but whitespace follows it.
pub(crate) fn numeric(text: &str) -> Option<(Number, bool)> {
    let bytes = text.as_bytes();
    let digits_from = |from: usize| {
        let more = bytes.get(from..).unwrap_or_default();
        from + more.iter().take_while(|b| b.is_ascii_digit()).count()
    };
    let start = bytes.iter().take_while(|b| SPACE.contains(b)).count();
    let signed = start + usize::from(matches!(bytes.get(start), Some(b'+' | b'-')));
    let whole = digits_from(signed);
    let mut end = whole;
    if bytes.get(end) == Some(&b'.') && (whole > signed || digits_from(end + 1) > end + 1) {
        end = digits_from(end + 1);
    }
    if end == signed {
        return None;
    }
    if matches!(bytes.get(end), Some(b'e' | b'E')) {
        let sign = end + 1 + usize::from(matches!(bytes.get(end + 1), Some(b'+' | b'-')));
        let exponent = digits_from(sign);
        if exponent > sign {
            end = exponent;
        }
    }
    let number = text.get(start..end).unwrap_or_default();
    let value = match number.parse::<i64>() {
        Ok(n) => Number::Int(n),
        Err(_) => Number::Float(number.parse().unwrap_or_default()),
    };
    let rest = bytes.get(end..).unwrap_or_default();
    Some((value, rest.iter().any(|b| !SPACE.contains(b))))
}

/// A whole numeric string's number: none for one with anything after it.
fn whole(text: &str) -> Option<Number> {
    numeric(text).and_then(|(number, rest)| (!rest).then_some(number))
}

/// `(int) $text`: a float it holds capped to the integers, 0 when infinite.
pub(crate) fn intval(text: &str) -> i64 {
    match numeric(text) {
        Some((Number::Int(n), _)) => n,
        Some((Number::Float(f), _)) if f.is_finite() => f as i64,
        _ => 0,
    }
}

/// `(int) $float`: modulo 2 to the 64th out of the integers' range.
pub(crate) fn float_int(f: f64) -> i64 {
    const TWO_64: f64 = 18_446_744_073_709_551_616.0;
    if !f.is_finite() {
        return 0;
    }
    let modulo = f % TWO_64;
    let wrapped = if modulo >= TWO_64 / 2.0 {
        modulo - TWO_64
    } else if modulo < -TWO_64 / 2.0 {
        modulo + TWO_64
    } else {
        modulo
    };
    wrapped as i64
}

/// PHP's comparison of floats, a `NAN` on either side greater.
fn three_way(a: f64, b: f64) -> Ordering {
    a.partial_cmp(&b).unwrap_or(Ordering::Greater)
}

fn numbers(a: Number, b: Number) -> Ordering {
    match (a, b) {
        (Number::Int(a), Number::Int(b)) => a.cmp(&b),
        _ => three_way(a.float(), b.float()),
    }
}

impl Php {
    fn text(&self) -> String {
        match self {
            Php::Int(n) => n.to_string(),
            Php::Float(f) => gcvt(*f, Some(14), 'E'),
            Php::Str(text) => text.clone(),
        }
    }

    fn kind(&self) -> &'static str {
        match self {
            Php::Int(_) => "int",
            Php::Float(_) => "float",
            Php::Str(_) => "string",
        }
    }
}

/// `zend_compare()`: numbers when both are or read as numbers, else bytes.
fn compare(a: &Php, b: &Php) -> Ordering {
    let read = |value: &Php| match value {
        Php::Int(n) => Some(Number::Int(*n)),
        Php::Float(f) => Some(Number::Float(*f)),
        Php::Str(text) => whole(text),
    };
    match (read(a), read(b)) {
        (Some(x), Some(y)) => numbers(x, y),
        _ => a.text().as_bytes().cmp(b.text().as_bytes()),
    }
}

/// `$a == $b`.
pub(crate) fn eq(a: &Php, b: &Php) -> bool {
    compare(a, b) == Ordering::Equal
}

/// `$a < $b`.
pub(crate) fn lt(a: &Php, b: &Php) -> bool {
    compare(a, b) == Ordering::Less
}

/// `$a <= $b`.
pub(crate) fn le(a: &Php, b: &Php) -> bool {
    compare(a, b) != Ordering::Greater
}

/// What PHP throws: an `Error`'s class and message.
#[derive(Clone, Debug, PartialEq)]
pub(crate) struct Fault {
    pub(crate) message: String,
}

fn operand(value: &Php) -> Option<Number> {
    match value {
        Php::Int(n) => Some(Number::Int(*n)),
        Php::Float(f) => Some(Number::Float(*f)),
        Php::Str(text) => numeric(text).map(|(number, _)| number),
    }
}

/// `$a + $b`, a string that holds no number a `TypeError`.
pub(crate) fn add(a: &Php, b: &Php) -> Result<Php, Fault> {
    let (Some(x), Some(y)) = (operand(a), operand(b)) else {
        let message = format!("Unsupported operand types: {} + {}", a.kind(), b.kind());
        return Err(Fault { message });
    };
    Ok(match (x, y) {
        (Number::Int(x), Number::Int(y)) => match x.checked_add(y) {
            Some(n) => Php::Int(n),
            None => Php::Float(x as f64 + y as f64),
        },
        _ => Php::Float(x.float() + y.float()),
    })
}

/// `$a % $b` of an integer and a string.
pub(crate) fn rem(a: i64, b: &str) -> Result<i64, Fault> {
    if numeric(b).is_none() {
        let message = "Unsupported operand types: int % string".into();
        return Err(Fault { message });
    }
    match intval(b) {
        0 => Err(Fault {
            message: "Modulo by zero".into(),
        }),
        -1 => Ok(0),
        d => Ok(a % d),
    }
}

/// `zend_gcvt()`: `f` in `digits` significant digits, else the shortest that reads back, as PHP
/// prints it with `exponent` as the letter (`E` for `serialize()`, `e` for `json_encode()`).
pub(crate) fn gcvt(f: f64, digits: Option<usize>, exponent: char) -> String {
    if f.is_nan() {
        return "NAN".into();
    }
    let sign = if f.is_sign_negative() { "-" } else { "" };
    if f.is_infinite() {
        return format!("{sign}INF");
    }
    if f == 0.0 {
        return format!("{sign}0");
    }
    let (precision, written) = match digits {
        Some(digits) => (digits, format!("{:.*e}", digits.saturating_sub(1), f.abs())),
        None => (17, format!("{:e}", f.abs())),
    };
    let (mantissa, power) = written.split_once('e').unwrap_or((&written, "0"));
    let digits: String = mantissa.chars().filter(char::is_ascii_digit).collect();
    let digits = digits.trim_end_matches('0');
    let point = power.parse::<i64>().unwrap_or(0) + 1;
    let length = i64::try_from(digits.len()).unwrap_or(i64::MAX);
    let precision = i64::try_from(precision).unwrap_or(i64::MAX);
    if point < -3 || point > precision {
        let (first, rest) = digits.split_at(1.min(digits.len()));
        let rest = if rest.is_empty() { "0" } else { rest };
        return format!("{sign}{first}.{rest}{exponent}{:+}", point - 1);
    }
    if point <= 0 {
        let zeros = "0".repeat(usize::try_from(-point).unwrap_or(0));
        return format!("{sign}0.{zeros}{digits}");
    }
    if length <= point {
        let zeros = "0".repeat(usize::try_from(point - length).unwrap_or(0));
        return format!("{sign}{digits}{zeros}");
    }
    let (int, frac) = digits.split_at(usize::try_from(point).unwrap_or(0));
    format!("{sign}{int}.{frac}")
}
