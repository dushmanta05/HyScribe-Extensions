#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records what PHP WordPress 7.2 with the pinned WooCommerce answers over the
# fixtures of reference/fixture/build.sh, F1 with Twenty Twenty-Five and with Ipsum,
# and F1c with Twenty Twenty-One (pages only):
#   crates/commerce-front/tests/golden/pages-<theme>-<plain|pretty>.tsv  whole pages of reference/pages.list as
#       name<TAB>hex(path)<TAB>status<TAB>location<TAB>SHA-256 of the body
#     (the bodies themselves go to target/pages/ for reading differences;
#     what is random in a page is masked, see mask-page.py)
#   crates/commerce-model/tests/golden/parts-<theme>.tsv  reference/parts-golden.php: registrations,
#       product data, price HTML, block templates
# Every run starts from the fixture's dump: page views write.
#
# Usage, on a build machine with its docker in memory, after fixture/build.sh:
#   SLOT=62 HYSCRIBE_DIR=/path/to/HyScribe reference/catalog-golden.sh [pages] [parts]
set -euo pipefail
. "$(dirname "${BASH_SOURCE[0]}")/oracle.sh"

FIXTURE="$CRATE/target/fixtures/woocommerce/$WC_VERSION"
PAGES="$CRATE/crates/commerce-front/tests/golden"
PARTS="$CRATE/crates/commerce-model/tests/golden"
RAW="$CRATE/target/pages"
TMP=$(mktemp -d)
if [ -n "${KEEP:-}" ]; then trap 'rm -rf "$TMP"' EXIT; else trap 'oracle_down; rm -rf "$TMP"' EXIT; fi
fetch_woocommerce
mkdir -p "$PAGES" "$PARTS" "$RAW"
oracle_down
oracle_up 7.2-twentytwentyfive

# The fixture dump of a theme's goldens.
load() {
  case $1 in
    twentytwentyfive) sql wordpress < "$FIXTURE/woo-catalog.sql" ;;
    ipsum) sql wordpress < "$FIXTURE/woo-catalog-ipsum.sql" ;;
    twentytwentyone) sql wordpress < "$FIXTURE/woo-catalog-classic.sql" ;;
  esac
}

pages() {
  local theme=$1 mode=$2 file="$PAGES/pages-$1-$2.tsv"
  load "$theme"
  "$DOCKER" exec "$PHP" rm -f /var/www/html/.htaccess
  if [ "$mode" = pretty ]; then
    cli rewrite structure '/%postname%/'
    "$DOCKER" exec -i -u root "$PHP" sh -c 'cat > /var/www/html/.htaccess' <<'HTACCESS'
RewriteEngine On
RewriteRule .* - [E=HTTP_AUTHORIZATION:%{HTTP:Authorization}]
RewriteBase /
RewriteRule ^index\.php$ - [L]
RewriteCond %{REQUEST_FILENAME} !-f
RewriteCond %{REQUEST_FILENAME} !-d
RewriteRule . /index.php [L]
HTACCESS
  fi
  # The first view writes caches the later ones read.
  curl -s -o /dev/null "$BASE/"
  : > "$file"
  local column=2
  [ "$mode" = pretty ] && column=3
  mkdir -p "$RAW/$theme-$mode"
  grep -v '^#' "$HERE/pages.list" | while IFS=$'\t' read -r name plain pretty; do
    path=$plain
    [ "$mode" = pretty ] && path=$pretty
    curl -g -s -D "$TMP/headers" -o "$TMP/body" "$BASE$path" > /dev/null
    python3 -I "$HERE/mask-page.py" "$TMP/body"
    status=$(head -n 1 "$TMP/headers" | cut -d ' ' -f 2)
    location=$(grep -i '^location:' "$TMP/headers" | cut -d ' ' -f 2 | tr -d '\r' || true)
    printf '%s\t%s\t%s\t%s\t%s\n' "$name" "$(printf '%s' "$path" | xxd -p | tr -d '\n')" "$status" "$location" \
      "$(sha256sum < "$TMP/body" | cut -d ' ' -f 1)" >> "$file"
    cp "$TMP/body" "$RAW/$theme-$mode/$name.html"
  done
  wc -l "$file"
}

parts() {
  load "$1"
  "$DOCKER" exec "$PHP" rm -f /var/www/html/.htaccess
  curl -s -o /dev/null "$BASE/"
  run_php parts-golden.php > "$PARTS/parts-$1.tsv"
  wc -l "$PARTS/parts-$1.tsv"
}

# Arguments choose the parts of the run: pages, parts (both by default).
what=" ${*:-pages parts} "
for theme in ipsum twentytwentyfive; do
  if [[ $what == *" pages "* ]]; then
    pages "$theme" plain
    pages "$theme" pretty
  fi
  if [[ $what == *" parts "* ]]; then
    parts "$theme"
  fi
done
if [[ $what == *" pages "* ]]; then
  pages twentytwentyone plain
  pages twentytwentyone pretty
fi
