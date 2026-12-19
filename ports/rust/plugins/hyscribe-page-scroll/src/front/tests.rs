// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{STATES, in_state, json, option, rows};

/// `params` as `wp_localize_script()` prints them: its scalars as strings.
fn localized(params: &Val) -> Val {
    let mut printed = Val::Arr(Vec::new());
    for (key, value) in params.entries() {
        let value = match value {
            Val::Arr(_) => value.clone(),
            scalar => Val::Str(scalar.text()),
        };
        printed.set(&key.text(), value);
    }
    printed
}

/// The script's settings as PHP printed them.
fn printed(state: &str, handle: &str) -> Option<Val> {
    let scripts = in_state("script", state);
    let script = scripts.iter().find(|row| row[0] == handle)?;
    let extra = json(script[5]);
    let data = extra.get("data").map(Val::text).unwrap();
    let start = data.find('{').unwrap();
    Some(json(data.get(start..data.len() - 1).unwrap()))
}

#[test]
fn the_settings_are_php_s_in_every_state() {
    for state in STATES {
        let stored = option(state);
        let made = localized(&params(stored.as_ref()));
        assert_eq!(Some(made), printed(state, SCRIPT), "{state}");
    }
}

#[test]
fn the_unbind_script_loads_where_php_loads_it() {
    for state in STATES {
        let first = First::of(option(state).as_ref());
        let golden = printed(state, UNBIND);
        let made = first.unbind_selector().map(unbind_params);
        assert_eq!(made.as_ref().map(localized), golden, "{state}");
        let footer = in_state("footer", state);
        assert_eq!(first.dummy_offset(), footer[0][0] == "99", "{state}");
        let queue = json(in_state("queue", state)[0][0]);
        assert_eq!(made.is_some(), queue.entries().len() == 3);
    }
    assert_eq!(First::of(None), First::of(Some(&default_instances())));
    let first = First::of(Some(&json(
        r#"{"mPS2id_instance_0":{"unbindUnrelatedClickEvents":{"value":"true"},"unbindUnrelatedClickEventsSelector":{}}}"#,
    )));
    assert_eq!(first.unbind_selector(), Some(Val::Null));
    let first = First::of(Some(&json(
        r#"{"mPS2id_instance_0":{"unbindUnrelatedClickEvents":{"value":"true"},"unbindUnrelatedClickEventsSelector":null}}"#,
    )));
    assert_eq!(first.unbind_selector(), None);
}

#[test]
fn the_menu_links_are_php_s() {
    for state in STATES {
        let first = First::of(option(state).as_ref());
        assert_eq!(first.menu_links(), state != "custom", "{state}");
    }
    let cases = rows("menu");
    assert_eq!(cases.len(), 180);
    for case in cases {
        let on = First::of(option(case[0]).as_ref()).menu_links();
        let made = match on {
            true => menu_attributes(json(case[1]), &json(case[2])),
            false => json(case[1]),
        };
        assert_eq!(made, json(case[3]), "{case:?}");
    }
}

#[test]
fn the_dummy_offset_is_php_s_before_kses() {
    let made = dummy_offset(false);
    assert!(made.contains("z-index:-1;\"><div id=\"ps2id-dummy-offset\" style"));
    assert!(
        dummy_offset(true)
            .contains("<div id=\"ps2id-dummy-offset\" class=\"admin-bar-visible\" style")
    );
    assert_eq!(rows("dummy").len(), 10);
}
