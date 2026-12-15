// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP 8.4 number functions WooCommerce's money code runs on, behaving
//! as PHP 8.4.28 does on 64-bit Linux with the C locale.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::cmp::Ordering;

const SIGN: u64 = 1 << 63;
/// 2^52: every double at least this large is an integer.
const INTEGRAL: f64 = 4_503_599_627_370_496.0;
/// 2^63, `(double) ZEND_LONG_MAX`.
const LONG_LIMIT: f64 = 9_223_372_036_854_775_808.0;

/// `PHP_ROUND_HALF_UP` and the other modes `round()` takes as integers.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum RoundMode {
    /// `PHP_ROUND_HALF_UP` (1).
    HalfUp,
    /// `PHP_ROUND_HALF_DOWN` (2).
    HalfDown,
    /// `PHP_ROUND_HALF_EVEN` (3).
    HalfEven,
    /// `PHP_ROUND_HALF_ODD` (4).
    HalfOdd,
}

pub(crate) fn abs(x: f64) -> f64 {
    f64::from_bits(x.to_bits() & !SIGN)
}

fn copysign(x: f64, sign: f64) -> f64 {
    if sign.is_sign_negative() {
        -abs(x)
    } else {
        abs(x)
    }
}

fn trunc(x: f64) -> f64 {
    // `x % 1.0` is exact, and so is taking it off.
    if x.is_finite() {
        copysign(x - x % 1.0, x)
    } else {
        x
    }
}

/// C's `floor()`.
pub fn floor(x: f64) -> f64 {
    let t = trunc(x);
    if t > x { t - 1.0 } else { t }
}

/// C's `ceil()`.
pub fn ceil(x: f64) -> f64 {
    let t = trunc(x);
    if t < x { t + 1.0 } else { t }
}

/// Parses text Rust and C both read as the correctly rounded double.
fn parse(text: &str) -> f64 {
    text.parse().unwrap_or(f64::NAN)
}

/// `pow(10.0, n)`: exact up to 22, correctly rounded beyond.
fn pow10(n: u64) -> f64 {
    parse(&format!("1e{n}"))
}

/// The double nearest `integral` times ten to the power `shift`, read back
/// from text that PHP's own `snprintf()` writes without the sign of a zero.
fn scaled(integral: f64, shift: i64) -> f64 {
    parse(&format!("{:.0}e{shift}", integral + 0.0))
}

/// PHP 8.4's `round()` of a float.
///
/// The value is scaled to an integer part, nudged up when that part plus
/// one scales back to the value exactly, then rounded against the half.
pub fn round(value: f64, places: i64, mode: RoundMode) -> f64 {
    if !value.is_finite() || value == 0.0 {
        return value;
    }
    // `round()` takes its precision as an int.
    let places = places.clamp(i32::MIN.into(), i32::MAX.into());
    if places == 0 && value == trunc(value) {
        return value;
    }
    let exponent = pow10(places.unsigned_abs());
    let scale = |x: f64| {
        if places.is_positive() {
            x * exponent
        } else {
            x / exponent
        }
    };
    let unscale = |x: f64| {
        if places.is_positive() {
            x / exponent
        } else {
            x * exponent
        }
    };
    let (mut integral, next) = if value >= 0.0 {
        let i = floor(scale(value));
        (i, i + 1.0)
    } else {
        let i = ceil(scale(value));
        (i, i - 1.0)
    };
    if unscale(next) == value {
        integral = next;
    }
    if abs(integral) >= 1e16 {
        return value;
    }
    let edge = abs(unscale(integral + copysign(0.5, integral)));
    let size = abs(value);
    let away = match mode {
        RoundMode::HalfUp => size >= edge,
        RoundMode::HalfDown => size > edge,
        RoundMode::HalfEven => size > edge || (size == edge && integral as i64 % 2 != 0),
        RoundMode::HalfOdd => size > edge || (size == edge && integral as i64 % 2 == 0),
    };
    if away {
        integral += copysign(1.0, integral);
    }
    if places.unsigned_abs() < 23 {
        return unscale(integral);
    }
    let rounded = scaled(integral, -places);
    if rounded.is_finite() { rounded } else { value }
}

/// `round()` of an int: unchanged as a float unless the places are negative.
pub fn round_int(value: i64, places: i64, mode: RoundMode) -> f64 {
    if places >= 0 {
        value as f64
    } else {
        round(value as f64, places, mode)
    }
}

/// `sprintf("%.{precision}F")` as PHP's own formatter writes it: no minus
/// sign on zero, precision capped at 318.
fn fixed(value: f64, precision: usize) -> String {
    let value = if value == 0.0 { 0.0 } else { value };
    format!("{value:.0$}", precision.min(318))
}

/// `sprintf('%.' . $precision . 'f', $value)`.
pub fn sprintf_f(value: f64, precision: u64) -> String {
    if value.is_nan() {
        "NaN".to_string()
    } else if value.is_infinite() {
        (if value.is_sign_negative() {
            "-INF"
        } else {
            "INF"
        })
        .to_string()
    } else {
        fixed(value, precision.min(53) as usize)
    }
}

/// `number_format($value, $decimals, $decimal_point, $thousands)` of a float.
pub fn number_format(value: f64, decimals: i64, decimal_point: &str, thousands: &str) -> String {
    if abs(value) >= INTEGRAL && (-LONG_LIMIT..LONG_LIMIT).contains(&value) {
        return number_format_long(value as i64, decimals, decimal_point, thousands);
    }
    let decimals = decimals.clamp(i64::from(i32::MIN), i64::from(i32::MAX));
    let rounded = round(abs(value), decimals, RoundMode::HalfUp);
    let places = decimals.max(0) as usize;
    let text = fixed(rounded, places);
    if !text.starts_with(|c: char| c.is_ascii_digit()) {
        // "inf" and "nan", lower case, from PHP's internal formatter.
        return text.to_lowercase();
    }
    let negative = value.is_sign_negative() && rounded != 0.0;
    let (integral, fraction) = text.split_once('.').unwrap_or((&text, ""));
    let mut out = group(integral, thousands, negative);
    if places > 0 {
        out.push_str(decimal_point);
        out.push_str(fraction);
        for _ in fraction.len()..places {
            out.push('0');
        }
    }
    out
}

/// `number_format()` of an int, or of a float too large for a fraction.
fn number_format_long(value: i64, decimals: i64, decimal_point: &str, thousands: &str) -> String {
    let mut magnitude = value.unsigned_abs();
    if decimals < 0 {
        magnitude = if decimals < -19 {
            0
        } else {
            let power = 10u64.pow(decimals.unsigned_abs() as u32);
            let up = u64::from(magnitude % power >= power / 2);
            (magnitude / power + up) * power
        };
    }
    let negative = value.is_negative() && magnitude != 0;
    let mut out = group(&magnitude.to_string(), thousands, negative);
    if decimals > 0 {
        out.push_str(decimal_point);
        for _ in 0..decimals {
            out.push('0');
        }
    }
    out
}

/// Digits with `thousands` between each group of three, after an optional
/// minus sign.
fn group(digits: &str, thousands: &str, negative: bool) -> String {
    let mut out = String::with_capacity(digits.len() * 2);
    if negative {
        out.push('-');
    }
    for (i, digit) in digits.chars().enumerate() {
        if i > 0 && (digits.len() - i).is_multiple_of(3) {
            out.push_str(thousands);
        }
        out.push(digit);
    }
    out
}

/// `(string) $value` of a float: 14 significant digits (the `precision`
/// setting), exponent form past them or below 0.0001.
pub fn float_to_string(value: f64) -> String {
    if value.is_nan() {
        return "NAN".to_string();
    }
    if value.is_infinite() {
        return (if value.is_sign_negative() {
            "-INF"
        } else {
            "INF"
        })
        .to_string();
    }
    let sign = if value.is_sign_negative() { "-" } else { "" };
    let scientific = format!("{:.13e}", abs(value));
    let (mantissa, exponent) = scientific.split_once('e').unwrap_or((&scientific, "0"));
    let digits: String = mantissa.chars().filter(|c| *c != '.').collect();
    // Where the decimal point falls after the first digit, as dtoa counts it.
    let point = exponent.parse::<i64>().unwrap_or(0) + 1;
    // dtoa's exact path keeps the zeros of a 15-digit integer whose tie
    // rounds down: it ends in 5 after an even digit.
    let digits = if point == 15 && value == trunc(value) && abs(value) % 20.0 == 5.0 {
        digits.as_str()
    } else {
        digits.trim_end_matches('0')
    };
    let digits = if digits.is_empty() { "0" } else { digits };
    let body = if !(-3..=14).contains(&point) {
        let (first, rest) = digits.split_at(1);
        let rest = if rest.is_empty() { "0" } else { rest };
        let power = point - 1;
        format!("{first}.{rest}E{power:+}")
    } else if point <= 0 {
        format!("0.{}{digits}", "0".repeat(point.unsigned_abs() as usize))
    } else {
        let point = point as usize;
        if digits.len() > point {
            let (whole, fraction) = digits.split_at(point);
            format!("{whole}.{fraction}")
        } else {
            format!("{digits}{}", "0".repeat(point - digits.len()))
        }
    };
    format!("{sign}{body}")
}

fn is_space(byte: u8) -> bool {
    matches!(byte, b' ' | b'\t' | b'\n' | b'\r' | 0x0b | 0x0c)
}

/// A PHP number: what a numeric string, arithmetic and
/// `NumberUtil::normalize()` give.
#[derive(Clone, Copy, Debug, PartialEq)]
pub enum Num {
    /// An int.
    Int(i64),
    /// A float.
    Float(f64),
}

impl Num {
    /// `(float)` of the number.
    pub fn to_f64(self) -> f64 {
        match self {
            Num::Int(n) => n as f64,
            Num::Float(f) => f,
        }
    }
}

/// The length of the longest prefix of `bytes` that is a decimal number
/// (`digits [. digits] [e [sign] digits]` or `. digits ...`), or 0.
fn number_len(bytes: &[u8]) -> usize {
    let digits = |from: usize| {
        bytes.get(from..).map_or(0, |rest| {
            rest.iter().take_while(|b| b.is_ascii_digit()).count()
        })
    };
    let whole = digits(0);
    let mut end = whole;
    let mut any = whole > 0;
    if bytes.get(end) == Some(&b'.') {
        let fraction = digits(end + 1);
        if any || fraction > 0 {
            end += 1 + fraction;
            any = true;
        }
    }
    if !any {
        return 0;
    }
    if matches!(bytes.get(end), Some(b'e' | b'E')) {
        let signed = usize::from(matches!(bytes.get(end + 1), Some(b'+' | b'-')));
        let exponent = digits(end + 1 + signed);
        if exponent > 0 {
            end += 1 + signed + exponent;
        }
    }
    end
}

/// Reads `text` as `is_numeric_string_ex()` does: leading whitespace, a
/// sign, a number, and whether anything but whitespace follows it.
fn numeric_prefix(text: &str) -> Option<(Num, bool)> {
    let bytes = text.as_bytes();
    let start = bytes.iter().take_while(|b| is_space(**b)).count();
    let rest = bytes.get(start..).unwrap_or_default();
    let signed = usize::from(matches!(rest.first(), Some(b'+' | b'-')));
    let body = rest.get(signed..).unwrap_or_default();
    let len = number_len(body);
    if len == 0 {
        return None;
    }
    let number = body.get(..len).unwrap_or_default();
    let tail = body.get(len..).unwrap_or_default();
    let trailing = !tail.iter().all(|b| is_space(*b));
    let text = rest.get(..signed + len).unwrap_or_default();
    let text = core::str::from_utf8(text).unwrap_or_default();
    let value = if number.iter().all(u8::is_ascii_digit) {
        let zeros = number.iter().take_while(|b| **b == b'0').count();
        let digits = body.get(zeros..).unwrap_or_default();
        int_or_float(digits, len - zeros, rest.first() == Some(&b'-'), tail)
            .map_or_else(|| Num::Float(parse(text)), Num::Int)
    } else {
        Num::Float(parse(text))
    };
    Some((value, trailing))
}

/// The int of `count` significant digits at the start of `digits` (the
/// rest of the string), or `None` where PHP reads a float: 20 digits or
/// more, or 19 that `strcmp()` does not put below "9223372036854775808".
fn int_or_float(digits: &[u8], count: usize, negative: bool, tail: &[u8]) -> Option<i64> {
    if count >= 20 {
        return None;
    }
    let magnitude = digits
        .iter()
        .take(count)
        .fold(0u64, |n, d| n * 10 + u64::from(d - b'0'));
    if count == 19 {
        // PHP's pointer stops on the sign of an exponent without digits,
        // one byte late, and compares from there.
        let late = matches!(tail, [b'e' | b'E', b'+' | b'-', ..]);
        let compared = digits.get(usize::from(late)..).unwrap_or_default();
        let compared = compared.split(|b| *b == 0).next().unwrap_or_default();
        match compared.cmp(b"9223372036854775808".as_slice()) {
            Ordering::Less => {}
            Ordering::Equal if negative => {}
            _ => return None,
        }
    }
    let value = magnitude as i64;
    Some(if negative {
        value.wrapping_neg()
    } else {
        value
    })
}

/// `is_numeric()` of a string.
pub fn is_numeric(text: &str) -> bool {
    matches!(numeric_prefix(text), Some((_, false)))
}

/// The number a string gives in arithmetic: its numeric prefix, or `None`
/// where PHP 8 throws a `TypeError`.
pub fn arithmetic(text: &str) -> Option<Num> {
    numeric_prefix(text).map(|(number, _)| number)
}

/// `(float) $text`: `strtod()` of the leading number, 0 without one.
pub fn to_float(text: &str) -> f64 {
    let bytes = text.as_bytes();
    let start = bytes.iter().take_while(|b| is_space(**b)).count();
    let rest = bytes.get(start..).unwrap_or_default();
    let signed = usize::from(matches!(rest.first(), Some(b'+' | b'-')));
    let len = number_len(rest.get(signed..).unwrap_or_default());
    if len == 0 {
        return 0.0;
    }
    let text = rest.get(..signed + len).unwrap_or_default();
    parse(core::str::from_utf8(text).unwrap_or_default())
}

/// `(int) $text`: the numeric prefix, a float one saturated to the int
/// range, 0 without one.
pub fn to_int(text: &str) -> i64 {
    match arithmetic(text) {
        Some(Num::Int(n)) => n,
        // `as` saturates as `zend_dval_to_lval_cap()` does.
        Some(Num::Float(f)) if f.is_finite() => f as i64,
        _ => 0,
    }
}

/// `trim()` with its default characters, " \t\n\r\0\x0B".
pub fn trim(text: &str) -> &str {
    text.trim_matches([' ', '\t', '\n', '\r', '\0', '\x0b'])
}

/// `stripslashes()`.
pub fn stripslashes(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut chars = text.chars();
    while let Some(c) = chars.next() {
        if c != '\\' {
            out.push(c);
            continue;
        }
        match chars.next() {
            Some('0') => out.push('\0'),
            Some(next) => out.push(next),
            None => {}
        }
    }
    out
}

/// `str_replace($search, $replace, $subject)` with an array of searches,
/// each applied in turn to the result of the last; empty ones are skipped.
pub fn str_replace(search: &[&str], replace: &str, subject: &str) -> String {
    let mut out = subject.to_string();
    for needle in search.iter().filter(|s| !s.is_empty()) {
        out = out.replace(needle, replace);
    }
    out
}

/// Bytes kept in order, as a string of ASCII.
pub(crate) fn ascii(bytes: Vec<u8>) -> String {
    bytes.into_iter().map(char::from).collect()
}
