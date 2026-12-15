// SPDX-License-Identifier: AGPL-3.0-or-later

//! Prices as `wc_price()` and its helpers print them, over the shop's
//! currency options. Taxes are not applied: the amounts print as given.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{SdkError, wp};

use super::options;

use super::symbols;

/// The options `wc_price()` reads: currency, its position, separators and decimals.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Format {
    /// `woocommerce_currency`.
    pub currency: String,
    /// `woocommerce_currency_pos`.
    pub position: String,
    /// `woocommerce_price_thousand_sep`.
    pub thousand: String,
    /// `woocommerce_price_decimal_sep`, a point when empty.
    pub decimal: String,
    /// `woocommerce_price_num_decimals`.
    pub decimals: usize,
}

impl Default for Format {
    /// What a new install writes.
    fn default() -> Format {
        Format {
            currency: "USD".into(),
            position: "left".into(),
            thousand: ",".into(),
            decimal: ".".into(),
            decimals: 2,
        }
    }
}

/// `wc_price()`'s arguments that the shop does not fix through options.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Args<'a> {
    /// The currency to print; the shop's when none.
    pub currency: Option<&'a str>,
    /// Wrap the price in its `span`.
    pub in_span: bool,
    /// Add `aria-hidden` to the span.
    pub aria_hidden: bool,
}

impl Default for Args<'_> {
    fn default() -> Self {
        Args {
            currency: None,
            in_span: true,
            aria_hidden: false,
        }
    }
}

impl Format {
    /// The shop's options, a new install's values where one is missing.
    pub fn read() -> Result<Format, SdkError> {
        let standard = Format::default();
        let mut read = options::texts(&[
            "woocommerce_currency",
            "woocommerce_currency_pos",
            "woocommerce_price_thousand_sep",
            "woocommerce_price_decimal_sep",
            "woocommerce_price_num_decimals",
        ])?
        .into_iter();
        let mut next = |fallback: &str| read.next().flatten().unwrap_or_else(|| fallback.into());
        let currency = next(&standard.currency);
        let position = next(&standard.position);
        let thousand = next(&standard.thousand);
        let decimal = next(&standard.decimal);
        let decimals = next("2");
        Ok(Format {
            currency,
            position,
            thousand,
            decimal: if decimal.is_empty() {
                ".".into()
            } else {
                decimal
            },
            decimals: decimals.trim().trim_start_matches('-').parse().unwrap_or(0),
        })
    }

    /// `get_woocommerce_price_format()` with the symbol and the number put in.
    fn place(&self, symbol: &str, number: &str) -> String {
        match self.position.as_str() {
            "right" => format!("{number}{symbol}"),
            "left_space" => format!("{symbol}&nbsp;{number}"),
            "right_space" => format!("{number}&nbsp;{symbol}"),
            _ => format!("{symbol}{number}"),
        }
    }

    /// `wc_price( $amount, $args )`.
    pub fn price(&self, amount: f64, args: &Args<'_>) -> String {
        let negative = amount < 0.0;
        let number = number_format(amount.abs(), self.decimals, &self.decimal, &self.thousand);
        let code = args.currency.filter(|code| !code.is_empty());
        let symbol = symbols::symbol(code.unwrap_or(&self.currency)).unwrap_or("");
        let sign = if negative { "-" } else { "" };
        if args.in_span {
            let symbol = format!(
                "<span class=\"woocommerce-Price-currencySymbol\" translate=\"no\" dir=\"auto\">{symbol}</span>"
            );
            let hidden = if args.aria_hidden {
                " aria-hidden=\"true\""
            } else {
                ""
            };
            format!(
                "<span class=\"woocommerce-Price-amount amount\"{hidden}><bdi>{sign}{}</bdi></span>",
                self.place(&symbol, &number)
            )
        } else {
            format!("{sign}{}", self.place(symbol, &number))
        }
    }

    /// `wc_price( $amount )`.
    pub fn plain(&self, amount: f64) -> String {
        self.price(amount, &Args::default())
    }

    /// `wc_format_sale_price( $regular, $sale )` of two amounts.
    pub fn sale_price(&self, regular: f64, sale: f64) -> String {
        let regular = self.plain(regular);
        let sale = self.plain(sale);
        format!(
            "<del aria-hidden=\"true\">{regular}</del> <span class=\"screen-reader-text\">Original price was: {}.</span><ins aria-hidden=\"true\">{sale}</ins><span class=\"screen-reader-text\">Current price is: {}.</span>",
            esc_html(&strip_tags(&regular)),
            esc_html(&strip_tags(&sale)),
        )
    }

    /// `wc_format_price_range( $from, $to )` of two amounts.
    pub fn price_range(&self, from: f64, to: f64) -> String {
        let hidden = Args {
            aria_hidden: true,
            ..Args::default()
        };
        format!(
            "{} <span aria-hidden=\"true\">&ndash;</span> {}<span class=\"screen-reader-text\">Price range: {} through {}</span>",
            self.price(from, &hidden),
            self.price(to, &hidden),
            strip_tags(&self.plain(from)),
            strip_tags(&self.plain(to)),
        )
    }
}

/// `wp_strip_all_tags()` of the markup prices use: its tags removed.
pub(super) fn strip_tags(html: &str) -> String {
    let mut text = String::new();
    let mut inside = false;
    for c in html.chars() {
        match (c, inside) {
            ('<', _) => inside = true,
            ('>', true) => inside = false,
            (c, false) => text.push(c),
            _ => {}
        }
    }
    text.trim().into()
}

/// `esc_html()` of a price's text: its numeric entities widened to three
/// digits as `wp_kses_normalize_entities()` does, and `<`, `>`, `"`, `'`
/// and a bare `&` escaped.
pub(super) fn esc_html(text: &str) -> String {
    let mut out = String::new();
    let mut rest = text;
    while let Some(at) = rest.find('&') {
        out.push_str(&escape_markup(rest.get(..at).unwrap_or("")));
        let tail = rest.get(at..).unwrap_or("");
        let entity = tail
            .find(';')
            .and_then(|end| tail.get(..=end))
            .filter(|entity| is_entity(entity));
        match entity {
            Some(entity) => {
                out.push_str(&widen(entity));
                rest = tail.get(entity.len()..).unwrap_or("");
            }
            None => {
                out.push_str("&amp;");
                rest = tail.get(1..).unwrap_or("");
            }
        }
    }
    out.push_str(&escape_markup(rest));
    out
}

fn escape_markup(text: &str) -> String {
    text.replace('<', "&lt;")
        .replace('>', "&gt;")
        .replace('"', "&quot;")
        .replace('\'', "&#039;")
}

/// `&name;`, `&#123;` or `&#x1f;`.
fn is_entity(text: &str) -> bool {
    let body = text
        .strip_prefix('&')
        .and_then(|rest| rest.strip_suffix(';'))
        .unwrap_or("");
    let (digits, valid): (&str, fn(char) -> bool) = match body.strip_prefix("#x") {
        Some(hex) => (hex, |c| c.is_ascii_hexdigit()),
        None => match body.strip_prefix('#') {
            Some(dec) => (dec, |c| c.is_ascii_digit()),
            None => (body, |c| c.is_ascii_alphanumeric()),
        },
    };
    !digits.is_empty() && digits.chars().all(valid)
}

/// A decimal numeric entity padded to three digits.
fn widen(entity: &str) -> String {
    let number = entity
        .strip_prefix("&#")
        .and_then(|rest| rest.strip_suffix(';'))
        .filter(|digits| digits.chars().all(|c| c.is_ascii_digit()));
    match number {
        Some(digits) => format!("&#{:0>3};", digits.trim_start_matches('0')),
        None => entity.into(),
    }
}

/// PHP's `(float)` of a string: its numeric prefix, none giving 0.
pub fn to_float(text: &str) -> f64 {
    let text = text.trim_start_matches([' ', '\t', '\n', '\r', '\x0b', '\x0c']);
    let bytes = text.as_bytes();
    let at = |i: usize| bytes.get(i).copied();
    let run = |from: usize| {
        bytes
            .iter()
            .skip(from)
            .take_while(|c| c.is_ascii_digit())
            .count()
    };
    let sign = usize::from(matches!(at(0), Some(b'+' | b'-')));
    let whole = run(sign);
    let mut end = sign + whole;
    let fraction = if at(end) == Some(b'.') {
        run(end + 1)
    } else {
        0
    };
    if whole + fraction == 0 {
        return 0.0;
    }
    if at(end) == Some(b'.') {
        end += 1 + fraction;
    }
    if matches!(at(end), Some(b'e' | b'E')) {
        let exponent_sign = usize::from(matches!(at(end + 1), Some(b'+' | b'-')));
        let exponent = run(end + 1 + exponent_sign);
        if exponent > 0 {
            end += 1 + exponent_sign + exponent;
        }
    }
    text.get(..end)
        .and_then(|number| number.parse().ok())
        .unwrap_or(0.0)
}

/// More decimals than any currency has; a hostile option cannot make the digits many.
const MAX_DECIMALS: usize = 100;

/// `number_format( $value, $decimals, $point, $separator )` for a finite
/// value: rounded half away from zero on its shortest decimal form.
pub fn number_format(value: f64, decimals: usize, point: &str, separator: &str) -> String {
    let decimals = decimals.min(MAX_DECIMALS);
    let shown = format!("{}", if value.is_finite() { value.abs() } else { 0.0 });
    let (whole, fraction) = shown.split_once('.').unwrap_or((&shown, ""));
    let mut digits: Vec<u8> = whole
        .bytes()
        .chain(
            fraction
                .bytes()
                .chain(core::iter::repeat(b'0'))
                .take(decimals),
        )
        .map(|c| c - b'0')
        .collect();
    let round_up = fraction
        .as_bytes()
        .get(decimals)
        .is_some_and(|next| *next >= b'5');
    let mut carry = round_up;
    for digit in digits.iter_mut().rev() {
        if !carry {
            break;
        }
        carry = *digit == 9;
        *digit = if carry { 0 } else { *digit + 1 };
    }
    if carry {
        digits.insert(0, 1);
    }
    let whole_len = digits.len() - decimals;
    let text: String = digits.iter().map(|d| char::from(b'0' + d)).collect();
    let (whole, fraction) = text.split_at(whole_len);
    let mut grouped = String::new();
    for (i, c) in whole.chars().enumerate() {
        if i > 0 && (whole_len - i).is_multiple_of(3) {
            grouped.push_str(separator);
        }
        grouped.push(c);
    }
    if decimals == 0 {
        grouped
    } else {
        format!("{grouped}{point}{fraction}")
    }
}

/// The options `wc_format_decimal()` runs on here: a point for the decimal
/// separator, the one price texts are stored with.
fn money_settings() -> commerce_money::PriceSettings {
    commerce_money::PriceSettings::from_options(None, None, None, None, None)
}

/// `wc_clean()` of a price text: `commerce-money`'s `sanitize_text_field()`
/// of text that holds no `<`, and the host's `sanitize_text_field()` of the
/// text itself where one does, the way `helpers.rs` cleans for `wc_clean()`.
/// A refusal by the host is left in `refused` for the caller to take up.
fn clean(text: &str, refused: &mut Option<SdkError>) -> Option<String> {
    if let Some(cleaned) = commerce_money::clean_without_tags(text) {
        return Some(cleaned);
    }
    match wp::sanitize_text_field(text) {
        Ok(cleaned) => Some(cleaned),
        Err(error) => {
            *refused = Some(error);
            None
        }
    }
}

/// `wc_format_decimal( $number, $decimals )` of a string, the decimal
/// separator being a point: what a stored price becomes at `$decimals`.
/// A text with a `<` in it is cleaned by the host's
/// `sanitize_text_field()` first; a refusal by that host comes back as an
/// error, never as an empty or wrong price.
pub fn format_decimal(number: &str, decimals: usize) -> Result<String, SdkError> {
    let places = i64::try_from(decimals.min(MAX_DECIMALS)).unwrap_or(i64::MAX);
    let mut refused: Option<SdkError> = None;
    let formatted = commerce_money::format_decimal(
        &commerce_money::Scalar::Str(number),
        commerce_money::Places::Fixed(places),
        false,
        &money_settings(),
        &mut |text| clean(text, &mut refused),
    );
    match refused {
        Some(error) => Err(error),
        None => Ok(formatted.unwrap_or_default()),
    }
}
