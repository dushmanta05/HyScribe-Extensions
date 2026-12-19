// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{json, rows};

#[test]
fn content_is_rendered_as_php_renders_it() {
    let cases = rows("shortcode");
    assert_eq!(cases.len(), 43);
    for case in cases {
        let content = json(case[0]).text();
        // The host runs the outer `do_shortcode()`, as WordPress's own.
        assert_eq!(do_shortcode(&content), json(case[1]).text(), "{content:?}");
    }
}

#[test]
fn attributes_are_read_as_php_reads_them() {
    let cases = rows("atts");
    assert_eq!(cases.len(), 43);
    for case in cases {
        let text = json(case[0]).text();
        assert_eq!(parse_atts(&text), json(case[1]), "{text:?}");
    }
}

#[test]
fn an_escape_to_invalid_utf8_is_empty() {
    assert_eq!(
        parse_atts(r#"a="\xff" b="\x41""#),
        json(r#"{"a":"","b":"A"}"#)
    );
}

#[test]
fn a_tag_led_by_a_shortcode_runs_it_before_its_brackets_are_encoded() {
    assert!(bracket_tag("<[ps2id]>"));
    assert!(bracket_tag("< \t[[ps2id id=x]]>"));
    assert!(!bracket_tag("<[]>"));
    assert!(!bracket_tag("<[ps2id"));
    assert!(!bracket_tag("<[a[b]>"));
    assert!(!bracket_tag("<b [c]>"));
    let content = "[ps2id_wrap id=w]<[ps2id id=x]> <[x]>[/ps2id_wrap]";
    let made = do_shortcode(content);
    assert_eq!(made, "<div id=\"w\"><<a id=\"x\"></a>> <[x]></div>");
    let top = do_shortcode("<[ps2id id=x]>");
    assert_eq!(top, "<<a id=\"x\"></a>>");
}

#[test]
fn html_is_split_as_wordpress_splits_it() {
    let pieces = html_split("a<b>c<!-- d --><![CDATA[ e ]]><f");
    assert_eq!(
        pieces,
        [
            "a",
            "<b>",
            "c",
            "<!-- d -->",
            "",
            "<![CDATA[ e ]]>",
            "",
            "<f",
            ""
        ]
    );
    assert_eq!(html_split("<!--x"), ["", "<!--x", ""]);
    assert_eq!(html_split("<![CDATA[x"), ["", "<![CDATA[x", ""]);
    assert_eq!(html_split("<!-->"), ["", "<!-->", ""]);
    assert_eq!(html_split("<!-x>"), ["", "<!-x>", ""]);
    assert_eq!(html_split("<!-- a>b -->c"), ["", "<!-- a>b -->", "c"]);
    assert_eq!(html_split("<![CDATA[a>b]]>c"), ["", "<![CDATA[a>b]]>", "c"]);
}

#[test]
fn content_without_the_plugin_s_tags_is_left_as_it_is() {
    for content in [
        "no brackets &#91;",
        "[other] &#91;",
        "[/ps2id]",
        "[ps2id",
        "[ps2id_wrap2]",
    ] {
        assert_eq!(do_shortcode(content), content);
    }
    assert_eq!(tags_in("[ps2id_wrap][ps2id"), ["ps2id", "ps2id_wrap"]);
    assert_eq!(tags_in("[[ps2id=x"), ["ps2id"]);
    assert_eq!(tags_in("[ps2id-x"), Vec::<&str>::new());
}

#[test]
fn escaped_and_unclosed_brackets_keep_their_brackets() {
    assert_eq!(do_shortcode("[[ps2id id=a]"), "[<a id=\"a\"></a>");
    assert_eq!(do_shortcode("[ps2id id=a]]"), "<a id=\"a\"></a>]");
    assert_eq!(do_shortcode("[ps2id id=a"), "[ps2id id=a");
    assert_eq!(do_shortcode("[ps2id/ id=a/]"), "<a id=\"a\"></a>");
    assert_eq!(
        do_shortcode("[ps2id id=a /x]y[/ps2id]"),
        "<div id=\"a\">y</div>"
    );
}

#[test]
fn a_tag_with_one_bracket_has_it_encoded_and_put_back() {
    assert_eq!(
        do_shortcode("<a title=\"[\">[ps2id id=a/]"),
        "<a title=\"[\"><a id=\"a\"></a>"
    );
    // Encoded, a lone bracket in a tag starts or ends no shortcode.
    assert_eq!(do_shortcode("<a [ps2id id=x>y]"), "<a [ps2id id=x>y]");
    assert_eq!(do_shortcode("[ps2id id=a<b]>"), "[ps2id id=a<b]>");
}
