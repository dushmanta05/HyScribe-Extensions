// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::SdkError;
use hyscribe_sdk::test::Host as Test;

use super::*;

fn test() -> Test<FormEntries> {
    let test = Test::<FormEntries>::new();
    test.state(|state| {
        state.prefix = "wp_".into();
        state
            .columns
            .insert("wp_db7_forms".into(), crate::golden::columns());
    });
    test
}

type Answer = Result<
    (
        String,
        Vec<String>,
        Vec<Vec<Option<Vec<u8>>>>,
        u64,
        u64,
        Option<String>,
    ),
    SdkError,
>;

fn rows(rows: &[[&str; 4]]) -> Answer {
    let columns = ["form_id", "form_post_id", "form_value", "form_date"]
        .map(String::from)
        .to_vec();
    let rows = rows
        .iter()
        .map(|row| row.iter().map(|f| Some(f.as_bytes().to_vec())).collect())
        .collect();
    Ok((String::new(), columns, rows, 0, 0, None))
}

fn statements(test: &Test<FormEntries>) -> String {
    test.state(|state| format!("{:?}", state.statements))
}

#[test]
fn the_request_is_read_once_as_php_reads_it() {
    let test = test();
    test.state(|state| {
        state.get = r#"{"fid":"7","s":["x"],"n":5}"#.into();
        state.request = r#"{"action":"read"}"#.into();
        state.post = r#"{"contact_form":["1","2"]}"#.into();
        state.server.insert(
            "REQUEST_URI".into(),
            Some(b"/wp-admin/admin.php?page=x".to_vec()),
        );
    });
    let host = Host::read();
    assert_eq!(host.get("fid").as_deref(), Some("7"));
    assert_eq!(host.get("n").as_deref(), Some("5"));
    assert_eq!(host.get("s"), None);
    assert_eq!(host.get("none"), None);
    assert_eq!(host.request("action").as_deref(), Some("read"));
    assert_eq!(host.checked(), ["1", "2"]);
    assert_eq!(host.request_uri(), "/wp-admin/admin.php?page=x");
}

#[test]
fn a_request_the_host_does_not_give_is_empty() {
    let test = test();
    test.state(|state| state.get = "not json".into());
    let host = Host::read();
    assert_eq!(host.get("fid"), None);
    assert!(host.checked().is_empty());
    assert_eq!(host.request_uri(), "");
}

#[test]
fn the_site_functions_are_the_hosts() {
    let test = test();
    test.state(|state| {
        let values = [
            (
                "admin_url",
                Value::Text("https://example.test:8443/hs-admin/".into()),
            ),
            ("the_title_attribute", Value::Text("Form &amp; more".into())),
            ("wp_strip_all_tags", Value::Text("plain".into())),
            ("esc_url", Value::Text("https://e.test/?a=1&#038;b".into())),
            (
                "wp_upload_dir",
                Value::Json(r#"{"baseurl":"https://e.test/up"}"#.into()),
            ),
            ("sanitize_text_field", Value::Text("clean".into())),
        ];
        for (name, value) in values {
            state.values.insert(name.into(), value);
        }
        state.caps.insert("cfdb7_access".into());
        state
            .times
            .insert(("Y-m-d H:i:s".into(), false), "2026-12-19 10:00:00".into());
        state
            .times
            .insert(("Y-m-d".into(), true), "2026-12-19".into());
    });
    let host = Host::read();
    assert_eq!(host.origin(), "https://example.test:8443");
    assert_eq!(host.nonce("dnonce"), "nonce-dnonce");
    assert!(host.verify_nonce("nonce-dnonce", "dnonce"));
    assert!(!host.verify_nonce("bad", "dnonce"));
    assert!(host.can("cfdb7_access") && !host.can("manage_options"));
    assert_eq!(host.title(3), "Form &amp; more");
    assert_eq!(host.strip_tags("<b>plain</b>"), "plain");
    assert_eq!(host.esc_url("x"), "https://e.test/?a=1&#038;b");
    assert_eq!(host.uploads_url(), "https://e.test/up");
    assert_eq!(host.sanitize(" x "), "clean");
    assert_eq!(host.now(), "2026-12-19 10:00:00");
    assert_eq!(host.gmdate("Y-m-d"), "2026-12-19");
    assert_eq!(host.gmdate("U"), "");
}

#[test]
fn site_functions_the_host_refuses_answer_empty() {
    let _test = test();
    let host = Host::read();
    assert_eq!(host.origin(), "");
    assert_eq!(host.title(3), "");
    assert_eq!(host.strip_tags("a"), "");
    assert_eq!(host.esc_url("a"), "");
    assert_eq!(host.uploads_url(), "");
    assert_eq!(host.sanitize("a"), "");
    assert_eq!(host.now(), "");
    assert_eq!(host.gmdate("Y"), "");
}

#[test]
fn an_origin_ends_at_the_path() {
    let test = test();
    let cases = [
        ("http://e.test", "http://e.test"),
        ("https://a.b/hs-admin/", "https://a.b"),
    ];
    for (admin, origin) in cases {
        let admin = Value::Text(admin.into());
        test.state(|state| state.values.insert("admin_url".into(), admin));
        assert_eq!(Host::read().origin(), origin);
    }
}

#[test]
fn hook_values_cross_as_php_values() {
    let test = test();
    let values = [
        Val::Null,
        Val::Bool(true),
        Val::Int(3),
        Val::str("a"),
        Val::Arr(Vec::new()),
    ];
    for given in values {
        assert_eq!(val(value(&given)), given);
    }
    assert_eq!(val(Value::Float(1.5)), Val::Float("1.5".into()));
    assert_eq!(val(Value::Json("{".into())), Val::Null);
    let host = Host::read();
    assert_eq!(host.filter("none", Val::Int(4), &[Val::Null]), Val::Int(4));
    let fired = std::rc::Rc::new(std::cell::Cell::new(false));
    let seen = fired.clone();
    test.add("seen", 10, move |_| {
        seen.set(true);
        Value::Null
    });
    host.fire("seen", &[Val::Null]);
    assert!(fired.get());
}

#[test]
fn the_forms_are_the_published_contact_forms_in_order() {
    let test = test();
    test.state(|state| {
        state.found.total = 12;
        state.found.posts = (1..=2)
            .map(|id| hyscribe_sdk::query::Post {
                id,
                ..Default::default()
            })
            .collect();
        state
            .values
            .insert("the_title_attribute".into(), Value::Null);
    });
    let (forms, total) = Host::read().forms(10);
    assert_eq!(
        (forms, total),
        (vec![(1, String::new()), (2, String::new())], 12)
    );
    let query = test.state(|state| state.queries[0].clone());
    assert_eq!(
        query,
        r#"{"post_type":"wpcf7_contact_form","post_status":"publish","order":"ASC","posts_per_page":10,"offset":10}"#
    );
    test.state(|state| state.fails.insert("query.posts"));
    assert_eq!(Host::read().forms(0), (Vec::new(), 0));
}

#[test]
fn entries_are_read_with_prepared_statements() {
    let test = test();
    test.state(|state| {
        let count = (
            String::new(),
            vec!["COUNT(*)".into()],
            vec![vec![Some(b"4".to_vec())]],
            0,
            0,
            None,
        );
        state.answers.extend([
            rows(&[["9", "7", "v", "2026-12-19 10:00:00"]]),
            Ok(count),
            rows(&[["9", "7", "v", "d"], ["x", "7", "v", "d"]]),
            rows(&[["9", "7", "v", "d"]]),
            rows(&[]),
        ]);
    });
    let host = Host::read();
    let latest = host.latest(7).unwrap();
    assert_eq!((latest.id, latest.form, latest.value.as_str()), (9, 7, "v"));
    assert_eq!(host.count(7, Some("%a%")), 4);
    let order = Order {
        by_date: true,
        asc: true,
    };
    assert_eq!(host.entries(7, None, order, 100, 100)[1].id, 0);
    assert_eq!(host.entry(Some(7), 9).unwrap().id, 9);
    assert_eq!(host.entry(None, 9), None);
    assert_eq!(host.count(7, None), 0);
    let statements = statements(&test);
    for piece in [
        "SELECT * FROM wp_db7_forms WHERE form_post_id = %d",
        " ORDER BY form_id DESC LIMIT 1",
        "SELECT COUNT(*) FROM wp_db7_forms WHERE form_post_id = %d",
        " AND form_value LIKE %s",
        " ORDER BY form_date ASC",
        " LIMIT %d, %d",
        "SELECT * FROM wp_db7_forms WHERE form_id = %d",
        " AND form_post_id = %d",
    ] {
        assert!(statements.contains(piece), "{piece}: {statements}");
    }
}

#[test]
fn each_order_is_its_own_clause() {
    let orders = [(true, true), (true, false), (false, true), (false, false)];
    let clauses = orders.map(|(by_date, asc)| order_by(Order { by_date, asc }));
    assert_eq!(
        clauses,
        [
            " ORDER BY form_date ASC",
            " ORDER BY form_date DESC",
            " ORDER BY form_id ASC",
            " ORDER BY form_id DESC"
        ]
    );
}

#[test]
fn a_failed_statement_reads_no_rows() {
    let test = test();
    test.state(|state| state.fails.insert("db.query"));
    assert_eq!(Host::read().latest(7), None);
    assert!(entries(Results::Numbered(Vec::new())).is_empty());
}

#[test]
fn entries_are_written_with_prepared_statements() {
    let test = test();
    test.state(|state| {
        state.answers.extend([
            Ok((String::new(), Vec::new(), Vec::new(), 1, 0, None)),
            Ok((String::new(), Vec::new(), Vec::new(), 1, 0, None)),
            Ok(("INSERT".into(), Vec::new(), Vec::new(), 1, 12, None)),
        ]);
    });
    let host = Host::read();
    host.set_value(3, "a:0:{}");
    host.delete(3);
    assert_eq!(host.insert(7, "a:0:{}", "2026-12-19 10:00:00"), 12);
    let statements = statements(&test);
    for piece in [
        "UPDATE wp_db7_forms SET form_value = %s WHERE form_id = %d",
        "DELETE FROM `wp_db7_forms` WHERE `form_id` = %d",
        "INSERT INTO `wp_db7_forms`",
    ] {
        assert!(statements.contains(piece), "{piece}: {statements}");
    }
}
