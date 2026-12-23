#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the dynamic CSS, Google Fonts link and preload links PHP prints
# for each random case of css-cases.py into tests/golden/css-random.tsv.gz:
# fixture, case, URL, the facts the styles need as JSON (the page's calls,
# mods, CSS and filters) and those links, the facts and links escaped as
# golden.sh escapes them. Needs the oracle golden.sh left with KD_KEEP=1,
# curl, python3 and gzip:
#   reference/css-random.sh [default|ttd] [count] [seed]
# A case PHP answers with no facts (a fatal error of the theme's) is left
# out and counted.
set -euo pipefail
fixture=${1:-default}
here=$(cd "$(dirname "$0")" && pwd)
PORT="${HYSCRIBE_PHP_PORT:-8081}"
out="$here/../tests/golden/css-random.tsv.gz"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
rows="$work/rows.tsv"
if [ -f "$out" ]; then gzip -dc "$out" | awk -F'\t' -v f="$fixture" '$1 != f' > "$rows"; else : > "$rows"; fi
python3 -I "$here/css-cases.py" "${2:-400}" "${3:-1602}" > "$work/cases"
count=0 lost=0
while IFS=$'\t' read -r fx case url mods <&3; do
  [ "$fx" = "$fixture" ] || continue
  curl -g -sS -o "$work/page" -H "X-KD-Mods: $mods" \
    -H "X-HyScribe-Options: template=kadence&stylesheet=kadence" "http://127.0.0.1:$PORT$url"
  if python3 -I - "$work/page" "$fx" "$case" "$url" >> "$rows" <<'PY'
import json, re, sys
page = open(sys.argv[1], 'rb').read().decode('utf-8', 'surrogateescape')
mark = '<!--kadence-facts '
at = page.rfind(mark)
if at < 0:
    sys.exit(1)
facts = json.loads(page[at + len(mark):-3])
keep = {k: facts.get(k) for k in ('page', 'mods', 'css', 'filters')}
links = ''.join(re.findall(r"<link rel='stylesheet' id='kadence-fonts-gfonts-css'[^>]*>\n|<link rel=\"preload\" id=\"[^\"]*-preload\"[^>]*>\n", page[:at]))
esc = lambda s: s.replace('\\', '\\\\').replace('\t', '\\t').replace('\n', '\\n').replace('\r', '\\r')
row = sys.argv[2:5] + [json.dumps(keep, separators=(',', ':'), ensure_ascii=False), links]
sys.stdout.buffer.write(('\t'.join(esc(c) for c in row) + '\n').encode('utf-8', 'surrogateescape'))
PY
  then count=$((count + 1)); else lost=$((lost + 1)); fi
done 3< "$work/cases"
gzip -9n < "$rows" > "$out"
echo "$count cases of $fixture into tests/golden/css-random.tsv.gz, $lost without facts ($(wc -l < "$rows") in all)"
