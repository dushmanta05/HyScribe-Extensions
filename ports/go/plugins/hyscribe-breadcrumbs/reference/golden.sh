#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Breadcrumb NavXT 7.5.2's PHP goldens in HyScribe's PHP oracle,
# the pinned plugin active through the must-use plugin oracle.php:
#   reference/golden.sh default   the default install (php.sh up), into
#                                 tests/golden/trail-default.tsv, info.json
#                                 and site-default-<state>.json
#   reference/golden.sh ttd       the Theme Test Data (HYSCRIBE_PHP_DB=wordpress_ttd
#                                 php.sh up), its answers as SHA-256 into
#                                 tests/golden/trail-ttd.tsv; the data has no
#                                 licence, so its site dumps go to
#                                 target/bcn-golden/ and are never committed
# Each request prints the trail of every variant of golden.php in every state
# of states.php on template_redirect and stops. Needs php.sh up over a fresh
# db.sh up (the pretty link states write rewrite_rules), curl, python3, unzip
# and sha256sum; BCN_ZIP=<file> reads the pinned archive from there instead
# of target/original/breadcrumb-navxt.7.5.2.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
fixture=${1:?default or ttd}
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PORT="${HYSCRIBE_PHP_PORT:-8081}"
JOBS="${BCN_JOBS:-4}"
sha=a15c7e096eccad90cad075e5551a4ce4423f097df763fc075c51d0f331b17c01
zip="${BCN_ZIP:-$root/target/original/breadcrumb-navxt.7.5.2.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv '^breadcrumb-navxt/'; then
  echo "$zip: an entry outside breadcrumb-navxt/" >&2
  exit 1
fi
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf "$WP/wp-content/plugins/breadcrumb-navxt" \
    "$WP/wp-content/mu-plugins/bcn-golden-oracle.php" "$WP/wp-content/mu-plugins/bcn-golden"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/breadcrumb-navxt" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins/bcn-golden"
for f in golden.php blocks.php states.php dump.php urls.php info.php; do
  "$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/bcn-golden/$f" < "$here/$f"
done
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/bcn-golden-oracle.php" < "$here/oracle.php"

base="http://127.0.0.1:$PORT"
out="$here/../tests/golden"
case "$fixture" in
  default) dumps="$out" states="" ;;
  ttd) dumps="$root/target/bcn-golden" states="db custom tags date parent format attach roots front frontdeep pretty dated" ;;
  *) echo "default or ttd" >&2; exit 2 ;;
esac
mkdir -p "$out" "$dumps"
get() { curl -fsS --max-time 60 "$@"; }
if [ "$fixture" = default ]; then
  get -H 'X-Bcn-Info: 1' "$base/" > "$out/info.json"
fi
all=$(get -H 'X-Bcn-States: 1' "$base/")
[ -n "$states" ] || states=$(echo "$all" | tr ' ' '\n' | sed 's/:site$//' | tr '\n' ' ')
get -H 'X-Bcn-Urls: 1' "$base/" > "$work/urls"
for state in db $(echo "$all" | tr ' ' '\n' | sed -n 's/:site$//p'); do
  case " $states " in *" $state "*) ;; *) continue ;; esac
  get -H 'X-Bcn-Dump: 1' -H "X-Bcn-State: $state" "$base/" > "$dumps/site-$fixture-$state.json"
done
export base work
record() {
  state=$1 url=$2
  curl -sS --max-time 60 -H 'X-Bcn-Golden: 1' -H "X-Bcn-State: $state" "$base$url" \
    | awk -v p="$state	$url	" '{ print p $0 }' > "$work/rows/$state.$(printf %s "$url" | sha256sum | cut -c1-16)"
}
export -f record
mkdir "$work/rows"
for state in $states; do
  while read -r url; do printf '%s\t%s\n' "$state" "$url"; done < "$work/urls"
done | tr '\t' '\n' | xargs -d '\n' -n 2 -P "$JOBS" bash -c 'record "$1" "$2"' _
# Rows in the order of the states and the requests.
for state in $states; do
  while read -r url; do
    cat "$work/rows/$state.$(printf %s "$url" | sha256sum | cut -c1-16)"
  done < "$work/urls"
done > "$work/all.tsv"
# The functions' rows once each, apart: on the Theme Test Data they hold its
# text, so they stay in target/ with its dumps.
grep -P '^[^\t]*\t[^\t]*\tfn-' "$work/all.tsv" | cut -f3- | sort -u > "$dumps/fn-$fixture.tsv" || true
grep -vP '^[^\t]*\t[^\t]*\tfn-' "$work/all.tsv" > "$work/trail.tsv"
if [ "$fixture" = ttd ]; then
  python3 -I -c '
import hashlib, sys
for line in sys.stdin:
    cols = line.rstrip("\n").split("\t")
    if cols[2] != "facts":
        cols[4] = "sha256:" + hashlib.sha256(cols[4].encode()).hexdigest()
    print("\t".join(cols))
' < "$work/trail.tsv" > "$out/trail-ttd.tsv"
else
  cp "$work/trail.tsv" "$out/trail-default.tsv"
fi
wc -l "$out/trail-$fixture.tsv" "$dumps/fn-$fixture.tsv"
