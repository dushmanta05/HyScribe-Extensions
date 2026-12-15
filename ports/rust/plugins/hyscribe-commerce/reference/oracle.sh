# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Sourced by fixture/build.sh and catalog-golden.sh: a private oracle (database and PHP
# WordPress 7.2 with WooCommerce) on its own names and ports, in memory.
# Variables: SLOT (default 62), HYSCRIBE_DIR (a HyScribe checkout, for its
# reference/default-install and fixtures), DOCKER_HOST as the host needs it.
# The pinned WooCommerce is unpacked into target/wc by `fetch_woocommerce`.

SLOT="${SLOT:-62}"
DOCKER="${DOCKER:-docker}"
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CRATE="$(cd "$HERE/.." && pwd)"
HS="${HYSCRIBE_DIR:?set HYSCRIBE_DIR to a HyScribe checkout}"
export HYSCRIBE_DB_CONTAINER="hs-ref-db-$SLOT" HYSCRIBE_DB_PORT="$((34000 + SLOT))"
export HYSCRIBE_PHP_CONTAINER="hs-ref-php-$SLOT" HYSCRIBE_PHP_PORT="$((18000 + SLOT))"
export HYSCRIBE_REF_NETWORK="hs-ref-$SLOT"
export TMPDIR="${TMPDIR:-/dev/shm/hs-wc-$SLOT/tmp}"
mkdir -p "$TMPDIR"
# No outbound calls and no cron spawns: the pages must not depend on them.
export HYSCRIBE_PHP_EXTRA="define( 'WP_HTTP_BLOCK_EXTERNAL', true ); define( 'DISABLE_WP_CRON', true );"
DB="$HYSCRIBE_DB_CONTAINER" PHP="$HYSCRIBE_PHP_CONTAINER" NET="$HYSCRIBE_REF_NETWORK"
BASE="http://127.0.0.1:$HYSCRIBE_PHP_PORT"
WC_VERSION=11.3.2
WC_SHA256=fc14c4f29b37ce23074bddd243784dcffdd4f991cfe87c24c2a5ff3278881455
IMPORTER_VERSION=0.9.7
IMPORTER_SHA256=d1b4d5c516351a5433fd98a58e1ff965c7822048d63de38840b6c7c506f422a6
WC_DIR="$CRATE/target/wc"
sql() { "$DOCKER" exec -i "$DB" mariadb -uroot -preference-only "$@"; }
cli() {
  "$DOCKER" run --rm --network "$NET" --volumes-from "$PHP" --user 33:33 -e HOME=/tmp \
    -e WORDPRESS_DB_HOST=db -e WORDPRESS_DB_NAME=wordpress -e WORDPRESS_DB_USER=wordpress \
    -e WORDPRESS_DB_PASSWORD=reference-only wordpress:cli-php8.4 \
    php -d memory_limit=1G /usr/local/bin/wp --path=/var/www/html "$@"
}

fetch_woocommerce() {
  mkdir -p "$WC_DIR"
  if [ ! -d "$WC_DIR/woocommerce" ]; then
    curl -fsSL --proto '=https' --tlsv1.2 -o "$WC_DIR/woocommerce.zip" "https://downloads.wordpress.org/plugin/woocommerce.$WC_VERSION.zip"
    echo "$WC_SHA256  $WC_DIR/woocommerce.zip" | sha256sum -c --quiet -
    unzip -q "$WC_DIR/woocommerce.zip" -d "$WC_DIR"
  fi
  if [ ! -f "$WC_DIR/importer.zip" ]; then
    curl -fsSL --proto '=https' --tlsv1.2 -o "$WC_DIR/importer.zip" "https://downloads.wordpress.org/plugin/wordpress-importer.$IMPORTER_VERSION.zip"
    echo "$IMPORTER_SHA256  $WC_DIR/importer.zip" | sha256sum -c --quiet -
  fi
}

# run_php <path under this folder> : a script through wp eval-file, copied under its base name.
run_php() {
  "$DOCKER" cp "$HERE/$1" "$PHP:/var/www/html/hs-$(basename "$1")"
  cli eval-file "/var/www/html/hs-$(basename "$1")"
}

# oracle_up <fixture version of HyScribe> : the database and PHP, WooCommerce's files in place.
oracle_up() {
  "$HS/reference/themes/pin.sh" twentytwentyone
  "$HS/reference/default-install/db.sh" up "$1"
  "$HS/reference/default-install/php.sh" up
  "$DOCKER" cp "$WC_DIR/woocommerce" "$PHP:/var/www/html/wp-content/plugins/woocommerce"
  "$DOCKER" exec -u root "$PHP" sh -c 'mkdir -p /var/www/html/wp-content/uploads && chown -R 33:33 /var/www/html/wp-content/plugins /var/www/html/wp-content/uploads' 
}

oracle_down() {
  "$HS/reference/default-install/php.sh" down >/dev/null 2>&1 || true
  "$HS/reference/default-install/db.sh" down >/dev/null 2>&1 || true
  # The server's socket folder is owned by its own user.
  if [ -d "$TMPDIR/hyscribe-db-$HYSCRIBE_DB_PORT" ]; then
    "$DOCKER" run --rm -v "$TMPDIR/hyscribe-db-$HYSCRIBE_DB_PORT:/x" alpine:latest sh -c 'rm -rf /x/* /x/.[!.]*' >/dev/null 2>&1 || true
    rm -rf "$TMPDIR/hyscribe-db-$HYSCRIBE_DB_PORT"
  fi
}
