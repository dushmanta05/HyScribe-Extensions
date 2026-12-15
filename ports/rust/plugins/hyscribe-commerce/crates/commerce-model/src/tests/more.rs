// SPDX-License-Identifier: AGPL-3.0-or-later
use hyscribe_sdk::test::Host;
use hyscribe_sdk::{SdkError, Value};

use super::data::test_data;
use super::{Dummy, at_site};
use crate::data::{CloneMode, DataException, MetaData, MetaStore};
use crate::date::{
    DateInput, WcDateTime, float_text, read_date_prop, strtotime, wc_string_to_datetime,
};
use crate::helpers::{
    truthy, wc_bool_to_string, wc_clean, wc_rand_hash, wc_sanitize_textarea, wc_sanitize_tooltip,
    wc_sanitize_tooltip_with, wc_string_to_bool,
};
use crate::pages::{wc_get_endpoint_url, wc_get_page_id, wc_get_page_permalink};
use crate::prop::{Key, Prop};

fn text(s: &str) -> Prop {
    Prop::Text(s.into())
}

#[test]
fn exceptions_carry_status_and_data() {
    let mut e = DataException::new("code", "message");
    assert_eq!(e.status, 400);
    e.status = 404;
    e.data = vec![
        ("status".into(), Prop::Int(500)),
        ("more".into(), Prop::Bool(true)),
    ];
    assert_eq!(
        e.error_data(),
        vec![
            ("status".into(), Prop::Int(500)),
            ("more".into(), Prop::Bool(true))
        ]
    );
}

#[test]
fn objects_know_their_keys_and_defaults() {
    let mut data = test_data();
    assert_eq!(
        data.get_data_keys(),
        ["name", "qty", "tags", "opts", "created", "flag", "note"]
    );
    assert_eq!(data.get_extra_data_keys(), ["note", "opts"]);
    data.set_prop("nope", Prop::Int(1));
    data.set_prop("name", text("a"));
    data.set_object_read(true);
    assert!(data.get_object_read());
    data.set_prop("name", text("b"));
    data.set_defaults();
    assert!(!data.get_object_read());
    assert_eq!(data.get_prop::<Dummy>("name", false), text(""));
    assert_eq!(data.get_prop::<Dummy>("nope", true), Prop::Null);
    assert_eq!(data.get_clone_mode(), CloneMode::Duplicate);
}

#[test]
fn a_filter_may_change_the_property() {
    let host = Host::<Dummy>::new();
    host.add("woocommerce_test_get_qty", 10, |_| Value::Int(99));
    host.add("woocommerce_test_get_k", 10, |_| Value::Json("[1]".into()));
    let mut data = test_data();
    data.add_meta_data("k", text("v"), false);
    assert_eq!(data.get_prop::<Dummy>("qty", true), Prop::Int(99));
    assert_eq!(data.get_prop::<Dummy>("qty", false), Prop::Int(0));
    assert_eq!(
        data.get_meta::<Dummy>("k", true),
        Prop::Array(vec![(Key::Int(0), Prop::Int(1))])
    );
    assert_eq!(data.get_meta::<Dummy>("k", false), text("v"));
    assert_eq!(data.get_meta::<Dummy>("none", false), text(""));
    assert_eq!(data.get_meta_rows("k").len(), 1);
}

#[test]
fn clones_clear_meta_ids_only_when_duplicating() {
    let mut data = test_data();
    data.init_meta_data(vec![(5, "a".into(), text("x")), (6, "b".into(), text("y"))]);
    data.set_clone_mode(CloneMode::Cache);
    assert_eq!(data.clone_object().get_meta_data()[0].id(), Some(5));
    data.set_clone_mode(CloneMode::Duplicate);
    let copy = data.clone_object();
    assert_eq!(copy.get_meta_data()[0].id(), None);
    assert_eq!(data.get_meta_data()[0].id(), Some(5));
    assert_eq!(
        copy.get_meta_data()[0].to_prop().to_json(),
        r#"{"id":5,"key":"a","value":"x"}"#
    );
    let mut no_ids = test_data();
    no_ids.add_meta_data("k", text("v"), false);
    assert_eq!(no_ids.clone_object().get_meta_data().len(), 1);
}

#[test]
fn meta_rows_read_as_php_reads_them() {
    let row = MetaData::with_id(0, "k", text("v"));
    assert_eq!(row.id(), Some(0));
    let mut odd = MetaData::new("k", Prop::Null);
    assert_eq!((odd.id(), odd.key(), odd.value()), (None, "k", &Prop::Null));
    odd.apply_changes();
    assert!(!odd.has_changes());
    let bare = MetaData::of(vec![]);
    assert_eq!((bare.key(), bare.value()), ("", &Prop::Null));
}

struct Failing(&'static str);

impl MetaStore for Failing {
    fn add_meta(&mut self, _: &MetaData) -> Result<i64, SdkError> {
        if self.0 == "add" {
            Err(SdkError::Failed("add".into()))
        } else {
            Ok(7)
        }
    }
    fn update_meta(&mut self, _: &MetaData) -> Result<(), SdkError> {
        if self.0 == "update" {
            Err(SdkError::Failed("update".into()))
        } else {
            Ok(())
        }
    }
    fn delete_meta(&mut self, _: &MetaData) -> Result<(), SdkError> {
        if self.0 == "delete" {
            Err(SdkError::Failed("delete".into()))
        } else {
            Ok(())
        }
    }
}

#[test]
fn a_failing_store_stops_the_save_and_keeps_the_rows() {
    for stage in ["add", "update", "delete"] {
        let mut data = test_data();
        data.init_meta_data(vec![(1, "u".into(), text("x")), (2, "d".into(), text("y"))]);
        data.update_meta_data("u", text("changed"), 0);
        data.delete_meta_data("d");
        data.add_meta_data("n", text("new"), false);
        assert!(
            data.save_meta_data::<Dummy>(&mut Failing(stage)).is_err(),
            "{stage}"
        );
        assert!(!data.get_meta_data().is_empty());
        assert!(data.meta_exists("u"));
    }
    let mut untouched = test_data();
    assert!(untouched.save_meta_data::<Dummy>(&mut Failing("")).is_ok());
}

#[test]
fn cleaning_goes_through_the_host() {
    let host = Host::<Dummy>::new();
    host.state(|state| {
        state
            .values
            .insert("sanitize_text_field".into(), Value::Text("clean".into()))
    });
    assert_eq!(
        wc_clean(&Prop::Array(vec![(Key::Int(0), text("<b>"))])).unwrap(),
        Prop::Array(vec![(Key::Int(0), text("clean"))])
    );
    assert_eq!(wc_clean(&Prop::Null).unwrap(), Prop::Null);
    assert_eq!(wc_sanitize_textarea("a\nb").unwrap(), "clean\nclean");
    host.state(|state| {
        state
            .values
            .insert("wp_kses".into(), Value::Text("<em>&</em>".into()))
    });
    assert_eq!(
        wc_sanitize_tooltip("x").unwrap(),
        "&lt;em&gt;&amp;&lt;/em&gt;"
    );
    let seen = wc_sanitize_tooltip_with("&lt;br&gt;", &|decoded, allowed| {
        Ok(format!("{decoded}|{allowed}"))
    })
    .unwrap();
    assert!(seen.starts_with("&lt;br&gt;|{&quot;br&quot;:{},"), "{seen}");
}

#[test]
fn booleans_refuse_arrays() {
    assert_eq!(wc_string_to_bool(&Prop::Array(vec![])), None);
    assert_eq!(wc_bool_to_string(&Prop::Array(vec![])), None);
    assert_eq!(wc_bool_to_string(&text("yes")), Some("yes"));
    assert!(truthy(&Value::Text("a".into())));
    assert!(!truthy(&Value::Text("0".into())));
}

#[test]
fn random_hashes_are_forty_digits_cut_to_the_maximum() {
    let host = Host::<Dummy>::new();
    host.state(|state| state.values.insert("wp_rand".into(), Value::Int(11)));
    assert_eq!(
        wc_rand_hash("wc_", None).unwrap(),
        format!("wc_{}", "b".repeat(40))
    );
    assert_eq!(wc_rand_hash("", Some(5)).unwrap(), "bbbbb");
    assert_eq!(wc_rand_hash("", Some(0)).unwrap().len(), 40);
    assert_eq!(wc_rand_hash("", Some(-3)).unwrap().len(), 40);
    assert_eq!(wc_rand_hash("", Some(99)).unwrap().len(), 40);
    host.state(|state| state.values.insert("wp_rand".into(), Value::Int(-1)));
    assert_eq!(wc_rand_hash("", Some(2)).unwrap(), "00");
    host.state(|state| state.fails.insert("context.get"));
    assert!(wc_rand_hash("", None).is_err());
}

#[test]
fn date_props_are_read_from_each_kind_of_value() {
    let host = Host::<Dummy>::new();
    host.state(|state| {
        state.options.insert(
            "timezone_string".into(),
            Value::Text("Europe/Berlin".into()),
        )
    });
    let read = |value: Prop| at_site(&host, 3600, || read_date_prop(&value));
    assert_eq!(read(Prop::Null), DateInput::Cleared);
    assert_eq!(
        read(Prop::Int(100)),
        DateInput::Set(WcDateTime {
            timestamp: 100,
            offset: 3600,
            fixed: false
        })
    );
    assert_eq!(
        read(Prop::Float(100.5)),
        DateInput::Set(WcDateTime {
            timestamp: 100,
            offset: 3600,
            fixed: false
        })
    );
    assert_eq!(
        read(Prop::Float(-100.5)),
        DateInput::Set(WcDateTime {
            timestamp: -101,
            offset: 3600,
            fixed: false
        })
    );
    assert_eq!(read(Prop::Float(1e30)), DateInput::Ignored);
    assert_eq!(read(Prop::Float(f64::NAN)), DateInput::Ignored);
    assert_eq!(read(Prop::Bool(true)), DateInput::Ignored);
    assert_eq!(read(text("1e3")), DateInput::Ignored);
    assert_eq!(read(text("-.5")), DateInput::Ignored);
    assert_eq!(read(text("1.")), DateInput::Ignored);
    assert_eq!(read(text("1.12345678")), DateInput::Ignored);
    assert_eq!(
        read(text("-1.0")),
        DateInput::Set(WcDateTime {
            timestamp: -1,
            offset: 3600,
            fixed: false
        })
    );
    assert_eq!(
        read(text("5x")),
        at_site(&host, 3600, || read_date_prop(&text("5x")))
    );
    let moved = Prop::Date(WcDateTime {
        timestamp: 9,
        offset: 0,
        fixed: true,
    });
    assert_eq!(
        read(moved),
        DateInput::Set(WcDateTime {
            timestamp: 9,
            offset: 3600,
            fixed: false
        })
    );
    assert!(read_date_prop(&Prop::Int(1)).is_err());
}

#[test]
fn the_zone_suffixes_of_strtotime() {
    assert_eq!(strtotime("2026-12-04 10:00:00 gmt"), Some(1_796_378_400));
    assert_eq!(strtotime("2026-12-04T10:00+0530"), Some(1_796_358_600));
    assert_eq!(strtotime("2026-12-04T10:00-05"), Some(1_796_396_400));
    assert_eq!(strtotime("2026-12-04T10:00+05:3"), None);
    assert_eq!(strtotime("2026-12-04T10:00+25"), None);
    assert_eq!(strtotime("2026-12-04T10:00+05:60"), None);
    assert_eq!(strtotime("2026-12-04T10:00*"), None);
    assert_eq!(strtotime("2026-12-04T10:00:00.5."), None);
    assert_eq!(strtotime("2026-12-04X10:00"), None);
    assert_eq!(strtotime("2026-12-04T25:00"), None);
    assert_eq!(strtotime("26-12-04"), None);
    assert_eq!(strtotime("2026-13-04"), None);
    assert_eq!(strtotime("2026-12-32"), None);
    assert_eq!(strtotime("2026-12"), None);
    assert_eq!(strtotime("@"), None);
    assert_eq!(strtotime("@1.2.3"), None);
    assert_eq!(strtotime("@12x"), None);
}

#[test]
fn floats_print_with_fourteen_digits() {
    assert_eq!(float_text(0.1 + 0.2), "0.3");
    assert_eq!(float_text(1e-7), "1.0E-7");
    assert_eq!(float_text(-2.5e20), "-2.5E+20");
    assert_eq!(float_text(f64::NAN), "NAN");
}

#[test]
fn date_strings_fail_when_the_host_answers_nonsense() {
    let host = Host::<Dummy>::new();
    host.state(|state| {
        state.dates.insert(
            "get_gmt_from_date(\"2026-12-04 10:00:00\", \"Y-m-d H:i:s\")".into(),
            "later".into(),
        );
    });
    assert!(wc_string_to_datetime("2026-12-04 10:00:00").is_err());
    host.state(|state| {
        state
            .dates
            .insert("wp_date(\"Z\", Some(1796378400))".into(), "zone".into());
    });
    assert!(wc_string_to_datetime("2026-12-04T10:00:00Z").is_err());
}

#[test]
fn date_i18n_answers_text_or_a_number() {
    let host = Host::<Dummy>::new();
    let date = WcDateTime {
        timestamp: 10,
        offset: 5,
        fixed: true,
    };
    host.state(|state| {
        state
            .dates
            .insert("date_i18n(\"U\", Some(15), false)".into(), "15".into());
    });
    assert_eq!(date.date_i18n("U").unwrap(), "15");
    assert_eq!(date.date("Y"), "1970");
}

#[test]
fn page_filters_may_answer_anything() {
    let host = Host::<Dummy>::new();
    host.add("woocommerce_get_shop_page_id", 10, |_| Value::Int(0));
    assert_eq!(wc_get_page_id::<Dummy>("shop").unwrap(), -1);
    host.add("woocommerce_get_cart_page_id", 10, |_| {
        Value::Text("x".into())
    });
    assert_eq!(wc_get_page_id::<Dummy>("cart").unwrap(), 0);
    host.add("woocommerce_get_checkout_page_permalink", 10, |_| {
        Value::Int(1)
    });
    host.state(|state| {
        state.values.insert(
            "home_url[Text(\"\"), Null]".into(),
            Value::Text("http://h".into()),
        )
    });
    assert!(wc_get_page_permalink::<Dummy>("checkout", None).is_err());
    host.add("woocommerce_get_endpoint_url", 10, |args| {
        Value::Text(format!("{:?}", args.len()))
    });
    host.state(|state| {
        state.options.insert(
            "permalink_structure".into(),
            Value::Text("/%postname%/".into()),
        );
    });
    assert_eq!(
        wc_get_endpoint_url::<Dummy>("a", "b", "http://h/p/", &[], "").unwrap(),
        "4"
    );
    host.add("user_trailingslashit", 10, |_| Value::Int(1));
    assert_eq!(
        wc_get_endpoint_url::<Dummy>("a", "", "http://h/p/", &[], "").unwrap(),
        "4"
    );
}

#[test]
fn truncated_dates_are_refused() {
    for cut in [
        "2026",
        "2026-",
        "2026-1x",
        "2026-12",
        "2026-12-",
        "2026-12-x",
        "2026-12-04T",
        "2026-12-04T1",
        "2026-12-04T10",
        "2026-12-04T10:",
        "2026-12-04T10:30:",
        "2026-12-04T10:30:x",
        "2026-12-04T10:30+",
        "2026-12-04T10:30+x",
        "2026-12-04T10:30+05:x",
        "@-",
        "@-x",
    ] {
        assert_eq!(strtotime(cut), None, "{cut}");
    }
}

#[test]
fn host_failures_come_back_as_errors() {
    let host = Host::<Dummy>::new();
    host.state(|state| {
        state
            .dates
            .insert("wp_date(\"Z\", Some(0))".into(), "0".into())
    });
    host.state(|state| state.fails.insert("options.get"));
    assert!(WcDateTime::at(0).is_err());
    assert!(wc_get_page_id::<Dummy>("shop").is_err());
    assert!(wc_get_page_permalink::<Dummy>("shop", None).is_err());
    assert!(wc_get_endpoint_url::<Dummy>("a", "b", "http://h/", &[], "").is_err());
    host.state(|state| state.fails.clear());
    assert!(WcDateTime::at(0).unwrap().date_i18n("Y").is_err());
    assert!(wc_get_page_permalink::<Dummy>("shop", None).is_err());
    host.state(|state| {
        state
            .options
            .insert("woocommerce_shop_page_id".into(), Value::Int(4))
    });
    assert!(wc_get_page_permalink::<Dummy>("shop", None).is_err());
    host.state(|state| {
        state.values.insert(
            "get_permalink[Int(4)]".into(),
            Value::Text("http://h/shop".into()),
        )
    });
    assert_eq!(
        wc_get_page_permalink::<Dummy>("shop", None).unwrap(),
        "http://h/shop"
    );
    assert!(wc_get_endpoint_url::<Dummy>("a", "b", "http://h/", &[], "").is_err());
    host.state(|state| {
        state
            .options
            .insert("permalink_structure".into(), Value::Text("0".into()))
    });
    assert!(wc_get_endpoint_url::<Dummy>("a", "b", "http://h/", &[], "").is_err());
    host.state(|state| {
        state
            .options
            .insert("permalink_structure".into(), Value::Int(1))
    });
    assert!(wc_get_endpoint_url::<Dummy>("a", "b", "http://h/", &[], "").is_err());
}

#[test]
fn a_failing_cleaner_fails_the_clean() {
    let mut refuse = |_: &str| Err(SdkError::Failed("no".into()));
    let nested = Prop::Array(vec![(Key::Int(0), text("a"))]);
    assert!(crate::helpers::wc_clean_with(&nested, &mut refuse).is_err());
    assert!(crate::helpers::wc_sanitize_textarea_with("a", &mut refuse).is_err());
    assert!(wc_sanitize_tooltip_with("a", &|_, _| Err(SdkError::Failed("no".into()))).is_err());
}

#[test]
fn meta_rows_without_a_part_are_skipped() {
    let mut data = test_data();
    let row = |fields: &[(&str, Prop)]| {
        fields
            .iter()
            .map(|(k, v)| (k.to_string(), v.clone()))
            .collect::<Vec<_>>()
    };
    data.set_meta_data(vec![
        row(&[
            ("id", Prop::Int(1)),
            ("key", text("a")),
            ("value", text("v")),
        ]),
        row(&[("key", text("b")), ("value", text("v"))]),
        row(&[("id", Prop::Int(2)), ("value", text("v"))]),
        row(&[("id", Prop::Int(3)), ("key", text("c"))]),
        row(&[("id", Prop::Null), ("key", text("d")), ("value", text("v"))]),
        row(&[
            ("id", Prop::Int(4)),
            ("key", Prop::Null),
            ("value", text("v")),
        ]),
        row(&[
            ("id", Prop::Int(5)),
            ("key", text("e")),
            ("value", Prop::Null),
        ]),
    ]);
    assert_eq!(data.get_meta_data().len(), 1);
}

#[test]
fn years_before_the_first_are_written_with_a_sign() {
    assert_eq!(crate::php::gmdate("t L", 951_782_400), "29 1");
}

#[test]
fn json_strings_end_where_php_ends_them() {
    for bad in [
        "\"\\ud800",
        "\"\\ud800\\",
        "\"\\ud800\\u",
        "\"\\ud800\\udc",
        "\"\\ud800\\u0041",
        "{\"a\":1 \"b\":2}",
        "{\"a\" 1}",
    ] {
        assert_eq!(Prop::from_json(bad), None, "{bad:?}");
    }
}

#[test]
fn an_iso_date_needs_digits() {
    assert!(crate::date::Iso::parse("20x6-12-04T10:30:00Z").is_none());
    assert!(crate::date::Iso::parse("2026-12-04T10:30:00+0x:00").is_none());
}

#[test]
fn the_host_answers_a_date_as_text_or_a_number() {
    assert_eq!(crate::date::date_text(Value::Int(15)).unwrap(), "15");
    assert_eq!(
        crate::date::date_text(Value::Text("x".into())).unwrap(),
        "x"
    );
    assert!(crate::date::date_text(Value::Null).is_err());
}

#[test]
fn props_without_a_refusal_are_accepted() {
    let mut data = test_data();
    let done = data.set_props(
        &[
            ("name", text("n")),
            ("nope", Prop::Int(1)),
            ("flag", Prop::Null),
        ],
        &mut |data, prop, value| {
            (prop == "name").then(|| {
                data.set_prop("name", value);
                Ok(())
            })
        },
    );
    assert_eq!(done, Ok(()));
    assert_eq!(data.get_prop::<Dummy>("name", false), text("n"));
}

#[test]
fn meta_rows_are_deleted_by_key_value_and_id() {
    let mut data = test_data();
    data.set_object_read(true);
    data.init_meta_data(vec![
        (1, "a".into(), text("x")),
        (2, "a".into(), text("y")),
        (3, "b".into(), text("x")),
    ]);
    data.delete_meta_data_value("a", &text("x"));
    assert_eq!(data.get_meta_data().len(), 2);
    data.delete_meta_data_by_mid(3);
    assert_eq!(data.get_meta_data().len(), 1);
    assert_eq!(data.get_meta_data()[0].id(), Some(2));
}

#[test]
fn at_seconds_wants_digits() {
    for bad in ["", "x", "-", "-x", " 1"] {
        assert_eq!(crate::date::at_seconds(bad), None, "{bad:?}");
    }
    assert_eq!(crate::date::at_seconds("-5"), Some(-5));
}

#[test]
fn infinity_is_signed() {
    assert_eq!(float_text(f64::INFINITY), "INF");
    assert_eq!(float_text(f64::NEG_INFINITY), "-INF");
}

#[test]
fn an_exponent_needs_digits() {
    for bad in ["1e", "1e+", "1e-", "1ex", "e5", ".", ""] {
        assert!(!crate::date::is_numeric(bad), "{bad:?}");
    }
    assert!(crate::date::is_numeric("1e5"));
    assert!(crate::date::is_numeric("-1.5E+3"));
}

#[test]
fn json_whitespace_and_siblings() {
    assert_eq!(
        Prop::from_json(" [ 1 , 2 ] "),
        Some(Prop::Array(vec![
            (Key::Int(0), Prop::Int(1)),
            (Key::Int(1), Prop::Int(2))
        ]))
    );
    assert!(Prop::from_json(&format!("[{}]", vec!["[]"; 700].join(","))).is_some());
    assert_eq!(Prop::from_json("\"a b\""), Some(text("a b")));
    assert_eq!(Prop::from_json("\"\\udc00\""), None);
}

#[test]
fn dates_in_arrays_are_never_identical() {
    let date = WcDateTime {
        timestamp: 0,
        offset: 0,
        fixed: false,
    };
    let array = Prop::Array(vec![(Key::Int(0), Prop::Date(date))]);
    assert!(!array.identical(&array.clone()));
    let plain = Prop::Array(vec![(Key::Int(0), Prop::Int(1))]);
    assert!(plain.identical(&plain.clone()));
}

#[test]
fn the_user_trailingslashit_filter_decides_the_slash() {
    let host = Host::<Dummy>::new();
    host.add("user_trailingslashit", 10, |_| {
        Value::Text("http://h/changed".into())
    });
    host.state(|state| {
        state.options.insert(
            "permalink_structure".into(),
            Value::Text("/%postname%/".into()),
        )
    });
    let url = wc_get_endpoint_url::<Dummy>("a", "b", "http://h/p/", &[], "").unwrap();
    assert!(url.ends_with("http://h/changed"), "{url}");
}

#[test]
fn an_endpoint_is_mapped_only_to_a_real_name() {
    let host = Host::<Dummy>::new();
    host.state(|state| {
        state.options.insert(
            "permalink_structure".into(),
            Value::Text("/%postname%/".into()),
        )
    });
    let base = |vars: &[(&str, &str)]| {
        wc_get_endpoint_url::<Dummy>("a", "b", "http://h/p/", vars, "").unwrap()
    };
    assert!(base(&[("a", "z")]).contains("/z/"));
    assert!(base(&[("a", "")]).contains("/a/"));
    assert!(base(&[("a", "0")]).contains("/a/"));
}
