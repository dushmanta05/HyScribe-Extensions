// SPDX-License-Identifier: AGPL-3.0-or-later

//! Action Scheduler's schedules, serialized byte for byte as PHP 8.4 writes them, and read as
//! `ActionScheduler_ScheduleDeserializer` and `__wakeup()` read them, earlier forms too.

use alloc::format;
use alloc::string::String;
use alloc::vec::Vec;

use crate::expression::{Cron, CronError};
use crate::php::{float_int, gcvt, intval};
use crate::serial::{Key, Node, parse};

/// An interval schedule's `recurrence`, as PHP kept it.
#[derive(Clone, Debug, PartialEq)]
pub enum Recurrence {
    /// `null`.
    Null,
    /// A boolean.
    Bool(bool),
    /// An integer, as Action Scheduler writes it.
    Int(i64),
    /// A float.
    Float(f64),
    /// A string.
    Str(String),
}

impl Recurrence {
    /// `(int) $recurrence`: the seconds between runs.
    pub fn seconds(&self) -> i64 {
        match self {
            Recurrence::Null | Recurrence::Bool(false) => 0,
            Recurrence::Bool(true) => 1,
            Recurrence::Int(n) => *n,
            Recurrence::Float(f) => float_int(*f),
            Recurrence::Str(text) => intval(text),
        }
    }

    fn serialize(&self, out: &mut String) {
        match self {
            Recurrence::Null => out.push_str("N;"),
            Recurrence::Bool(b) => out.push_str(if *b { "b:1;" } else { "b:0;" }),
            Recurrence::Int(n) => out.push_str(&format!("i:{n};")),
            Recurrence::Float(f) => out.push_str(&format!("d:{};", gcvt(*f, None, 'E'))),
            Recurrence::Str(text) => string(out, text),
        }
    }
}

/// A schedule: when an action runs and, for a recurring one, how it
/// repeats. Dates are Unix times.
#[derive(Clone, Debug, PartialEq)]
pub enum Schedule {
    /// `ActionScheduler_NullSchedule`: an async action's, with no date.
    Null,
    /// `ActionScheduler_SimpleSchedule`.
    Simple(i64),
    /// `ActionScheduler_CanceledSchedule`.
    Canceled(i64),
    /// `ActionScheduler_IntervalSchedule`.
    Interval {
        /// The next run.
        date: i64,
        /// The first run.
        first: i64,
        /// The interval.
        recurrence: Recurrence,
    },
    /// `ActionScheduler_CronSchedule`.
    Cron {
        /// The next run.
        date: i64,
        /// The first run.
        first: i64,
        /// The expression.
        cron: Cron,
    },
}

const NULL: &str = "ActionScheduler_NullSchedule";
const SIMPLE: &str = "ActionScheduler_SimpleSchedule";
const CANCELED: &str = "ActionScheduler_CanceledSchedule";
const INTERVAL: &str = "ActionScheduler_IntervalSchedule";
const CRON: &str = "ActionScheduler_CronSchedule";
const EXPRESSION: &str = "CronExpression";
const FACTORY: &str = "CronExpression_FieldFactory";
const FIELDS: [&str; 6] = [
    "CronExpression_MinutesField",
    "CronExpression_HoursField",
    "CronExpression_DayOfMonthField",
    "CronExpression_MonthField",
    "CronExpression_DayOfWeekField",
    "CronExpression_YearField",
];

/// The classes a schedule may hold: the schedules and the cron library's,
/// not PHP's date objects, which only Action Scheduler 1 stored.
fn allowed(class: &[u8]) -> bool {
    let known = [NULL, SIMPLE, CANCELED, INTERVAL, CRON, EXPRESSION, FACTORY];
    known
        .iter()
        .chain(FIELDS.iter())
        .any(|name| name.as_bytes().eq_ignore_ascii_case(class))
}

fn string(out: &mut String, text: &str) {
    out.push_str(&format!("s:{}:\"{text}\";", text.len()));
}

fn property(out: &mut String, name: &str) {
    string(out, name);
}

fn int(out: &mut String, name: &str, n: i64) {
    property(out, name);
    out.push_str(&format!("i:{n};"));
}

impl Schedule {
    /// The schedule's class.
    pub fn class(&self) -> &'static str {
        match self {
            Schedule::Null => NULL,
            Schedule::Simple(_) => SIMPLE,
            Schedule::Canceled(_) => CANCELED,
            Schedule::Interval { .. } => INTERVAL,
            Schedule::Cron { .. } => CRON,
        }
    }

    /// `get_date()`, none for an async action.
    pub fn date(&self) -> Option<i64> {
        match self {
            Schedule::Null => None,
            Schedule::Simple(date) | Schedule::Canceled(date) => Some(*date),
            Schedule::Interval { date, .. } | Schedule::Cron { date, .. } => Some(*date),
        }
    }

    /// `is_recurring()`.
    pub fn is_recurring(&self) -> bool {
        matches!(self, Schedule::Interval { .. } | Schedule::Cron { .. })
    }

    /// The schedule a recurring action's next instance gets at `now`, as
    /// `ActionScheduler_ActionFactory::repeat()` makes it.
    pub(crate) fn repeated(&self, now: i64) -> Result<Schedule, CronError> {
        let out_of_range = || CronError {
            message: "the date is out of range".into(),
            error: false,
        };
        match self {
            Schedule::Interval {
                date,
                first,
                recurrence,
            } => {
                let next = match now > *date {
                    true => now
                        .checked_add(recurrence.seconds())
                        .ok_or_else(out_of_range)?,
                    false => *date,
                };
                Ok(Schedule::Interval {
                    date: next,
                    first: *first,
                    recurrence: recurrence.clone(),
                })
            }
            Schedule::Cron { date, first, cron } => {
                let next = match now > *date {
                    true => cron.next_run(now, false)?,
                    false => *date,
                };
                let cron = Cron::factory(&cron.expression())?;
                let date = cron.next_run(next, true)?;
                Ok(Schedule::Cron {
                    date,
                    first: *first,
                    cron,
                })
            }
            _ => Err(CronError {
                message: "Invalid action - must be a recurring action.".into(),
                error: false,
            }),
        }
    }

    /// `serialize( $schedule )`.
    pub fn serialize(&self) -> String {
        let mut out = format!("O:{}:\"{}\":", self.class().len(), self.class());
        match self {
            Schedule::Null => out.push_str("0:{}"),
            Schedule::Simple(date) | Schedule::Canceled(date) => {
                out.push_str("2:{");
                int(&mut out, "\0*\0scheduled_timestamp", *date);
                int(&mut out, &format!("\0{SIMPLE}\0timestamp"), *date);
                out.push('}');
            }
            Schedule::Interval {
                date,
                first,
                recurrence,
            } => {
                out.push_str("5:{");
                int(&mut out, "\0*\0scheduled_timestamp", *date);
                int(&mut out, "\0*\0first_timestamp", *first);
                property(&mut out, "\0*\0recurrence");
                recurrence.serialize(&mut out);
                int(&mut out, &format!("\0{INTERVAL}\0start_timestamp"), *date);
                property(&mut out, &format!("\0{INTERVAL}\0interval_in_seconds"));
                recurrence.serialize(&mut out);
                out.push('}');
            }
            Schedule::Cron { date, first, cron } => {
                out.push_str("5:{");
                int(&mut out, "\0*\0scheduled_timestamp", *date);
                int(&mut out, "\0*\0first_timestamp", *first);
                property(&mut out, "\0*\0recurrence");
                let parts = cron.parts();
                out.push_str(&format!("O:{}:\"{EXPRESSION}\":2:{{", EXPRESSION.len()));
                property(&mut out, &format!("\0{EXPRESSION}\0cronParts"));
                out.push_str(&format!("a:{}:{{", parts.len()));
                for (i, (_, part)) in parts.iter().enumerate() {
                    out.push_str(&format!("i:{i};"));
                    string(&mut out, part);
                }
                out.push('}');
                property(&mut out, &format!("\0{EXPRESSION}\0fieldFactory"));
                out.push_str(&format!("O:{}:\"{FACTORY}\":1:{{", FACTORY.len()));
                property(&mut out, &format!("\0{FACTORY}\0fields"));
                out.push_str(&format!("a:{}:{{", parts.len()));
                for (i, field) in FIELDS.iter().take(parts.len()).enumerate() {
                    out.push_str(&format!("i:{i};O:{}:\"{field}\":0:{{}}", field.len()));
                }
                out.push_str("}}}");
                int(&mut out, &format!("\0{CRON}\0start_timestamp"), *date);
                property(&mut out, &format!("\0{CRON}\0cron"));
                out.push_str("r:4;}");
            }
        }
        out
    }

    /// `ActionScheduler_ScheduleDeserializer::unserialize()` and `__wakeup()`, an undated one at `now`;
    /// none where PHP fails, or for a time not whole seconds or a type PHP's schedules never write.
    pub fn unserialize(text: &[u8], now: i64) -> Option<Schedule> {
        let nodes = parse(text)?;
        let classes = nodes.iter().filter_map(|node| match node {
            Node::Object(class, _) => Some(class),
            _ => None,
        });
        if !classes.clone().all(|class| allowed(class)) {
            return None;
        }
        let Some(Node::Object(class, members)) = nodes.first() else {
            return None;
        };
        let graph = Graph { nodes: &nodes };
        let get = |name: &str| graph.member(members, name);
        let class = String::from_utf8_lossy(class);
        let is = |name: &str| class.eq_ignore_ascii_case(name);
        let scheduled = |own: &str| match stamp(get("\0*\0scheduled_timestamp"))? {
            None => stamp(get(own)),
            found => Some(found),
        };
        if is(NULL) {
            return Some(Schedule::Null);
        }
        if is(SIMPLE) || is(CANCELED) {
            let date = match is(CANCELED) {
                true => match stamp(get(&format!("\0{CANCELED}\0timestamp")))? {
                    None => scheduled(&format!("\0{SIMPLE}\0timestamp"))?,
                    found => found,
                },
                false => scheduled(&format!("\0{SIMPLE}\0timestamp"))?,
            };
            let date = date.unwrap_or(now);
            return Some(if is(CANCELED) {
                Schedule::Canceled(date)
            } else {
                Schedule::Simple(date)
            });
        }
        let own = if is(INTERVAL) { INTERVAL } else { CRON };
        let date = scheduled(&format!("\0{own}\0start_timestamp"))?.unwrap_or(now);
        let first = match get("\0*\0first_timestamp") {
            None | Some(Node::Null) => date,
            found => stamp(found)?.filter(|&first| first > 0).unwrap_or(date),
        };
        let recurrence = match get("\0*\0recurrence") {
            None | Some(Node::Null) if is(INTERVAL) => {
                get(&format!("\0{INTERVAL}\0interval_in_seconds"))
            }
            None | Some(Node::Null) => get(&format!("\0{CRON}\0cron")),
            found => found,
        };
        if is(INTERVAL) {
            let recurrence = match recurrence {
                None | Some(Node::Null) => Recurrence::Null,
                Some(Node::Bool(b)) => Recurrence::Bool(*b),
                Some(Node::Int(n)) => Recurrence::Int(*n),
                Some(Node::Float(f)) => Recurrence::Float(*f),
                Some(Node::Str(text)) => Recurrence::Str(String::from_utf8(text.clone()).ok()?),
                Some(_) => return None,
            };
            return Some(Schedule::Interval {
                date,
                first,
                recurrence,
            });
        }
        let Some(Node::Object(class, members)) = recurrence else {
            return None;
        };
        if !class.eq_ignore_ascii_case(EXPRESSION.as_bytes()) {
            return None;
        }
        let Some(Node::Array(items)) = graph.member(members, &format!("\0{EXPRESSION}\0cronParts"))
        else {
            return None;
        };
        let mut parts = Vec::with_capacity(items.len());
        for (key, item) in items {
            let Some(Node::Str(part)) = graph.at(*item) else {
                return None;
            };
            let key = match key {
                Key::Int(n) => Some(*n),
                Key::Str(_) => None,
            };
            parts.push((key, String::from_utf8(part.clone()).ok()?));
        }
        Some(Schedule::Cron {
            date,
            first,
            cron: Cron::stored(parts),
        })
    }
}

struct Graph<'a> {
    nodes: &'a [Node],
}

impl<'a> Graph<'a> {
    /// The value at `index`, or the object an `r:` there refers to.
    fn at(&self, index: usize) -> Option<&'a Node> {
        match self.nodes.get(index) {
            Some(Node::Ref(target)) => self.nodes.get(*target),
            node => node,
        }
    }

    /// The member named `name`.
    fn member(&self, members: &[(Key, usize)], name: &str) -> Option<&'a Node> {
        let key = Key::Str(name.as_bytes().into());
        let found = members.iter().find(|(held, _)| *held == key)?;
        self.at(found.1)
    }
}

/// A timestamp as `as_get_datetime_object()` reads it: `None` for `null`,
/// a whole number of seconds, else not read.
fn stamp(node: Option<&Node>) -> Option<Option<i64>> {
    match node {
        None | Some(Node::Null) => Some(None),
        Some(Node::Int(n)) => Some(Some(*n)),
        Some(Node::Str(text)) => core::str::from_utf8(text).ok()?.parse().ok().map(Some),
        Some(_) => None,
    }
}
