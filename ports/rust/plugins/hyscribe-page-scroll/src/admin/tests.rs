// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{STATES, in_state, json, option, rows, text};

#[test]
fn the_sections_and_fields_are_php_s() {
    for state in STATES {
        let (sections, fields) = registrations(option(state).as_ref());
        let golden: Vec<String> = in_state("section", state)
            .iter()
            .map(|row| row[0].into())
            .collect();
        assert_eq!(sections, golden, "{state}");
        let golden = in_state("field", state);
        assert_eq!(fields.len(), golden.len(), "{state}");
        for (field, row) in fields.iter().zip(golden) {
            assert_eq!(field.section, row[0]);
            assert_eq!(field.id, row[1]);
            assert_eq!(field.title, text(row[2]));
            assert_eq!(field.args, json(row[3]), "{state} {}", field.id);
            assert_eq!(
                field_html(&field.args),
                text(row[4]),
                "{state} {}",
                field.id
            );
        }
    }
}

#[test]
fn a_field_lacking_its_metadata_takes_the_last_field_s() {
    let stored = json(
        r#"{"a":{"one":{"id":"x","field_type":"checkbox","label":"L"},"two":"text","three":{"id":"y"}},"b":"text"}"#,
    );
    let (sections, fields) = registrations(Some(&stored));
    assert_eq!(
        sections,
        [
            "page_scroll_to_id_settings_section0",
            "page_scroll_to_id_settings_section1"
        ]
    );
    let ids: Vec<&str> = fields.iter().map(|field| field.id.as_str()).collect();
    assert_eq!(ids, ["x", "x", "y"]);
    assert_eq!(fields[2].title, "L");
    assert_eq!(fields[2].args.get("label_for"), Some(&Val::Null));
    assert_eq!(
        registrations(Some(&Val::str("x"))),
        (Vec::new(), Vec::new())
    );
}

#[test]
fn every_kind_of_field_is_made_as_php_makes_it() {
    let field = |json_args: &str| field_html(&json(json_args));
    assert_eq!(
        field(
            r#"{"field_type":"textarea","id":"t","value":"v","wrapper":"div","field_info":"i","description":"d"}"#
        ),
        "<div><textarea id=\"t\" name=\"t\" rows=\"10\" cols=\"50\" class=\"large-text code\">v</textarea> </div><span>i</span> <p class=\"description\">d</p>"
    );
    assert_eq!(
        field(r#"{"field_type":"hidden","id":"h","value":5}"#),
        "<input type=\"hidden\" id=\"h\" name=\"h\" value=\"5\" /> "
    );
    assert_eq!(field(r#"{"field_type":"other","id":"o"}"#), "");
    assert_eq!(
        field(r#"{"field_type":true,"id":"b","value":null}"#),
        "<input type=\"text\" id=\"b\" name=\"b\" value=\"\" class=\"regular-text code\" /> "
    );
    assert_eq!(field(r#"{"field_type":false}"#), "");
    assert_eq!(field(r#"{"field_type":null}"#), "");
    assert_eq!(field(r#"{"field_type":[]}"#), "");
    assert_eq!(field(r#"{"field_type":0}"#), "");
    assert_eq!(
        field(r#"{"field_type":"checkbox","id":"c","value":"true"}"#),
        "<input type=\"checkbox\" id=\"c\" name=\"c\" value=\"true\"  checked='checked' /> "
    );
    assert_eq!(
        field(r#"{"field_type":"radio","id":"r","values":"a,a,b","radio_labels":"A","value":"a"}"#),
        "<label title=\"a\"><input type=\"radio\" name=\"r\" value=\"a\"  checked='checked' /> <span>A</span> </label> <br /><label title=\"a\"><input type=\"radio\" name=\"r\" value=\"a\"  checked='checked' /> <span></span> </label> <br /><label title=\"b\"><input type=\"radio\" name=\"r\" value=\"b\"  /> <span></span> </label> "
    );
    assert_eq!(
        field(r#"{"field_type":"radio","id":"r","values":"a,b,a"}"#),
        "<label title=\"a\"><input type=\"radio\" name=\"r\" value=\"a\"  /> <span></span> </label> <label title=\"b\"><input type=\"radio\" name=\"r\" value=\"b\"  /> <span></span> </label> <br /><label title=\"a\"><input type=\"radio\" name=\"r\" value=\"a\"  /> <span></span> </label> "
    );
    assert!(loose_eq(&Val::Int(1), "1.0"));
    assert!(!loose_eq(&Val::Int(1), "2"));
    assert!(loose_eq(&Val::Float(1.5), "1.5"));
    assert!(!loose_eq(&Val::Int(1), "a"));
    assert!(loose_eq(&Val::Null, ""));
    assert!(loose_eq(&Val::Bool(false), "0"));
}

/// The page PHP printed, its banners and donation form left out.
fn without_promotions(page: &str) -> String {
    let mut page = page.to_string();
    for (start, end) in [
        ("\t\t\t<div class=\"plugin-body-section-2\">", "</div>\n\n"),
        ("\t\t<div class=\"donate\">", "</div>\n"),
    ] {
        let from = page.find(start).unwrap();
        let to = from + page.get(from..).unwrap().find(end).unwrap() + end.len();
        page.replace_range(from..to, "");
    }
    page
}

#[test]
fn the_page_is_php_s_without_its_promotions() {
    for state in STATES {
        let fields = text(in_state("settings_fields", state)[0][0]);
        let sections = text(in_state("sections", state)[0][0]);
        let total = in_state("section", state).len();
        let made = page(&Page {
            fields: &fields,
            total,
            sections: &sections,
            submit: hyscribe_sdk::admin::SUBMIT_BUTTON,
            version: "7.2",
        });
        let golden = text(in_state("page", state)[0][0]);
        assert_eq!(made, without_promotions(&golden), "{state}");
    }
    let parts = Page {
        fields: "{version}",
        total: 0,
        sections: "{",
        submit: "",
        version: "v",
    };
    assert!(page(&parts).contains("{version}\n"));
    assert_eq!(fill("{fields}{x}{version}{", &parts), "{version}{x}v{");
}

#[test]
fn the_action_links_are_php_s() {
    let cases = rows("links");
    assert_eq!(cases.len(), 2);
    let url = "http://127.0.0.1:18077/wp-admin/options-general.php?page=page-scroll-to-id";
    for case in cases {
        assert_eq!(links(&json(case[0]), url), json(case[1]));
    }
    assert_eq!(links(&Val::Null, "u").entries().len(), 2);
}
