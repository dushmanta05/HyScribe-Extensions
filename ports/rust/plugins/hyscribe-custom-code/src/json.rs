// SPDX-License-Identifier: GPL-3.0-only

//! The options' arrays as the SDK hands them over, JSON read in its order as
//! PHP keeps an array's, with PHP's casts of what they hold.

use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::fmt;

use hyscribe_sdk::Value;
use serde::de::{Deserialize, Deserializer, MapAccess, SeqAccess, Visitor};

/// A JSON value; a number keeps its text.
#[derive(Clone, Debug, PartialEq)]
pub enum Json {
    /// `null`.
    Null,
    /// `true` or `false`.
    Bool(bool),
    /// A number, as written.
    Number(String),
    /// A string.
    Text(String),
    /// A list, PHP's array keyed from 0.
    List(Vec<Json>),
    /// An object, PHP's array with its keys in order.
    Map(Vec<(String, Json)>),
}

impl Json {
    /// `json_decode( $text, true )`, none when it is not JSON.
    pub fn parse(text: &str) -> Option<Json> {
        serde_json::from_str(text).ok()
    }

    /// The value at `key` of an object, the last one when it repeats.
    pub fn get(&self, key: &str) -> Option<&Json> {
        match self {
            Json::Map(entries) => entries.iter().rev().find(|(k, _)| k == key).map(|e| &e.1),
            _ => None,
        }
    }

    /// An array's entries in order, a list's keyed by position; none for a
    /// scalar.
    pub fn entries(&self) -> Vec<(String, &Json)> {
        match self {
            Json::List(items) => items
                .iter()
                .enumerate()
                .map(|(at, item)| (at.to_string(), item))
                .collect(),
            Json::Map(entries) => entries.iter().map(|(k, v)| (k.clone(), v)).collect(),
            _ => Vec::new(),
        }
    }

    /// PHP's `(string)` of a scalar: `1` for true, empty for false, null
    /// and an array.
    pub fn string(&self) -> String {
        match self {
            Json::Bool(true) => "1".into(),
            Json::Number(n) => n.clone(),
            Json::Text(text) => text.clone(),
            _ => String::new(),
        }
    }

    /// PHP's truth of the value.
    pub fn truthy(&self) -> bool {
        match self {
            Json::Null | Json::Bool(false) => false,
            Json::Bool(true) => true,
            Json::Number(n) => n.parse::<f64>().is_ok_and(|n| n != 0.0),
            Json::Text(text) => !text.is_empty() && text != "0",
            Json::List(items) => !items.is_empty(),
            Json::Map(entries) => !entries.is_empty(),
        }
    }
}

/// PHP's truth of a value a filter answered.
pub fn truthy(value: &Value) -> bool {
    match value {
        Value::Null => false,
        Value::Bool(b) => *b,
        Value::Int(n) => *n != 0,
        Value::Float(f) => *f != 0.0,
        Value::Text(text) => Json::Text(text.clone()).truthy(),
        Value::Json(text) => Json::parse(text).is_some_and(|json| json.truthy()),
    }
}

impl<'de> Deserialize<'de> for Json {
    fn deserialize<D: Deserializer<'de>>(deserializer: D) -> Result<Json, D::Error> {
        deserializer.deserialize_any(Read)
    }
}

/// Reads a value as it comes, objects in order.
struct Read;

impl<'de> Visitor<'de> for Read {
    type Value = Json;

    fn expecting(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("JSON")
    }

    fn visit_unit<E>(self) -> Result<Json, E> {
        Ok(Json::Null)
    }

    fn visit_bool<E>(self, b: bool) -> Result<Json, E> {
        Ok(Json::Bool(b))
    }

    fn visit_i64<E>(self, n: i64) -> Result<Json, E> {
        Ok(Json::Number(n.to_string()))
    }

    fn visit_u64<E>(self, n: u64) -> Result<Json, E> {
        Ok(Json::Number(n.to_string()))
    }

    fn visit_f64<E>(self, n: f64) -> Result<Json, E> {
        Ok(Json::Number(n.to_string()))
    }

    fn visit_str<E>(self, text: &str) -> Result<Json, E> {
        Ok(Json::Text(text.into()))
    }

    fn visit_seq<A: SeqAccess<'de>>(self, mut seq: A) -> Result<Json, A::Error> {
        let mut items = Vec::new();
        while let Some(item) = seq.next_element()? {
            items.push(item);
        }
        Ok(Json::List(items))
    }

    fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<Json, A::Error> {
        let mut entries = Vec::new();
        while let Some(entry) = map.next_entry()? {
            entries.push(entry);
        }
        Ok(Json::Map(entries))
    }
}

#[cfg(test)]
mod tests;
