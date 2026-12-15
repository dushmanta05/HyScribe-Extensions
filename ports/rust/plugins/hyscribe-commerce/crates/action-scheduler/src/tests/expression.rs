// SPDX-License-Identifier: AGPL-3.0-or-later

//! The expressions PHP's library never finishes or reads past its own
//! checks, which the port refuses.

use crate::Cron;

#[test]
fn takes_a_stored_question_mark_for_any_weekday() {
    let parts = ["0", "0", "*", "*", "?"].map(String::from);
    let cron = Cron::stored((0..).map(Some).zip(parts).collect());
    assert_eq!(cron.next_run(1_900_000_000, true), Ok(1_900_022_400));
}

#[test]
fn refuses_what_php_loops_on_or_misreads() {
    // 1899997380 is 17:03, inside the minutes 1 to 5 that a step of 0 never leaves.
    let refused = [
        (
            "1-5/0 * * * *",
            1_899_997_380,
            "CRON field value 1-5/0 never ends",
        ),
        (
            "0 0 * * 9L",
            1_900_000_000,
            "CRON field value 9L never ends",
        ),
        (
            "0 0 ABW * *",
            1_900_000_000,
            "CRON field value ABW is not read",
        ),
        (
            "0 0 100W * *",
            1_900_000_000,
            "CRON field value 100W is not read",
        ),
    ];
    for (expression, from, message) in refused {
        let run = Cron::factory(expression).and_then(|cron| cron.next_run(from, true));
        assert_eq!(
            run.map_err(|error| (error.message, error.error)),
            Err((message.into(), false)),
            "{expression}"
        );
    }
}

#[test]
fn stops_where_the_dates_end() {
    let out = |expression: &str, from: i64| {
        let run = Cron::factory(expression).and_then(|cron| cron.next_run(from, false));
        run.map_err(|error| error.message)
    };
    assert_eq!(
        out("* * * 1 *", i64::MAX - 1000),
        Err("the date is out of range".into())
    );
    assert_eq!(
        out("* * * * *", i64::MAX),
        Err("the date is out of range".into())
    );
    let added = out("1-5/x * * * *", 1_899_997_380).unwrap_err();
    assert!(added.starts_with("Unsupported operand types"), "{added}");
    assert_eq!(crate::date::on(-5, 1, 1).year_text(), "-0005");
}

#[test]
fn takes_any_letter_in_the_day_of_the_month() {
    for day in ["L", "W", "X", "x"] {
        assert!(Cron::factory(&format!("0 0 {day} * *")).is_ok(), "{day}");
    }
    assert!(Cron::factory("0 0 # * *").is_err());
}

#[test]
fn reads_dates_across_centuries() {
    let dates = [
        (0, "1970-01-01 00:00:00", (1970, 1, 1)),
        (-86_400, "1969-12-31 00:00:00", (1969, 12, 31)),
        (-2_208_988_800, "1900-01-01 00:00:00", (1900, 1, 1)),
        (951_782_400, "2000-02-29 00:00:00", (2000, 2, 29)),
        (4_107_542_400, "2100-03-01 00:00:00", (2100, 3, 1)),
        (13_574_563_200, "2400-02-29 00:00:00", (2400, 2, 29)),
    ];
    for (time, text, (year, month, day)) in dates {
        assert_eq!(crate::date::mysql(time), text);
        assert_eq!(
            crate::date::timestamp(year, month, day),
            Some(time),
            "{text}"
        );
    }
    assert_eq!(crate::date::on(0, 1, 1).year_text(), "0000");
}

#[test]
fn reads_each_value_of_a_list_as_php_does() {
    // 1900022400 is Monday 2030-03-18 at midnight: the list's last value matches it.
    let monday = 1_900_022_400;
    let run = |expression: &str, from: i64| {
        let cron = Cron::factory(expression).map_err(|error| error.message)?;
        cron.next_run(from, true).map_err(|error| error.message)
    };
    for expression in ["0 0 W,18 * *", "0 0 * * L,1", "0 0 * * #3,1"] {
        assert_eq!(run(expression, monday), Ok(monday), "{expression}");
    }
    // A range from nothing to Sunday, as PHP compares "" with the day: the next Sunday.
    assert_eq!(run("0 0 * * -0", monday), Ok(monday + 6 * 86_400));
    assert_eq!(run("10-20/0,5 * * * *", 1_899_997_500), Ok(1_899_997_500));
    let given = "Weekday must be a value between 1 and 5. 6 given";
    assert_eq!(run("0 0 * * 6#2,1", monday), Err(given.into()));
    assert_eq!(
        run("0 0 +5W * *", monday),
        Err("CRON field value +5W is not read".into())
    );
}
