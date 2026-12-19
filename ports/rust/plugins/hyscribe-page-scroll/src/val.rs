// SPDX-License-Identifier: AGPL-3.0-or-later

//! PHP values as the option and the hooks hand them over: arrays in order,
//! read from the JSON the host writes and written back as JSON objects,
//! with the casts and comparisons the plugin's code relies on.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::fmt;

use serde::de::{Deserialize, Deserializer, MapAccess, SeqAccess, Visitor};

/// An array key: a string that reads as a canonical integer is one.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Key {
    /// An integer key.
    Int(i64),
    /// A string key.
    Str(String),
}

impl Key {
    /// The key PHP makes of `text`.
    pub fn of(text: &str) -> Key {
        let digits = text.strip_prefix('-').unwrap_or(text);
        let canonical = match digits.as_bytes() {
            [b'0'] => digits.len() == text.len(),
            [b'1'..=b'9', rest @ ..] => rest.iter().all(u8::is_ascii_digit),
            _ => false,
        };
        match text.parse() {
            Ok(n) if canonical => Key::Int(n),
            _ => Key::Str(text.into()),
        }
    }

    /// The key as a string.
    pub fn text(&self) -> String {
        match self {
            Key::Int(n) => n.to_string(),
            Key::Str(text) => text.clone(),
        }
    }
}

/// A PHP value.
#[derive(Clone, Debug, PartialEq)]
pub enum Val {
    /// `null`.
    Null,
    /// A boolean.
    Bool(bool),
    /// An integer.
    Int(i64),
    /// A float.
    Float(f64),
    /// A string.
    Str(String),
    /// An array, in order.
    Arr(Vec<(Key, Val)>),
}

impl Val {
    /// A string value.
    pub fn str(text: &str) -> Val {
        Val::Str(text.into())
    }

    /// `$array[ $key ]` of an array; none for another value or a key it
    /// lacks.
    pub fn get(&self, key: &str) -> Option<&Val> {
        let key = Key::of(key);
        self.entries()
            .iter()
            .find(|(k, _)| *k == key)
            .map(|(_, v)| v)
    }

    /// `isset( $array[ $key ] )`.
    pub fn isset(&self, key: &str) -> bool {
        self.get(key).is_some_and(|value| *value != Val::Null)
    }

    /// `$array[ $key ] = $value`: replaced in place, or added at the end.
    pub fn set(&mut self, key: &str, value: Val) {
        let key = Key::of(key);
        if let Val::Arr(entries) = self {
            match entries.iter_mut().find(|(k, _)| *k == key) {
                Some(entry) => entry.1 = value,
                None => entries.push((key, value)),
            }
        }
    }

    /// `$array[] = $value`: at the integer key after the largest.
    pub fn push(&mut self, value: Val) {
        let next = self.entries().iter().filter_map(|(key, _)| match key {
            Key::Int(n) => Some(n.saturating_add(1)),
            Key::Str(_) => None,
        });
        let next = next.max().unwrap_or(0);
        if let Val::Arr(entries) = self {
            entries.push((Key::Int(next), value));
        }
    }

    /// The entries of an array, none for another value.
    pub fn entries(&self) -> &[(Key, Val)] {
        match self {
            Val::Arr(entries) => entries,
            _ => &[],
        }
    }

    /// `(array) $value`: `null` is empty, another scalar its own one entry.
    pub fn to_array(self) -> Vec<(Key, Val)> {
        match self {
            Val::Arr(entries) => entries,
            Val::Null => Vec::new(),
            scalar => Vec::from([(Key::Int(0), scalar)]),
        }
    }

    /// PHP's `(string)`: `Array` for an array.
    pub fn text(&self) -> String {
        match self {
            Val::Null | Val::Bool(false) => String::new(),
            Val::Bool(true) => "1".into(),
            Val::Int(n) => n.to_string(),
            Val::Float(f) => format!("{f}"),
            Val::Str(text) => text.clone(),
            Val::Arr(_) => "Array".into(),
        }
    }

    /// `! empty( $value )`.
    pub fn truthy(&self) -> bool {
        match self {
            Val::Null => false,
            Val::Bool(b) => *b,
            Val::Int(n) => *n != 0,
            Val::Float(f) => *f != 0.0,
            Val::Str(text) => !text.is_empty() && text != "0",
            Val::Arr(entries) => !entries.is_empty(),
        }
    }

    /// `$value == 'true'`, PHP 8's loose comparison with that string.
    pub fn is_true(&self) -> bool {
        matches!(self, Val::Bool(true)) || matches!(self, Val::Str(text) if text == "true")
    }

    /// The value as JSON, every array an object so its keys come back.
    pub fn json(&self) -> String {
        let mut out = String::new();
        self.write_json(&mut out);
        out
    }

    fn write_json(&self, out: &mut String) {
        match self {
            Val::Null => out.push_str("null"),
            Val::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Val::Int(n) => out.push_str(&n.to_string()),
            Val::Float(f) if f.is_finite() => out.push_str(&format!("{f:?}")),
            Val::Float(_) => out.push('0'),
            Val::Str(text) => json_text(text, out),
            Val::Arr(entries) => {
                out.push('{');
                for (n, (key, value)) in entries.iter().enumerate() {
                    if n > 0 {
                        out.push(',');
                    }
                    json_text(&key.text(), out);
                    out.push(':');
                    value.write_json(out);
                }
                out.push('}');
            }
        }
    }

    /// A value from JSON; none when it does not parse.
    pub fn parse_json(json: &str) -> Option<Val> {
        serde_json::from_str(json).ok()
    }
}

/// `text` as a JSON string.
fn json_text(text: &str, out: &mut String) {
    out.push('"');
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            c if u32::from(c) < 0x20 => out.push_str(&format!("\\u{:04x}", u32::from(c))),
            c => out.push(c),
        }
    }
    out.push('"');
}

impl<'de> Deserialize<'de> for Val {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Val, D::Error> {
        deserializer.deserialize_any(ValVisitor)
    }
}

struct ValVisitor;

impl<'de> Visitor<'de> for ValVisitor {
    type Value = Val;

    fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
        f.write_str("a JSON value")
    }

    fn visit_unit<E>(self) -> Result<Val, E> {
        Ok(Val::Null)
    }

    fn visit_bool<E>(self, b: bool) -> Result<Val, E> {
        Ok(Val::Bool(b))
    }

    fn visit_i64<E>(self, n: i64) -> Result<Val, E> {
        Ok(Val::Int(n))
    }

    fn visit_u64<E>(self, n: u64) -> Result<Val, E> {
        Ok(i64::try_from(n).map_or(Val::Float(n as f64), Val::Int))
    }

    fn visit_f64<E>(self, f: f64) -> Result<Val, E> {
        Ok(Val::Float(f))
    }

    fn visit_str<E>(self, text: &str) -> Result<Val, E> {
        Ok(Val::str(text))
    }

    fn visit_seq<A: SeqAccess<'de>>(self, mut seq: A) -> Result<Val, A::Error> {
        let mut entries = Vec::new();
        while let Some(value) = seq.next_element::<Val>()? {
            entries.push((Key::Int(entries.len() as i64), value));
        }
        Ok(Val::Arr(entries))
    }

    fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<Val, A::Error> {
        let mut array = Val::Arr(Vec::new());
        while let Some((key, value)) = map.next_entry::<String, Val>()? {
            array.set(&key, value);
        }
        Ok(array)
    }
}

/// The number PHP's `is_numeric()` sees in `text`: optional surrounding
/// whitespace, a sign, digits with an optional fraction, an optional
/// exponent; none when it is not numeric.
pub fn numeric(text: &str) -> Option<f64> {
    let space = |c: char| matches!(c, ' ' | '\t' | '\n' | '\r' | '\x0b' | '\x0c');
    let trimmed = text.trim_matches(space);
    // Rust's grammar wants the signs, digits, point and exponent where PHP
    // does; the letter check keeps out its `inf` and `NaN`.
    let plain = trimmed
        .chars()
        .all(|c| c.is_ascii_digit() || "+-.eE".contains(c));
    plain.then_some(trimmed).and_then(|text| text.parse().ok())
}

/// `$i < $text`, PHP 8's comparison of an integer with a string: as
/// numbers when the string is numeric, else as strings.
pub fn int_less_than(i: i64, text: &str) -> bool {
    match numeric(text) {
        Some(number) => (i as f64) < number,
        // Never equal: the integer's own text is numeric.
        None => i.to_string().as_str().lt(text),
    }
}

/// `addslashes()`.
pub fn addslashes(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '\'' | '"' | '\\' => {
                out.push('\\');
                out.push(c);
            }
            '\0' => out.push_str("\\0"),
            c => out.push(c),
        }
    }
    out
}

/// `stripslashes()`.
pub fn stripslashes(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut chars = text.chars();
    while let Some(c) = chars.next() {
        match c {
            '\\' => match chars.next() {
                Some('0') => out.push('\0'),
                Some(next) => out.push(next),
                None => {}
            },
            c => out.push(c),
        }
    }
    out
}

#[cfg(test)]
mod tests;
