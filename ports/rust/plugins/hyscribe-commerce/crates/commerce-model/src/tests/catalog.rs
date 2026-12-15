// SPDX-License-Identifier: AGPL-3.0-or-later

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::Plugin;
use hyscribe_sdk::query::Post;
use hyscribe_sdk::test::Host;
use hyscribe_sdk::{ObjectKind, SdkError, Value};
use serde_json::Value as Json;

use crate::price::{self, Args, Format, format_decimal, number_format, to_float};
use crate::product::{Kind, Prices, Product};
use crate::registration::{self, Attribute, Settings};
use crate::symbols;

/// Rows of the golden `kind<TAB>subject<TAB>key<TAB>JSON`.
const GOLDEN: &str = include_str!("../../tests/golden/parts-ipsum.tsv");
const GOLDEN_TT5: &str = include_str!("../../tests/golden/parts-twentytwentyfive.tsv");

fn rows(text: &'static str) -> impl Iterator<Item = [&'static str; 4]> {
    text.lines().filter_map(|line| {
        let mut cells = line.splitn(4, '\t');
        Some([cells.next()?, cells.next()?, cells.next()?, cells.next()?])
    })
}

fn raw(kind: &str, subject: &str, key: &str) -> &'static str {
    rows(GOLDEN)
        .find(|row| row[..3] == [kind, subject, key])
        .map(|row| row[3])
        .unwrap_or_else(|| panic!("no golden {kind} {subject} {key}"))
}

fn json(kind: &str, subject: &str, key: &str) -> Json {
    serde_json::from_str(raw(kind, subject, key)).unwrap()
}

fn text(kind: &str, subject: &str, key: &str) -> String {
    json(kind, subject, key).as_str().unwrap().into()
}

const SETS: [(&str, &[(&str, &str)]); 5] = [
    ("default", &[]),
    (
        "eur_right",
        &[
            ("currency", "EUR"),
            ("position", "right_space"),
            ("thousand", "."),
            ("decimal", ","),
        ],
    ),
    ("jpy_none", &[("currency", "JPY"), ("decimals", "0")]),
    (
        "gbp_three",
        &[
            ("currency", "GBP"),
            ("position", "left_space"),
            ("decimals", "3"),
        ],
    ),
    ("aud_right", &[("currency", "AUD"), ("position", "right")]),
];

fn format_of(set: &[(&str, &str)]) -> Format {
    let mut format = Format::default();
    for (name, value) in set {
        match *name {
            "currency" => format.currency = (*value).into(),
            "position" => format.position = (*value).into(),
            "thousand" => format.thousand = (*value).into(),
            "decimal" => format.decimal = (*value).into(),
            _ => format.decimals = value.parse().unwrap(),
        }
    }
    format
}

#[test]
fn prices_match_woocommerce_over_every_currency_set() {
    let amounts = [
        "0",
        "0.5",
        "1",
        "9.99",
        "10",
        "1234.5",
        "1234567.891",
        "-3.2",
        "12.345",
        "1e3",
    ];
    let mut checked = 0;
    for (label, set) in SETS {
        let format = format_of(set);
        for amount in amounts {
            let value = to_float(amount);
            let golden = text("price", label, &alloc::format!("wc_price({amount})"));
            assert_eq!(format.plain(value), golden, "{label} {amount}");
            let usd = Args {
                currency: Some("USD"),
                ..Args::default()
            };
            let golden = text("price", label, &alloc::format!("wc_price({amount},USD)"));
            assert_eq!(format.price(value, &usd), golden, "{label} {amount} USD");
            checked += 2;
        }
        assert_eq!(
            format.sale_price(20.0, 15.0),
            text("price", label, "format_sale_price")
        );
        assert_eq!(
            format.price_range(10.0, 20.0),
            text("price", label, "format_price_range")
        );
        let symbol = symbols::symbol(&format.currency).unwrap();
        assert_eq!(symbol, text("price", label, "symbol"));
    }
    assert_eq!(checked, 100);
}

#[test]
fn decimals_format_as_woocommerce_does() {
    let mut checked = 0;
    for row in rows(GOLDEN).filter(|row| row[1] == "wc_format_decimal_trim") {
        let expected: String = serde_json::from_str(row[3]).unwrap();
        let got = format_decimal(row[2], 2).unwrap();
        let trimmed = if got.contains('.') {
            got.trim_end_matches('0').trim_end_matches('.').to_string()
        } else {
            got
        };
        assert_eq!(trimmed, expected, "{}", row[2]);
        checked += 1;
    }
    assert_eq!(checked, 7);
}

#[test]
fn numbers_format_like_php() {
    assert_eq!(number_format(0.0, 2, ".", ","), "0.00");
    assert_eq!(number_format(999.995, 2, ".", ","), "1,000.00");
    assert_eq!(number_format(1234567.891, 2, ",", "."), "1.234.567,89");
    assert_eq!(number_format(12.5, 0, ".", ","), "13");
    assert_eq!(number_format(0.5, 0, ".", ","), "1");
    assert_eq!(number_format(1.005, 2, ".", ""), "1.01");
    assert_eq!(number_format(123456.0, 1, ".", " "), "123 456.0");
    assert_eq!(number_format(f64::NAN, 2, ".", ","), "0.00");
    assert_eq!(number_format(7.0, 3, ".", ","), "7.000");
}

#[test]
fn strings_read_as_floats_like_php() {
    for (text, expected) in [
        ("", 0.0),
        ("abc", 0.0),
        ("12.5", 12.5),
        ("  7", 7.0),
        ("-3.2abc", -3.2),
        ("+4", 4.0),
        (".5", 0.5),
        ("5.", 5.0),
        (".", 0.0),
        ("-", 0.0),
        ("1e3", 1000.0),
        ("1E+2x", 100.0),
        ("2e-1", 0.2),
        ("2e", 2.0),
        ("2e+", 2.0),
    ] {
        assert_eq!(to_float(text), expected, "{text:?}");
    }
}

#[test]
fn decimal_strings_clean_up() {
    assert_eq!(format_decimal("", 2).unwrap(), "");
    assert_eq!(format_decimal("1,234.5", 2).unwrap(), "1234.50");
    assert_eq!(format_decimal("1.234.5", 2).unwrap(), "1234.50");
    assert_eq!(format_decimal("5.", 1).unwrap(), "5.0");
    assert_eq!(format_decimal("-3.2", 2).unwrap(), "-3.20");
    assert_eq!(format_decimal("-0.001", 2).unwrap(), "0.00");
    assert_eq!(format_decimal("abc", 0).unwrap(), "0");
}

#[test]
fn sale_text_escapes_entities_and_markup() {
    let format = Format {
        currency: "AED".into(),
        ..Format::default()
    };
    let sale = format.sale_price(2.0, 1.0);
    assert!(
        sale.contains("Original price was: &#x62f;.&#x625;2.00."),
        "{sale}"
    );
    assert!(symbols::symbol("BDT").is_some());
    assert!(symbols::symbol("ZZZ").is_none());
    let odd = Format {
        currency: "ZZZ".into(),
        ..Format::default()
    };
    assert!(odd.plain(1.0).contains("></span>1.00"));
    assert!(price::to_float("1") > 0.0);
}

#[test]
fn plain_prices_print_without_their_span() {
    let format = Format::default();
    let plain = Args {
        in_span: false,
        ..Args::default()
    };
    assert_eq!(format.price(-4.5, &plain), "-&#36;4.50");
    let hidden = Args {
        aria_hidden: true,
        ..Args::default()
    };
    assert!(
        format
            .price(1.0, &hidden)
            .starts_with("<span class=\"woocommerce-Price-amount amount\" aria-hidden=\"true\">")
    );
    let empty = Args {
        currency: Some(""),
        ..Args::default()
    };
    assert_eq!(format.price(1.0, &empty), format.plain(1.0));
}

#[test]
fn the_shops_format_is_read_from_its_options() {
    let host = Host::<Commerce>::new();
    assert_eq!(Format::read(), Ok(Format::default()));
    host.state(|state| {
        for (name, value) in [
            ("woocommerce_currency", Value::from("EUR")),
            ("woocommerce_currency_pos", Value::from("right")),
            ("woocommerce_price_thousand_sep", Value::from(".")),
            ("woocommerce_price_decimal_sep", Value::from("")),
            ("woocommerce_price_num_decimals", Value::Int(3)),
        ] {
            state.options.insert(name.into(), value);
        }
    });
    let format = Format::read().unwrap();
    assert_eq!(
        format,
        Format {
            currency: "EUR".into(),
            position: "right".into(),
            thousand: ".".into(),
            decimal: ".".into(),
            decimals: 3,
        }
    );
    host.state(|state| {
        state
            .options
            .insert("woocommerce_price_num_decimals".into(), Value::from(" -2 "));
    });
    assert_eq!(Format::read().unwrap().decimals, 2);
    host.state(|state| {
        state
            .options
            .insert("woocommerce_price_num_decimals".into(), Value::from("x"));
    });
    assert_eq!(Format::read().unwrap().decimals, 0);
}

struct Shop {
    kinds: Vec<(String, u64, Kind, Prices)>,
}

fn shop() -> Shop {
    let mut kinds = Vec::new();
    for row in rows(GOLDEN).filter(|row| row[0] == "product" && row[2] == "type") {
        let slug = row[1];
        let kind = Kind::from_slug(&text("product", slug, "type")).unwrap();
        let lookup = json("product", slug, "meta_lookup");
        let id = lookup["product_id"].as_str().unwrap().parse().unwrap();
        let prices = Prices {
            price: text("product", slug, "price"),
            regular: text("product", slug, "regular_price"),
            sale: text("product", slug, "sale_price"),
        };
        kinds.push((slug.to_string(), id, kind, prices));
    }
    Shop { kinds }
}

fn variation(id: u64) -> Prices {
    let data = rows(GOLDEN)
        .filter(|row| row[0] == "variation")
        .map(|row| serde_json::from_str::<Json>(row[3]).unwrap())
        .find(|data| data[0].as_u64() == Some(id))
        .unwrap();
    let at = |i: usize| data[i].as_str().unwrap().to_string();
    Prices {
        price: at(4),
        regular: at(5),
        sale: at(6),
    }
}

/// A moment between the ended sale and the scheduled one of the fixture.
const NOW: i64 = 1_797_000_000;

/// A sale date of the golden, `2037-03-01T00:00:00+00:00`, as Unix time.
fn sale_date(slug: &str, key: &str) -> Option<i64> {
    let text = json("product", slug, key);
    let date = text.as_str()?;
    let number = |from: usize, to: usize| date.get(from..to).unwrap().parse::<i64>().unwrap();
    let (year, month, day) = (number(0, 4), number(5, 7), number(8, 10));
    let shifted = if month <= 2 { year - 1 } else { year };
    let era_day =
        shifted.rem_euclid(400) * 365 + shifted.rem_euclid(400) / 4 - shifted.rem_euclid(400) / 100;
    let month_day = (153 * ((month + 9) % 12) + 2) / 5 + day - 1;
    let days = shifted.div_euclid(400) * 146_097 + era_day + month_day - 719_468;
    Some(days * 86_400 + number(11, 13) * 3600 + number(14, 16) * 60 + number(17, 19))
}

#[test]
fn price_html_matches_woocommerce_for_every_sample_product() {
    let shop = shop();
    assert_eq!(shop.kinds.len(), 28);
    let format = Format::default();
    let mut kinds = [0; 4];
    for (slug, _, kind, prices) in &shop.kinds {
        let children = json("product", slug, "children");
        let ids = children
            .as_array()
            .unwrap()
            .iter()
            .map(|id| id.as_u64().unwrap());
        let children = match kind {
            Kind::Variable => ids.map(|id| (id, variation(id))).collect(),
            Kind::Grouped => ids
                .filter_map(|id| {
                    shop.kinds
                        .iter()
                        .find(|known| known.1 == id)
                        .map(|known| (id, known.3.clone()))
                })
                .collect(),
            _ => Vec::new(),
        };
        let product = Product {
            kind: *kind,
            prices: prices.clone(),
            sale_from: sale_date(slug, "date_on_sale_from"),
            sale_to: sale_date(slug, "date_on_sale_to"),
            children,
        };
        let on_sale = json("product", slug, "is_on_sale").as_bool().unwrap();
        match kind {
            Kind::Variable => assert_eq!(product.variable_on_sale(2).unwrap(), on_sale, "{slug}"),
            Kind::Grouped => {}
            _ => assert_eq!(product.on_sale_at(NOW), on_sale, "{slug}"),
        }
        assert_eq!(
            product.price_html(&format, NOW).unwrap(),
            text("product", slug, "price_html"),
            "{slug}"
        );
        if *kind == Kind::Variable {
            let golden = raw("product", slug, "variation_prices");
            let list = |list: &[(u64, String)]| {
                let items: Vec<String> = list
                    .iter()
                    .map(|(id, price)| alloc::format!("\"{id}\":\"{price}\""))
                    .collect();
                alloc::format!("{{{}}}", items.join(","))
            };
            let prices = product.variation_prices(2).unwrap();
            let mine = alloc::format!(
                "{{\"price\":{},\"regular_price\":{},\"sale_price\":{}}}",
                list(&prices.price),
                list(&prices.regular),
                list(&prices.sale)
            );
            assert_eq!(mine, golden, "{slug}");
        }
        kinds[*kind as usize] += 1;
    }
    assert!(kinds.iter().all(|count| *count > 0), "{kinds:?}");
}

fn priced(kind: Kind, price: &str, regular: &str, sale: &str) -> Product {
    Product {
        kind,
        prices: Prices {
            price: price.into(),
            regular: regular.into(),
            sale: sale.into(),
        },
        sale_from: None,
        sale_to: None,
        children: Vec::new(),
    }
}

#[test]
fn a_sale_runs_inside_its_schedule() {
    let format = Format::default();
    let mut product = priced(Kind::Simple, "8", "10", "8");
    assert!(product.on_sale_at(5));
    product.sale_from = Some(100);
    assert!(!product.on_sale_at(99));
    assert!(product.on_sale_at(100));
    product.sale_to = Some(200);
    assert!(product.on_sale_at(200));
    assert!(!product.on_sale_at(201));
    assert!(product.price_html(&format, 150).unwrap().contains("<ins"));
    assert!(!product.price_html(&format, 300).unwrap().contains("<ins"));
    assert!(!priced(Kind::Simple, "10", "10", "10").on_sale_at(0));
    assert!(!priced(Kind::Simple, "10", "10", "").on_sale_at(0));
    assert_eq!(
        priced(Kind::External, "", "", "")
            .price_html(&format, 0)
            .unwrap(),
        ""
    );
}

#[test]
fn variable_and_grouped_products_without_prices_print_nothing() {
    let format = Format::default();
    assert_eq!(
        priced(Kind::Variable, "", "", "")
            .price_html(&format, 0)
            .unwrap(),
        ""
    );
    assert_eq!(
        priced(Kind::Grouped, "", "", "")
            .price_html(&format, 0)
            .unwrap(),
        ""
    );
    let mut product = priced(Kind::Variable, "", "", "");
    product.children = alloc::vec![(1, Prices::default())];
    assert_eq!(product.price_html(&format, NOW).unwrap(), "");
    assert!(!product.variable_on_sale(2).unwrap());
    product.kind = Kind::Grouped;
    assert_eq!(product.price_html(&format, NOW).unwrap(), "");
}

#[test]
fn equal_variation_prices_print_one_price_or_a_sale() {
    let format = Format::default();
    let mut product = priced(Kind::Variable, "", "", "");
    let child = |price: &str, regular: &str, sale: &str| Prices {
        price: price.into(),
        regular: regular.into(),
        sale: sale.into(),
    };
    product.children = alloc::vec![(1, child("5", "5", "")), (2, child("5", "5", ""))];
    assert_eq!(product.price_html(&format, NOW).unwrap(), format.plain(5.0));
    product.children = alloc::vec![(1, child("5", "9", "5")), (2, child("5", "9", "5"))];
    assert_eq!(
        product.price_html(&format, NOW).unwrap(),
        format.sale_price(9.0, 5.0)
    );
    product.children = alloc::vec![(1, child("5", "9", "7")), (2, child("5", "9", "5"))];
    assert_eq!(product.variation_prices(2).unwrap().sale.len(), 2);
    let mut one = product.clone();
    one.children.truncate(1);
    assert_eq!(one.price_html(&format, 0).unwrap(), format.plain(5.0));
}

#[test]
fn grouped_products_print_the_range_of_their_children() {
    let format = Format::default();
    let mut product = priced(Kind::Grouped, "", "", "");
    let child = |price: &str| Prices {
        price: price.into(),
        ..Prices::default()
    };
    product.children = alloc::vec![(1, child("9")), (2, child("")), (3, child("4"))];
    assert_eq!(
        product.price_html(&format, NOW).unwrap(),
        format.price_range(4.0, 9.0)
    );
    product.children = alloc::vec![(1, child("4")), (3, child("4"))];
    assert_eq!(product.price_html(&format, NOW).unwrap(), format.plain(4.0));
}

#[test]
fn products_read_their_prices_and_sale_dates_from_meta() {
    let host = Host::<Commerce>::new();
    host.state(|state| {
        for (key, value) in [
            ("_price", Value::from("8")),
            ("_regular_price", Value::Int(10)),
            ("_sale_price", Value::Float(8.5)),
            ("_sale_price_dates_from", Value::from("100")),
            ("_sale_price_dates_to", Value::from("0")),
        ] {
            state
                .meta
                .insert((ObjectKind::Post, 7, key.into()), alloc::vec![value]);
        }
    });
    let product = Product::read(7, Kind::Simple).unwrap();
    assert_eq!(
        product.prices,
        Prices {
            price: "8".into(),
            regular: "10".into(),
            sale: "8.5".into()
        }
    );
    assert_eq!((product.sale_from, product.sale_to), (Some(100), None));
    assert_eq!(
        Product::read(8, Kind::Grouped).unwrap().prices,
        Prices::default()
    );
    assert_eq!(Kind::from_slug("subscription"), None);
}

/// Every key `mine` sets holds in `golden`, a taxonomy's `query_var` of
/// `true` being its name.
fn holds(golden: &Json, mine: &Json, name: &str, path: &str) {
    match mine {
        Json::Object(map) => {
            for (key, value) in map {
                // With `labels`, WordPress takes `label` from `labels.name`.
                if key == "label" && map.contains_key("labels") {
                    continue;
                }
                let held = if key == "capabilities" { "cap" } else { key };
                let found = golden
                    .get(held)
                    .unwrap_or_else(|| panic!("{name}: no {path}{key}"));
                holds(found, value, name, &alloc::format!("{path}{key}."));
            }
        }
        Json::Bool(true) if path == "query_var." => assert_eq!(golden.as_str(), Some(name)),
        _ => assert_eq!(golden, mine, "{name}: {path}"),
    }
}

#[test]
fn the_post_types_hold_woocommerces_arguments() {
    let settings = Settings::default();
    for (name, mine) in [
        ("product", registration::product(&settings)),
        ("product_variation", registration::variation()),
    ] {
        let mut mine = mine;
        let supports = mine.as_object_mut().unwrap().remove("supports").unwrap();
        let golden = json("post_type", name, "args");
        holds(&golden, &mine, name, "");
        let listed = json("post_type", name, "supports");
        // WordPress adds `autosave` and puts `thumbnail` first.
        let sorted = |value: &Json| -> Vec<String> {
            let mut names: Vec<String> = value
                .as_array()
                .map(|list| {
                    list.iter()
                        .filter_map(Json::as_str)
                        .map(String::from)
                        .collect()
                })
                .unwrap_or_default();
            names.retain(|name| name != "autosave");
            names.sort();
            names
        };
        assert_eq!(sorted(&supports), sorted(&listed), "{name}");
    }
}

#[test]
fn the_taxonomies_hold_woocommerces_arguments() {
    let settings = Settings::default();
    let all = registration::taxonomies(&settings);
    assert_eq!(all.len(), 6);
    for (name, objects, mine) in &all {
        let golden = json("taxonomy", name, "args");
        holds(&golden, mine, name, "");
        let on: Vec<&str> = golden["object_type"]
            .as_array()
            .unwrap()
            .iter()
            .map(|o| o.as_str().unwrap())
            .collect();
        assert_eq!(on, *objects, "{name}");
    }
    let color = Attribute {
        name: "color".into(),
        label: "Color".into(),
        public: false,
    };
    let (name, objects, mine) = registration::attribute(&settings, &color);
    assert_eq!(
        (name.as_str(), objects),
        ("pa_color", alloc::vec!["product".to_string()])
    );
    holds(&json("taxonomy", "pa_color", "args"), &mine, "pa_color", "");
}

#[test]
fn a_public_attribute_has_its_archive() {
    let settings = Settings {
        attribute_slug: "attr".into(),
        ..Settings::default()
    };
    let public = Attribute {
        name: "size".into(),
        label: "Size".into(),
        public: true,
    };
    let (_, _, mine) = registration::attribute(&settings, &public);
    assert_eq!(mine["rewrite"]["slug"], "attr/size");
    assert_eq!(mine["public"], true);
    assert_eq!(
        mine["labels"]["back_to_items"],
        "&larr; Back to \"Size\" attributes"
    );
    let nameless = Attribute {
        name: String::new(),
        label: String::new(),
        public: true,
    };
    assert_eq!(
        registration::attribute(&settings, &nameless).2["rewrite"],
        false
    );
}

#[test]
fn the_archive_and_reviews_follow_the_site() {
    let mut settings = Settings::default();
    assert_eq!(registration::product(&settings)["has_archive"], "shop");
    assert_eq!(registration::product(&settings)["supports"][7], "comments");
    settings.shop_path = Some("store".into());
    settings.reviews = false;
    settings.product_slug = String::new();
    let args = registration::product(&settings);
    assert_eq!(args["has_archive"], "store");
    assert_eq!(args["rewrite"], false);
    assert_eq!(args["supports"].as_array().unwrap().len(), 7);
    settings.shop_path = None;
    assert_eq!(registration::product(&settings)["has_archive"], "shop");
    settings.theme_support = false;
    assert_eq!(registration::product(&settings)["has_archive"], false);
}

#[test]
fn the_settings_come_from_the_options_and_the_shop_page() {
    let host = Host::<Commerce>::new();
    assert_eq!(Settings::read().unwrap().shop_path, None);
    assert!(Settings::read().unwrap().reviews);
    host.state(|state| {
        state.options.insert(
            "woocommerce_permalinks".into(),
            Value::Json(
                r#"{"product_base":"shop-item/","category_base":"","tag_base":"t"}"#.into(),
            ),
        );
        state
            .options
            .insert("woocommerce_shop_page_id".into(), Value::from("12"));
        state
            .options
            .insert("woocommerce_enable_reviews".into(), Value::from("no"));
        state.options.insert(
            "current_theme_supports_woocommerce".into(),
            Value::from("yes"),
        );
        state.posts.push(Post {
            id: 0,
            name: "zero".into(),
            ..Post::default()
        });
        state.posts.push(Post {
            id: 12,
            name: "boutique".into(),
            ..Post::default()
        });
    });
    let settings = Settings::read().unwrap();
    assert_eq!(settings.product_slug, "shop-item");
    assert_eq!(settings.category_slug, "product-category");
    assert_eq!(settings.tag_slug, "t");
    assert_eq!(settings.attribute_slug, "");
    assert_eq!(settings.shop_path.as_deref(), Some("boutique"));
    assert!(!settings.reviews && settings.theme_support);
    host.state(|state| {
        state
            .options
            .insert("woocommerce_shop_page_id".into(), Value::Int(0));
    });
    assert_eq!(Settings::read().unwrap().shop_path, None);
    host.state(|state| {
        state
            .options
            .insert("woocommerce_permalinks".into(), Value::Json("[".into()));
    });
    assert_eq!(Settings::read().unwrap().product_slug, "product");
}

/// The component's `init`, as the host runs it.
struct Commerce;

impl Plugin for Commerce {
    fn init() -> Result<(), String> {
        crate::register().map_err(|error| alloc::format!("{error:?}"))
    }

    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(_callback: u32, _args: Vec<Value>) -> Result<Value, String> {
        Ok(Value::Null)
    }
}

struct Registers;

impl Plugin for Registers {
    fn init() -> Result<(), String> {
        let attribute = Attribute {
            name: "color".into(),
            label: "Color".into(),
            public: false,
        };
        registration::register(&Settings::default(), &[attribute])
            .map_err(|error| alloc::format!("{error:?}"))
    }

    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(_callback: u32, _args: Vec<Value>) -> Result<Value, String> {
        Ok(Value::Null)
    }
}

#[test]
fn registering_adds_the_taxonomies_then_the_post_types() {
    let host = Host::<Registers>::new();
    assert_eq!(host.init(), Ok(()));
    host.state(|state| {
        let taxonomies: Vec<&str> = state.taxonomies.iter().map(|t| t.0.as_str()).collect();
        assert_eq!(
            taxonomies,
            [
                "product_type",
                "product_visibility",
                "product_cat",
                "product_tag",
                "product_shipping_class",
                "pos_product_visibility",
                "pa_color"
            ]
        );
        let types: Vec<&str> = state.post_types.iter().map(|t| t.0.as_str()).collect();
        assert_eq!(types, ["product", "product_variation"]);
    });
}

#[test]
fn both_themes_record_the_same_registrations() {
    let strip = |text: &'static str| -> Vec<&'static str> {
        rows(text)
            .filter(|row| row[0] == "post_type" || row[0] == "taxonomy")
            .map(|row| row[3])
            .collect()
    };
    let rows = |text| strip(text).len();
    assert_eq!(rows(GOLDEN), rows(GOLDEN_TT5));
    assert_eq!(strip(GOLDEN), strip(GOLDEN_TT5));
}

#[test]
fn init_registers_the_catalogue() {
    let host = Host::<Commerce>::new();
    assert_eq!(host.init(), Ok(()));
    host.state(|state| {
        assert_eq!(state.post_types.len(), 2);
        assert_eq!(state.taxonomies.len(), 6);
    });
}

#[test]
fn text_is_escaped_as_woocommerce_prints_it() {
    assert_eq!(price::esc_html("a & b"), "a &amp; b");
    assert_eq!(price::esc_html("&nope here; &;"), "&amp;nope here; &amp;;");
    assert_eq!(
        price::esc_html("&#; &#x; &#x1F; &amp; &#36;1"),
        "&amp;#; &amp;#x; &#x1F; &amp; &#036;1"
    );
    assert_eq!(
        price::esc_html("<b class=\"x\">'"),
        "&lt;b class=&quot;x&quot;&gt;&#039;"
    );
    assert_eq!(price::esc_html("&#0036;"), "&#036;");
    assert_eq!(price::esc_html("&#0;"), "&#000;");
    assert_eq!(price::strip_tags("<p> <b>1</b>2 </p>"), "12");
    assert_eq!(price::strip_tags("a > b"), "a > b");
}

fn failing(call: &'static str) -> Host<Commerce> {
    let host = Host::<Commerce>::new();
    host.state(|state| state.fails.insert(call));
    host
}

#[test]
fn a_refused_read_is_reported() {
    let host = failing("options.get");
    assert!(Format::read().is_err());
    assert!(Settings::read().is_err());
    assert!(host.init().is_err());
    let host = failing("meta.get");
    assert!(Product::read(1, Kind::Simple).is_err());
    drop(host);
}

#[test]
fn a_refused_registration_is_reported() {
    for call in ["content.register-taxonomy", "content.register-post-type"] {
        let host = Host::<Registers>::new();
        host.state(|state| state.fails.insert(call));
        assert!(host.init().is_err(), "{call}");
    }
}

#[test]
fn an_option_that_is_not_a_scalar_counts_as_missing() {
    let host = Host::<Commerce>::new();
    host.state(|state| {
        state
            .options
            .insert("woocommerce_currency".into(), Value::Bool(true));
    });
    assert_eq!(Format::read().unwrap().currency, "USD");
}

#[test]
fn the_decimals_are_capped() {
    let digits = number_format(1.0, usize::MAX, ".", ",");
    assert_eq!(digits.len(), "1.".len() + 100);
}

#[test]
fn php_float_casts_read_the_numeric_prefix() {
    for (text, want) in [
        ("-5", -5.0),
        ("+.5", 0.5),
        ("-.5", -0.5),
        ("5.", 5.0),
        (".", 0.0),
        ("+", 0.0),
        (".e3", 0.0),
        ("1.2.3", 1.2),
        ("1.5e3", 1500.0),
        ("5.e3", 5000.0),
        ("1e+2", 100.0),
        ("1e-2", 0.01),
        ("1E2x", 100.0),
        ("1e", 1.0),
        ("1e+", 1.0),
        ("1e-x", 1.0),
        ("\t 7", 7.0),
        ("12abc", 12.0),
        ("abc", 0.0),
    ] {
        assert_eq!(to_float(text), want, "{text:?}");
    }
}

#[test]
fn decimals_keep_only_the_last_point() {
    for (text, want) in [
        ("1.5", "1.50"),
        ("15.", "15.00"),
        ("1.2.", "12.00"),
        ("1.2.3", "12.30"),
        (".", "0.00"),
        ("-0.001", "0.00"),
        ("-1.5", "-1.50"),
        ("-", "0.00"),
    ] {
        assert_eq!(format_decimal(text, 2).unwrap(), want, "{text:?}");
    }
}

#[test]
fn a_tag_in_the_text_is_cleaned_by_the_host() {
    let host = Host::<Commerce>::new();
    host.state(|state| {
        state.values.insert(
            "sanitize_text_field[Text(\"1<b>2\")]".into(),
            Value::Text("12".into()),
        );
        state
            .values
            .insert("sanitize_text_field".into(), Value::Text("99".into()));
    });
    // The keyed answer proves the text reached the host as it stands.
    assert_eq!(format_decimal("1<b>2", 2).unwrap(), "12.00");
    // Any other text with a `<` goes to the host too, which here says 99.
    assert_eq!(format_decimal("1<2", 2).unwrap(), "99.00");
    // A text without a `<` never reaches the host, so it keeps its digits.
    assert_eq!(format_decimal("1.5", 2).unwrap(), "1.50");
}

#[test]
fn a_host_refusal_reaches_the_price_html_caller() {
    let host = Host::<Commerce>::new();
    host.state(|state| state.fails.insert("context.get"));
    let format = Format::default();
    // The `<` sits in the price, the regular and the sale text in turn,
    // so each list the variation prices build fails on the host.
    for (price, regular, sale) in [("1<b>2", "3", ""), ("3", "1<b>2", ""), ("3", "9", "1<b>2")] {
        let mut product = priced(Kind::Variable, "", "", "");
        product.children = alloc::vec![(
            1,
            Prices {
                price: price.into(),
                regular: regular.into(),
                sale: sale.into(),
            },
        )];
        let case = alloc::format!("{price} {regular} {sale}");
        assert_eq!(
            product.price_html(&format, NOW).unwrap_err(),
            SdkError::Failed("context.get failed in the test host".into()),
            "{case}"
        );
        assert!(product.variable_on_sale(2).is_err(), "{case}");
        assert!(product.variation_prices(2).is_err(), "{case}");
    }
}
