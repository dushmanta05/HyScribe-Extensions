// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn keys_are_integers_only_when_canonical() {
    assert_eq!(Key::of("0"), Key::Int(0));
    assert_eq!(Key::of("-7"), Key::Int(-7));
    assert_eq!(Key::of("12"), Key::Int(12));
    for text in ["-0", "007", "1.5", "", "-", "x1", "99999999999999999999"] {
        assert_eq!(Key::of(text), Key::Str(text.into()), "{text}");
    }
    assert_eq!(Key::Int(-3).text(), "-3");
}

#[test]
fn values_read_and_write_as_serialize_writes_them() {
    let text = "a:7:{s:1:\"n\";N;s:1:\"b\";b:1;s:1:\"f\";b:0;i:5;i:-3;s:1:\"d\";d:0.5;s:1:\"s\";s:3:\"é!\";s:1:\"a\";a:1:{i:0;s:0:\"\";}}";
    let value = Val::unserialize(text).unwrap();
    assert_eq!(value.serialize(), text);
    assert_eq!(value.get("5"), Some(&Val::Int(-3)));
    assert_eq!(value.get("x"), None);
    assert_eq!(Val::Int(1).get("x"), None);
}

#[test]
fn a_repeated_key_keeps_its_place_and_the_last_value() {
    let value = Val::unserialize("a:3:{i:1;s:1:\"a\";i:2;s:1:\"b\";i:1;s:1:\"c\";}").unwrap();
    assert_eq!(value.json(), "{\"1\":\"c\",\"2\":\"b\"}");
}

#[test]
fn anything_else_does_not_unserialize() {
    let bad = [
        "",
        "x",
        "b:2;",
        "b:1",
        "i:;",
        "i:x;",
        "i:+;",
        "i:99999999999999999999;",
        "d:x;",
        "s:-1:\"\";",
        "s:5:\"a\";",
        "s:1:\"a\"",
        "a:1:{i:0;N;",
        "a:1:{N;N;}",
        "a:1:{i:0;}",
        "a:-1:{}",
        "a:1:[",
        "O:8:\"stdClass\":0:{}",
        "a:1:{i:0;s:1:\"a\";",
        "s:1:\"a';",
    ];
    let more = [
        "i:5",
        "s:x:\"\";",
        "s:1:x\";",
        "s:9223372036854775807:\"\";",
        "d:1",
        "a:x:{}",
        "a:1:{",
    ];
    for text in bad.into_iter().chain(more) {
        assert_eq!(Val::unserialize(text), None, "{text}");
    }
    assert_eq!(Val::unserialize("d:INF;"), Some(Val::Float("INF".into())));
    assert_eq!(Val::unserialize("i:+5;"), Some(Val::Int(5)));
    let deep = format!("{}N;{}", "a:1:{i:0;".repeat(65), "}".repeat(65));
    assert_eq!(Val::unserialize(&deep), None);
    let shallow = format!("{}N;{}", "a:1:{i:0;".repeat(64), "}".repeat(64));
    assert!(Val::unserialize(&shallow).is_some());
}

#[test]
fn json_reads_as_json_decode_reads_it() {
    let value =
        Val::parse_json(r#"{"a":[1,2.5,true,null,"x"],"7":{"b":18446744073709551615}}"#).unwrap();
    assert_eq!(
        value.get("7").unwrap().get("b"),
        Some(&Val::Float("18446744073709551615".into()))
    );
    assert_eq!(
        value.json(),
        r#"{"a":[1,2.5,true,null,"x"],"7":{"b":18446744073709551615}}"#
    );
    assert_eq!(Val::parse_json("{"), None);
    assert_eq!(Val::parse_json("[]"), Some(Val::Arr(Vec::new())));
    assert_eq!(Val::parse_json("-1"), Some(Val::Int(-1)));
    assert_eq!(Val::parse_json("[1,"), None);
    let bytes = serde::de::value::BytesDeserializer::<serde::de::value::Error>::new(b"x");
    let refused = Val::deserialize(bytes).unwrap_err().to_string();
    assert!(refused.ends_with("expected JSON"), "{refused}");
}

#[test]
fn json_writes_as_wp_json_encode_writes_it() {
    let value = Val::Arr(vec![
        (Key::Int(0), Val::str("q\"\\/\n\u{1}é")),
        (Key::Int(1), Val::Float("NAN".into())),
        (Key::Int(2), Val::Bool(false)),
    ]);
    assert_eq!(value.json(), r#"["q\"\\/\u000a\u0001é",0,false]"#);
}

#[test]
fn values_cast_as_php_casts_them() {
    let texts = [
        (Val::Null, ""),
        (Val::Bool(false), ""),
        (Val::Bool(true), "1"),
        (Val::Int(-2), "-2"),
        (Val::Float("1.5".into()), "1.5"),
        (Val::Arr(Vec::new()), "Array"),
    ];
    for (value, text) in texts {
        assert_eq!(value.text(), text);
    }
    let truthy = [
        (Val::Null, false),
        (Val::Bool(true), true),
        (Val::Int(0), false),
        (Val::Int(3), true),
        (Val::Float("0.0".into()), false),
        (Val::Float("NAN".into()), true),
        (Val::Float("x".into()), true),
        (Val::str("0"), false),
        (Val::str(""), false),
        (Val::str("a"), true),
        (Val::Arr(Vec::new()), false),
        (Val::Arr(list(vec![Val::Null])), true),
    ];
    for (value, truthy) in truthy {
        assert_eq!(value.truthy(), truthy, "{value:?}");
    }
    let array = Val::Arr(list(vec![Val::Null, Val::str("a")]));
    assert!(!array.isset("0") && array.isset("1") && !array.isset("2"));
    assert_eq!(array.implode(), ", a");
}

#[test]
fn set_replaces_in_place_or_adds_at_the_end() {
    let mut array = Val::Arr(list(vec![Val::str("a"), Val::str("b")]));
    array.set("0", Val::str("c"));
    array.set("x", Val::str("d"));
    assert_eq!(array.json(), r#"{"0":"c","1":"b","x":"d"}"#);
    let mut scalar = Val::Int(1);
    scalar.set("x", Val::Null);
    assert_eq!(scalar, Val::Int(1));
}

#[test]
fn strings_change_as_php_changes_them() {
    assert_eq!(str_replace(&[("a", "b"), ("b", "c")], "ab"), "cc");
    let nested = Val::Arr(list(vec![
        Val::str("a"),
        Val::Arr(list(vec![Val::str("a")])),
        Val::Int(1),
    ]));
    assert_eq!(
        str_replace_val(&[("a", "z")], &nested).json(),
        r#"["z",["a"],"1"]"#
    );
    assert_eq!(str_replace_val(&[("1", "2")], &Val::Int(1)), Val::str("2"));
    assert_eq!(ucwords("ab cd\te-f"), "Ab Cd\tE-f");
    assert_eq!(
        nl2br("a\r\nb\n\rc\nd\re\n\nf"),
        "a<br />\r\nb<br />\n\rc<br />\nd<br />\re<br />\n<br />\nf"
    );
}

#[test]
fn integers_read_as_php_reads_them() {
    let cases = [
        ("12x", 12),
        (" \t-7", -7),
        ("+3", 3),
        ("x", 0),
        ("", 0),
        ("-", 0),
        ("99999999999999999999", i64::MAX),
        ("-99999999999999999999", i64::MIN),
    ];
    for (text, n) in cases {
        assert_eq!(intval(text), n, "{text}");
    }
    assert!(empty(None) && empty(Some("")) && empty(Some("0")) && !empty(Some("00")));
}

#[test]
fn a_cut_never_splits_a_character() {
    assert_eq!(cut("aé", 2), "a");
    assert_eq!(cut("aé", 3), "aé");
    assert_eq!(cut("ab", 9), "ab");
}
