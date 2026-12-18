// SPDX-License-Identifier: GPL-3.0-only

//! The patterns as PCRE matches them; the saved files themselves are
//! checked against PHP's in the crate's golden tests.

use super::*;

#[test]
fn the_default_comment_is_replaced_in_any_case() {
    let code = "a /* ADD your javascript code here x End Of Comment */ b /* Add your JavaScript code here y End of comment */ c";
    assert_eq!(
        replace_default_comment(code),
        "a /* Default comment here */ b /* Default comment here */ c"
    );
    let open = "/* Add your JavaScript code here, never closed";
    assert_eq!(replace_default_comment(open), open);
    assert_eq!(replace_default_comment(""), "");
}

#[test]
fn comments_are_stripped_shortest_first() {
    assert_eq!(strip_comments("a/*x*/b/**/c/*/d*/e"), "abce");
    assert_eq!(strip_comments("a/* open"), "a/* open");
    assert_eq!(strip_comments("é/*ü*/ö"), "éö");
}

#[test]
fn script_tags_need_a_boundary_a_close_and_its_end() {
    assert!(has_script_tag("<SCRIPT>x</Script>"));
    assert!(has_script_tag("<script async src=\"a\"></script>"));
    assert!(has_script_tag("<scripts><script>x</script>"));
    assert!(!has_script_tag("<scripts>x</script>"));
    assert!(!has_script_tag("<script_>x</script>"));
    assert!(!has_script_tag("<script9>x</script>"));
    assert!(!has_script_tag("<script x</script"));
    assert!(!has_script_tag("<script>x"));
    assert!(!has_script_tag("<script"));
    assert!(!has_script_tag("</script><script>"));
    assert!(has_script_tag("<script\n>\n</script>"));
}

#[test]
fn jquery_is_a_call_or_a_member() {
    assert!(mentions_jquery("jQuery(function(){})"));
    assert!(mentions_jquery("JQUERY \t\n\x0b\x0c\r.ajax"));
    assert!(mentions_jquery("jquery jquery("));
    assert!(!mentions_jquery("jquery x("));
    assert!(!mentions_jquery("jquery"));
    assert!(!mentions_jquery("$( 'body' )"));
    assert!(!mentions_jquery("jquery\u{a0}("));
}

#[test]
fn css_files_wrap_their_code_as_it_is() {
    assert_eq!(
        saved_file("css", "/* kept */ a{}", "fr_FR"),
        format!("{START}<style type=\"text/css\">\n/* kept */ a{{}}</style>\n{END}")
    );
}

#[test]
fn js_files_lose_comments_outside_english_and_with_a_script_tag() {
    let wrapped =
        |code: &str| format!("{START}<script type=\"text/javascript\">\n{code}</script>\n{END}");
    assert_eq!(saved_file("js", "a/*c*/b", "en_GB"), wrapped("a/*c*/b"));
    assert_eq!(saved_file("js", "a/*c*/b", "fr_FR"), wrapped("ab"));
    assert_eq!(saved_file("js", "a/*c*/b", "en"), wrapped("ab"));
    assert_eq!(saved_file("js", "a/*c*/b", ""), wrapped("ab"));
    assert_eq!(
        saved_file("js", "<script>/*c*/x</script>", "en_US"),
        format!("{START}<script>x</script>{END}")
    );
    let comment = "/* Add your JavaScript code here <script></script> End of comment */";
    assert_eq!(
        saved_file("js", comment, "en_US"),
        wrapped("/* Default comment here */")
    );
}

#[test]
fn short_names_drop_the_version_to_the_end_of_the_line() {
    assert_eq!(short_name("12.css?v=345"), "12");
    assert_eq!(short_name("a.css?v=1.css?v=2"), "a");
    assert_eq!(short_name("a.css?v=1\n"), "a\n");
    assert_eq!(short_name("a.css?v=1\nb.css?v=2"), "a.css?v=1\nb");
    assert_eq!(short_name("a.css?v=1\nb\n"), "a.css?v=1\nb\n");
    assert_eq!(short_name("a.css?v=1\n\n"), "a.css?v=1\n\n");
    assert_eq!(short_name("12.css"), "12.css");
}

#[test]
fn intval_reads_php_s_leading_number() {
    let cases = [
        ("2929.html", 2929),
        ("  \t\n\r\x0b\x0c12.js", 12),
        ("+7x", 7),
        ("-7x", -7),
        ("x12", 0),
        ("", 0),
        ("-", 0),
        (".", 0),
        (".5", 0),
        ("12.9.css", 12),
        ("12.", 12),
        ("1e3.css", 1000),
        ("1e+2", 100),
        ("15e-1", 1),
        ("1e", 1),
        ("1e+", 1),
        ("-1.5e2", -150),
        ("99999999999999999999", i64::MAX),
        ("-99999999999999999999", i64::MIN),
        ("1e30", i64::MAX),
        ("-1e30", i64::MIN),
        ("1e999", 0),
        ("12.e3.css", 12000),
        (".5e1", 5),
        ("1.25e2", 125),
        (".e5", 0),
    ];
    for (text, value) in cases {
        assert_eq!(intval(text), value, "{text:?}");
    }
}
