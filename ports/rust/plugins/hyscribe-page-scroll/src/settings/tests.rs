// SPDX-License-Identifier: AGPL-3.0-or-later

use std::collections::BTreeMap;

use super::*;
use crate::golden::{json, rows};

#[test]
fn the_defaults_are_php_s() {
    let row = &rows("defaults")[0];
    assert_eq!(defaults(0), json(row[0]));
    assert_eq!(
        default_instances().get("mPS2id_instance_0"),
        Some(&json(row[0]))
    );
    let row = &rows("defaults1")[0];
    assert_eq!(defaults(1), json(row[0]));
}

/// An option as the database hands it back: a scalar as a string.
fn as_stored(value: &Val) -> Val {
    match value {
        Val::Arr(_) | Val::Null => value.clone(),
        scalar => Val::Str(scalar.text()),
    }
}

/// The options after the upgrade's writes: each one's autoload and value.
fn upgraded(stored: &Val) -> (BTreeMap<String, (String, Val)>, Upgrade) {
    let mut options: BTreeMap<String, (String, Val)> = stored
        .entries()
        .iter()
        .map(|(name, value)| (name.text(), ("auto".to_string(), as_stored(value))))
        .collect();
    let held = |name: &str| options.get(name).map(|(_, value)| value.clone());
    let made = Stored {
        version: held(VERSION_OPTION),
        instances: held(OPTION),
        old: OLD.iter().map(|(name, _)| held(name)).collect(),
    };
    let done = upgrade(&made);
    let version = (String::from("off"), Val::str(VERSION));
    if done.add_version {
        options
            .entry(VERSION_OPTION.into())
            .or_insert(version.clone());
    }
    if done.delete_old {
        for (name, _) in OLD {
            options.remove(name);
        }
    }
    if let Some(instances) = &done.instances {
        let autoload = options
            .get(OPTION)
            .map_or("auto".into(), |(autoload, _)| autoload.clone());
        options.insert(OPTION.into(), (autoload, instances.clone()));
    }
    if done.update_version {
        options.insert(VERSION_OPTION.into(), version);
    }
    (options, done)
}

#[test]
fn the_upgrade_writes_what_php_writes() {
    let cases = rows("upgrade");
    assert_eq!(cases.len(), 12);
    for case in cases {
        let (options, _) = upgraded(&json(case[1]));
        let expected = json(case[3]);
        let made: Vec<Val> = options
            .into_iter()
            .map(|(name, (autoload, value))| {
                let mut row = Val::Arr(Vec::new());
                row.push(Val::Str(name));
                row.push(Val::Str(autoload));
                row.push(value);
                row
            })
            .collect();
        let expected: Vec<Val> = expected
            .entries()
            .iter()
            .map(|(_, row)| {
                let mut kept = Val::Arr(Vec::new());
                for at in ["0", "1", "3"] {
                    kept.push(row.get(at).cloned().unwrap());
                }
                kept
            })
            .collect();
        assert_eq!(made, expected, "{}", case[0]);
    }
}

#[test]
fn a_string_where_php_reads_a_field_stops_the_upgrade() {
    let stored = Stored {
        version: Some(Val::str("1.7.0")),
        instances: Some(json(r#"{"mPS2id_instance_0":{"selector":"text"}}"#)),
        old: Vec::new(),
    };
    let done = upgrade(&stored);
    assert_eq!(done, Upgrade::default());
    // An integer where an instance is read is null to PHP: the defaults.
    let stored = Stored {
        version: Some(Val::str("1.7.0")),
        instances: Some(Val::Int(3)),
        old: Vec::new(),
    };
    let done = upgrade(&stored);
    assert_eq!(
        done.instances,
        Some(Val::Arr(Vec::from([(
            Key::of("mPS2id_instance_0"),
            defaults(0)
        )])))
    );
    // A field that is not an array has no value: null, with PHP's warning.
    let stored = Stored {
        version: Some(Val::str("1.7.0")),
        instances: Some(json(r#"{"mPS2id_instance_0":{"selector":5}}"#)),
        old: Vec::new(),
    };
    let done = upgrade(&stored).instances.unwrap();
    let selector = done
        .get("mPS2id_instance_0")
        .and_then(|i| i.get("selector"));
    assert_eq!(selector.and_then(|s| s.get("value")), Some(&Val::Null));
}

#[test]
fn sanitize_html_class_keeps_what_php_keeps() {
    assert_eq!(sanitize_html_class("%41ok-1_x", "d"), "ok-1_x");
    assert_eq!(sanitize_html_class("a b%zz\u{e9}", "d"), "abzz");
    assert_eq!(sanitize_html_class("%%", "def ault"), "default");
    assert_eq!(sanitize_html_class("", ""), "");
    assert_eq!(sanitize_html_class("%4", "x"), "4");
}

/// `sanitize_text_field()` as PHP answered the forms' text.
fn sanitized(text: &str) -> String {
    let answers = rows("sanitize");
    let answer = answers.iter().find(|row| json(row[0]) == Val::str(text));
    answer
        .map(|row| json(row[1]).text())
        .unwrap_or_else(|| panic!("no answer for {text:?}"))
}

#[test]
fn the_form_is_saved_as_php_saves_it() {
    let cases = rows("validate");
    assert_eq!(cases.len(), 11);
    for case in cases {
        let form = json(case[1]);
        assert_eq!(case[2], "null");
        let made = validate(&form, &mut sanitized);
        let sent = form
            .get("page_scroll_to_id_instances")
            .cloned()
            .unwrap_or(Val::Null);
        assert_eq!(made.unwrap_or(sent), json(case[3]), "{}", case[0]);
    }
}

#[test]
fn odd_forms_are_read_as_php_reads_them() {
    let mut never = |text: &str| -> String { panic!("{text}") };
    let form = json(
        r#"{"page_scroll_to_id_total_instances":["x"],"page_scroll_to_id_0_selector":["a"],"page_scroll_to_id_0_excludeSelector":[],"page_scroll_to_id_0_scrollSpeed":["1"],"page_scroll_to_id_0_scrollToHashDelay":[],"page_scroll_to_id_0_clickedClass":{"k":"a b","n":5}}"#,
    );
    let made = validate(&form, &mut never).unwrap();
    assert_eq!(made.entries().len(), 100);
    let first = made.get("mPS2id_instance_0").unwrap();
    let value = |key: &str| {
        first
            .get(key)
            .and_then(|f| f.get("value"))
            .cloned()
            .unwrap()
    };
    assert_eq!(value("selector"), Val::str(""));
    assert_eq!(
        value("excludeSelector"),
        defaults(0)
            .get("excludeSelector")
            .unwrap()
            .get("value")
            .cloned()
            .unwrap()
    );
    assert_eq!(value("scrollSpeed"), Val::Int(1));
    assert_eq!(value("scrollToHashDelay"), Val::Int(0));
    assert_eq!(value("clickedClass"), json(r#"{"k":"ab","n":"5"}"#));
    // An integer total counts as one.
    let form = json(r#"{"page_scroll_to_id_total_instances":2}"#);
    assert_eq!(validate(&form, &mut never).unwrap().entries().len(), 2);
}
