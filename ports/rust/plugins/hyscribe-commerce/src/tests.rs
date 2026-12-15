// SPDX-License-Identifier: AGPL-3.0-or-later

use std::cell::RefCell;
use std::process::Command;
use std::rc::Rc;

use hyscribe_sdk::test::Host;
use hyscribe_sdk::{Plugin, Value};

use crate::Commerce;

#[test]
fn hands_the_life_cycle_to_install() {
    let host = Host::<Commerce>::new();
    assert_eq!(host.init(), Ok(()));
    assert_eq!(host.deactivate(), Ok(()));
    assert_eq!(host.uninstall(), Ok(()));
    let activated = host.activate();
    let queued = host.state(|state| {
        state
            .events
            .iter()
            .any(|event| event.hook == action_scheduler::RUN_QUEUE)
    });
    assert!(queued, "{activated:?}");
    host.state(|state| {
        state.fails.insert("clock.time");
        state.fails.insert("cron.unschedule");
    });
    for answer in [host.activate(), host.deactivate(), host.uninstall()] {
        assert!(answer.unwrap_err().contains("Failed("));
    }
    let past = u32::try_from(crate::callbacks::NAMES.len()).unwrap();
    assert_eq!(
        Commerce::invoke(past, Vec::new()),
        Err("no such callback".into())
    );
}

/// The goldens `reference/hooks/golden.sh` recorded over each database engine:
/// a request's path, an action as it fired and its number of arguments.
const BOOT: [&str; 2] = [
    include_str!("../tests/golden/boot.tsv"),
    include_str!("../tests/golden/boot-mysql.tsv"),
];

/// The actions of a PHP request's bootstrap that the host fires to extensions.
const HOST_FIRES: [&str; 2] = ["after_setup_theme", "widgets_init"];

#[test]
fn fires_the_bootstrap_actions_in_php_order() {
    let host = Host::<Commerce>::new();
    let seen = Rc::new(RefCell::new(Vec::new()));
    let ours = [
        "woocommerce_loaded",
        "woocommerce_blocks_loaded",
        "before_woocommerce_init",
        "woocommerce_init",
    ];
    for hook in HOST_FIRES.iter().chain(&ours) {
        let (seen, name) = (seen.clone(), hook.to_string());
        host.add(hook, 10, move |args| {
            seen.borrow_mut().push(format!("{name}\t{}", args.len()));
            Value::Null
        });
    }
    assert_eq!(host.init(), Ok(()));
    for hook in HOST_FIRES {
        host.action(hook, &[]);
    }
    for golden in BOOT {
        for path in ["/", "/wp-json/"] {
            let php: Vec<_> = golden
                .lines()
                .filter_map(|line| line.strip_prefix(path)?.strip_prefix('\t'))
                .filter(|line| {
                    let hook = line.split('\t').next().unwrap();
                    HOST_FIRES.contains(&hook) || ours.contains(&hook)
                })
                .collect();
            assert_eq!(*seen.borrow(), php, "{path}");
        }
    }
    host.state(|state| {
        state.fails.insert("hooks.add");
    });
    assert!(host.init().unwrap_err().contains("Failed("));
}

#[test]
fn init_reports_a_refused_registration() {
    let host = Host::<Commerce>::new();
    host.state(|state| state.fails.insert("content.register-taxonomy"));
    assert!(host.init().is_err());
}

#[test]
fn the_generated_files_are_current() {
    let here = env!("CARGO_MANIFEST_DIR");
    for (part, file) in [
        ("manifest", "hyscribe.ext.toml"),
        ("callbacks", "src/callbacks.rs"),
    ] {
        let made = Command::new("sh")
            .arg(format!("{here}/build.sh"))
            .arg(part)
            .output()
            .unwrap();
        assert!(made.status.success(), "{part}");
        let kept = std::fs::read(format!("{here}/{file}")).unwrap();
        assert!(
            made.stdout == kept,
            "{file} is stale: run build.sh {part} > {file}"
        );
    }
}
