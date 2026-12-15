// SPDX-License-Identifier: AGPL-3.0-or-later

//! `WC_Data`: props with defaults and changes, and meta data; `WC_Meta_Data`
//! and `WC_Data_Exception`.

use alloc::string::String;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, SdkError, Value, hooks};

use crate::date::{DateInput, read_date_prop};
use crate::prop::{Key, Prop};

/// `WC_Data_Exception`: what a setter refuses with.
#[derive(Clone, Debug, PartialEq)]
pub struct DataException {
    /// `getErrorCode()`.
    pub code: String,
    /// `getMessage()`.
    pub message: String,
    /// The HTTP status, 400 unless given.
    pub status: u16,
    /// The data given besides the status.
    pub data: Vec<(String, Prop)>,
}

impl DataException {
    /// An exception with status 400 and no data.
    pub fn new(code: &str, message: &str) -> DataException {
        DataException {
            code: code.into(),
            message: message.into(),
            status: 400,
            data: Vec::new(),
        }
    }

    /// `getErrorData()`: `array_merge( [ 'status' => $status ], $data )`.
    pub fn error_data(&self) -> Vec<(String, Prop)> {
        let mut merged = alloc::vec![(String::from("status"), Prop::Int(i64::from(self.status)))];
        for (key, value) in &self.data {
            match merged.iter_mut().find(|(known, _)| known == key) {
                Some((_, slot)) => *slot = value.clone(),
                None => merged.push((key.clone(), value.clone())),
            }
        }
        merged
    }
}

/// One refused property of `set_props()`: an entry of its `WP_Error`.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct PropError {
    /// The exception's code.
    pub code: String,
    /// The exception's message.
    pub message: String,
    /// The property.
    pub property_name: String,
}

/// `WC_Meta_Data`: `id`, `key` and `value` as set now and as last applied.
#[derive(Clone, Debug, PartialEq)]
pub struct MetaData {
    current: Vec<(String, Prop)>,
    data: Vec<(String, Prop)>,
}

fn put(fields: &mut Vec<(String, Prop)>, name: &str, value: Prop) {
    match fields.iter_mut().find(|(known, _)| known == name) {
        Some((_, slot)) => *slot = value,
        None => fields.push((name.into(), value)),
    }
}

fn find<'a>(fields: &'a [(String, Prop)], name: &str) -> Option<&'a Prop> {
    fields
        .iter()
        .find(|(known, _)| known == name)
        .map(|(_, value)| value)
}

impl MetaData {
    pub(crate) fn of(fields: Vec<(String, Prop)>) -> MetaData {
        MetaData {
            data: fields.clone(),
            current: fields,
        }
    }

    /// A meta row with an ID, as the data store reads it.
    pub fn with_id(id: i64, key: &str, value: Prop) -> MetaData {
        MetaData::of(alloc::vec![
            ("id".into(), Prop::Int(id)),
            ("key".into(), Prop::Text(key.into())),
            ("value".into(), value),
        ])
    }

    /// A meta row not yet stored.
    pub fn new(key: &str, value: Prop) -> MetaData {
        MetaData::of(alloc::vec![
            ("key".into(), Prop::Text(key.into())),
            ("value".into(), value)
        ])
    }

    /// `$meta->id`: none when null or unset.
    pub fn id(&self) -> Option<i64> {
        match find(&self.current, "id") {
            Some(Prop::Int(id)) => Some(*id),
            _ => None,
        }
    }

    /// `$meta->key`.
    pub fn key(&self) -> &str {
        match find(&self.current, "key") {
            Some(Prop::Text(key)) => key,
            _ => "",
        }
    }

    /// `$meta->value`; null once deleted.
    pub fn value(&self) -> &Prop {
        find(&self.current, "value").unwrap_or(&Prop::Null)
    }

    /// `get_changes()` is not empty.
    pub fn has_changes(&self) -> bool {
        self.current.iter().any(|(name, value)| {
            find(&self.data, name).is_none_or(|applied| !value.identical(applied))
        })
    }

    /// `apply_changes()`.
    pub fn apply_changes(&mut self) {
        self.data = self.current.clone();
    }

    /// `get_data()`, as an array.
    pub fn to_prop(&self) -> Prop {
        Prop::Array(
            self.data
                .iter()
                .map(|(name, value)| (Key::Str(name.clone()), value.clone()))
                .collect(),
        )
    }
}

/// What `WC_Data_Store` does with a meta row.
pub trait MetaStore {
    /// `add_meta()`: the new row's ID.
    fn add_meta(&mut self, meta: &MetaData) -> Result<i64, SdkError>;
    /// `update_meta()`.
    fn update_meta(&mut self, meta: &MetaData) -> Result<(), SdkError>;
    /// `delete_meta()`.
    fn delete_meta(&mut self, meta: &MetaData) -> Result<(), SdkError>;
}

/// `WC_Data::CLONE_MODE_*`.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum CloneMode {
    /// A copy that is a new object: its meta IDs are cleared.
    Duplicate,
    /// A copy kept in a cache: its meta IDs stay.
    Cache,
}

/// A setter for `set_props()`: none for a property without one.
pub type Setter<'a> = dyn FnMut(&mut Data, &str, Prop) -> Option<Result<(), DataException>> + 'a;

/// The base of every data object.
#[derive(Clone, Debug, PartialEq)]
pub struct Data {
    id: u64,
    object_type: String,
    data: Vec<(String, Prop)>,
    default_data: Vec<(String, Prop)>,
    extra_keys: Vec<String>,
    changes: Vec<(String, Prop)>,
    object_read: bool,
    meta_data: Option<Vec<MetaData>>,
    clone_mode: CloneMode,
}

impl Data {
    /// `__construct()`: `$data` merged with `$extra_data` is the defaults.
    pub fn new(
        object_type: &str,
        data: Vec<(String, Prop)>,
        extra_data: Vec<(String, Prop)>,
    ) -> Data {
        let extra_keys = extra_data.iter().map(|(key, _)| key.clone()).collect();
        let mut merged = data;
        for (key, value) in extra_data {
            put(&mut merged, &key, value);
        }
        Data {
            id: 0,
            object_type: object_type.into(),
            default_data: merged.clone(),
            data: merged,
            extra_keys,
            changes: Vec::new(),
            object_read: false,
            meta_data: None,
            clone_mode: CloneMode::Duplicate,
        }
    }

    /// `get_id()`.
    pub fn get_id(&self) -> u64 {
        self.id
    }

    /// `set_id()`: `absint( $id )`.
    pub fn set_id(&mut self, id: &Value) {
        self.id = hyscribe_sdk::wp::absint(id);
    }

    /// `get_data_keys()`.
    pub fn get_data_keys(&self) -> Vec<&str> {
        self.data.iter().map(|(key, _)| key.as_str()).collect()
    }

    /// `get_extra_data_keys()`.
    pub fn get_extra_data_keys(&self) -> Vec<&str> {
        self.extra_keys.iter().map(String::as_str).collect()
    }

    /// `set_object_read()`.
    pub fn set_object_read(&mut self, read: bool) {
        self.object_read = read;
    }

    /// `get_object_read()`.
    pub fn get_object_read(&self) -> bool {
        self.object_read
    }

    /// `set_defaults()`.
    pub fn set_defaults(&mut self) {
        self.data = self.default_data.clone();
        self.changes.clear();
        self.object_read = false;
    }

    /// `set_clone_mode()`.
    pub fn set_clone_mode(&mut self, mode: CloneMode) {
        self.clone_mode = mode;
    }

    /// `get_clone_mode()`.
    pub fn get_clone_mode(&self) -> CloneMode {
        self.clone_mode
    }

    /// `clone $object`: in duplicate mode the meta rows lose their IDs.
    pub fn clone_object(&self) -> Data {
        let mut copy = self.clone();
        if self.clone_mode == CloneMode::Duplicate {
            for meta in copy.meta_data.iter_mut().flatten() {
                if meta.id().is_some() {
                    put(&mut meta.current, "id", Prop::Null);
                }
            }
        }
        copy
    }

    /// `set_prop()`: kept as a change once the object is read, else set.
    pub fn set_prop(&mut self, prop: &str, value: Prop) {
        let Some((_, held)) = self.data.iter().find(|(key, _)| key == prop) else {
            return;
        };
        if !self.object_read {
            put(&mut self.data, prop, value);
        } else if !value.identical(held) || find(&self.changes, prop).is_some() {
            put(&mut self.changes, prop, value);
        }
    }

    /// `get_prop()`: the change or the value, through
    /// `woocommerce_{type}_get_{prop}` in the `view` context; null for a
    /// property the object does not have.
    pub fn get_prop<P: Plugin>(&self, prop: &str, view: bool) -> Prop {
        let Some(value) = find(&self.changes, prop).or_else(|| find(&self.data, prop)) else {
            return Prop::Null;
        };
        match view {
            true => self.filtered::<P>(prop, value),
            false => value.clone(),
        }
    }

    fn filtered<P: Plugin>(&self, name: &str, value: &Prop) -> Prop {
        let hook = alloc::format!("woocommerce_{}_get_{name}", self.object_type);
        let sent = value.to_value();
        match hooks::filter::<P>(&hook, sent.clone(), &[]) {
            answer if answer == sent => value.clone(),
            answer => Prop::from_value(&answer),
        }
    }

    /// `set_date_prop()`.
    pub fn set_date_prop(&mut self, prop: &str, value: &Prop) -> Result<(), SdkError> {
        match read_date_prop(value)? {
            DateInput::Cleared => self.set_prop(prop, Prop::Null),
            DateInput::Set(date) => self.set_prop(prop, Prop::Date(date)),
            DateInput::Ignored => {}
        }
        Ok(())
    }

    /// `get_changes()`.
    pub fn get_changes(&self) -> &[(String, Prop)] {
        &self.changes
    }

    /// `apply_changes()`: `array_replace_recursive( $data, $changes )`.
    pub fn apply_changes(&mut self) {
        let changes = core::mem::take(&mut self.changes);
        for (key, slot) in &mut self.data {
            if let Some((_, change)) = changes.iter().find(|(known, _)| known == key) {
                *slot = slot.replace_recursive(change);
            }
        }
    }

    /// `set_props()`: each property through `setter`, which answers none for
    /// a property without a setter; null values and the names `prop`,
    /// `date_prop` and `meta_data` are skipped. The errors of the setters
    /// that refused, in order.
    pub fn set_props(
        &mut self,
        props: &[(&str, Prop)],
        setter: &mut Setter,
    ) -> Result<(), Vec<PropError>> {
        let mut errors = Vec::new();
        for (prop, value) in props {
            if matches!(value, Prop::Null) || matches!(*prop, "prop" | "date_prop" | "meta_data") {
                continue;
            }
            if let Some(Err(refused)) = setter(self, prop, value.clone()) {
                errors.push(PropError {
                    code: refused.code,
                    message: refused.message,
                    property_name: (*prop).into(),
                });
            }
        }
        match errors.is_empty() {
            true => Ok(()),
            false => Err(errors),
        }
    }

    /// `get_data()`: the ID, the properties and the meta data.
    pub fn get_data(&self) -> Vec<(String, Prop)> {
        let mut all = alloc::vec![(
            String::from("id"),
            Prop::Int(i64::try_from(self.id).unwrap_or(i64::MAX))
        )];
        for (key, value) in &self.data {
            put(&mut all, key, value.clone());
        }
        let meta = self.get_meta_data().into_iter().map(MetaData::to_prop);
        let meta = meta
            .enumerate()
            .map(|(i, prop)| (Key::Int(i as i64), prop))
            .collect();
        put(&mut all, "meta_data", Prop::Array(meta));
        all
    }

    /// `get_meta_data()`: the rows that are not deleted.
    pub fn get_meta_data(&self) -> Vec<&MetaData> {
        let kept = self.meta_data.iter().flatten();
        kept.filter(|meta| !matches!(meta.value(), Prop::Null))
            .collect()
    }

    fn rows(&mut self) -> &mut Vec<MetaData> {
        self.meta_data.get_or_insert_with(Vec::new)
    }

    /// `get_meta( $key, true, $context )`: empty text for none.
    pub fn get_meta<P: Plugin>(&self, key: &str, view: bool) -> Prop {
        let found = self
            .get_meta_data()
            .into_iter()
            .find(|meta| meta.key() == key);
        let value = found.map_or(Prop::Text(String::new()), |meta| meta.value().clone());
        match view {
            true => self.filtered::<P>(key, &value),
            false => value,
        }
    }

    /// `get_meta( $key, false )`: every row of the key.
    pub fn get_meta_rows(&self, key: &str) -> Vec<&MetaData> {
        self.get_meta_data()
            .into_iter()
            .filter(|meta| meta.key() == key)
            .collect()
    }

    /// `meta_exists()`.
    pub fn meta_exists(&self, key: &str) -> bool {
        self.get_meta_data().iter().any(|meta| meta.key() == key)
    }

    /// `set_meta_data()`: rows with an `id`, a `key` and a `value`.
    pub fn set_meta_data(&mut self, rows: Vec<Vec<(String, Prop)>>) {
        let rows = rows.into_iter().filter_map(|row| {
            let id = find(&row, "id")
                .filter(|id| !matches!(id, Prop::Null))?
                .clone();
            let key = find(&row, "key")
                .filter(|key| !matches!(key, Prop::Null))?
                .clone();
            let value = find(&row, "value")
                .filter(|value| !matches!(value, Prop::Null))?
                .clone();
            Some(MetaData::of(alloc::vec![
                ("id".into(), id),
                ("key".into(), key),
                ("value".into(), value)
            ]))
        });
        let rows: Vec<MetaData> = rows.collect();
        self.rows().extend(rows);
    }

    /// `add_meta_data()`.
    pub fn add_meta_data(&mut self, key: &str, value: Prop, unique: bool) {
        if unique {
            self.delete_meta_data(key);
        }
        self.rows().push(MetaData::new(key, value));
    }

    /// `update_meta_data()`: the row of `meta_id`, else the first of the key
    /// with the rest deleted, else a new one.
    pub fn update_meta_data(&mut self, key: &str, value: Prop, meta_id: i64) {
        let rows = self.rows();
        let at = if meta_id != 0 {
            rows.iter().position(|meta| meta.id() == Some(meta_id))
        } else {
            let mut first = None;
            for (i, meta) in rows
                .iter_mut()
                .enumerate()
                .filter(|(_, meta)| meta.key() == key)
            {
                match first {
                    None => first = Some(i),
                    Some(_) => put(&mut meta.current, "value", Prop::Null),
                }
            }
            first
        };
        match at.and_then(|i| rows.get_mut(i)) {
            Some(meta) => {
                put(&mut meta.current, "key", Prop::Text(key.into()));
                put(&mut meta.current, "value", value);
            }
            None => self.add_meta_data(key, value, true),
        }
    }

    fn delete_where(&mut self, which: &dyn Fn(&MetaData) -> bool) {
        for meta in self.rows().iter_mut().filter(|meta| which(meta)) {
            put(&mut meta.current, "value", Prop::Null);
        }
    }

    /// `delete_meta_data()`.
    pub fn delete_meta_data(&mut self, key: &str) {
        self.delete_where(&|meta| meta.key() == key);
    }

    /// `delete_meta_data_value()`.
    pub fn delete_meta_data_value(&mut self, key: &str, value: &Prop) {
        self.delete_where(&|meta| meta.key() == key && meta.value().identical(value));
    }

    /// `delete_meta_data_by_mid()`.
    pub fn delete_meta_data_by_mid(&mut self, mid: i64) {
        self.delete_where(&|meta| meta.id() == Some(mid));
    }

    /// `init_meta_data()`: the rows the data store read, as id, key, value.
    pub fn init_meta_data(&mut self, rows: Vec<(i64, String, Prop)>) {
        let rows = rows
            .into_iter()
            .map(|(id, key, value)| MetaData::with_id(id, &key, value));
        self.meta_data = Some(rows.collect());
    }

    /// `save_meta_data()`: writes through `store` and fires
    /// `{added,updated,deleted}_{type}_meta`.
    pub fn save_meta_data<P: Plugin>(&mut self, store: &mut dyn MetaStore) -> Result<(), SdkError> {
        let Some(rows) = self.meta_data.take() else {
            return Ok(());
        };
        let object = i64::try_from(self.id).unwrap_or(i64::MAX);
        let mut kept = Vec::new();
        let mut outcome = Ok(());
        for mut meta in rows {
            if outcome.is_err() {
                kept.push(meta);
                continue;
            }
            let stored_id = meta.id().filter(|id| *id != 0);
            let (event, drop_row) = match (meta.value(), stored_id) {
                (Prop::Null, None) => (None, false),
                (Prop::Null, Some(_)) => (Some("deleted"), true),
                (_, None) => (Some("added"), false),
                (..) if meta.has_changes() => (Some("updated"), false),
                _ => (None, false),
            };
            let stored = match event {
                Some("deleted") => store.delete_meta(&meta),
                Some("added") => store
                    .add_meta(&meta)
                    .map(|id| put(&mut meta.current, "id", Prop::Int(id))),
                Some(_) => store.update_meta(&meta),
                None => Ok(()),
            };
            if let Err(error) = stored {
                outcome = Err(error);
            } else if let Some(event) = event {
                let args = [
                    Value::Int(meta.id().unwrap_or(0)),
                    Value::Int(object),
                    Value::from(meta.key()),
                    meta.value().to_value(),
                ];
                hooks::fire::<P>(&alloc::format!("{event}_{}_meta", self.object_type), &args);
                if !drop_row {
                    meta.apply_changes();
                }
            }
            if !drop_row || outcome.is_err() {
                kept.push(meta);
            }
        }
        self.meta_data = Some(kept);
        outcome
    }
}
