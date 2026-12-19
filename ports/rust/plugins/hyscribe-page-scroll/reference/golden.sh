#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Page scroll to id 1.7.9's PHP golden into tests/golden/oracle.tsv,
# in HyScribe's PHP oracle with the pinned plugin active through the
# must-use plugin oracle.php: golden.php runs once for each instances state
# of states.php and once over the database. Its database writes are rolled
# back. Needs php.sh up, unzip and sha256sum; PS2ID_ZIP=<file> reads the
# pinned archive from there instead of target/original/page-scroll-to-id.1.7.9.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=418f0c963937b390f0e2dd007dff30d198637291abd07b740a2fa51046139c0b
zip="${PS2ID_ZIP:-$root/target/original/page-scroll-to-id.1.7.9.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/ps2id-golden.php /tmp/ps2id-states.php \
    "$WP/wp-content/plugins/page-scroll-to-id" "$WP/wp-content/mu-plugins/ps2id-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/page-scroll-to-id" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/ps2id-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/ps2id-golden.php" < "$here/golden.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/ps2id-states.php" < "$here/states.php"
out="$here/../tests/golden"
mkdir -p "$out"
: > "$out/oracle.tsv"
for state in db default custom strings two; do
  "$DOCKER" exec -e PS2ID_STATE="$state" -w "$WP" "$NAME" php /tmp/ps2id-golden.php >> "$out/oracle.tsv"
done
wc -l "$out/oracle.tsv"
