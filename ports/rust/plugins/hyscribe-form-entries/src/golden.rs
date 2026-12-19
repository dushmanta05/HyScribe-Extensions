// SPDX-License-Identifier: AGPL-3.0-or-later

//! PHP's recorded answers (`reference/golden.php`) and a [`Site`] over
//! them: the run's forms and entries, the request of a case, and the
//! filters its variant adds, as the oracle added them.

use std::cell::RefCell;
use std::collections::BTreeMap;

use crate::php::{Key, Val};
use crate::site::{Entry, Order, Site};
use crate::url::{Url, esc_url, urldecode};

/// A golden file's rows of `kind`, their columns after the first.
pub fn rows(file: &str, kind: &str) -> Vec<Vec<String>> {
    let path = format!("{}/tests/golden/{file}", env!("CARGO_MANIFEST_DIR"));
    let text = std::fs::read_to_string(path).unwrap();
    let lines = text
        .lines()
        .map(|line| line.split('\t').collect::<Vec<_>>());
    let kinds = lines.filter(|cols| cols[0] == kind);
    kinds
        .map(|cols| cols[1..].iter().map(|c| c.to_string()).collect())
        .collect()
}

/// `{prefix}db7_forms` as activation makes it.
pub fn columns() -> Vec<(String, String, Option<String>)> {
    let collation = Some("utf8mb4_unicode_520_ci".to_string());
    Vec::from([
        ("form_id".into(), "bigint(20)".into(), None),
        ("form_post_id".into(), "bigint(20)".into(), None),
        ("form_value".into(), "longtext".into(), collation),
        ("form_date".into(), "datetime".into(), None),
    ])
}

/// A hex column as text.
pub fn hex(column: &str) -> String {
    String::from_utf8(hex_bytes(column)).unwrap()
}

/// A hex column as bytes.
pub fn hex_bytes(column: &str) -> Vec<u8> {
    let pairs = column.as_bytes().chunks(2);
    pairs
        .map(|pair| u8::from_str_radix(std::str::from_utf8(pair).unwrap(), 16).unwrap())
        .collect()
}

/// The site the oracle's setup made, a case's request on it.
pub struct Fake {
    /// The forms: ID, title and form-tag names.
    pub forms: Vec<(u64, String, Vec<String>)>,
    /// The table.
    pub entries: RefCell<Vec<Entry>>,
    /// `$_GET`.
    pub get: Vec<(String, String)>,
    /// `$_POST`, `contact_form` as its list.
    pub post: Vec<(String, String)>,
    /// `$_POST['contact_form']`.
    pub checked: Vec<String>,
    /// The query string.
    pub query: String,
    /// The case's variant.
    pub variant: String,
    /// The `cfdb7_csv_delimiter` option.
    pub delimiter: String,
    /// What `sanitize_text_field()` answers, by text.
    pub sanitized: BTreeMap<String, String>,
    /// `current_time()`.
    pub now: String,
    /// The save case's filters.
    pub filters: Val,
    /// The actions fired, with their arguments.
    pub fired: RefCell<Vec<(String, Vec<Val>)>>,
    /// Whether the user has every capability.
    pub capable: bool,
}

impl Fake {
    /// The setup's forms and entries.
    pub fn new() -> Fake {
        let forms = rows("setup.tsv", "form").into_iter().map(|cols| {
            let names = Val::parse_json(&cols[2]).unwrap();
            let names = names.entries().iter().map(|(_, n)| n.text()).collect();
            (cols[0].parse().unwrap(), hex(&cols[1]), names)
        });
        let entries = rows("setup.tsv", "entry").into_iter().map(|cols| Entry {
            id: cols[0].parse().unwrap(),
            form: cols[1].parse().unwrap(),
            value: hex(&cols[2]),
            date: cols[3].clone(),
        });
        Fake {
            forms: forms.collect(),
            entries: RefCell::new(entries.collect()),
            get: Vec::new(),
            post: Vec::new(),
            checked: Vec::new(),
            query: String::new(),
            variant: String::new(),
            delimiter: ",".into(),
            sanitized: BTreeMap::new(),
            now: String::new(),
            filters: Val::Arr(Vec::new()),
            fired: RefCell::new(Vec::new()),
            capable: true,
        }
    }

    /// The request of `query`, as `parse_str()` reads it.
    pub fn at(mut self, query: &str) -> Fake {
        self.query = query.into();
        self.get = query
            .split('&')
            .filter(|pair| !pair.is_empty())
            .map(|pair| {
                let (name, value) = pair.split_once('=').unwrap_or((pair, ""));
                (urldecode(name), urldecode(value))
            })
            .collect();
        self
    }

    /// A posted form, given as the oracle's JSON.
    pub fn posting(mut self, json: &Val) -> Fake {
        for (key, value) in json.entries() {
            match value {
                Val::Arr(ids) => self.checked = ids.iter().map(|(_, id)| id.text()).collect(),
                value => self.post.push((key.text(), value.text())),
            }
        }
        self
    }

    /// Form 7004 with one entry holding the fields the list treats apart.
    pub fn odd() -> Fake {
        let fake = Fake::new().at("page=cfdb7-list.php&fid=7004");
        let value = "a:4:{s:12:\"cfdb7_status\";s:6:\"unread\";s:7:\"form_id\";s:1:\"x\";s:5:\"posts\";s:1:\"3\";s:4:\"list\";a:2:{i:0;s:1:\"A\";i:1;s:1:\"B\";}}";
        fake.insert(7004, value, "2026-12-19 10:00:00");
        fake
    }

    /// The entries of form `form`, as the oracle printed them.
    pub fn rows_of(&self, form: u64) -> Vec<Entry> {
        let entries = self.entries.borrow();
        entries.iter().filter(|e| e.form == form).cloned().collect()
    }

    fn like(value: &str, pattern: &str) -> bool {
        let needle = pattern
            .trim_matches('%')
            .replace("\\\\", "\\")
            .to_lowercase();
        value.to_lowercase().contains(&needle)
    }
}

fn find<'a>(pairs: &'a [(String, String)], name: &str) -> Option<&'a String> {
    pairs.iter().rev().find(|(n, _)| n == name).map(|(_, v)| v)
}

impl Site for Fake {
    fn get(&self, name: &str) -> Option<String> {
        find(&self.get, name).cloned()
    }

    fn request(&self, name: &str) -> Option<String> {
        find(&self.post, name)
            .or_else(|| find(&self.get, name))
            .cloned()
    }

    fn checked(&self) -> Vec<String> {
        self.checked.clone()
    }

    fn request_uri(&self) -> String {
        format!("/wp-admin/admin.php?{}", self.query)
    }

    fn origin(&self) -> String {
        "http://example.test".into()
    }

    fn nonce(&self, action: &str) -> String {
        format!("%nonce:{action}%")
    }

    fn verify_nonce(&self, nonce: &str, action: &str) -> bool {
        nonce == self.nonce(action)
    }

    fn can(&self, _: &str) -> bool {
        self.capable
    }

    fn title(&self, id: u64) -> String {
        let form = self.forms.iter().find(|form| form.0 == id);
        form.map(|form| form.1.clone()).unwrap_or_default()
    }

    /// No label the goldens list holds markup.
    fn strip_tags(&self, text: &str) -> String {
        text.into()
    }

    fn esc_url(&self, url: &str) -> String {
        esc_url(&Url::parse(url).text())
    }

    fn uploads_url(&self) -> String {
        "http://127.0.0.1:18077/wp-content/uploads".into()
    }

    fn sanitize(&self, text: &str) -> String {
        self.sanitized
            .get(text)
            .cloned()
            .unwrap_or_else(|| text.into())
    }

    fn now(&self) -> String {
        self.now.clone()
    }

    fn gmdate(&self, format: &str) -> String {
        assert_eq!(format, "Y-m-d");
        "2026-12-19".into()
    }

    fn filter(&self, hook: &str, value: Val, args: &[Val]) -> Val {
        let names = |key: &str| self.filters.get(key).cloned();
        match (hook, self.variant.as_str()) {
            ("cfdb7_remove_underscore_data", "underscore") => Val::Bool(false),
            ("cfdb7_admin_subpage_columns", "columns") => {
                let kept = value
                    .entries()
                    .iter()
                    .filter(|(key, _)| *key != Key::of("menu-1"));
                let mut columns = Val::Arr(kept.cloned().collect());
                columns.set("extra", Val::Str(format!("Extra {}", args[0].text())));
                columns
            }
            ("cfdb7_bulk_actions-toplevel_page_cfdb7-list", "bulk") => {
                let mut actions = Val::Arr(Vec::new());
                for (key, label) in value.entries() {
                    if *key != Key::of("read") {
                        actions.set(&key.text(), label.clone());
                    }
                }
                actions.set("archive", Val::str("Archive <em>all</em>"));
                actions
            }
            ("cfdb7_bulk_actions-toplevel_page_cfdb7-list", "edit") => {
                Val::Arr(Vec::from([(Key::of("edit"), Val::str("Edit"))]))
            }
            ("cfdb7_bulk_actions-toplevel_page_cfdb7-list", "none") => Val::Arr(Vec::new()),
            ("cfdb7_csv_delimiter", "filter") => Val::str("|"),
            ("cfdb7_csv_delimiter", _) => Val::Str(self.delimiter.clone()),
            ("cfdb7_strict_keys", _) if self.filters.get("strict").is_some() => Val::Bool(false),
            ("cfdb7_not_allowed_tags", _) => match names("not_allowed") {
                Some(more) => {
                    let mut all: Vec<Val> = value.entries().iter().map(|e| e.1.clone()).collect();
                    all.extend(more.entries().iter().map(|e| e.1.clone()));
                    Val::Arr(crate::php::list(all))
                }
                None => value,
            },
            ("cfdb7_allowed_tags", _) => names("allowed").unwrap_or(value),
            ("cfdb7_before_save_data", _) if self.filters.get("before_save").is_some() => {
                let mut data = Val::Arr(Vec::new());
                for (key, field) in value.entries() {
                    if *key != Key::of("your-email") {
                        data.set(&key.text(), field.clone());
                    }
                }
                data.set("extra", Val::str("added"));
                data.set("count", Val::Int(3));
                data
            }
            _ => value,
        }
    }

    fn fire(&self, hook: &str, args: &[Val]) {
        self.fired.borrow_mut().push((hook.into(), args.to_vec()));
    }

    fn forms(&self, offset: u64) -> (Vec<(u64, String)>, u64) {
        let forms = self.forms.iter().skip(offset as usize).take(10);
        let forms = forms.map(|form| (form.0, form.1.clone()));
        (forms.collect(), self.forms.len() as u64)
    }

    fn latest(&self, form: u64) -> Option<Entry> {
        self.rows_of(form).into_iter().max_by_key(|entry| entry.id)
    }

    fn count(&self, form: u64, like: Option<&str>) -> u64 {
        self.entries(
            form,
            like,
            Order {
                by_date: false,
                asc: false,
            },
            0,
            u64::MAX,
        )
        .len() as u64
    }

    fn entries(
        &self,
        form: u64,
        like: Option<&str>,
        order: Order,
        start: u64,
        limit: u64,
    ) -> Vec<Entry> {
        let mut rows = self.rows_of(form);
        rows.retain(|entry| like.is_none_or(|like| Fake::like(&entry.value, like)));
        match order.by_date {
            true => rows.sort_by(|a, b| a.date.cmp(&b.date)),
            false => rows.sort_by_key(|entry| entry.id),
        }
        if !order.asc {
            rows.reverse();
        }
        rows.into_iter()
            .skip(start as usize)
            .take(limit as usize)
            .collect()
    }

    fn entry(&self, form: Option<u64>, id: u64) -> Option<Entry> {
        let entries = self.entries.borrow();
        let mut found = entries.iter().filter(|e| e.id == id);
        found
            .find(|e| form.is_none_or(|form| e.form == form))
            .cloned()
    }

    fn set_value(&self, id: u64, value: &str) {
        let mut entries = self.entries.borrow_mut();
        for entry in entries.iter_mut().filter(|e| e.id == id) {
            entry.value = value.into();
        }
    }

    fn delete(&self, id: u64) {
        self.entries.borrow_mut().retain(|entry| entry.id != id);
    }

    fn insert(&self, form: u64, value: &str, date: &str) -> u64 {
        let mut entries = self.entries.borrow_mut();
        let id = entries.iter().map(|e| e.id).max().unwrap_or_default() + 1;
        let (value, date) = (value.into(), date.into());
        entries.push(Entry {
            id,
            form,
            value,
            date,
        });
        id
    }
}
