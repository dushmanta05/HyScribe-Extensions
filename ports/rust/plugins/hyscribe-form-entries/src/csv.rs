// SPDX-License-Identifier: AGPL-3.0-or-later

//! `CFDB7_Export_CSV::download_csv_file()`: a form's entries, newest
//! first, a thousand at a time, each thousand with its own byte order mark
//! and heading, as PHP writes them.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::admin::{self, Load, hidden};
use crate::php::{self, Key, Val};
use crate::site::{Order, Site};

const BATCH: u64 = 1000;

/// The entities a stored value holds, as the export writes them back.
const PLAIN: [(&str, &str); 4] = [
    ("&quot;", "\""),
    ("&#039;", "'"),
    ("&#047;", "/"),
    ("&#092;", "\\"),
];

/// `escape_data()`: a value a spreadsheet would run as a formula, quoted.
fn escape(data: String) -> String {
    match data.starts_with(['=', '+', '-', '@', ';']) {
        true => format!("\"{data}\""),
        false => data,
    }
}

/// `fputcsv( $df, $fields, $delimiter, '"', '' )`.
fn line(out: &mut Vec<u8>, fields: &[String], delimiter: u8) {
    for (n, field) in fields.iter().enumerate() {
        if n > 0 {
            out.push(delimiter);
        }
        let special = [delimiter, b'"', b'\n', b'\r', b'\t', b' '];
        match field.bytes().any(|b| special.contains(&b)) {
            true => {
                out.push(b'"');
                out.extend(field.replace('"', "\"\"").bytes());
                out.push(b'"');
            }
            false => out.extend(field.bytes()),
        }
    }
    out.push(b'\n');
}

/// A column's heading.
fn heading(key: &str) -> String {
    let key = match key {
        "form_date" => "Date",
        "form_id" => "Id",
        key => key,
    };
    let key = php::str_replace(&[("cfdb7_file", ""), ("cfdb7_", ""), ("your-", "")], key);
    php::ucwords(&php::str_replace(&[("-", " "), ("_", " ")], &key))
}

/// The export of form `form`: a PHP fatal error for a form with no entry
/// or a delimiter that is not one byte, as `fputcsv()` takes no other.
pub fn export(site: &dyn Site, form: u64) -> Load {
    let Some(newest) = site.latest(form) else {
        return admin::fatal();
    };
    let Some(Val::Arr(newest)) = Val::unserialize(&newest.value) else {
        return admin::fatal();
    };
    let keys: Vec<Key> = newest.into_iter().map(|(key, _)| key).collect();
    let remove = site
        .filter("cfdb7_remove_underscore_data", Val::Bool(true), &[])
        .truthy();
    let total = site.count(form, None);
    let delimiter = site
        .filter("cfdb7_csv_delimiter", Val::str(","), &[])
        .text();
    let &[delimiter] = delimiter.as_bytes() else {
        return admin::fatal();
    };
    let uploads = format!("{}/cfdb7_uploads", site.uploads_url());
    let order = Order {
        by_date: false,
        asc: false,
    };
    let mut out = Vec::new();
    for batch in 0..=total / BATCH {
        let entries = site.entries(form, None, order, batch * BATCH, BATCH);
        if entries.is_empty() {
            continue;
        }
        let mut columns: Vec<(String, Vec<Option<String>>)> = Vec::new();
        let mut put = |key: &str, line: usize, value: String| {
            if !columns.iter().any(|(k, _)| k == key) {
                columns.push((key.into(), Vec::new()));
            }
            for (_, values) in columns.iter_mut().filter(|(k, _)| k == key) {
                values.truncate(line);
                values.resize(line, None);
                values.push(Some(value.clone()));
            }
        };
        for (line, entry) in entries.iter().enumerate() {
            put("form_id", line, entry.id.to_string());
            put("form_date", line, entry.date.clone());
            for (key, value) in entry.fields().entries() {
                let name = key.text();
                if !keys.contains(key) || remove && hidden(&name) {
                    continue;
                }
                let value = php::str_replace_val(&PLAIN, value);
                let text = match &value {
                    _ if name.contains("cfdb7_file") => match value.truthy() {
                        true => format!("{uploads}/{}", value.text()),
                        false => String::new(),
                    },
                    Val::Arr(_) => value.implode(),
                    value => escape(value.text()),
                };
                put(&name, line, text);
            }
        }
        out.extend([0xEF, 0xBB, 0xBF]);
        let headings: Vec<String> = columns.iter().map(|(key, _)| heading(key)).collect();
        line(&mut out, &headings, delimiter);
        for n in 0..entries.len() {
            let fields: Vec<String> = columns
                .iter()
                .map(|(_, values)| values.get(n).cloned().flatten().unwrap_or_default())
                .collect();
            line(&mut out, &fields, delimiter);
        }
    }
    let name = format!("cfdb7-{}.csv", site.gmdate("Y-m-d"));
    Load::Csv(name, out)
}

#[cfg(test)]
mod tests;
