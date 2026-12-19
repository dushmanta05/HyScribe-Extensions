// SPDX-License-Identifier: AGPL-3.0-or-later

//! The settings against what Getwid made of each value (settings.tsv).

use hyscribe_sdk::Value;

use super::*;
use crate::tests::golden;

/// `stripcslashes()` of the list's `\t` and `\n`.
fn unescaped(raw: &str) -> String {
    raw.replace("\\t", "\t").replace("\\n", "\n")
}

#[test]
fn every_value_reads_as_getwid_reads_it() {
    let recorded = golden("settings.tsv");
    for line in recorded.lines() {
        let mut fields = line.splitn(3, '\t');
        let (kind, raw, expected) = (
            fields.next().unwrap(),
            fields.next().unwrap(),
            fields.next().unwrap(),
        );
        let value = Value::Text(unescaped(raw));
        let got = match kind {
            "width" => section_css(Some(&value)),
            "smooth" => animation_css(Some(&value)).to_string(),
            _ => if sanitize_boolean(Some(&value)) {
                "yes"
            } else {
                "no"
            }
            .to_string(),
        };
        assert_eq!(got, expected, "{kind} {raw:?}");
    }
    assert!(recorded.lines().count() > 50);
}

#[test]
fn values_that_are_not_text_read_as_php_reads_them() {
    let rule = |width: &str| {
        format!(
            ".wp-block-getwid-section .wp-block-getwid-section__wrapper .wp-block-getwid-section__inner-wrapper{{max-width: {width}px;}}"
        )
    };
    assert_eq!(section_css(Some(&Value::Int(640))), rule("640"));
    assert_eq!(section_css(Some(&Value::Float(640.5))), rule("640.5"));
    for none in [
        None,
        Some(Value::Int(0)),
        Some(Value::Float(0.0)),
        Some(Value::Bool(true)),
        Some(Value::Null),
        Some(Value::Json("[1]".into())),
    ] {
        assert_eq!(section_css(none.as_ref()), "", "{none:?}");
    }
    for (value, set) in [
        (None, false),
        (Some(Value::Null), false),
        (Some(Value::Bool(false)), false),
        (Some(Value::Bool(true)), true),
        (Some(Value::Int(0)), false),
        (Some(Value::Int(-1)), true),
        (Some(Value::Float(0.0)), false),
        (Some(Value::Float(0.1)), true),
        (Some(Value::Json("[]".into())), false),
        (Some(Value::Json("[0]".into())), true),
    ] {
        assert_eq!(truthy(value.as_ref()), set, "{value:?}");
        assert_eq!(sanitize_boolean(value.as_ref()), set, "{value:?}");
        assert_eq!(animation_css(value.as_ref()).is_empty(), !set, "{value:?}");
    }
}
