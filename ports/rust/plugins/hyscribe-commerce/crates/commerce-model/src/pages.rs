// SPDX-License-Identifier: AGPL-3.0-or-later

//! `wc-page-functions.php`: the shop's pages and the URLs of its endpoints.

use alloc::format;
use alloc::string::String;

use hyscribe_sdk::{Plugin, SdkError, Value, hooks, options, reads, urls, wp};

use crate::helpers::truthy;

/// `wc_get_page_id( $page )`: the page's ID, -1 when none is set. The
/// retired pages `pay`, `thanks`, `change_password`, `edit_address` and
/// `lost_password` stand for the checkout or My account, without the notice.
pub fn wc_get_page_id<P: Plugin>(page: &str) -> Result<i64, SdkError> {
    let page = match page {
        "pay" | "thanks" => "checkout",
        "change_password" | "edit_address" | "lost_password" => "myaccount",
        other => other,
    };
    let stored =
        options::get(&format!("woocommerce_{page}_page_id"))?.unwrap_or(Value::Bool(false));
    let id = hooks::filter::<P>(&format!("woocommerce_get_{page}_page_id"), stored, &[]);
    match truthy(&id) {
        true => Ok(i64::try_from(wp::absint(&id)).unwrap_or(i64::MAX)),
        false => Ok(-1),
    }
}

/// `wc_get_page_permalink( $page, $fallback )`: the home URL where the page
/// has no link and no fallback is given.
pub fn wc_get_page_permalink<P: Plugin>(
    page: &str,
    fallback: Option<&str>,
) -> Result<String, SdkError> {
    let id = wc_get_page_id::<P>(page)?;
    let link = match u64::try_from(id) {
        Ok(id) if id > 0 => reads::get_permalink(id)?.unwrap_or_default(),
        _ => String::new(),
    };
    let link = match link.is_empty() {
        true => match fallback {
            Some(fallback) => fallback.into(),
            None => urls::home_url("", None)?,
        },
        false => link,
    };
    let filtered = hooks::filter::<P>(
        &format!("woocommerce_get_{page}_page_permalink"),
        Value::from(link),
        &[],
    );
    text(filtered)
}

fn text(value: Value) -> Result<String, SdkError> {
    match value {
        Value::Text(text) => Ok(text),
        other => Err(SdkError::Failed(format!("{other:?} is no text"))),
    }
}

/// `trailingslashit()`.
fn trailingslashit(url: &str) -> String {
    format!("{}/", url.trim_end_matches(['/', '\\']))
}

/// `user_trailingslashit()` over a structure that does or does not end in a slash.
fn user_trailingslashit<P: Plugin>(url: &str, slashes: bool) -> String {
    let shaped = match slashes {
        true => trailingslashit(url),
        false => url.trim_end_matches(['/', '\\']).into(),
    };
    match hooks::filter::<P>(
        "user_trailingslashit",
        Value::from(shaped.clone()),
        &[Value::from("")],
    ) {
        Value::Text(filtered) => filtered,
        _ => shaped,
    }
}

/// `wc_get_endpoint_url( $endpoint, $value, $permalink )`: `query_vars` is
/// `WC()->query->get_query_vars()` and `current` is `get_permalink()`, the
/// link used when `permalink` is empty. The edit address slugs are not
/// translated.
pub fn wc_get_endpoint_url<P: Plugin>(
    endpoint: &str,
    value: &str,
    permalink: &str,
    query_vars: &[(&str, &str)],
    current: &str,
) -> Result<String, SdkError> {
    let permalink = if permalink.is_empty() {
        current
    } else {
        permalink
    };
    let endpoint = query_vars
        .iter()
        .find(|(name, _)| *name == endpoint)
        .map(|(_, mapped)| *mapped)
        .filter(|mapped| !(mapped.is_empty() || *mapped == "0"))
        .unwrap_or(endpoint);
    let structure = match options::get("permalink_structure")? {
        Some(Value::Text(structure)) => structure,
        _ => String::new(),
    };
    let url = if structure.is_empty() || structure == "0" {
        wp::add_query_arg(&[(endpoint, Some(value))], permalink)?
    } else {
        let slashes = structure.ends_with('/');
        let (base, query) = match permalink.split_once('?') {
            Some((base, rest)) => {
                let in_fragment = base.contains('#');
                (
                    base,
                    format!(
                        "?{}",
                        if in_fragment {
                            ""
                        } else {
                            rest.split('#').next().unwrap_or("")
                        }
                    ),
                )
            }
            None => (permalink, String::new()),
        };
        let mut url = trailingslashit(base);
        match value.is_empty() || value == "0" {
            false => {
                url += &trailingslashit(endpoint);
                url += &user_trailingslashit::<P>(value, slashes);
            }
            true => url += &user_trailingslashit::<P>(endpoint, slashes),
        }
        url + &query
    };
    let args = [
        Value::from(endpoint),
        Value::from(value),
        Value::from(permalink),
    ];
    let filtered = hooks::filter::<P>("woocommerce_get_endpoint_url", Value::from(url), &args);
    text(filtered)
}
