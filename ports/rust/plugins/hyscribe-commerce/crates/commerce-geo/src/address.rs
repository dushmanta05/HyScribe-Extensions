// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WC_Countries`' address handling before its filters: formatted addresses,
//! the default address fields, the country locale and `get_address_fields()`.

use crate::countries::{self, Settings};
use crate::data::{ADDRESS_FORMATS, LOCALE};
use crate::php::{trim, wc_strtoupper};
use crate::{Hidden, Patch};

/// The parts of an address `get_formatted_address()` reads.
#[derive(Clone, Copy, Debug, Default)]
pub struct Address<'a> {
    /// First name.
    pub first_name: &'a str,
    /// Last name.
    pub last_name: &'a str,
    /// Company.
    pub company: &'a str,
    /// First address line.
    pub address_1: &'a str,
    /// Second address line.
    pub address_2: &'a str,
    /// Town or city.
    pub city: &'a str,
    /// State code.
    pub state: &'a str,
    /// Postcode.
    pub postcode: &'a str,
    /// Country code.
    pub country: &'a str,
}

/// `get_address_formats()` before its filter.
pub fn address_formats() -> &'static [(&'static str, &'static str)] {
    ADDRESS_FORMATS
}

fn format_for(country: &str) -> &'static str {
    let find = |key: &str| ADDRESS_FORMATS.iter().find(|f| f.0 == key).map(|f| f.1);
    find(country)
        .or_else(|| find("default"))
        .unwrap_or_default()
}

/// `get_formatted_address()` before its filters: the address in its country's
/// format, each part passed through `escape` (`esc_html`) and the lines joined
/// with `separator`. `force_country` is `woocommerce_formatted_address_force_country_display`.
pub fn format_address(
    address: &Address,
    separator: &str,
    base_country: &str,
    force_country: bool,
    escape: &dyn Fn(&str) -> String,
) -> String {
    let first_name = trim(address.first_name);
    let last_name = trim(address.last_name);
    let state = trim(address.state);
    let country = trim(address.country);
    let mut format = format_for(country).to_owned();
    let full_country = countries::country_name(country).unwrap_or(country);
    if country == base_country && !force_country {
        format = format.replace("{country}", "");
    }
    let full_state = countries::states(country)
        .and_then(|list| list.iter().find(|s| s.0 == state))
        .map_or(state, |s| s.1);
    let name = format!("{first_name} {last_name}");
    let company = trim(address.company);
    let address_1 = trim(address.address_1);
    let address_2 = trim(address.address_2);
    let city = trim(address.city);
    let postcode = trim(address.postcode);
    let upper = wc_strtoupper;
    let replacements = [
        ("{first_name}", first_name.to_owned()),
        ("{last_name}", last_name.to_owned()),
        ("{name}", name.clone()),
        ("{company}", company.to_owned()),
        ("{address_1}", address_1.to_owned()),
        ("{address_2}", address_2.to_owned()),
        ("{city}", city.to_owned()),
        ("{state}", full_state.to_owned()),
        ("{postcode}", postcode.to_owned()),
        ("{country}", full_country.to_owned()),
        ("{first_name_upper}", upper(first_name)),
        ("{last_name_upper}", upper(last_name)),
        ("{name_upper}", upper(&name)),
        ("{company_upper}", upper(company)),
        ("{address_1_upper}", upper(address_1)),
        ("{address_2_upper}", upper(address_2)),
        ("{city_upper}", upper(city)),
        ("{state_upper}", upper(full_state)),
        ("{state_code}", upper(state)),
        ("{postcode_upper}", upper(postcode)),
        ("{country_upper}", upper(full_country)),
    ];
    let mut text = format;
    for (key, value) in &replacements {
        text = text.replace(key, &escape(value));
    }
    let mut collapsed = String::new();
    let mut spaces = 0;
    for c in trim(&text).chars() {
        spaces = if c == ' ' { spaces + 1 } else { 0 };
        if spaces < 2 {
            collapsed.push(c);
        }
    }
    collapsed
        .split('\n')
        .map(|line| line.trim_matches([',', ' ']))
        .filter(|line| !matches!(*line, "" | "0"))
        .collect::<Vec<_>>()
        .join(separator)
}

/// Whether a field is hidden, optional or required in the checkout settings.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Visibility {
    /// Not shown.
    Hidden,
    /// Shown, not required.
    Optional,
    /// Shown and required.
    Required,
}

/// `CartCheckoutUtils`' answers for the three optional fields.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct FieldVisibility {
    /// `get_company_field_visibility()`.
    pub company: Visibility,
    /// `get_address_2_field_visibility()`.
    pub address_2: Visibility,
    /// `get_phone_field_visibility()`.
    pub phone: Visibility,
}

/// One address field's settings; the keys WooCommerce's arrays hold.
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct Field {
    /// `type`.
    pub kind: Option<String>,
    /// `label`.
    pub label: String,
    /// `placeholder`.
    pub placeholder: Option<String>,
    /// `required`.
    pub required: bool,
    /// `class`.
    pub class: Vec<String>,
    /// `label_class`.
    pub label_class: Vec<String>,
    /// `autocomplete`.
    pub autocomplete: Option<String>,
    /// `priority`.
    pub priority: u32,
    /// `validate`.
    pub validate: Vec<String>,
    /// `hidden`, set by a locale.
    pub hidden: Option<bool>,
    /// `country_field`, on the state field.
    pub country_field: Option<String>,
    /// `country`, on the state field.
    pub country: Option<String>,
}

/// Address fields in order, by key.
pub type Fields = Vec<(String, Field)>;

fn strings(list: &[&str]) -> Vec<String> {
    list.iter().map(|s| (*s).to_owned()).collect()
}

fn field(label: &str, required: bool, class: &[&str], autocomplete: &str, priority: u32) -> Field {
    Field {
        label: label.to_owned(),
        required,
        class: strings(class),
        autocomplete: Some(autocomplete.to_owned()),
        priority,
        ..Field::default()
    }
}

/// `get_default_address_fields()` before its filter, sorted by priority.
pub fn default_address_fields(visibility: &FieldVisibility) -> Fields {
    let wide = ["form-row-wide", "address-field"];
    let optional_2 = visibility.address_2 == Visibility::Optional;
    let mut fields = vec![
        (
            "first_name",
            field("First name", true, &["form-row-first"], "given-name", 10),
        ),
        (
            "last_name",
            field("Last name", true, &["form-row-last"], "family-name", 20),
        ),
    ];
    if visibility.company != Visibility::Hidden {
        fields.push((
            "company",
            field(
                "Company name",
                visibility.company == Visibility::Required,
                &["form-row-wide"],
                "organization",
                30,
            ),
        ));
    }
    fields.push((
        "country",
        Field {
            kind: Some("country".to_owned()),
            ..field(
                "Country / Region",
                true,
                &["form-row-wide", "address-field", "update_totals_on_change"],
                "country",
                40,
            )
        },
    ));
    fields.push((
        "address_1",
        Field {
            placeholder: Some("House number and street name".to_owned()),
            ..field("Street address", true, &wide, "address-line1", 50)
        },
    ));
    if visibility.address_2 != Visibility::Hidden {
        fields.push((
            "address_2",
            Field {
                label_class: strings(&["screen-reader-text"]),
                placeholder: Some(
                    if optional_2 {
                        "Apartment, suite, unit, etc. (optional)"
                    } else {
                        "Apartment, suite, unit, etc."
                    }
                    .to_owned(),
                ),
                ..field(
                    "Apartment, suite, unit, etc.",
                    visibility.address_2 == Visibility::Required,
                    &wide,
                    "address-line2",
                    60,
                )
            },
        ));
    }
    fields.push((
        "city",
        field("Town / City", true, &wide, "address-level2", 70),
    ));
    fields.push((
        "state",
        Field {
            kind: Some("state".to_owned()),
            validate: strings(&["state"]),
            ..field("State / County", true, &wide, "address-level1", 80)
        },
    ));
    fields.push((
        "postcode",
        Field {
            validate: strings(&["postcode"]),
            ..field("Postcode / ZIP", true, &wide, "postal-code", 90)
        },
    ));
    if visibility.phone != Visibility::Hidden {
        fields.push(("phone", phone_field(visibility, "tel")));
    }
    fields.into_iter().map(|(k, f)| (k.to_owned(), f)).collect()
}

fn phone_field(visibility: &FieldVisibility, autocomplete: &str) -> Field {
    Field {
        kind: Some("tel".to_owned()),
        validate: strings(&["phone"]),
        ..field(
            "Phone",
            visibility.phone == Visibility::Required,
            &["form-row-wide"],
            autocomplete,
            100,
        )
    }
}

/// What a country's locale entry holds.
#[derive(Clone, Debug, PartialEq, Eq)]
pub enum Entry {
    /// Changes to some of the default fields.
    Patches(Vec<(&'static str, Patch)>),
    /// A whole set of fields, as the `default` entry and the base country's are.
    Fields(Fields),
}

/// What `get_country_locale()` answers: entries by country code, then `default`.
pub type Locale = Vec<(String, Entry)>;

/// Where the store is, sells and ships, and what its checkout shows.
#[derive(Clone, Copy, Debug)]
pub struct Context<'a> {
    /// `get_base_country()`.
    pub base_country: &'a str,
    /// The selling and shipping options.
    pub settings: Settings<'a>,
    /// The optional fields' visibility.
    pub visibility: FieldVisibility,
}

/// `get_country_locale()` before its filters.
pub fn country_locale(context: &Context) -> Locale {
    let wanted: Vec<_> = countries::allowed_countries(&context.settings)
        .into_iter()
        .chain(countries::shipping_countries(&context.settings))
        .map(|c| c.0)
        .collect();
    let resolve = |patch: &Patch| match patch.hidden {
        Hidden::IfBase(code) => Patch {
            hidden: if code == context.base_country {
                Hidden::Yes
            } else {
                Hidden::No
            },
            ..*patch
        },
        _ => *patch,
    };
    let mut locale: Locale = LOCALE
        .iter()
        .filter(|&&(code, _)| wanted.contains(&code))
        .map(|(code, patches)| {
            let patches = patches.iter().map(|(k, p)| (*k, resolve(p))).collect();
            ((*code).to_owned(), Entry::Patches(patches))
        })
        .collect();
    let mut defaults = default_address_fields(&context.visibility);
    // The country field is the key to the locale: never hidden or optional.
    for (key, field) in &mut defaults {
        if key == "country" {
            field.hidden = Some(false);
            field.required = true;
        }
    }
    locale.push(("default".to_owned(), Entry::Fields(defaults.clone())));
    if !locale.iter().any(|(code, _)| code == context.base_country) {
        locale.push((context.base_country.to_owned(), Entry::Fields(defaults)));
    }
    locale
}

fn overlay_class(base: &mut [String], other: &[&str]) {
    for (slot, value) in base.iter_mut().zip(other) {
        *slot = (*value).to_owned();
    }
}

/// `get_address_fields()` before its filters: the default fields with the
/// country's locale applied, keys prefixed with `kind` (`billing_`, `shipping_`).
pub fn address_fields(context: &Context, country: &str, kind: &str) -> Fields {
    // PHP's `! $country`: empty and "0" both fall back to the base country.
    let country = if matches!(country, "" | "0") {
        context.base_country
    } else {
        country
    };
    let mut fields = default_address_fields(&context.visibility);
    let locale = country_locale(context);
    match locale
        .iter()
        .find(|(code, _)| code == country)
        .map(|(_, e)| e)
    {
        Some(Entry::Patches(patches)) => {
            for (key, patch) in patches {
                let Some((_, field)) = fields.iter_mut().find(|(k, _)| k == key) else {
                    continue;
                };
                apply(field, patch);
            }
        }
        Some(Entry::Fields(whole)) => {
            // Both are the default fields, so they list the same keys in the same order.
            for ((_, field), (_, other)) in fields.iter_mut().zip(whole) {
                field.clone_from(other);
            }
        }
        None => {}
    }
    let address_type = kind.trim_end_matches('_');
    let mut prefixed: Fields = Vec::new();
    for (key, mut field) in fields {
        if key == "state" {
            field.country_field = Some(format!("{kind}country"));
            field.country = Some(country.to_owned());
        }
        field.autocomplete = field
            .autocomplete
            .map(|a| format!("section-{address_type} {address_type} {a}"));
        prefixed.push((format!("{kind}{key}"), field));
    }
    if kind == "billing_" {
        // The phone field is there unless it is hidden; this one is built for billing.
        if let Some(slot) = prefixed.iter_mut().find(|(k, _)| k == "billing_phone") {
            slot.1 = phone_field(
                &context.visibility,
                &format!("section-{address_type} {address_type} tel"),
            );
        }
        prefixed.push((
            "billing_email".to_owned(),
            Field {
                kind: Some("email".to_owned()),
                validate: strings(&["email"]),
                ..field(
                    "Email address",
                    true,
                    &["form-row-wide"],
                    &format!("section-{address_type} {address_type} email"),
                    110,
                )
            },
        ));
    }
    prefixed.sort_by_key(|(_, f)| f.priority);
    prefixed
}

fn apply(field: &mut Field, patch: &Patch) {
    if let Some(label) = patch.label {
        label.clone_into(&mut field.label);
    }
    if let Some(required) = patch.required {
        field.required = required;
    }
    if let Some(priority) = patch.priority {
        field.priority = priority;
    }
    if let Some(class) = patch.class {
        overlay_class(&mut field.class, class);
    }
    match patch.hidden {
        Hidden::Yes => field.hidden = Some(true),
        Hidden::No => field.hidden = Some(false),
        Hidden::Unset | Hidden::IfBase(_) => {}
    }
}
