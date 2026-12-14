// SPDX-License-Identifier: AGPL-3.0-or-later

//! WooCommerce's activation, deactivation and uninstall: `WC_Install` and
//! `uninstall.php`.
//!
//! WooCommerce is Copyright (c) 2015 WooThemes, Automattic and the
//! contributors, released under the GPL version 3 or later.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use hyscribe_sdk::db::{self, Db};
use hyscribe_sdk::{SdkError, Value, clock, cron, i18n, json, options, roles, transients};

/// `WC_VERSION`.
pub const VERSION: &str = "11.3.2";

/// `WC()->db_version`, which `verify_base_tables()` saves once the tables
/// are there.
pub const SCHEMA_VERSION: &str = "920";

/// The plugin file, as `active_plugins` names it.
pub const PLUGIN: &str = "woocommerce/woocommerce.php";

/// `WC_Install::NEWLY_INSTALLED_OPTION`.
pub const NEWLY_INSTALLED: &str = "woocommerce_newly_installed";

/// `get_schema()` on a new site, as `create_tables()` gives it dbDelta().
const SCHEMA: &str = include_str!("schema.sql");

/// Action Scheduler's tables, each a dbDelta() of its own.
const SCHEDULER: &str = include_str!("actionscheduler.sql");

/// The options `create_options()` and the features' defaults add on a new
/// site: name, autoload (`on`, `off` or `auto`), kind and value. A `json`
/// value is an array; `{admin_email}` stands for the site's address.
pub const OPTIONS: &str = include_str!("options.tsv");

/// Action Scheduler's schemas: option, version and how many of
/// [`SCHEDULER`]'s tables are its own, in order.
const SCHEDULER_SCHEMAS: [(&str, u32, usize); 2] = [
    ("schema-ActionScheduler_StoreSchema", 8, 3),
    ("schema-ActionScheduler_LoggerSchema", 3, 1),
];

/// The events `clear_cron_jobs()` takes off.
pub const OLD_CRON: [&str; 8] = [
    "woocommerce_scheduled_sales",
    "woocommerce_cancel_unpaid_orders",
    "woocommerce_cleanup_sessions",
    "woocommerce_cleanup_personal_data",
    "woocommerce_cleanup_logs",
    "woocommerce_geoip_updater",
    "woocommerce_tracker_send_event",
    "woocommerce_cleanup_rate_limits",
];

/// The events `uninstall.php` takes off besides [`OLD_CRON`].
pub const ADMIN_CRON: [&str; 3] = [
    "wc_admin_daily",
    "generate_category_lookup_table",
    "wc_admin_unsnooze_admin_notes",
];

/// The events the deactivation hooks take off: the stock notifications'
/// daily task, the orders milestone and the marketplace promotions.
pub const DEACTIVATION_CRON: [&str; 3] = [
    "customer_stock_notifications_daily",
    "wc_admin_process_orders_milestone",
    "woocommerce_marketplace_cron_fetch_promotions",
];

/// `migrate_options()`: wc-admin's old option names under their new ones.
pub const MIGRATED: [(&str, &str); 12] = [
    ("woocommerce_onboarding_profile", "wc_onboarding_profile"),
    (
        "woocommerce_admin_install_timestamp",
        "wc_admin_install_timestamp",
    ),
    ("woocommerce_onboarding_opt_in", "wc_onboarding_opt_in"),
    ("woocommerce_admin_import_stats", "wc_admin_import_stats"),
    ("woocommerce_admin_version", "wc_admin_version"),
    (
        "woocommerce_admin_last_orders_milestone",
        "wc_admin_last_orders_milestone",
    ),
    (
        "woocommerce_admin-wc-helper-last-refresh",
        "wc-admin-wc-helper-last-refresh",
    ),
    (
        "woocommerce_admin_report_export_status",
        "wc_admin_report_export_status",
    ),
    (
        "woocommerce_task_list_complete",
        "woocommerce_task_list_complete",
    ),
    (
        "woocommerce_task_list_hidden",
        "woocommerce_task_list_hidden",
    ),
    (
        "woocommerce_extended_task_list_complete",
        "woocommerce_extended_task_list_complete",
    ),
    (
        "woocommerce_extended_task_list_hidden",
        "woocommerce_extended_task_list_hidden",
    ),
];

/// The tax classes a new shop starts with: name and slug.
const TAX_CLASSES: [(&str, &str); 2] =
    [("Reduced rate", "reduced-rate"), ("Zero rate", "zero-rate")];

/// A SQL file's statements, its licence line taken off.
fn body(sql: &str) -> &str {
    sql.split_once('\n').map_or("", |(_, rest)| rest)
}

/// A statement for the site's prefix and collation.
fn statement(sql: &str, prefix: &str, collate: &str) -> String {
    sql.replace("{prefix}", prefix)
        .replace("{collate}", collate)
}

/// `get_schema()`'s statements, as `create_tables()` gives them dbDelta().
pub fn schema(prefix: &str, collate: &str) -> String {
    statement(body(SCHEMA), prefix, collate)
}

/// Action Scheduler's table definitions, in the order it creates them.
pub fn scheduler_tables(prefix: &str, collate: &str) -> Vec<String> {
    body(SCHEDULER)
        .split("\n-- next\n")
        .map(|sql| statement(sql, prefix, collate))
        .collect()
}

/// Whether a stored Action Scheduler schema version is older than
/// `version`: `version_compare()` of the versions it writes,
/// `<version>.0.<time>`, none read as 0.
pub fn schema_outdated(stored: Option<&Value>, version: u32) -> bool {
    let major = match stored {
        Some(Value::Text(text)) => {
            let digits = text.split('.').next().unwrap_or_default();
            digits.parse::<u32>().unwrap_or(0)
        }
        Some(Value::Int(n)) => u32::try_from(*n).unwrap_or(0),
        _ => 0,
    };
    major < version
}

/// PHP's truthiness of an option's value.
pub fn truthy(value: Option<&Value>) -> bool {
    match value {
        None | Some(Value::Null) => false,
        Some(Value::Bool(b)) => *b,
        Some(Value::Int(n)) => *n != 0,
        Some(Value::Float(f)) => *f != 0.0,
        Some(Value::Text(text)) => !text.is_empty() && text != "0",
        Some(Value::Json(array)) => !matches!(array.trim(), "[]" | "{}"),
    }
}

/// `in_array( 'setup', (array) $value, true )`.
pub fn has_setup(value: Option<&Value>) -> bool {
    let setup = |item: &serde_json::Value| item.as_str() == Some("setup");
    match value {
        Some(Value::Text(text)) => text == "setup",
        Some(Value::Json(array)) => match serde_json::from_str::<serde_json::Value>(array) {
            Ok(serde_json::Value::Array(items)) => items.iter().any(setup),
            Ok(serde_json::Value::Object(items)) => items.values().any(setup),
            _ => false,
        },
        _ => false,
    }
}

/// An option's autoload as `add_option()` takes it: `on`, `off`, else
/// WordPress's own choice.
pub fn autoload(flag: &str) -> Option<bool> {
    match flag {
        "on" => Some(true),
        "off" => Some(false),
        _ => None,
    }
}

/// An option of [`OPTIONS`] as activation adds it: name, value and autoload.
pub fn option(line: &str, admin_email: &str) -> Option<(String, Value, Option<bool>)> {
    let mut cells = line.splitn(4, '\t');
    let name = cells.next().unwrap_or_default();
    let (flag, kind, raw) = (cells.next()?, cells.next()?, cells.next()?);
    let value = match kind {
        "json" => {
            let quoted = json::string(admin_email);
            let inner = quoted.get(1..quoted.len() - 1).unwrap_or_default();
            Value::Json(raw.replace("{admin_email}", inner))
        }
        "i18n" => Value::Text(i18n::translate(raw)),
        _ => Value::Text(raw.replace("{admin_email}", admin_email)),
    };
    Some((name.into(), value, autoload(flag)))
}

/// `get_core_capabilities()`, in order.
pub fn core_capabilities() -> Vec<String> {
    let core = [
        "manage_woocommerce",
        "create_customers",
        "view_woocommerce_reports",
    ];
    let mut caps: Vec<String> = core.iter().map(ToString::to_string).collect();
    for kind in ["product", "shop_order", "shop_coupon"] {
        caps.extend([
            format!("edit_{kind}"),
            format!("read_{kind}"),
            format!("delete_{kind}"),
            format!("edit_{kind}s"),
            format!("edit_others_{kind}s"),
            format!("publish_{kind}s"),
            format!("read_private_{kind}s"),
            format!("delete_{kind}s"),
            format!("delete_private_{kind}s"),
            format!("delete_published_{kind}s"),
            format!("delete_others_{kind}s"),
            format!("edit_private_{kind}s"),
            format!("edit_published_{kind}s"),
            format!("manage_{kind}_terms"),
            format!("edit_{kind}_terms"),
            format!("delete_{kind}_terms"),
            format!("assign_{kind}_terms"),
        ]);
    }
    caps
}

/// Host calls that stop at the first failure: the calls after it are not
/// made and answer their type's default, and the failure is the answer.
#[derive(Default)]
struct Calls {
    failed: Option<SdkError>,
}

impl Calls {
    fn call<T: Default>(&mut self, call: impl FnOnce() -> Result<T, SdkError>) -> T {
        if self.failed.is_some() {
            return T::default();
        }
        call().unwrap_or_else(|error| {
            self.failed = Some(error);
            T::default()
        })
    }

    fn get(&mut self, name: &str) -> Option<Value> {
        self.call(|| options::get(name))
    }

    fn set(&mut self, name: &str, value: Value) {
        self.call(|| options::set(name, &value, None));
    }
}

/// A statement's answer, its error as the failure.
fn answered<T>(answer: Option<T>, wpdb: &Db) -> Result<T, SdkError> {
    answer.ok_or_else(|| SdkError::Failed(wpdb.last_error.clone()))
}

/// `is_new_install()`: no version yet, or a store that is not live, has not
/// finished its setup, and has no shop page and no products.
fn is_new_install(c: &mut Calls, wpdb: &mut Db) -> bool {
    if c.get("woocommerce_version").is_none() {
        return true;
    }
    if c.get("woocommerce_coming_soon") == Some("no".into())
        || has_setup(c.get("woocommerce_task_list_completed_lists").as_ref())
        || truthy(c.get("woocommerce_shop_page_id").as_ref())
    {
        return false;
    }
    let posts = c.call(|| db::table("posts"));
    let query = db::prepare(
        &format!("SELECT COUNT(*) FROM {posts} WHERE post_type = %s"),
        &["product".into()],
    );
    c.call(|| answered(wpdb.get_var(query, 0, 0), wpdb)) == b"0"
}

/// Action Scheduler's `register_tables()`: its tables through dbDelta() and
/// the schema's version, for each schema older than its own.
fn create_scheduler_tables(c: &mut Calls, prefix: &str, collate: &str, now: i64) {
    let mut tables = scheduler_tables(prefix, collate).into_iter();
    for (option, version, count) in SCHEDULER_SCHEMAS {
        let mine: Vec<String> = tables.by_ref().take(count).collect();
        if !schema_outdated(c.get(option).as_ref(), version) {
            continue;
        }
        for table in mine {
            c.call(|| db::delta(&table));
        }
        c.set(option, Value::Text(format!("{version}.0.{now}")));
    }
}

/// `create_options()`, the features' defaults among them.
fn create_options(c: &mut Calls) {
    let email = c.get("admin_email");
    let email = email.as_ref().and_then(Value::text).unwrap_or_default();
    for (name, value, autoload) in OPTIONS.lines().filter_map(|line| option(line, email)) {
        let added = c.call(|| options::add(&name, &value, autoload));
        if added && name == "woocommerce_feature_email_improvements_enabled" {
            email_improvements_disabled(c);
        }
    }
}

/// What the email settings and the features screen record when the email
/// improvements feature turns off, as its default does.
fn email_improvements_disabled(c: &mut Calls) {
    let count = c.get("woocommerce_email_improvements_disabled_count");
    let count: i64 = count
        .as_ref()
        .and_then(Value::text)
        .and_then(|n| n.parse().ok())
        .unwrap_or(0);
    let date = c.call(|| clock::current_time("mysql", true).map(Some));
    let date = date.unwrap_or(Value::Null);
    c.set(
        "woocommerce_email_improvements_disabled_count",
        Value::Int(count + 1),
    );
    c.call(|| {
        options::add(
            "woocommerce_email_improvements_first_disabled_at",
            &date,
            None,
        )
    });
    c.set("woocommerce_email_improvements_last_disabled_at", date);
    c.call(|| transients::set("wc_settings_email_improvements_reverted", &"yes".into(), 15));
}

/// `WC_Tax::create_tax_class()` of each class a new shop starts with,
/// unless its name or slug is taken.
fn create_tax_classes(c: &mut Calls, wpdb: &mut Db) {
    let table = c.call(|| db::table("wc_tax_rate_classes"));
    let query = format!("SELECT name FROM {table} UNION ALL SELECT slug FROM {table}");
    let taken = c.call(|| Ok(wpdb.get_col(query.as_str(), 0)));
    for (name, slug) in TAX_CLASSES {
        if taken
            .iter()
            .flatten()
            .any(|used| used == name.as_bytes() || used == slug.as_bytes())
        {
            continue;
        }
        let data = [("name", name.into()), ("slug", slug.into())];
        c.call(|| answered(wpdb.insert(&table, &data, &[]), wpdb));
    }
}

/// `migrate_options()`.
fn migrate_options(c: &mut Calls) {
    for (new, old) in MIGRATED {
        let Some(value) = c.get(old) else {
            continue;
        };
        let value = match value.text() {
            Some("1") => "yes".into(),
            Some("0") => "no".into(),
            _ => value,
        };
        c.set(new, value);
        if new != old {
            c.call(|| options::delete(old));
        }
    }
}

/// `create_roles()` without the shop manager: the customer role, and
/// WooCommerce's capabilities for administrators.
fn create_roles(c: &mut Calls) {
    c.call(|| roles::add("customer", "Customer", &[("read", true)]));
    for cap in core_capabilities() {
        c.call(|| roles::add_cap("administrator", &cap, true));
    }
}

/// `WC_Install::install()` as activation runs it, with Action Scheduler's
/// tables, which it creates as it loads, first.
pub fn activate() -> Result<(), SdkError> {
    let c = &mut Calls::default();
    let now = c.call(clock::time);
    let prefix = c.call(db::prefix);
    let collate = c.call(db::charset_collate);
    create_scheduler_tables(c, &prefix, &collate, now);
    c.call(|| db::delta(&schema(&prefix, &collate)));
    let mut wpdb = Db::default();
    let new = is_new_install(c, &mut wpdb);
    if new && c.get(NEWLY_INSTALLED).is_none() {
        c.set(NEWLY_INSTALLED, "yes".into());
    }
    c.call(|| transients::delete("wc_attribute_taxonomies"));
    c.set("woocommerce_schema_version", SCHEMA_VERSION.into());
    c.call(|| options::delete("woocommerce_schema_missing_tables"));
    create_options(c);
    if new {
        create_tax_classes(c, &mut wpdb);
    }
    migrate_options(c);
    create_roles(c);
    for hook in OLD_CRON {
        c.call(|| cron::unschedule(hook, &[]));
    }
    if new {
        c.call(|| transients::set("_wc_activation_redirect", &Value::Int(1), 30));
    }
    c.set("woocommerce_version", VERSION.into());
    if c.get("woocommerce_db_version").is_none() {
        c.set("woocommerce_db_version", VERSION.into());
    }
    c.call(|| {
        options::add(
            "woocommerce_admin_install_timestamp",
            &Value::Int(now),
            None,
        )
    });
    c.call(|| transients::set("woocommerce_activated_plugin", &PLUGIN.into(), 0));
    c.call(|| transients::set("wc_attribute_taxonomies", &Value::Json("[]".into()), 0));
    c.failed.take().map_or(Ok(()), Err)
}

/// The deactivation hooks: their events taken off.
pub fn deactivate() -> Result<(), SdkError> {
    for hook in DEACTIVATION_CRON {
        cron::unschedule(hook, &[])?;
    }
    Ok(())
}

/// `uninstall.php` without `WC_REMOVE_ALL_DATA`: its events taken off, the
/// shop's data kept.
pub fn uninstall() -> Result<(), SdkError> {
    for hook in OLD_CRON.iter().chain(&ADMIN_CRON) {
        cron::unschedule(hook, &[])?;
    }
    Ok(())
}

#[cfg(test)]
mod golden;
#[cfg(test)]
mod tests;
