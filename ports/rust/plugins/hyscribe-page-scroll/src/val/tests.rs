// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn keys_are_integers_only_in_their_canonical_form() {
    assert_eq!(Key::of("0"), Key::Int(0));
    assert_eq!(Key::of("12"), Key::Int(12));
    assert_eq!(Key::of("-3"), Key::Int(-3));
    for text in [
        "-0",
        "012",
        "1.5",
        "",
        "-",
        "a1",
        "1a",
        "99999999999999999999",
    ] {
        assert_eq!(Key::of(text), Key::Str(text.into()), "{text}");
    }
    assert_eq!(Key::Int(5).text(), "5");
    assert_eq!(Key::Str("a".into()).text(), "a");
}

#[test]
fn arrays_are_read_and_written_in_order() {
    let mut array = Val::parse_json(r#"{"a":1,"0":null,"b":"x"}"#).unwrap();
    assert_eq!(array.get("a"), Some(&Val::Int(1)));
    assert!(array.isset("a"));
    assert!(!array.isset("0"));
    assert!(!array.isset("missing"));
    array.set("a", Val::str("y"));
    array.set("c", Val::Bool(true));
    array.push(Val::Null);
    assert_eq!(
        array.json(),
        r#"{"a":"y","0":null,"b":"x","c":true,"1":null}"#
    );
    let mut scalar = Val::Int(1);
    scalar.set("a", Val::Null);
    scalar.push(Val::Null);
    assert_eq!(scalar, Val::Int(1));
    assert_eq!(scalar.get("a"), None);
    let mut empty = Val::Arr(Vec::new());
    empty.push(Val::Null);
    let mut negative = Val::parse_json(r#"{"-5":1}"#).unwrap();
    negative.push(Val::Null);
    assert_eq!(empty.json(), r#"{"0":null}"#);
    assert_eq!(negative.json(), r#"{"-5":1,"-4":null}"#);
}

#[test]
fn casts_read_as_php_reads_them() {
    assert_eq!(Val::Null.to_array(), Vec::new());
    assert_eq!(
        Val::Bool(false).to_array(),
        [(Key::Int(0), Val::Bool(false))]
    );
    assert_eq!(Val::Arr(Vec::new()).to_array(), Vec::new());
    let texts = [
        (Val::Null, ""),
        (Val::Bool(false), ""),
        (Val::Bool(true), "1"),
        (Val::Int(-4), "-4"),
        (Val::Float(1.5), "1.5"),
        (Val::str("s"), "s"),
        (Val::Arr(Vec::new()), "Array"),
    ];
    for (value, text) in texts {
        assert_eq!(value.text(), text);
    }
    let truthy = [
        (Val::Null, false),
        (Val::Bool(true), true),
        (Val::Bool(false), false),
        (Val::Int(0), false),
        (Val::Int(2), true),
        (Val::Float(0.0), false),
        (Val::Float(0.5), true),
        (Val::str(""), false),
        (Val::str("0"), false),
        (Val::str("00"), true),
        (Val::Arr(Vec::new()), false),
        (Val::Arr(Vec::from([(Key::Int(0), Val::Null)])), true),
    ];
    for (value, truthy) in truthy {
        assert_eq!(value.truthy(), truthy, "{value:?}");
    }
    assert!(Val::str("true").is_true());
    assert!(Val::Bool(true).is_true());
    assert!(!Val::str("TRUE").is_true());
    assert!(!Val::Int(1).is_true());
}

#[test]
fn json_keeps_every_kind() {
    let parsed = Val::parse_json(r#"[1,-2,1.5,18446744073709551615,"\"\\\u0001é",true,null,[]]"#);
    let parsed = parsed.unwrap();
    assert_eq!(parsed.get("3"), Some(&Val::Float(18446744073709551615.0)));
    assert_eq!(
        parsed.json(),
        r#"{"0":1,"1":-2,"2":1.5,"3":1.8446744073709552e19,"4":"\"\\\u0001é","5":true,"6":null,"7":{}}"#
    );
    assert_eq!(Val::Float(f64::NAN).json(), "0");
    assert_eq!(Val::parse_json("{"), None);
    use serde::de::value::{BytesDeserializer, Error};
    let bytes = Val::deserialize(BytesDeserializer::<Error>::new(b"x")).unwrap_err();
    assert!(bytes.to_string().contains("a JSON value"));
}

#[test]
fn numbers_are_numeric_as_php_finds_them() {
    let numeric_texts = [
        ("12", 12.0),
        (" 12", 12.0),
        ("12 ", 12.0),
        ("\t\n\r\x0b\x0c-1.5", -1.5),
        ("+3", 3.0),
        (".5", 0.5),
        ("5.", 5.0),
        ("1e3", 1000.0),
        ("1E+2", 100.0),
        ("2e-1", 0.2),
    ];
    for (text, number) in numeric_texts {
        assert_eq!(numeric(text), Some(number), "{text:?}");
    }
    for text in [
        "", " ", ".", "-", "1a", "a1", "1e", "1e+", "e3", "1.2.3", "0x1A", "1 2",
    ] {
        assert_eq!(numeric(text), None, "{text:?}");
    }
}

#[test]
fn an_integer_compares_with_a_string_as_php_8_compares_them() {
    assert!(int_less_than(0, "1"));
    assert!(!int_less_than(1, "1"));
    assert!(int_less_than(1, "1.5"));
    assert!(int_less_than(1, "1abc"));
    assert!(!int_less_than(2, "1abc"));
    assert!(!int_less_than(0, ""));
    assert!(int_less_than(9, "a"));
}

#[test]
fn slashes_are_added_and_stripped() {
    assert_eq!(addslashes("a'b\"c\\d\0e"), "a\\'b\\\"c\\\\d\\0e");
    assert_eq!(stripslashes("a\\'b\\\"c\\\\d\\0e"), "a'b\"c\\d\0e");
    assert_eq!(stripslashes("end\\"), "end");
    assert_eq!(stripslashes("\\x"), "x");
}

#[test]
fn false_and_broken_lists_cross_json() {
    assert_eq!(Val::Bool(false).json(), "false");
    assert_eq!(Val::parse_json("[1,x]"), None);
}

#[test]
fn only_php_s_numbers_are_numeric() {
    for text in [
        "inf", "-inf", "NaN", "infinity", "1x", "0x1A", "1e", ".", "", "1 2",
    ] {
        assert_eq!(numeric(text), None, "{text:?}");
    }
    for (text, number) in [
        (" 1 ", 1.0),
        ("+.5", 0.5),
        ("1.", 1.0),
        ("-1.5E+2", -150.0),
        ("\t7\n", 7.0),
    ] {
        assert_eq!(numeric(text), Some(number), "{text:?}");
    }
    assert!(!int_less_than(5, "5"));
    assert!(int_less_than(4, "4.5"));
    assert_eq!(Val::str(" \u{1f}").json(), "\" \\u001f\"");
}
