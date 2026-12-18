#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Classic Widgets' PHP golden into tests/golden/filters.tsv: the
# answers of its two filters, their priorities and
# `wp_use_widgets_block_editor()`, in HyScribe's PHP oracle with the pinned
# plugin active through the must-use plugin oracle.php. Writes nothing to the
# database. Needs php.sh up, unzip and sha256sum; CW_ZIP=<file> reads the
# pinned archive from there instead of target/original/classic-widgets.0.3.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=1729916d7794fbe9db38a43490e151cbf80d7c4b9dc7b0ccdee674b02b33aafb
zip="${CW_ZIP:-$root/target/original/classic-widgets.0.3.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/cw-golden.php "$WP/wp-content/plugins/classic-widgets" \
    "$WP/wp-content/mu-plugins/cw-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/classic-widgets" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/cw-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/cw-golden.php" < "$here/golden.php"
out="$here/../tests/golden"
mkdir -p "$out"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/cw-golden.php > "$out/filters.tsv"
wc -l "$out/filters.tsv"
