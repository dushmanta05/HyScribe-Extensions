// SPDX-License-Identifier: AGPL-3.0-or-later

//! What a page of the theme reads first: its settings and the layout and
//! navigation they give it (`inc/theme-functions.php`), and the element
//! classes, attributes and microdata of `inc/markup.php`,
//! `inc/class-html-attributes.php` and `generate_get_microdata()`.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::{ObjectKind, Value, context, json, meta, options};

use crate::dynamic_css::{Filters, Page};
use crate::json::Json;
use crate::php::{Php, t};
use crate::settings::Settings;
use crate::{esc_attr, filter, filter_text, is, php_string, served, text, tr, why};

/// The filters the dynamic CSS reads, applied through the host.
pub(crate) struct Hooked;

impl Filters for Hooked {
    fn value(&self, hook: &str, value: Php) -> Php {
        Php::from_value(&filter(hook, to_value(&value), &[]))
    }
}

/// A PHP value as it crosses: an array as its JSON.
pub(crate) fn to_value(value: &Php) -> Value {
    match value {
        Php::Null => Value::Null,
        Php::Bool(b) => Value::Bool(*b),
        Php::Int(n) => Value::Int(*n),
        Php::Float(f) => Value::Float(*f),
        Php::Str(text) => Value::Text(text.clone()),
        Php::Arr(_) => Value::Json(to_json(value)),
    }
}

/// `wp_json_encode()` of a value: a list when its keys are 0, 1, 2 and on.
pub(crate) fn to_json(value: &Php) -> String {
    match value {
        Php::Null => "null".into(),
        Php::Bool(b) => b.to_string(),
        Php::Int(n) => n.to_string(),
        Php::Float(_) => value.to_php_string(),
        Php::Str(text) => json::string(text),
        Php::Arr(members) => {
            let listed = members
                .iter()
                .enumerate()
                .all(|(at, (key, _))| *key == at.to_string());
            let items: Vec<String> = members
                .iter()
                .map(|(key, item)| match listed {
                    true => to_json(item),
                    false => format!("{}:{}", json::string(key), to_json(item)),
                })
                .collect();
            match listed {
                true => format!("[{}]", items.join(",")),
                false => format!("{{{}}}", items.join(",")),
            }
        }
    }
}

/// A list of strings as JSON.
pub(crate) fn json_list(items: &[String]) -> Value {
    let items: Vec<String> = items.iter().map(|item| json::string(item)).collect();
    Value::Json(format!("[{}]", items.join(",")))
}

/// A filtered list back as strings, in order: a list or an object's values.
pub(crate) fn strings(value: &Value) -> Vec<String> {
    let Value::Json(json) = value else {
        return Vec::new();
    };
    let items = match crate::json::parse(json) {
        Some(Json::Array(items)) => items,
        Some(Json::Object(members)) => members.into_iter().map(|(_, item)| item).collect(),
        _ => Vec::new(),
    };
    items
        .iter()
        .map(|item| Php::from_json(item).to_php_string())
        .collect()
}

/// An option as stored, null where it is not.
fn stored(name: &str) -> Result<Php, String> {
    let value = options::get(name).map_err(why)?;
    Ok(value.as_ref().map_or(Php::Null, Php::from_value))
}

/// `get_post_meta( get_the_ID(), $key, true )` as a string.
pub(crate) fn post_meta(key: &str) -> Result<String, String> {
    let Some(id) = served(context::get_the_id(), None)? else {
        return Ok(String::new());
    };
    let values = meta::get(ObjectKind::Post, id, key).map_err(why)?;
    Ok(values.first().map(php_string).unwrap_or_default())
}

/// The settings of the page being rendered and what follows from them.
pub(crate) struct Site {
    /// The theme's settings.
    pub o: Settings,
    /// `generate_is_using_flexbox()`.
    pub flex: bool,
    /// `generate_get_navigation_location()`.
    pub location: String,
    /// `generate_get_layout()`.
    pub layout: String,
}

impl Site {
    /// Reads the settings and the page's layout.
    pub fn load() -> Result<Site, String> {
        let o = Settings {
            rtl: is("is_rtl", &[])?,
            ..Site::settings()?
        };
        let flex = o.flexbox();
        let location = filter_text(
            "generate_navigation_location",
            &o.text("nav_position_setting"),
        );
        let layout = layout(&o)?;
        Ok(Site {
            o,
            flex,
            location,
            layout,
        })
    }

    /// The stored settings alone, for callbacks that run before a page
    /// renders.
    pub fn settings() -> Result<Settings, String> {
        let names = ["Contrast", "Contrast %s", "Base", "Base %s", "Accent"].map(tr);
        Ok(Settings {
            stored: stored("generate_settings")?,
            spacing: stored("generate_spacing_settings")?,
            rtl: false,
            color_names: Some(names),
            font_categories: Vec::new(),
        })
    }

    /// The dynamic CSS's view of the page.
    pub fn page(&self) -> Page {
        Page {
            layout: self.layout.clone(),
            location: self.location.clone(),
            inline_toggle: self.inline_toggle(),
        }
    }

    /// `generate_get_option( $name ) === $value`.
    pub fn is(&self, name: &str, value: &str) -> bool {
        self.o.is(name, value)
    }

    /// Whether the navigation floats beside the header.
    pub fn floats(&self) -> bool {
        self.location == "nav-float-right" || self.location == "nav-float-left"
    }

    /// `generate_has_inline_mobile_toggle()`.
    pub fn inline_toggle(&self) -> bool {
        let inline = self.flex && self.floats();
        php_bool(&filter(
            "generate_has_inline_mobile_toggle",
            Value::Bool(inline),
            &[],
        ))
    }

    /// Whether `generate_menu_bar_items` has GeneratePress's own callbacks.
    pub fn menu_bar_items(&self) -> bool {
        self.flex && (self.is("nav_search", "enable") || self.search_modal_trigger())
    }

    /// Whether `generate_add_menu_bar_items()` adds the search modal's trigger.
    pub fn search_modal_trigger(&self) -> bool {
        self.o.option("nav_search_modal").truthy()
            && self.is("structure", "flexbox")
            && self.is("icons", "svg")
    }

    /// `generate_get_svg_icon( $icon, $replace )`.
    pub fn icon(&self, icon: &str, replace: bool) -> String {
        if !self.is("icons", "svg") {
            return String::new();
        }
        let svg = crate::icons::svg(icon);
        let svg = php_string(&filter(
            "generate_svg_icon_element",
            text(svg),
            &[text(icon)],
        ));
        let close = if replace { crate::icons::CLOSE } else { "" };
        let output = format!("<span class=\"gp-icon icon-{icon}\">{svg}{close}</span>");
        php_string(&filter(
            "generate_svg_icon",
            Value::Text(output),
            &[text(icon)],
        ))
    }

    /// `generate_get_schema_type()`.
    pub fn microdata_on(&self) -> bool {
        filter_text("generate_schema_type", "microdata") == "microdata"
    }

    /// `generate_get_microdata( $context )`.
    pub fn microdata(&self, context: &str) -> Result<Option<String>, String> {
        if !self.microdata_on() {
            return Ok(None);
        }
        let typed = |kind: &str| format!("itemtype=\"https://schema.org/{kind}\" itemscope");
        let data = match context {
            "body" => {
                let mut kind = "WebPage";
                for tag in [
                    "is_home",
                    "is_archive",
                    "is_attachment",
                    "is_tax",
                    "is_single",
                ] {
                    if is(tag, &[])? {
                        kind = "Blog";
                    }
                }
                if is("is_search", &[])? {
                    kind = "SearchResultsPage";
                }
                typed(&crate::esc_html(&filter_text(
                    "generate_body_itemtype",
                    kind,
                )))
            }
            "header" => typed("WPHeader"),
            "navigation" => typed("SiteNavigationElement"),
            "article" => typed(&crate::esc_html(&filter_text(
                "generate_article_itemtype",
                "CreativeWork",
            ))),
            "post-author" | "comment-author" => format!("itemprop=\"author\" {}", typed("Person")),
            "comment-body" => typed("Comment"),
            "sidebar" => typed("WPSideBar"),
            "footer" => typed("WPFooter"),
            _ => return Ok(None),
        };
        Ok(Some(filter_text(
            &format!("generate_{context}_microdata"),
            &data,
        )))
    }

    /// `generate_do_microdata( $context )`.
    pub fn do_microdata(&self, context: &str) -> Result<String, String> {
        Ok(self.microdata(context)?.unwrap_or_default())
    }

    /// `generate_get_element_classes( $context )`.
    pub fn classes(&self, context: &str) -> Result<Vec<String>, String> {
        let own = self.own_classes(context)?;
        let hook = format!("generate_{context}_class");
        Ok(strings(&filter(&hook, json_list(&own), &[text("")])))
    }

    /// GeneratePress's own callbacks on `generate_{$context}_class`.
    fn own_classes(&self, context: &str) -> Result<Vec<String>, String> {
        let o = &self.o;
        let mut classes: Vec<String> = Vec::new();
        let mut push = |class: &str| classes.push(class.into());
        let contained = |name: &str, value: &str| o.is(name, value);
        match context {
            "top_bar" => {
                push("top-bar");
                if contained("top_bar_width", "contained") {
                    push("grid-container");
                    self.grid_parent(&mut push);
                }
                push(&format!(
                    "top-bar-align-{}",
                    esc_attr(&o.text("top_bar_alignment"))
                ));
            }
            "right_sidebar" | "left_sidebar" => {
                push("widget-area");
                push("sidebar");
                push(if context == "right_sidebar" {
                    "is-right-sidebar"
                } else {
                    "is-left-sidebar"
                });
            }
            "content" => push("content-area"),
            "header" => {
                push("site-header");
                if contained("header_layout_setting", "contained-header") {
                    push("grid-container");
                    self.grid_parent(&mut push);
                }
                if self.inline_toggle() {
                    push("has-inline-mobile-toggle");
                }
            }
            "inside_header" | "inside_navigation" | "inside_footer" => {
                let (class, width) = match context {
                    "inside_header" => ("inside-header", "header_inner_width"),
                    "inside_navigation" => ("inside-navigation", "nav_inner_width"),
                    _ => ("footer-widgets-container", "footer_inner_width"),
                };
                push(class);
                if !contained(width, "full-width") {
                    push("grid-container");
                    self.grid_parent(&mut push);
                }
            }
            "navigation" => self.navigation_classes(&mut push),
            "menu" => {
                push("menu");
                push("sf-menu");
            }
            "footer" => {
                push("site-footer");
                if contained("footer_layout_setting", "contained-footer") {
                    push("grid-container");
                    self.grid_parent(&mut push);
                }
                if is("is_active_sidebar", &[text("footer-bar")])? {
                    push("footer-bar-active");
                    push(&format!(
                        "footer-bar-align-{}",
                        esc_attr(&o.text("footer_bar_alignment"))
                    ));
                }
            }
            "main" => push("site-main"),
            "page" => {
                push("site");
                push("grid-container");
                push("container");
                if self.hatom() {
                    push("hfeed");
                }
                self.grid_parent(&mut push);
            }
            "comment-author" => {
                push("comment-author");
                if self.hatom() {
                    push("vcard");
                }
            }
            _ => {}
        }
        Ok(classes)
    }

    fn grid_parent(&self, push: &mut impl FnMut(&str)) {
        if !self.flex {
            push("grid-parent");
        }
    }

    /// `generate_is_using_hatom()`.
    pub fn hatom(&self) -> bool {
        php_bool(&filter("generate_is_using_hatom", Value::Bool(true), &[]))
    }

    /// `generate_navigation_classes()`.
    fn navigation_classes(&self, push: &mut impl FnMut(&str)) {
        push("main-navigation");
        if self.is("nav_layout_setting", "contained-nav") {
            if !self.flex || !self.floats() {
                push("grid-container");
            }
            self.grid_parent(push);
        }
        if self.flex {
            match self.o.text("nav_alignment_setting").as_str() {
                "center" => push("nav-align-center"),
                "right" => push("nav-align-right"),
                "left" if self.o.rtl => push("nav-align-left"),
                _ => {}
            }
            if self.menu_bar_items() {
                push("has-menu-bar-items");
            }
        }
        push(&format!("sub-menu-{}", self.submenu_direction()));
    }

    /// The direction of the navigation's sub-menus.
    pub fn submenu_direction(&self) -> &'static str {
        let mut direction = if self.is("nav_dropdown_direction", "left") {
            "left"
        } else {
            "right"
        };
        if self.location == "nav-left-sidebar" {
            direction = if self.layout == "both-right" {
                "left"
            } else {
                "right"
            };
        }
        if self.location == "nav-right-sidebar" {
            direction = if self.layout == "both-left" {
                "right"
            } else {
                "left"
            };
        }
        direction
    }

    /// `generate_do_element_classes( $context )`.
    pub fn element_classes(&self, context: &str) -> Result<String, String> {
        let classes = self.classes(context)?;
        let after = self.after_class(context)?;
        Ok(format!("class=\"{}\"{after}", classes.join(" ")))
    }

    /// `generate_after_element_class_attribute`, a space before it if any.
    fn after_class(&self, context: &str) -> Result<String, String> {
        let own = match context {
            "footer" => None,
            "left_sidebar" | "right_sidebar" => self.microdata("sidebar")?,
            "site-info" => self.microdata("footer")?,
            context => self.microdata(context)?,
        };
        let own = Value::Text(own.unwrap_or_default());
        let after = php_string(&filter(
            "generate_after_element_class_attribute",
            own,
            &[text(context)],
        ));
        Ok(match after.is_empty() {
            true => after,
            false => format!(" {after}"),
        })
    }

    /// `generate_get_attr( $context, $attributes, $settings )`.
    pub fn attr(
        &self,
        context: &str,
        given: &[(&str, &str)],
        comment: Option<&str>,
    ) -> Result<String, String> {
        let mut attributes: Vec<(String, String)> = given
            .iter()
            .map(|(name, value)| ((*name).into(), (*value).into()))
            .collect();
        if !attributes.iter().any(|(name, _)| name == "class") {
            attributes.push(("class".into(), String::new()));
        }
        let joined = self.classes(context)?.join(" ");
        self.add(&mut attributes, "class", &joined, true);
        self.parse_attributes(context, &mut attributes, comment)?;
        let mut output = String::new();
        for (name, value) in &attributes {
            let value = if name == "class" {
                value.trim()
            } else {
                value.as_str()
            };
            if value.is_empty() || value == "0" {
                continue;
            }
            output.push_str(&format!(
                "{}=\"{}\" ",
                crate::esc_html(name),
                esc_attr(value)
            ));
        }
        output.push_str(&self.after_class(context)?);
        let object: Vec<String> = attributes
            .iter()
            .map(|(name, value)| format!("{}:{}", json::string(name), json::string(value)))
            .collect();
        let settings = match comment {
            Some(id) => format!("{{\"comment-id\":{}}}", json::string(id)),
            None => "[]".into(),
        };
        let args = [
            Value::Json(format!("{{{}}}", object.join(","))),
            text(context),
            Value::Json(settings),
        ];
        let output = php_string(&filter(
            "generate_get_attr_output",
            Value::Text(output),
            &args,
        ));
        Ok(output.trim().into())
    }

    /// Appends to an attribute, or sets it.
    fn add(&self, attributes: &mut Vec<(String, String)>, name: &str, value: &str, append: bool) {
        match attributes.iter_mut().find(|(key, _)| key == name) {
            Some((_, held)) if append => held.push_str(value),
            Some((_, held)) => *held = value.into(),
            None => attributes.push((name.into(), value.into())),
        }
    }

    /// `GeneratePress_HTML_Attributes::parse_attributes()`.
    fn parse_attributes(
        &self,
        context: &str,
        attributes: &mut Vec<(String, String)>,
        comment: Option<&str>,
    ) -> Result<(), String> {
        let mut set = |name: &str, value: &str| self.add(attributes, name, value, false);
        let mut classes: Vec<String> = Vec::new();
        let mut label: Option<String> = None;
        match context {
            "top-bar" => classes = self.classes("top_bar")?,
            "inside-top-bar" => {
                classes.push("inside-top-bar".into());
                if self.is("top_bar_inner_width", "contained") {
                    classes.push("grid-container".into());
                    if !self.flex {
                        classes.push("grid-parent".into());
                    }
                }
            }
            "header" => {
                set("id", "masthead");
                label = Some(esc_attr(&tr("Site")));
            }
            "inside-header" => classes = self.classes("inside_header")?,
            "menu-toggle" => {
                classes.push("menu-toggle".into());
                set("aria-controls", "primary-menu");
                set("aria-expanded", "false");
            }
            "navigation" => {
                set("id", "site-navigation");
                label = Some(esc_attr(&tr("Primary")));
            }
            "inside-navigation" => classes = self.classes("inside_navigation")?,
            "mobile-menu-control-wrapper" => {
                set("id", "mobile-menu-control-wrapper");
                classes.push("main-navigation mobile-menu-control-wrapper".into());
                label = Some(esc_attr(&tr("Mobile Toggle")));
            }
            "site-info" => {
                classes.push("site-info".into());
                label = Some(esc_attr(&tr("Site")));
            }
            "inside-site-info" => {
                classes.push("inside-site-info".into());
                if !self.is("footer_inner_width", "full-width") {
                    classes.push("grid-container".into());
                    if !self.flex {
                        classes.push("grid-parent".into());
                    }
                }
            }
            "entry-header" => classes.push("entry-header".into()),
            "page-header" => {
                classes.push("page-header".into());
                label = Some(esc_attr(&tr("Page")));
            }
            "post-navigation" => match is("is_single", &[])? {
                true => {
                    classes.push("post-navigation".into());
                    label = Some(esc_attr(&tr("Posts")));
                }
                false => {
                    classes.push("paging-navigation".into());
                    label = Some(esc_attr(&tr("Archive Page")));
                }
            },
            "page" => set("id", "page"),
            "site-content" => {
                set("id", "content");
                classes.push("site-content".into());
            }
            "content" => set("id", "primary"),
            "main" => set("id", "main"),
            "left-sidebar" | "right-sidebar" => {
                let side = if context == "left-sidebar" {
                    "left_sidebar"
                } else {
                    "right_sidebar"
                };
                classes = self.classes(side)?;
                set("id", context);
            }
            "footer-widgets-container" => classes = self.classes("inside_footer")?,
            "comment-body" => {
                classes.push("comment-body".into());
                set(
                    "id",
                    &format!("div-comment-{}", comment.unwrap_or_default()),
                );
            }
            "comment-meta" => {
                classes.push("comment-meta".into());
                label = Some(esc_attr(&tr("Comment meta")));
            }
            "footer-entry-meta" => {
                classes.push("entry-meta".into());
                label = Some(esc_attr(&tr("Entry meta")));
            }
            _ => {}
        }
        if !classes.is_empty() {
            self.add(
                attributes,
                "class",
                &format!(" {}", classes.join(" ")),
                true,
            );
        }
        if let Some(label) = label {
            self.add(attributes, "aria-label", &label, false);
        }
        Ok(())
    }
}

/// PHP's truthiness of a value that crossed.
pub(crate) fn php_bool(value: &Value) -> bool {
    Php::from_value(value).truthy()
}

/// `generate_get_layout()`.
fn layout(o: &Settings) -> Result<String, String> {
    let mut layout = o.text("layout_setting");
    if is("is_single", &[])? {
        layout = o.text("single_layout_setting");
    }
    if is("is_singular", &[])? {
        let meta = post_meta("_generate-sidebar-layout-meta")?;
        if t(&meta).truthy() {
            layout = meta;
        }
    }
    for tag in ["is_home", "is_archive", "is_search", "is_tax"] {
        if is(tag, &[])? {
            layout = o.text("blog_layout_setting");
            break;
        }
    }
    Ok(filter_text("generate_sidebar_layout", &layout))
}
