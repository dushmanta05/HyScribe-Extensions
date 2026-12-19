#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Contact Form CFDB7 1.4.5's PHP goldens into tests/golden/, in
# HyScribe's PHP oracle with the pinned plugin and Contact Form 7 6.2.6
# active through the must-use plugin oracle.php: golden.php's setup (the
# activation, the run's forms and entries) into setup.tsv, then each save,
# admin and export case in a PHP process of its own into save.tsv,
# page.tsv and csv.tsv. Needs HyScribe's reference/default-install/php.sh
# up over a fresh db.sh up (setup writes; reset the database after), unzip,
# curl and sha256sum. CFDB7_ZIP=<file> and CF7_ZIP=<file> read the pinned
# archives from there instead of downloading them into target/original/.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
WP=/var/www/html
out="$here/../tests/golden"
mkdir -p "$root/target/original" "$out"

pinned() {
  local zip=$1 url=$2 sha=$3
  [ -f "$zip" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" "$url"
  echo "$sha  $zip" | sha256sum --check --status \
    || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
}
cfdb7="${CFDB7_ZIP:-$root/target/original/contact-form-cfdb7.1.4.5.zip}"
cf7="${CF7_ZIP:-$root/target/original/contact-form-7.6.2.6.zip}"
pinned "$cfdb7" https://downloads.wordpress.org/plugin/contact-form-cfdb7.1.4.5.zip \
  8813b83b2045b6e7570f89c83ed086097c89d016f275a82e17a4817900892060
pinned "$cf7" https://downloads.wordpress.org/plugin/contact-form-7.6.2.6.zip \
  888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a

work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/fe-golden.php "$WP/wp-content/plugins/contact-form-7" \
    "$WP/wp-content/plugins/contact-form-cfdb7" "$WP/wp-content/uploads/cfdb7_uploads" \
    "$WP/wp-content/mu-plugins/fe-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$cfdb7"
unzip -q -d "$work" "$cf7"
"$DOCKER" cp "$work/contact-form-cfdb7" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" cp "$work/contact-form-7" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/fe-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/fe-golden.php" < "$here/golden.php"

run() { "$DOCKER" exec -w "$WP" "$NAME" php /tmp/fe-golden.php "$@"; }
run setup > "$out/setup.tsv"
read -r saves pages csvs < <(run count)
: > "$out/save.tsv"
for ((n = 0; n < saves; n++)); do run save "$n" >> "$out/save.tsv"; done
: > "$out/page.tsv"
for ((n = 0; n < pages; n++)); do run page "$n" >> "$out/page.tsv"; done
: > "$out/csv.tsv"
for ((n = 0; n < csvs; n++)); do
  printf 'csv\t%s\t%s\n' "$n" "$(run csv "$n" | od -An -v -tx1 | tr -d ' \n')" >> "$out/csv.tsv"
done
wc -l "$out"/*.tsv
