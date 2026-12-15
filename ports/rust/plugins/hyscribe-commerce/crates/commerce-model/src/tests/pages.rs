// SPDX-License-Identifier: AGPL-3.0-or-later
use hyscribe_sdk::Value;
use hyscribe_sdk::test::Host;

use super::{Dummy, hex, lines, read, unhex};
use crate::pages::{wc_get_endpoint_url, wc_get_page_id, wc_get_page_permalink};
use crate::prop::{Key, Prop};

const SITE: &str = include_str!("../../tests/golden/site.tsv");

fn rows(tag: &str) -> Vec<Vec<&'static str>> {
    lines(SITE).filter(|row| row[0] == tag).collect()
}

fn home() -> String {
    unhex(rows("home")[0][1])
}

#[test]
fn pages_match_php() {
    for row in rows("page") {
        let page = row[1];
        let host = Host::<Dummy>::new();
        let real = match page {
            "pay" | "thanks" => "checkout",
            "edit_address" | "change_password" | "lost_password" => "myaccount",
            other => other,
        };
        let raw = unhex(row[2]);
        let id: i64 = row[3].parse().unwrap();
        let link = unhex(row[4]);
        host.state(|state| {
            if raw != "\0false" {
                state
                    .options
                    .insert(format!("woocommerce_{real}_page_id"), Value::Text(raw));
            }
            if id > 0 {
                let answer = if link.is_empty() {
                    Value::Bool(false)
                } else {
                    Value::Text(link)
                };
                state
                    .values
                    .insert(format!("get_permalink[Int({id})]"), answer);
            }
            state
                .values
                .insert("home_url[Text(\"\"), Null]".into(), Value::Text(home()));
        });
        assert_eq!(
            wc_get_page_id::<Dummy>(page).unwrap().to_string(),
            row[3],
            "{page} {}",
            row[2]
        );
        assert_eq!(
            hex(&wc_get_page_permalink::<Dummy>(page, None).unwrap()),
            row[5]
        );
        assert_eq!(
            hex(&wc_get_page_permalink::<Dummy>(page, Some("http://x.test/y")).unwrap()),
            row[6]
        );
        assert_eq!(
            hex(&wc_get_page_permalink::<Dummy>(page, Some("")).unwrap()),
            row[7]
        );
    }
}

#[test]
fn endpoint_urls_match_php() {
    let Prop::Array(vars) = read(rows("qv")[0][1]) else {
        panic!()
    };
    let vars: Vec<(String, String)> = vars
        .into_iter()
        .map(|(k, v)| match (k, v) {
            (Key::Str(k), Prop::Text(v)) => (k, v),
            _ => panic!(),
        })
        .collect();
    let vars: Vec<(&str, &str)> = vars.iter().map(|(k, v)| (k.as_str(), v.as_str())).collect();
    for row in rows("endpoint") {
        let structure = unhex(row[1]);
        let current = unhex(row[6]);
        let (endpoint, value, link) = (unhex(row[2]), unhex(row[3]), unhex(row[4]));
        let host = Host::<Dummy>::new();
        let mapped = vars
            .iter()
            .find(|(k, v)| *k == endpoint && !v.is_empty() && *v != "0")
            .map_or(endpoint.as_str(), |(_, v)| v);
        let used = if link.is_empty() {
            current.as_str()
        } else {
            link.as_str()
        };
        host.state(|state| {
            state
                .options
                .insert("permalink_structure".into(), Value::Text(structure.clone()));
            let args = format!(
                "{{{}:{}}}",
                hyscribe_sdk::json::string(mapped),
                hyscribe_sdk::json::string(&value)
            );
            let key = format!("add_query_arg{:?}", [Value::Json(args), Value::from(used)]);
            state.values.insert(key, Value::Text(unhex(row[5])));
        });
        let got = wc_get_endpoint_url::<Dummy>(&endpoint, &value, &link, &vars, &current).unwrap();
        assert_eq!(
            hex(&got),
            row[5],
            "{structure:?} {endpoint:?} {value:?} {link:?}"
        );
    }
}
