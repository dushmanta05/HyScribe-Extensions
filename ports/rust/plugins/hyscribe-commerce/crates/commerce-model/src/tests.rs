// SPDX-License-Identifier: AGPL-3.0-or-later
#![allow(
    clippy::unwrap_used,
    clippy::expect_used,
    clippy::panic,
    clippy::indexing_slicing,
    clippy::string_slice
)]
#![allow(
    clippy::unit_arg,
    clippy::collapsible_if,
    clippy::field_reassign_with_default
)]

mod data;
mod dates;
mod more;
mod pages;
mod props;
mod small;

use std::cell::RefCell;
use std::rc::Rc;

use hyscribe_sdk::test::Host;
use hyscribe_sdk::{Plugin, SdkError, Value};

use crate::prop::{Key, Prop};

pub struct Dummy;

impl Plugin for Dummy {
    fn init() -> Result<(), String> {
        Ok(())
    }
    fn activate() -> Result<(), String> {
        Ok(())
    }
    fn deactivate() -> Result<(), String> {
        Ok(())
    }
    fn invoke(_callback: u32, _args: Vec<Value>) -> Result<Value, String> {
        Ok(Value::Null)
    }
}

pub fn hex(text: &str) -> String {
    text.bytes().map(|b| format!("{b:02x}")).collect()
}

pub fn unhex(text: &str) -> String {
    let bytes: Vec<u8> = (0..text.len() / 2)
        .map(|i| u8::from_str_radix(&text[i * 2..i * 2 + 2], 16).unwrap())
        .collect();
    String::from_utf8(bytes).unwrap()
}

/// A dump of the goldens (reference/boot.php), read at `at`.
pub fn undump(text: &str, at: &mut usize) -> Prop {
    let bytes = text.as_bytes();
    if bytes[*at] == b'a' {
        *at += 2;
        let mut items = Vec::new();
        if bytes[*at] == b']' {
            *at += 1;
            return Prop::Array(items);
        }
        loop {
            let eq = text[*at..].find('=').unwrap() + *at;
            let key = &text[*at..eq];
            *at = eq + 1;
            let value = undump(text, at);
            let key = match key.strip_prefix('i') {
                Some(n) => Key::Int(n.parse().unwrap()),
                None => Key::Str(unhex(&key[1..])),
            };
            items.push((key, value));
            *at += 1;
            if bytes[*at - 1] == b']' {
                return Prop::Array(items);
            }
        }
    }
    let end = text[*at..]
        .find([',', ']', '='])
        .map_or(text.len(), |n| n + *at);
    let token = &text[*at..end];
    *at = end;
    match &token[..1] {
        "n" => Prop::Null,
        "b" => Prop::Bool(&token[1..] == "1"),
        "i" => Prop::Int(token[1..].parse().unwrap()),
        "d" => Prop::Float(token[1..].parse().unwrap()),
        "D" => {
            let (ts, offset) = token[1..].split_once('@').unwrap();
            Prop::Date(crate::date::WcDateTime {
                timestamp: ts.parse().unwrap(),
                offset: offset.parse().unwrap(),
                fixed: true,
            })
        }
        _ => Prop::Text(unhex(&token[1..])),
    }
}

pub fn read(text: &str) -> Prop {
    undump(text, &mut 0)
}

pub fn dump(prop: &Prop) -> String {
    match prop {
        Prop::Null => "n".into(),
        Prop::Bool(b) => format!("b{}", u8::from(*b)),
        Prop::Int(n) => format!("i{n}"),
        Prop::Float(f) => format!("d{f:?}"),
        Prop::Text(text) => format!("s{}", hex(text)),
        Prop::Date(date) => format!("D{}@{}", date.timestamp, date.offset),
        Prop::Array(items) => {
            let parts: Vec<String> = items
                .iter()
                .map(|(key, value)| {
                    let key = match key {
                        Key::Int(n) => format!("i{n}"),
                        Key::Str(text) => format!("s{}", hex(text)),
                    };
                    format!("{key}={}", dump(value))
                })
                .collect();
            format!("a[{}]", parts.join(","))
        }
    }
}

pub fn lines(golden: &str) -> impl Iterator<Item = Vec<&str>> {
    golden.lines().map(|line| line.split('\t').collect())
}

/// Runs `attempt`, adding to the test host what a site at `offset` answers
/// each time the host reports a date call it lacks.
pub fn at_site<R>(
    host: &Host<Dummy>,
    offset: i64,
    mut attempt: impl FnMut() -> Result<R, SdkError>,
) -> R {
    for _ in 0..200 {
        match attempt() {
            Ok(done) => return done,
            Err(SdkError::Invalid(message)) => {
                let call = message
                    .strip_prefix("the test host has no ")
                    .unwrap()
                    .to_string();
                let answer = if let Some(rest) = call.strip_prefix("wp_date(\"Z\", Some(") {
                    let _ = rest;
                    offset.to_string()
                } else {
                    let local = call
                        .strip_prefix("get_gmt_from_date(\"")
                        .unwrap()
                        .split('"')
                        .next()
                        .unwrap();
                    let seconds = crate::date::strtotime(local).unwrap();
                    crate::php::gmdate("Y-m-d H:i:s", seconds - offset)
                };
                host.state(|state| state.dates.insert(call, answer));
            }
            Err(other) => panic!("{other:?}"),
        }
    }
    panic!("the host kept asking");
}

pub type Log = Rc<RefCell<Vec<String>>>;
