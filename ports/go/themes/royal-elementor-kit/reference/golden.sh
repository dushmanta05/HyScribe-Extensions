#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Royal Elementor Kit 1.0.152's pages as PHP prints them, with the
# facts the theme asked of WordPress on each, into
# tests/golden/pages-<fixture>.tsv.gz (fixture, variant, URL, facts as JSON,
# the page; tabs, newlines, carriage returns and backslashes escaped). The
# theme is copied into the oracle and made active, oracle.php and
# variants.php are added as must-use plugins, and every write is undone
# after. Needs HyScribe's PHP oracle up over a fresh fixture database
# (php.sh up for default, HYSCRIBE_PHP_DB=wordpress_ttd php.sh up for ttd),
# unzip, sha256sum, curl, python3 and gzip:
#   reference/golden.sh default|ttd
# ROYAL_ELEMENTOR_KIT_ZIP=<file> reads the pinned archive from there instead
# of target/original/royal-elementor-kit.1.0.152.zip at the repository's
# root. Then, in the same container:
#   docker exec -i <php container> php /dev/stdin < reference/esc-golden.php > tests/golden/esc.tsv
#   docker exec -i <php container> php /dev/stdin < reference/entities.php > rek/entities.go
set -euo pipefail
fixture=${1:?usage: golden.sh default|ttd}
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
slug=royal-elementor-kit
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PORT="${HYSCRIBE_PHP_PORT:-8081}"
sha=efa09863db7df1eab4a6c65d9e0bd1125596c01ae90f7d762e3a4b99334d5d9b
zip="${ROYAL_ELEMENTOR_KIT_ZIP:-$root/target/original/$slug.1.0.152.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi
WP=/var/www/html
work=$(mktemp -d)
php() { "$DOCKER" exec -i -w "$WP" "$NAME" php "$@"; }
before=$(php -r 'require "wp-load.php"; echo get_option("template"), " ", get_option("stylesheet");')
cleanup() {
  php -r 'require "wp-load.php"; [$t, $s] = explode(" ", $argv[1]); update_option("template", $t); update_option("stylesheet", $s); delete_option("theme_mods_royal-elementor-kit"); delete_option("rek_activation_time");' -- "$before" || true
  "$DOCKER" exec "$NAME" rm -rf "$WP/wp-content/themes/$slug" \
    "$WP/wp-content/mu-plugins/rek-oracle.php" "$WP/wp-content/mu-plugins/rek-variants.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" cp "$work/$slug" "$NAME:$WP/wp-content/themes/"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/rek-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/rek-variants.php" < "$here/variants.php"
php -r 'require "wp-load.php"; update_option("template", "royal-elementor-kit"); update_option("stylesheet", "royal-elementor-kit");'
all=$(php -r 'echo implode(",", array_keys(require "wp-content/mu-plugins/rek-variants.php"));')

out="$here/../tests/golden"
mkdir -p "$out"
rows="$work/rows.tsv"
: > "$rows"
while IFS=$'\t' read -r fx variants url <&3; do
  [ "$fx" = "$fixture" ] || continue
  [ "$variants" = all ] && variants=$all
  for variant in ${variants//,/ }; do
    curl -sS -H "X-REK-Variant: $variant" -o "$work/page" "http://127.0.0.1:$PORT$url"
    python3 -I - "$work/page" "$fx" "$variant" "$url" >> "$rows" <<'PY'
import sys
page = open(sys.argv[1], 'rb').read().decode('utf-8', 'surrogateescape')
mark = '<!--rek-facts '
at = page.rindex(mark)
facts = page[at + len(mark):-3]
esc = lambda s: s.replace('\\', '\\\\').replace('\t', '\\t').replace('\n', '\\n').replace('\r', '\\r')
row = sys.argv[2:5] + [facts, page[:at]]
sys.stdout.buffer.write(('\t'.join(esc(c) for c in row) + '\n').encode('utf-8', 'surrogateescape'))
PY
  done
done 3< <(grep -v '^#' "$here/pages.list")
gzip -9n < "$rows" > "$out/pages-$fixture.tsv.gz"
echo "$(wc -l < "$rows") pages into tests/golden/pages-$fixture.tsv.gz"
