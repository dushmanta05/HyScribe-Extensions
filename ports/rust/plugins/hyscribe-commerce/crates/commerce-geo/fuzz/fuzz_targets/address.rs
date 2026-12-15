// SPDX-License-Identifier: AGPL-3.0-or-later
#![no_main]

use commerce_geo::address::{Address, format_address};
use libfuzzer_sys::fuzz_target;

fuzz_target!(
    |input: (&str, &str, &str, &str, &str, &str, &str, &str, &str, bool)| {
        let (
            first_name,
            last_name,
            company,
            address_1,
            address_2,
            city,
            state,
            postcode,
            country,
            force,
        ) = input;
        let address = Address {
            first_name,
            last_name,
            company,
            address_1,
            address_2,
            city,
            state,
            postcode,
            country,
        };
        let text = format_address(&address, "<br/>", "US", force, &|s| s.replace('<', "&lt;"));
        // No empty or "0" lines, whatever the fields hold.
        assert!(
            text.is_empty()
                || text
                    .split("<br/>")
                    .all(|line| !line.is_empty() && line != "0")
        );
    }
);
