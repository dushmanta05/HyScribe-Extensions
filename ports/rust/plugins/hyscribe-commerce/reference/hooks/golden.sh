#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records W0-11's goldens from HyScribe's PHP oracle (WordPress 7.2,
# reference/default-install/php.sh up over a fresh `db.sh up`; the
# HYSCRIBE_PHP_* variables name it) with the pinned WooCommerce activated:
# the bootstrap actions of a page view and a REST request (boot.php) into
# tests/golden/boot.tsv, and the objects' JSON (shapes.php) into
# commerce-model's tests/golden/shapes.tsv. With HYSCRIBE_DB_ENGINE=mysql
# the files end in -mysql. It changes the database: take it down after.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
port=$(cd "$here/../.." && pwd)
root=$(cd "$port/../../../.." && pwd)
name="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
base="http://127.0.0.1:${HYSCRIBE_PHP_PORT:-8081}"
suffix=; [ "${HYSCRIBE_DB_ENGINE:-mariadb}" = mysql ] && suffix=-mysql
sha=fc14c4f29b37ce23074bddd243784dcffdd4f991cfe87c24c2a5ff3278881455
zip="${WC_ZIP:-$root/target/original/woocommerce.11.3.2.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
work=$(mktemp -d)
content=/var/www/html/wp-content
trap 'docker exec "$name" rm -rf "$content/plugins/woocommerce" "$content/mu-plugins/hs-boot.php" /tmp/hs-boot.tsv /tmp/shapes.php; rm -rf "$work"' EXIT
unzip -q -d "$work" "$zip"
# Through tar: `docker cp` fails on a rootless daemon beside read-only mounts.
tar -C "$work" -cf - woocommerce | docker exec -i "$name" tar -C "$content/plugins" -xf -
docker exec "$name" sh -c "chown -R www-data: $content/plugins/woocommerce && mkdir -p $content/mu-plugins"
docker exec -u www-data "$name" php -r '
  $_SERVER["HTTP_HOST"] = "localhost"; define( "WP_ADMIN", true );
  require "/var/www/html/wp-load.php"; require_once ABSPATH . "wp-admin/includes/plugin.php";
  wp_set_current_user( 1 ); $r = activate_plugin( "woocommerce/woocommerce.php" );
  if ( is_wp_error( $r ) ) { fwrite( STDERR, $r->get_error_message() ); exit( 1 ); }'
# One page view first: WooCommerce finishes its install on the request after activation.
curl -fsS -o /dev/null "$base/"
docker exec -i "$name" sh -c "cat > $content/mu-plugins/hs-boot.php" < "$here/boot.php"
out="$port/tests/golden/boot$suffix.tsv"
mkdir -p "$(dirname "$out")"
: > "$out"
for path in / /wp-json/; do
  docker exec "$name" sh -c ': > /tmp/hs-boot.tsv && chmod 666 /tmp/hs-boot.tsv'
  curl -fsS -o /dev/null "$base$path"
  docker exec "$name" cat /tmp/hs-boot.tsv | sed "s|^|$path	|" >> "$out"
done
docker exec -i "$name" sh -c 'cat > /tmp/shapes.php' < "$here/shapes.php"
shapes="$port/crates/commerce-model/tests/golden/shapes$suffix.tsv"
mkdir -p "$(dirname "$shapes")"
docker exec -u www-data "$name" php /tmp/shapes.php > "$shapes"
wc -l "$out" "$shapes"
