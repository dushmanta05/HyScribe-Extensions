// SPDX-License-Identifier: AGPL-3.0-or-later

//! An action's arguments as PHP holds them, and `json_decode( $json, true )`
//! and `wp_json_encode()` as Action Scheduler stores and reads them.

use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::fmt::Write;

use hyscribe_sdk::Value;

use crate::php::gcvt;

/// A PHP value of an action's arguments; an array keeps its keys in order.
#[derive(Clone, Debug, PartialEq)]
pub enum Json {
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
    /// An array, list or map.
    Array(Vec<(Key, Json)>),
}

/// An array's key, as PHP normalizes it.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Key {
    /// An integer key.
    Int(i64),
    /// A string key.
    Str(String),
}

impl Key {
    /// `"5"` read as PHP reads an array key: an integer when it is one.
    fn of(text: String) -> Key {
        let canonical = match text.strip_prefix('-') {
            Some(digits) => !digits.is_empty() && !digits.starts_with('0'),
            None => text == "0" || !text.starts_with('0'),
        };
        let digits = text.trim_start_matches('-');
        if canonical
            && !digits.is_empty()
            && digits.bytes().all(|b| b.is_ascii_digit())
            && let Ok(n) = text.parse()
        {
            return Key::Int(n);
        }
        Key::Str(text)
    }
}

/// The nesting `json_decode()` and `json_encode()` allow.
const DEPTH: usize = 512;

impl Json {
    /// `json_decode( $text, true )`: none where PHP answers `null` for an
    /// error.
    pub fn decode(text: &[u8]) -> Option<Json> {
        let text = core::str::from_utf8(text).ok()?;
        let mut reader = Reader { text, at: 0 };
        let value = reader.value(0)?;
        reader.space();
        (reader.at == text.len()).then_some(value)
    }

    /// `json_encode( $value )`: none for a float that is not finite or
    /// arrays nested deeper than PHP allows.
    pub fn encode(&self) -> Option<String> {
        let mut out = String::new();
        self.write(&mut out, 0)?;
        Some(out)
    }

    fn write(&self, out: &mut String, depth: usize) -> Option<()> {
        match self {
            Json::Null => out.push_str("null"),
            Json::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Json::Int(n) => out.push_str(&n.to_string()),
            Json::Float(f) if f.is_finite() => out.push_str(&gcvt(*f, None, 'e')),
            Json::Float(_) => return None,
            Json::Str(text) => quote(out, text),
            Json::Array(items) => {
                if depth >= DEPTH {
                    return None;
                }
                let list = items
                    .iter()
                    .enumerate()
                    .all(|(i, (key, _))| *key == Key::Int(i64::try_from(i).unwrap_or(i64::MAX)));
                out.push(if list { '[' } else { '{' });
                for (i, (key, value)) in items.iter().enumerate() {
                    if i > 0 {
                        out.push(',');
                    }
                    if !list {
                        match key {
                            Key::Int(n) => quote(out, &n.to_string()),
                            Key::Str(text) => quote(out, text),
                        }
                        out.push(':');
                    }
                    value.write(out, depth + 1)?;
                }
                out.push(if list { ']' } else { '}' });
            }
        }
        Some(())
    }

    /// The value a callback gets: an array as its JSON.
    pub fn value(&self) -> Value {
        match self {
            Json::Null => Value::Null,
            Json::Bool(b) => Value::Bool(*b),
            Json::Int(n) => Value::Int(*n),
            Json::Float(f) => Value::Float(*f),
            Json::Str(text) => Value::Text(text.clone()),
            Json::Array(_) => self.encode().map_or(Value::Null, Value::Json),
        }
    }

    /// `array_values( $array )`, empty for a value that is not an array.
    pub fn values(&self) -> Vec<&Json> {
        match self {
            Json::Array(items) => items.iter().map(|(_, value)| value).collect(),
            _ => Vec::new(),
        }
    }
}

/// A JSON string as `json_encode()` writes it: `/` escaped, and every
/// character past ASCII as `\u` escapes.
fn quote(out: &mut String, text: &str) {
    out.push('"');
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '/' => out.push_str("\\/"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            ' '..='\u{7f}' => out.push(c),
            _ => {
                let mut units = [0u16; 2];
                for unit in c.encode_utf16(&mut units) {
                    let _ = write!(out, "\\u{unit:04x}");
                }
            }
        }
    }
    out.push('"');
}

struct Reader<'a> {
    text: &'a str,
    at: usize,
}

impl Reader<'_> {
    fn peek(&self) -> Option<u8> {
        self.text.as_bytes().get(self.at).copied()
    }

    fn space(&mut self) {
        while matches!(self.peek(), Some(b' ' | b'\t' | b'\n' | b'\r')) {
            self.at += 1;
        }
    }

    fn eat(&mut self, word: &str) -> Option<()> {
        let rest = self.text.get(self.at..).unwrap_or_default();
        rest.starts_with(word).then(|| self.at += word.len())
    }

    fn value(&mut self, depth: usize) -> Option<Json> {
        self.space();
        match self.peek()? {
            b'n' => self.eat("null").map(|()| Json::Null),
            b't' => self.eat("true").map(|()| Json::Bool(true)),
            b'f' => self.eat("false").map(|()| Json::Bool(false)),
            b'"' => self.string().map(Json::Str),
            b'[' | b'{' if depth >= DEPTH => None,
            b'[' => self.list(depth),
            b'{' => self.map(depth),
            _ => self.number(),
        }
    }

    fn list(&mut self, depth: usize) -> Option<Json> {
        self.at += 1;
        let mut items = Vec::new();
        self.space();
        if self.peek() == Some(b']') {
            self.at += 1;
            return Some(Json::Array(items));
        }
        loop {
            let value = self.value(depth + 1)?;
            items.push((
                Key::Int(i64::try_from(items.len()).unwrap_or(i64::MAX)),
                value,
            ));
            self.space();
            match self.peek()? {
                b',' => self.at += 1,
                b']' => break,
                _ => return None,
            }
        }
        self.at += 1;
        Some(Json::Array(items))
    }

    fn map(&mut self, depth: usize) -> Option<Json> {
        self.at += 1;
        let mut items: Vec<(Key, Json)> = Vec::new();
        self.space();
        if self.peek() == Some(b'}') {
            self.at += 1;
            return Some(Json::Array(items));
        }
        loop {
            self.space();
            if self.peek()? != b'"' {
                return None;
            }
            let key = Key::of(self.string()?);
            self.space();
            self.eat(":")?;
            let value = self.value(depth + 1)?;
            match items.iter_mut().find(|(held, _)| *held == key) {
                Some((_, held)) => *held = value,
                None => items.push((key, value)),
            }
            self.space();
            match self.peek()? {
                b',' => self.at += 1,
                b'}' => break,
                _ => return None,
            }
        }
        self.at += 1;
        Some(Json::Array(items))
    }

    fn hex(&mut self) -> Option<u32> {
        let digits = self.text.get(self.at..self.at + 4)?;
        self.at += 4;
        if !digits.bytes().all(|b| b.is_ascii_hexdigit()) {
            return None;
        }
        u32::from_str_radix(digits, 16).ok()
    }

    fn string(&mut self) -> Option<String> {
        self.at += 1;
        let mut out = String::new();
        loop {
            let c = self
                .text
                .get(self.at..)
                .unwrap_or_default()
                .chars()
                .next()?;
            self.at += c.len_utf8();
            match c {
                '"' => return Some(out),
                '\0'..='\u{1f}' => return None,
                '\\' => {
                    let escape = self.peek()?;
                    self.at += 1;
                    out.push(match escape {
                        b'"' => '"',
                        b'\\' => '\\',
                        b'/' => '/',
                        b'b' => '\u{8}',
                        b'f' => '\u{c}',
                        b'n' => '\n',
                        b'r' => '\r',
                        b't' => '\t',
                        b'u' => self.unicode()?,
                        _ => return None,
                    });
                }
                c => out.push(c),
            }
        }
    }

    fn unicode(&mut self) -> Option<char> {
        let unit = self.hex()?;
        if !(0xd800..0xe000).contains(&unit) {
            return char::from_u32(unit);
        }
        if unit >= 0xdc00 {
            return None;
        }
        self.eat("\\u")?;
        let low = self.hex()?;
        if !(0xdc00..0xe000).contains(&low) {
            return None;
        }
        char::from_u32(0x10000 + ((unit - 0xd800) << 10) + (low - 0xdc00))
    }

    fn number(&mut self) -> Option<Json> {
        let start = self.at;
        let digits = |reader: &mut Self| {
            let from = reader.at;
            while reader.peek().is_some_and(|b| b.is_ascii_digit()) {
                reader.at += 1;
            }
            reader.at > from
        };
        if self.peek() == Some(b'-') {
            self.at += 1;
        }
        match self.peek()? {
            b'0' => self.at += 1,
            b'1'..=b'9' => {
                digits(self);
            }
            _ => return None,
        }
        if self.peek() == Some(b'.') {
            self.at += 1;
            if !digits(self) {
                return None;
            }
        }
        if matches!(self.peek(), Some(b'e' | b'E')) {
            self.at += 1;
            if matches!(self.peek(), Some(b'+' | b'-')) {
                self.at += 1;
            }
            if !digits(self) {
                return None;
            }
        }
        let number = self.text.get(start..self.at).unwrap_or_default();
        match number.parse() {
            Ok(n) => Some(Json::Int(n)),
            Err(_) => number.parse().ok().map(Json::Float),
        }
    }
}
