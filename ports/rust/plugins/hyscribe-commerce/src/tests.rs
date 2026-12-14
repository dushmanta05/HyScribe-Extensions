// SPDX-License-Identifier: AGPL-3.0-or-later

use std::process::Command;

use hyscribe_sdk::Plugin;
use hyscribe_sdk::test::Host;

use crate::Commerce;

#[test]
fn hands_the_life_cycle_to_install() {
    let host = Host::<Commerce>::new();
    assert_eq!(host.init(), Ok(()));
    assert_eq!(host.deactivate(), Ok(()));
    assert_eq!(host.uninstall(), Ok(()));
    host.state(|state| {
        state.fails.insert("clock.time");
        state.fails.insert("cron.unschedule");
    });
    for answer in [host.activate(), host.deactivate(), host.uninstall()] {
        assert!(answer.unwrap_err().contains("Failed("));
    }
    assert_eq!(
        Commerce::invoke(0, Vec::new()),
        Err("no such callback".into())
    );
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
