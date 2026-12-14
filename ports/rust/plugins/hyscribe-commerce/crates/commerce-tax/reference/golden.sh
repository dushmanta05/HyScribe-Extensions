#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Records tests/golden/calc.tsv: 100,000 WC_Tax calculations by WooCommerce 11.3.2 on PHP 8.4,
# half with prices entered including tax. Columns: prices include tax, decimals, call (i, e: calc_tax
# inclusive or not; s, S: calc_shipping_tax, its filter false or true), price, rates (id:rate:c compound or r),
# taxes unrounded, taxes, get_tax_total, line total rounded at subtotal and per rate, wc_round_tax_total of
# the total, a precision and wc_round_tax_total at it. Usage: golden.sh <woocommerce.11.3.2.zip>
set -euo pipefail

zip="$(realpath "$1")"
here="$(cd "$(dirname "$0")" && pwd)"
out="$here/../tests/golden/calc.tsv"
image='wordpress:7.2-php8.4-apache@sha256:9e466815ccce52582af902d0d3807555b50f3cbbaea0b3add2866d8a9f6a010a'

echo 'fc14c4f29b37ce23074bddd243784dcffdd4f991cfe87c24c2a5ff3278881455  '"$zip" | sha256sum -c --quiet
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
unzip -q "$zip" -d "$work"

run() {
    docker run --rm --network none -v "$work/woocommerce:/wc:ro" -v "$here:/ref:ro" "$image" \
        php -d error_reporting=-1 -d display_errors=stderr /ref/calc-golden.php /wc "$@"
}
{
    run no 4021 50000
    run yes 7219 50000
} > "$out"
wc -l "$out"
