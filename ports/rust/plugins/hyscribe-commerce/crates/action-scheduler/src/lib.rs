// SPDX-License-Identifier: AGPL-3.0-or-later

//! Action Scheduler 4.1.0 of WooCommerce 11.3.2: its store, logger, schedules, cron library,
//! `as_*()` functions and queue runner; any port schedules its actions through [`Scheduler`].

// Action Scheduler is Copyright 2026 Automattic, Inc., released under the GPL version 3 or later.

#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, SdkError, Value, clock, cron, hooks};

mod date;
mod expression;
mod functions;
mod json;
mod md5;
mod php;
mod runner;
mod schedule;
mod serial;
mod store;

pub use crate::expression::{Cron, CronError};
pub use functions::Next;
pub use json::{Json, Key};
pub use schedule::{Recurrence, Schedule};
pub use store::{Action, Claimed, Kind, Query, Scheduler};

/// WP-Cron's hook that runs the queue, and the callback that runs it.
pub const RUN_QUEUE: &str = "action_scheduler_run_queue";

/// In `init`: runs the queue on [`RUN_QUEUE`], through the callback of
/// that name among the plugin's numbered `callbacks`.
pub fn init(callbacks: &[&str]) -> Result<(), SdkError> {
    let found = callbacks.iter().position(|name| *name == RUN_QUEUE);
    let number = found.and_then(|number| u32::try_from(number).ok());
    let number = number.ok_or_else(|| SdkError::Invalid("no callback runs the queue".into()))?;
    hooks::on_action(RUN_QUEUE, number, 10, 1)
}

/// `ActionScheduler_QueueRunner::init()`'s event, on activation as the host refuses WP-Cron in
/// `init`: hourly by default, as the host has no `every_minute` schedule.
pub fn activate<P: Plugin>() -> Result<(), SdkError> {
    let context = [Value::Text("WP Cron".into())];
    cron::unschedule(RUN_QUEUE, &[])?;
    if cron::next(RUN_QUEUE, &context).is_none() {
        let every = hooks::filter::<P>(
            "action_scheduler_run_schedule",
            Value::Text("hourly".into()),
            &[],
        );
        cron::schedule(
            clock::time()?,
            Some(&store::text(every)),
            RUN_QUEUE,
            &context,
        )?;
    }
    Ok(())
}

/// The [`RUN_QUEUE`] callback: one batch, in the context WP-Cron passes.
pub fn run_queue<P: Plugin>(args: Vec<Value>) -> Result<Value, String> {
    let context = args.into_iter().next().map(store::text).unwrap_or_default();
    Scheduler::<P>::new()?.run(&context).map(Value::Int)
}

#[cfg(test)]
mod tests;
