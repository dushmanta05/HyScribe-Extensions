// SPDX-License-Identifier: AGPL-3.0-or-later

//! `cfdb7_before_send_mail()`: a submission's fields saved as an entry.
//! Uploaded files are not copied: a field that came as a file keeps its
//! `{name}cfdb7_file` key with an empty name.

use alloc::string::String;
use alloc::vec::Vec;

use crate::php::{self, Val};
use crate::site::Site;

/// What `wpcf7_before_send_mail` gives of a submission.
#[derive(Clone, Debug, PartialEq)]
pub struct Submission {
    /// The contact form's ID.
    pub form: u64,
    /// The names of its form-tags, empty ones included.
    pub tags: Vec<String>,
    /// `get_posted_data()`.
    pub posted: Val,
    /// The keys of `$_FILES`.
    pub files: Vec<String>,
}

/// The quotes, slashes and backslashes a value is stored with as entities.
const ENTITIES: [(&str, &str); 6] = [
    ("\\\"", "&quot;"),
    ("\\'", "&#039;"),
    ("/", "&#047;"),
    ("\\", "&#092;"),
    ("\"", "&quot;"),
    ("'", "&#039;"),
];

/// A filter's answer as a list of names.
fn names(value: &Val) -> Vec<String> {
    value.entries().iter().map(|(_, v)| v.text()).collect()
}

/// The fields as CFDB7 stores them, its filters and actions run, then the
/// entry written: its `form_id`.
pub fn save(site: &dyn Site, submission: &Submission) -> u64 {
    let strict = site
        .filter("cfdb7_strict_keys", Val::Bool(true), &[])
        .truthy();
    let tags: Vec<Val> = submission
        .tags
        .iter()
        .filter(|name| !name.is_empty())
        .map(|name| Val::str(name))
        .collect();
    let allowed = match strict {
        true => Val::Arr(php::list(tags)),
        false => Val::Arr(Vec::new()),
    };
    let recaptcha = Val::Arr(php::list(alloc::vec![Val::str("g-recaptcha-response")]));
    let not_allowed = names(&site.filter("cfdb7_not_allowed_tags", recaptcha, &[]));
    let allowed = names(&site.filter("cfdb7_allowed_tags", allowed, &[]));
    let mut data = Val::Arr(Vec::new());
    data.set("cfdb7_status", Val::str("unread"));
    for (key, value) in submission.posted.entries() {
        let key = key.text();
        if strict && !allowed.contains(&key) {
            continue;
        }
        let file = submission.files.contains(&key);
        if !not_allowed.contains(&key) && !file {
            data.set(&site.sanitize(&key), php::str_replace_val(&ENTITIES, value));
        }
        if file {
            let key = site.sanitize(&key) + "cfdb7_file";
            data.set(&key, Val::str(""));
        }
    }
    let data = site.filter("cfdb7_before_save_data", data, &[]);
    site.fire("cfdb7_before_save", core::slice::from_ref(&data));
    let id = site.insert(submission.form, &data.serialize(), &site.now());
    site.fire("cfdb7_after_save_data", &[Val::Int(id as i64), data]);
    id
}

#[cfg(test)]
mod tests;
