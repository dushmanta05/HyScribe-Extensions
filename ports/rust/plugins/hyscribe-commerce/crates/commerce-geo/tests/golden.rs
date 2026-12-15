// SPDX-License-Identifier: AGPL-3.0-or-later

//! The goldens recorded from WooCommerce 11.3.2 in PHP WordPress 7.2 by
//! reference/golden.sh, compared with this crate's answers.

#![allow(clippy::indexing_slicing, clippy::expect_used)]

use commerce_geo::address::{
    self, Address, Context, Entry, Field, FieldVisibility, Fields, Visibility,
};
use commerce_geo::countries::{self, Settings};
use commerce_geo::data::POSTCODE_RULES;
use commerce_geo::{Hidden, Normalization, PostcodeRule, phone, postcode};
use hyscribe_sdk::format::esc_html;
use serde_json::{Map, Value, json};

fn lines(text: &str) -> Vec<Value> {
    text.lines()
        .filter(|l| !l.is_empty())
        .map(|l| serde_json::from_str(l).expect("a golden line is JSON"))
        .collect()
}

fn text(v: &Value) -> &str {
    v.as_str().expect("a string")
}

fn strs(v: &Value) -> Vec<&str> {
    v.as_array().expect("a list").iter().map(text).collect()
}

fn fnv(text: &str) -> String {
    let hash = text.bytes().fold(0xcbf2_9ce4_8422_2325_u64, |h, b| {
        (h ^ u64::from(b)).wrapping_mul(0x0100_0000_01b3)
    });
    format!("{hash:016x}")
}

fn pairs(list: &[(&str, &str)]) -> Value {
    Value::Array(list.iter().map(|(a, b)| json!([a, b])).collect())
}

#[test]
fn tables_match() {
    let data: Value = serde_json::from_str(include_str!("golden/data.json")).expect("JSON");
    assert_eq!(pairs(countries::countries()), data["countries"]);
    let states: Vec<Value> = countries::all_states()
        .iter()
        .map(|(code, list)| json!([code, pairs(list)]))
        .collect();
    assert_eq!(Value::Array(states), data["states"]);
    let continents: Vec<Value> = countries::continents()
        .iter()
        .map(|(code, name, list)| json!([code, name, list]))
        .collect();
    assert_eq!(Value::Array(continents), data["continents"]);
    for row in data["calling"].as_array().expect("list") {
        assert_eq!(
            countries::calling_code(text(&row[0])),
            text(&row[1]),
            "{row}"
        );
    }
    for row in data["continent_of"].as_array().expect("list") {
        assert_eq!(
            countries::continent_code_for_country(text(&row[0])),
            text(&row[1]),
            "{row}"
        );
    }
    assert_eq!(
        json!(countries::european_union_countries(false)),
        data["eu"]
    );
    assert_eq!(
        json!(countries::european_union_countries(true)),
        data["eu_vat"]
    );
    assert_eq!(json!(countries::vat_countries()), data["vat"]);
    assert_eq!(pairs(address::address_formats()), data["formats"]);
    let rules: Vec<Value> = POSTCODE_RULES
        .iter()
        .map(|r| {
            let flags = if r.caseless { "i" } else { "" };
            let normalization = match r.normalization {
                Normalization::None => "",
                Normalization::RemoveSpaces => "removeSpaces",
                Normalization::RemoveSpacesAndHyphens => "removeSpacesAndHyphens",
            };
            json!([r.country, r.pattern, flags, normalization])
        })
        .collect();
    assert_eq!(Value::Array(rules), data["rules"]);
    assert!(countries::country_exists("FR") && !countries::country_exists("XX"));
    assert!(
        countries::states("XX").is_none() && countries::states("AF").is_some_and(<[_]>::is_empty)
    );
    assert_eq!(countries::country_name("CW"), Some("Cura&ccedil;ao"));
    assert_eq!(postcode::format_postcode("dk", "DK"), b"DK");
    assert!(postcode::rule("GB").is_some() && postcode::rule("XX").is_none());
    let unreadable = PostcodeRule {
        country: "XX",
        pattern: "[",
        caseless: false,
        normalization: Normalization::None,
    };
    assert_eq!(postcode::validate_rule("1", &unreadable), None);
}

fn settings_from<'a>(s: &'a Value, lists: &'a [Vec<&'a str>; 3]) -> Settings<'a> {
    Settings {
        allowed_countries: s["allowed"].as_str().unwrap_or(""),
        all_except_countries: &lists[0],
        specific_allowed_countries: &lists[1],
        ship_to_countries: s["ship"].as_str(),
        specific_ship_to_countries: &lists[2],
    }
}

fn state_hash(map: &[(&str, countries::States)]) -> String {
    let mut text = String::new();
    for (code, list) in map {
        let codes: Vec<&str> = list.iter().map(|s| s.0).collect();
        text.push_str(&format!("{code}:{};", codes.join(",")));
    }
    fnv(&text)
}

fn codes_hash(list: &[countries::Country]) -> String {
    let codes: Vec<&str> = list.iter().map(|c| c.0).collect();
    fnv(&codes.join(","))
}

#[test]
fn selling_and_shipping_match() {
    for line in lines(include_str!("golden/settings.jsonl")) {
        let s = &line[0];
        let lists = [
            strs(&s["except"]),
            strs(&s["specific"]),
            strs(&s["ship_specific"]),
        ];
        let settings = settings_from(s, &lists);
        let want = &line[1];
        assert_eq!(
            codes_hash(&countries::allowed_countries(&settings)),
            text(&want["allowed"]),
            "{s}"
        );
        assert_eq!(
            codes_hash(&countries::shipping_countries(&settings)),
            text(&want["shipping"]),
            "{s}"
        );
        assert_eq!(
            state_hash(&countries::allowed_country_states(&settings)),
            text(&want["a_states"]),
            "{s}"
        );
        assert_eq!(
            state_hash(&countries::shipping_country_states(&settings)),
            text(&want["s_states"]),
            "{s}"
        );
        let continents: Vec<&str> = countries::shipping_continents(&settings)
            .iter()
            .map(|c| c.0)
            .collect();
        assert_eq!(json!(continents), want["continents"], "{s}");
    }
}

const COMBOS: [[Visibility; 3]; 3] = [
    [
        Visibility::Hidden,
        Visibility::Optional,
        Visibility::Required,
    ],
    [Visibility::Required, Visibility::Hidden, Visibility::Hidden],
    [
        Visibility::Optional,
        Visibility::Required,
        Visibility::Optional,
    ],
];

/// Allowed option, ship-to option, allowed list, ship-to list.
type Scenario = (
    &'static str,
    Option<&'static str>,
    &'static [&'static str],
    &'static [&'static str],
);

const SCENARIOS: [Scenario; 2] = [
    ("all", Some(""), &[], &[]),
    (
        "specific",
        Some("specific"),
        &["FR", "CL", "US", "VN"],
        &["AT", "JP", "CL"],
    ),
];

fn with_context<T>(base: &str, combo: usize, scenario: usize, f: impl FnOnce(&Context) -> T) -> T {
    let (allowed, ship, specific, ship_specific) = SCENARIOS[scenario];
    let context = Context {
        base_country: base,
        settings: Settings {
            allowed_countries: allowed,
            all_except_countries: &[],
            specific_allowed_countries: specific,
            ship_to_countries: ship,
            specific_ship_to_countries: ship_specific,
        },
        visibility: FieldVisibility {
            company: COMBOS[combo][0],
            address_2: COMBOS[combo][1],
            phone: COMBOS[combo][2],
        },
    };
    f(&context)
}

fn field_json(f: &Field) -> Value {
    let mut m = Map::new();
    let mut put = |k: &str, v: Value| {
        m.insert(k.to_owned(), v);
    };
    put("label", json!(f.label));
    put("required", json!(f.required));
    put("class", json!(f.class));
    put("priority", json!(f.priority));
    if let Some(v) = &f.kind {
        put("type", json!(v));
    }
    if let Some(v) = &f.placeholder {
        put("placeholder", json!(v));
    }
    if !f.label_class.is_empty() {
        put("label_class", json!(f.label_class));
    }
    if let Some(v) = &f.autocomplete {
        put("autocomplete", json!(v));
    }
    if !f.validate.is_empty() {
        put("validate", json!(f.validate));
    }
    if let Some(v) = f.hidden {
        put("hidden", json!(v));
    }
    if let Some(v) = &f.country_field {
        put("country_field", json!(v));
    }
    if let Some(v) = &f.country {
        put("country", json!(v));
    }
    Value::Object(m)
}

fn fields_json(fields: &Fields) -> Value {
    Value::Array(
        fields
            .iter()
            .map(|(k, f)| json!([k, field_json(f)]))
            .collect(),
    )
}

fn locale_json(locale: &address::Locale) -> Value {
    Value::Array(
        locale
            .iter()
            .map(|(code, entry)| match entry {
                Entry::Fields(fields) => json!([code, fields_json(fields)]),
                Entry::Patches(patches) => {
                    let list: Vec<Value> = patches
                        .iter()
                        .map(|(key, p)| {
                            let mut m = Map::new();
                            if let Some(v) = p.label {
                                m.insert("label".into(), json!(v));
                            }
                            if let Some(v) = p.required {
                                m.insert("required".into(), json!(v));
                            }
                            if let Some(v) = p.priority {
                                m.insert("priority".into(), json!(v));
                            }
                            if let Some(v) = p.class {
                                m.insert("class".into(), json!(v));
                            }
                            match p.hidden {
                                Hidden::Yes => m.insert("hidden".into(), json!(true)),
                                Hidden::No => m.insert("hidden".into(), json!(false)),
                                Hidden::Unset | Hidden::IfBase(_) => None,
                            };
                            json!([key, Value::Object(m)])
                        })
                        .collect();
                    json!([code, list])
                }
            })
            .collect(),
    )
}

#[test]
fn locales_match() {
    let rows = lines(include_str!("golden/locale.jsonl"));
    assert_eq!(rows.len(), 4 * 3 * 2);
    for row in rows {
        let key = &row[0];
        let (base, combo, scenario) = (
            text(&key[0]),
            key[1].as_u64().expect("n"),
            key[2].as_u64().expect("n"),
        );
        let got = with_context(base, combo as usize, scenario as usize, |c| {
            locale_json(&address::country_locale(c))
        });
        assert_eq!(got, row[1], "{key}");
    }
}

#[test]
fn address_fields_match() {
    let rows = lines(include_str!("golden/fields.jsonl"));
    assert_eq!(rows.len(), 4 * 3 * 2 * (250 + 5) * 2);
    for row in rows {
        let (base, combo, scenario) = (
            text(&row[0]),
            row[1].as_u64().expect("n"),
            row[2].as_u64().expect("n"),
        );
        let got = with_context(base, combo as usize, scenario as usize, |c| {
            fnv(&fields_json(&address::address_fields(c, text(&row[3]), text(&row[4]))).to_string())
        });
        assert_eq!(got, text(&row[5]), "{row}");
    }
}

#[test]
fn formatted_addresses_match() {
    let rows = lines(include_str!("golden/address.jsonl"));
    assert_eq!(rows.len(), 9000);
    for row in rows {
        let a = &row[3];
        let part = |k: &str| text(&a[k]);
        let address = Address {
            first_name: part("first_name"),
            last_name: part("last_name"),
            company: part("company"),
            address_1: part("address_1"),
            address_2: part("address_2"),
            city: part("city"),
            state: part("state"),
            postcode: part("postcode"),
            country: part("country"),
        };
        let got = address::format_address(
            &address,
            text(&row[2]),
            text(&row[0]),
            row[1].as_bool().expect("b"),
            &esc_html,
        );
        assert_eq!(got, text(&row[4]), "{row}");
    }
}

#[test]
fn postcodes_match() {
    let rows = lines(include_str!("golden/postcode.jsonl"));
    assert!(rows.len() > 15000);
    for row in rows {
        let (country, code) = (text(&row[0]), text(&row[1]));
        assert_eq!(
            postcode::is_postcode(code, country),
            row[2].as_bool().expect("b"),
            "{row}"
        );
        let hex: String = postcode::format_postcode(code, country)
            .iter()
            .map(|b| format!("{b:02x}"))
            .collect();
        assert_eq!(hex, text(&row[3]), "{row}");
        let normalized = postcode::normalize_postcode(code);
        assert_eq!(normalized, text(&row[4]), "{row}");
        // The fuzz target's invariant.
        assert!(!normalized.contains(['-', ' ', '\t', '\n']), "{row}");
    }
}

#[test]
fn phones_match() {
    let rows = lines(include_str!("golden/phone.jsonl"));
    assert!(rows.len() > 6000);
    for row in rows {
        let number = text(&row[0]);
        assert_eq!(
            phone::is_phone_format(number),
            row[1].as_bool().expect("b"),
            "{row}"
        );
        assert_eq!(phone::format_phone_number(number), text(&row[2]), "{row}");
        assert_eq!(phone::sanitize_phone_number(number), text(&row[3]), "{row}");
        // The fuzz target's invariants.
        let formatted = phone::format_phone_number(number);
        assert!(
            formatted
                .chars()
                .all(|c| c.is_ascii_digit() || "+-() ".contains(c)),
            "{row}"
        );
    }
}

#[test]
fn upper_case_matches_mbstring() {
    let mut changed = std::collections::BTreeMap::new();
    for line in include_str!("golden/upper.tsv").lines() {
        let (cp, hex) = line.split_once('\t').expect("a tab");
        changed.insert(u32::from_str_radix(cp, 16).expect("hex"), hex.to_owned());
    }
    for cp in 0..0x11_0000_u32 {
        let Some(c) = char::from_u32(cp) else {
            continue;
        };
        let upper = commerce_geo::wc_strtoupper(c.encode_utf8(&mut [0; 4]));
        let hex: String = upper.bytes().map(|b| format!("{b:02x}")).collect();
        let want = changed.get(&cp).cloned().unwrap_or_else(|| {
            let mut own = [0; 4];
            c.encode_utf8(&mut own)
                .bytes()
                .map(|b| format!("{b:02x}"))
                .collect()
        });
        assert_eq!(hex, want, "U+{cp:04X}");
    }
}
