// SPDX-License-Identifier: AGPL-3.0-or-later

//! The goldens of reference/golden.php: WooCommerce 11.3.2's money functions
//! in PHP 8.4 over seeded corpora, case for case.

#![allow(
    clippy::unwrap_used,
    clippy::expect_used,
    clippy::panic,
    clippy::indexing_slicing
)]

mod corpus;
mod properties;

use commerce_money::{
    Num, Places, PriceArgs, PriceFormat, PriceSettings, RoundMode, Scalar, currencies, php,
    rounding_precision,
};
use corpus::{
    CODES, Corpus, Golden, NUMBERS, PIECES, SEPARATORS, TAGS, V, answer, answers, tree_value,
};

fn mode(g: &mut Corpus) -> (i64, RoundMode) {
    let n = 1 + g.below(4);
    let mode = [
        RoundMode::HalfUp,
        RoundMode::HalfDown,
        RoundMode::HalfEven,
        RoundMode::HalfOdd,
    ][n - 1];
    (n as i64, mode)
}

fn decimals(g: &mut Corpus) -> u32 {
    (match g.below(10) {
        0..7 => g.below(5),
        7 => g.below(9),
        8 => 9 + g.below(14),
        _ => 23 + g.below(28),
    }) as u32
}

#[test]
fn round() {
    Golden::check("round", |g, _| {
        let (value, places) = if g.below(10) < 6 {
            let mut places = g.below(9) as i64;
            let value = g.half(places as usize);
            if g.below(4) == 0 {
                places = g.places();
            }
            (value, places)
        } else {
            (g.float(), g.places())
        };
        let (n, mode) = mode(g);
        let rounded = php::round(value, places, mode);
        (
            vec![V::Float(value), V::Int(places), V::Int(n)],
            answer(V::Float(rounded)),
        )
    });
}

#[test]
fn number_util_round() {
    Golden::check("number_util_round", |g, _| {
        let value = g.mixed();
        let places = g.places();
        let (n, mode) = mode(g);
        let rounded = commerce_money::round(&value.scalar(), places, mode);
        (
            vec![value, V::Int(places), V::Int(n)],
            answer(V::Float(rounded)),
        )
    });
}

#[test]
fn floor_and_ceil() {
    Golden::check("floor", |g, _| {
        let value = g.mixed();
        let floor = commerce_money::floor(&value.scalar());
        (vec![value], answer(V::Float(floor)))
    });
    Golden::check("ceil", |g, _| {
        let value = g.mixed();
        let ceil = commerce_money::ceil(&value.scalar());
        (vec![value], answer(V::Float(ceil)))
    });
}

#[test]
fn normalize() {
    Golden::check("normalize", |g, _| {
        let value = g.mixed();
        let normal = commerce_money::normalize(&value.scalar()).map_or(V::Int(0), V::from);
        (vec![value], answer(normal))
    });
}

#[test]
fn number_format() {
    Golden::check("number_format", |g, _| {
        let value = if g.below(5) == 0 {
            g.int() as f64
        } else {
            g.float()
        };
        let decimals = match g.below(10) {
            0..6 => g.below(9) as i64,
            6 => g.below(61) as i64 - 30,
            7 => 300 + g.below(40) as i64,
            8 => g.pick(&[-2147483649, i64::MIN, -2147483648, -400, -19, -20, -21]),
            _ => g.below(25) as i64,
        };
        let point = g.pick(SEPARATORS);
        let thousands = g.pick(SEPARATORS);
        let text = php::number_format(value, decimals, point, thousands);
        (
            vec![
                V::Float(value),
                V::Int(decimals),
                V::from(point),
                V::from(thousands),
            ],
            answer(V::from(text.as_str())),
        )
    });
}

#[test]
fn sprintf() {
    Golden::check("sprintf", |g, _| {
        let value = g.float();
        let precision = g.below(70);
        let text = php::sprintf_f(value, precision as u64);
        (
            vec![V::Float(value), V::Int(precision as i64)],
            answer(V::from(text.as_str())),
        )
    });
}

#[test]
fn strval() {
    Golden::check("strval", |g, _| {
        let value = g.float();
        (
            vec![V::Float(value)],
            answer(V::from(php::float_to_string(value).as_str())),
        )
    });
}

#[test]
fn numbers() {
    Golden::check("numbers", |g, _| {
        let text = g.junk(NUMBERS);
        let out = answers(&[
            V::Bool(php::is_numeric(&text)),
            V::Float(php::to_float(&text)),
            V::Int(php::to_int(&text)),
        ]);
        (vec![V::Str(text)], out)
    });
}

#[test]
fn add_number_precision() {
    Golden::check("add_number_precision", |g, _| {
        let decimals = decimals(g);
        let value = if g.below(20) == 0 {
            None
        } else {
            Some(g.float())
        };
        let round = g.below(2) == 1;
        let added = commerce_money::add_number_precision(value, round, decimals);
        let args = vec![
            value.map_or(V::Null, V::Float),
            V::Bool(round),
            V::Int(i64::from(decimals)),
        ];
        (args, answer(V::Float(added)))
    });
}

#[test]
fn cent_precision() {
    Golden::check("cent_precision", |g, i| {
        let decimals = if i < 400 {
            i as u32
        } else {
            g.pick(&[1000, 2147483647, 4294967295])
        };
        let power = commerce_money::add_number_precision(Some(1.0), false, decimals);
        (vec![V::Int(i64::from(decimals))], answer(V::Float(power)))
    });
}

fn removed(result: Result<V, commerce_money::TypeError>) -> String {
    result.map_or_else(|_| "E:TypeError".to_string(), answer)
}

#[test]
fn remove_number_precision() {
    Golden::check("remove_number_precision", |g, _| {
        let value = g.mixed();
        let decimals = decimals(g);
        let result =
            commerce_money::remove_number_precision(&value.scalar(), decimals).map(V::from);
        (vec![value, V::Int(i64::from(decimals))], removed(result))
    });
}

#[test]
fn number_precision_deep() {
    Golden::check("add_number_precision_deep", |g, _| {
        let tree = g.tree(3);
        let round = g.below(2) == 1;
        let decimals = decimals(g);
        let added = commerce_money::add_number_precision_deep(&tree.tree(), round, decimals);
        (
            vec![tree, V::Bool(round), V::Int(i64::from(decimals))],
            answer(tree_value(&added)),
        )
    });
    Golden::check("remove_number_precision_deep", |g, _| {
        let tree = g.tree(3);
        let decimals = decimals(g);
        let result = commerce_money::remove_number_precision_deep(&tree.tree(), decimals);
        (
            vec![tree, V::Int(i64::from(decimals))],
            removed(result.map(|t| tree_value(&t))),
        )
    });
}

fn price_number(g: &mut Corpus) -> V {
    match g.below(10) {
        0..3 => V::Float(g.float()),
        3 => V::Int(g.int()),
        4..6 => V::Str(g.numeric_text()),
        6..8 => V::Str(g.junk(PIECES)),
        8 => {
            let point = g.pick(&[",", "٫", ".", " "]);
            let text = g.decimal();
            V::Str(g.signed(text).replace('.', point))
        }
        _ => g.mixed(),
    }
}

/// A case of `wc_format_decimal()`, with `clean` as `wc_clean()`.
fn format_decimal_case(
    g: &mut Corpus,
    number: V,
    clean: &mut dyn FnMut(&str) -> Option<String>,
) -> (Vec<V>, String) {
    let (places, places_arg) = match g.below(10) {
        0..4 => (Places::Unrounded, V::Bool(false)),
        4 => (Places::Store, V::from("")),
        5..9 => {
            let n = g.below(7) as i64;
            (Places::Fixed(n), V::Int(n))
        }
        _ => {
            let n = g.below(41) as i64 - 20;
            (Places::Fixed(n), V::Int(n))
        }
    };
    let trim = g.below(2) == 1;
    let point = g.option(SEPARATORS);
    let decimals = g.decimals_option(false);
    let settings = PriceSettings::from_options(None, None, decimals.opt(), point.opt(), None);
    let text =
        commerce_money::format_decimal(&number.scalar(), places, trim, &settings, clean).unwrap();
    (
        vec![number, places_arg, V::Bool(trim), point, decimals],
        answer(V::Str(text)),
    )
}

#[test]
fn format_decimal() {
    Golden::check("format_decimal", |g, _| {
        let number = price_number(g);
        // Every number of this corpus is free of tags.
        format_decimal_case(g, number, &mut |text| {
            Some(commerce_money::clean_without_tags(text).unwrap())
        })
    });
}

#[test]
fn format_decimal_with_tags() {
    let golden = Golden::load("format_decimal_tags");
    let mut pieces = PIECES.to_vec();
    pieces.extend_from_slice(TAGS);
    golden.check_with("format_decimal_tags", |g, i| {
        let number = V::Str(g.junk(&pieces));
        format_decimal_case(g, number, &mut |text| {
            let (given, cleaned) = &golden.cleaned[&i];
            assert_eq!(text, given, "case {i}: wc_clean() given");
            Some(cleaned.clone())
        })
    });
}

#[test]
fn clean_matches_sanitize_text_field() {
    let golden = Golden::load("format_decimal_tags");
    let mut checked = 0;
    for (given, cleaned) in golden.cleaned.values() {
        if let Some(out) = commerce_money::clean_without_tags(given) {
            assert_eq!(&out, cleaned, "sanitize_text_field({given:?})");
            checked += 1;
        }
    }
    assert!(checked > 1000, "{checked} texts without tags");
}

#[test]
fn round_tax_total() {
    Golden::check("round_tax_total", |g, _| {
        let value = g.mixed();
        let precision = if g.below(4) == 0 {
            None
        } else {
            Some(g.places())
        };
        let inclusive = g.below(2) == 1;
        let decimals = g.decimals_option(true);
        let settings = PriceSettings::from_options(None, None, decimals.opt(), None, None);
        let mode = commerce_money::tax_rounding_mode(inclusive);
        let rounded =
            commerce_money::round_tax_total(&value.scalar(), precision, settings.decimals, mode);
        let args = vec![
            value,
            precision.map_or(V::Null, V::Int),
            V::Bool(inclusive),
            decimals,
        ];
        (args, answer(V::Float(rounded)))
    });
}

#[test]
fn round_discount() {
    Golden::check("round_discount", |g, _| {
        let value = g.mixed();
        let precision = g.places();
        let rounded = commerce_money::round_discount(&value.scalar(), precision);
        (vec![value, V::Int(precision)], answer(V::Float(rounded)))
    });
}

const POSITIONS: &[&str] = &[
    "left",
    "right",
    "left_space",
    "right_space",
    "LEFT",
    " left",
    "",
    "0",
    "right_space ",
];

fn settings_case(g: &mut Corpus, large: bool) -> Vec<V> {
    let currency = g.option(CODES);
    let position = g.option(POSITIONS);
    let decimals = g.decimals_option(large);
    let point = g.option(SEPARATORS);
    let thousands = g.option(SEPARATORS);
    vec![currency, position, decimals, point, thousands]
}

fn settings_of(args: &[V]) -> PriceSettings {
    PriceSettings::from_options(
        args[0].opt(),
        args[1].opt(),
        args[2].opt(),
        args[3].opt(),
        args[4].opt(),
    )
}

#[test]
fn settings() {
    Golden::check("settings", |g, _| {
        let args = settings_case(g, true);
        let s = settings_of(&args);
        let out = answers(&[
            V::Int(i64::from(s.decimals)),
            V::from(s.decimal_separator.as_str()),
            V::from(s.thousand_separator.as_str()),
            V::from(s.format.as_str()),
            V::Int(rounding_precision(s.decimals)),
        ]);
        (args, out)
    });
}

#[test]
fn price() {
    const FORMATS: [PriceFormat; 4] = [
        PriceFormat::Left,
        PriceFormat::Right,
        PriceFormat::LeftSpace,
        PriceFormat::RightSpace,
    ];
    Golden::check("price", |g, _| {
        let mut args = settings_case(g, false);
        let settings = settings_of(&args);
        let trim = g.below(2) == 1;
        let mut price_args = PriceArgs::new(&settings);
        let mut given = Vec::new();
        if g.below(3) == 0 {
            price_args.decimals = g.below(10) as i64 - 3;
            given.push((V::from("decimals"), V::Int(price_args.decimals)));
        }
        if g.below(3) == 0 {
            price_args.decimal_separator = g.pick(SEPARATORS);
            given.push((
                V::from("decimal_separator"),
                V::from(price_args.decimal_separator),
            ));
        }
        if g.below(3) == 0 {
            price_args.thousand_separator = g.pick(SEPARATORS);
            given.push((
                V::from("thousand_separator"),
                V::from(price_args.thousand_separator),
            ));
        }
        if g.below(3) == 0 {
            price_args.currency = g.pick(CODES);
            given.push((V::from("currency"), V::from(price_args.currency)));
        }
        if g.below(3) == 0 {
            price_args.format = g.pick(&FORMATS);
            given.push((V::from("price_format"), V::from(price_args.format.as_str())));
        }
        if g.below(3) == 0 {
            price_args.in_span = g.below(2) == 1;
            given.push((V::from("in_span"), V::Bool(price_args.in_span)));
        }
        if g.below(3) == 0 {
            price_args.aria_hidden = g.below(2) == 1;
            given.push((V::from("aria-hidden"), V::Bool(price_args.aria_hidden)));
        }
        if g.below(3) == 0 {
            // Taxes are off in the golden, so the label never shows.
            given.push((V::from("ex_tax_label"), V::Bool(g.below(2) == 1)));
        }
        let price = g.mixed();
        let html = commerce_money::price(&price.scalar(), &price_args, &settings, trim);
        args.extend([V::Bool(trim), V::Arr(given), price]);
        (args, answer(V::Str(html)))
    });
}

#[test]
fn trim_zeros() {
    Golden::check("trim_zeros", |g, _| {
        let price = if g.below(4) < 2 {
            g.mixed()
        } else {
            let digits = g.below(6);
            let mut text = g.digits(1 + digits) + g.pick(SEPARATORS);
            let zeros = g.below(4);
            text += &"0".repeat(zeros);
            text += g.pick(&["", "", "\n", "5", "0\n"]);
            V::Str(text)
        };
        let point = g.option(SEPARATORS);
        let settings = PriceSettings::from_options(None, None, None, point.opt(), None);
        let text = commerce_money::trim_zeros(&price.scalar(), &settings);
        (vec![price, point], answer(V::Str(text)))
    });
}

#[test]
fn localized() {
    Golden::check("localized", |g, _| {
        let value = g.mixed();
        let point = g.option(SEPARATORS);
        let settings = PriceSettings::from_options(None, None, None, point.opt(), None);
        let out = answers(&[
            V::Str(commerce_money::format_localized_price(
                &value.scalar(),
                &settings,
            )),
            V::Str(commerce_money::format_localized_decimal(
                &value.scalar(),
                &settings,
            )),
        ]);
        (vec![value, point], out)
    });
}

#[test]
fn currency_symbol() {
    let codes: Vec<&str> = currencies::SYMBOLS.iter().map(|(code, _)| *code).collect();
    Golden::check("currency_symbol", |g, _| {
        let currency = if g.below(2) == 1 {
            g.pick(&codes)
        } else {
            g.pick(CODES)
        };
        let store = g.option(CODES);
        let settings = PriceSettings::from_options(store.opt(), None, None, None, None);
        let symbol = commerce_money::currency_symbol(currency, &settings);
        (vec![V::from(currency), store], answer(V::from(symbol)))
    });
}

#[test]
fn currency_tables() {
    let path = format!("{}/tests/golden/currencies.tsv", env!("CARGO_MANIFEST_DIR"));
    let mut names = Vec::new();
    let mut symbols = Vec::new();
    for line in std::fs::read_to_string(path).unwrap().lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        let row = (corpus::unesc(fields[1]), corpus::unesc(fields[2]));
        if fields[0] == "C" {
            names.push(row)
        } else {
            symbols.push(row)
        }
    }
    let table = |rows: &[(&str, &str)]| {
        rows.iter()
            .map(|(a, b)| (a.to_string(), b.to_string()))
            .collect::<Vec<_>>()
    };
    assert_eq!(table(currencies::CURRENCIES), names);
    assert_eq!(table(currencies::SYMBOLS), symbols);
}

#[test]
fn settings_defaults() {
    let settings = PriceSettings::from_options(None, None, None, None, None);
    let args = PriceArgs::new(&settings);
    assert_eq!(
        (
            settings.decimals,
            settings.decimal_separator.as_str(),
            args.format,
            args.in_span
        ),
        (2, ".", PriceFormat::Left, true)
    );
    let mut args = PriceArgs::new(&settings);
    args.tax_label = Some("(ex. VAT)");
    let html = commerce_money::price(&Scalar::Float(1.5), &args, &settings, false);
    assert!(
        html.ends_with(
            r#"</span> <small class="woocommerce-Price-taxLabel tax_label">(ex. VAT)</small>"#
        ),
        "{html}"
    );
}

#[test]
fn text_helpers_at_their_edges() {
    // Text with a tag needs the host's sanitize_text_field().
    assert_eq!(commerce_money::clean_without_tags("1<b>"), None);
    assert_eq!(php::stripslashes(r"a\0b\\c\"), "a\0b\\c");
}

#[test]
fn edges_the_corpus_does_not_reach() {
    // round() gives the value back where rounding away overflows.
    assert_eq!(php::round(f64::MAX, -293, RoundMode::HalfUp), f64::MAX);
    // stripslashes() can leave a separator of "0" or "", which
    // wc_format_localized_decimal() treats as empty.
    for stored in [r"0\", r"\"] {
        let settings = PriceSettings::from_options(None, None, None, Some(stored), None);
        let value = Scalar::Float(1.5);
        assert_eq!(
            commerce_money::format_localized_decimal(&value, &settings),
            "1.5"
        );
    }
    let settings = PriceSettings::from_options(None, None, None, None, None);
    let failed = commerce_money::format_decimal(
        &Scalar::Str("1"),
        Places::Unrounded,
        false,
        &settings,
        &mut |_| None,
    );
    assert_eq!(failed, None);
    // PHP 8.4 reads the one 19-digit string at the int range's end as an int.
    let min = Scalar::Str("-9223372036854775808");
    assert_eq!(
        commerce_money::remove_number_precision(&min, 0).ok(),
        Some(Num::Int(i64::MIN))
    );
}
