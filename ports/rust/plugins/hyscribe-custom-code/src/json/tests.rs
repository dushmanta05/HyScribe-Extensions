// SPDX-License-Identifier: GPL-3.0-only

//! `json_decode( $text, true )` and PHP's casts.

use alloc::string::ToString;

use super::*;

#[test]
fn objects_keep_their_order_and_the_last_repeat() {
    let json = Json::parse(r#"{"b":1,"a":[true,null,"x"],"b":2.5,"c":{"d":false}}"#).unwrap();
    let keys: Vec<String> = json.entries().into_iter().map(|(key, _)| key).collect();
    assert_eq!(keys, ["b", "a", "b", "c"]);
    assert_eq!(json.get("b"), Some(&Json::Number("2.5".into())));
    assert_eq!(json.get("zz"), None);
    assert_eq!(Json::Null.get("a"), None);
    let list: Vec<String> = json
        .get("a")
        .unwrap()
        .entries()
        .into_iter()
        .map(|e| e.0)
        .collect();
    assert_eq!(list, ["0", "1", "2"]);
    assert!(Json::Bool(true).entries().is_empty());
    assert_eq!(Json::parse("{"), None);
    assert_eq!(Json::parse("[1,}"), None);
    assert_eq!(Json::parse("-3"), Some(Json::Number((-3).to_string())));
}

#[test]
fn casts_are_php_s() {
    let json =
        Json::parse(r#"[true,false,null,7,0,-0.0,0.5,"s","0","",[],{},[1],{"a":1}]"#).unwrap();
    let strings: Vec<String> = json.entries().iter().map(|(_, v)| v.string()).collect();
    assert_eq!(
        strings,
        [
            "1", "", "", "7", "0", "-0", "0.5", "s", "0", "", "", "", "", ""
        ]
    );
    let truthy: Vec<bool> = json.entries().iter().map(|(_, v)| v.truthy()).collect();
    assert_eq!(
        truthy,
        [
            true, false, false, true, false, false, true, true, false, false, false, false, true,
            true
        ]
    );
}

#[test]
fn filter_answers_are_true_as_php_reads_them() {
    let cases = [
        (Value::Null, false),
        (Value::Bool(true), true),
        (Value::Bool(false), false),
        (Value::Int(2), true),
        (Value::Int(0), false),
        (Value::Float(0.5), true),
        (Value::Float(0.0), false),
        (Value::Text("1".into()), true),
        (Value::Text("0".into()), false),
        (Value::Json("[1]".into()), true),
        (Value::Json("[]".into()), false),
        (Value::Json("{".into()), false),
    ];
    for (value, truth) in cases {
        assert_eq!(truthy(&value), truth, "{value:?}");
    }
}

#[test]
fn the_reader_names_what_it_expects() {
    use serde::de::{Error, Unexpected};
    let error = serde_json::Error::invalid_type(Unexpected::Bool(true), &Read);
    assert!(error.to_string().ends_with("expected JSON"), "{error}");
}
