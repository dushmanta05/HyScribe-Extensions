#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Breadcrumb NavXT 7.5.2's settings page in HyScribe's PHP oracle,
# the cases of admin-cases.php through admin.py, into
# tests/golden/admin-default.tsv and the answers of the functions it asks
# into fn-admin-default.tsv (php.sh up over a fresh db.sh up), or with `ttd`
# (HYSCRIBE_PHP_DB=wordpress_ttd php.sh up) into target/bcn-golden/, as its
# page lists hold the Theme Test Data's titles. The
# cases write the plugin's options, add an editor and delete it after, and
# the first admin page view adds a capability to the administrator role:
# reset the database after. Needs curl, python3, unzip and sha256sum;
# BCN_ZIP as golden.sh.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
fixture=${1:-default}
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PORT="${HYSCRIBE_PHP_PORT:-8081}"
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
for f in states.php admin-cases.php; do
  "$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/bcn-golden/$f" < "$here/$f"
done
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/bcn-golden-oracle.php" < "$here/oracle.php"
case "$fixture" in
  default) out="$here/../tests/golden/admin-default.tsv" fn="$here/../tests/golden/fn-admin-default.tsv" ;;
  ttd) mkdir -p "$root/target/bcn-golden"; out="$root/target/bcn-golden/admin-ttd.tsv" fn="$root/target/bcn-golden/fn-admin-ttd.tsv" ;;
  *) echo "default or ttd" >&2; exit 2 ;;
esac
python3 -I "$here/admin.py" "http://127.0.0.1:$PORT" "$work/fn.tsv" > "$work/admin.tsv"
cp "$work/admin.tsv" "$out"
cp "$work/fn.tsv" "$fn"
wc -l "$out" "$fn"
