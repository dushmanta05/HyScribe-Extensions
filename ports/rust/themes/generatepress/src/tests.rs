// SPDX-License-Identifier: AGPL-3.0-or-later

//! The port against the SDK's test host: what each callback does and what
//! each template prints in the cases the PHP pages of tests/pages.rs do
//! not reach.

use alloc::format;

use hyscribe_sdk::Value;
use hyscribe_sdk::query::Post;
use hyscribe_sdk::test::{Host, State};

use super::*;

/// The tags the port prints through askama, which must be answered.
const PRINTED: [&str; 4] = ["language_attributes", "bloginfo", "wp_head", "body_class"];

fn fresh() -> Host<GeneratePress> {
    let host = Host::<GeneratePress>::new();
    host.init().unwrap();
    host.state(|state| {
        for name in PRINTED {
            state
                .printed
                .insert(name.into(), format!("[{name}]").into_bytes());
        }
        state
            .values
            .insert("get_bloginfo".into(), Value::Text("[bloginfo]".into()));
        state.posts = alloc::vec![Post::default()];
        for (name, value) in [
            ("esc_url", "[url]"),
            ("home_url", "[home]"),
            ("admin_url", "[admin]"),
        ] {
            state.values.insert(name.into(), Value::Text(value.into()));
        }
        state
            .values
            .insert("get_search_form".into(), Value::Json("{}".into()));
        for format in ["c", ""] {
            let call = format!("get_date_from_gmt(\"\", {format:?})");
            state.dates.insert(call, "[date]".into());
        }
    });
    host
}

fn set(host: &Host<GeneratePress>, change: impl FnOnce(&mut State)) {
    host.state(change);
}

fn page(host: &Host<GeneratePress>, file: &str) -> String {
    host.state(|state| state.looped = 0);
    String::from_utf8(host.render(file).unwrap()).unwrap()
}

#[test]
fn init_registers_its_hooks_and_files() {
    let host = Host::<GeneratePress>::new();
    host.init().unwrap();
    assert_eq!(host.state(|state| state.hooks().len()), 18);
    assert_eq!(host.state(|state| state.templates.len()), FILES.len());
    assert_eq!((host.activate(), host.deactivate()), (Ok(()), Ok(())));
    assert!(GeneratePress::invoke(999, Vec::new()).is_err());
}

#[test]
fn every_template_renders() {
    let host = fresh();
    set(&host, |_| ());
    for file in FILES {
        let printed = page(&host, file);
        assert!(!printed.contains("not served"), "{file}: {printed}");
    }
    assert!(host.render("nothing.php").is_err());
}

mod pages;
