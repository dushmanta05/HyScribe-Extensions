// SPDX-License-Identifier: AGPL-3.0-or-later

use std::collections::VecDeque;

use hyscribe_sdk::test::Host;
use hyscribe_sdk::{Plugin, SdkError, Value};

mod expression;
mod host;
mod json;
mod lib;
mod php;
mod schedule;

use crate::date::{mysql, timestamp};
use crate::json::{Json, Key};
use crate::{Claimed, Cron, Kind, Next, Query, Recurrence, Schedule, Scheduler};

/// The replay's clock: PHP's `%now%` reads as this.
const NOW: i64 = 1_765_000_000;

type Answer = (
    String,
    Vec<String>,
    Vec<Vec<Option<Vec<u8>>>>,
    u64,
    u64,
    Option<String>,
);

#[derive(Debug)]
struct Shop;

impl Plugin for Shop {
    fn init() -> Result<(), String> {
        crate::init(&["other", crate::RUN_QUEUE]).map_err(|error| format!("{error:?}"))
    }

    fn activate() -> Result<(), String> {
        crate::activate::<Shop>().map_err(|error| format!("{error:?}"))
    }

    fn deactivate() -> Result<(), String> {
        Ok(())
    }

    fn invoke(_: u32, args: Vec<Value>) -> Result<Value, String> {
        crate::run_queue::<Shop>(args)
    }
}

/// A golden cell's bytes, none for `%null%`.
fn unescape(cell: &str) -> Option<Vec<u8>> {
    if cell == "%null%" {
        return None;
    }
    let bytes = cell.as_bytes();
    let mut out = Vec::new();
    let mut i = 0;
    while i < bytes.len() {
        if bytes[i] == b'\\' && bytes.get(i + 1) == Some(&b'x') {
            out.push(u8::from_str_radix(cell.get(i + 2..i + 4).unwrap(), 16).unwrap());
            i += 4;
        } else {
            out.push(bytes[i]);
            i += 1;
        }
    }
    Some(out)
}

/// `cell()` of sequences.php.
fn escape(bytes: &[u8]) -> String {
    let mut out = String::new();
    for &b in bytes {
        match b {
            0x21..=0x7e if b != b'\\' && b != b'=' => out.push(b as char),
            _ => out.push_str(&format!("\\x{b:02x}")),
        }
    }
    out
}

/// `mask()` of sequences.php: dates and Unix times within a day of now.
fn mask(text: &str) -> String {
    let near = |time: i64| (time - NOW).abs() < 86_400;
    let b = text.as_bytes();
    let digit = |i: usize| b.get(i).is_some_and(u8::is_ascii_digit);
    let shape = b"dddd-dd-dd dd:dd:dd";
    let mut out = String::new();
    let mut i = 0;
    while i < b.len() {
        let date = b.get(i..i + 19).filter(|part| {
            part.iter().zip(shape).all(|(c, s)| {
                if *s == b'd' {
                    c.is_ascii_digit()
                } else {
                    c == s
                }
            })
        });
        if date.is_some() {
            let n = |from: usize, to: usize| {
                text.get(i + from..i + to).unwrap().parse::<i64>().unwrap()
            };
            let seconds = n(11, 13) * 3600 + n(14, 16) * 60 + n(17, 19);
            let time = timestamp(n(0, 4), n(5, 7), n(8, 10)).unwrap() + seconds;
            out.push_str(if near(time) {
                "%now%"
            } else {
                text.get(i..i + 19).unwrap()
            });
            i += 19;
            continue;
        }
        if digit(i) && (i == 0 || !digit(i - 1)) {
            let mut j = i;
            while digit(j) {
                j += 1;
            }
            let run = text.get(i..j).unwrap();
            let masked = j - i == 10 && near(run.parse().unwrap());
            out.push_str(if masked { "%now%" } else { run });
            i = j;
            continue;
        }
        let c = text.get(i..).unwrap().chars().next().unwrap();
        out.push(c);
        i += c.len_utf8();
    }
    out
}

/// A masked cell PHP recorded, as the replay answers it.
fn unmask(cell: &str) -> Option<Vec<u8>> {
    let text = cell
        .replace("i:%now%;", &format!("i:{NOW};"))
        .replace("%now%", &mysql(NOW));
    unescape(&text)
}

/// A statement's text and the values `$wpdb->prepare()` fills it with, as the test host keeps them.
type Piece<K> = (String, Option<Vec<(K, i64, f64, String)>>);

/// A statement as `$wpdb->prepare()` fills it, with mysqli's escaping.
fn render(pieces: &[Piece<impl core::fmt::Debug>]) -> String {
    let mut out = String::new();
    for (text, args) in pieces {
        let Some(args) = args else {
            out.push_str(text);
            continue;
        };
        let mut args = args.iter();
        let mut chars = text.chars();
        while let Some(c) = chars.next() {
            if c != '%' {
                out.push(c);
                continue;
            }
            let kind = chars.next().unwrap();
            if kind == '%' {
                out.push('%');
                continue;
            }
            let arg = args.next().unwrap();
            match (kind, format!("{:?}", arg.0).as_str()) {
                ('d', "Int") => out.push_str(&arg.1.to_string()),
                ('s', "Text") => {
                    out.push('\'');
                    for c in arg.3.chars() {
                        match c {
                            '\0' => out.push_str("\\0"),
                            '\n' => out.push_str("\\n"),
                            '\r' => out.push_str("\\r"),
                            '\x1a' => out.push_str("\\Z"),
                            '\\' | '\'' | '"' => {
                                out.push('\\');
                                out.push(c);
                            }
                            c => out.push(c),
                        }
                    }
                    out.push('\'');
                }
                other => panic!("{other:?}"),
            }
        }
    }
    out
}

/// The site the replay runs over: the four tables and the clock.
fn site() -> Host<Shop> {
    let host = Host::<Shop>::new();
    let tables: [(&str, &[(&str, &str)]); 4] = [
        (
            "wp_actionscheduler_actions",
            &[
                ("action_id", "bigint(20) unsigned"),
                ("hook", "varchar(191)"),
                ("status", "varchar(20)"),
                ("scheduled_date_gmt", "datetime"),
                ("scheduled_date_local", "datetime"),
                ("priority", "tinyint(3) unsigned"),
                ("args", "varchar(191)"),
                ("schedule", "longtext"),
                ("group_id", "bigint(20) unsigned"),
                ("attempts", "int(11)"),
                ("last_attempt_gmt", "datetime"),
                ("last_attempt_local", "datetime"),
                ("claim_id", "bigint(20) unsigned"),
                ("extended_args", "varchar(8000)"),
            ],
        ),
        (
            "wp_actionscheduler_claims",
            &[
                ("claim_id", "bigint(20) unsigned"),
                ("date_created_gmt", "datetime"),
            ],
        ),
        (
            "wp_actionscheduler_groups",
            &[
                ("group_id", "bigint(20) unsigned"),
                ("slug", "varchar(255)"),
            ],
        ),
        (
            "wp_actionscheduler_logs",
            &[
                ("log_id", "bigint(20) unsigned"),
                ("action_id", "bigint(20) unsigned"),
                ("message", "text"),
                ("log_date_gmt", "datetime"),
                ("log_date_local", "datetime"),
            ],
        ),
    ];
    host.state(|state| {
        state.prefix = "wp_".into();
        state.now = NOW;
        state.times.insert(("mysql".into(), false), mysql(NOW));
        for (table, list) in tables {
            let list = list.iter().map(|(name, kind)| {
                let text = kind.starts_with("varchar") || kind.ends_with("text");
                let collation = text.then(|| "utf8mb4_unicode_520_ci".to_string());
                (name.to_string(), kind.to_string(), collation)
            });
            state.columns.insert(table.into(), list.collect());
        }
    });
    host
}

/// The answers PHP's statements gave, in order.
fn answers(lines: &[&str]) -> VecDeque<Result<Answer, SdkError>> {
    let mut answers = VecDeque::new();
    let mut current: Option<Answer> = None;
    for line in lines {
        let cells: Vec<&str> = line.split('\t').collect();
        match cells[0] {
            "sql" => {
                answers.extend(current.take().map(Ok));
                // The host answers its own print of the statement, which starts with the verb.
                let sql = String::from_utf8(unescape(cells[1]).unwrap()).unwrap();
                current = Some((sql.trim_start().into(), Vec::new(), Vec::new(), 0, 0, None));
            }
            "columns" => {
                current.as_mut().unwrap().1 = cells[1..].iter().map(|c| c.to_string()).collect();
            }
            "row" => current
                .as_mut()
                .unwrap()
                .2
                .push(cells[1..].iter().map(|c| unmask(c)).collect()),
            "error" => {
                current.as_mut().unwrap().5 =
                    Some(String::from_utf8(unescape(cells[1]).unwrap()).unwrap())
            }
            "answer" => {
                let answer = current.as_mut().unwrap();
                answer.3 = cells[1].parse().unwrap();
                answer.4 = cells[2].parse().unwrap();
            }
            _ => {}
        }
    }
    answers.extend(current.map(Ok));
    answers
}

fn text(json: Option<&Json>) -> String {
    match json {
        Some(Json::Str(text)) => text.clone(),
        None => String::new(),
        other => panic!("{other:?}"),
    }
}

fn number(json: Option<&Json>, default: i64) -> i64 {
    match json {
        Some(Json::Int(n)) => *n,
        None => default,
        other => panic!("{other:?}"),
    }
}

fn list(json: Option<&Json>) -> Json {
    json.cloned().unwrap_or(Json::Array(Vec::new()))
}

fn listed(items: Vec<Json>) -> Json {
    let items = items.into_iter().enumerate();
    Json::Array(items.map(|(i, item)| (Key::Int(i as i64), item)).collect())
}

/// `as_get_scheduled_actions()`'s arguments from their JSON.
fn query(json: &Json) -> Query {
    let Json::Array(items) = json else {
        panic!("{json:?}")
    };
    let mut query = Query::default();
    for (key, value) in items {
        let Key::Str(key) = key else {
            panic!("{key:?}")
        };
        let value = Some(value);
        match key.as_str() {
            "hook" => query.hook = text(value),
            "group" => query.group = text(value),
            "search" => query.search = text(value),
            "orderby" => query.orderby = text(value),
            "order" => query.order = text(value),
            "date_compare" => query.date_compare = text(value),
            "modified_compare" => query.modified_compare = text(value),
            "date" => query.date = Some(number(value, 0)),
            "modified" => query.modified = Some(number(value, 0)),
            "per_page" => query.per_page = number(value, 0),
            "offset" => query.offset = number(value, 0),
            "args" => query.args = list(value),
            "claimed" => {
                query.claimed = match value {
                    Some(Json::Bool(true)) => Claimed::Yes,
                    Some(Json::Bool(false)) => Claimed::No,
                    other => Claimed::Id(number(other, 0)),
                }
            }
            "status" => {
                query.status = match value {
                    Some(Json::Array(items)) => items.iter().map(|(_, s)| text(Some(s))).collect(),
                    other => vec![text(other)],
                }
            }
            other => panic!("{other}"),
        }
    }
    query
}

/// What sequences.php's `summary()` reads of an action.
fn summary(scheduler: &mut Scheduler<Shop>, id: i64) -> Json {
    let action = scheduler.fetch_action(id).unwrap();
    let class = match action.kind {
        Kind::Pending => "ActionScheduler_Action",
        Kind::Canceled => "ActionScheduler_CanceledAction",
        Kind::Finished => "ActionScheduler_FinishedAction",
        Kind::Null => "ActionScheduler_NullAction",
    };
    let (raw, first) = match &action.schedule {
        Schedule::Interval {
            first, recurrence, ..
        } => {
            let raw = match recurrence {
                Recurrence::Null => Json::Null,
                Recurrence::Bool(flag) => Json::Bool(*flag),
                Recurrence::Int(n) => Json::Int(*n),
                Recurrence::Float(f) => Json::Float(*f),
                Recurrence::Str(text) => Json::Str(text.clone()),
            };
            (raw, Json::Int(*first))
        }
        Schedule::Cron { first, cron, .. } => (Json::Str(cron.expression()), Json::Int(*first)),
        _ => (Json::Null, Json::Null),
    };
    listed(vec![
        Json::Str(class.into()),
        Json::Str(action.hook),
        action.args,
        Json::Str(action.group),
        Json::Int(action.priority),
        Json::Str(action.schedule.class().into()),
        action.schedule.date().map_or(Json::Null, Json::Int),
        raw,
        first,
    ])
}

/// One call of sequences.list, its answer as `wp_json_encode()` prints it.
fn call(
    scheduler: &mut Scheduler<Shop>,
    host: &Host<Shop>,
    name: &str,
    json: &Json,
) -> Option<String> {
    let args = json.values();
    let a = |at: usize| args.get(at).copied();
    let flag = |at: usize| matches!(a(at), Some(Json::Bool(true)));
    let any = |at: usize| a(at).cloned().unwrap_or(Json::Null);
    let answer = match name {
        "callback" => {
            host.add(&text(a(0)), 10, |_| Value::Null);
            return None;
        }
        "row" => return None,
        "as_schedule_single_action" => Json::Int(
            scheduler
                .as_schedule_single_action(
                    number(a(0), 0),
                    &text(a(1)),
                    &list(a(2)),
                    &text(a(3)),
                    flag(4),
                    number(a(5), 10),
                )
                .unwrap(),
        ),
        "as_enqueue_async_action" => Json::Int(
            scheduler
                .as_enqueue_async_action(
                    &text(a(0)),
                    &list(a(1)),
                    &text(a(2)),
                    flag(3),
                    number(a(4), 10),
                )
                .unwrap(),
        ),
        "as_schedule_recurring_action" => Json::Int(
            scheduler
                .as_schedule_recurring_action(
                    number(a(0), 0),
                    number(a(1), 0),
                    &text(a(2)),
                    &list(a(3)),
                    &text(a(4)),
                    flag(5),
                    number(a(6), 10),
                )
                .unwrap(),
        ),
        "as_schedule_cron_action" => Json::Int(
            scheduler
                .as_schedule_cron_action(
                    number(a(0), 0),
                    &text(a(1)),
                    &text(a(2)),
                    &list(a(3)),
                    &text(a(4)),
                    flag(5),
                    number(a(6), 10),
                )
                .unwrap(),
        ),
        "as_next_scheduled_action" => match scheduler
            .as_next_scheduled_action(&text(a(0)), &any(1), &text(a(2)))
            .unwrap()
        {
            Next::None => Json::Bool(false),
            Next::Undated => Json::Bool(true),
            Next::At(time) => Json::Int(time),
        },
        "as_has_scheduled_action" => {
            Json::Bool(scheduler.as_has_scheduled_action(&text(a(0)), &any(1), &text(a(2))))
        }
        "as_unschedule_action" => {
            let id = scheduler
                .as_unschedule_action(&text(a(0)), &list(a(1)), &text(a(2)))
                .unwrap();
            id.map_or(Json::Null, Json::Int)
        }
        "as_unschedule_all_actions" => {
            scheduler
                .as_unschedule_all_actions(&text(a(0)), &list(a(1)), &text(a(2)))
                .unwrap();
            Json::Null
        }
        "as_get_scheduled_actions" => {
            let ids = scheduler.as_get_scheduled_actions(&query(a(0).unwrap()));
            listed(
                ids.into_iter()
                    .map(|id| Json::Str(id.to_string()))
                    .collect(),
            )
        }
        "run" => {
            let context = a(0).map_or("WP Cron".into(), |context| text(Some(context)));
            Json::Int(scheduler.run(&context).unwrap())
        }
        "fetch" => summary(scheduler, number(a(0), 0)),
        other => panic!("{other}"),
    };
    Some(escape(mask(&answer.encode().unwrap()).as_bytes()))
}

/// Replays each sequence of sequences.list over PHP's answers and compares
/// the statements and the calls' answers with PHP's.
fn replay(golden: &str) {
    let list = include_str!("../../../reference/scheduler/sequences.list");
    let mut sequences: Vec<(&str, Vec<&str>)> = Vec::new();
    for line in golden.lines() {
        match line.strip_prefix("sequence\t") {
            Some(name) => sequences.push((name, Vec::new())),
            None => sequences.last_mut().unwrap().1.push(line),
        }
    }
    assert_eq!(sequences.len(), 11);
    for (name, lines) in sequences {
        let host = site();
        host.state(|state| state.answers = answers(&lines));
        let mut scheduler = Scheduler::<Shop>::new().unwrap();
        let mut made = Vec::new();
        let mut seen = 0;
        for line in list.lines().filter(|line| !line.starts_with('#')) {
            let cells: Vec<&str> = line.split('\t').collect();
            if cells[0] != name {
                continue;
            }
            let json = Json::decode(cells[2].as_bytes()).unwrap();
            let answer = call(&mut scheduler, &host, cells[1], &json);
            let statements = host.state(|state| state.statements.clone());
            for statement in &statements[seen..] {
                made.push(format!(
                    "sql\t{}",
                    escape(mask(&render(statement)).as_bytes())
                ));
            }
            seen = statements.len();
            if let Some(answer) = answer {
                made.push(format!("call\t{}\t{answer}", cells[1]));
            }
        }
        let kept: Vec<&str> = lines
            .iter()
            .copied()
            .filter(|line| line.starts_with("sql\t") || line.starts_with("call\t"))
            .collect();
        for (i, (made, kept)) in made.iter().zip(&kept).enumerate() {
            assert_eq!(made, kept, "{name}: line {i}");
        }
        assert_eq!(made.len(), kept.len(), "{name}");
    }
}

#[test]
fn replays_php_over_mariadb() {
    replay(include_str!("../tests/golden/sequences.tsv"));
}

#[test]
fn replays_php_over_mysql() {
    replay(include_str!("../tests/golden/sequences-mysql.tsv"));
}

#[test]
fn cron_expressions_run_as_in_php() {
    let golden = include_str!("../tests/golden/cron.tsv");
    let mut checked = 0;
    for line in golden.lines() {
        let cells: Vec<&str> = line.split('\t').collect();
        let expression = String::from_utf8(unescape(cells[0]).unwrap()).unwrap();
        let cron = Cron::factory(&expression);
        let made = match cells[1] {
            "string" => cron.map(|cron| escape(cron.expression().as_bytes())),
            start => cron
                .and_then(|cron| cron.next_run(start.parse().unwrap(), cells[2] == "1"))
                .map(|time| time.to_string()),
        };
        assert_eq!(
            &made.unwrap_or_else(|_| "error".into()),
            cells.last().unwrap(),
            "{line}"
        );
        checked += 1;
    }
    assert_eq!(checked, 3979);
}
