#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records WooCommerce's activation, deactivation and uninstalls into
# commerce-install's tests/golden/: writes.php run in HyScribe's PHP oracle (WordPress 7.2,
# reference/default-install/php.sh up over a fresh `db.sh up 7.2`,
# HYSCRIBE_PHP_CONTAINER naming it) with the pinned plugin copied in, then
# the tables activation created as SHOW CREATE TABLE prints them and the
# statements it gave dbDelta(). With
# HYSCRIBE_DB_ENGINE=mysql the files end in -mysql. WC_ZIP=<file> reads the
# archive from there. It changes the database: take it down after.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../../.." && pwd)
name="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
suffix=; [ "${HYSCRIBE_DB_ENGINE:-mariadb}" = mysql ] && suffix=-mysql
sha=fc14c4f29b37ce23074bddd243784dcffdd4f991cfe87c24c2a5ff3278881455
zip="${WC_ZIP:-$root/target/original/woocommerce.11.3.2.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
work=$(mktemp -d)
plugins=/var/www/html/wp-content/plugins
trap 'docker exec "$name" rm -rf "$plugins/woocommerce" /tmp/writes.php /tmp/dbdelta.tsv; rm -rf "$work"' EXIT
unzip -q -d "$work" "$zip"
# Through tar: `docker cp` fails on a rootless daemon beside read-only mounts.
tar -C "$work" -cf - woocommerce | docker exec -i "$name" tar -C "$plugins" -xf -
docker exec "$name" chown -R www-data: "$plugins/woocommerce"
docker exec -i "$name" sh -c 'cat > /tmp/writes.php' < "$here/writes.php"
golden="$here/../../crates/commerce-install/tests/golden"
for step in activate deactivate uninstall uninstall-all; do
  docker exec -u www-data "$name" php /tmp/writes.php "$step" > "$golden/$step$suffix.tsv"
  echo "$step$suffix.tsv: $(wc -l < "$golden/$step$suffix.tsv") lines"
  if [ "$step" = activate ]; then
    tables=$(awk -F'\t' '$2 == "created" { printf "%s%s", sep, $1; sep = "," }' "$golden/activate$suffix.tsv")
    docker exec -u www-data "$name" php /tmp/writes.php tables "$tables" > "$golden/tables$suffix.tsv"
    docker exec "$name" sh -c 'cat /tmp/dbdelta.tsv; rm /tmp/dbdelta.tsv' > "$golden/schema$suffix.tsv"
  fi
done
