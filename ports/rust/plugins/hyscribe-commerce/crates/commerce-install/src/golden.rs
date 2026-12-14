// SPDX-License-Identifier: AGPL-3.0-or-later

//! Reads the goldens `reference/writes.php` records, and writes values as
//! PHP stores them, to compare with them.

/// A cell's text: `\xHH` read back as its byte.
pub(crate) fn text(cell: &str) -> String {
    let raw = cell.as_bytes();
    let mut out = Vec::new();
    let mut at = 0;
    while at < raw.len() {
        if raw[at] == b'\\' {
            out.push(u8::from_str_radix(cell.get(at + 2..at + 4).unwrap(), 16).unwrap());
            at += 4;
        } else {
            out.push(raw[at]);
            at += 1;
        }
    }
    String::from_utf8(out).unwrap()
}

/// A golden line: its table, its change and its columns' values.
pub(crate) struct Line {
    pub(crate) table: String,
    pub(crate) op: String,
    pub(crate) columns: Vec<(String, String)>,
}

impl Line {
    /// A column's value.
    pub(crate) fn get(&self, column: &str) -> &str {
        &self
            .columns
            .iter()
            .find(|(name, _)| name == column)
            .unwrap()
            .1
    }
}

/// The golden's lines.
pub(crate) fn lines(golden: &str) -> Vec<Line> {
    golden
        .lines()
        .map(|line| {
            let mut cells = line.split('\t');
            let table = cells.next().unwrap().to_owned();
            let op = cells.next().unwrap().to_owned();
            let columns = cells
                .map(|cell| {
                    let (name, value) = cell.split_once('=').unwrap();
                    (name.to_owned(), text(value))
                })
                .collect();
            Line { table, op, columns }
        })
        .collect()
}

/// `maybe_serialize()` of a JSON array as the host turns it into PHP's:
/// objects and lists of strings, whole numbers and booleans, no escapes.
pub(crate) fn serialize(json: &str) -> String {
    let mut at = json.char_indices().peekable();
    let out = value(json, &mut at);
    assert!(at.next().is_none(), "{json}");
    out
}

type Chars<'a> = core::iter::Peekable<core::str::CharIndices<'a>>;

fn value(json: &str, at: &mut Chars) -> String {
    let (start, first) = *at.peek().unwrap();
    if first == '"' {
        let text = string(at);
        return format!("s:{}:\"{text}\";", text.len());
    }
    if first != '{' && first != '[' {
        while at.peek().is_some_and(|(_, c)| c.is_ascii_alphanumeric()) {
            at.next();
        }
        let end = at.peek().map_or(json.len(), |(i, _)| *i);
        return match json.get(start..end).unwrap() {
            word @ ("true" | "false") => format!("b:{};", u8::from(word == "true")),
            number => format!("i:{number};"),
        };
    }
    at.next();
    let close = if first == '{' { '}' } else { ']' };
    let mut items = Vec::new();
    while at.peek().unwrap().1 != close {
        let mut key = items.len().to_string();
        if close == '}' {
            key = string(at);
            assert_eq!(at.next().unwrap().1, ':');
        }
        let key = match key.parse::<i64>() {
            Ok(n) => format!("i:{n};"),
            Err(_) => format!("s:{}:\"{key}\";", key.len()),
        };
        items.push(key + &value(json, at));
        at.next_if(|(_, c)| *c == ',');
    }
    at.next();
    format!("a:{}:{{{}}}", items.len(), items.concat())
}

fn string(at: &mut Chars) -> String {
    assert_eq!(at.next().unwrap().1, '"');
    let mut out = String::new();
    loop {
        match at.next().unwrap().1 {
            '"' => return out,
            c => out.push(c),
        }
    }
}

#[test]
fn serializes_json_as_php() {
    let json = r#"{"a":[7,"x"],"2":true,"c":false,"d":{}}"#;
    let php = r#"a:4:{s:1:"a";a:2:{i:0;i:7;i:1;s:1:"x";}i:2;b:1;s:1:"c";b:0;s:1:"d";a:0:{}}"#;
    assert_eq!(serialize(json), php);
}
