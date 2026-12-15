// SPDX-License-Identifier: AGPL-3.0-or-later

//! Round trips over the seeded corpus: a price formatted, localized or not,
//! and read back is the rounded value.

use crate::corpus::Corpus;
use commerce_money::{Places, PriceSettings, RoundMode, Scalar, php};

fn finite(g: &mut Corpus) -> f64 {
    loop {
        let value = g.float();
        if value.is_finite() && value.abs() < 1e15 {
            return value;
        }
    }
}

#[test]
fn formatted_prices_read_back_as_the_rounded_value() {
    let mut g = Corpus::new(101);
    for _ in 0..200_000 {
        let value = finite(&mut g);
        let places = g.below(9) as i64;
        let text = php::number_format(value, places, ".", "");
        let read: f64 = text.parse().unwrap();
        let rounded = php::round(value, places, RoundMode::HalfUp);
        assert_eq!(read, rounded, "{value:e} to {places} places: {text}");
    }
}

#[test]
fn localized_prices_read_back_through_format_decimal() {
    let mut g = Corpus::new(102);
    for _ in 0..100_000 {
        let value = finite(&mut g);
        let places = g.below(7) as i64;
        let point = g.pick(&[",", "٫", "."]);
        let thousands = g.pick(&["", ".", " ", "'", "&nbsp;"]);
        // A dot between thousands reads as a point where no decimals follow.
        let thousands = if thousands == point || (thousands == "." && places == 0) {
            ""
        } else {
            thousands
        };
        let settings = PriceSettings::from_options(None, None, None, Some(point), Some(thousands));
        let local = php::number_format(value, places, point, thousands);
        let read = commerce_money::format_decimal(
            &Scalar::Str(&local),
            Places::Unrounded,
            false,
            &settings,
            &mut commerce_money::clean_without_tags,
        );
        assert_eq!(
            read.unwrap(),
            php::number_format(value, places, ".", ""),
            "{value:e} as {local}"
        );
    }
}
