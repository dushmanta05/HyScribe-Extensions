// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WC_Countries`' lists: countries, states, continents, calling codes, and
//! the countries a store sells and ships to, before the filters.

use crate::data::{
    CALLING_CODES, CONTINENTS, COUNTRIES, EU_COUNTRIES, OTHER_VAT_COUNTRIES, STATES,
};
use crate::php::trim;

/// A country's code and name.
pub type Country = (&'static str, &'static str);

/// A country's states, as code and name.
pub type States = &'static [(&'static str, &'static str)];

/// A continent's code, name and country codes.
pub type Continent = (&'static str, &'static str, &'static [&'static str]);

/// The store options that choose where it sells and ships.
#[derive(Clone, Copy, Debug, Default)]
pub struct Settings<'a> {
    /// `woocommerce_allowed_countries`: `all`, `all_except` or `specific`; empty when unset.
    pub allowed_countries: &'a str,
    /// `woocommerce_all_except_countries`.
    pub all_except_countries: &'a [&'a str],
    /// `woocommerce_specific_allowed_countries`.
    pub specific_allowed_countries: &'a [&'a str],
    /// `woocommerce_ship_to_countries`: `disabled`, `all`, `specific` or empty; `None` when unset.
    pub ship_to_countries: Option<&'a str>,
    /// `woocommerce_specific_ship_to_countries`.
    pub specific_ship_to_countries: &'a [&'a str],
}

/// `get_countries()` before its filters, sorted for en_US.
pub fn countries() -> &'static [Country] {
    COUNTRIES
}

/// A country's name.
pub fn country_name(code: &str) -> Option<&'static str> {
    COUNTRIES.iter().find(|c| c.0 == code).map(|c| c.1)
}

/// `country_exists()`.
pub fn country_exists(code: &str) -> bool {
    country_name(code).is_some()
}

/// `get_continents()` before its filter.
pub fn continents() -> &'static [Continent] {
    CONTINENTS
}

/// `get_continent_code_for_country()`: empty when no continent has it.
pub fn continent_code_for_country(code: &str) -> &'static str {
    let code = trim(code).to_ascii_uppercase();
    CONTINENTS
        .iter()
        .find(|c| c.2.contains(&code.as_str()))
        .map_or("", |c| c.0)
}

/// `get_country_calling_code()`: the first code, empty when there is none.
pub fn calling_code(code: &str) -> &'static str {
    CALLING_CODES
        .iter()
        .find(|c| c.0 == code)
        .map_or("", |c| c.1)
}

/// `get_states( $cc )` before its filter: `None` is PHP's `false`, an empty list a country with no states.
pub fn states(code: &str) -> Option<States> {
    STATES.iter().find(|s| s.0 == code).map(|s| s.1)
}

/// `get_states()` for every country before its filter.
pub fn all_states() -> &'static [(&'static str, States)] {
    STATES
}

/// `get_european_union_countries()` before its filter; `eu_vat` adds Monaco.
pub fn european_union_countries(eu_vat: bool) -> Vec<&'static str> {
    let mut list = EU_COUNTRIES.to_vec();
    if eu_vat {
        list.push("MC");
    }
    list
}

/// `get_vat_countries()` before its filter.
pub fn vat_countries() -> Vec<&'static str> {
    [EU_COUNTRIES, OTHER_VAT_COUNTRIES].concat()
}

fn pick(codes: &[&str]) -> Vec<Country> {
    let mut picked: Vec<Country> = Vec::new();
    for code in codes {
        if let Some(&entry) = COUNTRIES.iter().find(|c| c.0 == *code)
            && !picked.contains(&entry)
        {
            picked.push(entry);
        }
    }
    picked
}

/// `get_allowed_countries()` before its filter.
pub fn allowed_countries(settings: &Settings) -> Vec<Country> {
    match settings.allowed_countries {
        "all_except" => COUNTRIES
            .iter()
            .filter(|c| !settings.all_except_countries.contains(&c.0))
            .copied()
            .collect(),
        "specific" => pick(settings.specific_allowed_countries),
        _ => COUNTRIES.to_vec(),
    }
}

/// `get_shipping_countries()` before its filter.
pub fn shipping_countries(settings: &Settings) -> Vec<Country> {
    match settings.ship_to_countries {
        Some("disabled") => Vec::new(),
        Some("all") => COUNTRIES.to_vec(),
        Some("specific") => pick(settings.specific_ship_to_countries),
        _ => allowed_countries(settings),
    }
}

fn states_of(codes: &[&str], skip_empty: bool) -> Vec<(&'static str, States)> {
    let mut found: Vec<(&'static str, States)> = Vec::new();
    for code in codes {
        if let Some(&(key, list)) = STATES.iter().find(|s| s.0 == *code)
            && !(skip_empty && list.is_empty())
            && !found.iter().any(|f| f.0 == key)
        {
            found.push((key, list));
        }
    }
    found
}

/// `get_allowed_country_states()` before its filter.
pub fn allowed_country_states(settings: &Settings) -> Vec<(&'static str, States)> {
    if settings.allowed_countries == "specific" {
        states_of(settings.specific_allowed_countries, false)
    } else {
        STATES.to_vec()
    }
}

/// `get_shipping_country_states()` before its filter.
pub fn shipping_country_states(settings: &Settings) -> Vec<(&'static str, States)> {
    match settings.ship_to_countries {
        Some("") => allowed_country_states(settings),
        Some("specific") => states_of(settings.specific_ship_to_countries, true),
        _ => STATES.to_vec(),
    }
}

/// `get_shipping_continents()`: the continents that have a country the store ships to.
pub fn shipping_continents(settings: &Settings) -> Vec<Continent> {
    let shipping = shipping_countries(settings);
    CONTINENTS
        .iter()
        .filter(|c| c.2.iter().any(|code| shipping.iter().any(|s| s.0 == *code)))
        .copied()
        .collect()
}
