#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records GTranslate 5.0.2's PHP golden into tests/golden/oracle.tsv, in
# HyScribe's PHP oracle with the pinned plugin active through the must-use
# plugin oracle.php: golden.php runs once for each option state of
# states.php and once over the database, then helpers.php records the PHP
# helpers the port reimplements into tests/golden/helpers.tsv. Its writes
# are undone. Needs
# php.sh up over a fresh db.sh up, unzip and sha256sum; GT_ZIP=<file> reads
# the pinned archive from there instead of target/original/gtranslate.5.0.2.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=69412a9b355f83810b59fc08dd93d44782128ea015b58c6a4b2d05b9111959ad
zip="${GT_ZIP:-$root/target/original/gtranslate.5.0.2.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv '^gtranslate/'; then
  echo "$zip: an entry outside gtranslate/" >&2
  exit 1
fi
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/gt-golden.php /tmp/gt-states.php \
    "$WP/wp-content/plugins/gtranslate" "$WP/wp-content/mu-plugins/gt-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/gtranslate" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/gt-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/gt-golden.php" < "$here/golden.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/gt-states.php" < "$here/states.php"
out="$here/../tests/golden"
mkdir -p "$out"
: > "$out/oracle.tsv"
states=$("$DOCKER" exec "$NAME" php -r '$s = require "/tmp/gt-states.php"; echo implode(" ", array_keys($s));')
for state in db $states; do
  "$DOCKER" exec -e GT_STATE="$state" -w "$WP" "$NAME" php /tmp/gt-golden.php >> "$out/oracle.tsv"
done
"$DOCKER" exec -i -w "$WP" "$NAME" php /dev/stdin < "$here/helpers.php" > "$out/helpers.tsv"
wc -l "$out/oracle.tsv" "$out/helpers.tsv"
