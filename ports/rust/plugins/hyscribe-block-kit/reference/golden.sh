#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Getwid 3.0.4 as PHP WordPress 7.2 runs it over HyScribe's default
# install fixture (Twenty Twenty-Five): for each page of pages/<name>.html
# (the post content), the lines of the whole page extract.awk keeps
# (tests/golden/<name>.lines, the same on a second view), with the page ids
# in tests/golden/ids.tsv; also the blog home (`home`) and a search
# (`search`), with a post holding a banner published. Before them, what
# Getwid makes of each option value of settings.list (settings.php into
# tests/golden/settings.tsv).
#
# The name sets how a page is viewed (site.php): *-rtl a right to left site,
# *-smooth* the smooth animation setting on (`-smooth-off`: `0`), *-width*
# a section width of 900 (`-width-odd`: `1e3`), *-disabled* the first
# block of the name disabled (`-disabled-false`: the setting `false`),
# *-admin* viewed by the administrator.
#
# Block stylesheets print as links, as site.php turns WordPress's inlining
# of small stylesheets off. The database is dumped first and loaded back
# after, and the plugin is removed, so the site is left as found.
#
# Needs HyScribe's php.sh up over a fresh db.sh up and the pinned archive
# at target/getwid.zip or GETWID_ZIP.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
db=${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}
port=${HYSCRIBE_PHP_PORT:-8081}
zip=${GETWID_ZIP:-$root/target/getwid.zip}
sha=7198fa4653d50503fdc49cd4c5a923be7a6d7ba7f3ffd9c7bd5d052283b72864
golden=$here/../tests/golden
work=$(mktemp -d)
dir=/tmp/hyscribe-getwid
content=/var/www/html/wp-content
sql="mariadb -uroot -preference-only wordpress"
cleanup() {
  docker exec "$db" sh -c "$sql < /tmp/hyscribe-getwid.sql && rm -f /tmp/hyscribe-getwid.sql" || true
  docker exec "$name" rm -rf "$dir" "$content/plugins/getwid" "$content/mu-plugins/hyscribe-site.php"
  rm -rf "$work"
}

echo "$sha  $zip" | sha256sum --check --status
docker exec "$db" sh -c "mariadb-dump -uroot -preference-only wordpress > /tmp/hyscribe-getwid.sql"
trap cleanup EXIT
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir"
docker cp "$here/activate.php" "$name:$dir/activate.php"
docker cp "$here/pages.php" "$name:$dir/pages.php"
docker cp "$here/pages" "$name:$dir/pages"
docker cp "$here/patterns" "$name:$dir/patterns"
docker cp "$here/settings.php" "$name:$dir/settings.php"
docker cp "$here/settings.list" "$name:$dir/settings.list"
docker cp "$work/getwid" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/getwid"
docker exec "$name" mkdir -p "$content/mu-plugins"
docker cp "$here/site.php" "$name:$content/mu-plugins/hyscribe-site.php"
docker exec -u www-data "$name" php "$dir/activate.php"
docker exec -u www-data "$name" php "$dir/settings.php" "$dir/settings.list" > "$golden/settings.tsv"
docker exec -u www-data "$name" php "$dir/pages.php" "$dir" > "$work/ids.tsv"
grep -v '^post	' "$work/ids.tsv" > "$golden/ids.tsv"

rm -f "$golden"/*.lines
tab=$(printf '\t')
{ cat "$golden/ids.tsv"; printf 'home\t\nsearch\t\n'; } |
while IFS="$tab" read -r page id; do
  case "$page" in
    home) query="" ;;
    search) query="s=nothing" ;;
    *) query="page_id=$id" ;;
  esac
  case "$page" in *-rtl) query="$query&hs_rtl=1" ;; esac
  case "$page" in *-smooth-off*) query="$query&hs_smooth=0" ;; *-smooth*) query="$query&hs_smooth=1" ;; esac
  case "$page" in *-width-odd*) query="$query&hs_width=1e3" ;; *-width*) query="$query&hs_width=900" ;; esac
  case "$page" in
    *-disabled*)
      block=${page%%-*}
      [ "$block" = slider ] && block=media-text-slider
      query="$query&hs_disabled=$block"
      case "$page" in *-disabled-false*) query="$query&hs_disabled_value=false" ;; esac
      ;;
  esac
  case "$page" in *-admin) query="$query&hs_admin=1" ;; esac
  for view in 1 2; do
    curl -fsS "http://127.0.0.1:$port/?$query" |
      awk -f "$here/extract.awk" |
      sed "s#http://127.0.0.1:$port#%site%#g" > "$work/$page.$view"
  done
  if ! cmp -s "$work/$page.1" "$work/$page.2"; then
    echo "$page: the second view differs" >&2
    diff "$work/$page.1" "$work/$page.2" >&2 || true
    exit 1
  fi
  mv "$work/$page.1" "$golden/$page.lines"
done
wc -l "$golden"/*.lines | tail -1
