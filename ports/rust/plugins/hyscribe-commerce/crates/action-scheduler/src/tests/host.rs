// SPDX-License-Identifier: AGPL-3.0-or-later

//! The store, runner and functions where the host or database fails or answers what PHP's
//! sequences cannot make, each case scripted with the answers in the order statements run.

use std::cell::RefCell;
use std::rc::Rc;

use hyscribe_sdk::db::Results;
use hyscribe_sdk::test::Host;
use hyscribe_sdk::{SdkError, Value};

use super::{Answer, NOW, Shop, render, site};
use crate::date::mysql;
use crate::json::{Json, Key};
use crate::runner::truthy;
use crate::schedule::{Recurrence, Schedule};
use crate::store::{int, rows, sprintf, text};
use crate::{Cron, Kind, Next, Scheduler};

type Reply = Result<Answer, SdkError>;

fn found(columns: &[&str], rows: &[&[&str]]) -> Reply {
    let rows = rows.iter().map(|row| {
        row.iter()
            .map(|cell| Some(cell.as_bytes().to_vec()))
            .collect()
    });
    Ok((
        "SELECT".into(),
        columns.iter().map(|c| c.to_string()).collect(),
        rows.collect(),
        0,
        0,
        None,
    ))
}

fn wrote(verb: &str, affected: u64, id: u64) -> Reply {
    Ok((verb.into(), Vec::new(), Vec::new(), affected, id, None))
}

fn failed(verb: &str, error: &str) -> Reply {
    Ok((
        verb.into(),
        Vec::new(),
        Vec::new(),
        0,
        0,
        Some(error.into()),
    ))
}

/// An action's row as `fetch_action()` selects it.
fn action(hook: &str, status: &str, args: &str, schedule: &Schedule) -> Reply {
    let schedule = schedule.serialize();
    found(
        &[
            "hook",
            "status",
            "args",
            "schedule",
            "priority",
            "group",
            "extended_args",
        ],
        &[&[hook, status, args, &schedule, "10", "", ""]],
    )
}

/// A claim of action 7, its status and its start: the answers up to
/// `fetch_action()`.
fn claimed(status: &str) -> Vec<Reply> {
    vec![
        wrote("INSERT", 1, 1),
        wrote("UPDATE", 1, 0),
        found(
            &["action_id", "scheduled_date_gmt"],
            &[&["7", "2001-09-09 01:46:40"]],
        ),
        found(&["claim_id"], &[&["1"]]),
        found(&["status"], &[&[status]]),
    ]
}

fn scripted(replies: Vec<Reply>) -> (Host<Shop>, Scheduler<Shop>) {
    let host = site();
    host.state(|state| state.answers = replies.into());
    let scheduler = Scheduler::<Shop>::new().unwrap();
    (host, scheduler)
}

/// The statements run, as PHP's `$wpdb` fills them.
fn ran(host: &Host<Shop>) -> Vec<String> {
    host.state(|state| {
        state
            .statements
            .iter()
            .map(|statement| render(statement))
            .collect()
    })
}

/// Records the hooks fired, with their arguments.
fn watch(host: &Host<Shop>, hooks: &[&str]) -> Rc<RefCell<Vec<String>>> {
    let seen = Rc::new(RefCell::new(Vec::new()));
    for hook in hooks {
        let (seen, name) = (seen.clone(), hook.to_string());
        host.add(hook, 10, move |args| {
            seen.borrow_mut().push(format!("{name} {args:?}"));
            Value::Null
        });
    }
    seen
}

fn every_minute() -> Schedule {
    Schedule::Interval {
        date: 1000,
        first: 1000,
        recurrence: Recurrence::Int(60),
    }
}

#[test]
fn fails_an_action_and_stops_one_that_keeps_failing() {
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        action("hs", "pending", "[]", &every_minute()),
        wrote("UPDATE", 0, 0),
        wrote("UPDATE", 1, 0),
        wrote("INSERT", 1, 2),
        found(&["status"], &[&["failed"]]),
        found(&["action_id"], &[&["7"]]),
        found(&["action_id"], &[&["7"]]),
    ]);
    let (host, mut scheduler) = scripted(replies);
    let seen = watch(&host, &["action_scheduler_failed_execution"]);
    assert_eq!(scheduler.run("WP Cron"), Ok(1));
    let ran = ran(&host).join("\n");
    assert!(
        ran.contains(
            "'action failed via WP Cron: Unable to update the status of action 7 to in-progress.'"
        ),
        "{ran}"
    );
    assert!(ran.contains(
        "'This action appears to be consistently failing. A new instance will not be scheduled.'"
    ));
    assert!(
        ran.contains("AND a.hook='hs' AND a.status IN ('failed') ORDER BY"),
        "{ran}"
    );
    assert!(ran.contains("LIMIT 4, 1"));
    assert_eq!(seen.borrow().len(), 1);
}

#[test]
fn schedules_the_next_instance_of_a_failure_without_others() {
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        action("hs", "pending", "[]", &every_minute()),
        wrote("UPDATE", 1, 0),
        wrote("INSERT", 1, 2),
        wrote("UPDATE", 0, 0),
        wrote("UPDATE", 1, 0),
        wrote("INSERT", 1, 3),
        found(&["status"], &[&["failed"]]),
        found(&["action_id"], &[]),
        found(&["group_id", "slug"], &[]),
        wrote("INSERT", 1, 0),
        wrote("INSERT", 1, 8),
    ]);
    let (host, mut scheduler) = scripted(replies);
    assert_eq!(scheduler.run("WP Cron"), Ok(1));
    let ran = ran(&host).join("\n");
    let message = "Unidentified action 7: we were unable to mark this action as having completed. It may may have been deleted by another process.";
    assert!(ran.contains(message), "{ran}");
    assert!(
        ran.contains(&format!("i:{};", NOW + 60)) && ran.contains(", 0, 10, '[]' )"),
        "{ran}"
    );
}

#[test]
fn stops_on_a_failure_it_cannot_record() {
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        action("hs", "pending", "[]", &every_minute()),
        wrote("UPDATE", 0, 0),
        wrote("UPDATE", 0, 0),
    ]);
    let (_host, mut scheduler) = scripted(replies);
    let message = "Unidentified action 7: we were unable to mark this action as having failed. It may may have been deleted by another process.";
    assert_eq!(scheduler.run("WP Cron"), Err(message.into()));
}

#[test]
fn stops_on_an_error_scheduling_the_next_instance() {
    let cron = Schedule::Cron {
        date: 1000,
        first: 1000,
        cron: Cron::factory("*/x * * * *").unwrap(),
    };
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        action("hs", "pending", "[]", &cron),
        wrote("UPDATE", 1, 0),
        wrote("INSERT", 1, 2),
        wrote("UPDATE", 1, 0),
        found(&["status"], &[&["complete"]]),
    ]);
    let (_host, mut scheduler) = scripted(replies);
    assert_eq!(
        scheduler.run("WP Cron"),
        Err("Unsupported operand types: int % string".into())
    );
}

#[test]
fn ignores_an_action_no_longer_pending() {
    let (host, mut scheduler) = scripted(claimed("complete"));
    let seen = watch(
        &host,
        &[
            "action_scheduler_execution_ignored",
            "action_scheduler_failed_validation",
        ],
    );
    assert_eq!(scheduler.run(""), Ok(1));
    assert!(ran(&host).contains(&format!("INSERT INTO `wp_actionscheduler_logs` (`action_id`, `message`, `log_date_gmt`, `log_date_local`) VALUES (7, 'action ignored', '{0}', '{0}')", mysql(NOW))));
    assert_eq!(
        *seen.borrow(),
        ["action_scheduler_execution_ignored [Int(7), Text(\"\")]"]
    );
}

#[test]
fn reports_a_corrupt_action_it_could_not_cancel() {
    let mut replies = claimed("pending");
    let corrupt = found(
        &["hook", "status", "args", "schedule"],
        &[&["hs", "pending", "[]", "x"]],
    );
    replies.extend([
        wrote("INSERT", 1, 1),
        corrupt.clone(),
        wrote("INSERT", 1, 2),
        corrupt,
        wrote("INSERT", 1, 3),
        failed("UPDATE", "gone"),
    ]);
    let (host, mut scheduler) = scripted(replies);
    let seen = watch(&host, &["action_scheduler_failed_validation"]);
    assert_eq!(scheduler.run("WP Cron"), Ok(1));
    assert_eq!(
        *seen.borrow(),
        ["action_scheduler_failed_validation [Int(7), Null, Text(\"WP Cron\")]"]
    );
}

#[test]
fn fails_an_action_without_a_status() {
    let mut replies = claimed("");
    replies.truncate(4);
    replies.extend([found(&["status"], &[]), wrote("UPDATE", 1, 0)]);
    let (host, mut scheduler) = scripted(replies);
    assert_eq!(scheduler.run("WP Cron"), Ok(1));
    assert!(ran(&host).iter().any(|sql| {
        sql.contains("'action failed via WP Cron: Invalid action ID. No status found.'")
    }));
    let mut replies = claimed("");
    replies.push(wrote("UPDATE", 1, 0));
    let (host, mut scheduler) = scripted(replies);
    assert_eq!(scheduler.run(""), Ok(1));
    assert!(
        ran(&host)
            .iter()
            .any(|sql| sql.contains("'action failed: Unknown status found for action.'"))
    );
}

#[test]
fn hands_the_clear_logs_hook_other_arguments_on() {
    let mut replies = claimed("pending");
    let hook = "action_scheduler_clear_deleted_action_logs_hook";
    replies.extend([
        wrote("INSERT", 1, 1),
        action(hook, "pending", "[\"x\",2]", &Schedule::Simple(1000)),
        wrote("UPDATE", 1, 0),
        wrote("INSERT", 1, 2),
        wrote("UPDATE", 1, 0),
    ]);
    let (host, mut scheduler) = scripted(replies);
    let seen = watch(&host, &[hook]);
    assert_eq!(scheduler.run("WP Cron"), Ok(1));
    assert_eq!(*seen.borrow(), [format!("{hook} [Text(\"x\"), Int(2)]")]);
    assert!(
        !ran(&host)
            .iter()
            .any(|sql| sql.starts_with("DELETE FROM `wp_actionscheduler_logs`"))
    );
}

#[test]
fn releases_what_a_claim_holds_after_another_took_it() {
    let mut replies = claimed("pending");
    replies.truncate(3);
    replies.extend([
        found(&["claim_id"], &[&["2"]]),
        found(&["action_id"], &[&["7"]]),
        wrote("UPDATE", 1, 0),
    ]);
    let (host, mut scheduler) = scripted(replies.clone());
    assert_eq!(scheduler.run("WP Cron"), Ok(0));
    assert!(ran(&host).contains(
        &"UPDATE wp_actionscheduler_actions SET claim_id = 0 WHERE action_id IN (7)".to_string()
    ));
    let last = replies.len() - 1;
    replies[last] = wrote("UPDATE", 0, 0);
    let (_host, mut scheduler) = scripted(replies);
    assert_eq!(
        scheduler.run("WP Cron"),
        Err("Unable to release actions from claim id 1.".into())
    );
}

#[test]
fn reports_a_claim_the_database_refused() {
    let (_host, mut scheduler) = scripted(vec![wrote("INSERT", 1, 1), failed("UPDATE", "boom")]);
    assert_eq!(
        scheduler.run("WP Cron"),
        Err("Unable to claim actions. Database error: boom.".into())
    );
    let (_host, mut scheduler) = scripted(vec![wrote("INSERT", 1, 1), failed("UPDATE", "")]);
    assert_eq!(
        scheduler.run("WP Cron"),
        Err("Unable to claim actions. Database error: unknown.".into())
    );
}

#[test]
fn reads_filters_as_php_casts_them() {
    let cases = [
        (Value::Null, false),
        (Value::Bool(true), true),
        (Value::Int(0), false),
        (Value::Float(0.5), true),
        (Value::Text("0".into()), false),
        (Value::Json("[]".into()), false),
        (Value::Json("{}".into()), false),
        (Value::Json("[0]".into()), true),
    ];
    for (value, cast) in cases {
        assert_eq!(truthy(&value), cast, "{value:?}");
    }
    assert_eq!(int(Value::Text("25 actions".into())), 25);
    assert_eq!(int(Value::Bool(true)), 0);
    assert_eq!(text(Value::Int(1)), "");
    assert!(rows(Results::Numbered(Vec::new())).is_empty());
    assert_eq!(
        sprintf("%1$s and %2$s, %3$s %d%% %", &["a", "b"]),
        "a and b,  a% "
    );
}

#[test]
fn takes_a_group_already_stored_or_none_when_it_cannot_store_one() {
    let (host, mut scheduler) = scripted(vec![
        found(&["group_id", "slug"], &[&["5", "g"]]),
        wrote("INSERT", 1, 3),
    ]);
    assert_eq!(
        scheduler.as_enqueue_async_action("hs", &Json::Array(Vec::new()), "g", false, 10),
        Ok(3)
    );
    assert!(
        ran(&host)[1].ends_with(", 5, 10, '[]' )"),
        "{:?}",
        ran(&host)
    );
    let (host, mut scheduler) = scripted(vec![
        found(&["group_id", "slug"], &[]),
        wrote("INSERT", 1, 0),
        wrote("INSERT", 1, 3),
    ]);
    assert_eq!(
        scheduler.as_enqueue_async_action("hs", &Json::Array(Vec::new()), "g", false, 10),
        Ok(3)
    );
    assert!(
        ran(&host)[2].ends_with(", 0, 10, '[]' )"),
        "{:?}",
        ran(&host)
    );
}

#[test]
fn answers_0_for_an_action_it_could_not_save() {
    let long = Json::Array(vec![(Key::Int(0), Json::Str("x".repeat(8000)))]);
    let (host, mut scheduler) = scripted(Vec::new());
    assert_eq!(
        scheduler.as_schedule_single_action(1000, "hs", &long, "", false, 10),
        Ok(0)
    );
    assert!(ran(&host).is_empty());
    for error in ["boom", ""] {
        let (_host, mut scheduler) = scripted(vec![
            found(&["group_id", "slug"], &[&["1", ""]]),
            failed("INSERT", error),
        ]);
        assert_eq!(
            scheduler.as_schedule_single_action(
                1000,
                "hs",
                &Json::Array(Vec::new()),
                "",
                false,
                10
            ),
            Ok(0)
        );
    }
    let (_host, mut scheduler) = scripted(Vec::new());
    assert_eq!(
        scheduler.as_schedule_single_action(1000, "hs", &Json::Int(1), "", false, 10),
        Err(
            "ActionScheduler_Action::__construct(): Argument #2 ($args) must be of type array"
                .into()
        )
    );
}

#[test]
fn fails_where_the_clock_does() {
    let (host, mut scheduler) = scripted(vec![
        found(&["group_id", "slug"], &[&["1", ""]]),
        wrote("INSERT", 1, 3),
    ]);
    host.state(|state| state.fails.insert("clock.time"));
    let none = Json::Array(Vec::new());
    assert!(
        scheduler
            .as_schedule_single_action(1000, "hs", &none, "", false, 10)
            .unwrap_err()
            .contains("clock.time")
    );
    assert!(
        scheduler
            .as_enqueue_async_action("hs", &none, "", false, 10)
            .unwrap_err()
            .contains("clock.time")
    );
    assert!(scheduler.run("WP Cron").unwrap_err().contains("clock.time"));
    let pending = [
        found(&["action_id"], &[]),
        found(&["action_id"], &[&["7"]]),
        action("hs", "pending", "[]", &Schedule::Simple(1)),
    ];
    let (host, mut scheduler) = scripted(pending.into());
    host.state(|state| state.fails.insert("clock.time"));
    assert!(
        scheduler
            .as_next_scheduled_action("hs", &Json::Null, "")
            .unwrap_err()
            .contains("clock.time")
    );
    let (host, mut scheduler) = scripted(vec![
        found(&["action_id"], &[&["7"]]),
        wrote("UPDATE", 1, 0),
    ]);
    host.state(|state| state.fails.insert("clock.time"));
    assert!(
        scheduler
            .as_unschedule_action("hs", &Json::Null, "")
            .unwrap_err()
            .contains("clock.time")
    );
    let (host, mut scheduler) = scripted(vec![
        found(&["action_id"], &[&["7"]]),
        wrote("UPDATE", 1, 0),
    ]);
    host.state(|state| state.fails.insert("clock.time"));
    assert!(
        scheduler
            .as_unschedule_all_actions("hs", &Json::Array(Vec::new()), "")
            .unwrap_err()
            .contains("clock.time")
    );
    let (host, mut scheduler) = scripted(vec![found(
        &["hook", "status", "args"],
        &[&["hs", "pending", "5"]],
    )]);
    host.state(|state| state.fails.insert("clock.time"));
    assert!(
        scheduler
            .fetch_action(7)
            .unwrap_err()
            .contains("clock.time")
    );
    let (host, _) = scripted(Vec::new());
    host.state(|state| state.fails.insert("db.prefix"));
    assert!(Scheduler::<Shop>::new().unwrap_err().contains("db.prefix"));
}

#[test]
fn dates_in_the_site_s_time_zone() {
    let (host, mut scheduler) = scripted(vec![
        found(&["group_id", "slug"], &[&["1", ""]]),
        wrote("INSERT", 1, 3),
    ]);
    host.state(|state| {
        state
            .options
            .insert("timezone_string".into(), Value::Text("Asia/Kolkata".into()));
        for (gmt, local) in [
            ("2030-03-17 17:46:40", "2030-03-17 23:16:40"),
            (mysql(NOW).as_str(), "local now"),
        ] {
            state.dates.insert(
                format!("get_date_from_gmt({gmt:?}, \"Y-m-d H:i:s\")"),
                local.into(),
            );
        }
    });
    let none = Json::Array(Vec::new());
    assert_eq!(
        scheduler.as_schedule_single_action(1_900_000_000, "hs", &none, "", false, 10),
        Ok(3)
    );
    let ran = ran(&host);
    assert!(
        ran[1].contains("'2030-03-17 17:46:40', '2030-03-17 23:16:40'"),
        "{ran:?}"
    );
    assert!(ran[2].ends_with("'local now')"), "{ran:?}");
}

#[test]
fn reads_canceled_actions_of_any_schedule() {
    for schedule in [Schedule::Simple(1_900_000_000), every_minute()] {
        let date = schedule.date();
        let (_host, mut scheduler) = scripted(vec![action("hs", "canceled", "[]", &schedule)]);
        let read = scheduler.fetch_action(7).unwrap();
        assert_eq!(
            (read.kind, read.schedule),
            (Kind::Canceled, Schedule::Canceled(date.unwrap()))
        );
    }
}

#[test]
fn logs_a_cancellation_that_failed() {
    let (host, mut scheduler) = scripted(vec![
        found(&["action_id"], &[&["7"]]),
        failed("UPDATE", "gone"),
    ]);
    assert_eq!(
        scheduler.as_unschedule_action("hs", &Json::Int(1), ""),
        Ok(None)
    );
    let message = "Caught exception while cancelling action \"hs\": Unidentified action 7: we were unable to cancel this action. It may may have been deleted by another process.";
    assert!(
        ran(&host)[2].contains(&message.replace('"', "\\\"")),
        "{:?}",
        ran(&host)
    );
    let (host, mut scheduler) = scripted(vec![
        found(&["action_id"], &[&["7"]]),
        failed("UPDATE", "gone"),
    ]);
    assert_eq!(
        scheduler.as_unschedule_all_actions("hs", &Json::Array(Vec::new()), ""),
        Ok(())
    );
    assert_eq!(ran(&host).len(), 2);
}

#[test]
fn answers_what_the_pre_filters_answer() {
    let none = Json::Array(Vec::new());
    for (answer, id) in [(Value::Int(42), 42), (Value::Text("x".into()), 0)] {
        let (host, mut scheduler) = scripted(Vec::new());
        for hook in [
            "pre_as_enqueue_async_action",
            "pre_as_schedule_single_action",
            "pre_as_schedule_recurring_action",
            "pre_as_schedule_cron_action",
        ] {
            let answer = answer.clone();
            host.add(hook, 10, move |_| answer.clone());
        }
        assert_eq!(
            scheduler.as_enqueue_async_action("hs", &none, "", false, 10),
            Ok(id)
        );
        assert_eq!(
            scheduler.as_schedule_single_action(1, "hs", &none, "", false, 10),
            Ok(id)
        );
        assert_eq!(
            scheduler.as_schedule_recurring_action(1, 60, "hs", &none, "", false, 10),
            Ok(id)
        );
        assert_eq!(
            scheduler.as_schedule_cron_action(1, "* * * * *", "hs", &none, "", false, 10),
            Ok(id)
        );
        assert!(ran(&host).is_empty());
    }
}

#[test]
fn refuses_cron_expressions_php_throws_on() {
    let (_host, mut scheduler) = scripted(Vec::new());
    let none = Json::Array(Vec::new());
    assert_eq!(
        scheduler.as_schedule_cron_action(1, "* *", "hs", &none, "", false, 10),
        Err("* * is not a valid CRON expression".into())
    );
    assert_eq!(
        scheduler.as_schedule_cron_action(1, "0 0 30 2 *", "hs", &none, "", false, 10),
        Err("Impossible CRON expression".into())
    );
    assert_eq!(
        scheduler.as_next_scheduled_action("hs", &Json::Int(1), ""),
        Ok(Next::None)
    );
}

#[test]
fn stops_where_the_log_cannot_date() {
    let mut replies = claimed("pending");
    replies.push(wrote("UPDATE", 1, 0));
    let (host, mut scheduler) = scripted(replies);
    host.state(|state| state.fails.insert("options.get"));
    assert!(
        scheduler
            .run("WP Cron")
            .unwrap_err()
            .contains("options.get")
    );
    assert!(
        ran(&host)
            .iter()
            .any(|sql| sql
                .starts_with("UPDATE `wp_actionscheduler_actions` SET `status` = 'failed'"))
    );
}

#[test]
fn unschedules_all_of_a_hook_for_any_empty_arguments() {
    let empty = [
        Json::Null,
        Json::Bool(false),
        Json::Int(0),
        Json::Float(0.0),
        Json::Str("0".into()),
        Json::Array(Vec::new()),
    ];
    for args in empty {
        let (host, mut scheduler) = scripted(Vec::new());
        assert_eq!(scheduler.as_unschedule_all_actions("hs", &args, ""), Ok(()));
        assert!(ran(&host)[0].ends_with("LIMIT 0, 1000"), "{args:?}");
    }
    let given = [
        Json::Bool(true),
        Json::Int(1),
        Json::Float(0.5),
        Json::Str("x".into()),
    ];
    for args in given {
        let (host, mut scheduler) = scripted(Vec::new());
        assert_eq!(scheduler.as_unschedule_all_actions("hs", &args, ""), Ok(()));
        assert!(ran(&host)[0].ends_with("LIMIT 0, 1"), "{args:?}");
    }
}

/// Keeps the site for the rest of the thread, so that `hook` can make the host's `call` fail.
fn failing_after(host: Host<Shop>, hook: &str, call: &'static str) -> &'static Host<Shop> {
    let host: &'static Host<Shop> = Box::leak(Box::new(host));
    host.add(hook, 10, move |_| {
        host.state(|state| state.fails.insert(call));
        Value::Null
    });
    host
}

#[test]
fn stops_where_the_clock_fails_while_running() {
    let begun = "action_scheduler_begin_execute";
    let mut replies = claimed("pending");
    let row = action("hs", "pending", "[]", &Schedule::Simple(1000));
    replies.extend([wrote("INSERT", 1, 1), row]);
    let (host, mut scheduler) = scripted(replies);
    failing_after(host, begun, "clock.time");
    assert!(scheduler.run("WP Cron").unwrap_err().contains("clock.time"));
    let corrupt = found(
        &["hook", "status", "args", "schedule"],
        &[&["hs", "pending", "[]", "x"]],
    );
    for null in [false, true] {
        let mut replies = claimed("pending");
        replies.push(wrote("INSERT", 1, 1));
        if null {
            replies.push(found(&["hook"], &[]));
        }
        replies.extend([corrupt.clone(), wrote("UPDATE", 1, 0)]);
        let (host, mut scheduler) = scripted(replies);
        failing_after(host, begun, "options.get");
        assert!(
            scheduler
                .run("WP Cron")
                .unwrap_err()
                .contains("options.get")
        );
    }
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        action("hs", "pending", "[]", &every_minute()),
        wrote("UPDATE", 1, 0),
        wrote("INSERT", 1, 2),
        wrote("UPDATE", 0, 0),
        wrote("UPDATE", 1, 0),
        wrote("INSERT", 1, 3),
        found(&["status"], &[&["failed"]]),
        found(&["action_id"], &[]),
    ]);
    let (host, mut scheduler) = scripted(replies);
    failing_after(host, "action_scheduler_failed_execution", "clock.time");
    assert!(scheduler.run("WP Cron").unwrap_err().contains("clock.time"));
}

#[test]
fn stops_where_the_next_instance_has_no_status() {
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        action("hs", "pending", "[]", &every_minute()),
        wrote("UPDATE", 1, 0),
        wrote("INSERT", 1, 2),
        wrote("UPDATE", 1, 0),
        found(&["status"], &[]),
    ]);
    let (_host, mut scheduler) = scripted(replies);
    assert_eq!(
        scheduler.run("WP Cron"),
        Err("Invalid action ID. No status found.".into())
    );
}

#[test]
fn stops_a_log_clearing_that_could_not_queue_the_next_batch() {
    let hook = "action_scheduler_clear_deleted_action_logs_hook";
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        action(hook, "pending", "[7,5,1,2]", &Schedule::Simple(1000)),
        wrote("UPDATE", 1, 0),
        wrote("DELETE", 2, 0),
        wrote("UPDATE", 1, 0),
    ]);
    let (host, mut scheduler) = scripted(replies);
    failing_after(host, "action_scheduler_begin_execute", "options.get");
    assert!(
        scheduler
            .run("WP Cron")
            .unwrap_err()
            .contains("options.get")
    );
    let corrupt = found(
        &["hook", "status", "args", "schedule"],
        &[&["hs", "pending", "[]", "x"]],
    );
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        corrupt.clone(),
        wrote("INSERT", 1, 2),
        corrupt,
        wrote("INSERT", 1, 3),
        wrote("UPDATE", 1, 0),
        wrote("INSERT", 1, 4),
        found(&["MAX(log_id)"], &[&["9"]]),
        wrote("DELETE", 4000, 0),
    ]);
    let (host, mut scheduler) = scripted(replies);
    let hooks = [
        "action_scheduler_failed_validation",
        "action_scheduler_canceled_corrupted_action",
    ];
    let seen = watch(&host, &hooks);
    failing_after(host, "action_scheduler_canceled_action", "clock.time");
    assert_eq!(scheduler.run("WP Cron"), Ok(1));
    assert_eq!(
        *seen.borrow(),
        ["action_scheduler_failed_validation [Int(7), Null, Text(\"WP Cron\")]"]
    );
}

#[test]
fn stops_where_a_failed_cancellation_cannot_be_logged() {
    for args in [Json::Null, Json::Int(1)] {
        let (host, mut scheduler) = scripted(vec![
            found(&["action_id"], &[&["7"]]),
            failed("UPDATE", "gone"),
        ]);
        host.state(|state| state.fails.insert("clock.time"));
        let failed = match args {
            Json::Null => scheduler.as_unschedule_action("hs", &args, "").map(|_| ()),
            _ => scheduler.as_unschedule_all_actions("hs", &args, ""),
        };
        assert!(failed.unwrap_err().contains("clock.time"));
    }
}

#[test]
fn stops_where_the_site_s_time_fails() {
    let (host, mut scheduler) = scripted(vec![wrote("INSERT", 1, 1)]);
    host.state(|state| state.fails.insert("clock.current-time"));
    assert!(
        scheduler
            .run("WP Cron")
            .unwrap_err()
            .contains("clock.current-time")
    );
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        action("hs", "pending", "[]", &Schedule::Simple(1000)),
    ]);
    let (host, mut scheduler) = scripted(replies);
    failing_after(host, "action_scheduler_begin_execute", "clock.current-time");
    assert!(
        scheduler
            .run("WP Cron")
            .unwrap_err()
            .contains("clock.current-time")
    );
    let (host, mut scheduler) = scripted(Vec::new());
    host.state(|state| {
        let zone = Value::Text("Asia/Kolkata".into());
        state.options.insert("timezone_string".into(), zone);
    });
    let none = Json::Array(Vec::new());
    let saved = scheduler.as_schedule_single_action(1000, "hs", &none, "", false, 10);
    assert!(saved.unwrap_err().contains("get_date_from_gmt"));
    let (host, mut scheduler) = scripted(vec![
        found(&["action_id"], &[&["7"]]),
        wrote("UPDATE", 1, 0),
    ]);
    host.state(|state| state.fails.insert("options.get"));
    let canceled = scheduler.as_unschedule_all_actions("hs", &none, "");
    assert!(canceled.unwrap_err().contains("options.get"));
}

#[test]
fn takes_the_extended_arguments_over_the_short_ones() {
    let columns = ["hook", "status", "args", "schedule", "extended_args"];
    let schedule = Schedule::Simple(1000).serialize();
    let row: &[&str] = &["hs", "pending", "[\"short\"]", &schedule, "[\"long\"]"];
    let (_host, mut scheduler) = scripted(vec![found(&columns, &[row])]);
    let args = Json::Array(vec![(Key::Int(0), Json::Str("long".into()))]);
    assert_eq!(
        scheduler.fetch_action(7).map(|action| action.args),
        Ok(args)
    );
}

#[test]
fn filters_by_group_where_asked() {
    let none = Json::Array(Vec::new());
    let (host, mut scheduler) = scripted(Vec::new());
    assert_eq!(
        scheduler.as_unschedule_action("hs", &none, "shop"),
        Ok(None)
    );
    assert_eq!(
        scheduler.as_next_scheduled_action("hs", &none, "shop"),
        Ok(Next::None)
    );
    assert!(!scheduler.as_has_scheduled_action("hs", &none, "shop"));
    let ran = ran(&host);
    assert!(
        ran.len() > 2 && ran.iter().all(|sql| sql.contains("AND g.slug='shop'")),
        "{ran:#?}"
    );
}

#[test]
fn asks_for_groups_again_after_a_batch() {
    let none = Json::Array(Vec::new());
    let (host, mut scheduler) = scripted(vec![
        found(&["group_id", "slug"], &[&["1", "shop"]]),
        wrote("INSERT", 1, 3),
        wrote("INSERT", 1, 1),
        wrote("UPDATE", 0, 0),
        found(&["action_id", "scheduled_date_gmt"], &[]),
        found(&["action_id"], &[]),
        wrote("DELETE", 1, 0),
        found(&["group_id", "slug"], &[&["1", "shop"]]),
        wrote("INSERT", 1, 4),
    ]);
    assert_eq!(
        scheduler.as_schedule_single_action(1000, "hs", &none, "shop", false, 10),
        Ok(3)
    );
    assert_eq!(scheduler.run("WP Cron"), Ok(0));
    assert_eq!(
        scheduler.as_schedule_single_action(1000, "hs", &none, "shop", false, 10),
        Ok(4)
    );
    let asked = ran(&host)
        .iter()
        .filter(|sql| sql.starts_with("SELECT group_id"))
        .count();
    assert_eq!(asked, 2);
}

#[test]
fn saves_arguments_of_8000_characters() {
    let args = Json::Array(vec![(Key::Int(0), Json::Str("x".repeat(7996)))]);
    assert_eq!(args.encode().map(|text| text.len()), Some(8000));
    let (_host, mut scheduler) = scripted(vec![
        found(&["group_id", "slug"], &[&["1", ""]]),
        wrote("INSERT", 1, 3),
    ]);
    assert_eq!(
        scheduler.as_schedule_single_action(1000, "hs", &args, "", false, 10),
        Ok(3)
    );
}

#[test]
fn reports_only_completed_actions_as_completed() {
    let completed = "action_scheduler_completed_action";
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        action("hs", "pending", "[]", &Schedule::Simple(1000)),
        wrote("UPDATE", 1, 0),
        wrote("INSERT", 1, 2),
        wrote("UPDATE", 1, 0),
    ]);
    let (host, mut scheduler) = scripted(replies);
    let seen = watch(&host, &[completed]);
    assert_eq!(scheduler.run("WP Cron"), Ok(1));
    assert_eq!(*seen.borrow(), [format!("{completed} [Int(7)]")]);
    let mut replies = claimed("pending");
    replies.extend([
        wrote("INSERT", 1, 1),
        action("hs", "pending", "[]", &Schedule::Simple(1000)),
        wrote("UPDATE", 0, 0),
        wrote("UPDATE", 1, 0),
    ]);
    let (host, mut scheduler) = scripted(replies);
    let seen = watch(&host, &[completed]);
    assert_eq!(scheduler.run("WP Cron"), Ok(1));
    assert!(seen.borrow().is_empty());
}
