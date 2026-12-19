// SPDX-License-Identifier: AGPL-3.0-or-later

//! Settings > Page scroll to id: the sections and fields
//! `add_plugin_settings()` adds from the stored option, the markup
//! `instance_field_callback()` makes of a field, the page of
//! `includes/admin.php`, and the plugin's action links.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use crate::settings::{PREFIX, default_instances};
use crate::val::{Key, Val, numeric};

/// The tags and attributes a field's markup keeps.
pub const FIELD_ALLOWED: &str = r#"{"input":{"type":true,"id":true,"name":true,"value":true,"class":true,"checked":true},"textarea":{"id":true,"name":true,"rows":true,"cols":true,"class":true},"label":{"for":true,"title":true},"select":{"id":true,"name":true},"option":{"value":true,"selected":true},"span":{},"p":{"class":true},"fieldset":{},"br":{},"a":{"href":true,"target":true,"class":true},"code":{},"small":{}}"#;

/// The keys a field's arguments take from its stored metadata, in order.
const HELD: [&str; 10] = [
    "value",
    "values",
    "id",
    "field_type",
    "label",
    "checkbox_label",
    "radio_labels",
    "field_info",
    "description",
    "wrapper",
];

/// One `add_settings_field()`.
#[derive(Clone, Debug, PartialEq)]
pub struct Field {
    /// Its id.
    pub id: String,
    /// Its title.
    pub title: String,
    /// The section it is in.
    pub section: String,
    /// Its arguments, which its callback gets.
    pub args: Val,
}

/// The sections and fields `add_plugin_settings()` adds for `stored`, the
/// option as stored (none when it is not).
pub fn registrations(stored: Option<&Val>) -> (Vec<String>, Vec<Field>) {
    let instances = stored.cloned().unwrap_or_else(default_instances);
    let mut sections = Vec::new();
    let mut fields = Vec::new();
    // The values of the last field read carry over to one that lacks them,
    // as the plugin's variables do.
    let mut held: [Val; 10] = core::array::from_fn(|_| Val::Null);
    for (_, instance) in instances.entries() {
        let section = format!("{PREFIX}settings_section{}", sections.len());
        for (_, field) in instance.entries() {
            for (name, slot) in HELD.iter().zip(held.iter_mut()) {
                if let Some(value) = field.get(name) {
                    *slot = value.clone();
                }
            }
            let [
                value,
                values,
                id,
                field_type,
                label,
                checkbox_label,
                radio_labels,
                field_info,
                description,
                wrapper,
            ] = held.clone();
            let labelled = !matches!(&field_type, Val::Str(t) if t == "checkbox" || t == "radio");
            let label_for = if labelled { id.clone() } else { Val::Null };
            let args = [
                ("value", value),
                ("values", values),
                ("id", id.clone()),
                ("field_type", field_type),
                ("label_for", label_for),
                ("checkbox_label", checkbox_label),
                ("radio_labels", radio_labels),
                ("field_info", field_info),
                ("description", description),
                ("wrapper", wrapper),
            ];
            let args = args.into_iter().map(|(key, value)| (Key::of(key), value));
            fields.push(Field {
                id: id.text(),
                title: label.text(),
                section: section.clone(),
                args: Val::Arr(args.collect()),
            });
        }
        sections.push(section);
    }
    (sections, fields)
}

/// `$value == 'text'`, PHP 8's loose comparison with a string.
fn loose_eq(value: &Val, text: &str) -> bool {
    match value {
        Val::Bool(b) => *b == Val::str(text).truthy(),
        Val::Null => text.is_empty(),
        Val::Int(_) | Val::Float(_) => match numeric(text) {
            Some(number) => numeric(&value.text()) == Some(number),
            None => value.text() == text,
        },
        Val::Str(own) => own == text,
        Val::Arr(_) => false,
    }
}

/// `checked()` and `selected()`: the attribute when both read the same.
fn marked(kind: &str, helper: &str, current: &Val) -> String {
    match helper == current.text() {
        true => format!(" {kind}='{kind}'"),
        false => String::new(),
    }
}

/// `instance_field_callback()`'s markup before `wp_kses()`.
pub fn field_html(args: &Val) -> String {
    let arg = |key: &str| args.get(key).cloned().unwrap_or(Val::Null);
    let text = |key: &str| arg(key).text();
    let wrapper = arg("wrapper");
    let field_type = arg("field_type");
    let (id, value) = (text("id"), arg("value"));
    let mut html = String::new();
    if wrapper.truthy() {
        html.push_str(&format!("<{}>", wrapper.text()));
    }
    let is = |kind: &str| loose_eq(&field_type, kind);
    let value_text = value.text();
    if is("text") {
        html.push_str(&format!("<input type=\"text\" id=\"{id}\" name=\"{id}\" value=\"{value_text}\" class=\"regular-text code\" /> "));
    } else if is("text-integer") {
        html.push_str(&format!("<input type=\"text\" id=\"{id}\" name=\"{id}\" value=\"{value_text}\" class=\"small-text\" /> "));
    } else if is("checkbox") {
        let label = arg("checkbox_label");
        if label.truthy() {
            html.push_str(&format!("<label for=\"{id}\">"));
        }
        let checked = marked("checked", "true", &value);
        html.push_str(&format!(
            "<input type=\"checkbox\" id=\"{id}\" name=\"{id}\" value=\"true\" {checked} /> "
        ));
        if label.truthy() {
            html.push_str(&format!("{}</label> ", label.text()));
        }
    } else if is("select") {
        html.push_str(&format!("<select id=\"{id}\" name=\"{id}\">"));
        for option in text("values").split(',') {
            let selected = marked("selected", option, &value);
            html.push_str(&format!(
                "<option value=\"{option}\" {selected}>{option}</option>"
            ));
        }
        html.push_str("</select> ");
    } else if is("radio") {
        let values = text("values");
        let buttons: Vec<&str> = values.split(',').collect();
        let labels = text("radio_labels");
        let mut labels = labels.split('|');
        let last = buttons.last().copied();
        for button in &buttons {
            let checked = marked("checked", button, &value);
            let label = labels.next().unwrap_or_default();
            html.push_str(&format!("<label title=\"{button}\"><input type=\"radio\" name=\"{id}\" value=\"{button}\" {checked} /> <span>{label}</span> </label> "));
            if Some(*button) != last {
                html.push_str("<br />");
            }
        }
    } else if is("textarea") {
        html.push_str(&format!("<textarea id=\"{id}\" name=\"{id}\" rows=\"10\" cols=\"50\" class=\"large-text code\">{value_text}</textarea> "));
    } else if is("hidden") {
        html.push_str(&format!(
            "<input type=\"hidden\" id=\"{id}\" name=\"{id}\" value=\"{value_text}\" /> "
        ));
    }
    if wrapper.truthy() {
        html.push_str(&format!("</{}>", wrapper.text()));
    }
    let info = arg("field_info");
    if info.truthy() {
        html.push_str(&format!("<span>{}</span> ", info.text()));
    }
    let description = arg("description");
    if description.truthy() {
        html.push_str(&format!(
            "<p class=\"description\">{}</p>",
            description.text()
        ));
    }
    html
}

/// The page's own parts, which `includes/admin.php` prints around the
/// host's.
pub struct Page<'a> {
    /// `settings_fields()`'s hidden fields.
    pub fields: &'a str,
    /// The instances' count.
    pub total: usize,
    /// `do_settings_sections()`'s markup.
    pub sections: &'a str,
    /// `submit_button()`.
    pub submit: &'a str,
    /// `get_bloginfo( 'version' )`, escaped.
    pub version: &'a str,
}

/// `includes/admin.php`, its banners and donation form left out.
pub fn page(parts: &Page<'_>) -> String {
    fill(include_str!("page.html"), parts)
}

/// `template` with its placeholders filled once, other braces kept.
fn fill(template: &str, parts: &Page<'_>) -> String {
    let total = format!("{}", parts.total);
    let mut out = String::with_capacity(template.len() + parts.sections.len());
    let mut rest = template;
    while let Some(open) = rest.find('{') {
        let (before, from) = rest.split_at(open);
        out.push_str(before);
        let close = from.find('}').map_or(from.len(), |at| at + 1);
        let (name, after) = from.split_at(close);
        out.push_str(match name {
            "{fields}" => parts.fields,
            "{total}" => &total,
            "{sections}" => parts.sections,
            "{submit}" => parts.submit,
            "{version}" => parts.version,
            "{ndash}" => "\u{2013}",
            other => other,
        });
        rest = after;
    }
    out.push_str(rest);
    out
}

/// `add_plugin_action_links()`: Settings, with its escaped URL, and
/// Documentation, after the links given.
pub fn links(links: &Val, settings_url: &str) -> Val {
    let mut links = Val::Arr(links.clone().to_array());
    links.push(Val::Str(format!("<a href=\"{settings_url}\">Settings</a>")));
    links.push(Val::str("<a href=\"http://manos.malihu.gr/page-scroll-to-id-for-wordpress/\" target=\"_blank\">Documentation</a>"));
    links
}

#[cfg(test)]
mod tests;
