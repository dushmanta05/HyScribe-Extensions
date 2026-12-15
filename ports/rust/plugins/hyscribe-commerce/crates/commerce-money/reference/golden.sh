#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records commerce-money's goldens: WooCommerce 11.3.2's money functions in
# the oracle image's plain PHP 8.4 (no database) over the seeded corpora of
# corpus.php, into tests/golden/, and writes src/currencies.rs from them.
# Needs Docker (run it on a build machine), curl, unzip and sha256sum:
#   reference/golden.sh                    every golden
#   reference/golden.sh <golden> <chunk>   prints one chunk's cases
# WC_DIR=<folder> takes an unpacked, verified woocommerce folder instead of
# downloading the archive.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
crate=$(dirname "$here")
image=wordpress:7.2-php8.4-apache
sha=fc14c4f29b37ce23074bddd243784dcffdd4f991cfe87c24c2a5ff3278881455

if [ -z "${WC_DIR:-}" ]; then
  work=$(mktemp -d "${TMPDIR:-/dev/shm}/commerce-money.XXXXXX")
  trap 'rm -rf "$work"' EXIT
  curl -fsSL -o "$work/woocommerce.zip" https://downloads.wordpress.org/plugin/woocommerce.11.3.2.zip
  echo "$sha  $work/woocommerce.zip" | sha256sum -c - >/dev/null
  unzip -q "$work/woocommerce.zip" -d "$work"
  WC_DIR=$work/woocommerce
fi

docker run --rm -v "$WC_DIR:/wc:ro" -v "$crate:/crate" "$image" \
  php /crate/reference/golden.php /wc /crate "$@"
[ $# -eq 0 ] || exit 0

# The tables, as Rust: the TSV's escapes are Rust's, but for quotes.
awk -F '\t' '
  BEGIN {
    print "// SPDX-License-Identifier: AGPL-3.0-or-later"
    print "// Written by reference/golden.sh from WooCommerce 11.3.2: edit that."
    print ""
    print "//! `get_woocommerce_currencies()` and `get_woocommerce_currency_symbols()`."
    print ""
  }
  { gsub(/"/, "\\\"", $2); gsub(/"/, "\\\"", $3); rows[$1] = rows[$1] "    (\"" $2 "\", \"" $3 "\"),\n" }
  END {
    print "/// The currencies'"'"' codes and English names, in WooCommerce'"'"'s order."
    printf "pub const CURRENCIES: &[(&str, &str)] = &[\n%s];\n\n", rows["C"]
    print "/// The currencies'"'"' codes and symbols, as HTML."
    printf "pub const SYMBOLS: &[(&str, &str)] = &[\n%s];\n\n", rows["S"]
    print "/// `get_woocommerce_currency_symbol( $currency )` of a currency given: empty"
    print "/// for one without a symbol."
    print "pub fn symbol(currency: &str) -> &'"'"'static str {"
    print "    SYMBOLS.iter().find(|(code, _)| *code == currency).map_or(\"\", |(_, symbol)| symbol)"
    print "}"
  }' "$crate/tests/golden/currencies.tsv" > "$crate/src/currencies.rs"
