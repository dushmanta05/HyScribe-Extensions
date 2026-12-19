// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{Fake, hex_bytes, rows};

/// `fe_csv_cases()`: form and variant.
const CASES: [(u64, &str); 7] = [
    (7001, ""),
    (7002, ""),
    (7002, "semicolon"),
    (7002, "filter"),
    (7002, "underscore"),
    (7003, ""),
    (7004, ""),
];

#[test]
fn exports_write_what_php_writes() {
    let cases = rows("csv.tsv", "csv");
    assert_eq!(cases.len(), CASES.len());
    for (case, (form, variant)) in cases.iter().zip(CASES) {
        let mut fake = Fake::new();
        fake.variant = variant.into();
        if variant == "semicolon" {
            fake.delimiter = ";".into();
        }
        let php = hex_bytes(&case[1]);
        match export(&fake, form) {
            Load::Csv(name, body) => {
                assert_eq!(name, "cfdb7-2026-12-19.csv");
                assert_eq!(
                    String::from_utf8(body).unwrap(),
                    String::from_utf8(php).unwrap(),
                    "{}",
                    case[0]
                );
            }
            Load::Die(message, title, status) => {
                assert_eq!([b"\0die:".as_slice(), message.as_bytes()].concat(), php);
                assert_eq!((title.as_str(), status), ("", 500));
            }
            Load::Show => unreachable!(),
        }
    }
}

#[test]
fn a_delimiter_of_more_than_one_byte_is_a_fatal_error() {
    let mut fake = Fake::new();
    fake.delimiter = ";;".into();
    assert_eq!(export(&fake, 7002), admin::fatal());
    fake.delimiter = String::new();
    assert_eq!(export(&fake, 7002), admin::fatal());
}

#[test]
fn a_newest_entry_that_cannot_be_read_is_a_fatal_error() {
    let fake = Fake::new();
    fake.set_value(109, "s:3:\"abc\";");
    assert_eq!(export(&fake, 7002), admin::fatal());
}

#[test]
fn a_batch_of_exactly_a_thousand_has_no_empty_heading_after_it() {
    let fake = Fake::new();
    fake.delete(1110);
    let Load::Csv(_, body) = export(&fake, 7003) else {
        unreachable!()
    };
    let bom = body.windows(3).filter(|w| *w == [0xEF, 0xBB, 0xBF]).count();
    assert_eq!(bom, 1);
}

#[test]
fn fields_are_quoted_as_fputcsv_quotes_them() {
    let mut out = Vec::new();
    let fields = [
        "a".into(),
        "b c".into(),
        "d\"e".into(),
        "f\tg".into(),
        "h\ri".into(),
        "j|k".into(),
        String::new(),
    ];
    line(&mut out, &fields, b'|');
    assert_eq!(out, b"a|\"b c\"|\"d\"\"e\"|\"f\tg\"|\"h\ri\"|\"j|k\"|\n");
}

#[test]
fn headings_take_out_what_php_takes_out() {
    assert_eq!(heading("form_id"), "Id");
    assert_eq!(heading("form_date"), "Date");
    assert_eq!(heading("your-file_2cfdb7_file"), "File 2");
    assert_eq!(heading("cfdb7_status"), "Status");
}

#[test]
fn only_values_a_spreadsheet_would_run_are_quoted() {
    for start in ["=", "+", "-", "@", ";"] {
        assert_eq!(escape(format!("{start}1")), format!("\"{start}1\""));
    }
    assert_eq!(escape("1=1".into()), "1=1");
}

#[test]
fn a_list_is_joined_and_a_field_named_form_id_wins() {
    let fake = Fake::odd();
    let Load::Csv(_, body) = export(&fake, 7004) else {
        unreachable!()
    };
    let body = String::from_utf8(body).unwrap();
    assert_eq!(
        body,
        "\u{feff}Id,Date,Status,Posts,List\nx,\"2026-12-19 10:00:00\",unread,3,\"A, B\"\n"
    );
}

#[test]
fn every_thousand_has_its_own_heading() {
    let fake = Fake::new();
    for n in 0..1000 {
        fake.insert(
            7003,
            &format!("a:1:{{s:4:\"text\";s:1:\"{}\";}}", n % 10),
            "2026-11-20 00:00:00",
        );
    }
    let Load::Csv(_, body) = export(&fake, 7003) else {
        unreachable!()
    };
    let bom = body.windows(3).filter(|w| *w == [0xEF, 0xBB, 0xBF]).count();
    assert_eq!(bom, 3);
}
