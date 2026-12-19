// SPDX-License-Identifier: AGPL-3.0-or-later

//! The front end: the settings `plugin_fn_call()` hands the script, what
//! `pluginAPI_functions()` turns on from the first instance, the dummy
//! offset element and the menu links' attributes.

use alloc::string::String;
use alloc::vec::Vec;

use crate::settings::{default_instances, instance_key};
use crate::val::{Key, Val, numeric};

/// The script's handle.
pub const SCRIPT: &str = "page-scroll-to-id-plugin-script";

/// The unbind script's handle.
pub const UNBIND: &str = "page-scroll-to-id-plugin-unbind-defer-script";

/// The shortcodes' class, which the script reads.
const SHORTCODE_CLASS: &str = "_ps2id";

/// `mPS2id_params`: each instance's values, their count and the
/// shortcodes' class, from the stored option (none when not stored).
pub fn params(stored: Option<&Val>) -> Val {
    let instances = stored.cloned().unwrap_or(Val::Bool(false)).to_array();
    let count = instances.len() as i64;
    let mut filtered = Vec::new();
    for (key, options) in instances {
        let values = options
            .to_array()
            .into_iter()
            .map(|(option, held)| (option, held.get("value").cloned().unwrap_or(Val::Null)));
        filtered.push((key, Val::Arr(values.collect())));
    }
    Val::Arr(Vec::from([
        (Key::of("instances"), Val::Arr(filtered)),
        (Key::of("total_instances"), Val::Int(count)),
        (Key::of("shortcode_class"), Val::str(SHORTCODE_CLASS)),
    ]))
}

/// What `pluginAPI_functions()` reads: the first instance of the option,
/// or of the defaults when it is not stored.
#[derive(Clone, Debug, PartialEq)]
pub struct First(Val);

impl First {
    /// The first instance of `stored`.
    pub fn of(stored: Option<&Val>) -> First {
        let instances = stored.cloned().unwrap_or_else(default_instances);
        First(
            instances
                .get(&instance_key(0))
                .cloned()
                .unwrap_or(Val::Null),
        )
    }

    /// `$pl_i[ $key ]['value']` where `isset( $pl_i[ $key ] )`.
    fn value(&self, key: &str) -> Option<Val> {
        let field = self.0.get(key).filter(|field| **field != Val::Null)?;
        Some(field.get("value").cloned().unwrap_or(Val::Null))
    }

    fn on(&self, key: &str) -> bool {
        self.value(key).is_some_and(|value| value.is_true())
    }

    /// Whether menu links get the plugin's attributes.
    pub fn menu_links(&self) -> bool {
        self.on("autoSelectorMenuLinks")
    }

    /// Whether the dummy offset element is printed.
    pub fn dummy_offset(&self) -> bool {
        self.on("dummyOffset")
    }

    /// The unbind script's selector, when it is loaded.
    pub fn unbind_selector(&self) -> Option<Val> {
        let selector = self.value("unbindUnrelatedClickEventsSelector")?;
        let loaded = self.on("unbindUnrelatedClickEvents") && selector != Val::str("");
        loaded.then_some(selector)
    }
}

/// `mPS2id_unbindScriptParams`.
pub fn unbind_params(selector: Val) -> Val {
    Val::Arr(Vec::from([(Key::of("unbindSelector"), selector)]))
}

/// `dummy_offset_element()`'s markup before `wp_kses()`.
pub fn dummy_offset(admin_bar: bool) -> String {
    let class = match admin_bar {
        true => " class=\"admin-bar-visible\"",
        false => "",
    };
    alloc::format!(
        "<div class=\"ps2id-dummy-offset-wrapper\" style=\"overflow:hidden;height:0;visibility:hidden;z-index:-1;\"><div id=\"ps2id-dummy-offset\"{class} style=\"width:100%;visibility:hidden;\"></div></div>"
    )
}

/// The tags and attributes `dummy_offset_element()` lets through.
pub const DUMMY_ALLOWED: &str = r#"{"div":{"class":true,"id":true,"style":true}}"#;

/// `wp_menu_links_custom_atts()`: the attributes of a menu item's link,
/// given the item's classes.
pub fn menu_attributes(mut atts: Val, classes: &Val) -> Val {
    const MARK: &str = "ps2id-offset-";
    atts.set("data-ps2id-api", Val::str("true"));
    let last = classes
        .entries()
        .iter()
        .map(|(_, class)| class.text())
        .rfind(|class| class.contains(MARK));
    // `explode()`'s second piece: up to the next mark, if any.
    let offset = last.and_then(|class| class.split(MARK).nth(1).map(String::from));
    if let Some(offset) = offset.filter(|offset| numeric(offset).is_some()) {
        atts.set("data-ps2id-offset", Val::Str(offset));
    }
    atts
}

#[cfg(test)]
mod tests;
