// SPDX-License-Identifier: AGPL-3.0-or-later

//! WooCommerce's countries and addresses: the country, state and continent
//! tables, address formats, locale field rules, and postcode and phone
//! checks. Pure functions over their inputs: the filters WooCommerce applies
//! (`woocommerce_countries`, `woocommerce_format_postcode` and the rest) and
//! the options it reads belong to the caller, which passes the results in.

pub mod address;
pub mod countries;
pub mod data;
mod pattern;
pub mod phone;
mod php;
pub mod postcode;

pub use php::wc_strtoupper;

/// How a locale patch sets a field's `hidden`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Hidden {
    /// The patch does not mention it.
    Unset,
    /// `'hidden' => true`.
    Yes,
    /// `'hidden' => false`.
    No,
    /// Hidden when the store's base country is this one.
    IfBase(&'static str),
}

/// The settings a country's locale entry changes in one address field.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Patch {
    /// A new label.
    pub label: Option<&'static str>,
    /// Whether the field is required.
    pub required: Option<bool>,
    /// Whether the field is hidden.
    pub hidden: Hidden,
    /// A new sort priority.
    pub priority: Option<u32>,
    /// New CSS classes, replacing the default ones by position.
    pub class: Option<&'static [&'static str]>,
}

impl Patch {
    /// A patch that changes nothing.
    pub const NONE: Patch = Patch {
        label: None,
        required: None,
        hidden: Hidden::Unset,
        priority: None,
        class: None,
    };
}

/// What a postcode rule does to the value before matching it.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Normalization {
    /// Nothing.
    None,
    /// Removes spaces.
    RemoveSpaces,
    /// Trims, then removes whitespace and hyphens.
    RemoveSpacesAndHyphens,
}

/// A country's entry in `postcode-validation-rules.json`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct PostcodeRule {
    /// The country code.
    pub country: &'static str,
    /// The pattern, matched against the whole postcode.
    pub pattern: &'static str,
    /// Whether the rule's flags are `i`.
    pub caseless: bool,
    /// The step before matching.
    pub normalization: Normalization,
}
