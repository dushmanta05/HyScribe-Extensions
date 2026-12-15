// SPDX-License-Identifier: AGPL-3.0-or-later

//! `json_decode( $text, true )` and `json_encode()` of PHP 8.4, as the
//! oracle's `php` gave them.

use hyscribe_sdk::Value;

use crate::json::{Json, Key};

#[test]
fn decodes_and_encodes_as_in_php() {
    // What PHP decodes, encoded again, or none for `null`.
    let cases: [(&[u8], Option<&str>); 25] = [
        (
            br#""\u00e9\/\b\f\n\r\t\u0001""#,
            Some(r#""\u00e9\/\b\f\n\r\t\u0001""#),
        ),
        (br#""\ud83d\ude00""#, Some(r#""\ud83d\ude00""#)),
        ("\"\u{1F600}\"".as_bytes(), Some(r#""\ud83d\ude00""#)),
        (br#""\ud83d""#, None),
        (br#""\ude00""#, None),
        (br#""\ud83dx""#, None),
        (br#""\ud83d\u0041""#, None),
        (
            br#"{"5":1,"-3":2,"05":3,"-0":4,"a":5,"5":6}"#,
            Some(r#"{"5":6,"-3":2,"05":3,"-0":4,"a":5}"#),
        ),
        (b"[1,2", None),
        (b"-", None),
        (b"01", None),
        (b"1.", None),
        (b"1e", None),
        (b"1.5e+3", Some("1500")),
        (b"-0", Some("0")),
        (b"9223372036854775808", Some("9.223372036854776e+18")),
        (br#"{"a" 1}"#, None),
        (b"{1:2}", None),
        (b"[1 2]", None),
        (br#""\x""#, None),
        (b"tru", None),
        (b" [ ] ", Some("[]")),
        (b"{}", Some("[]")),
        (b"\"\x01\"", None),
        (br#""\u00G0""#, None),
    ];
    for (text, encoded) in cases {
        let decoded = Json::decode(text).map(|json| json.encode().unwrap());
        assert_eq!(
            decoded.as_deref(),
            encoded,
            "{}",
            String::from_utf8_lossy(text)
        );
    }
    let more: [(&[u8], &str); 4] = [
        (
            br#"[null,true,false,-1.5e-2,{"x":[]}]"#,
            r#"[null,true,false,-0.015,{"x":[]}]"#,
        ),
        (br#"{"1":"a","2":"b"}"#, r#"{"1":"a","2":"b"}"#),
        (
            br#"["\u00e9","\ud83d\ude00","a\"\\\/\b\f\n\r\t\u0001"]"#,
            r#"["\u00e9","\ud83d\ude00","a\"\\\/\b\f\n\r\t\u0001"]"#,
        ),
        (b"\t[\r\n]", "[]"),
    ];
    for (text, encoded) in more {
        assert_eq!(Json::decode(text).unwrap().encode().unwrap(), encoded);
    }
    assert_eq!(Json::decode(b"\xff"), None);
    assert_eq!(Json::decode(b""), None);
    assert_eq!(Json::decode(b"[1] x"), None);
    assert_eq!(Json::decode(br#"{"a":1,}"#), None);
    assert_eq!(Json::decode(br#"{"a":1 "b""#), None);
    assert_eq!(Json::decode(b"[1,]"), None);
    assert_eq!(Json::decode(b"-x"), None);
}

#[test]
fn keeps_to_php_s_depth() {
    let deep = |depth: usize| format!("{}{}", "[".repeat(depth), "]".repeat(depth));
    assert!(Json::decode(deep(512).as_bytes()).is_some());
    assert_eq!(Json::decode(deep(513).as_bytes()), None);
    let mut json = Json::Null;
    for _ in 0..512 {
        json = Json::Array(vec![(Key::Int(0), json)]);
    }
    assert!(json.encode().is_some());
    let deeper = Json::Array(vec![(Key::Int(0), json)]);
    assert_eq!(deeper.encode(), None);
    assert_eq!(Json::Float(f64::NAN).encode(), None);
}

#[test]
fn hands_callbacks_their_values() {
    let list = Json::decode(br#"[null,true,2,2.5,"x",{"a":1}]"#).unwrap();
    let values: Vec<Value> = list.values().into_iter().map(Json::value).collect();
    let expected = [
        Value::Null,
        Value::Bool(true),
        Value::Int(2),
        Value::Float(2.5),
        Value::Text("x".into()),
        Value::Json(r#"{"a":1}"#.into()),
    ];
    assert_eq!(values, expected);
    assert!(Json::Int(1).values().is_empty());
    let nan = Json::Array(vec![(Key::Int(0), Json::Float(f64::NAN))]);
    assert_eq!(nan.value(), Value::Null);
}

#[test]
fn reads_every_cut_of_a_text_as_nothing() {
    let text = r#"{"a":[1,-2.5e3,"\u00e9\n\ud83d\ude00",true,null,{}],"b" : "x"}"#;
    assert!(Json::decode(text.as_bytes()).is_some());
    for end in 0..text.len() {
        let cut = text.get(..end).unwrap_or_default();
        assert_eq!(Json::decode(cut.as_bytes()), None, "{cut}");
    }
    assert_eq!(Json::decode(br#""\ud83d\uzzzz""#), None);
}

#[test]
fn keys_numbers_as_php_does() {
    let decoded = Json::decode(br#"{"5":1,"-3":2,"05":3,"":4,"-":5,"-0":6}"#);
    let keys: Vec<Key> = match decoded {
        Some(Json::Array(items)) => items.into_iter().map(|(key, _)| key).collect(),
        other => panic!("{other:?}"),
    };
    let text = |key: &str| Key::Str(key.into());
    assert_eq!(
        keys,
        vec![
            Key::Int(5),
            Key::Int(-3),
            text("05"),
            text(""),
            text("-"),
            text("-0")
        ]
    );
    let deep = |depth: usize| format!("{}1{}", "{\"a\":".repeat(depth), "}".repeat(depth));
    assert!(Json::decode(deep(512).as_bytes()).is_some());
    assert_eq!(Json::decode(deep(513).as_bytes()), None);
}
