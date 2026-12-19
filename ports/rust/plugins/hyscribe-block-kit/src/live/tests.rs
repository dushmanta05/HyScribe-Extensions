// SPDX-License-Identifier: AGPL-3.0-or-later

//! What the recorded pages leave out: a theme whose blocks render after the
//! head, renders outside a page view, other extensions' answers and a host
//! that fails.

use hyscribe_sdk::Plugin;
use hyscribe_sdk::test::Host;

use super::*;
use crate::tests::{printed, site_for};

fn slider(host: &Host<BlockKit>) -> Value {
    host.filter(
        "render_block_getwid/media-text-slider",
        Value::from("<div>"),
        &[],
    )
}

fn styles(host: &Host<BlockKit>) -> Vec<String> {
    host.state(|s| {
        let styles = s
            .enqueued
            .iter()
            .filter(|(kind, _)| *kind == AssetKind::Style);
        styles.map(|(_, handle)| handle.clone()).collect()
    })
}

#[test]
fn blocks_rendered_after_the_head_take_the_vendors_in_the_block_s_order() {
    let host = site_for("none");
    host.action("wp_enqueue_scripts", &[]);
    assert_eq!(slider(&host), Value::from("<div>"));
    assert_eq!(
        styles(&host),
        [
            "getwid-blocks-common",
            "animate",
            "slick",
            "slick-theme",
            SLIDER.style
        ]
    );
}

#[test]
fn a_second_slider_adds_nothing_twice() {
    let host = site_for("slider");
    slider(&host);
    slider(&host);
    host.action("wp_enqueue_scripts", &[]);
    let lines = host.state(|s| printed(s));
    assert_eq!(
        lines,
        crate::tests::golden("slider-two.lines")
            .lines()
            .collect::<Vec<_>>()
    );
    let inline = host.state(|s| s.inline.len());
    assert_eq!(inline, 1);
}

#[test]
fn a_render_outside_a_page_view_keeps_the_block() {
    let host = site_for("none");
    host.state(|s| {
        s.fails.insert("assets.enqueue");
    });
    assert_eq!(slider(&host), Value::from("<div>"));
    assert!(host.state(|s| s.enqueued.is_empty()));
    assert_eq!(
        BlockKit::invoke(Callback::Banner.into(), Vec::new()),
        Ok(Value::Null)
    );
}

#[test]
fn another_extension_may_disable_a_block() {
    let host = site_for("none");
    host.add("getwid/blocks/is_disabled", 10, |args| {
        Value::Bool(args.get(1) == Some(&Value::from("getwid/banner")))
    });
    let banner = host.filter("render_block_getwid/banner", Value::from("<div>"), &[]);
    assert_eq!(
        banner,
        Value::from("<!-- getwid/banner block is disabled -->\n")
    );
    let testimonial = host.filter("render_block_getwid/testimonial", Value::from("<div>"), &[]);
    assert_eq!(testimonial, Value::from("<div>"));
}

#[test]
fn the_notice_links_to_the_settings_tab_as_add_query_arg_joins_it() {
    let host = site_for("banner-disabled-admin");
    host.state(|s| {
        s.values.insert(
            "admin_url".into(),
            Value::from("/hs-admin/options-general?x=1"),
        );
        s.values.remove("esc_url");
        s.values.insert(
            "esc_url[Text(\"/hs-admin/options-general?x=1&page=getwid&active_tab=blocks\")]".into(),
            Value::from("linked"),
        );
    });
    let banner = host.filter("render_block_getwid/banner", Value::from("<div>"), &[]);
    assert_eq!(
        banner,
        Value::from(
            "<!-- getwid/banner block is disabled -->\n<p>Banner block is disabled in plugin settings. <a href=\"linked\">Manage Blocks</a></p>"
        )
    );
}

#[test]
fn sprintf_takes_its_two_arguments_and_leaves_other_percents() {
    assert_eq!(sprintf("%2$s 100% %1$s%3$s %", "a", "b"), "b 100% a%3$s %");
}

/// Which of the slider, the testimonial and the enqueue fail on the site of
/// the page `name` after `run`, once `call` fails.
fn fails(name: &str, call: &'static str, run: impl Fn(&Host<BlockKit>)) -> [bool; 3] {
    let host = site_for(name);
    run(&host);
    host.state(|s| {
        s.fails.insert(call);
    });
    let slider = BlockKit::invoke(Callback::Slider.into(), vec![Value::from("<div>")]);
    let testimonial = BlockKit::invoke(Callback::Testimonial.into(), Vec::new());
    let enqueue = BlockKit::invoke(Callback::Enqueue.into(), Vec::new());
    [slider.is_err(), testimonial.is_err(), enqueue.is_err()]
}

#[test]
fn a_host_that_fails_is_reported() {
    let nothing = |_: &Host<BlockKit>| {};
    let head = |host: &Host<BlockKit>| {
        host.action("wp_enqueue_scripts", &[]);
    };
    let rendered = |host: &Host<BlockKit>| {
        slider(host);
    };
    let slick = |host: &Host<BlockKit>| {
        host.state(|s| {
            s.assets.push(Asset {
                kind: AssetKind::Script,
                handle: "slick".into(),
                src: String::new(),
                deps: Vec::new(),
                version: None,
                placement: String::new(),
            });
        });
    };
    for (name, call, failed) in [
        ("slider", "options.get", [true; 3]),
        ("slider", "assets.is", [true; 3]),
        ("slider", "assets.register", [true; 3]),
        ("slider-rtl", "assets.add-data", [true; 3]),
        ("slider", "context.conditional", [true, true, false]),
    ] {
        assert_eq!(fails(name, call, nothing), failed, "{name} {call}");
    }
    assert_eq!(fails("none", "assets.register", head), [true, true, false]);
    assert_eq!(
        fails("none", "assets.register", rendered),
        [false, true, true]
    );
    assert_eq!(fails("none", "assets.register", slick), [true; 3]);
    let host = site_for("slider");
    host.state(|s| {
        s.fails.insert("assets.add-inline");
    });
    assert!(BlockKit::invoke(Callback::Slider.into(), Vec::new()).is_err());
    let host = site_for("none-smooth");
    host.state(|s| {
        s.fails.insert("assets.add-inline");
    });
    assert!(BlockKit::invoke(Callback::Enqueue.into(), Vec::new()).is_err());
    let host = site_for("none");
    host.state(|s| {
        s.fails.insert("assets.enqueue");
    });
    assert!(BlockKit::invoke(Callback::Enqueue.into(), Vec::new()).is_err());
    for broken in ["admin_url", "esc_url"] {
        let host = site_for("slider-disabled-admin");
        host.state(|s| {
            s.values.remove(broken);
        });
        assert!(
            BlockKit::invoke(Callback::Slider.into(), Vec::new()).is_err(),
            "{broken}"
        );
    }
}

#[test]
fn hooks_that_cannot_be_added_are_reported() {
    let host = Host::<BlockKit>::new();
    host.state(|s| {
        s.fails.insert("hooks.add");
    });
    assert_eq!(
        host.init(),
        Err("SdkError::Failed(\"hooks.add failed in the test host\")".into())
    );
}
