// SPDX-License-Identifier: AGPL-3.0-or-later

//! [`Site`] over the host: the request as it came, the site's functions
//! and `{prefix}db7_forms` through `$wpdb`, its statements prepared.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;
use core::cell::RefCell;

use hyscribe_sdk::db::{self, Db, Output, Results, Row};
use hyscribe_sdk::{Value, auth, clock, format as wp, hooks, query, reads, superglobals, urls};

use crate::FormEntries;
use crate::php::Val;
use crate::site::{Entry, Order, Site};

/// The table, without its prefix.
pub const TABLE: &str = "db7_forms";

/// The request, read once, and `$wpdb`.
pub struct Host {
    get: Val,
    request: Val,
    post: Val,
    uri: String,
    table: String,
    db: RefCell<Db>,
}

fn json(read: Result<String, hyscribe_sdk::SdkError>) -> Val {
    let read = read.ok().and_then(|json| Val::parse_json(&json));
    read.unwrap_or(Val::Arr(Vec::new()))
}

fn text(value: Value) -> String {
    match value {
        Value::Text(text) => text,
        _ => String::new(),
    }
}

/// A host value as PHP holds it.
pub fn val(value: Value) -> Val {
    match value {
        Value::Null => Val::Null,
        Value::Bool(b) => Val::Bool(b),
        Value::Int(n) => Val::Int(n),
        Value::Float(f) => Val::Float(format!("{f}")),
        Value::Text(text) => Val::Str(text),
        Value::Json(json) => Val::parse_json(&json).unwrap_or(Val::Null),
    }
}

/// A PHP value as a hook argument.
pub fn value(val: &Val) -> Value {
    match val {
        Val::Null => Value::Null,
        Val::Bool(b) => Value::Bool(*b),
        Val::Int(n) => Value::Int(*n),
        Val::Str(text) => Value::Text(text.clone()),
        val => Value::Json(val.json()),
    }
}

/// The text of a row's column, empty for `NULL` or bytes not UTF-8.
fn column(row: &Row, name: &str) -> String {
    row.text(name).unwrap_or_default().into()
}

fn entry(row: &Row) -> Entry {
    let int = |name: &str| column(row, name).parse().unwrap_or_default();
    Entry {
        id: int("form_id"),
        form: int("form_post_id"),
        value: column(row, "form_value"),
        date: column(row, "form_date"),
    }
}

/// The entries of `OBJECT` rows.
fn entries(results: Results) -> Vec<Entry> {
    match results {
        Results::Rows(rows) => rows.iter().map(entry).collect(),
        _ => Vec::new(),
    }
}

/// The `ORDER BY` of each order, never built from the request.
fn order_by(order: Order) -> &'static str {
    match (order.by_date, order.asc) {
        (true, true) => " ORDER BY form_date ASC",
        (true, false) => " ORDER BY form_date DESC",
        (false, true) => " ORDER BY form_id ASC",
        (false, false) => " ORDER BY form_id DESC",
    }
}

impl Host {
    /// The request as the host gives it.
    pub fn read() -> Host {
        let uri = superglobals::server("REQUEST_URI").ok().flatten();
        Host {
            get: json(superglobals::get()),
            request: json(superglobals::request()),
            post: json(superglobals::post()),
            uri: String::from_utf8_lossy(&uri.unwrap_or_default()).into(),
            table: db::table(TABLE).unwrap_or_default(),
            db: RefCell::new(Db::default()),
        }
    }

    fn rows(&self, query: db::Prepared) -> Vec<Entry> {
        entries(self.db.borrow_mut().get_results(query, Output::Object))
    }

    /// Entries of a form, the pattern applied when given.
    fn of(&self, select: &str, form: u64, like: Option<&str>) -> db::Prepared {
        let table = &self.table;
        let query = format!("SELECT {select} FROM {table} WHERE form_post_id = %d");
        let query = db::prepare(&query, &[Value::Int(form as i64)]);
        match like {
            Some(like) => query + db::prepare(" AND form_value LIKE %s", &[like.into()]),
            None => query,
        }
    }
}

fn string(array: &Val, name: &str) -> Option<String> {
    match array.get(name)? {
        Val::Arr(_) => None,
        value => Some(value.text()),
    }
}

impl Site for Host {
    fn get(&self, name: &str) -> Option<String> {
        string(&self.get, name)
    }

    fn request(&self, name: &str) -> Option<String> {
        string(&self.request, name)
    }

    fn checked(&self) -> Vec<String> {
        let checked = self.post.get("contact_form").map(Val::entries);
        let checked = checked.unwrap_or_default().iter();
        checked.map(|(_, id)| id.text()).collect()
    }

    fn request_uri(&self) -> String {
        self.uri.clone()
    }

    fn origin(&self) -> String {
        let admin = urls::admin_url("", None).unwrap_or_default();
        let after = admin.find("://").map_or(0, |at| at + 3);
        let end = admin.get(after..).and_then(|rest| rest.find('/'));
        let end = end.map_or(admin.len(), |at| after + at);
        admin.get(..end).unwrap_or_default().into()
    }

    fn nonce(&self, action: &str) -> String {
        auth::create_nonce(action)
    }

    fn verify_nonce(&self, nonce: &str, action: &str) -> bool {
        auth::verify_nonce(nonce, action) > 0
    }

    fn can(&self, capability: &str) -> bool {
        auth::can(capability, &[])
    }

    fn title(&self, id: u64) -> String {
        reads::the_title_attribute(id)
            .ok()
            .flatten()
            .unwrap_or_default()
    }

    fn strip_tags(&self, text: &str) -> String {
        wp::wp_strip_all_tags(text, false).unwrap_or_default()
    }

    fn esc_url(&self, url: &str) -> String {
        wp::esc_url(url, None).unwrap_or_default()
    }

    fn uploads_url(&self) -> String {
        let dir = urls::wp_upload_dir(None).map(val).unwrap_or(Val::Null);
        dir.get("baseurl").map(Val::text).unwrap_or_default()
    }

    fn sanitize(&self, text: &str) -> String {
        hyscribe_sdk::wp::sanitize_text_field(text).unwrap_or_default()
    }

    fn now(&self) -> String {
        clock::current_time("Y-m-d H:i:s", false)
            .map(text)
            .unwrap_or_default()
    }

    fn gmdate(&self, format: &str) -> String {
        clock::current_time(format, true)
            .map(text)
            .unwrap_or_default()
    }

    fn filter(&self, hook: &str, given: Val, args: &[Val]) -> Val {
        let args: Vec<Value> = args.iter().map(value).collect();
        val(hooks::filter::<FormEntries>(hook, value(&given), &args))
    }

    fn fire(&self, hook: &str, args: &[Val]) {
        let args: Vec<Value> = args.iter().map(value).collect();
        hooks::fire::<FormEntries>(hook, &args);
    }

    fn forms(&self, offset: u64) -> (Vec<(u64, String)>, u64) {
        let found = query::Query::new()
            .var("post_type", "\"wpcf7_contact_form\"")
            .var("post_status", "\"publish\"")
            .var("order", "\"ASC\"")
            .var("posts_per_page", "10")
            .var("offset", &offset.to_string())
            .posts();
        let Ok(found) = found else {
            return (Vec::new(), 0);
        };
        let forms = found
            .posts
            .iter()
            .map(|post| (post.id, self.title(post.id)));
        (forms.collect(), found.total)
    }

    fn latest(&self, form: u64) -> Option<Entry> {
        let query = self.of("*", form, None) + " ORDER BY form_id DESC LIMIT 1";
        self.rows(query).into_iter().next()
    }

    fn count(&self, form: u64, like: Option<&str>) -> u64 {
        let count = self
            .db
            .borrow_mut()
            .get_var(self.of("COUNT(*)", form, like), 0, 0);
        let count = count.and_then(|count| String::from_utf8(count).ok());
        count
            .and_then(|count| count.parse().ok())
            .unwrap_or_default()
    }

    fn entries(
        &self,
        form: u64,
        like: Option<&str>,
        order: Order,
        start: u64,
        limit: u64,
    ) -> Vec<Entry> {
        let page = [Value::Int(start as i64), Value::Int(limit as i64)];
        let query = self.of("*", form, like) + order_by(order);
        self.rows(query + db::prepare(" LIMIT %d, %d", &page))
    }

    fn entry(&self, form: Option<u64>, id: u64) -> Option<Entry> {
        let table = &self.table;
        let query = format!("SELECT * FROM {table} WHERE form_id = %d");
        let mut query = db::prepare(&query, &[Value::Int(id as i64)]);
        if let Some(form) = form {
            query = query + db::prepare(" AND form_post_id = %d", &[Value::Int(form as i64)]);
        }
        self.rows(query + " LIMIT 1").into_iter().next()
    }

    fn set_value(&self, id: u64, value: &str) {
        let table = &self.table;
        let query = format!("UPDATE {table} SET form_value = %s WHERE form_id = %d");
        let args = [Value::from(value), Value::Int(id as i64)];
        self.db.borrow_mut().query(db::prepare(&query, &args));
    }

    fn delete(&self, id: u64) {
        let id = [("form_id", Value::Int(id as i64))];
        self.db.borrow_mut().delete(&self.table, &id, &["%d"]);
    }

    fn insert(&self, form: u64, value: &str, date: &str) -> u64 {
        let row = [
            ("form_post_id", Value::Int(form as i64)),
            ("form_value", Value::from(value)),
            ("form_date", Value::from(date)),
        ];
        let mut db = self.db.borrow_mut();
        db.insert(&self.table, &row, &[]);
        db.insert_id
    }
}

#[cfg(test)]
mod tests;
