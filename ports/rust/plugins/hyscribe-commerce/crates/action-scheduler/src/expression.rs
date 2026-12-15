// SPDX-License-Identifier: AGPL-3.0-or-later
// Ported from the cron-expression library Action Scheduler bundles in
// lib/cron-expression, under the MIT licence:
// Copyright (c) 2011 Michael Dowling <mtdowling@gmail.com> and contributors
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

//! `CronExpression`: a cron expression's next run in UTC, with the PHP 8
//! comparisons its fields make. Where PHP would loop without end, it fails.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec::Vec;

use crate::date::{Civil, civil, on, timestamp};
use crate::php::{Fault, Php, add, eq, intval, le, lt, rem};

/// Why a cron expression has no next run: PHP's message, and whether PHP
/// throws an `Error` rather than an `Exception`.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct CronError {
    /// The message PHP throws.
    pub message: String,
    /// An `Error` (a `TypeError`, say), which Action Scheduler does not
    /// catch where it catches an `Exception`.
    pub error: bool,
}

impl CronError {
    fn exception(message: String) -> CronError {
        CronError {
            message,
            error: false,
        }
    }
}

impl From<Fault> for CronError {
    fn from(fault: Fault) -> CronError {
        CronError {
            message: fault.message,
            error: true,
        }
    }
}

/// A cron expression: its parts by position, in the order PHP's array
/// holds them.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Cron {
    parts: Vec<(Option<i64>, String)>,
}

const MINUTE: i64 = 0;
const HOUR: i64 = 1;
const DAY: i64 = 2;
const MONTH: i64 = 3;
const WEEKDAY: i64 = 4;
const YEAR: i64 = 5;

/// The order `getRunDate()` checks the fields in.
const ORDER: [i64; 6] = [YEAR, MONTH, DAY, WEEKDAY, HOUR, MINUTE];

const MONTHS: [&str; 12] = [
    "JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC",
];

const DAYS: [&str; 7] = ["SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"];

/// Steps a range may take before PHP's loop over it is taken as endless.
const STEPS: usize = 10_000;

fn endless(value: &str) -> CronError {
    CronError::exception(format!("CRON field value {value} never ends"))
}

/// PHP's `trim()`.
fn trim(text: &str) -> &str {
    text.trim_matches(|c| matches!(c, ' ' | '\t' | '\n' | '\r' | '\0' | '\x0b'))
}

fn s(text: &str) -> Php {
    Php::Str(text.into())
}

/// `str_ireplace( $names, range( $first, ... ), $value )`.
fn names(value: &str, names: &[&str], first: usize) -> String {
    let mut value = String::from(value);
    for (i, name) in names.iter().enumerate() {
        let mut out = String::new();
        let mut rest = value.as_str();
        while let Some(at) = rest.char_indices().map(|(at, _)| at).find(|&at| {
            rest.get(at..at + 3)
                .is_some_and(|word| word.eq_ignore_ascii_case(name))
        }) {
            out.push_str(rest.get(..at).unwrap_or_default());
            out.push_str(&(first + i).to_string());
            rest = rest.get(at + 3..).unwrap_or_default();
        }
        out.push_str(rest);
        value = out;
    }
    value
}

/// `CronExpression_AbstractField::isSatisfied()`.
fn satisfied(date: &str, value: &str) -> Result<bool, CronError> {
    if value.contains('/') {
        return increments(date, value);
    }
    if let Some((from, to)) = value.split_once('-') {
        return Ok(le(&s(trim(from)), &s(date)) && le(&s(date), &s(trim(to))));
    }
    Ok(value == "*" || eq(&s(date), &s(value)))
}

/// `isInIncrementsOfRanges()`.
fn increments(date: &str, value: &str) -> Result<bool, CronError> {
    let (range, step) = value.split_once('/').unwrap_or((value, ""));
    let (range, step) = (trim(range), trim(step));
    if eq(&s(range), &s("*")) || range == "0" {
        return Ok(rem(intval(date), step)? == 0);
    }
    let (offset, to) = range.split_once('-').unwrap_or((range, date));
    if lt(&s(date), &s(offset)) || lt(&s(to), &s(date)) {
        return Ok(false);
    }
    let mut i = s(offset);
    for _ in 0..STEPS {
        if !le(&i, &s(to)) {
            return Ok(false);
        }
        if eq(&i, &s(date)) {
            return Ok(true);
        }
        i = add(&i, &s(step))?;
    }
    Err(endless(value))
}

/// `getNearestWeekday()`'s day of the month, for a day of 1 to 31.
fn nearest_weekday(at: &Civil, target: &str) -> Result<i64, CronError> {
    let digits =
        !target.is_empty() && target.len() <= 2 && target.bytes().all(|b| b.is_ascii_digit());
    let day = match target.parse::<i64>() {
        Ok(day) if digits && (1..=31).contains(&day) => day,
        _ => {
            return Err(CronError::exception(format!(
                "CRON field value {target}W is not read"
            )));
        }
    };
    let first = on(at.year, at.month, day);
    if first.iso_weekday() < 6 {
        return Ok(first.day);
    }
    // PHP's bounds on the day leave only what the month's own check also refuses.
    for adjusted in [day - 1, day + 1, day - 2, day + 2] {
        let near = on(at.year, at.month, adjusted);
        if near.iso_weekday() < 6 && near.month == at.month {
            return Ok(near.day);
        }
    }
    Err(Fault {
        message: "Call to a member function format() on null".into(),
    }
    .into())
}

fn day_of_month(at: &Civil, value: &str) -> Result<bool, CronError> {
    if value == "?" {
        return Ok(true);
    }
    let day = format!("{:02}", at.day);
    if value == "L" {
        return Ok(at.day == at.days_in_month());
    }
    if let Some(w) = value.find('W').filter(|&w| w > 0) {
        let target = value.get(..w).unwrap_or_default();
        return Ok(at.day == nearest_weekday(at, target)?);
    }
    satisfied(&day, value)
}

fn day_of_week(at: &Civil, value: &str) -> Result<bool, CronError> {
    if value == "?" {
        return Ok(true);
    }
    let value = names(value, &DAYS, 0);
    let last = at.days_in_month();
    if let Some(l) = value.find('L').filter(|&l| l > 0) {
        let weekday = value.get(..l).unwrap_or_default().replace('7', "0");
        for day in (1..=last).rev() {
            if eq(
                &Php::Int(on(at.year, at.month, day).weekday()),
                &s(&weekday),
            ) {
                return Ok(at.day == day);
            }
        }
        return Err(endless(&value));
    }
    if value.find('#').is_some_and(|hash| hash > 0) {
        let mut pieces = value.split('#');
        let weekday = pieces.next().unwrap_or_default();
        let nth = pieces.next().unwrap_or_default();
        if lt(&s(weekday), &Php::Int(1)) || lt(&Php::Int(5), &s(weekday)) {
            let message = format!("Weekday must be a value between 1 and 5. {weekday} given");
            return Err(CronError::exception(message));
        }
        if lt(&Php::Int(5), &s(nth)) {
            let message = "There are never more than 5 of a given weekday in a month".into();
            return Err(CronError::exception(message));
        }
        if !eq(&Php::Int(at.iso_weekday()), &s(weekday)) {
            return Ok(false);
        }
        let mut count = 0;
        let found = (1..=last).find(|&day| {
            let same = eq(
                &Php::Int(on(at.year, at.month, day).iso_weekday()),
                &s(weekday),
            );
            count += i64::from(same);
            same && le(&s(nth), &Php::Int(count))
        });
        return Ok(found == Some(at.day));
    }
    let mut value = value;
    if value.find('-').is_some_and(|dash| dash > 0) {
        let mut parts: Vec<String> = value.split('-').map(String::from).collect();
        let seven = parts.first().is_some_and(|first| eq(&s(first), &s("7")));
        for (i, part) in parts.iter_mut().enumerate() {
            match (i, seven) {
                (0, true) => *part = "0".into(),
                (1, false) if eq(&s(part), &s("0")) => *part = "7".into(),
                _ => {}
            }
        }
        value = parts.join("-");
    }
    let day = match value.contains('7') {
        true => at.iso_weekday(),
        false => at.weekday(),
    };
    satisfied(&day.to_string(), &value)
}

/// `CronExpression_FieldInterface::validate()`: any of the field's
/// characters anywhere in the value.
fn valid(position: i64, value: &str) -> bool {
    value.bytes().any(|b| {
        matches!(b, b'*' | b',' | b'/' | b'-' | b'0'..=b'9')
            || match position {
                DAY => matches!(b, b'?' | b'L' | b'W' | b'A'..=b'Z' | b'a'..=b'z'),
                MONTH | WEEKDAY => b.is_ascii_uppercase(),
                _ => false,
            }
    })
}

/// The field's `increment()`, as PHP moves a UTC date forward.
fn increment(position: i64, time: i64) -> Option<i64> {
    let at = civil(time);
    match position {
        MINUTE => time.checked_add(60),
        HOUR => time.checked_add(3600 - time.rem_euclid(3600)),
        DAY | WEEKDAY => time.checked_add(86_400 - time.rem_euclid(86_400)),
        MONTH => {
            let next = civil(timestamp(at.year, at.month + 1, at.day)?);
            timestamp(next.year, next.month, 1)
        }
        _ => timestamp(at.year + 1, 1, 1),
    }
}

impl Cron {
    /// `CronExpression::factory( $expression )`.
    pub fn factory(expression: &str) -> Result<Cron, CronError> {
        let expression = match expression {
            "@yearly" | "@annually" => "0 0 1 1 *",
            "@monthly" => "0 0 1 * *",
            "@weekly" => "0 0 * * 0",
            "@daily" => "0 0 * * *",
            "@hourly" => "0 * * * *",
            expression => expression,
        };
        let space = |c: char| matches!(c, ' ' | '\t' | '\n' | '\r' | '\x0b' | '\x0c');
        let parts: Vec<&str> = expression
            .split(space)
            .filter(|part| !part.is_empty())
            .collect();
        if parts.len() < 5 {
            let message = format!("{expression} is not a valid CRON expression");
            return Err(CronError::exception(message));
        }
        let mut cron = Cron { parts: Vec::new() };
        for (position, part) in (0..).zip(parts) {
            if position > YEAR {
                return Err(CronError::exception(format!(
                    "{position} is not a valid position"
                )));
            }
            if !valid(position, part) {
                let message = format!("Invalid CRON field value {part} as position {position}");
                return Err(CronError::exception(message));
            }
            cron.parts.push((Some(position), part.into()));
        }
        Ok(cron)
    }

    /// A cron expression as a schedule stored it: its parts by key, in
    /// order.
    pub(crate) fn stored(parts: Vec<(Option<i64>, String)>) -> Cron {
        Cron { parts }
    }

    /// `(string) $cron`.
    pub fn expression(&self) -> String {
        let parts: Vec<&str> = self.parts.iter().map(|(_, part)| part.as_str()).collect();
        parts.join(" ")
    }

    /// The parts with their keys, in order.
    pub(crate) fn parts(&self) -> &[(Option<i64>, String)] {
        &self.parts
    }

    fn part(&self, position: i64) -> Option<&str> {
        let found = self.parts.iter().find(|(key, _)| *key == Some(position));
        found.map(|(_, part)| part.as_str())
    }

    fn satisfied_by(position: i64, time: i64, value: &str) -> Result<bool, CronError> {
        let at = civil(time);
        match position {
            MINUTE => satisfied(&format!("{:02}", at.minute), value),
            HOUR => satisfied(&format!("{:02}", at.hour), value),
            DAY => day_of_month(&at, value),
            MONTH => satisfied(&format!("{:02}", at.month), &names(value, &MONTHS, 1)),
            WEEKDAY => day_of_week(&at, value),
            _ => satisfied(&at.year_text(), value),
        }
    }

    /// `getNextRunDate( $from, 0, $allow_current )`: the next Unix time the
    /// expression matches, from `from` at the start of its minute.
    pub fn next_run(&self, from: i64, allow_current: bool) -> Result<i64, CronError> {
        let out_of_range = || CronError::exception("the date is out of range".into());
        let current = from - from.rem_euclid(60);
        let mut next = current;
        'runs: for _ in 0..1000 {
            for position in ORDER {
                let Some(part) = self.part(position) else {
                    continue;
                };
                let mut matched = false;
                for value in part.split(',') {
                    let value = if part.contains(',') {
                        trim(value)
                    } else {
                        value
                    };
                    if Self::satisfied_by(position, next, value)? {
                        matched = true;
                        break;
                    }
                }
                if !matched {
                    next = increment(position, next).ok_or_else(out_of_range)?;
                    continue 'runs;
                }
            }
            if !allow_current && next == current {
                next = increment(MINUTE, next).ok_or_else(out_of_range)?;
                continue;
            }
            return Ok(next);
        }
        Err(CronError::exception("Impossible CRON expression".into()))
    }
}
