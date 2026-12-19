// SPDX-License-Identifier: AGPL-3.0-or-later

//! The plugin against the SDK's test host.

use hyscribe_sdk::admin::Piece;
use hyscribe_sdk::test::Host;

use super::*;
use crate::golden::{in_state, json, option, rows, text};

fn host(stored: Option<Val>) -> Host<PageScroll> {
    let host = Host::<PageScroll>::new();
    host.state(|state| {
        if let Some(stored) = stored {
            state.options.insert(OPTION.into(), value(&stored));
        }
    });
    host
}

fn hooks(host: &Host<PageScroll>) -> Vec<(String, i32)> {
    let hooks = host.state(|state| state.hooks());
    hooks
        .into_iter()
        .map(|hook| (hook.hook, hook.priority))
        .collect()
}

fn stored(host: &Host<PageScroll>, name: &str) -> Option<Val> {
    host.state(|state| state.options.get(name).cloned())
        .map(val)
}

/// The answer the host gives `name` called with `args`.
fn answer(host: &Host<PageScroll>, name: &str, args: &[Value], given: &str) {
    let key = format!("{name}{args:?}");
    host.state(|state| state.values.insert(key, Value::Text(given.into())));
}

#[test]
fn init_adds_what_the_plugin_adds_without_its_option() {
    let host = host(None);
    host.init().unwrap();
    let links = format!("plugin_action_links_{FILE}");
    let expected = [
        ("admin_init", 10),
        ("admin_enqueue_scripts", 10),
        ("wp_enqueue_scripts", 10),
        (links.as_str(), 10),
        ("nav_menu_link_attributes", 10),
    ];
    let expected: Vec<(String, i32)> = expected.iter().map(|(h, p)| (h.to_string(), *p)).collect();
    assert_eq!(hooks(&host), expected);
    host.state(|state| {
        let tags: Vec<&str> = state
            .shortcodes
            .iter()
            .map(|(tag, _)| tag.as_str())
            .collect();
        assert_eq!(tags, ["ps2id", "ps2id_wrap"]);
        assert_eq!(state.pages.len(), 1);
        assert_eq!(state.pages[0].slug, SLUG);
        assert_eq!(
            state.pages[0].parent.as_deref(),
            Some("options-general.php")
        );
        assert_eq!(state.settings[0].option, OPTION);
        assert_eq!(state.settings[0].sanitize, Some(Cb::Sanitize as u32));
        assert_eq!(state.sections.len(), 1);
        let golden = in_state("field", "db");
        assert_eq!(state.fields.len(), golden.len());
        for (field, row) in state.fields.iter().zip(golden) {
            assert_eq!(field.section, row[0]);
            assert_eq!(field.id, row[1]);
            assert_eq!(field.title, text(row[2]));
            assert_eq!(json(&field.args), json(row[3]));
            assert_eq!(field.callback, Cb::Field as u32);
        }
    });
}

#[test]
fn init_follows_the_first_instance() {
    let host = host(option("custom"));
    host.init().unwrap();
    let added = hooks(&host);
    assert!(
        !added
            .iter()
            .any(|(hook, _)| hook == "nav_menu_link_attributes")
    );
    assert!(added.contains(&("wp_footer".into(), 99)));
    assert!(added.contains(&("wp_enqueue_scripts".into(), 99)));
    let host = self::host(Some(Val::Arr(Vec::new())));
    host.init().unwrap();
    host.state(|state| {
        assert!(state.shortcodes.is_empty());
        assert!(state.sections.is_empty());
    });
}

#[test]
fn init_reports_what_the_host_refuses() {
    for call in [
        "options.get",
        "hooks.add",
        "admin.register-setting",
        "admin.add-section",
        "admin.add-field",
    ] {
        let host = host(None);
        host.state(|state| state.fails.insert(call));
        assert!(host.init().is_err(), "{call}");
    }
}

#[test]
fn admin_init_upgrades_the_option_as_php_does() {
    let host = host(None);
    host.init().unwrap();
    host.state(|state| {
        state
            .options
            .insert(OLD[0].0.into(), Value::Text(".nav a".into()));
    });
    host.action("admin_init", &[]);
    assert_eq!(stored(&host, VERSION_OPTION), Some(Val::str(VERSION)));
    assert_eq!(stored(&host, OLD[0].0), None);
    let instances = stored(&host, OPTION).unwrap();
    let selector = instances
        .get("mPS2id_instance_0")
        .and_then(|i| i.get("selector"));
    assert_eq!(
        selector.and_then(|s| s.get("value")),
        Some(&Val::str(".nav a"))
    );
    // Upgraded, it writes nothing more.
    host.state(|state| {
        state
            .options
            .insert(OPTION.into(), Value::Text("kept".into()))
    });
    host.action("admin_init", &[]);
    assert_eq!(stored(&host, OPTION), Some(Val::str("kept")));
    // A string where an instance is read stops PHP before the version.
    let host = self::host(Some(Val::str("broken")));
    host.init().unwrap();
    host.state(|state| {
        state
            .options
            .insert(VERSION_OPTION.into(), Value::Text("1.7.0".into()))
    });
    host.action("admin_init", &[]);
    assert_eq!(stored(&host, VERSION_OPTION), Some(Val::str("1.7.0")));
    assert_eq!(stored(&host, OPTION), Some(Val::str("broken")));
}

#[test]
fn admin_init_reports_what_the_host_refuses() {
    for call in [
        "options.get",
        "options.add",
        "options.delete",
        "options.update",
    ] {
        let host = host(None);
        host.state(|state| state.fails.insert(call));
        assert!(
            PageScroll::invoke(Cb::Upgrade as u32, Vec::new()).is_err(),
            "{call}"
        );
    }
    let host = host(None);
    host.state(|state| {
        state
            .options
            .insert(VERSION_OPTION.into(), Value::Text("1.7.0".into()));
        state
            .options
            .insert(OPTION.into(), Value::Text("broken".into()));
    });
    host.state(|state| state.fails.insert("options.update"));
    assert!(PageScroll::invoke(Cb::Upgrade as u32, Vec::new()).is_ok());
}

#[test]
fn the_front_end_gets_the_script_and_its_settings() {
    let host = host(option("custom"));
    host.init().unwrap();
    host.action("wp_enqueue_scripts", &[]);
    host.state(|state| {
        let handles: Vec<&str> = state
            .enqueued
            .iter()
            .map(|(_, handle)| handle.as_str())
            .collect();
        assert_eq!(handles, ["jquery", front::SCRIPT, front::UNBIND]);
        let srcs: Vec<(&str, &[String], Option<&str>, &str)> = state
            .assets
            .iter()
            .map(|a| {
                (
                    a.src.as_str(),
                    a.deps.as_slice(),
                    a.version.as_deref(),
                    a.placement.as_str(),
                )
            })
            .collect();
        for (asset, row) in srcs.iter().zip(in_state("script", "custom")) {
            assert_eq!(asset.0, text(row[1]));
            let deps: Vec<String> = json(row[2])
                .entries()
                .iter()
                .map(|(_, dep)| dep.text())
                .collect();
            assert_eq!(asset.1, deps.as_slice());
            assert_eq!(asset.2, Some(text(row[3]).as_str()));
            assert_eq!(asset.3 == "true", row[6] == "true");
        }
        let names: Vec<&str> = state
            .localized
            .iter()
            .map(|(_, name, _)| name.as_str())
            .collect();
        assert_eq!(names, ["mPS2id_params", "mPS2id_unbindScriptParams"]);
        let params = json(&state.localized[0].2);
        assert_eq!(params.get("total_instances"), Some(&Val::Int(1)));
        let unbind = json(&state.localized[1].2);
        assert_eq!(
            unbind.get("unbindSelector"),
            Some(&Val::str("a.anchor, .menu a[href=\"#x\"]"))
        );
    });
    for (call, callback) in [
        ("assets.enqueue", Cb::Enqueue),
        ("assets.register", Cb::Unbind),
        ("options.get", Cb::Enqueue),
        ("options.get", Cb::Unbind),
    ] {
        host.state(|state| state.fails = [call].into());
        assert!(
            PageScroll::invoke(callback as u32, Vec::new()).is_err(),
            "{call}"
        );
    }
    host.state(|state| state.fails.clear());
    host.state(|state| state.options.clear());
    assert!(PageScroll::invoke(Cb::Unbind as u32, Vec::new()).is_ok());
}

#[test]
fn the_dummy_offset_is_printed_through_kses() {
    let host = host(option("custom"));
    host.init().unwrap();
    for bar in [false, true] {
        let markup = front::dummy_offset(bar);
        let args = [
            Value::from(markup.as_str()),
            Value::from(front::DUMMY_ALLOWED),
        ];
        let golden = &in_state("dummy", "custom")[usize::from(bar)];
        answer(&host, "wp_kses", &args, &text(golden[1]));
    }
    assert_eq!(
        host.action("wp_footer", &[]),
        text(in_state("dummy", "custom")[0][1])
    );
    host.state(|state| state.conditionals.insert("is_admin_bar_showing".into()));
    assert_eq!(
        host.action("wp_footer", &[]),
        text(in_state("dummy", "custom")[1][1])
    );
    host.state(|state| state.values.clear());
    assert!(PageScroll::invoke(Cb::Footer as u32, Vec::new()).is_err());
}

#[test]
fn menu_links_get_their_attributes() {
    let host = host(None);
    host.init().unwrap();
    let case = rows("menu")
        .into_iter()
        .find(|row| row[2].contains("offset-"))
        .unwrap();
    let item = Value::Json(format!("{{\"classes\":{}}}", case[2]));
    let made = host.filter(
        "nav_menu_link_attributes",
        value(&json(case[1])),
        &[item, Value::Null],
    );
    assert_eq!(val(made), json(case[3]));
    let made = PageScroll::invoke(Cb::Menu as u32, Vec::new()).unwrap();
    assert_eq!(made, Value::Null);
}

#[test]
fn the_action_links_lead_to_the_settings() {
    let host = host(None);
    host.init().unwrap();
    let path = format!("options-general.php?page={SLUG}");
    let url = "http://127.0.0.1:18077/wp-admin/options-general.php?page=page-scroll-to-id";
    answer(
        &host,
        "admin_url",
        &[Value::from(path.as_str()), Value::Null],
        url,
    );
    answer(&host, "esc_url", &[Value::from(url)], url);
    let case = &rows("links")[0];
    let made = host.filter(
        &format!("plugin_action_links_{FILE}"),
        value(&json(case[0])),
        &[],
    );
    assert_eq!(val(made), json(case[1]));
    host.state(|state| state.values.clear());
    assert!(PageScroll::invoke(Cb::Links as u32, Vec::new()).is_err());
    answer(
        &host,
        "admin_url",
        &[Value::from(path.as_str()), Value::Null],
        url,
    );
    assert!(PageScroll::invoke(Cb::Links as u32, Vec::new()).is_err());
}

#[test]
fn the_admin_gets_the_plugin_s_styles_and_its_page_its_script() {
    let host = host(None);
    host.init().unwrap();
    for screen in ["dashboard", SCREEN] {
        host.state(|state| {
            state.assets.clear();
            state.enqueued.clear();
            state.localized.clear();
        });
        host.action("admin_enqueue_scripts", &[Value::from(screen)]);
        let label = format!("db:{screen}");
        let golden = json(
            rows("admin_queue")
                .iter()
                .find(|row| row[0] == label)
                .unwrap()[2],
        );
        let styles: Vec<String> = golden
            .entries()
            .iter()
            .map(|(_, h)| h.text())
            .filter(|h| h.starts_with("page"))
            .collect();
        let golden = json(
            rows("admin_queue")
                .iter()
                .find(|row| row[0] == label)
                .unwrap()[1],
        );
        let scripts: Vec<String> = golden
            .entries()
            .iter()
            .map(|(_, h)| h.text())
            .filter(|h| !h.starts_with("wp-"))
            .collect();
        host.state(|state| {
            let enqueued = |kind: AssetKind| -> Vec<String> {
                let of_kind = state.enqueued.iter().filter(|(k, _)| *k == kind);
                of_kind.map(|(_, handle)| handle.clone()).collect()
            };
            assert_eq!(enqueued(AssetKind::Style), styles);
            assert_eq!(enqueued(AssetKind::Script), scripts);
            for asset in &state.assets {
                let golden = rows(if asset.kind == AssetKind::Style {
                    "admin_style"
                } else {
                    "admin_script"
                });
                let row = golden
                    .iter()
                    .find(|row| row[0] == label && row[1] == asset.handle)
                    .unwrap();
                assert_eq!(asset.src, text(row[2]));
                assert_eq!(
                    asset.version.as_ref().map(|v| Val::Str(v.clone())),
                    Some(json(row[4])).filter(|v| *v != Val::Bool(false))
                );
            }
            if screen == SCREEN {
                let golden = json(
                    rows("admin_script")
                        .iter()
                        .find(|row| row[0] == label)
                        .unwrap()[6],
                );
                let data = golden.get("data").unwrap().text();
                assert_eq!(
                    data,
                    format!("var _adminParams = {};", state.localized[0].2)
                );
            }
        });
    }
    for call in ["assets.register", "assets.enqueue"] {
        host.state(|state| state.fails = [call].into());
        assert!(PageScroll::invoke(Cb::AdminAssets as u32, vec![Value::from(SCREEN)]).is_err());
    }
}

#[test]
fn the_settings_page_is_printed_around_the_host_s_parts() {
    let host = host(None);
    host.init().unwrap();
    let field = host.state(|state| state.fields[0].clone());
    let html = admin::field_html(&json(&field.args));
    let args = [
        Value::from(html.as_str()),
        Value::from(admin::FIELD_ALLOWED),
    ];
    answer(&host, "wp_kses", &args, "<kept>");
    answer(&host, "get_bloginfo", &[Value::from("version")], "7.2\"");
    host.state(|state| {
        let fields = text(in_state("settings_fields", "db")[0][0]);
        state
            .printed
            .insert(format!("settings_fields[{SLUG}]"), fields.into_bytes());
        let pieces = vec![
            Piece::Markup(b"<table>".to_vec()),
            Piece::Call((field.callback, field.args.clone())),
            Piece::Markup(b"</table>".to_vec()),
        ];
        state.pieces.insert(SLUG.into(), pieces);
    });
    let page = PageScroll::invoke(Cb::Page as u32, Vec::new()).unwrap();
    let Value::Text(page) = page else {
        panic!("{page:?}")
    };
    assert!(page.contains("<table><kept></table>"));
    assert!(page.contains("name=\"page_scroll_to_id_total_instances\" value=\"1\""));
    assert!(page.contains("var wpVersion=\"7.2&quot;\""));
    assert!(page.contains("<input type='hidden' name='option_page' value='page-scroll-to-id' />"));
    host.state(|state| state.values.clear());
    assert!(PageScroll::invoke(Cb::Page as u32, Vec::new()).is_err());
    assert!(PageScroll::invoke(Cb::Field as u32, vec![Value::Json(field.args)]).is_err());
    for call in ["options.get", "admin.settings-fields"] {
        host.state(|state| state.fails = [call].into());
        assert!(
            PageScroll::invoke(Cb::Page as u32, Vec::new()).is_err(),
            "{call}"
        );
    }
}

#[test]
fn the_form_is_saved_through_the_sanitize_filter() {
    let host = host(None);
    for case in rows("validate")
        .into_iter()
        .filter(|case| ["missing", "none", "zero", "reset_only"].contains(&case[0]))
    {
        host.state(|state| state.post = case[1].into());
        let given = Value::Text("".into());
        let made = PageScroll::invoke(Cb::Sanitize as u32, vec![given.clone()]).unwrap();
        let expected = json(case[3]);
        let expected = if case[0] == "none" {
            Val::str("")
        } else {
            expected
        };
        assert_eq!(val(made), expected, "{}", case[0]);
    }
    let form = r#"{"page_scroll_to_id_total_instances":"1","page_scroll_to_id_0_selector":"a.b"}"#;
    host.state(|state| state.post = form.into());
    answer(&host, "sanitize_text_field", &[Value::from("a.b")], "a.c");
    let made = val(PageScroll::invoke(Cb::Sanitize as u32, vec![Value::Null]).unwrap());
    let selector = made
        .get("mPS2id_instance_0")
        .and_then(|i| i.get("selector"));
    assert_eq!(
        selector.and_then(|s| s.get("value")),
        Some(&Val::str("a.c"))
    );
    host.state(|state| state.values.clear());
    let made = val(PageScroll::invoke(Cb::Sanitize as u32, vec![Value::Null]).unwrap());
    let selector = made
        .get("mPS2id_instance_0")
        .and_then(|i| i.get("selector"));
    assert_eq!(selector.and_then(|s| s.get("value")), Some(&Val::str("")));
    host.state(|state| state.post = "not json".into());
    assert_eq!(
        PageScroll::invoke(Cb::Sanitize as u32, vec![Value::Int(3)]),
        Ok(Value::Int(3))
    );
    host.state(|state| state.fails.insert("superglobals.post"));
    assert!(PageScroll::invoke(Cb::Sanitize as u32, Vec::new()).is_err());
}

#[test]
fn the_shortcodes_answer_their_markup() {
    let _host = host(None);
    let atts = Value::Json(r##"{"url":"#a","class":"x"}"##.into());
    let made = PageScroll::invoke(
        Cb::Ps2id as u32,
        vec![atts, Value::from("Go"), Value::from("ps2id")],
    );
    assert_eq!(
        made,
        Ok(Value::Text(
            "<a href=\"#a\" class=\"_ps2id x\">Go</a>".into()
        ))
    );
    let atts = Value::Json(r#"{"id":"w"}"#.into());
    let made = PageScroll::invoke(Cb::Wrap as u32, vec![atts, Value::from("[ps2id id=i/]")]);
    assert_eq!(
        made,
        Ok(Value::Text("<div id=\"w\"><a id=\"i\"></a></div>".into()))
    );
    let made = PageScroll::invoke(Cb::Ps2id as u32, Vec::new());
    assert_eq!(
        made,
        Ok(Value::Text("<a href=\"\" class=\"_ps2id\"></a>".into()))
    );
}

#[test]
fn uninstall_deletes_the_options_activation_writes_nothing() {
    let host = host(Some(Val::str("x")));
    host.state(|state| {
        state
            .options
            .insert(VERSION_OPTION.into(), Value::Text(VERSION.into()))
    });
    host.activate().unwrap();
    host.deactivate().unwrap();
    assert_eq!(host.state(|state| state.options.len()), 2);
    host.uninstall().unwrap();
    assert!(host.state(|state| state.options.is_empty()));
    host.state(|state| state.fails.insert("options.delete"));
    let failed = host.uninstall().unwrap_err();
    assert!(
        failed.contains("options.delete failed in the test host"),
        "{failed}"
    );
    assert!(PageScroll::invoke(99, Vec::new()).is_err());
}

#[test]
fn values_cross_both_ways() {
    let values = [
        Value::Null,
        Value::Bool(true),
        Value::Int(2),
        Value::Float(1.5),
        Value::Text("t".into()),
    ];
    for given in values {
        assert_eq!(value(&val(given.clone())), given);
    }
    assert_eq!(val(Value::Json("{".into())), Val::Null);
    assert_eq!(value(&json("[1]")), Value::Json("{\"0\":1}".into()));
}
