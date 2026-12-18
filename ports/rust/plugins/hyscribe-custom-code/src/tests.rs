// SPDX-License-Identifier: GPL-3.0-only

//! The port against what PHP answered (`tests/golden/oracle.tsv`, recorded
//! by `reference/golden.sh`).

use hyscribe_sdk::ObjectKind;
use hyscribe_sdk::query::{Found, Post};
use hyscribe_sdk::test::Host;

use super::*;
use crate::json::Json;

const GOLDEN: &str = include_str!("../tests/golden/oracle.tsv");

fn rows(kind: &str) -> Vec<Vec<&'static str>> {
    GOLDEN
        .lines()
        .map(|line| line.split('\t').collect::<Vec<_>>())
        .filter(|row| row.first() == Some(&kind))
        .collect()
}

fn one(kind: &str) -> Vec<&'static str> {
    let [row] = &rows(kind)[..] else {
        panic!("one {kind} row");
    };
    row.clone()
}

/// A JSON string of the golden, decoded.
fn text(json: &str) -> String {
    match Json::parse(json) {
        Some(Json::Text(text)) => text,
        other => panic!("{json}: {other:?}"),
    }
}

fn key(name: &str, args: &[Value]) -> String {
    format!("{name}{args:?}")
}

/// The site PHP saved the snippets on, in the state `state` of the print
/// rows (`<html5>,<comments>,<protocol>`).
fn site(state: &str) -> Host<CustomCode> {
    let host = Host::<CustomCode>::new();
    let [html5, comments, protocol] = state.split(',').collect::<Vec<_>>()[..] else {
        panic!("{state}");
    };
    host.state(|s| {
        for row in rows("post") {
            let [_, id, status, _, content, options, active] = row[..] else {
                panic!("{row:?}");
            };
            let id: u64 = id.parse().unwrap();
            s.posts.push(Post {
                id,
                post_type: "custom-css-js".into(),
                status: status.into(),
                content: text(content),
                ..Post::default()
            });
            let options = Value::Json(options.into());
            s.meta
                .insert((ObjectKind::Post, id, "options".into()), vec![options]);
            let active = Json::parse(active).unwrap();
            let active = active
                .entries()
                .iter()
                .map(|(_, v)| Value::Text(v.string()))
                .collect();
            s.meta
                .insert((ObjectKind::Post, id, "_active".into()), active);
        }
        let tree = Value::Json(one("tree")[1].into());
        s.options.insert(tree::OPTION.into(), tree);
        let settings = match comments {
            "kept" => Some(r#"{"remove_comments":false}"#),
            "removed" => Some(r#"{"remove_comments":true}"#),
            _ => None,
        };
        if let Some(settings) = settings {
            s.options
                .insert("ccj_settings".into(), Value::Json(settings.into()));
        }
        let supports = rows("supports")
            .into_iter()
            .find(|row| row[1] == state)
            .unwrap();
        for (feature, held) in [("script", supports[2]), ("style", supports[3])] {
            assert_eq!(held == "true", html5 == "theme");
            if held == "true" {
                let args = [Value::from("html5"), Value::from(feature)];
                s.conditionals.insert(key("current_theme_supports", &args));
            }
        }
        let upload = Value::Json(one("upload_dir")[1].into());
        s.values.insert("wp_upload_dir".into(), upload);
        s.values.insert("get_locale".into(), Value::from("en_US"));
        s.values.insert("wp_rand".into(), Value::Int(77));
        for row in rows("esc_url") {
            let given = [Value::Text(text(row[1]))];
            s.values
                .insert(key("esc_url", &given), Value::Text(text(row[2])));
        }
    });
    host.init().unwrap();
    if protocol == "absolute" {
        host.add("ccj_default_url_protocol", 10, |_| Value::Bool(true));
    }
    host
}

/// The locale a key's snippets were saved under.
fn locale_of(files: &Json) -> String {
    let posts = rows("post");
    let ids: Vec<String> = files
        .entries()
        .iter()
        .map(|(_, f)| code::intval(&f.string()).to_string())
        .collect();
    let saved = posts.iter().filter(|row| ids.iter().any(|id| id == row[1]));
    saved.map(|row| row[3]).max().unwrap_or("en_US").into()
}

/// The tree's keys and files, in its order.
fn golden_tree() -> Vec<(String, Json)> {
    let tree = Json::parse(one("tree")[1]).unwrap();
    tree.entries()
        .into_iter()
        .map(|(k, v)| (k, v.clone()))
        .collect()
}

#[test]
fn every_key_prints_what_php_printed() {
    let prints = rows("print");
    for state in rows("supports").into_iter().map(|row| row[1]) {
        let host = site(state);
        for (name, files) in golden_tree() {
            let locale = locale_of(&files);
            host.state(|s| {
                s.values
                    .insert("get_locale".into(), Value::from(locale.as_str()))
            });
            let php = prints
                .iter()
                .find(|row| row[1] == state && row[2] == name)
                .unwrap();
            assert_eq!(print::key(&name, &files), text(php[3]), "{state} {name}");
        }
    }
    assert_eq!(prints.len(), 12 * golden_tree().len());
}

#[test]
fn each_action_prints_its_keys_in_the_tree_s_order() {
    let prints = rows("print");
    for state in rows("supports").into_iter().map(|row| row[1]) {
        let host = site(state);
        for action in PRINTED {
            // The admin footer's script was saved under fr_FR.
            let locale = if action == "admin_footer" {
                "fr_FR"
            } else {
                "en_US"
            };
            host.state(|s| s.values.insert("get_locale".into(), Value::from(locale)));
            let mut php = String::new();
            for (name, _) in golden_tree() {
                if one_action(&name).split(':').next() == Some(action) {
                    let row = prints
                        .iter()
                        .find(|row| row[1] == state && row[2] == name)
                        .unwrap();
                    php.push_str(&text(row[3]));
                }
            }
            assert_eq!(host.action(action, &[]), php, "{state} {action}");
        }
    }
}

/// Where PHP hooks the key `name`: `<action>:<priority>`, or empty.
fn one_action(name: &str) -> &'static str {
    rows("action")
        .into_iter()
        .find(|row| row[1] == name)
        .map(|row| row[2])
        .unwrap()
}

#[test]
fn keys_hook_where_php_hooks_them() {
    let actions = rows("action");
    assert_eq!(actions.len(), 4 * 3 * 3 * 3 + 1);
    for row in actions {
        let port = tree::action(row[1]).map(|(action, priority)| format!("{action}:{priority}"));
        assert_eq!(port.unwrap_or_default(), row[2], "{row:?}");
    }
    let host = site("theme,unset,relative");
    let mut hooked: Vec<String> = host
        .state(|s| s.hooks())
        .into_iter()
        .filter(|hook| hook.callback == Callback::Print as u32)
        .map(|hook| format!("{}:{}", hook.hook, hook.priority))
        .collect();
    let mut php: Vec<String> = golden_tree()
        .iter()
        .map(|(name, _)| one_action(name).into())
        .collect();
    php.retain(|at| !at.is_empty());
    php.sort();
    php.dedup();
    hooked.sort();
    assert_eq!(hooked, php);
}

#[test]
fn the_tree_is_rebuilt_as_php_builds_it() {
    let host = site("theme,unset,relative");
    host.state(|s| {
        s.options.remove(tree::OPTION);
        let posts = s.posts.clone();
        s.found = Found {
            posts: rows("found")
                .iter()
                .map(|row| {
                    posts
                        .iter()
                        .find(|p| p.id.to_string() == row[1])
                        .unwrap()
                        .clone()
                })
                .collect(),
            total: 0,
            max_pages: 0,
        };
        s.conditionals.insert("is_admin".into());
    });
    host.action("trashed_post", &[Value::Int(5)]);
    let mut php = one("tree")[1].to_string();
    for (name, files) in golden_tree() {
        for (_, file) in files.entries() {
            let file = file.string();
            if let Some((stem, _)) = file.split_once("?v=") {
                php = php.replace(&format!("\"{file}\""), &format!("\"{stem}?v=77\""));
            }
        }
        assert!(name.len() > 1);
    }
    let port = host.state(|s| s.options.get(tree::OPTION).cloned());
    assert_eq!(port, Some(Value::Json(php)));
    let queries = host.state(|s| s.queries.clone());
    assert_eq!(
        queries,
        [r#"{"post_type":"custom-css-js","post_status":"publish","nopaging":true}"#]
    );
    assert_eq!(one("jquery")[1], "true");
}

#[test]
fn the_tree_follows_trash_only_in_the_admin() {
    let host = site("theme,unset,relative");
    host.state(|s| s.options.remove(tree::OPTION));
    host.action("untrashed_post", &[Value::Int(5)]);
    assert_eq!(host.state(|s| s.options.get(tree::OPTION).cloned()), None);
    host.state(|s| s.conditionals.insert("is_admin".into()));
    host.action("untrashed_post", &[Value::Int(5)]);
    let empty = host.state(|s| s.options.get(tree::OPTION).cloned());
    assert_eq!(empty, Some(Value::Json("[]".into())));
}

#[test]
fn the_block_editor_rebuild_runs_once() {
    assert_eq!(one("admin_init")[1], "10");
    assert_eq!(one("block_editor_rebuilt")[1], "true");
    let host = site("theme,unset,relative");
    host.state(|s| s.options.remove(tree::OPTION));
    host.action("admin_init", &[]);
    assert_eq!(
        host.state(|s| s.options.get(REBUILT).cloned()),
        Some(Value::Bool(true))
    );
    assert_eq!(host.state(|s| s.queries.len()), 1);
    host.action("admin_init", &[]);
    assert_eq!(host.state(|s| s.queries.len()), 1);
    host.state(|s| s.options.insert(REBUILT.into(), Value::Text(String::new())));
    host.action("admin_init", &[]);
    assert_eq!(host.state(|s| s.queries.len()), 2);
    let hooks = host.state(|s| s.hooks());
    let once = hooks.iter().find(|hook| hook.hook == "admin_init").unwrap();
    assert_eq!(once.priority, 10);
}

#[test]
fn rebuild_failures_are_errors() {
    let host = site("theme,unset,relative");
    host.state(|s| {
        s.found = Found {
            posts: s.posts.clone(),
            total: 0,
            max_pages: 0,
        };
        s.conditionals.insert("is_admin".into());
    });
    for call in ["query.posts", "context.get", "options.update"] {
        host.state(|s| {
            s.fails.clear();
            s.fails.insert(call);
        });
        assert!(rebuild_once(Vec::new()).is_err(), "{call}");
        assert!(rebuild(Vec::new()).is_err(), "{call}");
    }
}

#[test]
fn snippets_without_readable_options_take_php_s_reading() {
    let host = Host::<CustomCode>::new();
    host.init().unwrap();
    host.state(|s| {
        let post = |id| Post {
            id,
            content: "jQuery.noop();".into(),
            ..Post::default()
        };
        s.found = Found {
            posts: vec![post(1), post(2), post(3)],
            total: 3,
            max_pages: 1,
        };
        s.meta.insert(
            (ObjectKind::Post, 2, "options".into()),
            vec![Value::Text("broken".into())],
        );
        let js =
            r#"{"language":"js","type":"footer","linking":"internal","side":"admin,frontend"}"#;
        s.meta.insert(
            (ObjectKind::Post, 3, "options".into()),
            vec![Value::Json(js.into())],
        );
        s.meta
            .insert((ObjectKind::Post, 3, "_active".into()), vec![Value::Int(1)]);
    });
    tree::rebuild().unwrap();
    let tree = host.state(|s| s.options.get(tree::OPTION).cloned());
    let expected = r#"{"frontend-css-header-internal":["1.css"],"---":["2."],"admin-js-footer-internal":["3.js"],"frontend-js-footer-internal":["3.js"],"jquery":true}"#;
    assert_eq!(tree, Some(Value::Json(expected.into())));
    host.state(|s| s.fails.insert("meta.get"));
    tree::rebuild().unwrap();
    let tree = host.state(|s| s.options.get(tree::OPTION).cloned());
    let defaults = r#"{"frontend-css-header-internal":["1.css","2.css","3.css"]}"#;
    assert_eq!(tree, Some(Value::Json(defaults.into())));
}

#[test]
fn activation_adds_the_role_and_capabilities_once() {
    assert_eq!(rows("activate")[0][2], "true");
    let host = Host::<CustomCode>::new();
    host.state(|s| {
        s.roles.insert(
            "administrator".into(),
            (
                "Administrator".into(),
                vec![("manage_options".into(), true)],
            ),
        );
    });
    let before = host.state(|s| s.roles.clone());
    host.activate().unwrap();
    assert_eq!(host.state(|s| s.roles.clone()), before);
    host.state(|s| s.caps.insert("update_plugins".into()));
    host.activate().unwrap();
    let roles = host.state(|s| s.roles.clone());
    let caps = |role: &str| -> String {
        let listed: Vec<String> = roles[role]
            .1
            .iter()
            .filter(|(cap, _)| cap != "manage_options")
            .map(|(cap, grant)| format!("\"{cap}\":{grant}"))
            .collect();
        format!("{{{}}}", listed.join(","))
    };
    let designer = format!(
        "{{\"name\":\"{}\",\"capabilities\":{}}}",
        roles["css_js_designer"].0,
        caps("css_js_designer")
    );
    let php = rows("role");
    assert_eq!(designer, php[0][2]);
    assert_eq!(caps("administrator"), php[1][2]);
    host.activate().unwrap();
    assert_eq!(host.state(|s| s.roles.clone()), roles);
    let after = rows("activate");
    assert_eq!(
        after.iter().map(|row| row[1]).collect::<Vec<_>>(),
        ["visitor", "again"]
    );
    host.deactivate().unwrap();
}

#[test]
fn activation_failures_are_errors() {
    for call in ["roles.get", "roles.add", "roles.cap"] {
        let host = Host::<CustomCode>::new();
        host.state(|s| {
            s.caps.insert("update_plugins".into());
            s.fails.insert(call);
        });
        assert!(host.activate().is_err(), "{call}");
    }
}

#[test]
fn the_post_type_is_registered_with_php_s_arguments() {
    let host = Host::<CustomCode>::new();
    host.init().unwrap();
    let [(name, args)] = &host.state(|s| s.post_types.clone())[..] else {
        panic!("one post type");
    };
    assert_eq!(name, "custom-css-js");
    let php: serde_json::Value = serde_json::from_str(one("post_type")[1]).unwrap();
    let port: serde_json::Value = serde_json::from_str(args).unwrap();
    assert_eq!(port, php);
}

#[test]
fn the_settings_link_comes_first() {
    let host = Host::<CustomCode>::new();
    host.init().unwrap();
    let hook = "plugin_action_links_custom-css-js/custom-css-js.php";
    let php = rows("links");
    let given = [
        r#"{"deactivate":"<a>Deactivate</a>"}"#,
        r#"{"0":"<a>one</a>","edit":"<a>two</a>","5":"<a>three</a>"}"#,
    ];
    for (row, given) in php.iter().zip(given) {
        assert_eq!(
            host.filter(hook, Value::Json(given.into()), &[]),
            Value::Json(row[1].into())
        );
    }
    let link = r#""<a href=\"edit.php?post_type=custom-css-js\">Settings</a>""#;
    let listed = host.filter(hook, Value::Json(r#"["a",7]"#.into()), &[]);
    assert_eq!(listed, Value::Json(format!("[{link},\"a\",\"7\"]")));
    let keyed = host.filter(
        hook,
        Value::Json(r#"{"-0":"x","+1":"y","01":"z","-3":"w"}"#.into()),
        &[],
    );
    let expected = format!("{{\"0\":{link},\"-0\":\"x\",\"+1\":\"y\",\"01\":\"z\",\"1\":\"w\"}}");
    assert_eq!(keyed, Value::Json(expected));
    assert_eq!(
        host.filter(hook, Value::Null, &[]),
        Value::Json(format!("[{link}]"))
    );
}

#[test]
fn jquery_is_enqueued_when_the_tree_says_so() {
    let host = site("theme,unset,relative");
    host.action("wp_enqueue_scripts", &[]);
    let enqueued = host.state(|s| s.enqueued.clone());
    assert_eq!(enqueued.len(), 1);
    assert!(matches!(&enqueued[0], (assets::AssetKind::Script, handle) if handle == "jquery"));
    host.state(|s| s.fails.insert("assets.enqueue"));
    assert!(enqueue_jquery(Vec::new()).is_err());
    let plain = Host::<CustomCode>::new();
    plain.state(|s| {
        s.options
            .insert(tree::OPTION.into(), Value::Json(r#"{"jquery":"1"}"#.into()))
    });
    plain.init().unwrap();
    let hooks = plain.state(|s| s.hooks());
    assert!(!hooks.iter().any(|hook| hook.hook == "wp_enqueue_scripts"));
    assert!(
        hooks
            .iter()
            .any(|hook| hook.hook == "wp_footer" && hook.priority == 40)
    );
}

#[test]
fn trees_php_would_never_save_print_what_php_would() {
    let host = site("theme,unset,relative");
    let files = |json: &str| Json::parse(json).unwrap();
    // A file the save never names, a post gone, a scalar for the files.
    for (name, given) in [
        (
            "frontend-css-header-internal",
            r#"["x.css","05.css","999.css","13.html","5.jsx","5css",5]"#,
        ),
        ("frontend-css-header-internal", "true"),
        (
            "frontend-html-header-both",
            r#"["0.html","-5.html","999.html"]"#,
        ),
        ("frontend-css-header-external", "[]"),
    ] {
        assert_eq!(print::key(name, &files(given)), "", "{given}");
    }
    // PHP's get_post(0) is the global post; the port prints nothing for it.
    host.state(|s| {
        s.posts.push(Post {
            content: "post 0".into(),
            ..Post::default()
        });
    });
    assert_eq!(
        print::key("frontend-html-header-both", &files(r#"["0.html"]"#)),
        ""
    );
    host.state(|s| {
        s.options
            .insert("ccj_settings".into(), Value::Text("x".into()));
        s.values.insert("wp_upload_dir".into(), Value::Null);
        s.fails.insert("context.conditional");
    });
    let given = files(r#"["5.css"]"#);
    let printed = print::key("frontend-css-header-internal", &given);
    assert!(
        printed.starts_with("<!-- start Simple Custom CSS and JS -->\n<style type=\"text/css\">")
    );
    host.state(|s| s.fails.clear());
    let url = "/custom-css-js/7.css?v=3";
    host.state(|s| {
        s.values
            .insert(key("esc_url", &[Value::from(url)]), Value::from(url))
    });
    let printed = print::key("frontend-css-header-external", &files(r#"["7.css?v=3"]"#));
    assert_eq!(
        printed,
        "<link rel=\"stylesheet\" id=\"7-css\" href=\"/custom-css-js/7.css?v=3\" media=\"all\" />\n"
    );
    host.state(|s| {
        s.values
            .insert("wp_upload_dir".into(), Value::Json("{".into()))
    });
    assert_eq!(
        print::key("frontend-css-header-external", &files(r#"["7.css?v=3"]"#)),
        printed
    );
}

#[test]
fn callbacks_and_registration_fail_as_errors() {
    let unknown = CustomCode::invoke(99, Vec::new()).unwrap_err();
    let host = Host::<CustomCode>::new();
    host.state(|s| s.fails.insert("assets.enqueue"));
    let failed = assets::enqueue(assets::AssetKind::Script, "jquery").unwrap_err();
    assert_eq!(enqueue_jquery(Vec::new()), Err(format!("{failed:?}")));
    assert_ne!(format!("{failed:?}"), unknown);
    drop(host);
    for call in ["content.register-post-type", "hooks.add"] {
        let host = Host::<CustomCode>::new();
        host.state(|s| s.fails.insert(call));
        assert!(host.init().is_err(), "{call}");
    }
    let host = Host::<CustomCode>::new();
    host.state(|s| {
        let tree =
            r#"{"admin-css-body_open-internal":["5.css"],"block-css-header-internal":["5.css"]}"#;
        s.options
            .insert(tree::OPTION.into(), Value::Json(tree.into()));
    });
    host.init().unwrap();
    let hooked: Vec<String> = host
        .state(|s| s.hooks())
        .into_iter()
        .map(|hook| hook.hook)
        .collect();
    assert_eq!(
        hooked,
        [
            "plugin_action_links_custom-css-js/custom-css-js.php",
            "trashed_post",
            "untrashed_post",
            "admin_init"
        ]
    );
}
