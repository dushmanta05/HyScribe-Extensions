// SPDX-License-Identifier: AGPL-3.0-or-later

//! Page scroll to id 1.7.9 ported to HyScribe (ADR 0022): its script and
//! the settings it reads, the menu links' attributes, the dummy offset
//! element, the shortcodes `[ps2id]` and `[ps2id_wrap]`, the option's
//! upgrade and the settings page. Its widget, editor buttons, block
//! editor assets and help tabs are not ported.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::assets::{self, Asset, AssetKind};
use hyscribe_sdk::{
    Plugin, SdkError, Value, admin as pages, context, format as esc, hooks, options, shortcodes,
    site, superglobals, urls, wp,
};

pub mod admin;
pub mod front;
pub mod settings;
pub mod shortcode;
pub mod url;
pub mod val;

use front::First;
use settings::{OLD, OPTION, SLUG, Stored, VERSION, VERSION_OPTION};
use val::Val;

/// The settings page's screen.
pub const SCREEN: &str = "settings_page_page-scroll-to-id";

/// The plugin's file, as WordPress names it.
const FILE: &str = "page-scroll-to-id/malihu-pagescroll2id.php";

hyscribe_sdk::callbacks! {
    enum Cb {
        Upgrade => on_upgrade,
        Enqueue => on_enqueue,
        Unbind => on_unbind,
        Footer => on_footer,
        Menu => on_menu,
        Links => on_links,
        AdminAssets => on_admin_assets,
        Page => on_page,
        Field => on_field,
        Sanitize => on_sanitize,
        Ps2id => on_ps2id,
        Wrap => on_wrap,
    }
}

type Answer = Result<Value, String>;

fn why(error: SdkError) -> String {
    format!("{error:?}")
}

/// A host value as PHP holds it.
pub fn val(value: Value) -> Val {
    match value {
        Value::Null => Val::Null,
        Value::Bool(b) => Val::Bool(b),
        Value::Int(n) => Val::Int(n),
        Value::Float(f) => Val::Float(f),
        Value::Text(text) => Val::Str(text),
        Value::Json(json) => Val::parse_json(&json).unwrap_or(Val::Null),
    }
}

/// A PHP value as the host takes it.
pub fn value(val: &Val) -> Value {
    match val {
        Val::Null => Value::Null,
        Val::Bool(b) => Value::Bool(*b),
        Val::Int(n) => Value::Int(*n),
        Val::Float(f) => Value::Float(*f),
        Val::Str(text) => Value::Text(text.clone()),
        Val::Arr(_) => Value::Json(val.json()),
    }
}

/// An option as stored, none when it is not.
fn stored(name: &str) -> Result<Option<Val>, String> {
    options::get(name).map(|held| held.map(val)).map_err(why)
}

fn first_arg(args: Vec<Value>) -> Val {
    args.into_iter().next().map(val).unwrap_or(Val::Null)
}

fn script(handle: &str, src: &str, deps: &[&str]) -> Asset {
    Asset {
        kind: AssetKind::Script,
        handle: handle.into(),
        src: src.into(),
        deps: deps.iter().map(|dep| String::from(*dep)).collect(),
        version: Some(VERSION.into()),
        placement: "true".into(),
    }
}

fn style(handle: &str, src: &str) -> Asset {
    Asset {
        kind: AssetKind::Style,
        handle: handle.into(),
        src: src.into(),
        deps: Vec::new(),
        version: None,
        placement: "all".into(),
    }
}

/// Registers and enqueues `asset`.
fn add(asset: &Asset) -> Result<(), SdkError> {
    assets::register(asset).and_then(|()| assets::enqueue(asset.kind, &asset.handle))
}

/// `upgrade_plugin()` on `admin_init`.
fn on_upgrade(_: Vec<Value>) -> Answer {
    // Read all at once; `settings::upgrade` uses the old options and the
    // instances only where PHP reads them.
    let names = [VERSION_OPTION, OPTION]
        .into_iter()
        .chain(OLD.map(|(name, _)| name));
    let read = names.map(stored).collect::<Result<Vec<_>, _>>()?;
    let mut read = read.into_iter();
    let version = read.next().flatten();
    let instances = read.next().flatten();
    let old = read.collect();
    let instances = instances.filter(|_| version.as_ref() != Some(&Val::str(VERSION)));
    let done = settings::upgrade(&Stored {
        version,
        instances,
        old,
    });
    let text = Value::Text(VERSION.into());
    if done.add_version {
        options::add(VERSION_OPTION, &text, Some(false)).map_err(why)?;
    }
    if done.delete_old {
        for (name, _) in OLD {
            options::delete(name).map_err(why)?;
        }
    }
    let mut sets = Vec::new();
    if let Some(instances) = &done.instances {
        sets.push((OPTION, value(instances), None));
    }
    if done.update_version {
        sets.push((VERSION_OPTION, text, Some(false)));
    }
    for (name, given, autoload) in sets {
        options::set(name, &given, autoload).map_err(why)?;
    }
    Ok(Value::Null)
}

/// `enqueue_scripts()`: jQuery, the script and its settings.
fn on_enqueue(_: Vec<Value>) -> Answer {
    let params = front::params(stored(OPTION)?.as_ref());
    assets::enqueue(AssetKind::Script, "jquery")
        .and_then(|()| {
            add(&script(
                front::SCRIPT,
                "js/page-scroll-to-id.min.js",
                &["jquery"],
            ))
        })
        .and_then(|_| assets::localize(front::SCRIPT, "mPS2id_params", &params.json()))
        .map(|_| Value::Null)
        .map_err(why)
}

/// The unbind script, at 99 on `wp_enqueue_scripts`.
fn on_unbind(_: Vec<Value>) -> Answer {
    let first = First::of(stored(OPTION)?.as_ref());
    let selector = first.unbind_selector().unwrap_or(Val::Null);
    let src = "js/jquery.malihu.PageScroll2id-unbind-defer.js";
    let unbind = script(front::UNBIND, src, &["jquery", front::SCRIPT]);
    let params = front::unbind_params(selector);
    add(&unbind)
        .and_then(|()| assets::localize(front::UNBIND, "mPS2id_unbindScriptParams", &params.json()))
        .map(|_| Value::Null)
        .map_err(why)
}

/// `dummy_offset_element()` at 99 on `wp_footer`.
fn on_footer(_: Vec<Value>) -> Answer {
    // The host does not serve `is_admin_bar_showing()` yet: no bar then.
    let bar = context::is("is_admin_bar_showing", &[]).unwrap_or(false);
    let markup = front::dummy_offset(bar);
    wp::wp_kses(&markup, front::DUMMY_ALLOWED)
        .map(Value::Text)
        .map_err(why)
}

/// `wp_menu_links_custom_atts()` on `nav_menu_link_attributes`.
fn on_menu(args: Vec<Value>) -> Answer {
    let mut args = args.into_iter().map(val);
    let atts = args.next().unwrap_or(Val::Null);
    let item = args.next().unwrap_or(Val::Null);
    let classes = item.get("classes").cloned().unwrap_or(Val::Null);
    Ok(value(&front::menu_attributes(atts, &classes)))
}

/// `add_plugin_action_links()`.
fn on_links(args: Vec<Value>) -> Answer {
    let links = first_arg(args);
    let url = urls::admin_url(&format!("options-general.php?page={SLUG}"), None).map_err(why)?;
    let url = esc::esc_url(&url, None).map_err(why)?;
    Ok(value(&admin::links(&links, &url)))
}

/// `enqueue_admin_styles()` and `enqueue_admin_scripts()`.
fn on_admin_assets(args: Vec<Value>) -> Answer {
    let screen = first_arg(args).text();
    let general = style("page-scroll-to-id-admin-styles-gen", "css/admin-gen.css");
    add(&general).map_err(why)?;
    if screen != SCREEN {
        return Ok(Value::Null);
    }
    let script = script(
        "page-scroll-to-id-admin-script",
        "js/admin.js",
        &["jquery", "jquery-ui-sortable"],
    );
    let params = r#"{"id":"mPS2id_form","db_prefix":"page_scroll_to_id_","sc_prefix":"ps2id"}"#;
    add(&style("page-scroll-to-id-admin-styles", "css/admin.css"))
        .and_then(|()| assets::enqueue(AssetKind::Script, "jquery-ui-sortable"))
        .and_then(|()| add(&script))
        .and_then(|()| assets::localize("page-scroll-to-id-admin-script", "_adminParams", params))
        .map(|_| Value::Null)
        .map_err(why)
}

/// `display_plugin_admin_page()`.
fn on_page(_: Vec<Value>) -> Answer {
    let (sections, _) = admin::registrations(stored(OPTION)?.as_ref());
    let fields = pages::settings_fields(SLUG).map_err(why)?;
    let printed = pages::do_settings_sections::<PageScroll>(SLUG);
    let version = site::get_bloginfo("version").map_err(why)?;
    let page = admin::page(&admin::Page {
        fields: &String::from_utf8_lossy(&fields),
        total: sections.len(),
        sections: &String::from_utf8_lossy(&printed),
        submit: pages::SUBMIT_BUTTON,
        version: &esc::esc_attr(&version),
    });
    Ok(Value::Text(page))
}

/// `instance_field_callback()`.
fn on_field(args: Vec<Value>) -> Answer {
    let html = admin::field_html(&first_arg(args));
    wp::wp_kses(&html, admin::FIELD_ALLOWED)
        .map(Value::Text)
        .map_err(why)
}

/// `validate_plugin_settings()`, which the plugin runs on `$_POST` before
/// `options.php` saves it: the form's instances, or the value as sent.
fn on_sanitize(args: Vec<Value>) -> Answer {
    let given = first_arg(args);
    let post = superglobals::post().map_err(why)?;
    let post = Val::parse_json(&post).unwrap_or(Val::Null);
    let mut sanitize = |text: &str| wp::sanitize_text_field(text).unwrap_or_default();
    let made = settings::validate(&post, &mut sanitize);
    Ok(value(&made.unwrap_or(given)))
}

/// The shortcode's attributes and content.
fn shortcode_args(args: Vec<Value>) -> (Val, String) {
    let mut args = args.into_iter().map(val);
    let atts = args.next().unwrap_or(Val::Null);
    (
        atts,
        args.next()
            .map(|content| content.text())
            .unwrap_or_default(),
    )
}

fn on_ps2id(args: Vec<Value>) -> Answer {
    let (atts, content) = shortcode_args(args);
    Ok(Value::Text(shortcode::shortcode("ps2id", &atts, &content)))
}

fn on_wrap(args: Vec<Value>) -> Answer {
    let (atts, content) = shortcode_args(args);
    Ok(Value::Text(shortcode::shortcode(
        "ps2id_wrap",
        &atts,
        &content,
    )))
}

/// The settings sections and fields of the stored option.
fn register_settings(instances: Option<&Val>) -> Result<(), SdkError> {
    pages::register_setting(SLUG, OPTION, "{}", Some(Cb::Sanitize as u32))?;
    let (sections, fields) = admin::registrations(instances);
    for section in &sections {
        pages::add_settings_section(section, "", None, SLUG)?;
    }
    for field in &fields {
        let args = field.args.json();
        pages::add_settings_field(
            &field.id,
            &field.title,
            Cb::Field,
            SLUG,
            &field.section,
            &args,
        )?;
    }
    Ok(())
}

/// The plugin.
pub struct PageScroll;

impl Plugin for PageScroll {
    fn init() -> Result<(), String> {
        let instances = stored(OPTION)?;
        let first = First::of(instances.as_ref());
        let mut done = Vec::from([
            hooks::on_action("admin_init", Cb::Upgrade, 10, 0),
            hooks::on_action("admin_enqueue_scripts", Cb::AdminAssets, 10, 1),
            hooks::on_action("wp_enqueue_scripts", Cb::Enqueue, 10, 0),
            hooks::on_filter(&format!("plugin_action_links_{FILE}"), Cb::Links, 10, 1),
            pages::add_options_page(
                "Page scroll to id",
                "Page scroll to id",
                "manage_options",
                SLUG,
                Cb::Page,
            ),
            register_settings(instances.as_ref()),
        ]);
        // `add_plugin_shortcode()` adds them once for each instance.
        if instances != Some(Val::Arr(Vec::new())) {
            done.push(shortcodes::register("ps2id", Cb::Ps2id));
            done.push(shortcodes::register("ps2id_wrap", Cb::Wrap));
        }
        if first.menu_links() {
            done.push(hooks::on_filter(
                "nav_menu_link_attributes",
                Cb::Menu,
                10,
                3,
            ));
        }
        if first.dummy_offset() {
            done.push(hooks::on_action("wp_footer", Cb::Footer, 99, 0));
        }
        if first.unbind_selector().is_some() {
            done.push(hooks::on_action("wp_enqueue_scripts", Cb::Unbind, 99, 0));
        }
        done.into_iter()
            .collect::<Result<Vec<()>, SdkError>>()
            .map(|_| ())
            .map_err(why)
    }

    // The plugin has no activation or deactivation hooks: its options are
    // written on the next `admin_init`.
    fn activate() -> Result<(), String> {
        Ok(())
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn uninstall() -> Result<(), String> {
        for name in [OPTION, VERSION_OPTION] {
            options::delete(name).map_err(why)?;
        }
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Cb::invoke(callback, args)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::PageScroll);
}

#[cfg(test)]
mod golden;
#[cfg(test)]
mod tests;
