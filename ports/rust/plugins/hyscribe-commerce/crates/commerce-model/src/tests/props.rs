// SPDX-License-Identifier: AGPL-3.0-or-later
use hyscribe_sdk::Value;

use crate::date::WcDateTime;
use crate::prop::{Key, Prop};

fn text(s: &str) -> Prop {
    Prop::Text(s.into())
}

#[test]
fn keys_are_integers_only_when_canonical() {
    for (given, want) in [
        ("0", Key::Int(0)),
        ("12", Key::Int(12)),
        ("-5", Key::Int(-5)),
        ("-0", Key::Str("-0".into())),
        ("05", Key::Str("05".into())),
        ("-", Key::Str("-".into())),
        ("", Key::Str(String::new())),
        ("a", Key::Str("a".into())),
        ("1a", Key::Str("1a".into())),
        (
            "9223372036854775808",
            Key::Str("9223372036854775808".into()),
        ),
    ] {
        assert_eq!(Key::of(given), want, "{given}");
    }
}

#[test]
fn json_is_read_as_php_reads_it() {
    let read = |json: &str| Prop::from_json(json);
    assert_eq!(read(" null "), Some(Prop::Null));
    assert_eq!(read("true"), Some(Prop::Bool(true)));
    assert_eq!(read("false"), Some(Prop::Bool(false)));
    assert_eq!(read("-12"), Some(Prop::Int(-12)));
    assert_eq!(read("1.5e2"), Some(Prop::Float(150.0)));
    assert_eq!(read("0.5"), Some(Prop::Float(0.5)));
    assert_eq!(
        read("12345678901234567890"),
        Some(Prop::Float(12_345_678_901_234_567_890.0))
    );
    assert_eq!(
        read(r#""a\"\\\/\b\f\n\r\tz\u00e9\ud83d\ude00""#),
        Some(text("a\"\\/\u{8}\u{c}\n\r\tz\u{e9}\u{1f600}"))
    );
    assert_eq!(read("[]"), Some(Prop::Array(vec![])));
    assert_eq!(read("{}"), Some(Prop::Array(vec![])));
    assert_eq!(
        read(r#"{"a":[1,2],"5":true,"05":null,"a":3}"#),
        Some(Prop::Array(vec![
            (Key::Str("a".into()), Prop::Int(3)),
            (Key::Int(5), Prop::Bool(true)),
            (Key::Str("05".into()), Prop::Null),
        ]))
    );
    for bad in [
        "",
        "nul",
        "tru",
        "fals",
        "01",
        "-",
        "1.",
        ".5",
        "+1",
        "1e",
        "[1,]",
        "[1 2]",
        "{\"a\"}",
        "{\"a\":1,}",
        "{1:2}",
        "\"abc",
        "\"a\\x\"",
        "\"\u{1}\"",
        "\"\\ud800\"",
        "\"\\udc00\"",
        "\"\\ud800\\u0041\"",
        "\"\\ud800x\"",
        "\"\\u12\"",
        "\"\\u12g4\"",
        "[1]]",
        "[",
        "{",
        "{\"a\":1",
        "1 2",
        "\"\\u",
        "\"\\",
        "1e999",
        "-e5",
        "\"a\\ud800\\",
    ] {
        assert_eq!(read(bad), None, "{bad:?}");
    }
    assert!(read(&format!("{}{}", "[".repeat(512), "]".repeat(512))).is_some());
    assert_eq!(
        read(&format!("{}{}", "[".repeat(513), "]".repeat(513))),
        None
    );
}

#[test]
fn json_is_written_for_the_host() {
    let array = Prop::Array(vec![
        (Key::Int(0), Prop::Int(1)),
        (Key::Int(1), text("a\"b")),
    ]);
    assert_eq!(array.to_json(), r#"[1,"a\"b"]"#);
    let object = Prop::Array(vec![
        (Key::Int(1), Prop::Float(1.5)),
        (Key::Str("k".into()), Prop::Bool(true)),
    ]);
    assert_eq!(object.to_json(), r#"{"1":1.5,"k":true}"#);
    assert_eq!(Prop::Array(vec![]).to_json(), "[]");
    assert_eq!(Prop::Null.to_json(), "null");
    assert_eq!(Prop::Bool(false).to_json(), "false");
    assert_eq!(Prop::Float(f64::NAN).to_json(), "0");
    let date = WcDateTime {
        timestamp: 0,
        offset: 3600,
        fixed: false,
    };
    assert_eq!(
        Prop::Date(date.clone()).to_json(),
        r#""1970-01-01T01:00:00+01:00""#
    );
    assert_eq!(Prop::from_json(&object.to_json()), Some(object));
}

#[test]
fn values_cross_to_and_from_the_host() {
    let cases = [
        (Value::Null, Prop::Null),
        (Value::Bool(true), Prop::Bool(true)),
        (Value::Int(3), Prop::Int(3)),
        (Value::Float(1.5), Prop::Float(1.5)),
        (Value::Text("t".into()), text("t")),
        (
            Value::Json("[1]".into()),
            Prop::Array(vec![(Key::Int(0), Prop::Int(1))]),
        ),
    ];
    for (value, prop) in cases {
        assert_eq!(Prop::from_value(&value), prop);
        assert_eq!(prop.to_value(), value);
    }
    assert_eq!(Prop::from_value(&Value::Json("nope".into())), Prop::Null);
    let date = Prop::Date(WcDateTime {
        timestamp: 86_400,
        offset: 0,
        fixed: true,
    });
    assert_eq!(
        date.to_value(),
        Value::Text("1970-01-02T00:00:00+00:00".into())
    );
}

#[test]
fn empty_is_php_empty() {
    for empty in [
        Prop::Null,
        Prop::Bool(false),
        Prop::Int(0),
        Prop::Float(0.0),
        text(""),
        text("0"),
        Prop::Array(vec![]),
    ] {
        assert!(empty.is_empty(), "{empty:?}");
    }
    let date = Prop::Date(WcDateTime {
        timestamp: 0,
        offset: 0,
        fixed: true,
    });
    for full in [
        Prop::Bool(true),
        Prop::Int(1),
        Prop::Float(0.5),
        text("a"),
        text("00"),
        Prop::Array(vec![(Key::Int(0), Prop::Null)]),
        date,
    ] {
        assert!(!full.is_empty(), "{full:?}");
    }
}

#[test]
fn identity_is_strict() {
    let list = Prop::Array(vec![(Key::Int(0), Prop::Int(1))]);
    assert!(list.identical(&list.clone()));
    assert!(!list.identical(&Prop::Array(vec![(Key::Int(0), Prop::Float(1.0))])));
    assert!(!list.identical(&Prop::Array(vec![(Key::Int(1), Prop::Int(1))])));
    assert!(!list.identical(&Prop::Array(vec![])));
    assert!(Prop::Int(1).identical(&Prop::Int(1)));
    assert!(!Prop::Int(1).identical(&text("1")));
    let date = Prop::Date(WcDateTime {
        timestamp: 0,
        offset: 0,
        fixed: true,
    });
    assert!(!date.identical(&date.clone()));
    assert!(!Prop::Null.identical(&date));
}

#[test]
fn replace_recursive_merges_arrays_and_replaces_the_rest() {
    let base = Prop::Array(vec![
        (Key::Str("a".into()), Prop::Int(1)),
        (
            Key::Str("b".into()),
            Prop::Array(vec![(Key::Str("c".into()), Prop::Int(2))]),
        ),
    ]);
    let over = Prop::Array(vec![
        (
            Key::Str("b".into()),
            Prop::Array(vec![(Key::Str("d".into()), Prop::Int(3))]),
        ),
        (Key::Str("e".into()), Prop::Null),
    ]);
    let merged = base.replace_recursive(&over);
    assert_eq!(merged.to_json(), r#"{"a":1,"b":{"c":2,"d":3},"e":null}"#);
    assert_eq!(Prop::Int(1).replace_recursive(&text("x")), text("x"));
    assert_eq!(base.replace_recursive(&Prop::Int(5)), Prop::Int(5));
}
