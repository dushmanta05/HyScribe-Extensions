// SPDX-License-Identifier: AGPL-3.0-or-later

//! The store's price settings, `wc_format_decimal()`, `wc_price()` and the
//! functions that localize a number.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::currencies;
use crate::php;
use crate::precision::rounding_precision;
use crate::scalar::Scalar;

/// `get_woocommerce_price_format()`: where the symbol goes.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum PriceFormat {
    /// `left`, and any position WooCommerce does not know: `%1$s%2$s`.
    Left,
    /// `right`: `%2$s%1$s`.
    Right,
    /// `left_space`: `%1$s&nbsp;%2$s`.
    LeftSpace,
    /// `right_space`: `%2$s&nbsp;%1$s`.
    RightSpace,
}

impl PriceFormat {
    /// The format for the option `woocommerce_currency_pos`.
    pub fn from_position(position: Option<&str>) -> PriceFormat {
        match position {
            Some("right") => PriceFormat::Right,
            Some("left_space") => PriceFormat::LeftSpace,
            Some("right_space") => PriceFormat::RightSpace,
            _ => PriceFormat::Left,
        }
    }

    /// The format string, as filters of `woocommerce_price_format` see it.
    pub fn as_str(self) -> &'static str {
        match self {
            PriceFormat::Left => "%1$s%2$s",
            PriceFormat::Right => "%2$s%1$s",
            PriceFormat::LeftSpace => "%1$s&nbsp;%2$s",
            PriceFormat::RightSpace => "%2$s&nbsp;%1$s",
        }
    }

    fn apply(self, symbol: &str, amount: &str) -> String {
        match self {
            PriceFormat::Left => format!("{symbol}{amount}"),
            PriceFormat::Right => format!("{amount}{symbol}"),
            PriceFormat::LeftSpace => format!("{symbol}&nbsp;{amount}"),
            PriceFormat::RightSpace => format!("{amount}&nbsp;{symbol}"),
        }
    }
}

/// The store's price options as WooCommerce reads them, before filters.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct PriceSettings {
    /// `get_woocommerce_currency()`.
    pub currency: String,
    /// `wc_get_price_decimals()`.
    pub decimals: u32,
    /// `wc_get_price_decimal_separator()`.
    pub decimal_separator: String,
    /// `wc_get_price_thousand_separator()`.
    pub thousand_separator: String,
    /// `get_woocommerce_price_format()`.
    pub format: PriceFormat,
}

impl PriceSettings {
    /// The settings from the options `woocommerce_currency`,
    /// `woocommerce_currency_pos`, `woocommerce_price_num_decimals`,
    /// `woocommerce_price_decimal_sep` and `woocommerce_price_thousand_sep`,
    /// `None` where an option is missing.
    pub fn from_options(
        currency: Option<&str>,
        position: Option<&str>,
        decimals: Option<&str>,
        decimal_separator: Option<&str>,
        thousand_separator: Option<&str>,
    ) -> PriceSettings {
        PriceSettings {
            currency: currency.unwrap_or_default().to_string(),
            decimals: price_decimals(decimals),
            decimal_separator: match decimal_separator {
                None | Some("" | "0") => ".".to_string(),
                Some(separator) => php::stripslashes(separator),
            },
            thousand_separator: php::stripslashes(thousand_separator.unwrap_or_default()),
            format: PriceFormat::from_position(position),
        }
    }
}

/// `absint( get_option( 'woocommerce_price_num_decimals', 2 ) )`. PHP could
/// not format with more decimals than a `u32` holds, so larger ones are capped.
fn price_decimals(option: Option<&str>) -> u32 {
    option.map_or(2, |text| {
        u32::try_from(php::to_int(text).unsigned_abs()).unwrap_or(u32::MAX)
    })
}

/// The `$dp` argument of `wc_format_decimal()`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Places {
    /// `false`: no rounding.
    Unrounded,
    /// `''`: the store's price decimals.
    Store,
    /// A number of places, after `intval()`.
    Fixed(i64),
}

/// `wc_format_decimal( $number, $dp, $trim_zeros )`.
///
/// `clean` is `wc_clean()`, that is `sanitize_text_field()`, which the
/// original runs over every number that is not a float; `None` from it
/// gives `None`.
pub fn format_decimal(
    number: &Scalar,
    places: Places,
    trim_zeros: bool,
    settings: &PriceSettings,
    clean: &mut dyn FnMut(&str) -> Option<String>,
) -> Option<String> {
    let separators = [settings.decimal_separator.as_str(), "."];
    let rounded = |value: f64, places: i64| php::number_format(value, places, ".", "");
    let fixed = match places {
        Places::Unrounded => None,
        Places::Store => Some(i64::from(settings.decimals)),
        Places::Fixed(places) => Some(places),
    };
    let mut trim = trim_zeros;
    let text = match *number {
        Scalar::Null | Scalar::Str("") => return Some(String::new()),
        Scalar::Float(value) => match fixed {
            Some(places) => rounded(value, places),
            None => {
                trim = true;
                let precision = rounding_precision(settings.decimals).unsigned_abs();
                php::str_replace(&separators, ".", &php::sprintf_f(value, precision))
            }
        },
        _ => {
            let text = php::str_replace(&separators, ".", &number.to_php_string());
            let digits = numeric_characters(&clean(&text)?);
            match fixed {
                Some(places) => rounded(php::to_float(&digits), places),
                None => digits,
            }
        }
    };
    Some(if trim && text.contains('.') {
        text.trim_end_matches('0').trim_end_matches('.').to_string()
    } else {
        text
    })
}

/// `preg_replace( '/\.(?![^.]+$)|[^0-9.-]/', '', $text )`: digits and minus
/// signs, and the last point when something follows it.
fn numeric_characters(text: &str) -> String {
    let bytes = text.as_bytes();
    let last_point = bytes.iter().rposition(|b| *b == b'.');
    let kept = bytes.iter().enumerate().filter(|(i, b)| match **b {
        b'0'..=b'9' | b'-' => true,
        b'.' => Some(*i) == last_point && *i + 1 < bytes.len(),
        _ => false,
    });
    php::ascii(kept.map(|(_, b)| *b).collect())
}

/// `sanitize_text_field()` of text without `<`, which needs no tag
/// stripping, or `None`; the filter `sanitize_text_field` is the caller's.
pub fn clean_without_tags(text: &str) -> Option<String> {
    if text.contains('<') {
        return None;
    }
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        if !matches!(c, '\r' | '\n' | '\t' | ' ') {
            out.push(c);
        } else if !out.ends_with(' ') {
            out.push(' ');
        }
    }
    let mut out = php::trim(&out).to_string();
    let mut found = false;
    // Each pass takes three bytes or more away.
    while let Some(octet) = first_octet(&out)
        .and_then(|at| out.get(at..))
        .and_then(|rest| rest.get(..3))
    {
        out = out.replace(octet, "");
        found = true;
    }
    if found {
        let mut spaced = String::with_capacity(out.len());
        for c in out.chars() {
            if c != ' ' || !spaced.ends_with(' ') {
                spaced.push(c);
            }
        }
        out = php::trim(&spaced).to_string();
    }
    Some(out)
}

/// Where the first match of `/%[a-f0-9]{2}/i` starts.
fn first_octet(text: &str) -> Option<usize> {
    text.as_bytes()
        .windows(3)
        .position(|w| matches!(w, [b'%', a, b] if a.is_ascii_hexdigit() && b.is_ascii_hexdigit()))
}

/// `wc_trim_zeros( $price )`: the decimal separator and the zeros after it
/// taken off the end.
pub fn trim_zeros(price: &Scalar, settings: &PriceSettings) -> String {
    let text = price.to_php_string();
    let separator = settings.decimal_separator.as_bytes();
    let bytes = text.as_bytes();
    // `$` also matches before a final newline.
    let ends =
        |at: usize| at == bytes.len() || (at + 1 == bytes.len() && bytes.get(at) == Some(&b'\n'));
    let found = (0..bytes.len()).find_map(|start| {
        let zeros_from = start + separator.len();
        if !bytes
            .get(start..)
            .is_some_and(|rest| rest.starts_with(separator))
        {
            return None;
        }
        let zeros = bytes
            .iter()
            .skip(zeros_from)
            .take_while(|b| **b == b'0')
            .count();
        let end = zeros_from + zeros;
        (zeros > 0 && ends(end)).then_some((start, end))
    });
    match found {
        Some((start, end)) => {
            let mut out: Vec<u8> = bytes.get(..start).unwrap_or_default().to_vec();
            out.extend_from_slice(bytes.get(end..).unwrap_or_default());
            String::from_utf8(out).unwrap_or_default()
        }
        None => text.into_owned(),
    }
}

/// `wc_format_localized_price( $value )`.
pub fn format_localized_price(value: &Scalar, settings: &PriceSettings) -> String {
    value
        .to_php_string()
        .replace('.', &settings.decimal_separator)
}

/// `wc_format_localized_decimal( $value )`.
pub fn format_localized_decimal(value: &Scalar, settings: &PriceSettings) -> String {
    let decimal = match settings.decimal_separator.as_str() {
        "" | "0" => ".",
        separator => separator,
    };
    value.to_php_string().replace('.', decimal)
}

/// `get_woocommerce_currency_symbol( $currency )`: the store's currency's
/// where none is given.
pub fn currency_symbol(currency: &str, settings: &PriceSettings) -> &'static str {
    currencies::symbol(match currency {
        "" | "0" => &settings.currency,
        currency => currency,
    })
}

/// The arguments of `wc_price()`, after `wp_parse_args()` over its defaults.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct PriceArgs<'a> {
    /// `currency`: a falsy one means the store's.
    pub currency: &'a str,
    /// `decimal_separator`.
    pub decimal_separator: &'a str,
    /// `thousand_separator`.
    pub thousand_separator: &'a str,
    /// `decimals`.
    pub decimals: i64,
    /// `price_format`.
    pub format: PriceFormat,
    /// `in_span`.
    pub in_span: bool,
    /// `aria-hidden`.
    pub aria_hidden: bool,
    /// `WC()->countries->ex_tax_or_vat()` where `ex_tax_label` is set and
    /// taxes are on.
    pub tax_label: Option<&'a str>,
}

impl<'a> PriceArgs<'a> {
    /// `wc_price()`'s defaults.
    pub fn new(settings: &'a PriceSettings) -> PriceArgs<'a> {
        PriceArgs {
            currency: "",
            decimal_separator: &settings.decimal_separator,
            thousand_separator: &settings.thousand_separator,
            decimals: i64::from(settings.decimals),
            format: settings.format,
            in_span: true,
            aria_hidden: false,
            tax_label: None,
        }
    }
}

/// `wc_price( $price, $args )`, with `trim_zeros` what the filter
/// `woocommerce_price_trim_zeros` answered.
pub fn price(
    price: &Scalar,
    args: &PriceArgs,
    settings: &PriceSettings,
    trim_zeros: bool,
) -> String {
    let value = price.to_f64();
    let negative = value < 0.0;
    let amount = if negative { -value } else { value };
    let mut amount = php::number_format(
        amount,
        args.decimals,
        args.decimal_separator,
        args.thousand_separator,
    );
    if trim_zeros && args.decimals > 0 {
        amount = self::trim_zeros(&Scalar::Str(&amount), settings);
    }
    let symbol = currency_symbol(args.currency, settings);
    let sign = if negative { "-" } else { "" };
    let mut out = if args.in_span {
        let symbol = format!(
            r#"<span class="woocommerce-Price-currencySymbol" translate="no" dir="auto">{symbol}</span>"#
        );
        let aria = if args.aria_hidden {
            r#" aria-hidden="true""#
        } else {
            ""
        };
        let formatted = args.format.apply(&symbol, &amount);
        format!(
            r#"<span class="woocommerce-Price-amount amount"{aria}><bdi>{sign}{formatted}</bdi></span>"#
        )
    } else {
        format!("{sign}{}", args.format.apply(symbol, &amount))
    };
    if let Some(label) = args.tax_label {
        out.push_str(&format!(
            r#" <small class="woocommerce-Price-taxLabel tax_label">{label}</small>"#
        ));
    }
    out
}
