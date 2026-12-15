# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The table checksums of a fixture dump, `table<TAB>rows<TAB>sha256`, so every
# golden names the fixture it ran on:
#   python3 -I checksums.py <dump.sql> > checksums-<name>.tsv
import hashlib
import re
import sys

tables = {}
with open(sys.argv[1], encoding="utf-8", errors="surrogateescape") as dump:
    for line in dump:
        found = re.match(r"INSERT INTO `([^`]+)`", line)
        if found:
            tables.setdefault(found.group(1), []).append(line)
for name in sorted(tables):
    digest = hashlib.sha256("".join(tables[name]).encode("utf-8", "surrogateescape")).hexdigest()
    print(f"{name}\t{len(tables[name])}\t{digest}")
