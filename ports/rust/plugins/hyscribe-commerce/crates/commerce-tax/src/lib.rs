// SPDX-License-Identifier: AGPL-3.0-or-later

//! WooCommerce's tax calculation: `WC_Tax::calc_tax()` and its helpers over rates given as data.
//!
//! Every step is the `f64` operation PHP performs, in PHP's order, so results match PHP to the bit.
//! The filters WooCommerce applies on the way (`woocommerce_calc_tax`, `woocommerce_tax_round` and
//! the rest) are left to the caller.

/// The PHP rounding modes WooCommerce rounds tax with.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum RoundMode {
    /// `PHP_ROUND_HALF_UP`.
    HalfUp,
    /// `PHP_ROUND_HALF_DOWN`.
    HalfDown,
}

/// `NumberUtil::round()`: PHP's `round()` of a normalized value.
pub trait Round {
    /// Rounds `value` to `precision` decimal places in `mode`.
    fn round(&self, value: f64, precision: i32, mode: RoundMode) -> f64;
}

/// One rate of a rate set, as `WC_Tax::find_rates()` returns it under the key `id`.
#[derive(Clone, Copy, Debug, PartialEq)]
pub struct Rate {
    /// The rate's id, its key in PHP's array; ids in one set are distinct.
    pub id: u64,
    /// The percentage.
    pub rate: f64,
    /// Whether the rate compounds on the taxes before it.
    pub compound: bool,
}

/// Taxes by rate id, in PHP's array order.
pub type Taxes = Vec<(u64, f64)>;

/// The store settings tax depends on.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Settings {
    /// `wc_get_price_decimals()`, a setting above 255 being out of this port's range.
    pub price_decimals: u8,
    /// `woocommerce_prices_include_tax`, which sets `WC_TAX_ROUNDING_MODE`.
    pub prices_include_tax: bool,
    /// `woocommerce_tax_round_at_subtotal`.
    pub round_at_subtotal: bool,
}

/// Tax calculation under one store's settings.
pub struct Tax<R> {
    /// The store's settings.
    pub settings: Settings,
    /// PHP's rounding.
    pub round: R,
}

impl<R: Round> Tax<R> {
    /// `WC_Tax::calc_tax()`.
    pub fn calc_tax(&self, price: f64, rates: &[Rate], price_includes_tax: bool) -> Taxes {
        if price_includes_tax {
            self.calc_inclusive_tax(price, rates)
        } else {
            self.calc_exclusive_tax(price, rates)
        }
    }

    /// `WC_Tax::calc_shipping_tax()`, given what `woocommerce_shipping_prices_include_tax` answers.
    pub fn calc_shipping_tax(
        &self,
        price: f64,
        rates: &[Rate],
        shipping_prices_include_tax: bool,
    ) -> Taxes {
        self.calc_tax(price, rates, shipping_prices_include_tax)
    }

    /// `WC_Tax::calc_inclusive_tax()`: compound rates come off first, last to first.
    pub fn calc_inclusive_tax(&self, price: f64, rates: &[Rate]) -> Taxes {
        let mut taxes: Taxes = rates.iter().map(|rate| (rate.id, 0.0)).collect();
        let mut non_compound_price = price;
        for (rate, tax) in rates.iter().zip(taxes.iter_mut()).rev() {
            if rate.compound {
                let amount = non_compound_price - non_compound_price / (1.0 + rate.rate / 100.0);
                tax.1 += amount;
                non_compound_price -= amount;
            }
        }
        let regular_tax_rate =
            1.0 + sum(rates.iter().filter(|r| !r.compound).map(|r| r.rate)) / 100.0;
        for (rate, tax) in rates.iter().zip(taxes.iter_mut()) {
            if !rate.compound {
                let the_rate = (rate.rate / 100.0) / regular_tax_rate;
                let net_price = price - the_rate * non_compound_price;
                tax.1 += price - net_price;
            }
        }
        self.round_taxes(taxes)
    }

    /// `WC_Tax::calc_exclusive_tax()`: regular rates first, then each compound rate on the running total.
    pub fn calc_exclusive_tax(&self, price: f64, rates: &[Rate]) -> Taxes {
        let mut taxes: Taxes = rates
            .iter()
            .filter(|rate| !rate.compound)
            .map(|rate| (rate.id, price * (rate.rate / 100.0)))
            .collect();
        for rate in rates.iter().filter(|rate| rate.compound) {
            let price_inc_tax = price + get_tax_total(&taxes);
            taxes.push((rate.id, price_inc_tax * (rate.rate / 100.0)));
        }
        self.round_taxes(taxes)
    }

    /// `wc_round_tax_total()`: `precision` defaults to the price decimals.
    pub fn round_tax_total(&self, value: f64, precision: Option<i32>) -> f64 {
        let precision = precision.unwrap_or_else(|| decimals(self.settings));
        let mode = if self.settings.prices_include_tax {
            RoundMode::HalfDown
        } else {
            RoundMode::HalfUp
        };
        self.round.round(value, precision, mode)
    }

    /// A line's total tax as order items set it: summed, rounded per rate unless at subtotal.
    pub fn line_tax_total(&self, taxes: &Taxes) -> f64 {
        if self.settings.round_at_subtotal {
            get_tax_total(taxes)
        } else {
            sum(taxes.iter().map(|tax| self.round_tax_total(tax.1, None)))
        }
    }

    /// `WC_Tax::round()` over each tax.
    fn round_taxes(&self, mut taxes: Taxes) -> Taxes {
        let precision = rounding_precision(self.settings);
        for tax in &mut taxes {
            tax.1 = self.round.round(tax.1, precision, RoundMode::HalfUp);
        }
        taxes
    }
}

/// `WC_Tax::get_tax_total()`.
pub fn get_tax_total(taxes: &Taxes) -> f64 {
    sum(taxes.iter().map(|tax| tax.1))
}

/// PHP's `array_sum()` of floats: left to right from zero.
fn sum(values: impl Iterator<Item = f64>) -> f64 {
    values.fold(0.0, |total, value| total + value)
}

fn decimals(settings: Settings) -> i32 {
    i32::from(settings.price_decimals)
}

/// `wc_get_rounding_precision()`: two places past the price decimals, at least `WC_ROUNDING_PRECISION`.
fn rounding_precision(settings: Settings) -> i32 {
    (decimals(settings) + 2).max(6)
}

#[cfg(test)]
mod tests;
