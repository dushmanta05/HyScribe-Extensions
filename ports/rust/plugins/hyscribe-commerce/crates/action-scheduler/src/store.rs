// SPDX-License-Identifier: AGPL-3.0-or-later

//! `ActionScheduler_DBStore` and `ActionScheduler_DBLogger`: actions,
//! groups, claims and logs in Action Scheduler's four tables.

use alloc::format;
use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;
use core::marker::PhantomData;

use hyscribe_sdk::db::{self, Db, Output, Prepared, Results, Row};
use hyscribe_sdk::{Plugin, SdkError, Value, clock, dates, hooks, i18n, options};

use crate::date::mysql;
use crate::json::{Json, Key};
use crate::md5::md5;
use crate::php::{Php, intval, le};
use crate::schedule::Schedule;

pub(crate) const PENDING: &str = "pending";
pub(crate) const RUNNING: &str = "in-progress";
pub(crate) const COMPLETE: &str = "complete";
pub(crate) const CANCELED: &str = "canceled";
pub(crate) const FAILED: &str = "failed";

/// `ActionScheduler_DBLogger`'s hook for a later batch of a deleted
/// action's logs.
pub(crate) const CLEAR_LOGS: &str = "action_scheduler_clear_deleted_action_logs_hook";

/// What PHP throws: an `Exception`, which Action Scheduler catches, or an `Error` (and a host
/// failure), which only a `Throwable` catch takes.
#[derive(Clone, Debug, PartialEq, Eq)]
pub(crate) enum Thrown {
    Exception(String),
    Error(String),
}

impl Thrown {
    pub(crate) fn message(self) -> String {
        match self {
            Thrown::Exception(message) | Thrown::Error(message) => message,
        }
    }
}

impl From<SdkError> for Thrown {
    fn from(error: SdkError) -> Thrown {
        Thrown::Error(format!("{error:?}"))
    }
}

/// PHP's `sprintf()` of a translated message: `%s` and `%d` take the
/// arguments in turn, `%1$s` by number, `%%` is a percent sign.
pub(crate) fn sprintf(format: &str, args: &[&str]) -> String {
    let mut out = String::new();
    let mut next = args.iter();
    let mut chars = format.chars().peekable();
    while let Some(c) = chars.next() {
        if c != '%' {
            out.push(c);
            continue;
        }
        let mut number = String::new();
        while let Some(digit) = chars.next_if(char::is_ascii_digit) {
            number.push(digit);
        }
        let numbered = !number.is_empty() && chars.next_if_eq(&'$').is_some();
        match chars.next() {
            Some('%') => out.push('%'),
            Some(_) if numbered => {
                let at = number.parse::<usize>().unwrap_or_default();
                out.push_str(at.checked_sub(1).and_then(|at| args.get(at)).unwrap_or(&""));
            }
            Some(_) => out.push_str(next.next().unwrap_or(&"")),
            None => {}
        }
    }
    out
}

/// `__( $text, 'woocommerce' )` with its arguments.
pub(crate) fn translated(text: &str, args: &[&str]) -> String {
    sprintf(&i18n::translate(text), args)
}

/// PHP's `empty()` of a string.
pub(crate) fn empty(text: &str) -> bool {
    text.is_empty() || text == "0"
}

/// A value the host answers as text, empty for another kind.
pub(crate) fn text(value: Value) -> String {
    match value {
        Value::Text(text) => text,
        _ => String::new(),
    }
}

/// `(int)` of what a filter answers.
pub(crate) fn int(value: Value) -> i64 {
    match value {
        Value::Int(n) => n,
        Value::Text(text) => intval(&text),
        _ => 0,
    }
}

/// The rows `get_results()` answers as objects.
pub(crate) fn rows(results: Results) -> Vec<Row> {
    match results {
        Results::Rows(rows) => rows,
        _ => Vec::new(),
    }
}

fn field(row: &Row, column: &str) -> Vec<u8> {
    row.get(column).cloned().flatten().unwrap_or_default()
}

fn lossy(bytes: &[u8]) -> String {
    String::from_utf8_lossy(bytes).into_owned()
}

/// `as_get_datetime_object()`: now.
pub(crate) fn now() -> Result<i64, Thrown> {
    Ok(clock::time()?)
}

/// `current_time( 'mysql' )`: now in the site's time.
pub(crate) fn local_now() -> Result<String, Thrown> {
    Ok(text(clock::current_time("mysql", false)?))
}

/// A UTC date in the site's time zone, as `ActionScheduler_TimezoneHelper`
/// formats it: a site set by its UTC offset keeps the UTC date.
pub(crate) fn local(gmt: &str) -> Result<String, Thrown> {
    let zone = options::get("timezone_string")?
        .map(text)
        .unwrap_or_default();
    if empty(&zone) {
        return Ok(gmt.into());
    }
    Ok(dates::get_date_from_gmt(gmt, "Y-m-d H:i:s")?)
}

/// An action as Action Scheduler holds it.
#[derive(Clone, Debug, PartialEq)]
pub struct Action {
    /// Its class.
    pub kind: Kind,
    /// The hook it runs.
    pub hook: String,
    /// The arguments it passes, an array.
    pub args: Json,
    /// When it runs.
    pub schedule: Schedule,
    /// Its group, empty for none.
    pub group: String,
    /// Its priority, 0 to 255, lower first.
    pub priority: i64,
}

/// An action's class, from its status.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Kind {
    /// `ActionScheduler_Action`: pending.
    Pending,
    /// `ActionScheduler_CanceledAction`.
    Canceled,
    /// `ActionScheduler_FinishedAction`: any other status.
    Finished,
    /// `ActionScheduler_NullAction`: none, or one that could not be read.
    Null,
}

impl Action {
    pub(crate) fn null() -> Action {
        Action {
            kind: Kind::Null,
            hook: String::new(),
            args: Json::Array(Vec::new()),
            schedule: Schedule::Null,
            group: String::new(),
            priority: 10,
        }
    }
}

/// `set_priority()`.
pub(crate) fn clamp(priority: i64) -> i64 {
    priority.clamp(0, 255)
}

/// What `claimed` selects.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Claimed {
    /// `null`: claimed or not.
    Any,
    /// `true`.
    Yes,
    /// `false`.
    No,
    /// A claim's id.
    Id(i64),
}

/// `query_actions()`'s arguments, PHP's defaults by `Default`; dates are
/// Unix times.
#[derive(Clone, Debug, PartialEq)]
pub struct Query {
    /// `hook`.
    pub hook: String,
    /// `args`, `Json::Null` for any.
    pub args: Json,
    /// `date`.
    pub date: Option<i64>,
    /// `date_compare`.
    pub date_compare: String,
    /// `modified`.
    pub modified: Option<i64>,
    /// `modified_compare`.
    pub modified_compare: String,
    /// `group`.
    pub group: String,
    /// `status`, empty for any.
    pub status: Vec<String>,
    /// `claimed`.
    pub claimed: Claimed,
    /// `per_page`, none when not above 0.
    pub per_page: i64,
    /// `offset`.
    pub offset: i64,
    /// `orderby`: `hook`, `group`, `modified`, `action_id`, `none` or the
    /// date.
    pub orderby: String,
    /// `order`.
    pub order: String,
    /// `search`.
    pub search: String,
}

impl Default for Query {
    fn default() -> Query {
        Query {
            hook: String::new(),
            args: Json::Null,
            date: None,
            date_compare: "<=".into(),
            modified: None,
            modified_compare: "<=".into(),
            group: String::new(),
            status: Vec::new(),
            claimed: Claimed::Any,
            per_page: 5,
            offset: 0,
            orderby: "date".into(),
            order: "ASC".into(),
            search: String::new(),
        }
    }
}

/// `validate_sql_comparator()`.
fn comparator(given: &str) -> &str {
    match given {
        "!=" | ">" | ">=" | "<" | "<=" | "=" => given,
        _ => "=",
    }
}

/// The `args` column of arguments encoded as JSON: their MD5 when too long
/// for its index.
fn args_column(encoded: &str) -> String {
    match encoded.len() <= 191 {
        true => encoded.into(),
        false => md5(encoded.as_bytes()),
    }
}

/// `ActionScheduler_DBStore` with its logger: one per request, as PHP keeps
/// the groups it has looked up for the request.
#[derive(Debug)]
pub struct Scheduler<P> {
    pub(crate) db: Db,
    pub(crate) actions: String,
    claims: String,
    groups: String,
    logs: String,
    cache: Vec<(String, i64)>,
    plugin: PhantomData<P>,
}

impl<P: Plugin> Scheduler<P> {
    /// The store over the site's tables.
    pub fn new() -> Result<Scheduler<P>, String> {
        let prefix = db::prefix().map_err(|error| format!("{error:?}"))?;
        Ok(Scheduler {
            db: Db::default(),
            actions: format!("{prefix}actionscheduler_actions"),
            claims: format!("{prefix}actionscheduler_claims"),
            groups: format!("{prefix}actionscheduler_groups"),
            logs: format!("{prefix}actionscheduler_logs"),
            cache: Vec::new(),
            plugin: PhantomData,
        })
    }

    pub(crate) fn fire(&self, hook: &str, args: &[Value]) {
        hooks::fire::<P>(hook, args);
    }

    /// `ActionScheduler_DBLogger::log()`.
    pub(crate) fn log(&mut self, id: i64, message: &str) -> Result<(), Thrown> {
        let gmt = mysql(now()?);
        let local = local(&gmt)?;
        let row = [
            ("action_id", Value::Int(id)),
            ("message", Value::Text(message.into())),
            ("log_date_gmt", Value::Text(gmt)),
            ("log_date_local", Value::Text(local)),
        ];
        self.db.insert(&self.logs, &row, &["%d", "%s", "%s", "%s"]);
        Ok(())
    }

    /// Logs `message` and fires `hook` with the action's id and `more`, as
    /// the logger's callback runs first.
    pub(crate) fn logged(
        &mut self,
        id: i64,
        message: &str,
        hook: &str,
        more: &[Value],
    ) -> Result<(), Thrown> {
        self.log(id, message)?;
        let mut args = vec![Value::Int(id)];
        args.extend_from_slice(more);
        self.fire(hook, &args);
        Ok(())
    }

    fn cached(&self, slug: &str) -> Option<i64> {
        let found = self.cache.iter().find(|(held, _)| held == slug);
        found.map(|(_, id)| *id)
    }

    fn cache(&mut self, slug: String, id: i64) {
        self.cache.retain(|(held, _)| *held != slug);
        self.cache.push((slug, id));
    }

    pub(crate) fn forget_groups(&mut self) {
        self.cache.clear();
    }

    /// `current( get_group_ids( $slug ) )`: the group, made when missing; 0
    /// when it could not be.
    fn group_id(&mut self, slug: &str) -> i64 {
        if let Some(id) = self.cached(slug) {
            return id;
        }
        let sql = format!(
            "SELECT group_id, slug FROM {} WHERE slug IN ( %s )",
            self.groups
        );
        let found = self.db.get_results(
            db::prepare(&sql, &[Value::Text(slug.into())]),
            Output::Object,
        );
        for row in rows(found) {
            self.cache(
                lossy(&field(&row, "slug")),
                intval(&lossy(&field(&row, "group_id"))),
            );
        }
        if self.cached(slug).is_none() {
            self.db
                .insert(&self.groups, &[("slug", Value::Text(slug.into()))], &[]);
            let id = i64::try_from(self.db.insert_id).unwrap_or_default();
            if id != 0 {
                self.cache(slug.into(), id);
            }
        }
        self.cached(slug).unwrap_or_default()
    }

    /// `save_action()` and `save_unique_action()`: the action's id, 0 for a
    /// unique one already pending or running.
    pub(crate) fn save(&mut self, action: &Action, unique: bool) -> Result<i64, Thrown> {
        self.save_to_db(action, unique)
            .map_err(|thrown| match thrown {
                Thrown::Exception(message) => {
                    Thrown::Exception(translated("Error saving action: %s", &[&message]))
                }
                error => error,
            })
    }

    fn save_to_db(&mut self, action: &Action, unique: bool) -> Result<i64, Thrown> {
        let encoded = action.args.encode().unwrap_or_default();
        if encoded.len() > 8000 {
            let message = "ActionScheduler_Action::$args too long. To ensure the args column can be indexed, action args should not be more than %d characters when encoded as JSON.";
            return Err(Thrown::Exception(translated(message, &["8000"])));
        }
        let (gmt, local) = match action.schedule.date() {
            Some(date) => {
                let gmt = mysql(date);
                let local = local(&gmt)?;
                (gmt, local)
            }
            None => {
                let gmt = mysql(now()?);
                (gmt.clone(), gmt)
            }
        };
        let group_id = self.group_id(&action.group);
        let args = args_column(&encoded);
        let mut columns = vec![
            ("hook", Value::Text(action.hook.clone())),
            ("status", Value::Text(PENDING.into())),
            ("scheduled_date_gmt", Value::Text(gmt)),
            ("scheduled_date_local", Value::Text(local)),
            ("schedule", Value::Text(action.schedule.serialize())),
            ("group_id", Value::Int(group_id)),
            ("priority", Value::Int(action.priority)),
            ("args", Value::Text(args.clone())),
        ];
        if args != encoded {
            columns.push(("extended_args", Value::Text(encoded)));
        }
        let names: Vec<&str> = columns.iter().map(|(name, _)| *name).collect();
        let placeholders: Vec<&str> = columns
            .iter()
            .map(|(_, value)| {
                if matches!(value, Value::Int(_)) {
                    "%d"
                } else {
                    "%s"
                }
            })
            .collect();
        let (names, placeholders) = (names.join("`, `"), placeholders.join(", "));
        let mut values: Vec<Value> = columns.into_iter().map(|(_, value)| value).collect();
        let table = &self.actions;
        let sql = match unique {
            false => format!("\nINSERT INTO {table} ( `{names}` )\nVALUES ( {placeholders} )"),
            true => {
                let pending = [PENDING, RUNNING].map(|status| Value::Text(status.into()));
                values.extend(pending);
                values.extend([
                    Value::Text(action.hook.clone()),
                    Value::Int(group_id),
                    Value::Text(args),
                ]);
                format!(
                    "\nINSERT INTO {table} ( `{names}` )\nSELECT {placeholders} FROM ( SELECT 1 ) AS one\nWHERE ( \nSELECT action_id FROM {table}\nWHERE status IN ( %s, %s )\nAND hook = %s\nAND `group_id` = %d\nAND args = %s\n LIMIT 1 ) IS NULL"
                )
            }
        };
        self.db.insert_id = 0;
        self.db.query(db::prepare(&sql, &values));
        let id = i64::try_from(self.db.insert_id).unwrap_or_default();
        if id == 0 {
            if unique {
                return Ok(0);
            }
            let error = match self.db.last_error.is_empty() {
                true => i18n::translate("Database error."),
                false => self.db.last_error.clone(),
            };
            return Err(Thrown::Exception(error));
        }
        self.logged(
            id,
            &i18n::translate("action created"),
            "action_scheduler_stored_action",
            &[],
        )?;
        Ok(id)
    }

    /// `get_query_actions_sql()` of a select.
    fn query_sql(&self, query: &Query) -> Prepared {
        let mut sql = format!("SELECT a.action_id FROM {} a", self.actions);
        let mut params = Vec::new();
        let group = !empty(&query.group);
        if group || query.orderby == "group" {
            sql.push_str(&format!(
                " LEFT JOIN {} g ON g.group_id=a.group_id",
                self.groups
            ));
        }
        sql.push_str(" WHERE 1=1");
        if group {
            sql.push_str(" AND g.slug=%s");
            params.push(Value::Text(query.group.clone()));
        }
        if !empty(&query.hook) {
            sql.push_str(" AND a.hook=%s");
            params.push(Value::Text(query.hook.clone()));
        }
        if query.args != Json::Null {
            sql.push_str(" AND a.args=%s");
            params.push(Value::Text(args_column(
                &query.args.encode().unwrap_or_default(),
            )));
        }
        if !query.status.is_empty() {
            let placeholders = vec!["%s"; query.status.len()].join(", ");
            sql.push_str(&format!(" AND a.status IN ({placeholders})"));
            params.extend(
                query
                    .status
                    .iter()
                    .map(|status| Value::Text(status.clone())),
            );
        }
        let dates = [
            (query.date, "scheduled_date_gmt", &query.date_compare),
            (query.modified, "last_attempt_gmt", &query.modified_compare),
        ];
        for (date, column, compare) in dates {
            if let Some(date) = date {
                sql.push_str(&format!(" AND a.{column} {} %s", comparator(compare)));
                params.push(Value::Text(mysql(date)));
            }
        }
        match query.claimed {
            Claimed::Any => {}
            Claimed::Yes => sql.push_str(" AND a.claim_id != 0"),
            Claimed::No => sql.push_str(" AND a.claim_id = 0"),
            Claimed::Id(id) => {
                sql.push_str(" AND a.claim_id = %d");
                params.push(Value::Int(id));
            }
        }
        if !empty(&query.search) {
            sql.push_str(" AND (a.hook LIKE %s OR (a.extended_args IS NULL AND a.args LIKE %s) OR a.extended_args LIKE %s");
            let like = format!("%{}%", query.search);
            params.extend([&like, &like, &like].map(|like| Value::Text(like.clone())));
            let id = intval(&query.search);
            if id != 0 {
                sql.push_str(" OR a.action_id = %d OR a.claim_id = %d");
                params.extend([Value::Int(id), Value::Int(id)]);
            }
            sql.push(')');
        }
        let order = match query.order.eq_ignore_ascii_case("ASC") {
            true => "ASC",
            false => "DESC",
        };
        let column = match query.orderby.as_str() {
            "hook" => Some("a.hook"),
            "group" => Some("g.slug"),
            "modified" => Some("a.last_attempt_gmt"),
            "none" => None,
            "action_id" => Some("a.action_id"),
            _ => Some("a.scheduled_date_gmt"),
        };
        if let Some(column) = column {
            sql.push_str(&format!(" ORDER BY {column} {order}"));
        }
        if query.per_page > 0 {
            sql.push_str(" LIMIT %d, %d");
            params.extend([Value::Int(query.offset), Value::Int(query.per_page)]);
        }
        match params.is_empty() {
            true => Prepared::from(sql),
            false => db::prepare(&sql, &params),
        }
    }

    /// `query_actions()`: the ids found.
    pub(crate) fn query_actions(&mut self, query: &Query) -> Vec<i64> {
        let found = self.db.get_col(self.query_sql(query), 0);
        found
            .iter()
            .map(|id| intval(&lossy(id.as_deref().unwrap_or_default())))
            .collect()
    }

    /// `query_action()`: the first id found.
    pub(crate) fn query_action(&mut self, query: &Query) -> Option<i64> {
        let first = Query {
            per_page: 1,
            ..query.clone()
        };
        self.query_actions(&first).first().copied()
    }

    /// `fetch_action()` at the Unix time `now`: a null action for one missing or unreadable.
    pub(crate) fn fetch(&mut self, id: i64, now: i64) -> Result<Action, Thrown> {
        let sql = format!(
            "SELECT a.*, g.slug AS `group` FROM {} a LEFT JOIN {} g ON a.group_id=g.group_id WHERE a.action_id=%d",
            self.actions, self.groups
        );
        let Some(row) = self.db.get_row(db::prepare(&sql, &[Value::Int(id)]), 0) else {
            return Ok(Action::null());
        };
        let mut args = field(&row, "extended_args");
        if empty(&lossy(&args)) {
            args = field(&row, "args");
        }
        let status = lossy(&field(&row, "status"));
        let canceled = status == CANCELED;
        let args = match Json::decode(&args) {
            Some(args @ Json::Array(_)) => args,
            _ if canceled => Json::Array(Vec::new()),
            _ => {
                let message = "Action [%1$s] has invalid arguments. It cannot be JSON decoded to an array. $args = %2$s";
                return self
                    .failed_fetch(id, &translated(message, &[&id.to_string(), "array (\n)"]));
            }
        };
        let schedule = match Schedule::unserialize(&field(&row, "schedule"), now) {
            Some(schedule) => schedule,
            None if canceled => Schedule::Null,
            None => {
                let message = "Action [%1$s] has an invalid schedule: %2$s";
                return self.failed_fetch(id, &translated(message, &[&id.to_string(), "false"]));
            }
        };
        let (kind, schedule) = match (status.as_str(), schedule) {
            (PENDING, schedule) => (Kind::Pending, schedule),
            (CANCELED, schedule @ (Schedule::Null | Schedule::Canceled(_))) => {
                (Kind::Canceled, schedule)
            }
            (CANCELED, schedule) => (
                Kind::Canceled,
                Schedule::Canceled(schedule.date().unwrap_or_default()),
            ),
            (_, schedule) => (Kind::Finished, schedule),
        };
        let group = lossy(&field(&row, "group"));
        Ok(Action {
            kind,
            hook: lossy(&field(&row, "hook")),
            args,
            schedule,
            group: if empty(&group) { String::new() } else { group },
            priority: clamp(intval(&lossy(&field(&row, "priority")))),
        })
    }

    fn failed_fetch(&mut self, id: i64, message: &str) -> Result<Action, Thrown> {
        let message = translated("There was a failure fetching this action: %s", &[message]);
        self.logged(
            id,
            &message,
            "action_scheduler_failed_fetch_action",
            &[Value::Null],
        )?;
        Ok(Action::null())
    }

    /// `cancel_action()`.
    pub(crate) fn cancel(&mut self, id: i64) -> Result<(), Thrown> {
        let status = [("status", Value::Text(CANCELED.into()))];
        let updated = self.db.update(
            &self.actions,
            &status,
            &[("action_id", Value::Int(id))],
            &["%s"],
            &["%d"],
        );
        if updated.is_none() {
            let message = "Unidentified action %s: we were unable to cancel this action. It may may have been deleted by another process.";
            return Err(Thrown::Exception(translated(message, &[&id.to_string()])));
        }
        self.logged(
            id,
            &i18n::translate("action canceled"),
            "action_scheduler_canceled_action",
            &[],
        )
    }

    /// `bulk_cancel_actions()` of a hook's or a group's pending actions, a
    /// thousand at a time.
    pub(crate) fn bulk_cancel(&mut self, hook: &str, group: &str) -> Result<(), Thrown> {
        let query = Query {
            hook: hook.into(),
            group: group.into(),
            per_page: 1000,
            status: vec![PENDING.into()],
            orderby: "none".into(),
            ..Query::default()
        };
        loop {
            let ids = self.query_actions(&query);
            if ids.is_empty() {
                return Ok(());
            }
            let list = vec!["%d"; ids.len()].join(",");
            let sql = format!(
                "UPDATE {} SET status = %s WHERE action_id IN ({list})",
                self.actions
            );
            let mut params = vec![Value::Text(CANCELED.into())];
            params.extend(ids.iter().map(|id| Value::Int(*id)));
            if self.db.query(db::prepare(&sql, &params)).is_none() {
                return Ok(());
            }
            self.bulk_log(&ids)?;
            let ids: Vec<String> = ids.iter().map(|id| format!("\"{id}\"")).collect();
            let ids = Value::Json(format!("[{}]", ids.join(",")));
            self.fire("action_scheduler_bulk_cancel_actions", &[ids]);
        }
    }

    /// `bulk_log_cancel_actions()`: one insert for every action canceled.
    fn bulk_log(&mut self, ids: &[i64]) -> Result<(), Thrown> {
        let gmt = mysql(now()?);
        let local = local(&gmt)?;
        let message = i18n::translate("action canceled");
        let rows = ids.iter().map(|id| {
            let row = [
                Value::Int(*id),
                Value::Text(message.clone()),
                Value::Text(gmt.clone()),
                Value::Text(local.clone()),
            ];
            db::prepare("(%d, %s, %s, %s)", &row)
        });
        let sql = format!(
            "INSERT {} (action_id, message, log_date_gmt, log_date_local) VALUES ",
            self.logs
        );
        self.db
            .query(Prepared::from(sql) + Prepared::join(",", rows));
        Ok(())
    }

    /// `stake_claim()`: the claim and the actions it took that are due.
    pub(crate) fn stake_claim(&mut self, limit: i64) -> Result<(i64, Vec<i64>), Thrown> {
        let now = now()?;
        let date = mysql(now);
        let created = [("date_created_gmt", Value::Text(date.clone()))];
        self.db.insert(&self.claims, &created, &[]);
        let claim = i64::try_from(self.db.insert_id).unwrap_or_default();
        let table = &self.actions;
        let sql = format!(
            "UPDATE {table} t1 JOIN ( SELECT action_id from {table} WHERE claim_id = 0 AND scheduled_date_gmt <= %s AND status=%s ORDER BY priority ASC, attempts ASC, scheduled_date_gmt ASC, action_id ASC LIMIT %d ) t2 ON t1.action_id = t2.action_id SET t1.claim_id=%d, t1.last_attempt_gmt=%s, t1.last_attempt_local=%s"
        );
        let params = [
            Value::Text(date.clone()),
            Value::Text(PENDING.into()),
            Value::Int(limit),
            Value::Int(claim),
            Value::Text(date.clone()),
            Value::Text(local_now()?),
        ];
        if self.db.query(db::prepare(&sql, &params)).is_none() {
            let error = match self.db.last_error.is_empty() {
                true => i18n::translate_with_context("unknown", "database error"),
                false => self.db.last_error.clone(),
            };
            let message = translated("Unable to claim actions. Database error: %s.", &[&error]);
            return Err(Thrown::Exception(message));
        }
        let sql = format!(
            "SELECT action_id, scheduled_date_gmt FROM {table} WHERE claim_id = %d ORDER BY priority ASC, attempts ASC, scheduled_date_gmt ASC, action_id ASC"
        );
        let found = self
            .db
            .get_results(db::prepare(&sql, &[Value::Int(claim)]), Output::Object);
        let due = rows(found).into_iter().filter(|row| {
            le(
                &Php::Str(lossy(&field(row, "scheduled_date_gmt"))),
                &Php::Str(date.clone()),
            )
        });
        Ok((
            claim,
            due.map(|row| intval(&lossy(&field(&row, "action_id"))))
                .collect(),
        ))
    }

    /// `get_claim_id()`.
    pub(crate) fn claim_id(&mut self, id: i64) -> i64 {
        let sql = format!("SELECT claim_id FROM {} WHERE action_id=%d", self.actions);
        let claim = self.db.get_var(db::prepare(&sql, &[Value::Int(id)]), 0, 0);
        intval(&lossy(&claim.unwrap_or_default()))
    }

    /// `release_claim()`.
    pub(crate) fn release(&mut self, claim: i64) -> Result<(), Thrown> {
        if claim == 0 {
            return Ok(());
        }
        let sql = format!(
            "SELECT action_id FROM {} WHERE claim_id = %d AND status = %s",
            self.actions
        );
        let params = [Value::Int(claim), Value::Text(PENDING.into())];
        let ids = self.db.get_col(db::prepare(&sql, &params), 0);
        let ids: Vec<Value> = ids
            .iter()
            .map(|id| Value::Int(intval(&lossy(id.as_deref().unwrap_or_default()))))
            .collect();
        let mut updated = 0;
        if !ids.is_empty() {
            let list = vec!["%d"; ids.len()].join(",");
            let sql = format!(
                "UPDATE {} SET claim_id = 0 WHERE action_id IN ({list})",
                self.actions
            );
            updated = self.db.query(db::prepare(&sql, &ids)).unwrap_or_default();
        }
        self.db
            .delete(&self.claims, &[("claim_id", Value::Int(claim))], &["%d"]);
        if updated < u64::try_from(ids.len()).unwrap_or(u64::MAX) {
            let message = translated(
                "Unable to release actions from claim id %d.",
                &[&claim.to_string()],
            );
            return Err(Thrown::Exception(message));
        }
        Ok(())
    }

    /// `get_status()`.
    pub(crate) fn status(&mut self, id: i64) -> Result<String, Thrown> {
        let sql = format!("SELECT status FROM {} WHERE action_id=%d", self.actions);
        let row = self.db.get_row(db::prepare(&sql, &[Value::Int(id)]), 0);
        let Some(status) = row.and_then(|row| row.get("status").cloned().flatten()) else {
            let message = i18n::translate("Invalid action ID. No status found.");
            return Err(Thrown::Exception(message));
        };
        let status = lossy(&status);
        if empty(&status) {
            return Err(Thrown::Exception(i18n::translate(
                "Unknown status found for action.",
            )));
        }
        Ok(status)
    }

    /// `log_execution()` at the Unix time `now`.
    pub(crate) fn log_execution(&mut self, id: i64, now: i64) -> Result<(), Thrown> {
        let sql = format!(
            "UPDATE {} SET attempts = attempts+1, status=%s, last_attempt_gmt = %s, last_attempt_local = %s WHERE action_id = %d",
            self.actions
        );
        let params = [
            Value::Text(RUNNING.into()),
            Value::Text(mysql(now)),
            Value::Text(local_now()?),
            Value::Int(id),
        ];
        if self
            .db
            .query(db::prepare(&sql, &params))
            .unwrap_or_default()
            == 0
        {
            let message = "Unable to update the status of action %1$d to %2$s.";
            return Err(Thrown::Exception(translated(
                message,
                &[&id.to_string(), RUNNING],
            )));
        }
        Ok(())
    }

    /// `mark_complete()` or `mark_failure()`.
    pub(crate) fn mark(&mut self, id: i64, status: &str) -> Result<(), Thrown> {
        let data = [
            ("status", Value::Text(status.into())),
            ("last_attempt_gmt", Value::Text(mysql(now()?))),
            ("last_attempt_local", Value::Text(local_now()?)),
        ];
        let formats = ["%s", "%s", "%s"];
        let updated = self.db.update(
            &self.actions,
            &data,
            &[("action_id", Value::Int(id))],
            &formats,
            &["%d"],
        );
        if updated.unwrap_or_default() == 0 {
            let message = match status {
                COMPLETE => {
                    "Unidentified action %s: we were unable to mark this action as having completed. It may may have been deleted by another process."
                }
                _ => {
                    "Unidentified action %s: we were unable to mark this action as having failed. It may may have been deleted by another process."
                }
            };
            return Err(Thrown::Exception(translated(message, &[&id.to_string()])));
        }
        if status == COMPLETE {
            self.fire("action_scheduler_completed_action", &[Value::Int(id)]);
        }
        Ok(())
    }

    /// `clear_deleted_action_logs_single_batch()`: a deleted or corrupt
    /// action's logs, 4000 at a time, the next batch scheduled.
    pub(crate) fn clear_logs(
        &mut self,
        id: i64,
        cutoff: i64,
        batch: i64,
        size: i64,
    ) -> Result<(), Thrown> {
        let cutoff = match cutoff {
            -1 => {
                let sql = format!("SELECT MAX(log_id) FROM {} WHERE action_id = %d", self.logs);
                let max = self.db.get_var(db::prepare(&sql, &[Value::Int(id)]), 0, 0);
                1 + intval(&lossy(&max.unwrap_or_default()))
            }
            cutoff => cutoff,
        };
        let sql = format!(
            "DELETE FROM {} WHERE action_id = %d AND log_id < %d LIMIT %d",
            self.logs
        );
        let params = [Value::Int(id), Value::Int(cutoff), Value::Int(size)];
        let deleted = self
            .db
            .query(db::prepare(&sql, &params))
            .unwrap_or_default();
        if i64::try_from(deleted).ok() == Some(size) {
            let args = [id, cutoff, batch + 1, size].into_iter().enumerate();
            let args = args.map(|(i, arg)| {
                (
                    Key::Int(i64::try_from(i).unwrap_or_default()),
                    Json::Int(arg),
                )
            });
            let action = Action {
                kind: Kind::Pending,
                hook: CLEAR_LOGS.into(),
                args: Json::Array(args.collect()),
                schedule: Schedule::Simple(now()?),
                group: String::new(),
                priority: 20,
            };
            self.create(action, false)?;
        }
        Ok(())
    }

    /// `ActionScheduler_ActionFactory::create()`'s store: 0 when it threw.
    pub(crate) fn create(&mut self, action: Action, unique: bool) -> Result<i64, Thrown> {
        match self.save(&action, unique) {
            Err(Thrown::Exception(_)) => Ok(0),
            saved => saved,
        }
    }
}
