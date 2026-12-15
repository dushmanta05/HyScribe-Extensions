#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Action Scheduler 4.1.0, as WooCommerce 11.3.2 bundles it, into
# action-scheduler's tests/golden/: each sequence of sequences.list run by
# sequences.php in HyScribe's PHP oracle (WordPress 7.2,
# reference/default-install/php.sh up over a fresh `db.sh up 7.2`,
# HYSCRIBE_PHP_CONTAINER naming it) into sequences.tsv, each run a second time
# with PHP's own statements to check the port's forms write the same rows,
# then cron.php's next run dates into cron.tsv. With HYSCRIBE_DB_ENGINE=mysql
# the sequences go to sequences-mysql.tsv. WC_ZIP=<file> reads the archive
# from there. It changes the database: take it down after.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../../.." && pwd)
name="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
suffix=; [ "${HYSCRIBE_DB_ENGINE:-mariadb}" = mysql ] && suffix=-mysql
sha=fc14c4f29b37ce23074bddd243784dcffdd4f991cfe87c24c2a5ff3278881455
zip="${WC_ZIP:-$root/target/original/woocommerce.11.3.2.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
work=$(mktemp -d)
trap 'docker exec "$name" rm -rf /tmp/action-scheduler /tmp/scheduler; rm -rf "$work"' EXIT
unzip -q -d "$work" "$zip" 'woocommerce/packages/action-scheduler/*'
# Through tar: `docker cp` fails on a rootless daemon beside read-only mounts.
tar -C "$work/woocommerce/packages" -cf - action-scheduler | docker exec -i "$name" tar -C /tmp -xf -
tar -C "$here" -cf - sequences.php sequences.list cron.php cron.list | docker exec -i "$name" sh -c 'mkdir -p /tmp/scheduler && tar -C /tmp/scheduler -xf -'
docker exec "$name" chown -R www-data: /tmp/action-scheduler /tmp/scheduler
golden="$here/../../crates/action-scheduler/tests/golden"
out="$golden/sequences$suffix.tsv"
: > "$out"
for sequence in $(grep -v '^#' "$here/sequences.list" | cut -f1 | uniq); do
  echo "sequence	$sequence" >> "$out"
  docker exec -u www-data "$name" php /tmp/scheduler/sequences.php "$sequence" > "$work/ported"
  docker exec -u www-data "$name" php /tmp/scheduler/sequences.php "$sequence" plain > "$work/plain"
  grep '^table' "$work/plain" > "$work/rows-plain" || true
  grep '^table' "$work/ported" > "$work/rows-ported" || true
  cmp -s "$work/rows-plain" "$work/rows-ported" \
    || { echo "$sequence: the port's statements write other rows than PHP's" >&2; exit 1; }
  cat "$work/ported" >> "$out"
done
echo "sequences$suffix.tsv: $(wc -l < "$out") lines"
docker exec -u www-data "$name" php /tmp/scheduler/cron.php > "$golden/cron.tsv"
echo "cron.tsv: $(wc -l < "$golden/cron.tsv") lines"
