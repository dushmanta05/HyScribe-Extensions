// SPDX-License-Identifier: AGPL-3.0-or-later

//! Prices and rate sets through `calc_tax()`: the ids come back in PHP's order, exclusive taxes are
//! price times rate, and taking inclusive taxes off then adding them back returns the same taxes.

#![no_main]

use commerce_tax::{Rate, Round, RoundMode, Settings, Tax, Taxes, get_tax_total};
use libfuzzer_sys::fuzz_target;

struct Unrounded;

impl Round for Unrounded {
    fn round(&self, value: f64, _: i32, _: RoundMode) -> f64 {
        value
    }
}

fn close(a: f64, b: f64, scale: f64) -> bool {
    (a - b).abs() <= 1e-9 * scale.max(1.0)
}

fn ids(taxes: &Taxes) -> Vec<u64> {
    taxes.iter().map(|tax| tax.0).collect()
}

fuzz_target!(|input: (i64, u8, Vec<(u32, bool)>)| {
    let (cents, decimals, raw_rates) = input;
    let price = (cents % 1_000_000_000_000_000) as f64 / 100.0;
    let rates: Vec<Rate> = raw_rates
        .iter()
        .take(6)
        .zip(1..)
        .map(|(&(rate, compound), id)| Rate {
            id,
            rate: f64::from(rate % 10_000_000) / 10_000.0,
            compound,
        })
        .collect();
    let settings = Settings {
        price_decimals: decimals,
        prices_include_tax: false,
        round_at_subtotal: false,
    };
    let tax = Tax {
        settings,
        round: Unrounded,
    };

    let inclusive = tax.calc_tax(price, &rates, true);
    let exclusive = tax.calc_tax(price, &rates, false);
    assert_eq!(
        ids(&inclusive),
        rates.iter().map(|r| r.id).collect::<Vec<_>>()
    );
    let regular_first: Vec<u64> = rates
        .iter()
        .filter(|r| !r.compound)
        .chain(rates.iter().filter(|r| r.compound))
        .map(|r| r.id)
        .collect();
    assert_eq!(ids(&exclusive), regular_first);
    for (rate, (_, value)) in rates.iter().filter(|r| !r.compound).zip(&exclusive) {
        assert_eq!(value.to_bits(), (price * (rate.rate / 100.0)).to_bits());
    }
    for (_, value) in inclusive.iter().chain(&exclusive) {
        assert!(
            value.is_finite()
                && (price == 0.0 || value.signum() == price.signum() || *value == 0.0)
        );
    }

    let net = price - get_tax_total(&inclusive);
    for (id, back) in tax.calc_tax(net, &rates, false) {
        let value = inclusive
            .iter()
            .find(|tax| tax.0 == id)
            .map_or(f64::NAN, |tax| tax.1);
        assert!(
            close(back, value, price.abs().max(value.abs())),
            "{price} {rates:?}"
        );
    }
    assert_eq!(
        tax.line_tax_total(&exclusive).to_bits(),
        get_tax_total(&exclusive).to_bits()
    );
});
