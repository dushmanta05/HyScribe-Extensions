// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

type stored struct {
	value    any
	autoload string
}

// fakeAdmin answers as PHP did over the recorded settings page cases, its
// options a store with update_option()'s and add_option()'s rules.
type fakeAdmin struct {
	base     string
	referer  string
	options  map[string]stored
	front    map[string]string
	pages    []PageItem
	nonceBad bool
	fn       map[string]string
	missing  map[string]bool
}

func jsonOf(v any) string {
	out, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(out)
}

func autoloadOf(a string) string {
	switch a {
	case "yes":
		return "on"
	case "no":
		return "off"
	}
	return "auto"
}

func (s *fakeAdmin) GetOption(name string) (any, bool) {
	o, ok := s.options[name]
	if !ok {
		return false, false
	}
	return DecodeJSON(jsonOf(o.value)), true
}

func (s *fakeAdmin) UpdateOption(name string, v any, autoload string) bool {
	old, ok := s.options[name]
	if !ok {
		return s.AddOption(name, v, autoload)
	}
	if jsonOf(old.value) == jsonOf(v) {
		return false
	}
	if autoload != "" {
		old.autoload = autoloadOf(autoload)
	}
	s.options[name] = stored{DecodeJSON(jsonOf(v)), old.autoload}
	return true
}

func (s *fakeAdmin) AddOption(name string, v any, autoload string) bool {
	if _, ok := s.options[name]; ok {
		return false
	}
	s.options[name] = stored{DecodeJSON(jsonOf(v)), autoloadOf(autoload)}
	return true
}

func (s *fakeAdmin) Option(name string) string { return s.front[name] }

func (s *fakeAdmin) AdminURL(path string) string { return s.base + "/wp-admin/" + path }

func (s *fakeAdmin) Nonce(string) string { return "%nonce%" }

func (s *fakeAdmin) CheckReferer(string) bool { return !s.nonceBad }

func (s *fakeAdmin) Can(string) bool { return true }

func (s *fakeAdmin) SettingsFields(string) string {
	return `<input type='hidden' name='option_page' value='bcn_options' /><input type="hidden" name="action" value="update" /><input type="hidden" id="_wpnonce" name="_wpnonce" value="%nonce%" /><input type="hidden" name="_wp_http_referer" value="` + s.referer + `" />`
}

func (s *fakeAdmin) call(name, arg string) string {
	if out, ok := s.fn[name+"\t"+arg]; ok {
		return out
	}
	s.missing[name+"("+arg+")"] = true
	return arg
}

func (s *fakeAdmin) EscURL(u string) string          { return s.call("fn-esc_url", u) }
func (s *fakeAdmin) Kses(html string) string         { return s.call("fn-kses-bcn", html) }
func (s *fakeAdmin) KsesPost(html string) string     { return s.call("fn-kses-post", html) }
func (s *fakeAdmin) SanitizeText(text string) string { return s.call("fn-sanitize_text_field", text) }
func (s *fakeAdmin) Pages() []PageItem               { return s.pages }
func (s *fakeAdmin) Dismissed(string) bool           { return false }

func (s *fakeAdmin) dump() string {
	names := make([]string, 0, len(s.options))
	for n := range s.options {
		names = append(names, n)
	}
	sort.Strings(names)
	o := NewOpts()
	for _, n := range names {
		o.Set(n, []any{s.options[n].value, s.options[n].autoload})
	}
	if len(names) == 0 {
		return "{}"
	}
	return jsonOf(o)
}

func loadStore(t *testing.T, raw string) map[string]stored {
	store := map[string]stored{}
	o, _ := DecodeJSON(raw).(*Opts)
	if o == nil {
		return store
	}
	for _, k := range o.Keys() {
		v, _ := o.Get(k)
		pair := v.([]any)
		store[k] = stored{pair[0], pair[1].(string)}
	}
	return store
}

// postOf is $_POST of the sent pairs, `a[b]` nested as PHP parses it.
func postOf(t *testing.T, raw string) *Opts {
	var pairs [][2]string
	if err := json.Unmarshal([]byte(raw), &pairs); err != nil {
		t.Fatal(err)
	}
	post := NewOpts()
	for _, p := range pairs {
		name, value := p[0], p[1]
		if i := strings.IndexByte(name, '['); i > 0 && strings.HasSuffix(name, "]") {
			outer, inner := name[:i], name[i+1:len(name)-1]
			v, _ := post.Get(outer)
			o, ok := v.(*Opts)
			if !ok {
				o = NewOpts()
				post.Set(outer, o)
			}
			o.Set(inner, value)
			continue
		}
		post.Set(name, value)
	}
	return post
}

var formAction = regexp.MustCompile(`<form action="(https?://[^"/]+)/wp-admin/`)

func runAdminGoldens(t *testing.T, rowsPath, fnPath string) {
	rows := readTSV(t, rowsPath)
	fn := readFn(t, fnPath)
	base := ""
	for _, row := range rows {
		if m := formAction.FindStringSubmatch(row[3]); m != nil {
			base = m[1]
			break
		}
	}
	missing := map[string]bool{}
	var s *fakeAdmin
	var req Request
	var a *Admin
	var die *Die
	checked, failed := 0, 0
	fail := func(format string, args ...any) {
		failed++
		if failed <= 8 {
			t.Errorf(format, args...)
		}
	}
	for _, row := range rows {
		name, step, kind, value := row[0], row[1], row[2], row[3]
		switch kind {
		case "pages":
			var pages [][]any
			if err := json.Unmarshal([]byte(value), &pages); err != nil {
				t.Fatal(err)
			}
			s = &fakeAdmin{base: base, fn: fn, missing: missing}
			for _, p := range pages {
				s.pages = append(s.pages, PageItem{Int(p[0]), Int(p[1]), Str(p[2])})
			}
		case "front":
			if err := json.Unmarshal([]byte(value), &s.front); err != nil {
				t.Fatal(err)
			}
		case "before":
			s.options = loadStore(t, value)
			req = Request{Query: map[string]string{}}
			s.nonceBad = false
			s.referer = "/wp-admin/options-general.php?page=breadcrumb-navxt"
		case "request":
			if q, ok := strings.CutPrefix(value, "GET "); ok {
				s.referer += "&#038;" + strings.ReplaceAll(q, "&", "&#038;")
				parsed, _ := url.ParseQuery(q)
				for k := range parsed {
					req.Query[k] = parsed.Get(k)
				}
			}
		case "post":
			req.Post = postOf(t, value)
			if v, _ := req.Post.Get("_wpnonce"); v == "bad" {
				s.nonceBad = true
			}
		case "status":
		case "out":
			checked++
			if value == "Sorry, you are not allowed to access this page." {
				continue // the host refuses the page to a user without the capability
			}
			a, die = NewAdmin(s, req)
			got := ""
			if die != nil {
				got = die.Message
			} else {
				got = "\t\t" + a.Notices() + a.Page()
			}
			if got != value {
				fail("%s step %s out\n got: %q\nwant: %q", name, step, cut(got, value), cut(value, got))
			}
		case "after":
			checked++
			want := jsonOf(DecodeJSON(value))
			if value == "{}" {
				want = "{}"
			}
			if got := s.dump(); got != want {
				fail("%s step %s options: %s", name, step, optionsDiff(got, want))
			}
		}
	}
	for call := range missing {
		t.Logf("no recorded answer for %.200s", call)
	}
	t.Logf("%s: %d checked, %d differ", filepath.Base(rowsPath), checked, failed)
	if failed > 0 {
		t.Fail()
	}
}

// optionsDiff names what differs between two dumps of the options.
func optionsDiff(got, want string) string {
	g, _ := DecodeJSON(got).(*Opts)
	w, _ := DecodeJSON(want).(*Opts)
	if g == nil || w == nil {
		return "got " + got + " want " + want
	}
	var out []string
	keys := append(append([]string{}, w.Keys()...), g.Keys()...)
	seen := map[string]bool{}
	for _, k := range keys {
		if seen[k] {
			continue
		}
		seen[k] = true
		gv, _ := g.Get(k)
		wv, _ := w.Get(k)
		if jsonOf(gv) == jsonOf(wv) {
			continue
		}
		gp, _ := gv.([]any)
		wp, _ := wv.([]any)
		if len(gp) == 2 && len(wp) == 2 {
			if gp[1] != wp[1] {
				out = append(out, k+" autoload "+Str(gp[1])+" want "+Str(wp[1]))
			}
			go_, _ := gp[0].(*Opts)
			wo, _ := wp[0].(*Opts)
			if go_ != nil && wo != nil {
				if strings.Join(go_.Keys(), ",") != strings.Join(wo.Keys(), ",") {
					out = append(out, k+" keys "+strings.Join(go_.Keys(), ",")+" want "+strings.Join(wo.Keys(), ","))
				}
				for _, kk := range wo.Keys() {
					a, _ := go_.Get(kk)
					b, _ := wo.Get(kk)
					if jsonOf(a) != jsonOf(b) {
						out = append(out, k+"."+kk+" "+jsonOf(a)+" want "+jsonOf(b))
					}
				}
				continue
			}
		}
		out = append(out, k+" "+jsonOf(gv)+" want "+jsonOf(wv))
	}
	return strings.Join(out, "\n")
}

// cut is a from where it first differs from b, for readable failures.
func cut(a, b string) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	start := max(0, i-80)
	return a[start:min(len(a), i+300)]
}

func TestAdminGoldensDefaultInstall(t *testing.T) {
	runAdminGoldens(t, filepath.Join(goldenDir, "admin-default.tsv"), filepath.Join(goldenDir, "fn-admin-default.tsv"))
}

func TestAdminGoldensThemeTestData(t *testing.T) {
	if _, err := os.Stat(filepath.Join(targetDir, "admin-ttd.tsv")); err != nil {
		t.Skip("the Theme Test Data admin goldens are not in target/bcn-golden: run reference/admin.sh ttd")
	}
	runAdminGoldens(t, filepath.Join(targetDir, "admin-ttd.tsv"), filepath.Join(targetDir, "fn-admin-ttd.tsv"))
}
