// SPDX-License-Identifier: AGPL-3.0-or-later

//! `ActionScheduler_QueueRunner`'s batch and
//! `ActionScheduler_Abstract_QueueRunner::process_action()`.

use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value, hooks};

use crate::json::Json;
use crate::schedule::Schedule;
use crate::store::{
    Action, CLEAR_LOGS, COMPLETE, FAILED, Kind, PENDING, Query, Scheduler, Thrown, empty, int, now,
    translated,
};

/// A message with its context, or the plain one without.
fn via(context: &str, with: &str, without: &str, more: &[&str]) -> String {
    match empty(context) {
        true => translated(without, more),
        false => {
            let mut args = vec![context];
            args.extend_from_slice(more);
            translated(with, &args)
        }
    }
}

/// PHP's `(bool)` of what a filter answers.
pub(crate) fn truthy(value: &Value) -> bool {
    match value {
        Value::Null => false,
        Value::Bool(b) => *b,
        Value::Int(n) => *n != 0,
        Value::Float(f) => *f != 0.0,
        Value::Text(text) => !empty(text),
        Value::Json(json) => !matches!(json.as_str(), "[]" | "{}"),
    }
}

impl<P: Plugin> Scheduler<P> {
    /// `ActionScheduler_QueueRunner::run( $context )`: one batch of due actions, as many as
    /// `action_scheduler_queue_runner_batch_size` allows; the number processed.
    pub fn run(&mut self, context: &str) -> Result<i64, String> {
        self.fire("action_scheduler_before_process_queue", &[]);
        let size = hooks::filter::<P>(
            "action_scheduler_queue_runner_batch_size",
            Value::Int(25),
            &[],
        );
        let processed = self.batch(int(size), context).map_err(Thrown::message)?;
        self.fire("action_scheduler_after_process_queue", &[]);
        Ok(processed)
    }

    /// `do_batch()`.
    fn batch(&mut self, size: i64, context: &str) -> Result<i64, Thrown> {
        let (claim, ids) = self.stake_claim(size)?;
        let mut processed = 0;
        for id in ids {
            if self.claim_id(id) != claim {
                break;
            }
            self.process(id, context)?;
            processed += 1;
        }
        self.release(claim)?;
        self.forget_groups();
        Ok(processed)
    }

    /// `process_action()`: what it throws is the action's failure, but for
    /// a failure that cannot be recorded.
    fn process(&mut self, id: i64, context: &str) -> Result<(), Thrown> {
        let mut valid = true;
        let mut fetched = None;
        if let Err(thrown) = self.attempt(id, context, &mut valid, &mut fetched) {
            let failure = Value::Null;
            let args = [failure, Value::Text(context.into())];
            if !valid {
                let mut all = vec![Value::Int(id)];
                all.extend(args);
                self.fire("action_scheduler_failed_validation", &all);
            } else {
                self.mark(id, FAILED)?;
                let message = thrown.message();
                let with = "action failed via %1$s: %2$s";
                let text = via(context, with, "action failed: %s", &[&message]);
                self.logged(id, &text, "action_scheduler_failed_execution", &args)?;
            }
        }
        match fetched {
            Some(action) if action.schedule.is_recurring() => self.schedule_next(&action, id),
            _ => Ok(()),
        }
    }

    fn attempt(
        &mut self,
        id: i64,
        context: &str,
        valid: &mut bool,
        fetched: &mut Option<Action>,
    ) -> Result<(), Thrown> {
        let context_arg = Value::Text(context.into());
        self.fire(
            "action_scheduler_before_execute",
            &[Value::Int(id), context_arg.clone()],
        );
        if self.status(id)? != PENDING {
            *valid = false;
            let text = via(context, "action ignored via %s", "action ignored", &[]);
            return self.logged(
                id,
                &text,
                "action_scheduler_execution_ignored",
                &[context_arg],
            );
        }
        let text = via(context, "action started via %s", "action started", &[]);
        self.logged(
            id,
            &text,
            "action_scheduler_begin_execute",
            core::slice::from_ref(&context_arg),
        )?;
        // One time for the fetch and the attempt's start, which follow each other in PHP.
        let now = now()?;
        let mut action = self.fetch(id, now)?;
        if action.kind == Kind::Null {
            action = self.fetch(id, now)?;
        }
        if action.kind == Kind::Null {
            *valid = false;
            return self.cancel_corrupted(id);
        }
        *fetched = Some(action.clone());
        self.log_execution(id, now)?;
        self.execute(&action)?;
        let text = via(context, "action complete via %s", "action complete", &[]);
        let more = [Value::Null, context_arg];
        self.logged(id, &text, "action_scheduler_after_execute", &more)
            .and_then(|()| self.mark(id, COMPLETE))
    }

    /// `ActionScheduler_Action::execute()`, with the logger's own callback
    /// for its hook.
    fn execute(&mut self, action: &Action) -> Result<(), Thrown> {
        let args = action.args.values();
        if action.hook == CLEAR_LOGS
            && let [
                Json::Int(id),
                Json::Int(cutoff),
                Json::Int(batch),
                Json::Int(size),
            ] = args.as_slice()
        {
            self.clear_logs(*id, *cutoff, *batch, *size)?;
        }
        let values: Vec<Value> = args.iter().map(|arg| arg.value()).collect();
        self.fire(&action.hook, &values);
        Ok(())
    }

    fn cancel_corrupted(&mut self, id: i64) -> Result<(), Thrown> {
        self.cancel(id)?;
        self.clear_logs(id, -1, 1, 4000)?;
        self.fire(
            "action_scheduler_canceled_corrupted_action",
            &[Value::Int(id)],
        );
        let message = "This action data appears to be corrupt. We are cancelling it to allow recurring actions to be re-created by extensions.";
        self.log(id, &translated(message, &[]))
    }

    /// `schedule_next_instance()`.
    fn schedule_next(&mut self, action: &Action, id: i64) -> Result<(), Thrown> {
        if self.status(id)? == FAILED && self.consistently_failing(action) {
            let message = "This action appears to be consistently failing. A new instance will not be scheduled.";
            return self.log(id, &translated(message, &[]));
        }
        match self.repeat(action) {
            Err(Thrown::Exception(message)) => {
                let with = "There was a failure scheduling the next instance of this action: %s";
                let text = translated(with, &[&message]);
                self.logged(
                    id,
                    &text,
                    "action_scheduler_failed_to_schedule_next_instance",
                    &[Value::Null, Value::Null],
                )
            }
            repeated => repeated.map(|_| ()),
        }
    }

    /// `ActionScheduler_ActionFactory::repeat()`.
    fn repeat(&mut self, action: &Action) -> Result<i64, Thrown> {
        let schedule: Schedule =
            action
                .schedule
                .repeated(now()?)
                .map_err(|error| match error.error {
                    true => Thrown::Error(error.message),
                    false => Thrown::Exception(error.message),
                })?;
        let next = Action {
            schedule,
            ..action.clone()
        };
        self.save(&next, false)
    }

    /// `recurring_action_is_consistently_failing()`.
    fn consistently_failing(&mut self, action: &Action) -> bool {
        let threshold = hooks::filter::<P>(
            "action_scheduler_recurring_action_failure_threshold",
            Value::Int(5),
            &[],
        );
        let mut query = Query {
            hook: action.hook.clone(),
            status: vec![FAILED.to_string()],
            per_page: 1,
            offset: int(threshold) - 1,
            ..Query::default()
        };
        let failing = self.query_actions(&query);
        if failing.is_empty() {
            return false;
        }
        query.status = Vec::new();
        let first = self.query_actions(&query);
        let hook = "action_scheduler_recurring_action_is_consistently_failing";
        truthy(&hooks::filter::<P>(
            hook,
            Value::Bool(first == failing),
            &[Value::Null],
        ))
    }
}
