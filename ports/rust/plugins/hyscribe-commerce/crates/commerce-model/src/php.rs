// SPDX-License-Identifier: AGPL-3.0-or-later

//! The PHP functions the helpers stand on, as PHP answers them.

use alloc::format;
use alloc::string::String;

use crate::entities::ENTITIES;

const DAYS: [&str; 7] = [
    "Sunday",
    "Monday",
    "Tuesday",
    "Wednesday",
    "Thursday",
    "Friday",
    "Saturday",
];
const MONTHS: [&str; 12] = [
    "January",
    "February",
    "March",
    "April",
    "May",
    "June",
    "July",
    "August",
    "September",
    "October",
    "November",
    "December",
];

/// Days since 1970-01-01 of a proleptic Gregorian date.
fn days_from_civil(year: i64, month: i64, day: i64) -> i64 {
    let year = year - i64::from(month <= 2);
    let era = year.div_euclid(400);
    let yoe = year - era * 400;
    let doy = (153 * (month + if month > 2 { -3 } else { 9 }) + 2) / 5 + day - 1;
    era * 146_097 + yoe * 365 + yoe / 4 - yoe / 100 + doy - 719_468
}

/// The year, month and day of a day count since 1970-01-01.
fn civil_from_days(days: i64) -> (i64, i64, i64) {
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let doe = z - era * 146_097;
    let yoe = (doe - doe / 1460 + doe / 36_524 - doe / 146_096) / 365;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let day = doy - (153 * mp + 2) / 5 + 1;
    let month = if mp < 10 { mp + 3 } else { mp - 9 };
    (yoe + era * 400 + i64::from(month <= 2), month, day)
}

fn leap(year: i64) -> bool {
    year % 4 == 0 && (year % 100 != 0 || year % 400 == 0)
}

/// `gmmktime( $hour, $minute, $second, $month, $day, $year )`: fields out of
/// range carry over, and a year under 70 is 20xx, 70 to 100 is 19xx.
pub fn gmmktime(hour: i64, minute: i64, second: i64, month: i64, day: i64, year: i64) -> i64 {
    let year = match year {
        0..=69 => year + 2000,
        70..=100 => year + 1900,
        _ => year,
    };
    utc_seconds(hour, minute, second, month, day, year)
}

/// The same with the year as given.
pub fn utc_seconds(hour: i64, minute: i64, second: i64, month: i64, day: i64, year: i64) -> i64 {
    let months = year * 12 + (month - 1);
    let days = days_from_civil(months.div_euclid(12), months.rem_euclid(12) + 1, 1) + day - 1;
    days * 86_400 + hour * 3600 + minute * 60 + second
}

/// `gmdate( $format, $timestamp )` in English.
pub fn gmdate(format: &str, timestamp: i64) -> String {
    let days = timestamp.div_euclid(86_400);
    let secs = timestamp.rem_euclid(86_400);
    let (year, month, day) = civil_from_days(days);
    let (hour, minute, second) = (secs / 3600, secs % 3600 / 60, secs % 60);
    let weekday = (days + 4).rem_euclid(7);
    let yday = days - days_from_civil(year, 1, 1);
    let month_days = [
        31,
        28 + i64::from(leap(year)),
        31,
        30,
        31,
        30,
        31,
        31,
        30,
        31,
        30,
        31,
    ];
    let name = |names: &'static [&'static str], at: i64| -> &'static str {
        usize::try_from(at)
            .ok()
            .and_then(|at| names.get(at))
            .copied()
            .unwrap_or("")
    };
    let hour12 = if hour % 12 == 0 { 12 } else { hour % 12 };
    let mut out = String::new();
    let mut chars = format.chars();
    while let Some(c) = chars.next() {
        match c {
            'd' => out += &format!("{day:02}"),
            'D' => out += name(&DAYS, weekday).get(..3).unwrap_or(""),
            'j' => out += &format!("{day}"),
            'l' => out += name(&DAYS, weekday),
            'N' => out += &format!("{}", if weekday == 0 { 7 } else { weekday }),
            'S' => {
                out += match day {
                    1 | 21 | 31 => "st",
                    2 | 22 => "nd",
                    3 | 23 => "rd",
                    _ => "th",
                }
            }
            'w' => out += &format!("{weekday}"),
            'z' => out += &format!("{yday}"),
            'W' | 'o' => {
                let iso_day = if weekday == 0 { 7 } else { weekday };
                let thursday = days - iso_day + 4;
                let (iso_year, ..) = civil_from_days(thursday);
                let week = (thursday - days_from_civil(iso_year, 1, 1)) / 7 + 1;
                out += &if c == 'W' {
                    format!("{week:02}")
                } else {
                    format!("{iso_year}")
                };
            }
            'F' => out += name(&MONTHS, month - 1),
            'm' => out += &format!("{month:02}"),
            'M' => out += name(&MONTHS, month - 1).get(..3).unwrap_or(""),
            'n' => out += &format!("{month}"),
            't' => {
                out += &format!(
                    "{}",
                    month_days
                        .get(usize::try_from(month - 1).unwrap_or(0))
                        .unwrap_or(&0)
                )
            }
            'L' => out += if leap(year) { "1" } else { "0" },
            'Y' => out += &year_text(year),
            'y' => out += &format!("{:02}", year % 100),
            'a' => out += if hour < 12 { "am" } else { "pm" },
            'A' => out += if hour < 12 { "AM" } else { "PM" },
            'B' => {
                out += &format!(
                    "{:03}",
                    ((timestamp + 3600).rem_euclid(86_400) * 1000 / 86_400)
                )
            }
            'g' => out += &format!("{hour12}"),
            'G' => out += &format!("{hour}"),
            'h' => out += &format!("{hour12:02}"),
            'H' => out += &format!("{hour:02}"),
            'i' => out += &format!("{minute:02}"),
            's' => out += &format!("{second:02}"),
            'u' => out += "000000",
            'v' => out += "000",
            'e' => out += "UTC",
            'I' | 'Z' => out += "0",
            'O' => out += "+0000",
            'P' => out += "+00:00",
            'p' => out += "Z",
            'T' => out += "GMT",
            'c' => {
                out += &format!(
                    "{year:04}-{month:02}-{day:02}T{hour:02}:{minute:02}:{second:02}+00:00"
                )
            }
            'r' => {
                let (weekday, month) = (
                    name(&DAYS, weekday).get(..3).unwrap_or(""),
                    name(&MONTHS, month - 1).get(..3).unwrap_or(""),
                );
                out += &format!(
                    "{weekday}, {day:02} {month} {year:04} {hour:02}:{minute:02}:{second:02} +0000"
                );
            }
            'U' => out += &format!("{timestamp}"),
            '\\' => out.extend(chars.next()),
            other => out.push(other),
        }
    }
    out
}

/// `html_entity_decode( $text )` with its default flags: HTML 4.01's named
/// entities and the numeric ones PHP allows, quotes of both kinds included.
pub fn html_entity_decode(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    let mut rest = text;
    while let Some(at) = rest.find('&') {
        out.push_str(rest.get(..at).unwrap_or(""));
        rest = rest.get(at..).unwrap_or("");
        match entity(rest) {
            Some((decoded, used)) => {
                out.push(decoded);
                rest = rest.get(used..).unwrap_or("");
            }
            None => {
                out.push('&');
                rest = rest.get(1..).unwrap_or("");
            }
        }
    }
    out.push_str(rest);
    out
}

/// The character of the entity `text` starts with, and its length.
fn entity(text: &str) -> Option<(char, usize)> {
    let (name, _) = text.split_at(1).1.split_once(';')?;
    let used = name.len() + 2;
    let Some(number) = name.strip_prefix('#') else {
        let at = ENTITIES.partition_point(|(known, _)| *known < name);
        let (_, code) = ENTITIES.get(at).filter(|(known, _)| *known == name)?;
        return char::from_u32(*code).map(|c| (c, used));
    };
    let (digits, radix) = match number.strip_prefix(['x', 'X']) {
        Some(hex) => (hex, 16),
        None => (number, 10),
    };
    if digits.is_empty() || !digits.chars().all(|c| c.is_digit(radix)) {
        return None;
    }
    let code = u32::from_str_radix(digits, radix).ok()?;
    let allowed =
        matches!(code, 0x20..=0x7E | 0x09 | 0x0A | 0x0D | 0xA0..=0xD7FF | 0xE000..=0x10_FFFF);
    char::from_u32(code).filter(|_| allowed).map(|c| (c, used))
}

/// `htmlspecialchars( $text )` with its default flags.
pub fn htmlspecialchars(text: &str) -> String {
    let mut out = String::with_capacity(text.len());
    for c in text.chars() {
        match c {
            '&' => out.push_str("&amp;"),
            '<' => out.push_str("&lt;"),
            '>' => out.push_str("&gt;"),
            '"' => out.push_str("&quot;"),
            '\'' => out.push_str("&#039;"),
            c => out.push(c),
        }
    }
    out
}

/// A year with at least four digits, a minus sign before a negative one.
fn year_text(year: i64) -> String {
    format!("{}{:04}", if year < 0 { "-" } else { "" }, year.abs())
}
