// SPDX-License-Identifier: AGPL-3.0-or-later

//! Dates in UTC, where Action Scheduler keeps them: a Unix time's fields,
//! PHP's `setDate()` and relative months, and `Y-m-d H:i:s`.

use alloc::format;
use alloc::string::String;

/// A Unix time's date and time.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(crate) struct Civil {
    pub(crate) year: i64,
    pub(crate) month: i64,
    pub(crate) day: i64,
    pub(crate) hour: i64,
    pub(crate) minute: i64,
    pub(crate) second: i64,
}

const DAY: i64 = 86_400;

/// Days from 1970-01-01 to `year`-`month`-01, months past December
/// carried into the years.
fn days_from_civil(year: i64, month: i64) -> i64 {
    let year = year + (month - 1).div_euclid(12);
    let month = (month - 1).rem_euclid(12) + 1;
    let y = if month <= 2 { year - 1 } else { year };
    let era = y.div_euclid(400);
    let yoe = y - era * 400;
    let mp = (month + 9) % 12;
    let doy = (153 * mp + 2) / 5;
    let doe = yoe * 365 + yoe / 4 - yoe / 100 + doy;
    era * 146_097 + doe - 719_468
}

/// The Unix time of a date whose day, month and time may run over, as PHP's `setDate()` and
/// `setTime()` carry them; none past the integers.
pub(crate) fn timestamp(year: i64, month: i64, day: i64) -> Option<i64> {
    let days = i128::from(days_from_civil(year, month)) + i128::from(day) - 1;
    i64::try_from(days * i128::from(DAY)).ok()
}

/// The date of the day `days` after 1970-01-01, at midnight.
fn from_days(days: i64) -> Civil {
    let z = days + 719_468;
    let era = z.div_euclid(146_097);
    let doe = z - era * 146_097;
    let yoe = (doe - doe / 1460 + doe / 36_524 - doe / 146_096) / 365;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let day = doy - (153 * mp + 2) / 5 + 1;
    let month = if mp < 10 { mp + 3 } else { mp - 9 };
    let year = yoe + era * 400 + i64::from(month <= 2);
    Civil {
        year,
        month,
        day,
        hour: 0,
        minute: 0,
        second: 0,
    }
}

/// The date and time of the Unix time `time`.
pub(crate) fn civil(time: i64) -> Civil {
    let seconds = time.rem_euclid(DAY);
    Civil {
        hour: seconds / 3600,
        minute: seconds % 3600 / 60,
        second: seconds % 60,
        ..from_days(time.div_euclid(DAY))
    }
}

/// `setDate( $year, $month, $day )` at midnight, the day carried over.
pub(crate) fn on(year: i64, month: i64, day: i64) -> Civil {
    from_days(days_from_civil(year, month) + day - 1)
}

impl Civil {
    /// `format( 't' )`: the days in the month.
    pub(crate) fn days_in_month(&self) -> i64 {
        let next = days_from_civil(self.year, self.month + 1);
        next - days_from_civil(self.year, self.month)
    }

    /// `format( 'w' )`: 0 for Sunday.
    pub(crate) fn weekday(&self) -> i64 {
        (days_from_civil(self.year, self.month) + self.day + 3).rem_euclid(7)
    }

    /// `format( 'N' )`: 7 for Sunday.
    pub(crate) fn iso_weekday(&self) -> i64 {
        match self.weekday() {
            0 => 7,
            day => day,
        }
    }

    /// `format( 'Y' )`.
    pub(crate) fn year_text(&self) -> String {
        match self.year {
            year if year < 0 => format!("-{:04}", year.unsigned_abs()),
            year => format!("{year:04}"),
        }
    }
}

/// `gmdate( 'Y-m-d H:i:s', $time )`.
pub(crate) fn mysql(time: i64) -> String {
    let at = civil(time);
    let year = at.year_text();
    format!(
        "{year}-{:02}-{:02} {:02}:{:02}:{:02}",
        at.month, at.day, at.hour, at.minute, at.second
    )
}
