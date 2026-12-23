// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP functions the port computes itself against what PHP answered
//! for the inputs of reference/units.php (tests/golden/units.tsv).

use alloc::string::{String, ToString};
use alloc::vec::Vec;

use super::pages::unescape;

#[test]
fn each_unit_answers_as_php_does() {
    let golden = include_str!("../../tests/golden/units.tsv");
    let mut checked = 0;
    for line in golden.lines() {
        let fields: Vec<&str> = line.split('\t').collect();
        let input = String::from_utf8(unescape(fields[2])).unwrap();
        let php = String::from_utf8(unescape(fields[3])).unwrap();
        let port = match fields[1] {
            "decode" => crate::entities::decode(&input),
            "seconds" => crate::structure::seconds(&input).to_string(),
            "year" => crate::structure::year(input.parse().unwrap()),
            _ => u8::from(crate::dynamic_css::has_bare_number(&input)).to_string(),
        };
        assert_eq!(port, php, "{} {input:?}", fields[1]);
        checked += 1;
    }
    assert!(checked > 100, "{checked}");
}
