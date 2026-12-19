// SPDX-License-Identifier: AGPL-3.0-or-later

use super::*;

#[test]
fn query_args_change_as_wordpress_changes_them() {
    let url = Url::parse("http://h.test/a.php?page=x&s=a+b%3C&e=&f&page=y");
    let changed = url.with(&[("s", "c d"), ("n", "1/2")]);
    assert_eq!(
        changed.text(),
        "http://h.test/a.php?page=y&s=c+d&e&f&n=1%2F2"
    );
    let removed = url.without(&["page", "s", "e", "f"]);
    assert_eq!(removed.text(), "http://h.test/a.php");
    let fragment = Url::parse("/x#top").with(&[("a", "1")]);
    assert_eq!(fragment.text(), "/x?a=1#top");
    let names = Url::parse("/x?a.b+c=1&a_b_c=2#t");
    assert_eq!(names.at("http://o").text(), "http://o/x?a_b_c=2#t");
    assert_eq!(Url::parse("/x?post[]=1&a=2").text(), "/x?a=2");
    assert_eq!(esc_url("/x?a=1&b='"), "/x?a=1&#038;b=&#039;");
}

#[test]
fn urldecode_reads_what_php_reads() {
    assert_eq!(urldecode("a+%41%zz%4"), "a A%zz%4");
    assert_eq!(urldecode("%ff"), "\u{fffd}");
}

#[test]
fn urlencode_writes_what_php_writes() {
    assert_eq!(urlencode("aZ09-_.~ é"), "aZ09-_.%7E+%C3%A9");
}
