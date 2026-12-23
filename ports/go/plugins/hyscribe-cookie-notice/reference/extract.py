# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Reads a page and prints, as one JSON object, what Cookie Notice adds to it:
# its stylesheet's tag, its script's tags and whether they sit in the head,
# the body's cookies-* classes, the banner, the test post's content from
# its first paragraph, and oracle.php's comment (decoded) when present; or,
# with `admin`, the settings screen's form.
# Used by golden.sh on PHP's pages and by e2e.sh on HyScribe's.
import base64
import json
import re
import sys

page = sys.stdin.read()
if sys.argv[1:] == ["admin"]:
    # The settings screen's form, nonces masked, or the error page's message.
    form = re.search(r'<form action="options(?:\.php)?" method="post">.*?</form>', page, re.S)
    die = re.search(r'<div class="wp-die-message">(.*?)</div>', page, re.S)
    text = form.group(0) if form else (die.group(1) if die else "")
    text = re.sub(r'(name="_wpnonce" value=")[0-9a-f]+', r"\1%nonce%", text)
    json.dump({"page": text}, sys.stdout, ensure_ascii=False, separators=(",", ":"))
    sys.exit(0)
head_end = page.find("</head>")


def find(pattern):
    m = re.search(pattern, page, re.S)
    return (m.group(0), m.start()) if m else ("", -1)


css, _ = find(r"<link rel='stylesheet' id='cookie-notice-front-css'[^>]*/>")
before, _ = find(r'<script id="cookie-notice-front-js-before">.*?</script>')
script, at = find(r'<script id="cookie-notice-front-js"[^>]*></script>')
body = re.search(r'<body class="([^"]*)"', page)
banner, _ = find(r"\n\t\t<!-- Cookie Compliance for WordPress \(formerly.*?<!-- / Cookie Compliance for WordPress plugin -->")
content, _ = find(r"<p>Before .*?(?=</div>)")
golden = re.search(r"<!--cngolden ([A-Za-z0-9+/=]+)-->", page)
out = {
    "css": css,
    "before": before,
    "script": script,
    "in_head": at >= 0 and at < head_end,
    "classes": [c for c in (body.group(1).split() if body else []) if c.startswith("cookies-")],
    "banner": banner,
    "content": content,
    "golden": json.loads(base64.b64decode(golden.group(1))) if golden else None,
}
json.dump(out, sys.stdout, ensure_ascii=False, separators=(",", ":"))
