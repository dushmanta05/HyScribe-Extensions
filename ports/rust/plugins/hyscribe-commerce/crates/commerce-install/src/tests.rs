// SPDX-License-Identifier: AGPL-3.0-or-later

use std::collections::BTreeMap;

use hyscribe_sdk::test::{Event, Host};
use hyscribe_sdk::{Plugin, SdkError, Value};

use super::*;
use crate::golden::{Line, lines, serialize, text};

/// PHP's activation over WordPress 7.2, the same on MariaDB and MySQL
/// (`reference/install/golden.sh`).
const ACTIVATE: &str = include_str!("../tests/golden/activate.tsv");
const DEACTIVATE: &str = include_str!("../tests/golden/deactivate.tsv");
const UNINSTALL: &str = include_str!("../tests/golden/uninstall.tsv");
/// Each dbDelta() call's statements during activation.
const SCHEMA_GOLDEN: &str = include_str!("../tests/golden/schema.tsv");

/// The install steps as a plugin's life cycle, for the test host.
struct Commerce;

impl Plugin for Commerce {
    fn init() -> Result<(), String> {
        Ok(())
    }

    fn activate() -> Result<(), String> {
        activate().map_err(|error| format!("{error:?}"))
    }

    fn deactivate() -> Result<(), String> {
        deactivate().map_err(|error| format!("{error:?}"))
    }

    fn uninstall() -> Result<(), String> {
        uninstall().map_err(|error| format!("{error:?}"))
    }

    fn invoke(_callback: u32, _args: Vec<Value>) -> Result<Value, String> {
        Ok(Value::Null)
    }
}

const CHARSET: &str = "DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_520_ci";
const NOW: i64 = 1_797_000_000;
const DATE: &str = "2026-12-12 07:20:00";
const EMAIL: &str = "admin@default-install.test";

/// The options PHP's activation adds that the port leaves out: what the SDK
/// cannot write or draw, and what other crates own.
const LEFT_OUT: [&str; 16] = [
    "action_scheduler_hybrid_store_demarkation",
    "current_theme_supports_woocommerce",
    "woocommerce_queue_flush_rewrite_rules",
    "default_product_cat",
    "product_cat_children",
    "woocommerce_shop_page_id",
    "woocommerce_cart_page_id",
    "woocommerce_checkout_page_id",
    "woocommerce_myaccount_page_id",
    "woocommerce_refund_returns_page_id",
    "woocommerce_placeholder_image",
    "wc_downloads_approved_directories_mode",
    "woocommerce_store_id",
    "woocommerce_inbox_variant_assignment",
    "woocommerce_remote_variant_assignment",
    "_transient_as_is_ensure_recurring_actions_scheduled",
];

/// The rows of other tables PHP's activation writes that the port leaves
/// out: the pages, the placeholder attachment, the default terms, Action
/// Scheduler's first action and the approved download folders.
const LEFT_OUT_TABLES: [&str; 8] = [
    "posts",
    "postmeta",
    "terms",
    "term_taxonomy",
    "actionscheduler_actions",
    "actionscheduler_groups",
    "actionscheduler_logs",
    "wc_product_download_directories",
];

/// A statement's answer: query, columns, rows, rows changed, insert id
/// and error.
type Answer = (
    String,
    Vec<String>,
    Vec<Vec<Option<Vec<u8>>>>,
    u64,
    u64,
    Option<String>,
);

fn rows(rows: &[&[&str]]) -> Result<Answer, SdkError> {
    let rows = rows
        .iter()
        .map(|row| {
            row.iter()
                .map(|cell| Some(cell.as_bytes().to_vec()))
                .collect()
        })
        .collect();
    Ok((
        String::new(),
        vec!["name".into(), "slug".into()],
        rows,
        0,
        0,
        None,
    ))
}

fn written(id: u64) -> Result<Answer, SdkError> {
    Ok(("INSERT".into(), Vec::new(), Vec::new(), 1, id, None))
}

/// A site WooCommerce never ran on.
fn site(host: &Host<Commerce>) {
    host.state(|state| {
        state.prefix = "wp_".into();
        state.charset_collate = CHARSET.into();
        state.now = NOW;
        state.times.insert(("mysql".into(), true), DATE.into());
        state.options.insert("admin_email".into(), EMAIL.into());
        let text = |name: &str| {
            (
                name.into(),
                "varchar(200)".into(),
                Some("utf8mb4_unicode_520_ci".into()),
            )
        };
        state.columns.insert(
            "wp_wc_tax_rate_classes".into(),
            vec![text("name"), text("slug")],
        );
        state.roles.insert(
            "administrator".into(),
            ("Administrator".into(), vec![("read".into(), true)]),
        );
        state.answers.extend([rows(&[]), written(1), written(2)]);
    });
}

/// A value as PHP stores it, with the test's clock masked as the golden's.
fn stored(value: &Value) -> String {
    let php = match value {
        Value::Int(n) => n.to_string(),
        Value::Json(json) => serialize(json),
        other => other.text().unwrap().to_owned(),
    };
    php.replace(&NOW.to_string(), "%now%")
        .replace(DATE, "%now%")
}

fn option_lines(golden: &str) -> Vec<Line> {
    lines(golden)
        .into_iter()
        .filter(|line| line.table == "options")
        .collect()
}

#[test]
fn sends_the_statements_php_sends() {
    let mut calls: BTreeMap<u32, Vec<String>> = BTreeMap::new();
    for line in SCHEMA_GOLDEN.lines() {
        let (call, piece) = line.split_once('\t').unwrap();
        calls
            .entry(call.parse().unwrap())
            .or_default()
            .push(text(piece));
    }
    let ours: Vec<Vec<String>> = scheduler_tables("wp_", CHARSET)
        .into_iter()
        .chain([schema("wp_", CHARSET)])
        .map(|sql| {
            sql.split(';')
                .filter(|piece| !piece.is_empty())
                .map(String::from)
                .collect()
        })
        .collect();
    let php: Vec<Vec<String>> = calls.into_values().collect();
    // PHP's sixth call is verify_base_tables() asking dbDelta() what is missing, which writes nothing.
    assert_eq!(php.len(), 6);
    assert_eq!(php[5], php[4]);
    assert_eq!(ours, php[..5]);
    assert_eq!(body("one line"), "");
}

#[test]
fn creates_the_tables_php_creates() {
    let created: Vec<String> = lines(ACTIVATE)
        .into_iter()
        .filter(|line| line.op == "created")
        .map(|line| line.table)
        .collect();
    let mut ours: Vec<String> = scheduler_tables("", "")
        .into_iter()
        .chain([schema("", "")])
        .flat_map(|sql| {
            sql.split("CREATE TABLE ")
                .skip(1)
                .map(|rest| rest.split(' ').next().unwrap().to_owned())
                .collect::<Vec<_>>()
        })
        .collect();
    ours.sort();
    assert_eq!(ours, created);
}

#[test]
fn activates_as_php() {
    let host = Host::<Commerce>::new();
    site(&host);
    host.activate().unwrap();
    let golden = lines(ACTIVATE);
    host.state(|state| {
        let mut php = BTreeMap::new();
        for line in option_lines(ACTIVATE).iter().filter(|line| line.op == "+") {
            let name = line.get("option_name");
            if !LEFT_OUT.contains(&name) && !name.starts_with("_transient_") {
                php.insert(name.to_owned(), line.get("option_value").to_owned());
            }
        }
        let mut ours: BTreeMap<String, String> = state
            .options
            .iter()
            .map(|(name, value)| (name.clone(), stored(value)))
            .collect();
        ours.remove("admin_email");
        assert_eq!(ours, php);

        let mut transients = BTreeMap::new();
        for line in option_lines(ACTIVATE).iter().filter(|line| line.op == "+") {
            let name = line.get("option_name");
            let Some(name) = name.strip_prefix("_transient_") else {
                continue;
            };
            let base = name.trim_start_matches("timeout_");
            if !LEFT_OUT.contains(&format!("_transient_{base}").as_str()) {
                let entry = transients.entry(base.to_owned());
                let (value, expires) = entry.or_insert((String::new(), false));
                match name.starts_with("timeout_") {
                    true => *expires = true,
                    false => *value = line.get("option_value").to_owned(),
                }
            }
        }
        let ours: BTreeMap<String, (String, bool)> = state
            .transients
            .iter()
            .map(|((_, name), (value, expires))| (name.clone(), (stored(value), *expires > 0)))
            .collect();
        assert_eq!(ours, transients);

        let roles = option_lines(ACTIVATE)
            .into_iter()
            .find(|line| line.get("option_name") == "wp_user_roles")
            .unwrap();
        let roles = roles.get("option_value");
        assert!(roles.contains(r#"s:8:"customer";a:2:{s:4:"name";s:8:"Customer";s:12:"capabilities";a:1:{s:4:"read";b:1;}}"#));
        let admin = roles.split(r#"s:6:"editor""#).next().unwrap();
        let caps: String = core_capabilities()
            .iter()
            .map(|cap| format!("s:{}:\"{cap}\";b:1;", cap.len()))
            .collect();
        assert!(admin.ends_with(&format!("{caps}}}}}")));
        assert_eq!(state.roles["customer"], ("Customer".into(), vec![("read".into(), true)]));
        let added: Vec<String> = state.roles["administrator"].1.iter().skip(1).map(|(cap, _)| cap.clone()).collect();
        assert_eq!(added, core_capabilities());

        let classes: Vec<(String, String)> = golden
            .iter()
            .filter(|line| line.table == "wc_tax_rate_classes" && line.op == "+")
            .map(|line| (line.get("name").to_owned(), line.get("slug").to_owned()))
            .collect();
        let inserts: Vec<String> = state
            .statements
            .iter()
            .filter(|statement| statement[0].0.starts_with("INSERT"))
            .map(|statement| format!("{:?}", statement[0]))
            .collect();
        assert_eq!(inserts.len(), classes.len());
        for (insert, (name, slug)) in inserts.iter().zip(&classes) {
            assert!(insert.contains("INSERT INTO `wp_wc_tax_rate_classes` (`name`, `slug`)"));
            assert!(insert.contains(name.as_str()) && insert.contains(slug.as_str()), "{insert}");
        }
        assert_eq!(state.deltas.len(), 5);
    });
    let left: Vec<String> = golden
        .iter()
        .filter(|line| {
            !["options", "wc_tax_rate_classes"].contains(&line.table.as_str())
                && line.op != "created"
        })
        .map(|line| format!("{} {}", line.table, line.op))
        .collect::<std::collections::BTreeSet<_>>()
        .into_iter()
        .collect();
    let mut expected: Vec<String> = LEFT_OUT_TABLES
        .iter()
        .map(|table| format!("{table} +"))
        .collect();
    expected.push("comments index+".into());
    expected.sort();
    assert_eq!(left, expected);
    let changed: Vec<String> = option_lines(ACTIVATE)
        .iter()
        .filter(|line| line.op != "+")
        .map(|line| format!("{} {}", line.op, line.get("option_name")))
        .collect();
    assert_eq!(
        changed,
        [
            "~ active_plugins",
            "~ cron",
            "~ wp_user_roles",
            "- _site_transient_timeout_wp_theme_files_patterns-%hex%",
            "- _site_transient_wp_theme_files_patterns-%hex%"
        ]
    );
}

/// Activation over a site WooCommerce ran on, with `products` products and
/// the tax classes `classes`, names and slugs.
fn reactivate(products: &str, classes: &[&[&str]]) -> Host<Commerce> {
    let host = Host::<Commerce>::new();
    site(&host);
    host.state(|state| {
        state.answers.clear();
        state
            .answers
            .extend([rows(&[&[products]]), rows(classes), written(1)]);
        for (name, value) in [
            ("woocommerce_version", "11.0.0"),
            ("woocommerce_db_version", "11.0.0"),
            ("woocommerce_currency", "EUR"),
            ("schema-ActionScheduler_StoreSchema", "8.0.1"),
            ("schema-ActionScheduler_LoggerSchema", "2.0.1"),
            ("wc_admin_install_timestamp", "5"),
            ("woocommerce_task_list_complete", "1"),
            ("woocommerce_task_list_hidden", "0"),
            ("woocommerce_extended_task_list_hidden", "1"),
            ("woocommerce_email_improvements_disabled_count", "2"),
        ] {
            state.options.insert(name.into(), value.into());
        }
    });
    host.activate().unwrap();
    host
}

#[test]
fn reactivation_keeps_what_the_site_saved() {
    let host = reactivate("1", &[]);
    host.state(|state| {
        let option = |name: &str| state.options.get(name).cloned();
        assert_eq!(option("woocommerce_currency"), Some("EUR".into()));
        assert_eq!(option("woocommerce_version"), Some(VERSION.into()));
        assert_eq!(option("woocommerce_db_version"), Some("11.0.0".into()));
        assert_eq!(
            option("woocommerce_admin_install_timestamp"),
            Some("5".into())
        );
        assert_eq!(option("wc_admin_install_timestamp"), None);
        assert_eq!(option("woocommerce_task_list_complete"), Some("yes".into()));
        assert_eq!(option("woocommerce_task_list_hidden"), Some("no".into()));
        assert_eq!(
            option("woocommerce_extended_task_list_hidden"),
            Some("yes".into())
        );
        assert_eq!(
            option("woocommerce_email_improvements_disabled_count"),
            Some(Value::Int(3))
        );
        assert_eq!(option(NEWLY_INSTALLED), None);
        assert_eq!(
            option("schema-ActionScheduler_StoreSchema"),
            Some("8.0.1".into())
        );
        assert_eq!(
            option("schema-ActionScheduler_LoggerSchema"),
            Some(format!("3.0.{NOW}").into())
        );
        assert_eq!(state.deltas.len(), 2);
        assert!(
            !state
                .transients
                .contains_key(&(false, "_wc_activation_redirect".into()))
        );
        assert_eq!(state.statements.len(), 1);
    });
    let host = reactivate("0", &[&["Reduced rate"], &["Zero"], &["x"], &["zero-rate"]]);
    host.state(|state| {
        assert_eq!(state.options.get(NEWLY_INSTALLED), Some(&"yes".into()));
        assert!(
            state
                .transients
                .contains_key(&(false, "_wc_activation_redirect".into()))
        );
        assert_eq!(state.statements.len(), 2);
        assert!(
            state
                .statements
                .iter()
                .all(|statement| !statement[0].0.starts_with("INSERT"))
        );
    });
}

#[test]
fn a_tax_class_is_added_unless_its_name_or_slug_is_taken() {
    for (taken, added) in [("Zero rate", "Reduced rate"), ("reduced-rate", "Zero rate")] {
        let host = reactivate("0", &[&[taken]]);
        host.state(|state| {
            let inserts: Vec<String> = state
                .statements
                .iter()
                .filter(|statement| statement[0].0.starts_with("INSERT"))
                .map(|statement| format!("{:?}", statement[0]))
                .collect();
            assert_eq!(inserts.len(), 1, "{taken}");
            assert!(inserts[0].contains(added), "{taken}");
        });
    }
}

#[test]
fn a_new_install_is_one_without_version_or_shop() {
    let new = |options: &[(&str, Value)], answers: Vec<Result<Answer, SdkError>>| {
        let host = Host::<Commerce>::new();
        site(&host);
        host.state(|state| {
            state.answers.clear();
            state.answers.extend(answers);
            state
                .options
                .insert("woocommerce_version".into(), "11.0.0".into());
            for (name, value) in options {
                state.options.insert((*name).into(), value.clone());
            }
        });
        let mut calls = Calls::default();
        let new = is_new_install(&mut calls, &mut Db::default());
        calls.failed.map_or(Ok(new), Err)
    };
    assert_eq!(new(&[], vec![rows(&[&["0"]])]), Ok(true));
    assert_eq!(new(&[], vec![rows(&[&["3"]])]), Ok(false));
    assert_eq!(
        new(&[("woocommerce_coming_soon", "no".into())], vec![]),
        Ok(false)
    );
    assert_eq!(
        new(
            &[
                ("woocommerce_coming_soon", "yes".into()),
                (
                    "woocommerce_task_list_completed_lists",
                    Value::Json(r#"["setup"]"#.into())
                )
            ],
            vec![]
        ),
        Ok(false)
    );
    assert_eq!(
        new(&[("woocommerce_shop_page_id", "6".into())], vec![]),
        Ok(false)
    );
    let error = Ok((
        String::new(),
        Vec::new(),
        Vec::new(),
        0,
        0,
        Some("gone".into()),
    ));
    assert_eq!(new(&[], vec![error]), Err(SdkError::Failed("gone".into())));
}

#[test]
fn reads_option_values_as_php() {
    let json = |text: &str| Some(Value::Json(text.into()));
    assert!(has_setup(Some(&"setup".into())));
    assert!(!has_setup(Some(&"other".into())));
    assert!(has_setup(json(r#"["a","setup"]"#).as_ref()));
    assert!(has_setup(json(r#"{"x":"setup"}"#).as_ref()));
    assert!(!has_setup(json(r#"{"x":"a"}"#).as_ref()));
    assert!(!has_setup(json(r#""setup""#).as_ref()));
    assert!(!has_setup(json("[").as_ref()));
    assert!(!has_setup(Some(&Value::Int(1))));
    assert!(!has_setup(None));

    for falsy in [
        None,
        Some(Value::Null),
        Some(false.into()),
        Some(Value::Int(0)),
        Some(Value::Float(0.0)),
        Some("".into()),
        Some("0".into()),
        json("[]"),
        json(" {} "),
    ] {
        assert!(!truthy(falsy.as_ref()), "{falsy:?}");
    }
    for true_ in [
        Some(true.into()),
        Some(Value::Int(-1)),
        Some(Value::Float(0.5)),
        Some("00".into()),
        json("[0]"),
    ] {
        assert!(truthy(true_.as_ref()), "{true_:?}");
    }

    assert!(schema_outdated(None, 8));
    assert!(schema_outdated(Some(&"7.0.5".into()), 8));
    assert!(!schema_outdated(Some(&"8.0.5".into()), 8));
    assert!(!schema_outdated(Some(&"9".into()), 8));
    assert!(schema_outdated(Some(&"x".into()), 1));
    assert!(!schema_outdated(Some(&Value::Int(8)), 8));
    assert!(schema_outdated(Some(&Value::Int(-8)), 1));
    assert!(schema_outdated(Some(&Value::Bool(true)), 1));

    assert_eq!(autoload("on"), Some(true));
    assert_eq!(autoload("off"), Some(false));
    assert_eq!(autoload("auto"), None);
}

#[test]
fn reads_its_options_file() {
    let email = r#"a"b@example.test"#;
    let (name, value, load) = option("p\ton\tjson\t{\"email\":\"{admin_email}\"}", email).unwrap();
    assert_eq!((name.as_str(), load), ("p", Some(true)));
    assert_eq!(
        value,
        Value::Json(r#"{"email":"a\"b@example.test"}"#.into())
    );
    let (_, value, _) = option("p\toff\ttext\tto {admin_email}", email).unwrap();
    assert_eq!(value, Value::Text(format!("to {email}")));
    let (_, value, load) = option("p\tauto\ti18n\tTo {admin_email}", email).unwrap();
    assert_eq!((value, load), ("To {admin_email}".into(), None));
    for short in ["p", "p\ton", "p\ton\ttext"] {
        assert_eq!(option(short, email), None);
    }
    assert!(OPTIONS.lines().all(|line| option(line, email).is_some()));
}

#[test]
fn stops_at_the_first_failure() {
    let calls = [
        "clock.time",
        "db.prefix",
        "db.charset-collate",
        "db.delta",
        "options.get",
        "options.update",
        "options.add",
        "options.delete",
        "transients.set",
        "transients.delete",
        "roles.add",
        "roles.cap",
        "cron.unschedule",
        "clock.current-time",
        "db.columns",
    ];
    for call in calls {
        let host = Host::<Commerce>::new();
        site(&host);
        host.state(|state| {
            state.fails.insert(call);
        });
        assert!(host.activate().is_err(), "{call}");
    }
    let host = Host::<Commerce>::new();
    site(&host);
    host.state(|state| {
        state.answers.clear();
        state.answers.extend([
            rows(&[]),
            Ok((
                String::new(),
                Vec::new(),
                Vec::new(),
                0,
                0,
                Some("full".into()),
            )),
        ]);
    });
    assert_eq!(host.activate(), Err("SdkError::Failed(\"full\")".into()));
    let host = Host::<Commerce>::new();
    site(&host);
    host.state(|state| {
        let name = "woocommerce_feature_email_improvements_enabled";
        state.options.insert(name.into(), "yes".into());
        state.fails.insert("transients.set");
    });
    assert!(host.activate().is_err());
    // The activation redirect fails, after the options and before the version.
    host.state(|state| {
        assert!(state.options.contains_key("woocommerce_currency"));
        assert!(!state.options.contains_key("woocommerce_version"));
    });
}

#[test]
fn deactivation_and_uninstall_take_their_events_off() {
    for (golden, hooks) in [
        (DEACTIVATE, DEACTIVATION_CRON.to_vec()),
        (UNINSTALL, [OLD_CRON.to_vec(), ADMIN_CRON.to_vec()].concat()),
    ] {
        assert!(hooks.iter().all(|hook| !golden.contains(hook)));
        let host = Host::<Commerce>::new();
        host.state(|state| {
            for hook in &hooks {
                state.events.push(Event {
                    timestamp: NOW,
                    recurrence: None,
                    hook: (*hook).into(),
                    args: Vec::new(),
                });
            }
            state.events.push(Event {
                timestamp: NOW,
                recurrence: None,
                hook: "other".into(),
                args: Vec::new(),
            });
        });
        match golden == DEACTIVATE {
            true => host.deactivate().unwrap(),
            false => host.uninstall().unwrap(),
        }
        host.state(|state| assert_eq!(state.events.len(), 1));
    }
    assert!(UNINSTALL.is_empty());
    let deactivated: Vec<String> = option_lines(DEACTIVATE)
        .iter()
        .map(|line| line.get("option_name").to_owned())
        .collect();
    assert_eq!(
        deactivated,
        [
            "_transient_jetpack_connection_active_plugins_refresh",
            "active_plugins",
            "cron"
        ]
    );
}
