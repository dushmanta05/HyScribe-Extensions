// SPDX-License-Identifier: AGPL-3.0-or-later

use hyscribe_sdk::test::Host;
use hyscribe_sdk::{Plugin, Value};

use crate::Commerce;

#[test]
fn loads_and_answers_nothing_yet() {
    let host = Host::<Commerce>::new();
    assert_eq!(host.init(), Ok(()));
    assert_eq!(host.activate(), Ok(()));
    assert_eq!(host.deactivate(), Ok(()));
    assert_eq!(Commerce::invoke(0, Vec::new()), Ok(Value::Null));
}
