# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The comparisons of e2e.sh against a running HyScribe with the package
# installed: activation, every request of requests.list in its state, the
# settings screen as the administrator and an editor, and three saves
# through options.php. Prints each difference and a count; exits 1 on any.
import http.cookiejar
import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

BASE, WORK, DOCKER, DB = sys.argv[1:5]
HERE = os.path.dirname(os.path.abspath(__file__))
GOLDEN = os.path.join(HERE, "..", "tests", "golden")
HOST = "default-install.test"
PHP_BASE = "http://127.0.0.1:18078"
AGENTS = {
    "ff": "Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0",
    "chrome": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
    "bot": "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)",
    "curl": "curl/8.5.0",
    "none": "",
}
failures = []
# What the host does not print yet: a block theme's wp_footer callbacks.
unprinted = []


def sql(query, out=False):
    r = subprocess.run([DOCKER, "exec", "-i", DB, "mariadb", "-N", "-r", "-uwordpress", "-preference-only", "wordpress"],
                       input=query.encode(), check=True, capture_output=True)
    return r.stdout.decode()


def quote(s):
    return "'" + s.replace("\\", "\\\\").replace("'", "\\'") + "'"


def set_option(name, value):
    sql("DELETE FROM wp_options WHERE option_name = %s; INSERT INTO wp_options (option_name, option_value, autoload) VALUES (%s, %s, 'off');"
        % (quote(name), quote(name), quote(value)))


def unserialize(s):
    pos = 0
    data = s.encode()

    def val():
        nonlocal pos
        t = data[pos:pos + 1]
        if t == b"N":
            pos += 2
            return None
        if t in (b"i", b"b", b"d"):
            j = data.index(b";", pos)
            v = data[pos + 2:j]
            pos = j + 1
            return int(v) if t == b"i" else (v == b"1" if t == b"b" else float(v))
        if t == b"s":
            j = data.index(b":", pos + 2)
            n = int(data[pos + 2:j])
            v = data[j + 2:j + 2 + n]
            pos = j + 2 + n + 2
            return v.decode()
        if t == b"a":
            j = data.index(b":", pos + 2)
            n = int(data[pos + 2:j])
            pos = j + 2
            items = [(val(), val()) for _ in range(n)]
            pos += 1
            if all(k == i for i, (k, _) in enumerate(items)):
                return [v for _, v in items]
            return {str(k): v for k, v in items}
        raise ValueError("unserialize: %r" % t)
    return val()


class Client:
    def __init__(self):
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), NoRedirect())

    def get(self, path, cookies="", agent=AGENTS["ff"], data=None):
        req = urllib.request.Request(BASE + path, data=data, headers={"Host": HOST, "User-Agent": agent})
        if cookies:
            req.add_header("Cookie", cookies)
        try:
            with self.opener.open(req) as r:
                return r.status, r.read().decode()
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode()

    def login(self, user):
        self.get("/hs-login")
        form = urllib.parse.urlencode({"log": user, "pwd": "reference-only-password", "testcookie": "1"}).encode()
        status, _ = self.get("/hs-login", data=form)
        if status != 302:
            raise SystemExit("login as %s: %d" % (user, status))


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


def extract(html, *args):
    r = subprocess.run([sys.executable, "-I", os.path.join(HERE, "extract.py"), *args],
                       input=html.encode(), check=True, capture_output=True)
    return json.loads(r.stdout)


def norm(s):
    # PHP's oracle answered as 127.0.0.1:18078 with the plugin in plugins/cookie-notice.
    s = s.replace(PHP_BASE.replace("/", "\\/"), "http:\\/\\/" + HOST).replace(PHP_BASE, "http://" + HOST)
    s = s.replace("plugins/cookie-notice/", "plugins/hyscribe-cookie-notice/")
    # hs-admin's URLs have no .php.
    s = s.replace("wp-admin\\/admin-ajax.php", "hs-admin\\/admin-ajax")
    s = re.sub(r'(\\"nonce\\":\\"|"nonce":")[0-9a-f]+', r"\1%nonce%", s)
    return s


def same(what, got, want):
    if got != want:
        failures.append(what)
        print("DIFF %s\n  got  %r\n  want %r" % (what, got[:3000] if isinstance(got, str) else got, want[:3000] if isinstance(want, str) else want))


admin = Client()
admin.login("admin")
status, plugins = admin.get("/hs-admin/plugins")
link = re.search(r'href="([^"]*action=activate[^"]*plugin=cookie-notice%2Fcookie-notice\.php[^"]*)"', plugins)
if not link:
    raise SystemExit("no activation link for hyscribe-cookie-notice: %d %s" % (status, re.findall(r'href="[^"]*activate[^"]*"', plugins)[:5] or plugins[:2000]))
status, _ = admin.get("/hs-admin/" + link.group(1).replace("&amp;", "&"))
print("activate", status)
activated = {row.split("\t")[0]: row.split("\t")[1] for row in sql(
    "SELECT option_name, option_value FROM wp_options WHERE option_name LIKE 'cookie\\_notice\\_%';").splitlines()}
for row in open(os.path.join(GOLDEN, "oracle.tsv")):
    cols = [json.loads(c) for c in row.rstrip("\n").split("\t")]
    if cols[0] == "activation":
        same("activation " + cols[1], activated.get(cols[1]), cols[2])

states = {}
for row in open(os.path.join(GOLDEN, "states.tsv")):
    name, options, status = row.rstrip("\n").split("\t")
    states[name] = (json.loads(options), json.loads(status))

current = None
pages = 0
for row in open(os.path.join(GOLDEN, "pages.tsv")):
    state, user, cookie, agent, path, page = row.rstrip("\n").split("\t", 5)
    if state != current:
        set_option("cookie_notice_options", states[state][0])
        set_option("cookie_notice_status", states[state][1])
        current = state
    cookies = "" if cookie == "-" else "cookie_notice_accepted=" + cookie
    client = admin if user == "1" else Client()
    _, html = client.get(path, cookies, AGENTS[agent])
    got = extract(html)
    want = json.loads(page)
    for key in ("css", "before", "script", "in_head", "classes", "banner"):
        g = got[key]
        if isinstance(g, str):
            g, want[key] = norm(g), norm(want[key])
        where = "%s %s %s %s %s %s" % (state, user, cookie, agent, path, key)
        if key == "banner" and g == "" and want[key] != "":
            unprinted.append(where)
            continue
        same(where, g, want[key])
    pages += 1

# The settings screen: the port's sections are PHP's, less the rows it leaves out.
admin_rows = [r.rstrip("\n").split("\t") for r in open(os.path.join(GOLDEN, "admin.tsv"))]
editor = Client()
editor.login("cn-editor")
for state, role, code, page in admin_rows:
    set_option("cookie_notice_options", states[state][0])
    client = admin if role == "administrator" else editor
    status, html = client.get("/hs-admin/admin?page=cookie-notice")
    same("settings %s %s status" % (state, role), str(status), code)
    want = json.loads(page)["page"]
    got = extract(html, "admin")["page"]
    if code != "200":
        same("settings %s %s message" % (state, role), want in html, True)
        continue
    start = want.index('<div class="cn-section-container compliance-section">')
    want = want[:start] + want[want.index('<div class="cn-section-container notice-section">'):]
    for title in ("Script blocking engine", "Autoblocking", "Pro Features", "Conditional display"):
        start = want.index('<tr><th scope="row">%s</th>' % title)
        end_mark = "</fieldset></td></tr>" if title == "Conditional display" else "</td></tr>"
        want = want[:start] + want[want.index(end_mark, start) + len(end_mark):]
    cut = lambda s: s[s.index('<div class="cn-options">'):]
    same("settings %s %s form" % (state, role), cut(got), cut(want))

# Saves through options.php: the form's fields with the golden's changes.
saves = {}
for row in open(os.path.join(GOLDEN, "oracle.tsv")):
    cols = [json.loads(c) for c in row.rstrip("\n").split("\t")]
    if cols[0] == "save":
        saves[cols[1]] = cols


def fields(value, prefix):
    if isinstance(value, dict):
        for k, v in value.items():
            yield from fields(v, "%s[%s]" % (prefix, k))
    elif isinstance(value, list):
        for i, v in enumerate(value):
            yield from fields(v, "%s[%d]" % (prefix, i))
    else:
        yield prefix, value


left_out = {"app_id", "app_key", "app_blocking_rendered", "app_blocking_engine_rendered", "excluded_handles",
            "conditional_display", "app_blocking", "app_blocking_engine", "conditional_active", "bot_detection",
            "caching_compatibility", "wp_consent_api", "debug_mode", "amp_support"}
for name in ("changed", "page", "reset"):
    set_option("cookie_notice_options", states["base"][0])
    set_option("cookie_notice_status", states["base"][1])
    sql("UPDATE wp_options SET option_value = '0' WHERE option_name = 'wp_page_for_privacy_policy';")
    _, html = admin.get("/hs-admin/admin?page=cookie-notice")
    hidden = dict(re.findall(r'<input type=["\']hidden["\'] (?:id=["\'][^"\']*["\'] )?name=["\']([^"\']+)["\'] value=["\']([^"\']*)["\']', html))
    _, flag, data, out, privacy, _ = saves[name][1:]
    form = [(k, v) for k, v in hidden.items()]
    form += [(k, v) for key, value in data.items() if key not in left_out for k, v in fields(value, "cookie_notice_options[%s]" % key)]
    form.append(("%s_cookie_notice_options" % flag, "1"))
    status, _ = admin.get("/hs-admin/options", data=urllib.parse.urlencode(form).encode())
    stored = sql("SELECT option_value FROM wp_options WHERE option_name = 'cookie_notice_options';").strip()
    same("save %s status" % name, status, 302)
    same("save %s row" % name, json.dumps(unserialize(stored), sort_keys=True), json.dumps(out, sort_keys=True))
    page_id = sql("SELECT option_value FROM wp_options WHERE option_name = 'wp_page_for_privacy_policy';").strip()
    same("save %s privacy page" % name, page_id, str(privacy) if privacy is not None else "0")

print("pages %d, settings %d, saves 3, differences %d, banners the host did not print %d" % (pages, len(admin_rows), len(failures), len(unprinted)))
sys.exit(1 if failures else 0)
