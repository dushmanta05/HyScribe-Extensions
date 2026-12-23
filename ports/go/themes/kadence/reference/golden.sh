#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Kadence 1.6.0.2's pages as PHP prints them, with the facts the
# port asks of WordPress on each, into tests/golden/pages-<list>.tsv.gz:
# fixture, variant, URL, facts as JSON, the page (tabs, newlines and
# backslashes escaped), for each line of reference/lists/<list>.list. The theme
# is copied into the oracle and active through HyScribe's
# reference/pages/options.php and facts.php are added as must-use plugins
# with variants/*.php and calls/*.list beside them; nothing is written to
# the database. Needs HyScribe beside this repository, its PHP oracle up over a
# fresh fixture database (php.sh up; HYSCRIBE_PHP_DB=wordpress_ttd php.sh up
# for the ttd lines), unzip, sha256sum, curl, python3 and gzip:
#   reference/golden.sh <list> [default|ttd]
# KADENCE_ZIP=<file> reads the pinned archive from there instead of
# downloading it; KD_KEEP=1 leaves the theme and plugins in the oracle.
set -euo pipefail
list=${1:?usage: golden.sh <list> [default|ttd]}
fixture=${2:-default}
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
hyscribe=${HYSCRIBE:-$root/../HyScribe}
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PORT="${HYSCRIBE_PHP_PORT:-8081}"
sha=b7dc3b596168f2c2d1df2fde435d5c5af1eb4991e038626a8c2c61f9ae10250f
WP=/var/www/html/wp-content
work=$(mktemp -d)
cleanup() {
  [ -n "${KD_KEEP:-}" ] || "$DOCKER" exec "$NAME" rm -rf "$WP/themes/kadence" "$WP/mu-plugins/hyscribe-options.php" \
    "$WP/mu-plugins/kadence-facts.php" "$WP/mu-plugins/kadence"
  rm -rf "$work"
}
trap cleanup EXIT
if ! "$DOCKER" exec "$NAME" test -f "$WP/themes/kadence/style.css"; then
  zip="${KADENCE_ZIP:-$work/kadence.1.6.0.2.zip}"
  [ -n "${KADENCE_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" https://downloads.wordpress.org/theme/kadence.1.6.0.2.zip
  echo "$sha  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
  if unzip -Z1 "$zip" | grep -qv '^kadence/'; then
    echo "$zip: an entry outside kadence/" >&2
    exit 1
  fi
  unzip -q -d "$work" "$zip"
  "$DOCKER" cp "$work/kadence" "$NAME:$WP/themes/kadence"
fi
"$DOCKER" exec "$NAME" mkdir -p "$WP/mu-plugins"
put() { "$DOCKER" exec -i "$NAME" sh -c "cat > $WP/mu-plugins/$2" < "$1"; }
put "$hyscribe/reference/pages/options.php" hyscribe-options.php
put "$here/facts.php" kadence-facts.php
"$DOCKER" exec "$NAME" sh -c "rm -rf $WP/mu-plugins/kadence && mkdir -p $WP/mu-plugins/kadence"
for f in "$here"/variants/*.php; do put "$f" "kadence/variants-$(basename "$f")"; done
for f in "$here"/calls/*.list; do put "$f" "kadence/calls-$(basename "$f")"; done

out="$here/../tests/golden/pages-$list.tsv.gz"
rows="$work/rows.tsv"
if [ -f "$out" ]; then gzip -dc "$out" | awk -F'\t' -v f="$fixture" '$1 != f' > "$rows"; else : > "$rows"; fi
for try in 1 2 3 4 5; do curl -sS -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep "$try"; done
count=0
while IFS=$'\t' read -r fx variants url <&3; do
  [ "$fx" = "$fixture" ] || continue
  for variant in ${variants//,/ }; do
    curl -g -sS -o "$work/page" -H "X-KD-Variant: $variant" \
      -H "X-HyScribe-Options: template=kadence&stylesheet=kadence" "http://127.0.0.1:$PORT$url"
    python3 -I - "$work/page" "$fx" "$variant" "$url" >> "$rows" <<'PY'
import sys
page = open(sys.argv[1], 'rb').read().decode('utf-8', 'surrogateescape')
mark = '<!--kadence-facts '
at = page.rfind(mark)
if at < 0:
    sys.exit('no facts on ' + sys.argv[4] + ' (' + sys.argv[3] + ')')
facts = page[at + len(mark):-3]
esc = lambda s: s.replace('\\', '\\\\').replace('\t', '\\t').replace('\n', '\\n').replace('\r', '\\r')
row = sys.argv[2:5] + [facts, page[:at]]
sys.stdout.buffer.write(('\t'.join(esc(c) for c in row) + '\n').encode('utf-8', 'surrogateescape'))
PY
    count=$((count + 1))
  done
done 3< <(grep -v "^#" "$here/lists/$list.list")
gzip -9n < "$rows" > "$out"
echo "$count pages of $fixture into tests/golden/pages-$list.tsv.gz ($(wc -l < "$rows") in all)"
