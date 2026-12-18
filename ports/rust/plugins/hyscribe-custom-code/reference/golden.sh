#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
#
# Records Simple Custom CSS and JS 3.56's PHP golden into
# tests/golden/oracle.tsv, in HyScribe's PHP oracle with the pinned plugin
# active through the must-use plugin oracle.php: golden.php saves the
# snippets of ccj-snippets.php and prints what each tree key prints. Its
# database writes are rolled back and the files it saves are removed. Needs
# php.sh up, unzip and sha256sum; CCJ_ZIP=<file> reads the pinned archive
# from there instead of target/original/custom-css-js.3.56.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=ff35c85a6ee9929324c4d1a922aee4f2184d650e82fd28d878b9cc8f25787285
zip="${CCJ_ZIP:-$root/target/original/custom-css-js.3.56.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
if "$DOCKER" exec "$NAME" test -e "$WP/wp-content/uploads/custom-css-js"; then
  echo "the oracle already has uploads/custom-css-js" >&2
  exit 1
fi
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/ccj-golden.php /tmp/ccj-snippets.php \
    "$WP/wp-content/plugins/custom-css-js" "$WP/wp-content/uploads/custom-css-js" \
    "$WP/wp-content/mu-plugins/ccj-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/custom-css-js" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/ccj-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/ccj-golden.php" < "$here/golden.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/ccj-snippets.php" < "$here/ccj-snippets.php"
out="$here/../tests/golden"
mkdir -p "$out"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/ccj-golden.php > "$out/oracle.tsv"
wc -l "$out/oracle.tsv"
