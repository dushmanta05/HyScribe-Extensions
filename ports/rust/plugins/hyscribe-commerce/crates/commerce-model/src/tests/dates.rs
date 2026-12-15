// SPDX-License-Identifier: AGPL-3.0-or-later
use hyscribe_sdk::test::Host;

use super::{Dummy, hex, lines, unhex};
use crate::date::{
    Iso, WcDateTime, float_text, iso8601_timezone_to_offset, strtotime, wc_string_to_datetime,
};
use crate::php::{gmdate, gmmktime};

const HELPERS: &str = include_str!("../../tests/golden/helpers.tsv");
const SITE: &str = include_str!("../../tests/golden/site.tsv");

fn rows(tag: &str) -> Vec<Vec<&'static str>> {
    lines(HELPERS).filter(|row| row[0] == tag).collect()
}

#[test]
fn gmdate_matches_php() {
    for row in rows("gmdate") {
        let got = gmdate(&unhex(row[2]), row[1].parse().unwrap());
        assert_eq!(hex(&got), row[3], "{} {}", row[1], unhex(row[2]));
    }
}

#[test]
fn gmmktime_matches_php() {
    for row in rows("gmmktime") {
        let f: Vec<i64> = row[1].split(',').map(|n| n.parse().unwrap()).collect();
        assert_eq!(
            gmmktime(f[0], f[1], f[2], f[3], f[4], f[5]).to_string(),
            row[2],
            "{}",
            row[1]
        );
    }
}

#[test]
fn strtotime_matches_php() {
    let mut wrong = Vec::new();
    for row in rows("strtotime") {
        let got = strtotime(&unhex(row[1])).map_or("f".to_string(), |n| n.to_string());
        if got != row[2] {
            wrong.push(format!("{:?} php {} port {got}", unhex(row[1]), row[2]));
        }
    }
    assert!(
        wrong.is_empty(),
        "{} {:#?}",
        wrong.len(),
        &wrong[..wrong.len().min(60)]
    );
}

#[test]
fn iso_reader_matches_php() {
    for row in rows("iso") {
        let text = unhex(row[1]);
        let got = Iso::parse(&text).map_or("f".to_string(), |iso| iso.timestamp().to_string());
        assert_eq!(got, row[2], "{text:?}");
    }
    assert_eq!(iso8601_timezone_to_offset("Z"), 0);
}

#[test]
fn floats_print_as_php_prints_them() {
    for row in rows("float") {
        let float = match row[1] {
            "dNAN" => f64::NAN,
            "dINF" => f64::INFINITY,
            "d-INF" => f64::NEG_INFINITY,
            text => text[1..].parse().unwrap(),
        };
        assert_eq!(hex(&float_text(float)), row[2], "{}", row[1]);
    }
}

#[test]
fn site_dates_match_php() {
    host_rows(|host, row, offset_fact| {
        let input = unhex(row[3]);
        let local = unhex(row[4]);
        host.state(|state| {
            if !unhex(row[1]).is_empty() {
                state
                    .options
                    .insert("timezone_string".into(), unhex(row[1]).into());
            }
            state.dates.insert(
                format!("wp_date(\"Z\", Some({}))", row[7]),
                offset_fact.to_string(),
            );
            if !local.is_empty() {
                state.dates.insert(
                    format!("get_gmt_from_date({local:?}, \"Y-m-d H:i:s\")"),
                    unhex(row[5]),
                );
            }
        });
        let at = row[7].parse::<i64>().unwrap() + row[8].parse::<i64>().unwrap();
        host.state(|state| {
            state.dates.insert(
                format!("date_i18n(\"Y-m-d\", Some({at}), false)"),
                unhex(row[10]),
            );
            state.dates.insert(
                format!("date_i18n(\"F j, Y g:i a\", Some({at}), false)"),
                unhex(row[11]),
            );
        });
        let date = wc_string_to_datetime(&input).unwrap();
        assert_eq!(
            (date.timestamp.to_string(), date.offset.to_string()),
            (row[7].to_string(), row[8].to_string()),
            "{input:?}"
        );
        assert_eq!(hex(&date.to_atom()), row[9], "{input:?}");
        assert_eq!(hex(&date.date_i18n("Y-m-d").unwrap()), row[10]);
        assert_eq!(hex(&date.date_i18n("F j, Y g:i a").unwrap()), row[11]);
        assert_eq!(hex(&date.date("D, d M Y H:i")), row[12]);
    });
}

fn host_rows(check: impl Fn(&Host<Dummy>, &[&str], &str)) {
    for row in lines(SITE).filter(|row| row[0] == "datetime") {
        let host = Host::<Dummy>::new();
        check(&host, &row, row[6]);
    }
}

#[test]
fn date_at_asks_the_host_for_the_offset() {
    let host = Host::<Dummy>::new();
    host.state(|state| {
        state
            .dates
            .insert("wp_date(\"Z\", Some(5))".into(), "oops".into())
    });
    assert!(WcDateTime::at(5).is_err());
}
