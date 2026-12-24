#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records WPFront Scroll Top 3.1.0's PHP golden into
# tests/golden/oracle.jsonl: golden.php run with the PHP CLI in a WordPress
# container, its settings given by filters and each request to its route in
# a database transaction that is rolled back, with no other plugin or theme
# loaded. By default the container is HyScribe's PHP
# oracle (php.sh up over a fresh db.sh up); the plugin is copied in from the
# pinned archive and removed afterwards. A WordPress that already has the
# plugin's 3.1.0 is used as it is.
#   HYSCRIBE_PHP_CONTAINER  the container (hyscribe-default-install-php)
#   WP_ROOT                 its WordPress root (/var/www/html)
#   ST_ZIP                  the archive (target/original/wpfront-scroll-top.3.1.0.zip)
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
WP="${WP_ROOT:-/var/www/html}"
slug=wpfront-scroll-top
version=3.1.0
sha=93f24eaff364dd553248a1ddcc17546c27c9527a427110516420f0dce78d1664
zip="${ST_ZIP:-$root/target/original/$slug.$version.zip}"
work=$(mktemp -d)
copied=
cleanup() {
  "$DOCKER" exec "$NAME" rm -f /tmp/st-golden.php
  if [ -n "$copied" ]; then "$DOCKER" exec "$NAME" rm -rf "$WP/wp-content/plugins/$slug"; fi
  rm -rf "$work"
}
trap cleanup EXIT

if "$DOCKER" exec "$NAME" test -f "$WP/wp-content/plugins/$slug/$slug.php"; then
  "$DOCKER" exec "$NAME" grep -q "Version: *3\.1\.0" "$WP/wp-content/plugins/$slug/$slug.php" \
    || { echo "$NAME has $slug, but not $version" >&2; exit 1; }
else
  if [ ! -f "$zip" ]; then
    mkdir -p "$(dirname "$zip")"
    curl -fsSL --proto =https --tlsv1.2 -o "$zip" "https://downloads.wordpress.org/plugin/$slug.$version.zip"
  fi
  echo "$sha  $zip" | sha256sum --check --status \
    || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
  if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
    echo "$zip: an entry outside $slug/" >&2
    exit 1
  fi
  unzip -q -d "$work" "$zip"
  "$DOCKER" cp "$work/$slug" "$NAME:$WP/wp-content/plugins/"
  copied=1
fi

"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/st-golden.php" < "$here/golden.php"
out="$here/../tests/golden"
mkdir -p "$out"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/st-golden.php > "$out/oracle.jsonl"
wc -l "$out/oracle.jsonl"
