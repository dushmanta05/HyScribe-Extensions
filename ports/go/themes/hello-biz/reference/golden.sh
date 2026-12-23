#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Hello Biz 1.2.2's pages as PHP prints them, with the facts the
# theme asked of WordPress on each, into tests/golden/pages-<fixture>.tsv.gz
# (fixture, state, variant, URL, facts as JSON, the page; tabs, newlines
# and backslashes escaped). The theme is copied into the oracle and made
# active, oracle.php and variants.php are added as must-use plugins, and
# every write is undone after. Needs HyScribe's PHP oracle up over a fresh
# fixture database (php.sh up for default, HYSCRIBE_PHP_DB=wordpress_ttd
# php.sh up for ttd), unzip, sha256sum, curl and gzip:
#   reference/golden.sh default|ttd
# HELLO_BIZ_ZIP=<file> reads the pinned archive from there instead of
# target/original/hello-biz.1.2.2.zip at the repository's root. Then
#   docker exec -i <php container> php /dev/stdin < reference/version-golden.php > tests/golden/version-compare.tsv
#   docker exec -i <php container> php /dev/stdin < reference/esc-golden.php > tests/golden/esc.tsv
set -euo pipefail
fixture=${1:?usage: golden.sh default|ttd}
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PORT="${HYSCRIBE_PHP_PORT:-8081}"
sha=647e15baeb6ed1f85222824f71279201c478e25002328db593011435e066ff9b
zip="${HELLO_BIZ_ZIP:-$root/target/original/hello-biz.1.2.2.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv '^hello-biz/'; then
  echo "$zip: an entry outside hello-biz/" >&2
  exit 1
fi
WP=/var/www/html
work=$(mktemp -d)
php() { "$DOCKER" exec -i -w "$WP" "$NAME" php "$@"; }
before=$(php -r 'require "wp-load.php"; echo get_option("template"), " ", get_option("stylesheet");')
cleanup() {
  php -r 'require "wp-load.php"; [$t, $s] = explode(" ", $argv[1]); update_option("template", $t); update_option("stylesheet", $s); delete_option("theme_mods_hello-biz");' -- "$before" || true
  "$DOCKER" exec "$NAME" rm -rf "$WP/wp-content/themes/hello-biz" \
    "$WP/wp-content/mu-plugins/hello-biz-oracle.php" "$WP/wp-content/mu-plugins/hello-biz-variants.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" cp "$work/hello-biz" "$NAME:$WP/wp-content/themes/"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/hello-biz-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/hello-biz-variants.php" < "$here/variants.php"
php -r 'require "wp-load.php"; update_option("template", "hello-biz"); update_option("stylesheet", "hello-biz");'
all=$(php -r 'echo implode(",", array_keys(require "wp-content/mu-plugins/hello-biz-variants.php"));')

# The state of a list line: plain, or the TTD menus in both locations and a custom logo.
state() {
  case "$1" in
    plain) php -r 'require "wp-load.php"; delete_option("theme_mods_hello-biz");' ;;
    menus) php -r 'require "wp-load.php"; update_option("theme_mods_hello-biz", ["nav_menu_locations" => ["menu-1" => 183, "menu-2" => 179], "custom_logo" => 611]);' ;;
  esac
}

out="$here/../tests/golden"
mkdir -p "$out"
rows="$work/rows.tsv"
: > "$rows"
current=
while IFS=$'\t' read -r fx st variants url <&3; do
  [ "$fx" = "$fixture" ] || continue
  if [ "$st" != "$current" ]; then state "$st"; current=$st; fi
  [ "$variants" = all ] && variants=$all
  for variant in ${variants//,/ }; do
    curl -sS -H "X-HB-Variant: $variant" -o "$work/page" "http://127.0.0.1:$PORT$url"
    python3 -I - "$work/page" "$fx" "$st" "$variant" "$url" >> "$rows" <<'PY'
import sys
page = open(sys.argv[1], 'rb').read().decode('utf-8', 'surrogateescape')
mark = '<!--hello-biz-facts '
at = page.rindex(mark)
facts = page[at + len(mark):-3]
esc = lambda s: s.replace('\\', '\\\\').replace('\t', '\\t').replace('\n', '\\n').replace('\r', '\\r')
row = sys.argv[2:6] + [facts, page[:at]]
sys.stdout.buffer.write(('\t'.join(esc(c) for c in row) + '\n').encode('utf-8', 'surrogateescape'))
PY
  done
done 3< <(grep -v '^#' "$here/pages.list")
gzip -9n < "$rows" > "$out/pages-$fixture.tsv.gz"
echo "$(wc -l < "$rows") pages into tests/golden/pages-$fixture.tsv.gz"
