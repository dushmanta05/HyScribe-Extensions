#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds the WooCommerce fixtures on HyScribe's WordPress 7.2 default install
# with the pinned WooCommerce 11.3.2 (never committed: the dumps go under
# target/, their table checksums are committed beside this script):
#   woo-fresh           F0: Twenty Twenty-Five, WooCommerce activated by wp-cli, one admin
#                       page load, the values WooCommerce makes random fixed (pin.php),
#                       coming soon mode on, as a new install leaves it
#   woo-fresh-live      F0 with coming soon mode off
#   woo-catalog         F1: F0 live with WooCommerce's sample_products.xml imported by the
#                       WordPress importer, the lookup tables regenerated and the edge
#                       products of edge.php (catalog.php adds tags, featured products,
#                       a review and shortcode pages first)
#   woo-catalog-ipsum   F1 with Ipsum active
#   woo-catalog-classic F1c: F1 with Twenty Twenty-One active
# The sample products' images are left out (they live on a server this build
# does not call), so the products show WooCommerce's placeholder image.
#
# Usage, on a build machine with its docker in memory:
#   SLOT=62 HYSCRIBE_DIR=/path/to/HyScribe reference/fixture/build.sh
# Needs docker and network access (the archives and Twenty Twenty-One, once).
# KEEP=1 leaves the oracle up.
set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/../oracle.sh"

OUT="$CRATE/target/fixtures/woocommerce/$WC_VERSION"
INSTALL_AT="${INSTALL_AT:-2026-11-11 05:09:42}"
START=$(date +%s)
[ -n "${KEEP:-}" ] || trap oracle_down EXIT
fetch_woocommerce
[ -d "$WC_DIR/wordpress-importer" ] || unzip -q "$WC_DIR/importer.zip" -d "$WC_DIR"

oracle_down
oracle_up 7.2-twentytwentyfive
cli core version --extra

# One administrator page load, as the first visit after activation.
admin_load() {
  curl -s -c "$TMPDIR/jar" -o /dev/null -b 'wordpress_test_cookie=WP%20Cookie%20check' \
    --data-urlencode 'log=admin' --data-urlencode 'pwd=reference-only-password' -d 'testcookie=1' "$BASE/wp-login.php"
  curl -s -b "$TMPDIR/jar" -o /dev/null "$BASE/wp-admin/"
  rm -f "$TMPDIR/jar"
}

mkdir -p "$OUT"
# What differs between two builds, removed or set to fixed values before a dump.
normalize() {
  sql wordpress <<'SQL'
DELETE FROM wp_options WHERE option_name LIKE '\_transient\_%' OR option_name LIKE '\_site\_transient\_%'
  OR option_name LIKE 'action\_scheduler\_lock\_%' OR option_name = 'cron';
DELETE FROM wp_usermeta WHERE meta_key = 'session_tokens';
UPDATE wp_usermeta SET meta_value = 'woo:FixedAnonId0000000000000' WHERE meta_key = '_woocommerce_tracks_anon_id';
DELETE FROM wp_actionscheduler_logs;
DELETE FROM wp_actionscheduler_claims;
DELETE FROM wp_actionscheduler_actions;
-- The importer made the shop manager's password at random.
UPDATE wp_users SET user_pass = '$wp$2y$12$YhydweWOHDulkQ.yjtKNG.2Nb1ThQoT.oGt1I23TGte2Cx11NUD.i' WHERE user_login = 'shopmanager';
SQL
}
dump() {
  normalize
  "$DOCKER" exec "$DB" mariadb-dump -uroot -preference-only \
    --skip-dump-date --skip-extended-insert --order-by-primary --hex-blob=false \
    --skip-comments wordpress |
    "$DOCKER" run --rm -i -v "$HERE/fixture/snap.php:/snap.php:ro" wordpress:cli-php8.4 \
      php /snap.php "$START" "$INSTALL_AT" > "$OUT/$1.sql"
  python3 -I "$HERE/fixture/checksums.py" "$OUT/$1.sql" > "$HERE/fixture/checksums-$1.tsv"
}

cli plugin activate woocommerce
admin_load
run_php fixture/pin.php
dump woo-fresh
cli option update woocommerce_coming_soon no
dump woo-fresh-live

"$DOCKER" cp "$WC_DIR/wordpress-importer" "$PHP:/var/www/html/wp-content/plugins/wordpress-importer"
"$DOCKER" exec -u root "$PHP" chown -R 33:33 /var/www/html/wp-content/plugins/wordpress-importer
cli plugin activate wordpress-importer woocommerce
run_php fixture/pre.php
cli import /var/www/html/wp-content/plugins/woocommerce/sample-data/sample_products.xml --authors=create --skip=attachment --quiet
cli plugin deactivate wordpress-importer --uninstall
run_php fixture/catalog.php
run_php fixture/edge.php
# The tools a shop owner runs after an import, then what PHP's scheduler would have run.
for tool in regenerate_product_lookup_tables regenerate_product_attributes_lookup_table recount_terms; do
  cli wc tool run "$tool" --user=1
done
cli cron event run --due-now || true
cli action-scheduler run || true
cli transient delete --all
dump woo-catalog
sql wordpress -e "UPDATE wp_options SET option_value = 'ipsum' WHERE option_name IN ('template', 'stylesheet')"
dump woo-catalog-ipsum
cli theme activate twentytwentyone
dump woo-catalog-classic
( cd "$OUT" && sha256sum woo-*.sql ) | tee "$HERE/fixture/SHA256"
