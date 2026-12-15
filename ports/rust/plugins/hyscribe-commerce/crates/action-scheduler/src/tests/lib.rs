// SPDX-License-Identifier: AGPL-3.0-or-later

//! The queue's event and callback, as the plugin wires them.

use hyscribe_sdk::test::{Event, Host};
use hyscribe_sdk::{Plugin, SdkError, Value};

use super::{Shop, site};
use crate::RUN_QUEUE;

#[test]
fn runs_the_queue_on_its_hook() {
    let host = site();
    assert_eq!(host.init(), Ok(()));
    let hooks = host.state(|state| state.hooks());
    assert_eq!(hooks.len(), 1);
    assert_eq!(
        (
            hooks[0].hook.as_str(),
            hooks[0].callback,
            hooks[0].accepted_args
        ),
        (RUN_QUEUE, 1, 1)
    );
    assert_eq!(host.action(RUN_QUEUE, &[Value::Text("WP Cron".into())]), "");
    assert_eq!(host.state(|state| state.statements.len()), 3);
    assert_eq!(Shop::invoke(1, Vec::new()), Ok(Value::Int(0)));
    host.state(|state| state.fails.insert("db.prefix"));
    assert!(
        Shop::invoke(1, Vec::new())
            .unwrap_err()
            .contains("db.prefix")
    );
    let missing = crate::init(&["other"]);
    assert_eq!(
        missing,
        Err(SdkError::Invalid("no callback runs the queue".into()))
    );
}

#[test]
fn schedules_the_queue_hourly_once() {
    let host = site();
    assert_eq!(host.activate(), Ok(()));
    let event = Event {
        timestamp: super::NOW,
        recurrence: Some("hourly".into()),
        hook: RUN_QUEUE.into(),
        args: vec![Value::Text("WP Cron".into())],
    };
    assert_eq!(
        host.state(|state| state.events.clone()),
        std::slice::from_ref(&event)
    );
    host.add("action_scheduler_run_schedule", 10, |_| {
        Value::Text("daily".into())
    });
    assert_eq!(host.activate(), Ok(()));
    assert_eq!(host.state(|state| state.events.clone()), [event]);
    host.state(|state| state.events.clear());
    assert_eq!(host.activate(), Ok(()));
    assert_eq!(
        host.state(|state| state.events[0].recurrence.clone()),
        Some("daily".into())
    );
    for fails in ["cron.unschedule", "clock.time", "cron.schedule"] {
        let host = Host::<Shop>::new();
        host.state(|state| state.fails.insert(fails));
        assert!(host.activate().unwrap_err().contains(fails), "{fails}");
    }
}
