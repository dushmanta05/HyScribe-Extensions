// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against what PHP answered (`tests/golden/filters.tsv`).

use hyscribe_sdk::test::Host;

use super::*;

const FILTERS_GOLDEN: &str = include_str!("../tests/golden/filters.tsv");

fn host() -> Host<WidgetScreen> {
    let host = Host::<WidgetScreen>::new();
    host.init().unwrap();
    host
}

/// A value as the oracle's JSON gives it.
fn value(json: &str) -> Value {
    match json {
        "null" => Value::Null,
        "true" => Value::Bool(true),
        "false" => Value::Bool(false),
        _ => match (
            json.parse(),
            json.strip_prefix('"').and_then(|t| t.strip_suffix('"')),
        ) {
            (Ok(int), _) => Value::Int(int),
            (_, Some(text)) => Value::Text(text.into()),
            _ => Value::Json(json.into()),
        },
    }
}

fn rows(kind: &str) -> Vec<Vec<&'static str>> {
    FILTERS_GOLDEN
        .lines()
        .map(|line| line.split('\t').collect::<Vec<_>>())
        .filter(|row| row.first() == Some(&kind))
        .collect()
}

#[test]
fn both_filters_answer_as_php_does() {
    let host = host();
    let answers = rows("answer");
    for row in &answers {
        let [_, filter, given, php] = row[..] else {
            panic!("{row:?}");
        };
        assert_eq!(
            host.filter(filter, value(given), &[]),
            value(php),
            "{row:?}"
        );
    }
    assert_eq!(answers.len(), FILTERS.len() * 6);
}

#[test]
fn the_filters_run_where_php_adds_them() {
    let added: Vec<(String, i32, u32)> = host()
        .state(|s| s.hooks())
        .into_iter()
        .map(|hook| {
            assert!(!hook.action);
            (hook.hook, hook.priority, hook.accepted_args)
        })
        .collect();
    let php: Vec<(String, i32, u32)> = rows("priority")
        .into_iter()
        .map(|row| match row[..] {
            [_, filter, priority] => (filter.into(), priority.parse().unwrap(), 1),
            _ => panic!("{row:?}"),
        })
        .collect();
    assert_eq!(added, php);
}

#[test]
fn the_classic_screen_is_chosen() {
    let host = host();
    let [row] = &rows("wp_use_widgets_block_editor")[..] else {
        panic!("one row");
    };
    let [_, php] = row[..] else {
        panic!("{row:?}");
    };
    // `wp_use_widgets_block_editor()` with the theme's support as given.
    assert_eq!(
        host.filter("use_widgets_block_editor", Value::Bool(true), &[]),
        value(php)
    );
}

#[test]
fn the_callback_ignores_its_arguments() {
    assert_eq!(
        WidgetScreen::invoke(Callback::ReturnFalse.into(), Vec::new()),
        Ok(Value::Bool(false))
    );
    assert!(WidgetScreen::invoke(99, Vec::new()).is_err());
    let host = host();
    host.activate().unwrap();
    host.deactivate().unwrap();
    host.uninstall().unwrap();
}

#[test]
fn a_failed_registration_is_an_error() {
    let host = Host::<WidgetScreen>::new();
    host.state(|state| state.fails.insert("hooks.add"));
    assert!(host.init().is_err());
}
