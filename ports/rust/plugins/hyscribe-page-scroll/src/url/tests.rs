// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{json, rows};
use crate::val::Val;

#[test]
fn links_are_escaped_as_php_escapes_them() {
    let cases = rows("url");
    assert_eq!(cases.len(), 133);
    for case in cases {
        let url = json(case[0]).text();
        assert_eq!(esc_url_raw(&url), json(case[1]).text(), "{url:?}");
    }
}

/// The parts `parse_url()` finds, as text.
fn parts(url: &str) -> Option<[Option<String>; 5]> {
    let parsed = parse_url(url)?;
    let text = |span: Span| {
        span.and_then(|(from, to)| url.get(from..to))
            .map(String::from)
    };
    Some([
        text(parsed.scheme),
        text(parsed.user),
        text(parsed.pass),
        text(parsed.host),
        parsed.port.map(|port| port.to_string()),
    ])
}

#[test]
fn urls_are_parsed_as_php_parses_them() {
    let cases = rows("parse");
    assert_eq!(cases.len(), 64);
    for case in cases {
        let url = json(case[0]).text();
        let php = json(case[1]);
        let expected = (php != Val::Bool(false)).then(|| {
            ["scheme", "user", "pass", "host", "port"].map(|key| php.get(key).map(Val::text))
        });
        assert_eq!(parts(&url), expected, "{url:?}");
    }
}

#[test]
fn entities_and_nulls_are_read_as_kses_reads_them() {
    assert_eq!(scheme_bytes("&#38;#x41;"), b"a");
    assert_eq!(scheme_bytes("&#x26;#65;"), b"&#65;");
    assert_eq!(
        scheme_bytes("A &#9;\x0b\x0c\r\n\x01\\0\\\\00x\\1"),
        b"ax\\1"
    );
    assert_eq!(scheme_bytes("&#x4A;&#X4b;&#106"), b"jk&#106");
    assert_eq!(scheme_bytes("&#321;"), b"a");
    assert_eq!(no_null(b"\\"), b"\\");
    assert_eq!(
        close_colons("&#58&#x3A&#58;&#x3a;&#5&#x3"),
        "&#58;&#x3A;&#58;&#x3a;&#5&#x3"
    );
    assert_eq!(colon("a&#X03A;b"), Some((1, 8)));
    assert_eq!(colon("a&COLON;b"), Some((1, 8)));
    assert_eq!(colon("a&#x3b;b"), None);
}

#[test]
fn a_colon_is_found_past_other_letters() {
    assert_eq!(colon("é:"), Some((2, 3)));
}

#[test]
fn an_authority_with_a_colon_in_its_query_is_a_host() {
    let parsed = parse_url("//x?a:b").unwrap();
    assert_eq!(parsed.host, Some((2, 3)));
    assert_eq!(parsed.port, None);
}

#[test]
fn a_protocol_nested_six_times_empties_the_url() {
    assert_eq!(bad_protocol(&format!("{}x", "javascript:".repeat(5))), "x");
    assert_eq!(bad_protocol(&format!("{}x", "javascript:".repeat(6))), "");
}
