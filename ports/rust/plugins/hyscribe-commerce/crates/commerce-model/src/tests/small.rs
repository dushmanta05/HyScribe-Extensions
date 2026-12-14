// SPDX-License-Identifier: AGPL-3.0-or-later
use super::{hex, lines, read, unhex};
use crate::helpers::{
    wc_bool_to_string, wc_clean_with, wc_sanitize_textarea_with, wc_string_to_bool, wc_strtolower,
};
use crate::php::{html_entity_decode, htmlspecialchars};
use crate::prop::Prop;

const HELPERS: &str = include_str!("../../tests/golden/helpers.tsv");

fn rows(tag: &str) -> Vec<Vec<&'static str>> {
    lines(HELPERS).filter(|row| row[0] == tag).collect()
}

#[test]
fn bools_match_php() {
    for row in rows("bool") {
        let value = read(row[1]);
        let got =
            wc_string_to_bool(&value).map_or("?".to_string(), |b| format!("b{}", u8::from(b)));
        assert_eq!(got, row[2], "{}", row[1]);
        let text = wc_bool_to_string(&value).map(hex);
        assert_eq!(text, Some(hex(if row[2] == "b1" { "yes" } else { "no" })));
        assert_eq!(
            row[3],
            format!("s{}", hex(if row[2] == "b1" { "yes" } else { "no" }))
        );
    }
}

#[test]
fn lowercase_matches_php() {
    for row in rows("lower") {
        assert_eq!(
            hex(&wc_strtolower(&unhex(row[1]))),
            row[2],
            "{}",
            unhex(row[1])
        );
    }
}

#[test]
fn clean_matches_php() {
    for row in rows("clean") {
        let got = wc_clean_with(&read(row[1]), &mut |text| Ok(text.to_string())).unwrap();
        assert_eq!(super::dump(&got), row[2], "{}", row[1]);
    }
    for row in rows("textarea") {
        let got =
            wc_sanitize_textarea_with(&unhex(row[1]), &mut |line| Ok(line.to_string())).unwrap();
        assert_eq!(hex(&got), row[2]);
    }
}

#[test]
fn entities_match_php() {
    for row in rows("entity") {
        let text = unhex(row[1]);
        assert_eq!(hex(&html_entity_decode(&text)), row[2], "{text:?}");
        assert_eq!(hex(&htmlspecialchars(&text)), row[3], "{text:?}");
    }
    let _ = Prop::Null;
}
