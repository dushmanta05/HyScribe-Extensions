// SPDX-License-Identifier: AGPL-3.0-or-later

//! The rows `reference/golden.sh` recorded from PHP, each a kind and its
//! columns.

use crate::val::Val;

const ORACLE: &str = include_str!("../tests/golden/oracle.tsv");

/// The columns of each row of `kind`.
pub fn rows(kind: &str) -> Vec<Vec<&'static str>> {
    let lines = ORACLE
        .lines()
        .map(|line| line.split('\t').collect::<Vec<_>>());
    let of_kind = lines.filter(|row| row.first() == Some(&kind));
    of_kind
        .map(|row| row.into_iter().skip(1).collect())
        .collect()
}

/// The rows of `kind` recorded in `state`, without the state's column.
pub fn in_state(kind: &str, state: &str) -> Vec<Vec<&'static str>> {
    let rows = rows(kind)
        .into_iter()
        .filter(|row| row.first() == Some(&state));
    rows.map(|row| row.into_iter().skip(1).collect()).collect()
}

/// A JSON column.
pub fn json(column: &str) -> Val {
    Val::parse_json(column).unwrap_or_else(|| panic!("not JSON: {column}"))
}

/// A JSON column holding a string.
pub fn text(column: &str) -> String {
    match json(column) {
        Val::Str(text) => text,
        other => panic!("not a string: {other:?}"),
    }
}

/// The option each state reads, none for `db`, where it is not stored.
pub fn option(state: &str) -> Option<Val> {
    let row = in_state("option", state);
    let held = json(
        row.first()
            .and_then(|row| row.first())
            .copied()
            .unwrap_or("null"),
    );
    (held != Val::Null).then_some(held)
}

/// The states recorded.
pub const STATES: [&str; 5] = ["db", "default", "custom", "strings", "two"];
