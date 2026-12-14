// SPDX-License-Identifier: AGPL-3.0-or-later
use std::cell::RefCell;
use std::rc::Rc;

use hyscribe_sdk::test::Host;
use hyscribe_sdk::{SdkError, Value};

use super::{Dummy, Log, at_site, dump, hex, lines, read};
use crate::data::{CloneMode, Data, DataException, MetaData, MetaStore};
use crate::prop::{Key, Prop};

fn s(text: &str) -> Prop {
    Prop::Text(text.into())
}

fn map(items: Vec<(&str, Prop)>) -> Prop {
    Prop::Array(
        items
            .into_iter()
            .map(|(k, v)| (Key::Str(k.into()), v))
            .collect(),
    )
}

pub fn test_data() -> Data {
    let data = vec![
        ("name".into(), s("")),
        ("qty".into(), Prop::Int(0)),
        ("tags".into(), Prop::Array(vec![])),
        (
            "opts".into(),
            map(vec![
                ("a", Prop::Int(1)),
                ("b", map(vec![("c", Prop::Int(2))])),
            ]),
        ),
        ("created".into(), Prop::Null),
        ("flag".into(), Prop::Bool(false)),
    ];
    let extra = vec![
        ("note".into(), s("x")),
        ("opts".into(), map(vec![("z", Prop::Int(9))])),
    ];
    Data::new("test", data, extra)
}

/// The setter of `Test_Data` in the golden; `Err` is the host's failure.
fn setter(
    data: &mut Data,
    prop: &str,
    value: Prop,
) -> Result<Option<Result<(), DataException>>, SdkError> {
    match prop {
        "qty" => {
            if let Prop::Int(n) = value {
                if n < 0 {
                    return Ok(Some(Err(DataException::new(
                        "invalid_qty",
                        &format!("Bad qty {n}"),
                    ))));
                }
            }
            data.set_prop("qty", value);
        }
        "created" => data.set_date_prop("created", &value)?,
        "name" | "tags" | "opts" | "flag" | "note" => data.set_prop(prop, value),
        _ => return Ok(None),
    }
    Ok(Some(Ok(())))
}

#[derive(Default)]
struct Store {
    next: i64,
    log: Log,
}

impl MetaStore for Store {
    fn add_meta(&mut self, meta: &MetaData) -> Result<i64, SdkError> {
        self.log.borrow_mut().push(format!("add:{}", meta.key()));
        self.next += 1;
        Ok(99 + self.next)
    }
    fn update_meta(&mut self, meta: &MetaData) -> Result<(), SdkError> {
        self.log.borrow_mut().push(format!("update:{}", meta.key()));
        Ok(())
    }
    fn delete_meta(&mut self, meta: &MetaData) -> Result<(), SdkError> {
        self.log.borrow_mut().push(format!("delete:{}", meta.key()));
        Ok(())
    }
}

fn row_of(prop: &Prop) -> Vec<(String, Prop)> {
    match prop {
        Prop::Array(items) => items
            .iter()
            .map(|(key, value)| {
                (
                    match key {
                        Key::Str(k) => k.clone(),
                        Key::Int(n) => n.to_string(),
                    },
                    value.clone(),
                )
            })
            .collect(),
        _ => panic!("not an array"),
    }
}

fn items(prop: &Prop) -> &[(Key, Prop)] {
    match prop {
        Prop::Array(items) => items,
        _ => panic!("not an array"),
    }
}

fn run_op(data: &mut Data, store: &mut Store, hooks: &Log, op: &str) -> Result<String, SdkError> {
    let a: Vec<&str> = op.split(' ').collect();
    let done = |_: ()| "n".to_string();
    Ok(match a[0] {
        "read" => done(data.set_object_read(true)),
        "apply" => done(data.apply_changes()),
        "defaults" => done(data.set_defaults()),
        "set" => match setter(data, a[1], read(a[2]))? {
            Some(Err(e)) => dump(&Prop::Array(vec![
                (Key::Int(0), s(&e.code)),
                (Key::Int(1), s(&e.message)),
                (
                    Key::Int(2),
                    Prop::Array(
                        e.error_data()
                            .into_iter()
                            .map(|(k, v)| (Key::Str(k), v))
                            .collect(),
                    ),
                ),
            ])),
            _ => "n".into(),
        },
        "date" => done(data.set_date_prop("created", &read(a[1]))?),
        "props" => {
            let props = row_of(&read(a[1]));
            let props: Vec<(&str, Prop)> =
                props.iter().map(|(k, v)| (k.as_str(), v.clone())).collect();
            let mut failure = None;
            let result = data.set_props(&props, &mut |data, prop, value| match setter(
                data, prop, value,
            ) {
                Ok(answer) => answer,
                Err(e) => {
                    failure = Some(e);
                    None
                }
            });
            if let Some(e) = failure {
                return Err(e);
            }
            match result {
                Ok(()) => "b1".into(),
                Err(errors) => {
                    let mut codes: Vec<&str> = Vec::new();
                    for e in &errors {
                        if !codes.contains(&e.code.as_str()) {
                            codes.push(&e.code);
                        }
                    }
                    let mut out = Vec::new();
                    for code in codes {
                        for e in errors.iter().filter(|e| e.code == code) {
                            let row = vec![
                                (Key::Int(0), s(&e.code)),
                                (Key::Int(1), s(&e.message)),
                                (Key::Int(2), s(&e.property_name)),
                            ];
                            out.push((Key::Int(out.len() as i64), Prop::Array(row)));
                        }
                    }
                    dump(&Prop::Array(out))
                }
            }
        }
        "madd" => done(data.add_meta_data(a[1], read(a[2]), a[3] == "b1")),
        "mupd" => {
            let Prop::Int(mid) = read(a[3]) else { panic!() };
            done(data.update_meta_data(a[1], read(a[2]), mid))
        }
        "mdel" => done(data.delete_meta_data(a[1])),
        "mdelv" => done(data.delete_meta_data_value(a[1], &read(a[2]))),
        "mdelm" => {
            let Prop::Int(mid) = read(a[1]) else { panic!() };
            done(data.delete_meta_data_by_mid(mid))
        }
        "mset" => done(
            data.set_meta_data(
                items(&read(a[1]))
                    .iter()
                    .map(|(_, row)| row_of(row))
                    .collect(),
            ),
        ),
        "minit" => {
            let all = read(a[1]);
            let rows = items(&all).iter().map(|(_, row)| {
                let cells = items(row);
                let Prop::Int(id) = cells[0].1 else { panic!() };
                let Prop::Text(key) = &cells[1].1 else {
                    panic!()
                };
                (id, key.clone(), cells[2].1.clone())
            });
            done(data.init_meta_data(rows.collect()))
        }
        "mget" => dump(&data.get_meta::<Dummy>(a[1], a[2] == "view")),
        "mexists" => dump(&Prop::Bool(data.meta_exists(a[1]))),
        "get" => dump(&data.get_prop::<Dummy>(a[1], a[2] == "view")),
        "id" => {
            data.set_id(&read(a[1]).to_value());
            format!("i{}", data.get_id())
        }
        "clone" => {
            data.set_clone_mode(if a[1] == "cache" {
                CloneMode::Cache
            } else {
                CloneMode::Duplicate
            });
            *data = data.clone_object();
            "n".into()
        }
        "save" => {
            store.log.borrow_mut().clear();
            hooks.borrow_mut().clear();
            data.save_meta_data::<Dummy>(store)?;
            let all: Vec<Prop> = store
                .log
                .borrow()
                .iter()
                .chain(hooks.borrow().iter())
                .map(|l| s(l))
                .collect();
            dump(&Prop::Array(
                all.into_iter()
                    .enumerate()
                    .map(|(i, p)| (Key::Int(i as i64), p))
                    .collect(),
            ))
        }
        other => panic!("{other}"),
    })
}

#[test]
fn data_matches_php() {
    let golden = include_str!("../../tests/golden/data.tsv");
    for case in lines(golden) {
        let host = Host::<Dummy>::new();
        let hooks: Log = Rc::new(RefCell::new(Vec::new()));
        host.add("woocommerce_test_get_name", 10, |args| match &args[0] {
            Value::Text(text) => Value::Text(format!("{text}!")),
            other => other.clone(),
        });
        host.add("woocommerce_test_get_k1", 10, |args| match &args[0] {
            Value::Text(text) => Value::Text(format!("{text}?")),
            other => other.clone(),
        });
        for event in ["added", "updated", "deleted"] {
            let log = hooks.clone();
            host.add(&format!("{event}_test_meta"), 10, move |args| {
                let Value::Int(id) = args[0] else { panic!() };
                let Value::Int(oid) = args[1] else { panic!() };
                let Value::Text(key) = &args[2] else { panic!() };
                let value = crate::prop::Prop::from_value(&args[3]);
                log.borrow_mut()
                    .push(format!("{event}:{id}:{oid}:{key}:{}", dump(&value)));
                Value::Null
            });
        }
        let ops: Vec<&str> = case[0].split(';').collect();
        assert_eq!(ops.len(), case.len() - 1);
        let steps = at_site(&host, 19800, || {
            let mut data = test_data();
            let mut store = Store::default();
            store.log = Rc::new(RefCell::new(Vec::new()));
            let mut steps = Vec::new();
            for op in &ops {
                let result = run_op(&mut data, &mut store, &hooks, op)?;
                let changes = dump(&Prop::Array(
                    data.get_changes()
                        .iter()
                        .map(|(k, v)| (Key::Str(k.clone()), v.clone()))
                        .collect(),
                ));
                let all = dump(&Prop::Array(
                    data.get_data()
                        .into_iter()
                        .map(|(k, v)| (Key::Str(k), v))
                        .collect(),
                ));
                steps.push(format!("{result}/{all}/{changes}"));
            }
            Ok(steps)
        });
        for (i, step) in steps.iter().enumerate() {
            assert_eq!(*step, case[i + 1], "{} op {i} {}", case[0], ops[i]);
        }
    }
    let _ = hex("");
}
