// SPDX-License-Identifier: AGPL-3.0-or-later

//! The JSON a WooCommerce object crosses a hook as, so another extension
//! reads what a PHP plugin would: `wp_json_encode( $object->get_data() )`
//! (`WC_Data::__toString()`) for products, orders, customers and coupons,
//! and `wp_json_encode( $cart )`, its public properties, for `WC_Cart`.

use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::fmt::Write;

use hyscribe_sdk::Value;

/// A PHP value as `wp_json_encode()` writes it.
#[derive(Clone, Debug, PartialEq)]
pub enum Json {
    /// `null`.
    Null,
    /// A `bool`.
    Bool(bool),
    /// An `int`.
    Int(i64),
    /// A `float`.
    Float(f64),
    /// A `string`.
    Text(String),
    /// An array with the keys 0, 1, 2 and on.
    List(Vec<Json>),
    /// An array with other keys, or an object, in order.
    Map(Vec<(String, Json)>),
}

impl Json {
    /// A `WC_DateTime` as `json_encode()` writes a `DateTime`: `local` is
    /// `Y-m-d H:i:s` in `zone`, an offset such as `+05:30` or a zone's name.
    pub fn date(local: &str, zone: &str) -> Json {
        let kind = if zone.starts_with(['+', '-']) { 1 } else { 3 };
        Json::Map(Vec::from([
            (
                "date".to_string(),
                Json::Text(alloc::format!("{local}.000000")),
            ),
            ("timezone_type".to_string(), Json::Int(kind)),
            ("timezone".to_string(), Json::Text(zone.to_string())),
        ]))
    }

    /// The JSON text, as `wp_json_encode()` with its default flags writes it.
    pub fn encode(&self) -> String {
        let mut out = String::new();
        self.write(&mut out);
        out
    }

    fn write(&self, out: &mut String) {
        match self {
            Json::Null => out.push_str("null"),
            Json::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
            Json::Int(n) => drop(write!(out, "{n}")),
            Json::Float(f) => float(*f, out),
            Json::Text(text) => string(text, out),
            Json::List(items) => {
                out.push('[');
                for (n, item) in items.iter().enumerate() {
                    if n > 0 {
                        out.push(',');
                    }
                    item.write(out);
                }
                out.push(']');
            }
            Json::Map(entries) => {
                // PHP writes an empty array, or one keyed 0, 1, 2 in order, as a list.
                let list = entries
                    .iter()
                    .enumerate()
                    .all(|(n, (key, _))| *key == n.to_string());
                out.push(if list { '[' } else { '{' });
                for (n, (key, value)) in entries.iter().enumerate() {
                    if n > 0 {
                        out.push(',');
                    }
                    if !list {
                        string(key, out);
                        out.push(':');
                    }
                    value.write(out);
                }
                out.push(if list { ']' } else { '}' });
            }
        }
    }
}

/// A string as PHP escapes it: `/`, and everything past ASCII as UTF-16.
fn string(text: &str, out: &mut String) {
    out.push('"');
    for c in text.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '/' => out.push_str("\\/"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if !(' '..='\u{7f}').contains(&c) => {
                for unit in c.encode_utf16(&mut [0; 2]) {
                    let _ = write!(out, "\\u{unit:04x}");
                }
            }
            c => out.push(c),
        }
    }
    out.push('"');
}

/// A float as PHP's `serialize_precision` of -1 writes it (`php_gcvt()`):
/// the shortest digits that read back, in exponent form below 0.0001 or past
/// 17 digits. Infinity and NaN, which PHP refuses, write 0 as its partial
/// output does.
fn float(f: f64, out: &mut String) {
    if !f.is_finite() {
        out.push('0');
        return;
    }
    let scientific = alloc::format!("{f:e}");
    let (mantissa, exponent) = scientific.split_once('e').unwrap_or((&scientific, "0"));
    let (sign, mantissa) = match mantissa.strip_prefix('-') {
        Some(rest) => ("-", rest),
        None => ("", mantissa),
    };
    let digits: String = mantissa.chars().filter(char::is_ascii_digit).collect();
    let point = exponent.parse::<i32>().unwrap_or(0) + 1;
    out.push_str(sign);
    if !(-3..=17).contains(&point) {
        let (first, rest) = digits.split_at(1);
        let rest = if rest.is_empty() { "0" } else { rest };
        let exp = point - 1;
        let _ = write!(
            out,
            "{first}.{rest}e{}{}",
            if exp < 0 { '-' } else { '+' },
            exp.abs()
        );
    } else if point <= 0 {
        out.push_str("0.");
        for _ in point..0 {
            out.push('0');
        }
        out.push_str(&digits);
    } else {
        let whole = point.unsigned_abs() as usize;
        let (int, frac) = digits.split_at(whole.min(digits.len()));
        out.push_str(int);
        for _ in digits.len()..whole {
            out.push('0');
        }
        if !frac.is_empty() {
            out.push('.');
            out.push_str(frac);
        }
    }
}

/// The objects that cross hooks, by the class whose shape they take.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Kind {
    /// `WC_Product_Simple`, and `WC_Product_Variable`, which adds nothing.
    Product,
    /// `WC_Product_Grouped`.
    Grouped,
    /// `WC_Product_External`.
    External,
    /// `WC_Product_Variation`.
    Variation,
    /// `WC_Order`.
    Order,
    /// `WC_Customer`.
    Customer,
    /// `WC_Coupon`.
    Coupon,
    /// `WC_Cart`.
    Cart,
}

/// A default as the classes' `$data` declare it.
#[derive(Clone, Copy)]
enum D {
    Null,
    Bool(bool),
    Int(i64),
    Text(&'static str),
    Empty,
    Nested(&'static [(&'static str, D)]),
}

const PRODUCT: &[(&str, D)] = &[
    ("name", D::Text("")),
    ("slug", D::Text("")),
    ("date_created", D::Null),
    ("date_modified", D::Null),
    ("status", D::Bool(false)),
    ("featured", D::Bool(false)),
    ("catalog_visibility", D::Text("visible")),
    ("description", D::Text("")),
    ("short_description", D::Text("")),
    ("sku", D::Text("")),
    ("global_unique_id", D::Text("")),
    ("price", D::Text("")),
    ("regular_price", D::Text("")),
    ("sale_price", D::Text("")),
    ("date_on_sale_from", D::Null),
    ("date_on_sale_to", D::Null),
    ("total_sales", D::Text("0")),
    ("tax_status", D::Text("taxable")),
    ("tax_class", D::Text("")),
    ("manage_stock", D::Bool(false)),
    ("stock_quantity", D::Null),
    ("stock_status", D::Text("instock")),
    ("backorders", D::Text("no")),
    ("low_stock_amount", D::Text("")),
    ("sold_individually", D::Bool(false)),
    ("weight", D::Text("")),
    ("length", D::Text("")),
    ("width", D::Text("")),
    ("height", D::Text("")),
    ("upsell_ids", D::Empty),
    ("cross_sell_ids", D::Empty),
    ("parent_id", D::Int(0)),
    ("reviews_allowed", D::Bool(true)),
    ("purchase_note", D::Text("")),
    ("attributes", D::Empty),
    ("default_attributes", D::Empty),
    ("menu_order", D::Int(0)),
    ("post_password", D::Text("")),
    ("virtual", D::Bool(false)),
    ("downloadable", D::Bool(false)),
    ("category_ids", D::Empty),
    ("tag_ids", D::Empty),
    ("brand_ids", D::Empty),
    ("shipping_class_id", D::Int(0)),
    ("downloads", D::Empty),
    ("image_id", D::Text("")),
    ("gallery_image_ids", D::Empty),
    ("download_limit", D::Int(-1)),
    ("download_expiry", D::Int(-1)),
    ("rating_counts", D::Empty),
    ("average_rating", D::Int(0)),
    ("review_count", D::Int(0)),
    ("cogs_value", D::Null),
    ("customs_commodity_code", D::Null),
    ("customs_country_of_origin", D::Null),
    ("customs_description", D::Null),
];

const ORDER: &[(&str, D)] = &[
    ("parent_id", D::Int(0)),
    ("status", D::Text("")),
    ("currency", D::Text("")),
    ("version", D::Text("")),
    ("prices_include_tax", D::Bool(false)),
    ("date_created", D::Null),
    ("date_modified", D::Null),
    ("discount_total", D::Int(0)),
    ("discount_tax", D::Int(0)),
    ("shipping_total", D::Int(0)),
    ("shipping_tax", D::Int(0)),
    ("cart_tax", D::Int(0)),
    ("total", D::Int(0)),
    ("total_tax", D::Int(0)),
    ("customer_id", D::Int(0)),
    ("order_key", D::Text("")),
    ("billing", D::Nested(ORDER_BILLING)),
    ("shipping", D::Nested(ORDER_SHIPPING)),
    ("payment_method", D::Text("")),
    ("payment_method_title", D::Text("")),
    ("transaction_id", D::Text("")),
    ("customer_ip_address", D::Text("")),
    ("customer_user_agent", D::Text("")),
    ("created_via", D::Text("")),
    ("customer_note", D::Text("")),
    ("date_completed", D::Null),
    ("date_paid", D::Null),
    ("cart_hash", D::Text("")),
    ("order_stock_reduced", D::Bool(false)),
    ("download_permissions_granted", D::Bool(false)),
    ("new_order_email_sent", D::Bool(false)),
    ("recorded_sales", D::Bool(false)),
    ("recorded_coupon_usage_counts", D::Bool(false)),
    ("number", D::Text("0")),
];

const ORDER_BILLING: &[(&str, D)] = &[
    ("first_name", D::Text("")),
    ("last_name", D::Text("")),
    ("company", D::Text("")),
    ("address_1", D::Text("")),
    ("address_2", D::Text("")),
    ("city", D::Text("")),
    ("state", D::Text("")),
    ("postcode", D::Text("")),
    ("country", D::Text("")),
    ("email", D::Text("")),
    ("phone", D::Text("")),
];

const ORDER_SHIPPING: &[(&str, D)] = &[
    ("first_name", D::Text("")),
    ("last_name", D::Text("")),
    ("company", D::Text("")),
    ("address_1", D::Text("")),
    ("address_2", D::Text("")),
    ("city", D::Text("")),
    ("state", D::Text("")),
    ("postcode", D::Text("")),
    ("country", D::Text("")),
    ("phone", D::Text("")),
];

// A customer's address holds the postcode before the state, an order's after.
const CUSTOMER_BILLING: &[(&str, D)] = &[
    ("first_name", D::Text("")),
    ("last_name", D::Text("")),
    ("company", D::Text("")),
    ("address_1", D::Text("")),
    ("address_2", D::Text("")),
    ("city", D::Text("")),
    ("postcode", D::Text("")),
    ("country", D::Text("")),
    ("state", D::Text("")),
    ("email", D::Text("")),
    ("phone", D::Text("")),
];

const CUSTOMER_SHIPPING: &[(&str, D)] = &[
    ("first_name", D::Text("")),
    ("last_name", D::Text("")),
    ("company", D::Text("")),
    ("address_1", D::Text("")),
    ("address_2", D::Text("")),
    ("city", D::Text("")),
    ("postcode", D::Text("")),
    ("country", D::Text("")),
    ("state", D::Text("")),
    ("phone", D::Text("")),
];

const CUSTOMER: &[(&str, D)] = &[
    ("date_created", D::Null),
    ("date_modified", D::Null),
    ("email", D::Text("")),
    ("first_name", D::Text("")),
    ("last_name", D::Text("")),
    ("display_name", D::Text("")),
    ("role", D::Text("customer")),
    ("username", D::Text("")),
    ("billing", D::Nested(CUSTOMER_BILLING)),
    ("shipping", D::Nested(CUSTOMER_SHIPPING)),
    ("is_paying_customer", D::Bool(false)),
];

const COUPON: &[(&str, D)] = &[
    ("code", D::Text("")),
    ("amount", D::Int(0)),
    ("status", D::Null),
    ("date_created", D::Null),
    ("date_modified", D::Null),
    ("date_expires", D::Null),
    ("discount_type", D::Text("fixed_cart")),
    ("description", D::Text("")),
    ("usage_count", D::Int(0)),
    ("individual_use", D::Bool(false)),
    ("product_ids", D::Empty),
    ("excluded_product_ids", D::Empty),
    ("usage_limit", D::Int(0)),
    ("usage_limit_per_user", D::Int(0)),
    ("limit_usage_to_x_items", D::Null),
    ("free_shipping", D::Bool(false)),
    ("product_categories", D::Empty),
    ("excluded_product_categories", D::Empty),
    ("exclude_sale_items", D::Bool(false)),
    ("minimum_amount", D::Text("0")),
    ("maximum_amount", D::Text("0")),
    ("email_restrictions", D::Empty),
    ("used_by", D::Empty),
    ("virtual", D::Bool(false)),
];

const CART_SESSION: &[(&str, D)] = &[
    ("cart_contents_total", D::Int(0)),
    ("total", D::Int(0)),
    ("subtotal", D::Int(0)),
    ("subtotal_ex_tax", D::Int(0)),
    ("tax_total", D::Int(0)),
    ("taxes", D::Empty),
    ("shipping_taxes", D::Empty),
    ("discount_cart", D::Int(0)),
    ("discount_cart_tax", D::Int(0)),
    ("shipping_total", D::Int(0)),
    ("shipping_tax_total", D::Int(0)),
    ("coupon_discount_amounts", D::Empty),
    ("coupon_discount_tax_amounts", D::Empty),
    ("fee_total", D::Int(0)),
    ("fees", D::Empty),
];

const CART: &[(&str, D)] = &[
    ("cart_session_data", D::Nested(CART_SESSION)),
    ("coupon_applied_count", D::Empty),
    ("cart_context", D::Text("shortcode")),
    ("cart_contents", D::Empty),
    ("removed_cart_contents", D::Empty),
    ("applied_coupons", D::Empty),
];

const ORDER_ITEMS: [&str; 5] = [
    "line_items",
    "tax_lines",
    "shipping_lines",
    "fee_lines",
    "coupon_lines",
];

fn defaults(table: &[(&str, D)], into: &mut Vec<(String, Json)>) {
    into.extend(
        table
            .iter()
            .map(|&(key, default)| (key.to_string(), json(default))),
    );
}

fn json(default: D) -> Json {
    match default {
        D::Null => Json::Null,
        D::Bool(b) => Json::Bool(b),
        D::Int(n) => Json::Int(n),
        D::Text(text) => Json::Text(text.to_string()),
        D::Empty => Json::List(Vec::new()),
        D::Nested(table) => {
            let mut map = Vec::new();
            defaults(table, &mut map);
            Json::Map(map)
        }
    }
}

/// An object's data, in the order PHP's `get_data()` gives it.
#[derive(Clone, Debug, PartialEq)]
pub struct Shape {
    entries: Vec<(String, Json)>,
}

impl Shape {
    /// The data of a new object of `kind`, each prop at its default.
    pub fn new(kind: Kind) -> Shape {
        let mut entries = Vec::new();
        if kind != Kind::Cart {
            entries.push(("id".to_string(), Json::Int(0)));
        }
        match kind {
            Kind::Product | Kind::Grouped | Kind::External | Kind::Variation => {
                defaults(PRODUCT, &mut entries);
            }
            Kind::Order => defaults(ORDER, &mut entries),
            Kind::Customer => defaults(CUSTOMER, &mut entries),
            Kind::Coupon => defaults(COUPON, &mut entries),
            Kind::Cart => defaults(CART, &mut entries),
        }
        match kind {
            Kind::Grouped => defaults(&[("children", D::Empty)], &mut entries),
            Kind::External => defaults(
                &[("product_url", D::Text("")), ("button_text", D::Text(""))],
                &mut entries,
            ),
            Kind::Variation => {
                let class = entries.iter_mut().filter(|(key, _)| key == "tax_class");
                class.for_each(|(_, class)| *class = Json::Text("parent".to_string()));
                defaults(
                    &[
                        ("attribute_summary", D::Text("")),
                        ("cogs_value_is_additive", D::Bool(false)),
                    ],
                    &mut entries,
                );
            }
            _ => {}
        }
        if kind != Kind::Cart {
            entries.push(("meta_data".to_string(), Json::List(Vec::new())));
        }
        if kind == Kind::Order {
            for key in ORDER_ITEMS {
                entries.push((key.to_string(), Json::List(Vec::new())));
            }
        }
        Shape { entries }
    }

    /// Sets the entry `key`; false, changing nothing, for a key the shape lacks.
    pub fn set(&mut self, key: &str, value: Json) -> bool {
        match self.entries.iter_mut().find(|(k, _)| k == key) {
            Some((_, slot)) => {
                *slot = value;
                true
            }
            None => false,
        }
    }

    /// The entry `key`.
    pub fn get(&self, key: &str) -> Option<&Json> {
        self.entries.iter().find(|(k, _)| k == key).map(|(_, v)| v)
    }

    /// The value a hook argument crosses as.
    pub fn value(&self) -> Value {
        Value::Json(Json::Map(self.entries.clone()).encode())
    }
}

#[cfg(test)]
mod tests;
