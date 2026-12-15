// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::Value;

use super::{Json, Kind, Shape};

/// The goldens `reference/hooks/shapes.php` recorded over each database engine.
const GOLDENS: [&str; 2] = [
    include_str!("../../tests/golden/shapes.tsv"),
    include_str!("../../tests/golden/shapes-mysql.tsv"),
];

fn golden(case: &str) -> Vec<String> {
    let lines = GOLDENS.iter().map(|golden| {
        let line = golden
            .lines()
            .find(|line| line.split('\t').next() == Some(case));
        line.unwrap().split_once('\t').unwrap().1.to_string()
    });
    lines.collect()
}

fn text(text: &str) -> Json {
    Json::Text(text.into())
}

fn crosses_as(shape: &Shape, case: &str) {
    for php in golden(case) {
        assert_eq!(shape.value(), Value::Json(php), "{case}");
    }
}

#[test]
fn new_objects_cross_as_php_writes_them() {
    for (kind, cases) in [
        (Kind::Product, &["product-simple", "product-variable"][..]),
        (Kind::Grouped, &["product-grouped"]),
        (Kind::External, &["product-external"]),
        (Kind::Variation, &["product-variation"]),
        (Kind::Order, &["order"]),
        (Kind::Customer, &["customer"]),
        (Kind::Coupon, &["coupon"]),
        (Kind::Cart, &["cart"]),
    ] {
        for case in cases {
            crosses_as(&Shape::new(kind), case);
        }
    }
}

#[test]
fn props_set_cross_as_php_writes_them() {
    let mut product = Shape::new(Kind::Product);
    let name = "Tee / \"quoted\" \u{e9} \u{1F600} <b>&amp;</b>\t";
    assert!(product.set("name", text(name)));
    assert!(product.set("date_created", Json::date("2025-11-11 05:09:42", "+00:00")));
    assert!(product.set("regular_price", text("19.50")));
    assert!(product.set("menu_order", Json::Int(-3)));
    assert!(product.set("virtual", Json::Bool(true)));
    let colour = Json::Map(vec![
        ("0".into(), text("red")),
        ("x".into(), Json::Float(1.5)),
    ]);
    let meta = Json::Map(vec![
        ("key".into(), text("colour")),
        ("value".into(), colour),
    ]);
    assert!(product.set("meta_data", Json::List(vec![meta])));
    assert!(!product.set("no_such_prop", Json::Null));
    assert_eq!(product.get("name"), Some(&text(name)));
    assert_eq!(product.get("no_such_prop"), None);
    crosses_as(&product, "product-set");

    let mut order = Shape::new(Kind::Order);
    let Some(Json::Map(billing)) = order.get("billing") else {
        panic!("billing is a map");
    };
    let mut billing = billing.clone();
    billing[0].1 = text("Zo\u{eb}");
    assert!(order.set("billing", Json::Map(billing)));
    assert!(order.set("total", text("10.10")));
    assert!(order.set("date_paid", Json::date("2026-11-11 00:09:42", "+00:00")));
    crosses_as(&order, "order-set");
}

#[test]
fn floats_and_text_are_written_as_php_writes_them() {
    let floats = [
        1.5,
        1.0,
        -0.0,
        0.0,
        0.1,
        0.5,
        0.05,
        0.0001,
        0.00001,
        1e15,
        1e16,
        1e17,
        1.0e25,
        -2.5e-10,
        123456789012345678901.0,
        f64::MAX,
        f64::MIN_POSITIVE,
        5e-324,
        1.0 / 3.0,
        -12.25,
        100.0,
    ];
    let list = Json::List(floats.into_iter().map(Json::Float).collect());
    for php in golden("floats") {
        assert_eq!(list.encode(), php);
    }
    let all = "\0\u{1}\u{8}\t\n\u{b}\u{c}\r\u{1f} \u{7f}\"\\/'<>&\u{80}\u{7ff}\u{800}\u{2028}\u{ffff}\u{10000}\u{10ffff}";
    for php in golden("text") {
        assert_eq!(text(all).encode(), php);
    }
    assert_eq!(Json::Float(f64::NAN).encode(), "0");
    assert_eq!(Json::Float(f64::INFINITY).encode(), "0");
    assert_eq!(Json::Null.encode(), "null");
    assert_eq!(Json::Map(Vec::new()).encode(), "[]");
    let keyed = |key: &str| Json::Map(vec![("0".into(), Json::Int(1)), (key.into(), Json::Null)]);
    assert_eq!(keyed("1").encode(), "[1,null]");
    assert_eq!(keyed("2").encode(), r#"{"0":1,"2":null}"#);
    let date = Json::date("2026-11-11 05:09:42", "Europe/London").encode();
    assert_eq!(
        date,
        r#"{"date":"2026-11-11 05:09:42.000000","timezone_type":3,"timezone":"Europe\/London"}"#
    );
    let date = Json::date("2026-11-11 05:09:42", "-05:00").encode();
    assert!(date.contains(r#""timezone_type":1,"timezone":"-05:00""#));
}
