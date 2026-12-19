// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;
use crate::golden::{Fake, hex, rows};

#[test]
fn submissions_are_stored_as_php_stores_them() {
    let cases = rows("save.tsv", "save");
    assert_eq!(cases.len(), 8);
    for case in cases {
        let name = &case[0];
        let form: u64 = case[1].parse().unwrap();
        let filters = Val::parse_json(&hex(&case[3])).unwrap();
        let posted = Val::parse_json(&hex(&case[5])).unwrap();
        let keys = Val::parse_json(&hex(&case[6])).unwrap();
        let mut fake = Fake::new();
        fake.now = case[9].clone();
        fake.sanitized = keys
            .entries()
            .iter()
            .map(|(k, v)| (k.text(), v.text()))
            .collect();
        let files = filters.get("files").map(Val::entries).unwrap_or_default();
        let submission = Submission {
            form,
            tags: fake.forms.iter().find(|f| f.0 == form).unwrap().2.clone(),
            posted,
            files: files.iter().map(|(_, file)| file.text()).collect(),
        };
        fake.filters = filters;
        let id = save(&fake, &submission);
        let stored = fake.entry(None, id).unwrap();
        assert_eq!(
            (stored.form, stored.date.as_str()),
            (form, case[9].as_str()),
            "{name}"
        );
        assert_eq!(stored.value, hex(&case[8]), "{name}");
        let before = Val::parse_json(&hex(&case[10])).unwrap();
        let after = Val::parse_json(&hex(&case[11])).unwrap();
        let fired = fake.fired.take();
        assert_eq!(
            fired[0],
            ("cfdb7_before_save".into(), vec![before]),
            "{name}"
        );
        let data = after.get("1").unwrap().clone();
        assert_eq!(
            fired[1],
            (
                "cfdb7_after_save_data".into(),
                vec![Val::Int(id as i64), data]
            ),
            "{name}"
        );
        assert_eq!(after.get("0"), Some(&Val::Bool(true)), "{name}");
    }
}

#[test]
fn a_file_field_keeps_its_key_with_no_name() {
    let fake = Fake::new();
    let mut posted = Val::Arr(Vec::new());
    posted.set("your-name", Val::str("Ann"));
    posted.set("g-recaptcha-response", Val::str("t"));
    let submission = Submission {
        form: 7001,
        tags: vec!["your-name".into(), "g-recaptcha-response".into()],
        posted,
        files: vec!["your-name".into(), "g-recaptcha-response".into()],
    };
    let id = save(&fake, &submission);
    let stored = Val::unserialize(&fake.entry(None, id).unwrap().value).unwrap();
    let keys: Vec<String> = stored.entries().iter().map(|(k, _)| k.text()).collect();
    assert_eq!(
        keys,
        [
            "cfdb7_status",
            "your-namecfdb7_file",
            "g-recaptcha-responsecfdb7_file"
        ]
    );
}
