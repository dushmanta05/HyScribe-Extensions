#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# End to end: installs the package into a HyScribe release over a fresh
# default install fixture, activates it as the administrator, adds the test
# post of post.sql and an editor, then e2e.py replays requests.list in each
# state and compares the pages, the settings screen and its saves with the
# PHP golden. Needs db.sh up from HYSCRIBE_SRC's reference/default-install
# (fresh), curl, unzip and python3:
#   HYSCRIBE_BIN=<hyscribe> HYSCRIBE_SRC=<HyScribe checkout> reference/e2e.sh <package.hyx>
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hyx=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
DOCKER="${DOCKER:-docker}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
DB_PORT="${HYSCRIBE_DB_PORT:-3307}"
PORT="${HS_PORT:-18278}"
work=$(mktemp -d)
site="$work/site"
mkdir -p "$site"
cp "$HYSCRIBE_BIN" "$site/hyscribe"
key() { head -c 48 /dev/urandom | base64 | tr -d '/+=\n'; }
{
  printf 'DB_HOST=127.0.0.1\nDB_PORT=%s\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n' "$DB_PORT"
  printf 'PORT=%s\nMODE=primary\nPAGE_CACHE=off\nOBJECT_CACHE=off\n' "$PORT"
  for k in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=%s\n' "$k" "$(key)"
  done
} > "$site/.env"
chmod 600 "$site/.env"
sql() { "$DOCKER" exec -i "$DB" mariadb -uwordpress -preference-only wordpress; }
pid=
cleanup() {
  [ -z "$pid" ] || kill "$pid" 2>/dev/null || true
  [ -z "${HS_LOG:-}" ] || cp "$work/server.log" "$HS_LOG"
  sql < "$here/post-delete.sql" || true
  echo "DELETE u, m FROM wp_users u LEFT JOIN wp_usermeta m ON m.user_id = u.ID WHERE u.user_login = 'cn-editor';" | sql || true
  rm -rf "$work"
}
trap cleanup EXIT
(cd "$site" && ./hyscribe plugin install --unsigned "$hyx")
(cd "$site" && exec ./hyscribe > "$work/server.log" 2>&1) &
pid=$!
for _ in $(seq 60); do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep 1; done
sql < "$here/post.sql"
# An editor with the administrator's password.
sql <<'SQL'
INSERT INTO wp_users (user_login, user_pass, user_nicename, user_email, user_registered, display_name)
  SELECT 'cn-editor', user_pass, 'cn-editor', 'cn-editor@example.test', user_registered, 'cn-editor' FROM wp_users WHERE ID = 1;
INSERT INTO wp_usermeta (user_id, meta_key, meta_value)
  SELECT ID, 'wp_capabilities', 'a:1:{s:6:"editor";b:1;}' FROM wp_users WHERE user_login = 'cn-editor';
INSERT INTO wp_usermeta (user_id, meta_key, meta_value)
  SELECT ID, 'wp_user_level', '7' FROM wp_users WHERE user_login = 'cn-editor';
SQL
python3 -I "$here/e2e.py" "http://127.0.0.1:$PORT" "$work" "$DOCKER" "$DB"
