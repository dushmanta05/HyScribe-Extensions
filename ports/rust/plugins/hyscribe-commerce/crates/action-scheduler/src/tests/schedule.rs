// SPDX-License-Identifier: AGPL-3.0-or-later

//! The schedule reader and its grammar past the goldens: PHP 8.4's `unserialize()` answers, as
//! the oracle's `php` gave them, and what the port refuses.

use crate::schedule::{Recurrence, Schedule};
use crate::serial::{Key, Node, parse};
use crate::{Cron, CronError};

/// A serialized property name: `*` for a protected one, else the class.
fn p(owner: &str, name: &str) -> String {
    let name = format!("\0{owner}\0{name}");
    format!("s:{}:\"{name}\";", name.len())
}

fn interval(recurrence: &str) -> String {
    format!(
        "O:32:\"ActionScheduler_IntervalSchedule\":3:{{{}i:1900000000;{}i:1000000000;{}{recurrence}}}",
        p("*", "scheduled_timestamp"),
        p("*", "first_timestamp"),
        p("*", "recurrence")
    )
}

fn cron(recurrence: &str) -> String {
    format!(
        "O:28:\"ActionScheduler_CronSchedule\":3:{{{}i:1900000000;{}i:1000000000;{}{recurrence}}}",
        p("*", "scheduled_timestamp"),
        p("*", "first_timestamp"),
        p("*", "recurrence")
    )
}

#[test]
fn reads_php_s_grammar() {
    let read = |text: &str| parse(text.as_bytes());
    assert_eq!(read("N;"), Some(vec![Node::Null]));
    assert_eq!(read("b:1;"), Some(vec![Node::Bool(true)]));
    assert_eq!(read("b:0;"), Some(vec![Node::Bool(false)]));
    assert_eq!(read("b:2;"), None);
    assert_eq!(read("i:-5;"), Some(vec![Node::Int(-5)]));
    assert_eq!(read("i:+5;"), Some(vec![Node::Int(5)]));
    assert_eq!(read("i:-;"), None);
    assert_eq!(read("d:1.5E+3;"), Some(vec![Node::Float(1500.0)]));
    assert_eq!(read("d:-.5;"), Some(vec![Node::Float(-0.5)]));
    assert_eq!(read("d:.;"), None);
    assert_eq!(read("d:1e;"), None);
    assert_eq!(read("d:1x;"), None);
    assert!(matches!(read("d:NAN;").as_deref(), Some([Node::Float(f)]) if f.is_nan()));
    assert_eq!(read("d:INF;"), Some(vec![Node::Float(f64::INFINITY)]));
    assert_eq!(read("d:-INF;"), Some(vec![Node::Float(f64::NEG_INFINITY)]));
    assert_eq!(read("s:2:\"ab\";"), Some(vec![Node::Str(b"ab".to_vec())]));
    assert_eq!(read("s:3:\"ab\";"), None);
    assert_eq!(read("s:2:\"ab\""), None);
    assert_eq!(read("x:1;"), None);
    assert_eq!(read(""), None);
    // Keys: canonical integers as integers, the last of a repeated key kept.
    let keys = read("a:4:{s:1:\"5\";i:1;s:2:\"05\";i:2;s:2:\"-0\";i:3;i:5;i:4;}");
    let expected = [
        (Key::Int(5), 4),
        (Key::Str(b"05".to_vec()), 2),
        (Key::Str(b"-0".to_vec()), 3),
    ];
    assert!(matches!(keys.as_deref(), Some([Node::Array(members), ..]) if *members == expected));
    assert_eq!(
        read("a:1:{s:2:\"-7\";N;}").map(|nodes| nodes[0].clone()),
        Some(Node::Array(vec![(Key::Int(-7), 1)]))
    );
    assert_eq!(read("a:1:{d:1;N;}"), None);
    assert_eq!(read("a:1:{i:1;N;"), None);
    let deep = |depth: usize| format!("{}N;{}", "a:1:{i:0;".repeat(depth), "}".repeat(depth));
    assert!(read(&deep(100)).is_some());
    assert_eq!(read(&deep(101)), None);
}

#[test]
fn refers_back_only_to_objects_as_php_does() {
    // PHP 8.4: `false` for all but the references to an object.
    let cases = [
        ("a:2:{i:0;i:5;i:1;r:2;}", false),
        ("O:1:\"A\":2:{s:1:\"a\";i:5;s:1:\"b\";r:2;}", false),
        ("O:1:\"A\":2:{s:1:\"a\";i:5;s:1:\"b\";r:1;}", true),
        ("a:2:{i:0;a:0:{}i:1;r:2;}", false),
        (
            "O:1:\"A\":2:{s:1:\"a\";O:8:\"stdClass\":0:{}s:1:\"b\";r:2;}",
            true,
        ),
        (
            "O:1:\"A\":2:{s:1:\"a\";a:1:{i:0;i:7;}s:1:\"b\";r:3;}",
            false,
        ),
        (
            "O:1:\"A\":3:{s:1:\"a\";O:1:\"B\":0:{}s:1:\"b\";r:2;s:1:\"c\";r:3;}",
            true,
        ),
        ("a:1:{i:0;r:1;}", false),
        ("a:1:{i:0;r:0;}", false),
        ("a:1:{i:0;r:9;}", false),
    ];
    for (text, read) in cases {
        assert_eq!(parse(text.as_bytes()).is_some(), read, "{text}");
    }
}

#[test]
fn refuses_recurrences_php_takes_but_never_writes() {
    let factory = format!(
        "{}O:27:\"CronExpression_FieldFactory\":0:{{}}",
        p("CronExpression", "fieldFactory")
    );
    let parts = |parts: &str| {
        format!(
            "O:14:\"CronExpression\":2:{{{}{parts}{factory}}}",
            p("CronExpression", "cronParts")
        )
    };
    let refused = [
        interval("a:0:{}"),
        cron("i:5;"),
        cron("O:14:\"CronExpression\":0:{}"),
        cron(&parts("a:1:{i:0;i:5;}")),
        cron(&parts("i:5;")),
        cron("O:8:\"stdClass\":0:{}"),
        interval("r:2;"),
        format!(
            "O:30:\"ActionScheduler_SimpleSchedule\":1:{{{}d:1.5;}}",
            p("*", "scheduled_timestamp")
        ),
        format!(
            "O:30:\"ActionScheduler_SimpleSchedule\":1:{{{}s:3:\"1.5\";}}",
            p("*", "scheduled_timestamp")
        ),
        format!(
            "O:30:\"ActionScheduler_SimpleSchedule\":1:{{{}s:1:\"x\";}}",
            p("*", "scheduled_timestamp")
        ),
        "a:0:{}".into(),
        "O:15:\"ActionScheduler\":0:{}".into(),
    ];
    for text in refused {
        assert_eq!(Schedule::unserialize(text.as_bytes(), 5), None, "{text:?}");
    }
    let mut latin = format!(
        "O:30:\"ActionScheduler_SimpleSchedule\":1:{{{}s:1:\"",
        p("*", "scheduled_timestamp")
    )
    .into_bytes();
    latin.extend(b"\xe9\";}");
    assert_eq!(Schedule::unserialize(&latin, 5), None);
    let keyed = Schedule::unserialize(cron(&parts("a:1:{s:1:\"x\";s:1:\"5\";}")).as_bytes(), 5);
    let Some(Schedule::Cron { date, first, cron }) = keyed else {
        panic!("{keyed:?}")
    };
    assert_eq!(
        (date, first, cron.expression()),
        (1_900_000_000, 1_000_000_000, "5".into())
    );
    let signed = format!(
        "O:30:\"ActionScheduler_SimpleSchedule\":1:{{{}s:11:\"+1900000000\";}}",
        p("*", "scheduled_timestamp")
    );
    assert_eq!(
        Schedule::unserialize(signed.as_bytes(), 5),
        Some(Schedule::Simple(1_900_000_000))
    );
    let undated = "O:30:\"ActionScheduler_SimpleSchedule\":0:{}";
    assert_eq!(
        Schedule::unserialize(undated.as_bytes(), 5),
        Some(Schedule::Simple(5))
    );
}

#[test]
fn counts_seconds_as_php_casts_the_recurrence() {
    let cases = [
        (Recurrence::Null, 0),
        (Recurrence::Bool(false), 0),
        (Recurrence::Bool(true), 1),
        (Recurrence::Int(60), 60),
        (Recurrence::Float(90.5), 90),
        (Recurrence::Float(1e30), 5_076_964_154_930_102_272),
        (Recurrence::Str("600 seconds".into()), 600),
    ];
    for (recurrence, seconds) in cases {
        assert_eq!(recurrence.seconds(), seconds, "{recurrence:?}");
    }
}

#[test]
fn repeats_only_recurring_schedules_within_range() {
    let refused = |message: &str| CronError {
        message: message.into(),
        error: false,
    };
    let simple = Schedule::Simple(1).repeated(2);
    assert_eq!(
        simple,
        Err(refused("Invalid action - must be a recurring action."))
    );
    let far = Schedule::Interval {
        date: 1,
        first: 1,
        recurrence: Recurrence::Int(i64::MAX),
    };
    assert_eq!(far.repeated(2), Err(refused("the date is out of range")));
    let cron = Schedule::Cron {
        date: 125,
        first: 1,
        cron: Cron::factory("* * * * *").unwrap(),
    };
    let Ok(Schedule::Cron { date, .. }) = cron.repeated(2) else {
        panic!()
    };
    assert_eq!(date, 120);
}

#[test]
fn reads_the_forms_of_earlier_versions() {
    let own = format!(
        "O:32:\"ActionScheduler_CanceledSchedule\":1:{{{}i:1800000000;}}",
        p("ActionScheduler_CanceledSchedule", "timestamp")
    );
    assert_eq!(
        Schedule::unserialize(own.as_bytes(), 5),
        Some(Schedule::Canceled(1_800_000_000))
    );
    let other = cron("O:28:\"ActionScheduler_NullSchedule\":0:{}");
    assert_eq!(Schedule::unserialize(other.as_bytes(), 5), None);
    let expression = format!(
        "O:14:\"CronExpression\":2:{{{}a:1:{{i:0;s:1:\"5\";}}{}O:27:\"CronExpression_FieldFactory\":0:{{}}}}",
        p("CronExpression", "cronParts"),
        p("CronExpression", "fieldFactory")
    );
    let referred = format!(
        "O:28:\"ActionScheduler_CronSchedule\":3:{{{}{expression}{}i:1900000000;{}r:2;}}",
        p("ActionScheduler_CronSchedule", "cron"),
        p("*", "scheduled_timestamp"),
        p("*", "recurrence")
    );
    let read = Schedule::unserialize(referred.as_bytes(), 5);
    let Some(Schedule::Cron { date, cron, .. }) = read else {
        panic!("{read:?}")
    };
    assert_eq!((date, cron.expression()), (1_900_000_000, "5".into()));
}

#[test]
fn refuses_timestamps_and_texts_php_s_reader_would_not_take() {
    let simple = |members: &str| format!("O:30:\"ActionScheduler_SimpleSchedule\":1:{{{members}}}");
    let canceled =
        |members: &str| format!("O:32:\"ActionScheduler_CanceledSchedule\":1:{{{members}}}");
    let half = |owner: &str, name: &str| format!("{}d:1.5;", p(owner, name));
    let schedules = [
        canceled(&half("ActionScheduler_CanceledSchedule", "timestamp")),
        canceled(&half("ActionScheduler_SimpleSchedule", "timestamp")),
        simple(&half("*", "scheduled_timestamp")),
        interval("i:60;").replace("i:1900000000;", "d:1.5;"),
        interval("i:60;").replace("i:1000000000;", "d:1.5;"),
    ];
    for schedule in schedules {
        assert_eq!(
            Schedule::unserialize(schedule.as_bytes(), 5),
            None,
            "{schedule}"
        );
    }
    let mut text = interval("s:1:\"x\";").into_bytes();
    let at = text.len() - 4;
    text[at] = 0xff;
    assert_eq!(Schedule::unserialize(&text, 5), None);
    let expression = format!(
        "O:14:\"CronExpression\":1:{{{}a:1:{{i:0;s:1:\"x\";}}}}",
        p("CronExpression", "cronParts")
    );
    let mut text = cron(&expression).into_bytes();
    let at = text.len() - 6;
    text[at] = 0xff;
    assert_eq!(Schedule::unserialize(&text, 5), None);
}

#[test]
fn writes_what_it_reads() {
    let schedules = [
        Schedule::Canceled(5),
        Schedule::Interval {
            date: 5,
            first: 1,
            recurrence: Recurrence::Bool(false),
        },
    ];
    for schedule in schedules {
        assert_eq!(
            Schedule::unserialize(schedule.serialize().as_bytes(), 9),
            Some(schedule)
        );
    }
}

#[test]
fn stops_repeating_a_stored_expression_php_cannot_run() {
    let refused = |parts: &[&str]| Schedule::Cron {
        date: 10,
        first: 1,
        cron: Cron::stored(
            parts
                .iter()
                .enumerate()
                .map(|(i, part)| (Some(i64::try_from(i).unwrap()), part.to_string()))
                .collect(),
        ),
    };
    let short = refused(&["0"]).repeated(5).unwrap_err();
    assert!(!short.error, "{short:?}");
    let never = refused(&["0", "0", "30", "2", "*"]).repeated(5);
    assert_eq!(
        never.map_err(|error| error.message),
        Err("Impossible CRON expression".into())
    );
}

#[test]
fn reads_every_cut_of_a_schedule_as_nothing() {
    let expression = format!(
        "O:14:\"CronExpression\":1:{{{}a:2:{{i:0;s:1:\"5\";i:1;s:1:\"*\";}}}}",
        p("CronExpression", "cronParts")
    );
    let texts = [
        cron(&expression),
        interval("d:-1.5E+3;"),
        interval("b:1;").replace("i:1000000000;", "s:3:\"-12\";"),
        "a:2:{i:0;O:8:\"stdClass\":0:{}i:1;r:2;}".into(),
    ];
    for text in texts {
        assert!(parse(text.as_bytes()).is_some(), "{text}");
        for end in 0..text.len() {
            let cut = text.get(..end).unwrap_or_default();
            assert_eq!(parse(cut.as_bytes()), None, "{cut}");
        }
    }
    assert_eq!(parse(b"s:18446744073709551615:\"\";"), None);
    assert_eq!(parse(b"d:\xff;"), None);
    assert_eq!(parse(b"r:-1;"), None);
}

#[test]
fn refuses_classes_a_schedule_never_holds() {
    let simple = format!(
        "O:30:\"ActionScheduler_SimpleSchedule\":2:{{{}i:5;s:1:\"x\";O:8:\"DateTime\":0:{{}}}}",
        p("*", "scheduled_timestamp")
    );
    assert_eq!(Schedule::unserialize(simple.as_bytes(), 9), None);
    assert_eq!(parse(b"d:inf;"), None);
}

#[test]
fn keeps_a_date_not_yet_past() {
    let interval = Schedule::Interval {
        date: 120,
        first: 1,
        recurrence: Recurrence::Int(60),
    };
    assert_eq!(interval.repeated(120), Ok(interval.clone()));
    let cron = Schedule::Cron {
        date: 120,
        first: 1,
        cron: Cron::factory("* * * * *").unwrap(),
    };
    let Ok(Schedule::Cron { date, .. }) = cron.repeated(120) else {
        panic!()
    };
    assert_eq!(date, 120);
}
