// SPDX-License-Identifier: AGPL-3.0-or-later

//! The menu item and pagination filters PHP WordPress 7.2 answered with
//! GeneratePress 3.6.1 for the drawn cases of reference/callbacks.php
//! (tests/golden/callbacks.tsv) against the port's.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::Value;
use hyscribe_sdk::test::Host;

use crate::GeneratePress;
use crate::php::Php;
use crate::site::{to_json, to_value};

/// A host with the case's settings, layout and arrow direction.
fn host(case: &Php) -> Host<GeneratePress> {
    let host = Host::<GeneratePress>::new();
    host.init().unwrap();
    let settings = Value::Json(to_json(&case.key("settings")));
    host.state(|state| state.options.insert("generate_settings".into(), settings));
    let layout = to_value(&case.key("layout"));
    host.add("generate_sidebar_layout", 1000, move |_| layout.clone());
    let arrow = case.key("arrow");
    if arrow != Php::Null {
        let arrow = to_value(&arrow);
        host.add(
            "generate_menu_item_dropdown_arrow_direction",
            1000,
            move |_| arrow.clone(),
        );
    }
    host
}

/// The port's answer to the filter for the case.
fn port(filter: &str, case: &Php) -> String {
    let host = host(case);
    let item = Value::Json(alloc::format!(
        "{{\"classes\":{}}}",
        to_json(&case.key("classes"))
    ));
    let menu = Value::Json(to_json(&case.key("menu")));
    let depth = to_value(&case.key("depth"));
    let answer = match filter {
        "nav_menu_item_title" => host.filter(
            filter,
            to_value(&case.key("title")),
            &[item, menu, depth],
        ),
        "nav_menu_link_attributes" => host.filter(
            filter,
            Value::Json(to_json(&case.key("atts"))),
            &[item, menu, depth],
        ),
        _ => host.filter(
            filter,
            to_value(&case.key("template")),
            &[to_value(&case.key("class"))],
        ),
    };
    match answer {
        Value::Json(json) => json,
        other => crate::php_string(&other),
    }
}

#[test]
fn the_menu_and_pagination_filters_answer_as_php_does() {
    let golden = include_str!("../../tests/golden/callbacks.tsv");
    let mut checked = 0;
    for line in golden.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        let case = Php::from_json(&crate::json::parse(fields[1]).unwrap());
        let php = String::from_utf8(super::pages::unescape(fields[2])).unwrap();
        let port = port(fields[0], &case);
        match fields[0] {
            // As arrays: PHP's JSON escapes slashes.
            "nav_menu_link_attributes" => {
                let read = |json: &str| Php::from_json(&crate::json::parse(json).unwrap());
                assert_eq!(read(&port), read(&php), "{}", fields[1]);
            }
            _ => assert_eq!(port, php, "{} {}", fields[0], fields[1]),
        }
        checked += 1;
    }
    assert!(checked > 1000, "{checked}");
}
