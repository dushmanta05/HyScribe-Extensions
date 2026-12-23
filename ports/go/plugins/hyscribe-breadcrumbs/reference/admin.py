# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Run by admin.sh: records the settings page cases of admin-cases.php against
# the PHP oracle at the base URL of its first argument, as rows of
# `case, step, kind, answer` on standard output. Kinds: `request` (method and
# query), `post` (the fields sent, as JSON pairs), `pages` (the published
# pages) and `front` (the front page options), before the first step, `before` and `after` (the plugin's options
# as stored), `status`, and `out`: what the plugin printed into the page,
# its notices and its page, from the end of the screen meta to the end of
# wpbody-content, or core's message of an error page. Nonces print as
# %nonce%. The answers of the functions the port asks the host, the oracle's
# `fn-` rows, go once each to the file of the second argument.
import html.parser
import json
import re
import sys
import urllib.error
import urllib.parse
import urllib.request

base = sys.argv[1]
page = '/wp-admin/options-general.php?page=breadcrumb-navxt'
fn = set()


def fetch(path, headers=None, data=None):
    req = urllib.request.Request(base + path, data=data, headers=headers or {})
    try:
        with urllib.request.urlopen(req, timeout=120) as r:
            status, body = r.status, r.read().decode('utf-8')
    except urllib.error.HTTPError as e:
        status, body = e.code, e.read().decode('utf-8')
    body, _, calls = body.partition('\n<!--bcn-fn-->\n')
    for line in calls.splitlines():
        if line.startswith(('fn-kses-bcn\t', 'fn-kses-post\t', 'fn-esc_url\t', 'fn-sanitize_text_field\t')):
            fn.add(mask(line))
    return status, body


def cell(s):
    return s.replace('\\', '\\\\').replace('\t', '\\t').replace('\n', '\\n').replace('\r', '\\r')


def mask(s):
    return re.sub(r'(_wpnonce(?:=|" value=")|property="nonce" content=")[0-9a-f]{10}', r'\1%nonce%', s)


def out(body):
    m = re.search(r'<div class="wp-die-message">(.*?)</div>', body, re.S)
    if m:
        return m.group(1)
    start = body.find('<div id="screen-meta-links">')
    start = body.find('\n\t\t\t\t</div>\n', start) + len('\n\t\t\t\t</div>\n')
    end = body.find('\n<div class="clear"></div></div><!-- wpbody-content -->')
    return body[start:end]


class Form(html.parser.HTMLParser):
    """The fields a browser sends of the form bcn_admin-options."""

    def __init__(self):
        super().__init__()
        self.inside = False
        self.fields = []
        self.textarea = None
        self.select = None

    def handle_startendtag(self, tag, attrs):
        self.handle_starttag(tag, attrs)

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if tag == 'form':
            self.inside = a.get('id') == 'bcn_admin-options'
        if not self.inside or 'disabled' in a:
            return
        name = a.get('name')
        if tag == 'input' and name:
            kind = a.get('type', 'text')
            if kind in ('checkbox', 'radio') and 'checked' not in a:
                return
            if kind == 'submit' and name != 'bcn_admin_options':
                return
            self.fields.append([name, a.get('value', 'on' if kind in ('checkbox', 'radio') else '')])
        elif tag == 'textarea' and name:
            self.textarea = [name, '']
            self.fields.append(self.textarea)
        elif tag == 'select' and name:
            self.select = [name, None, None]
        elif tag == 'option' and self.select is not None:
            if self.select[2] is None:
                self.select[2] = a.get('value', '')
            if 'selected' in a:
                self.select[1] = a.get('value', '')

    def handle_endtag(self, tag):
        if tag == 'form':
            self.inside = False
        elif tag == 'textarea':
            self.textarea = None
        elif tag == 'select' and self.select is not None:
            value = self.select[1] if self.select[1] is not None else self.select[2]
            self.fields.append([self.select[0], value or ''])
            self.select = None

    def handle_data(self, data):
        if self.textarea is not None:
            self.textarea[1] += data


editor = fetch('/', {'X-Bcn-Editor': 'add'})[1].strip()
users = {'admin': '1', 'editor': editor}
cases = json.loads(fetch('/', {'X-Bcn-Cases': '1'})[1])
# The administrator gains bcn_manage_options on an admin page's admin_init.
fetch('/wp-admin/index.php', {'X-Bcn-User': '1'})
rows = []
for name, case in cases.items():
    fetch('/', {'X-Bcn-Seed': name})
    site = {'X-Bcn-Site': case['site']} if case.get('site') else {}
    emit = lambda step, kind, value: rows.append('\t'.join([name, str(step), kind, cell(value)]))
    emit(0, 'pages', fetch('/', {'X-Bcn-Pages': '1', **site})[1])
    emit(0, 'front', fetch('/', {'X-Bcn-Front': '1', **site})[1])
    last = ''
    for i, step in enumerate(case['steps'], 1):
        user = users[step.get('user', 'admin')]
        headers = {'X-Bcn-User': user, **site}
        nonce = lambda m: fetch('/', {'X-Bcn-User': user, 'X-Bcn-Nonce': m.group(1)})[1]
        emit(i, 'before', fetch('/', {'X-Bcn-Options': '1'})[1])
        data = None
        path = page
        if step['do'] == 'view':
            emit(i, 'request', 'GET')
        elif step['do'] == 'get':
            path += '&' + re.sub(r'%nonce:([a-z_-]+)%', nonce, step['query'])
            emit(i, 'request', 'GET ' + mask(path[len(page) + 1:]))
        else:
            if step['do'] == 'submit':
                form = Form()
                form.feed(last)
                fields = form.fields
                for key, value in (step.get('changes') or {}).items():
                    if key.startswith('+'):
                        fields.append([key[1:], value])
                    elif value is None:
                        fields = [f for f in fields if f[0] != key]
                    else:
                        fields = [[f[0], value if f[0] == key else f[1]] for f in fields]
                if 'nonce' in step:
                    fields = [[f[0], step['nonce'] if f[0] == '_wpnonce' else f[1]] for f in fields]
            else:
                fields = [[k, re.sub(r'%nonce:([a-z_-]+)%', nonce, v)] for k, v in step['post'].items()]
            emit(i, 'request', 'POST')
            shown = [[k, '%nonce%' if k == '_wpnonce' and re.fullmatch('[0-9a-f]{10}', v) else v] for k, v in fields]
            emit(i, 'post', json.dumps(shown, ensure_ascii=False))
            data = urllib.parse.urlencode([tuple(f) for f in fields]).encode()
            headers['Content-Type'] = 'application/x-www-form-urlencoded'
        status, body = fetch(path, headers, data)
        if step['do'] == 'view':
            last = body
        emit(i, 'status', str(status))
        emit(i, 'out', mask(out(body)))
        emit(i, 'after', fetch('/', {'X-Bcn-Options': '1'})[1])
fetch('/', {'X-Bcn-Editor': 'delete'})
print('\n'.join(rows))
with open(sys.argv[2], 'w') as f:
    f.write(''.join(line + '\n' for line in sorted(fn)))
