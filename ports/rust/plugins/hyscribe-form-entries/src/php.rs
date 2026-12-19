// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP values an entry holds: `serialize()` and `unserialize()` of the
//! scalars and arrays CFDB7 stores, JSON as `json_decode( $json, true )`
//! reads it and `wp_json_encode()` writes it, and the string functions its
//! screens call.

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

/// A PHP value; a float keeps the text it is written as.
#[derive(Clone, Debug, PartialEq)]
pub enum Val {
    /// `null`.
    Null,
    /// A boolean.
    Bool(bool),
    /// An integer.
    Int(i64),
    /// A float.
    Float(String),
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

    /// The value at `key` of an array.
    pub fn get(&self, key: &str) -> Option<&Val> {
        let key = Key::of(key);
        match self {
            Val::Arr(entries) => entries.iter().find(|(k, _)| *k == key).map(|(_, v)| v),
            _ => None,
        }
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

    /// The entries of an array, none for another value.
    pub fn entries(&self) -> &[(Key, Val)] {
        match self {
            Val::Arr(entries) => entries,
            _ => &[],
        }
    }

    /// PHP's `(string)`: `Array` for an array.
    pub fn text(&self) -> String {
        match self {
            Val::Null | Val::Bool(false) => String::new(),
            Val::Bool(true) => "1".into(),
            Val::Int(n) => n.to_string(),
            Val::Float(text) | Val::Str(text) => text.clone(),
            Val::Arr(_) => "Array".into(),
        }
    }

    /// PHP's truthiness.
    pub fn truthy(&self) -> bool {
        match self {
            Val::Null => false,
            Val::Bool(b) => *b,
            Val::Int(n) => *n != 0,
            Val::Float(text) => text.parse::<f64>().ok().is_none_or(|f| f != 0.0),
            Val::Str(text) => !text.is_empty() && text != "0",
            Val::Arr(entries) => !entries.is_empty(),
        }
    }

    /// `isset( $array[ $key ] )`.
    pub fn isset(&self, key: &str) -> bool {
        self.get(key).is_some_and(|value| *value != Val::Null)
    }

    /// `implode( ', ', $array )`.
    pub fn implode(&self) -> String {
        let texts: Vec<String> = self.entries().iter().map(|(_, v)| v.text()).collect();
        texts.join(", ")
    }

    /// `serialize( $value )`.
    pub fn serialize(&self) -> String {
        let mut out = String::new();
        self.write(&mut out);
        out
    }

    fn write(&self, out: &mut String) {
        match self {
            Val::Null => out.push_str("N;"),
            Val::Bool(b) => out.push_str(if *b { "b:1;" } else { "b:0;" }),
            Val::Int(n) => out.push_str(&format!("i:{n};")),
            Val::Float(text) => out.push_str(&format!("d:{text};")),
            Val::Str(text) => out.push_str(&format!("s:{}:\"{text}\";", text.len())),
            Val::Arr(entries) => {
                out.push_str(&format!("a:{}:{{", entries.len()));
                for (key, value) in entries {
                    match key {
                        Key::Int(n) => Val::Int(*n).write(out),
                        Key::Str(text) => Val::str(text).write(out),
                    }
                    value.write(out);
                }
                out.push('}');
            }
        }
    }

    /// `unserialize( $text, array( 'allowed_classes' => false ) )` of the
    /// scalars and arrays a form's values are; none for any other text, an
    /// object or a string that is not UTF-8.
    pub fn unserialize(text: &str) -> Option<Val> {
        Reader { text, at: 0 }.value(0)
    }

    /// `json_decode( $json, true )`, none when it is not JSON.
    pub fn parse_json(json: &str) -> Option<Val> {
        serde_json::from_str(json).ok()
    }

    /// The value as `wp_json_encode()` writes it: an array with the keys
    /// 0 to n - 1 in order as a list, any other as an object.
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
            Val::Float(text) => match text.parse::<f64>() {
                Ok(f) if f.is_finite() => out.push_str(text),
                _ => out.push('0'),
            },
            Val::Str(text) => json_text(text, out),
            Val::Arr(entries) => {
                let list = entries
                    .iter()
                    .enumerate()
                    .all(|(n, (key, _))| *key == Key::Int(n as i64));
                out.push(if list { '[' } else { '{' });
                for (n, (key, value)) in entries.iter().enumerate() {
                    if n > 0 {
                        out.push(',');
                    }
                    if !list {
                        json_text(&key.text(), out);
                        out.push(':');
                    }
                    value.write_json(out);
                }
                out.push(if list { ']' } else { '}' });
            }
        }
    }
}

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

/// Nested arrays deeper than this are not read, which bounds the stack.
const MAX_DEPTH: usize = 64;

struct Reader<'a> {
    text: &'a str,
    at: usize,
}

impl<'a> Reader<'a> {
    fn rest(&self) -> &'a str {
        let text = self.text;
        text.get(self.at..).unwrap_or_default()
    }

    fn eat(&mut self, expected: &str) -> Option<()> {
        self.rest()
            .starts_with(expected)
            .then(|| self.at += expected.len())
    }

    /// The text up to `end`, which is eaten too.
    fn until(&mut self, end: char) -> Option<&'a str> {
        let rest = self.rest();
        let found = rest.find(end)?;
        self.at += found + end.len_utf8();
        rest.get(..found)
    }

    fn int(&mut self, end: char) -> Option<i64> {
        self.until(end)?.parse().ok()
    }

    fn string(&mut self) -> Option<String> {
        let len = usize::try_from(self.int(':')?).ok()?;
        self.eat("\"")?;
        let text = self.text.get(self.at..self.at.saturating_add(len))?;
        self.at += len;
        self.eat("\";")?;
        Some(text.into())
    }

    fn value(&mut self, depth: usize) -> Option<Val> {
        let kind = self.rest().get(..2)?;
        self.at += 2;
        match kind {
            "N;" => Some(Val::Null),
            "b:" => match self.until(';')? {
                "0" => Some(Val::Bool(false)),
                "1" => Some(Val::Bool(true)),
                _ => None,
            },
            "i:" => self.int(';').map(Val::Int),
            "d:" => {
                let text = self.until(';')?;
                let number = text.parse::<f64>().is_ok() || ["INF", "-INF", "NAN"].contains(&text);
                number.then(|| Val::Float(text.into()))
            }
            "s:" => self.string().map(Val::Str),
            "a:" if depth < MAX_DEPTH => {
                let count = usize::try_from(self.int(':')?).ok()?;
                self.eat("{")?;
                let mut entries: Vec<(Key, Val)> = Vec::new();
                for _ in 0..count {
                    let key = match self.value(MAX_DEPTH)? {
                        Val::Int(n) => Key::Int(n),
                        Val::Str(text) => Key::Str(text),
                        _ => return None,
                    };
                    let value = self.value(depth + 1)?;
                    match entries.iter_mut().find(|(k, _)| *k == key) {
                        Some(entry) => entry.1 = value,
                        None => entries.push((key, value)),
                    }
                }
                self.eat("}")?;
                Some(Val::Arr(entries))
            }
            _ => None,
        }
    }
}

impl<'de> Deserialize<'de> for Val {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Val, D::Error> {
        deserializer.deserialize_any(JsonVisitor)
    }
}

struct JsonVisitor;

impl<'de> Visitor<'de> for JsonVisitor {
    type Value = Val;

    fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
        f.write_str("JSON")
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
        Ok(i64::try_from(n).map_or_else(|_| Val::Float(format!("{n}")), Val::Int))
    }

    fn visit_f64<E>(self, f: f64) -> Result<Val, E> {
        Ok(Val::Float(format!("{f}")))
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

/// A list's entries, keyed 0 to n - 1.
pub fn list(values: Vec<Val>) -> Vec<(Key, Val)> {
    let keys = (0..).map(Key::Int);
    keys.zip(values).collect()
}

/// `str_replace( $search, $replace, $subject )` with arrays of pairs,
/// each replaced in the result of the one before.
pub fn str_replace(pairs: &[(&str, &str)], subject: &str) -> String {
    let mut out = String::from(subject);
    for (search, replace) in pairs {
        out = out.replace(search, replace);
    }
    out
}

/// `str_replace()` of a value: a scalar as its string, an array's
/// scalars each, an array inside it as it is.
pub fn str_replace_val(pairs: &[(&str, &str)], subject: &Val) -> Val {
    match subject {
        Val::Arr(entries) => Val::Arr(
            entries
                .iter()
                .map(|(key, value)| match value {
                    Val::Arr(_) => (key.clone(), value.clone()),
                    value => (key.clone(), Val::Str(str_replace(pairs, &value.text()))),
                })
                .collect(),
        ),
        value => Val::Str(str_replace(pairs, &value.text())),
    }
}

/// `ucwords( $text )`: the first letter of each word upper case.
pub fn ucwords(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut start = true;
    for c in text.chars() {
        out.push(if start { c.to_ascii_uppercase() } else { c });
        start = matches!(c, ' ' | '\t' | '\r' | '\n' | '\x0c' | '\x0b');
    }
    out
}

/// `nl2br( $text )`: `<br />` before each line break, `\r\n` and `\n\r`
/// counting as one.
pub fn nl2br(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut chars = text.chars().peekable();
    while let Some(c) = chars.next() {
        if matches!(c, '\r' | '\n') {
            out.push_str("<br />");
            out.push(c);
            let pair = if c == '\r' { '\n' } else { '\r' };
            if let Some(next) = chars.next_if_eq(&pair) {
                out.push(next);
            }
        } else {
            out.push(c);
        }
    }
    out
}

/// PHP's `(int)` of a string: its leading integer after any white space.
pub fn intval(text: &str) -> i64 {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let (negative, digits) = match text.strip_prefix('-') {
        Some(rest) => (true, rest),
        None => (false, text.strip_prefix('+').unwrap_or(text)),
    };
    let end = digits
        .find(|c: char| !c.is_ascii_digit())
        .unwrap_or(digits.len());
    let digits = digits.get(..end).unwrap_or_default();
    digits.parse::<i64>().map_or_else(
        |_| match digits.is_empty() {
            true => 0,
            false if negative => i64::MIN,
            false => i64::MAX,
        },
        |n| if negative { -n } else { n },
    )
}

/// PHP's `empty()` of a request argument.
pub fn empty(text: Option<&str>) -> bool {
    matches!(text, None | Some("" | "0"))
}

/// `substr( $text, 0, $len )`, cut back to a whole character.
pub fn cut(text: &str, len: usize) -> &str {
    let mut end = len.min(text.len());
    while !text.is_char_boundary(end) {
        end -= 1;
    }
    text.get(..end).unwrap_or_default()
}

#[cfg(test)]
mod tests;
