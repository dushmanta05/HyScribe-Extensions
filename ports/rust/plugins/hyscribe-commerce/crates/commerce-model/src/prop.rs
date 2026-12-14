// SPDX-License-Identifier: AGPL-3.0-or-later

//! A property of a data object: the PHP values `WC_Data` holds, with arrays
//! kept in order as PHP keeps them.

use alloc::string::String;
use alloc::vec::Vec;
use core::fmt::Write;

use hyscribe_sdk::Value;

use crate::date::WcDateTime;

/// An array key: PHP turns a decimal integer string into an integer.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Key {
    /// An integer key.
    Int(i64),
    /// A string key.
    Str(String),
}

impl Key {
    /// The key PHP makes of `text`: an integer when it is a canonical one.
    pub fn of(text: &str) -> Key {
        let canonical = match text.strip_prefix('-') {
            Some(rest) => !rest.starts_with('0') && !rest.is_empty(),
            None => text == "0" || !text.starts_with('0'),
        };
        match canonical
            && text
                .bytes()
                .skip(usize::from(text.starts_with('-')))
                .all(|b| b.is_ascii_digit())
        {
            true => text
                .parse()
                .map_or_else(|_| Key::Str(text.into()), Key::Int),
            false => Key::Str(text.into()),
        }
    }
}

/// A PHP value as a property holds it.
#[derive(Clone, Debug, PartialEq)]
pub enum Prop {
    /// `null`.
    Null,
    /// A `bool`.
    Bool(bool),
    /// An `int`.
    Int(i64),
    /// A `float`.
    Float(f64),
    /// A `string`.
    Text(String),
    /// An array, in order.
    Array(Vec<(Key, Prop)>),
    /// A `WC_DateTime`.
    Date(WcDateTime),
}

impl Prop {
    /// The property a host value is: JSON arrays and objects become arrays.
    pub fn from_value(value: &Value) -> Prop {
        match value {
            Value::Null => Prop::Null,
            Value::Bool(b) => Prop::Bool(*b),
            Value::Int(n) => Prop::Int(*n),
            Value::Float(f) => Prop::Float(*f),
            Value::Text(text) => Prop::Text(text.clone()),
            Value::Json(json) => Prop::from_json(json).unwrap_or(Prop::Null),
        }
    }

    /// The host value of a property: arrays as JSON, a date as `__toString()`.
    pub fn to_value(&self) -> Value {
        match self {
            Prop::Null => Value::Null,
            Prop::Bool(b) => Value::Bool(*b),
            Prop::Int(n) => Value::Int(*n),
            Prop::Float(f) => Value::Float(*f),
            Prop::Text(text) => Value::Text(text.clone()),
            Prop::Array(_) => Value::Json(self.to_json()),
            Prop::Date(date) => Value::Text(date.to_atom()),
        }
    }

    /// PHP's `empty()`.
    pub fn is_empty(&self) -> bool {
        match self {
            Prop::Null => true,
            Prop::Bool(b) => !b,
            Prop::Int(n) => *n == 0,
            Prop::Float(f) => *f == 0.0,
            Prop::Text(text) => text.is_empty() || text == "0",
            Prop::Array(items) => items.is_empty(),
            Prop::Date(_) => false,
        }
    }

    /// PHP's `!==`: a date is an object, never identical to another.
    pub fn identical(&self, other: &Prop) -> bool {
        match (self, other) {
            (Prop::Date(_), _) | (_, Prop::Date(_)) => false,
            (Prop::Array(a), Prop::Array(b)) => {
                a.len() == b.len()
                    && a.iter()
                        .zip(b)
                        .all(|((ka, va), (kb, vb))| ka == kb && va.identical(vb))
            }
            _ => self == other,
        }
    }

    /// `array_replace_recursive( $self, $changes )` of one property.
    pub fn replace_recursive(&self, with: &Prop) -> Prop {
        let (Prop::Array(base), Prop::Array(over)) = (self, with) else {
            return with.clone();
        };
        let mut merged = base.clone();
        for (key, value) in over {
            match merged.iter_mut().find(|(k, _)| k == key) {
                Some((_, slot)) => *slot = slot.replace_recursive(value),
                None => merged.push((key.clone(), value.clone())),
            }
        }
        Prop::Array(merged)
    }

    /// A property from JSON text; none for text that is not JSON.
    pub fn from_json(json: &str) -> Option<Prop> {
        let mut reader = Reader {
            rest: json.trim_matches([' ', '\t', '\n', '\r']),
            depth: 0,
        };
        let prop = reader.value()?;
        reader.rest.is_empty().then_some(prop)
    }

    /// The JSON of a property; a list when its keys run from 0.
    pub fn to_json(&self) -> String {
        let mut out = String::new();
        self.write_json(&mut out);
        out
    }

    fn write_json(&self, out: &mut String) {
        match self {
            Prop::Null => out.push_str("null"),
            Prop::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Prop::Int(n) => drop(write!(out, "{n}")),
            Prop::Float(f) if f.is_finite() => drop(write!(out, "{f:?}")),
            Prop::Float(_) => out.push('0'),
            Prop::Text(text) => out.push_str(&hyscribe_sdk::json::string(text)),
            Prop::Date(date) => out.push_str(&hyscribe_sdk::json::string(&date.to_atom())),
            Prop::Array(items) => {
                let list = items
                    .iter()
                    .enumerate()
                    .all(|(i, (k, _))| *k == Key::Int(i as i64));
                out.push(if list { '[' } else { '{' });
                for (i, (key, value)) in items.iter().enumerate() {
                    if i > 0 {
                        out.push(',');
                    }
                    if !list {
                        match key {
                            Key::Int(n) => drop(write!(out, "\"{n}\"")),
                            Key::Str(s) => out.push_str(&hyscribe_sdk::json::string(s)),
                        }
                        out.push(':');
                    }
                    value.write_json(out);
                }
                out.push(if list { ']' } else { '}' });
            }
        }
    }
}

/// How deep arrays may nest, as PHP's `json_decode()` allows.
const DEPTH: usize = 512;

struct Reader<'a> {
    rest: &'a str,
    depth: usize,
}

impl Reader<'_> {
    fn skip(&mut self) {
        self.rest = self.rest.trim_start_matches([' ', '\t', '\n', '\r']);
    }

    fn eat(&mut self, text: &str) -> bool {
        self.skip();
        self.rest.strip_prefix(text).is_some_and(|rest| {
            self.rest = rest;
            true
        })
    }

    fn value(&mut self) -> Option<Prop> {
        self.skip();
        let first = self.rest.chars().next()?;
        match first {
            '"' => self.string().map(Prop::Text),
            '[' | '{' => self.array(first),
            't' => self.eat("true").then_some(Prop::Bool(true)),
            'f' => self.eat("false").then_some(Prop::Bool(false)),
            'n' => self.eat("null").then_some(Prop::Null),
            _ => self.number(),
        }
    }

    fn number(&mut self) -> Option<Prop> {
        let end = self
            .rest
            .find(|c: char| !matches!(c, '0'..='9' | '-' | '+' | '.' | 'e' | 'E'))
            .unwrap_or(self.rest.len());
        let (text, rest) = self.rest.split_at(end);
        if !is_json_number(text) {
            return None;
        }
        self.rest = rest;
        match text.parse::<i64>() {
            Ok(n) => Some(Prop::Int(n)),
            Err(_) => text
                .parse::<f64>()
                .ok()
                .filter(|f| f.is_finite())
                .map(Prop::Float),
        }
    }

    fn string(&mut self) -> Option<String> {
        let body = self.rest.strip_prefix('"')?;
        let mut chars = body.char_indices();
        let mut out = String::new();
        while let Some((at, c)) = chars.next() {
            match c {
                '"' => {
                    self.rest = body.split_at(at + 1).1;
                    return Some(out);
                }
                '\\' => match chars.next()?.1 {
                    '"' => out.push('"'),
                    '\\' => out.push('\\'),
                    '/' => out.push('/'),
                    'b' => out.push('\u{8}'),
                    'f' => out.push('\u{c}'),
                    'n' => out.push('\n'),
                    'r' => out.push('\r'),
                    't' => out.push('\t'),
                    'u' => out.push(unicode(&mut chars)?),
                    _ => return None,
                },
                c if c < ' ' => return None,
                c => out.push(c),
            }
        }
        None
    }

    fn array(&mut self, open: char) -> Option<Prop> {
        self.depth += 1;
        if self.depth > DEPTH {
            return None;
        }
        self.rest = self.rest.split_at(1).1;
        let close = if open == '[' { "]" } else { "}" };
        let mut items = Vec::new();
        if !self.eat(close) {
            loop {
                let key = if open == '{' {
                    self.skip();
                    let key = self.string()?;
                    self.eat(":").then_some(())?;
                    Key::of(&key)
                } else {
                    Key::Int(items.len() as i64)
                };
                let value = self.value()?;
                match items.iter_mut().find(|(k, _): &&mut (Key, Prop)| *k == key) {
                    Some((_, slot)) => *slot = value,
                    None => items.push((key, value)),
                }
                if self.eat(close) {
                    break;
                }
                self.eat(",").then_some(())?;
            }
        }
        self.depth -= 1;
        Some(Prop::Array(items))
    }
}

/// The character of a `\u` escape, joining a surrogate pair.
fn unicode(chars: &mut core::str::CharIndices) -> Option<char> {
    let unit = |chars: &mut core::str::CharIndices| -> Option<u32> {
        let mut n = 0;
        for _ in 0..4 {
            n = n * 16 + chars.next()?.1.to_digit(16)?;
        }
        Some(n)
    };
    let high = unit(chars)?;
    match high {
        0xD800..=0xDBFF => {
            (chars.next()?.1 == '\\' && chars.next()?.1 == 'u').then_some(())?;
            let low = unit(chars)?;
            (0xDC00..=0xDFFF).contains(&low).then_some(())?;
            char::from_u32(0x10000 + ((high - 0xD800) << 10) + (low - 0xDC00))
        }
        _ => char::from_u32(high),
    }
}

/// `-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?`.
fn is_json_number(text: &str) -> bool {
    let digits = |part: &str| !part.is_empty() && part.bytes().all(|b| b.is_ascii_digit());
    let text = text.strip_prefix('-').unwrap_or(text);
    let (mantissa, exponent) = match text.split_once(['e', 'E']) {
        Some((mantissa, exponent)) => (
            mantissa,
            Some(exponent.strip_prefix(['+', '-']).unwrap_or(exponent)),
        ),
        None => (text, None),
    };
    let (whole, fraction) = match mantissa.split_once('.') {
        Some((whole, fraction)) => (whole, Some(fraction)),
        None => (mantissa, None),
    };
    digits(whole)
        && (whole == "0" || !whole.starts_with('0'))
        && fraction.is_none_or(digits)
        && exponent.is_none_or(digits)
}
