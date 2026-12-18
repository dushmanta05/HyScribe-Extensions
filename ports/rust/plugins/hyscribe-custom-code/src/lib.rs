// SPDX-License-Identifier: GPL-3.0-only

//! HyScribe Custom Code, a drop-in port for Simple Custom CSS and JS 3.56
//! (ADR 0022); the README lists what it ports and leaves out.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, SdkError, Value, assets, context, hooks, options};

pub mod code;
mod install;
pub mod json;
mod print;
mod tree;

/// The actions the manifest names that a tree key can print on; the
/// original adds the others (`admin_body_open`), which nothing fires.
const PRINTED: [&str; 7] = [
    "wp_head",
    "wp_footer",
    "wp_body_open",
    "admin_head",
    "admin_footer",
    "login_head",
    "login_footer",
];

/// The option that marks the block editor's rebuild as done.
const REBUILT: &str = "ccj-custom_codes_for_block_editor";

hyscribe_sdk::callbacks! {
    pub(crate) enum Callback {
        Print => print::print,
        Jquery => enqueue_jquery,
        Rebuild => rebuild,
        Once => rebuild_once,
        Links => install::action_links,
    }
}

/// An SDK error as the plugin's.
fn failed(error: SdkError) -> String {
    format!("{error:?}")
}

/// `CustomCSSandJS::wp_enqueue_scripts()`.
fn enqueue_jquery(_: Vec<Value>) -> Result<Value, String> {
    assets::enqueue(assets::AssetKind::Script, "jquery")
        .map(|()| Value::Null)
        .map_err(failed)
}

/// `trash_post()` on `trashed_post` and `untrashed_post`, which the
/// original adds in the admin only.
fn rebuild(_: Vec<Value>) -> Result<Value, String> {
    if context::is_admin().unwrap_or(false) {
        tree::rebuild().map_err(failed)?;
    }
    Ok(Value::Null)
}

/// `update_custom_codes_for_block_editor()` on `admin_init`: the tree
/// rebuilt once.
fn rebuild_once(_: Vec<Value>) -> Result<Value, String> {
    let done = options::get(REBUILT).ok().flatten();
    if done.is_some_and(|done| json::truthy(&done)) {
        return Ok(Value::Null);
    }
    tree::rebuild()
        .and_then(|()| options::set(REBUILT, &Value::Bool(true), None))
        .map(|_| Value::Null)
        .map_err(failed)
}

/// The plugin.
pub struct CustomCode;

impl Plugin for CustomCode {
    /// The constructor's hooks: the admin's always, the printing ones for
    /// the keys of the tree it reads.
    fn init() -> Result<(), String> {
        install::register_post_type().map_err(failed)?;
        let mut actions: Vec<(String, Callback, i32)> = Vec::from([
            ("trashed_post".into(), Callback::Rebuild, 10),
            ("untrashed_post".into(), Callback::Rebuild, 10),
            ("admin_init".into(), Callback::Once, 10),
        ]);
        for (key, value) in tree::read() {
            if key == "jquery" && value == json::Json::Bool(true) {
                actions.push(("wp_enqueue_scripts".into(), Callback::Jquery, 10));
            }
            let printed =
                tree::action(&key).filter(|(action, _)| PRINTED.contains(&action.as_str()));
            if let Some((action, priority)) = printed
                && !actions.iter().any(|(held, _, _)| *held == action)
            {
                actions.push((action, Callback::Print, priority));
            }
        }
        let links = "plugin_action_links_custom-css-js/custom-css-js.php";
        hooks::on_filter(links, Callback::Links, 10, 1)
            .and_then(|()| {
                let mut each = actions.iter();
                each.try_for_each(|(action, callback, priority)| {
                    hooks::on_action(action, *callback, *priority, 1)
                })
            })
            .map_err(failed)
    }

    fn activate() -> Result<(), String> {
        install::activate().map_err(failed)
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(callback: u32, args: Vec<Value>) -> Result<Value, String> {
        Callback::invoke(callback, args)
    }
}

/// The component's exports, written by the SDK for wasm32 only.
#[cfg(target_arch = "wasm32")]
#[allow(unsafe_code)]
mod component {
    hyscribe_sdk::plugin!(super::CustomCode);
}

#[cfg(test)]
mod tests;
