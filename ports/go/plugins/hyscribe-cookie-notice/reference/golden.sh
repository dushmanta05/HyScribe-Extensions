#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Cookie Notice 3.1.22's PHP golden in HyScribe's PHP oracle, with
# the pinned plugin active through the must-use plugin oracle.php:
# tests/golden/pages.tsv holds, for each request of requests.list, what the
# plugin added to the page (extract.py) with what the port is given and
# what PHP answered for the host's functions; tests/golden/oracle.tsv holds
# golden.php's rows; tests/golden/states.tsv each state's stored rows,
# serialized, for e2e.sh; tests/golden/admin.tsv the settings screen. The test post of post.sql is added and deleted
# after. Needs php.sh up over a fresh db.sh up, unzip, sha256sum, curl and
# python3; CN_ZIP=<file> reads the pinned archive from there instead of
# target/original/cookie-notice.3.1.22.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
PORT="${HYSCRIBE_PHP_PORT:-8081}"
sha=ccc8a09915044105f409cf82545ac992532f4fb7f03346d636d7b0e04dc2a8c9
zip="${CN_ZIP:-$root/target/original/cookie-notice.3.1.22.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv '^cookie-notice/'; then
  echo "$zip: an entry outside cookie-notice/" >&2
  exit 1
fi
WP=/var/www/html
work=$(mktemp -d)
sql() { "$DOCKER" exec -i "$DB" mariadb -uwordpress -preference-only wordpress; }
cleanup() {
  sql < "$here/post-delete.sql" || true
  "$DOCKER" exec "$NAME" rm -rf /tmp/cn-golden.php /tmp/cn-states.php \
    "$WP/wp-content/plugins/cookie-notice" "$WP/wp-content/mu-plugins/cn-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/cookie-notice" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/cn-states.php" < "$here/states.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/cn-golden.php" < "$here/golden.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/cn-golden-oracle.php" < "$here/oracle.php"
sql < "$here/post.sql"
out="$here/../tests/golden"
mkdir -p "$out"

"$DOCKER" exec -w "$WP" "$NAME" php /tmp/cn-golden.php > "$out/oracle.tsv"
"$DOCKER" exec -w "$WP" "$NAME" php -r '
  require "/var/www/html/wp-load.php";
  $s = ( require "/tmp/cn-states.php" )();
  $data = Cookie_Notice()->defaults["data"];
  foreach ( $s["states"] as $name => $state ) {
    echo $name, "\t", wp_json_encode( serialize( $state["options"] ) ), "\t", wp_json_encode( serialize( $state["status"] ?? $data ) ), "\n";
  }' > "$out/states.tsv"

agent() {
  case "$1" in
    ff) echo 'Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0' ;;
    chrome) echo 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36' ;;
    bot) echo 'Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)' ;;
    curl) echo 'curl/8.5.0' ;;
    none) echo '' ;;
  esac
}
: > "$out/pages.tsv"
while read -r state user cookie agent path; do
  case "$state" in ''|'#'*) continue ;; esac
  cookies="cn_golden_state=$state"
  [ "$user" = 0 ] || cookies="$cookies; cn_golden_user=$user"
  [ "$cookie" = - ] || cookies="$cookies; cookie_notice_accepted=$cookie"
  curl -sS -A "$(agent "$agent")" -b "$cookies" "http://127.0.0.1:$PORT$path" \
    | python3 -I "$here/extract.py" > "$work/page.json"
  grep -q '"golden":{' "$work/page.json" || { echo "no golden on $state $path" >&2; exit 1; }
  printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$state" "$user" "$cookie" "$agent" "$path" "$(cat "$work/page.json")" >> "$out/pages.tsv"
done < "$here/requests.list"

# The settings screen in the classic interface, as the administrator and an editor.
: > "$out/admin.tsv"
for case in classic:administrator classic_set:administrator classic:editor; do
  state=${case%%:*}
  role=${case#*:}
  code=$(curl -sS -o "$work/admin.html" -w '%{http_code}' -b "cn_golden_state=$state; cn_golden_role=$role" \
    "http://127.0.0.1:$PORT/wp-admin/admin.php?page=cookie-notice")
  printf '%s\t%s\t%s\t%s\n' "$state" "$role" "$code" "$(python3 -I "$here/extract.py" admin < "$work/admin.html")" >> "$out/admin.tsv"
done
wc -l "$out/oracle.tsv" "$out/pages.tsv" "$out/states.tsv" "$out/admin.tsv"
