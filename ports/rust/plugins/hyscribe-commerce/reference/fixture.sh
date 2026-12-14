#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds the WooCommerce fixture: HyScribe's WordPress 7.2 default install
# with the pinned WooCommerce activated and its own sample products
# (sample-data/sample_products.xml) imported by the WordPress importer, plus
# what the catalogue goldens need (reference/fixture-post.php). The sample
# products' images are left out (they live on a server this build does not
# call), so the products show WooCommerce's placeholder image.
#
# Output, under target/fixtures/woocommerce/<version>/ (never committed; the
# SHA-256 of each dump is in reference/fixture.sha256 after a build):
#   ipsum.sql             the 7.2 install as PHP leaves it, Ipsum active
#   twentytwentyfive.sql  the same with Twenty Twenty-Five active
#
# Usage, on a build machine with its docker in memory:
#   SLOT=62 HYSCRIBE_DIR=/path/to/HyScribe reference/fixture.sh
# Needs docker and network access (the two archives, once).
set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/oracle.sh"

OUT="$CRATE/target/fixtures/woocommerce/$WC_VERSION"
INSTALL_AT="${INSTALL_AT:-2026-11-11 05:09:42}"
START=$(date +%s)
[ -n "${KEEP:-}" ] || trap oracle_down EXIT
fetch_woocommerce
[ -d "$WC_DIR/wordpress-importer" ] || unzip -q "$WC_DIR/importer.zip" -d "$WC_DIR"

oracle_down
oracle_up 7.2
"$DOCKER" cp "$WC_DIR/wordpress-importer" "$PHP:/var/www/html/wp-content/plugins/wordpress-importer"
"$DOCKER" exec -u root "$PHP" chown -R 33:33 /var/www/html/wp-content/plugins/wordpress-importer
cli core version --extra

cli plugin activate wordpress-importer woocommerce
run_php fixture-pre.php
cli import /var/www/html/wp-content/plugins/woocommerce/sample-data/sample_products.xml --authors=create --skip=attachment --quiet
cli plugin deactivate wordpress-importer --uninstall
run_php fixture-post.php
# The shop is open (a new install starts in coming soon mode), and the tools
# a shop owner runs after an import, then what PHP's scheduler would have run.
cli option update woocommerce_coming_soon no
for tool in regenerate_product_lookup_tables regenerate_product_attributes_lookup_table recount_terms; do
  cli wc tool run "$tool" --user=1
done
cli cron event run --due-now || true
cli action-scheduler run || true
cli transient delete --all

dump() {
  "$DOCKER" exec "$DB" mariadb-dump -uroot -preference-only \
    --skip-dump-date --skip-extended-insert --order-by-primary --hex-blob=false \
    --skip-comments wordpress |
    "$DOCKER" run --rm -i -v "$HS/reference/default-install/pin-time.php:/pin-time.php:ro" wordpress:cli-php8.4 \
      php /pin-time.php "$START" "$INSTALL_AT" > "$OUT/$1.sql"
}
mkdir -p "$OUT"
dump ipsum
sql wordpress -e "UPDATE wp_options SET option_value = 'twentytwentyfive' WHERE option_name IN ('template', 'stylesheet')"
dump twentytwentyfive
( cd "$OUT" && sha256sum ipsum.sql twentytwentyfive.sql ) | tee "$HERE/fixture.sha256"
