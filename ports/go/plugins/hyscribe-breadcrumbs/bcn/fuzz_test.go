// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

// stubSite answers every call with its input, so a fuzzed template meets
// only the port's own parsing.
type stubSite struct{}

func (stubSite) Option(string) string                     { return "" }
func (stubSite) Is(string) bool                           { return false }
func (stubSite) QueryVar(string) string                   { return "" }
func (stubSite) Queried() Queried                         { return Queried{} }
func (stubSite) CurrentPost() *Post                       { return nil }
func (stubSite) Post(int64) *Post                         { return nil }
func (stubSite) Permalink(int64) string                   { return "" }
func (stubSite) Terms(int64, string) []Term               { return nil }
func (stubSite) Term(int64, string) *Term                 { return nil }
func (stubSite) TermLink(int64, string) string            { return "" }
func (stubSite) AuthorMeta(string, int64) string          { return "" }
func (stubSite) AuthorLink(int64) string                  { return "" }
func (stubSite) SearchLink(string) string                 { return "" }
func (stubSite) HomeURL() string                          { return "http://example.org" }
func (stubSite) Kses(html string) string                  { return html }
func (stubSite) KsesPost(html string) string              { return html }
func (stubSite) EscURL(url string) string                 { return url }
func (stubSite) StripAllTags(text string) string          { return text }
func (stubSite) Filter(_ string, value any, _ ...any) any { return value }

func FuzzTemplate(f *testing.F) {
	f.Add(DefaultTemplate, "Title", "http://example.org/a", true)
	f.Add(`<span class="%type%">%htitle% %ftitle% %fhtitle%</span>`, "a<b>c</b>", "", false)
	f.Add("%link%%title%%position%bcn-aria-current", `"'&`, "x", true)
	f.Fuzz(func(t *testing.T, template, title, url string, linked bool) {
		trail := NewTrail(stubSite{}, DefaultOpts(Settings(0, 0)))
		b := trail.newBreadcrumb(title, template, []string{"post", "current-item"}, url, int64(7), linked)
		out := trail.assemble(b, linked, 3, true)
		// An unlinked crumb takes the default unlinked template, and an
		// empty template ('' == NULL) the default one.
		plain := !strings.Contains(template, "%") && !strings.Contains(template, "bcn-aria-current")
		if linked && url != "" && template != "" && plain && out != template {
			t.Fatalf("a template without tags changed: %q to %q", template, out)
		}
		if ld := trail.assembleJSONLD(b, 3); utf8.ValidString(title+url) && !json.Valid([]byte(ld)) {
			t.Fatalf("JSON-LD of %q is not JSON: %s", title, ld)
		}
	})
}

func FuzzDecodeJSON(f *testing.F) {
	f.Add(`{"a":1,"b":[true,null,"x"],"c":{"d":1.5}}`)
	f.Add(`[]`)
	f.Add(`{"bhome_display":false,"Hhome_template":"<a>"}`)
	f.Fuzz(func(t *testing.T, raw string) {
		o, ok := DecodeJSON(raw).(*Opts)
		if !ok {
			return
		}
		once, err := json.Marshal(o)
		if err != nil {
			t.Fatal(err)
		}
		again, _ := json.Marshal(DecodeJSON(string(once)))
		if string(once) != string(again) {
			t.Fatalf("round trip of %q: %s then %s", raw, once, again)
		}
	})
}

func FuzzBlockAttrs(f *testing.F) {
	f.Add(`{"format":"list","pretext":"<b>x</b>","style":{"color":{"text":"#f00"}},"align":"wide"}`)
	f.Add(`{"link":"no","hideonHome":1,"className":"a b"}`)
	f.Fuzz(func(t *testing.T, raw string) {
		a := ParseBlockAttrs(raw)
		if !formats[a.Format] {
			t.Fatalf("format %q from %q", a.Format, raw)
		}
		attrs := a.wrapperAttributes([]Pair{{"class", "breadcrumbs"}})
		if strings.ContainsAny(attrs, "<>") {
			t.Fatalf("wrapper attributes of %q hold markup: %s", raw, attrs)
		}
	})
}

func FuzzEscAttr(f *testing.F) {
	f.Add(`a"b'c<d>&amp;&#39;&#x27;&bogus;`)
	f.Fuzz(func(t *testing.T, s string) {
		if out := EscAttr(s); strings.ContainsAny(out, `<>"'`) {
			t.Fatalf("EscAttr(%q) = %q", s, out)
		}
		if out := EscTextarea(s); strings.ContainsAny(out, `<>"`) {
			t.Fatalf("EscTextarea(%q) = %q", s, out)
		}
	})
}

func FuzzAddQueryArg(f *testing.F) {
	f.Add("bcn_admin_undo", "true", "http://example.org/wp-admin/options-general.php?page=breadcrumb-navxt#x")
	f.Fuzz(func(t *testing.T, key, value, url string) {
		_ = AddQueryArg(key, value, url)
	})
}

func FuzzSlashes(f *testing.F) {
	f.Add(`a\b'c"d` + "\x00")
	f.Fuzz(func(t *testing.T, s string) {
		if got := stripslashes(addslashes(s)); got != s {
			t.Fatalf("stripslashes(addslashes(%q)) = %q", s, got)
		}
	})
}

func FuzzVersionCompare(f *testing.F) {
	f.Add("7.5.2", "7.5.2-rc1")
	f.Add("1.0pl1", "1.0.0")
	f.Fuzz(func(t *testing.T, a, b string) {
		if x, y := VersionCompare(a, b), VersionCompare(b, a); x != -y {
			t.Fatalf("VersionCompare(%q, %q) = %d but reversed %d", a, b, x, y)
		}
	})
}
