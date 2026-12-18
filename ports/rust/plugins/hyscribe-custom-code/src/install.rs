// SPDX-License-Identifier: GPL-3.0-only

//! `CustomCSSandJS_Install`: the snippets' post type and the Web Designer
//! role, and the Plugins screen's link to the snippets.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{SdkError, Value, auth, content, format as fmt, i18n, json, roles};

use crate::json::Json;

/// The capabilities of the post type, `custom_css` in each of WordPress's
/// post capability names.
pub const CAPABILITIES: [&str; 10] = [
    "edit_custom_css",
    "read_custom_css",
    "delete_custom_css",
    "edit_custom_csss",
    "edit_others_custom_csss",
    "publish_custom_csss",
    "delete_custom_csss",
    "delete_published_custom_csss",
    "delete_others_custom_csss",
    "edit_published_custom_csss",
];

/// The post type's `capabilities` argument.
const POST_CAPABILITIES: [(&str, &str); 12] = [
    ("edit_post", "edit_custom_css"),
    ("read_post", "read_custom_css"),
    ("delete_post", "delete_custom_css"),
    ("edit_posts", "edit_custom_csss"),
    ("edit_others_posts", "edit_others_custom_csss"),
    ("publish_posts", "publish_custom_csss"),
    ("read", "read"),
    ("delete_posts", "delete_custom_csss"),
    ("delete_published_posts", "delete_published_custom_csss"),
    ("delete_others_posts", "delete_others_custom_csss"),
    ("edit_published_posts", "edit_published_custom_csss"),
    ("create_posts", "edit_custom_csss"),
];

/// The role it adds.
const ROLE: &str = "css_js_designer";

/// `_x( $text, $context, 'custom-css-js' )` as a JSON string.
fn x(text: &str, context: &str) -> String {
    json::string(&i18n::translate_with_context(text, context))
}

/// `__( $text, 'custom-css-js' )` as a JSON string.
fn t(text: &str) -> String {
    json::string(&i18n::translate(text))
}

/// `register_post_type( 'custom-css-js', $args )` with the original's
/// arguments, in `init`.
pub fn register_post_type() -> Result<(), SdkError> {
    let labels = json::object(&[
        ("name", &x("Custom Code", "post type general name")),
        (
            "singular_name",
            &x("Custom Code", "post type singular name"),
        ),
        ("menu_name", &x("Custom CSS & JS", "admin menu")),
        ("name_admin_bar", &x("Custom Code", "add new on admin bar")),
        ("add_new", &x("Add Custom Code", "add new")),
        ("add_new_item", &t("Add Custom Code")),
        ("new_item", &t("New Custom Code")),
        ("edit_item", &t("Edit Custom Code")),
        ("view_item", &t("View Custom Code")),
        ("all_items", &t("All Custom Code")),
        ("search_items", &t("Search Custom Code")),
        ("parent_item_colon", &t("Parent Custom Code:")),
        ("not_found", &t("No Custom Code found.")),
        ("not_found_in_trash", &t("No Custom Code found in Trash.")),
    ]);
    let granted: Vec<String> = POST_CAPABILITIES
        .iter()
        .map(|(_, cap)| json::string(cap))
        .collect();
    let capabilities: Vec<(&str, &str)> = POST_CAPABILITIES
        .iter()
        .zip(&granted)
        .map(|((name, _), cap)| (*name, cap.as_str()))
        .collect();
    let args = json::object(&[
        ("labels", &labels),
        ("description", &t("Custom CSS and JS code")),
        ("public", "false"),
        ("publicly_queryable", "false"),
        ("show_ui", "true"),
        ("show_in_menu", "true"),
        ("menu_icon", "\"dashicons-plus-alt\""),
        ("query_var", "false"),
        ("rewrite", "{\"slug\":\"custom-css-js\"}"),
        ("capability_type", "\"custom_css\""),
        ("capabilities", &json::object(&capabilities)),
        ("has_archive", "true"),
        ("hierarchical", "false"),
        ("exclude_from_search", "true"),
        ("menu_position", "null"),
        ("can_export", "false"),
        ("supports", "[\"title\"]"),
    ]);
    content::register_post_type("custom-css-js", &args)
}

/// `create_roles()`, on activation: the Web Designer role, and the post
/// type's capabilities for it and the administrator, once.
pub fn activate() -> Result<(), SdkError> {
    if !auth::can("update_plugins", &[]) || roles::get(ROLE)?.is_some() {
        return Ok(());
    }
    roles::add(ROLE, &i18n::translate("Web Designer"), &[])?;
    CAPABILITIES.iter().try_for_each(|cap| {
        roles::add_cap(ROLE, cap, true)?;
        roles::add_cap("administrator", cap, true).map(|_| ())
    })
}

/// Whether PHP keys an array by the integer `key` names.
fn integer_key(key: &str) -> bool {
    let digits = key.strip_prefix('-').unwrap_or(key);
    let canonical = !digits.starts_with(['0', '+']) || digits == "0";
    canonical && key != "-0" && key.parse::<i64>().is_ok()
}

/// `custom_css_js_plugin_action_links()`: the Settings link first, as
/// `array_merge()` puts it, the integer keys numbered again.
pub fn action_links(args: Vec<Value>) -> Result<Value, String> {
    let label = fmt::esc_html(&i18n::translate("Settings"));
    let link = format!("<a href=\"edit.php?post_type=custom-css-js\">{label}</a>");
    let given = match args.into_iter().next() {
        Some(Value::Json(text)) => Json::parse(&text).unwrap_or(Json::Null),
        _ => Json::Null,
    };
    let mut entries: Vec<(String, String)> = Vec::from([("0".into(), json::string(&link))]);
    for (key, value) in given.entries() {
        let key = match integer_key(&key) {
            true => format!("{}", entries.iter().filter(|(k, _)| integer_key(k)).count()),
            false => key,
        };
        entries.push((key, encode(value)));
    }
    let listed = entries.iter().all(|(key, _)| integer_key(key));
    let pairs: Vec<(&str, &str)> = entries
        .iter()
        .map(|(k, v)| (k.as_str(), v.as_str()))
        .collect();
    Ok(Value::Json(match listed {
        true => format!(
            "[{}]",
            entries
                .into_iter()
                .map(|e| e.1)
                .collect::<Vec<_>>()
                .join(",")
        ),
        false => json::object(&pairs),
    }))
}

/// A link back as JSON: its text, or what it was.
fn encode(value: &Json) -> String {
    match value {
        Json::Text(text) => json::string(text),
        other => json::string(&other.string()),
    }
}
