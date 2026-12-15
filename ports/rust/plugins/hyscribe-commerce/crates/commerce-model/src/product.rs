// SPDX-License-Identifier: AGPL-3.0-or-later

//! A product's prices as `WC_Product` reads them from post meta, and the
//! price HTML each product type prints.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::SdkError;

use super::options;
use super::price::{Format, format_decimal, to_float};

/// A product's type, WooCommerce's `product_type` term.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Kind {
    /// `simple`.
    Simple,
    /// `variable`.
    Variable,
    /// `grouped`.
    Grouped,
    /// `external`.
    External,
}

impl Kind {
    /// The term's slug; none for a type of an extension.
    pub fn from_slug(slug: &str) -> Option<Kind> {
        Some(match slug {
            "simple" => Kind::Simple,
            "variable" => Kind::Variable,
            "grouped" => Kind::Grouped,
            "external" => Kind::External,
            _ => return None,
        })
    }
}

/// The three prices a product or a variation keeps: `_price`, `_regular_price`
/// and `_sale_price`, as the strings stored.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct Prices {
    /// `_price`, the active price.
    pub price: String,
    /// `_regular_price`.
    pub regular: String,
    /// `_sale_price`.
    pub sale: String,
}

/// A product: its type, prices, the sale's schedule and its children.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Product {
    /// The type.
    pub kind: Kind,
    /// The product's own prices.
    pub prices: Prices,
    /// `_sale_price_dates_from`, Unix time.
    pub sale_from: Option<i64>,
    /// `_sale_price_dates_to`, Unix time.
    pub sale_to: Option<i64>,
    /// A variable product's published variations, or a grouped product's
    /// visible children, in `menu_order` then ID order, each with its ID.
    pub children: Vec<(u64, Prices)>,
}

/// `get_variation_prices( true )`: each list is sorted by its price, ties
/// in the order of the children.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct VariationPrices {
    /// The active prices.
    pub price: Vec<(u64, String)>,
    /// The regular prices.
    pub regular: Vec<(u64, String)>,
    /// The sale prices.
    pub sale: Vec<(u64, String)>,
}

/// Whether variable prices read as a sale: the sale list moved off the
/// regular list and settled on the price list.
fn sold(prices: &VariationPrices) -> bool {
    prices.regular != prices.sale && prices.sale == prices.price
}

impl Product {
    /// A product of `kind` whose prices and sale schedule are read from the
    /// post meta of `id`; the children are the caller's.
    pub fn read(id: u64, kind: Kind) -> Result<Product, SdkError> {
        let mut meta = options::post_meta(
            id,
            &[
                "_price",
                "_regular_price",
                "_sale_price",
                "_sale_price_dates_from",
                "_sale_price_dates_to",
            ],
        )?
        .into_iter();
        let mut next = || meta.next().unwrap_or_default();
        let prices = Prices {
            price: next(),
            regular: next(),
            sale: next(),
        };
        let mut date = || next().parse().ok().filter(|time| *time > 0);
        Ok(Product {
            kind,
            prices,
            sale_from: date(),
            sale_to: date(),
            children: Vec::new(),
        })
    }

    /// `WC_Product::is_on_sale()` of a simple or external product at `now`.
    pub fn on_sale_at(&self, now: i64) -> bool {
        let Prices { regular, sale, .. } = &self.prices;
        !sale.is_empty()
            && to_float(regular) > to_float(sale)
            && self.sale_from.is_none_or(|from| from <= now)
            && self.sale_to.is_none_or(|to| to >= now)
    }

    /// `WC_Product_Variable::get_variation_prices( true )`, with no tax
    /// adjustment and the prices at the shop's decimals.
    /// A price text the host must clean can refuse, which comes back here.
    pub fn variation_prices(&self, decimals: usize) -> Result<VariationPrices, SdkError> {
        let mut prices = VariationPrices::default();
        for (id, child) in &self.children {
            if child.price.is_empty() {
                continue;
            }
            let at = |text: &str| format_decimal(text, decimals);
            let price = at(&child.price)?;
            let regular = at(&child.regular)?;
            let sale = at(&child.sale)?;
            let shown = if child.sale == child.regular || child.sale != child.price {
                regular.clone()
            } else {
                sale
            };
            prices.price.push((*id, price));
            prices.regular.push((*id, regular));
            prices.sale.push((*id, shown));
        }
        for list in [&mut prices.price, &mut prices.regular, &mut prices.sale] {
            list.sort_by(|a, b| to_float(&a.1).total_cmp(&to_float(&b.1)));
        }
        Ok(prices)
    }

    /// `WC_Product_Variable::is_on_sale()`.
    pub fn variable_on_sale(&self, decimals: usize) -> Result<bool, SdkError> {
        Ok(sold(&self.variation_prices(decimals)?))
    }

    /// `get_price_html()` at `now`.
    pub fn price_html(&self, format: &Format, now: i64) -> Result<String, SdkError> {
        match self.kind {
            Kind::Simple | Kind::External => Ok(self.simple_html(format, now)),
            Kind::Variable => self.variable_html(format),
            Kind::Grouped => Ok(self.grouped_html(format)),
        }
    }

    fn simple_html(&self, format: &Format, now: i64) -> String {
        let Prices { price, regular, .. } = &self.prices;
        if price.is_empty() {
            String::new()
        } else if self.on_sale_at(now) {
            format.sale_price(to_float(regular), to_float(price))
        } else {
            format.plain(to_float(price))
        }
    }

    fn variable_html(&self, format: &Format) -> Result<String, SdkError> {
        let prices = self.variation_prices(format.decimals)?;
        let end = |list: &[(u64, String)]| -> (String, String) {
            let text = |item: Option<&(u64, String)>| item.map(|item| item.1.clone());
            (
                text(list.first()).unwrap_or_default(),
                text(list.last()).unwrap_or_default(),
            )
        };
        let (min, max) = end(&prices.price);
        let (min_regular, max_regular) = end(&prices.regular);
        Ok(if prices.price.is_empty() {
            String::new()
        } else if min != max {
            format.price_range(to_float(&min), to_float(&max))
        } else if min_regular == max_regular && sold(&prices) {
            format.sale_price(to_float(&max_regular), to_float(&min))
        } else {
            format.plain(to_float(&min))
        })
    }

    fn grouped_html(&self, format: &Format) -> String {
        let mut amounts: Vec<f64> = self
            .children
            .iter()
            .filter(|(_, child)| !child.price.is_empty())
            .map(|(_, child)| to_float(&child.price).max(0.0))
            .collect();
        amounts.sort_by(f64::total_cmp);
        match (amounts.first(), amounts.last()) {
            (Some(min), Some(max)) if min != max => format.price_range(*min, *max),
            (Some(min), _) => format.plain(*min),
            _ => String::new(),
        }
    }
}
