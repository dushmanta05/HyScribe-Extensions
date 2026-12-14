// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP corpus of `reference/golden.sh`: 100,000 calculations by WooCommerce 11.3.2 on PHP 8.4.

use super::{Rate, Round, RoundMode, Settings, Tax, Taxes, get_tax_total};

/// No rounding at all, as PHP with `woocommerce_tax_round` handing back its input.
struct Unrounded;

impl Round for Unrounded {
    fn round(&self, value: f64, _: i32, _: RoundMode) -> f64 {
        value
    }
}

struct Case<'a> {
    line: &'a str,
    settings: Settings,
    call: &'a str,
    price: f64,
    rates: Vec<Rate>,
    raw: Taxes,
    taxes: Taxes,
    total: f64,
    line_at_subtotal: f64,
}

fn number(text: &str) -> f64 {
    text.parse()
        .unwrap_or_else(|_| panic!("not a number: {text}"))
}

fn taxes(text: &str) -> Taxes {
    text.split_terminator(' ')
        .map(|pair| {
            let (id, value) = pair.split_once(':').expect("id:value");
            (id.parse().expect("id"), number(value))
        })
        .collect()
}

fn corpus() -> Vec<Case<'static>> {
    include_str!("../tests/golden/calc.tsv")
        .lines()
        .map(|line| {
            let field: Vec<&str> = line.split('\t').collect();
            let rates = field[4]
                .split_terminator(' ')
                .map(|rate| {
                    let part: Vec<&str> = rate.split(':').collect();
                    Rate {
                        id: part[0].parse().expect("id"),
                        rate: number(part[1]),
                        compound: part[2] == "c",
                    }
                })
                .collect();
            Case {
                line,
                settings: Settings {
                    price_decimals: field[1].parse().expect("decimals"),
                    prices_include_tax: field[0] == "yes",
                    round_at_subtotal: true,
                },
                call: field[2],
                price: number(field[3]),
                rates,
                raw: taxes(field[5]),
                taxes: taxes(field[6]),
                total: number(field[7]),
                line_at_subtotal: number(field[8]),
            }
        })
        .collect()
}

fn calc<R: Round>(tax: &Tax<R>, case: &Case) -> Taxes {
    match case.call {
        "i" => tax.calc_tax(case.price, &case.rates, true),
        "e" => tax.calc_tax(case.price, &case.rates, false),
        "s" => tax.calc_shipping_tax(case.price, &case.rates, false),
        _ => tax.calc_shipping_tax(case.price, &case.rates, true),
    }
}

fn bits(taxes: &Taxes) -> Vec<(u64, u64)> {
    taxes
        .iter()
        .map(|(id, value)| (*id, value.to_bits()))
        .collect()
}

fn check(name: &str, failures: Vec<&str>) {
    assert!(
        failures.is_empty(),
        "{name}: {} of 100000 cases differ from PHP, first:\n{}",
        failures.len(),
        failures
            .iter()
            .take(5)
            .copied()
            .collect::<Vec<_>>()
            .join("\n")
    );
}

#[test]
fn corpus_is_whole() {
    let corpus = corpus();
    assert_eq!(corpus.len(), 100_000);
    for call in ["i", "e", "s", "S"] {
        assert!(corpus.iter().filter(|case| case.call == call).count() > 20_000);
    }
}

#[test]
fn taxes_before_rounding_match_php_to_the_bit() {
    let corpus = corpus();
    let failures = corpus
        .iter()
        .filter(|case| {
            let tax = Tax {
                settings: case.settings,
                round: Unrounded,
            };
            bits(&calc(&tax, case)) != bits(&case.raw)
        })
        .map(|case| case.line)
        .collect();
    check("unrounded taxes", failures);
}

#[test]
fn totals_of_rounded_taxes_match_php_to_the_bit() {
    let corpus = corpus();
    let failures = corpus
        .iter()
        .filter(|case| {
            let tax = Tax {
                settings: case.settings,
                round: Unrounded,
            };
            get_tax_total(&case.taxes).to_bits() != case.total.to_bits()
                || tax.line_tax_total(&case.taxes).to_bits() != case.line_at_subtotal.to_bits()
        })
        .map(|case| case.line)
        .collect();
    check("tax totals", failures);
}

/// Answers with the precision and mode it was asked for: ten times the precision, plus one for half down.
struct Asked;

impl Round for Asked {
    fn round(&self, _: f64, precision: i32, mode: RoundMode) -> f64 {
        f64::from(precision * 10)
            + if mode == RoundMode::HalfDown {
                1.0
            } else {
                0.0
            }
    }
}

fn asked(price_decimals: u8, prices_include_tax: bool, round_at_subtotal: bool) -> Tax<Asked> {
    Tax {
        settings: Settings {
            price_decimals,
            prices_include_tax,
            round_at_subtotal,
        },
        round: Asked,
    }
}

#[test]
fn taxes_round_half_up_at_the_rounding_precision() {
    let rates = [
        Rate {
            id: 4,
            rate: 20.0,
            compound: false,
        },
        Rate {
            id: 2,
            rate: 5.0,
            compound: true,
        },
    ];
    for (decimals, precision) in [(0, 60.0), (2, 60.0), (4, 60.0), (5, 70.0), (8, 100.0)] {
        for include in [false, true] {
            let taxes = asked(decimals, true, false).calc_tax(10.0, &rates, include);
            assert_eq!(taxes.len(), 2);
            assert!(
                taxes.iter().all(|tax| tax.1 == precision),
                "{decimals} {taxes:?}"
            );
        }
    }
}

#[test]
fn tax_totals_round_at_the_price_decimals_in_the_tax_rounding_mode() {
    assert_eq!(asked(3, false, false).round_tax_total(1.0, None), 30.0);
    assert_eq!(asked(3, true, false).round_tax_total(1.0, None), 31.0);
    assert_eq!(asked(3, true, false).round_tax_total(1.0, Some(1)), 11.0);
    let taxes = vec![(1, 0.5), (2, 0.25)];
    assert_eq!(asked(2, true, false).line_tax_total(&taxes), 42.0);
    assert_eq!(asked(2, true, true).line_tax_total(&taxes), 0.75);
    assert_eq!(get_tax_total(&Vec::new()).to_bits(), 0.0_f64.to_bits());
}
