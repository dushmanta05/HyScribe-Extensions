// SPDX-License-Identifier: AGPL-3.0-or-later

//! Options and meta read as text, several at a time so one `?` covers them.

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::{ObjectKind, SdkError, Value, meta, options};

/// The text of a scalar value; none for anything else.
pub fn scalar(value: &Value) -> Option<String> {
    match value {
        Value::Text(text) => Some(text.clone()),
        Value::Int(n) => Some(n.to_string()),
        Value::Float(n) => Some(n.to_string()),
        _ => None,
    }
}

/// `get_option()` of each name as text, none for an option that is missing or not a scalar.
pub fn texts(names: &[&str]) -> Result<Vec<Option<String>>, SdkError> {
    names
        .iter()
        .map(|name| options::get(name).map(|value| value.as_ref().and_then(scalar)))
        .collect()
}

/// `get_option()` of each name as it is: JSON for an array.
pub fn values(names: &[&str]) -> Result<Vec<Option<Value>>, SdkError> {
    names.iter().map(|name| options::get(name)).collect()
}

/// The first value of each post meta key as text, empty for a key that is missing.
pub fn post_meta(id: u64, keys: &[&str]) -> Result<Vec<String>, SdkError> {
    keys.iter()
        .map(|key| {
            meta::get(ObjectKind::Post, id, key)
                .map(|values| values.first().and_then(scalar).unwrap_or_default())
        })
        .collect()
}
