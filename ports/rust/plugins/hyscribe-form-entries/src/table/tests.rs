// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn numbers_group_thousands_as_number_format_i18n() {
    assert_eq!(number(0), "0");
    assert_eq!(number(999), "999");
    assert_eq!(number(1000), "1,000");
    assert_eq!(number(1234567), "1,234,567");
}
