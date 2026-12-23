// SPDX-License-Identifier: AGPL-3.0-or-later

package cn

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// plainHost answers without the host: what the fuzz targets need.
type plainHost struct{}

func (plainHost) KsesPost(s string) string     { return s }
func (plainHost) Kses(s, _ string) string      { return s }
func (plainHost) EscURL(s string) string       { return EscAttr(EscURLRaw(s)) }
func (plainHost) Permalink(id int64) string    { return "http://example.test/?p=" + IntV(id).String() }
func (plainHost) SanitizeText(s string) string { return Trim(s) }

// FuzzShortcodes parses the plugin's shortcodes in any text: nothing
// panics, text without them comes back as it was, and a shortcode found
// lies inside the text.
func FuzzShortcodes(f *testing.F) {
	for _, s := range []string{
		`See [cookies_policy_link title="the policy" link='/about/' class=y] [cookies_revoke]`,
		`[cookies_accepted]<b>x</b> [cookies_policy_link][/cookies_accepted]`,
		`[[cookies_revoke]] [cookies_revoke/] [cookies_revoke-x] [cookies_accepted`,
		`[cookies_revoke title="a\"b" 0 "c" 'd' e=f]`, "",
	} {
		f.Add(s)
	}
	o := Defaults()
	yes := "true"
	r := &Request{Accepted: &yes}
	f.Fuzz(func(t *testing.T, s string) {
		out := DoShortcode(s, o, r, plainHost{})
		if !strings.Contains(s, "[") && out != s {
			t.Fatalf("changed text without shortcodes: %q", out)
		}
		for from := 0; ; {
			m, ok := nextShortcode(s, from)
			if !ok {
				break
			}
			if m.start < from || m.end > len(s) || m.end <= m.start {
				t.Fatalf("match %d..%d outside %d..%d", m.start, m.end, from, len(s))
			}
			ParseAtts(m.attrs)
			from = m.end
		}
		HasShortcode(s, "cookies_revoke")
	})
}

// FuzzEntityDecode checks html_entity_decode()'s port keeps UTF-8 valid
// and never grows text, as every entity is longer than what it stands for.
func FuzzEntityDecode(f *testing.F) {
	for _, s := range []string{"&amp;lt; &eacute;&#65;&#x42;", "&#xD800;&#0;&#1114111;", "&lt&gt;", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := HTMLEntityDecode(s)
		if utf8.ValidString(s) && !utf8.ValidString(out) {
			t.Fatalf("decoded %q to invalid UTF-8 %q", s, out)
		}
		if len(out) > len(s) {
			t.Fatalf("decoded %q to longer %q", s, out)
		}
	})
}

// FuzzCrawler runs the bot detection over any user agent.
func FuzzCrawler(f *testing.F) {
	for _, s := range []string{"curl/8.5.0", "Mozilla/5.0 YandexSearch/1.0 Yandex", "\xff\xfe bot", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		IsCrawler(s)
	})
}

// FuzzOptions loads any stored row: the options always have every
// default key with a value of its type.
func FuzzOptions(f *testing.F) {
	for _, s := range []string{`{"refuse_opt":"yes","banner_size":"bar","hide_banner":true}`, `{"colors":"x","see_more_opt":[1]}`, `"x"`, `[]`, `null`} {
		f.Add(s)
	}
	defaults := RawDefaults()
	f.Fuzz(func(t *testing.T, s string) {
		stored, ok := DecodeJSON(s, true)
		o := Load(stored, ok)
		for i := 0; i < defaults.Len(); i++ {
			k, d := defaults.At(i)
			v, found := o.Get(k.String())
			if !found || v.K != d.K {
				t.Fatalf("%s: %v, default %v", k.String(), v, d)
			}
		}
		Display(o, &Request{Agent: s})
		Banner(o, &Request{}, Position(o, stored), plainHost{})
		ScriptArgs(o, "bottom", "", "")
	})
}

// FuzzSave validates any posted form: nothing panics, the row has valid
// choices and a custom link no script.
func FuzzSave(f *testing.F) {
	for _, s := range []string{
		`{"position":"LEFT","colors":{"bar_opacity":"49","text":"red"},"see_more":"1","see_more_opt":{"link_type":"custom","link":" javascript:x"}}`,
		`{"colors":"x","see_more_opt":"y","time":["a"],"css_class":"a  b a"}`, `{}`,
	} {
		f.Add(s)
	}
	base := Load(Value{}, false)
	f.Fuzz(func(t *testing.T, s string) {
		input, _ := DecodeJSON(s, true)
		if input.K != Arr {
			return
		}
		out, _ := Validate(input.A, SaveFlag, base, ArrV(base), Value{}, plainHost{})
		if p := Text(out, "position"); p != "top" && p != "bottom" {
			t.Fatalf("position %q", p)
		}
		if n := Intval(Sub(out, "colors", "bar_opacity")); n < 50 || n > 100 {
			t.Fatalf("opacity %d", n)
		}
		// PHP escapes the link only when it is the one used, a custom link.
		more := Get(out, "see_more_opt").A
		if link := Text(more, "link"); Text(more, "link_type") == "custom" && strings.HasPrefix(strings.ToLower(link), "javascript:") {
			t.Fatalf("link %q", link)
		}
	})
}

// FuzzEscURL checks esc_url_raw()'s port leaves no space or control byte.
func FuzzEscURL(f *testing.F) {
	for _, s := range []string{"https://example.com/p?a=1&b=2'x javascript:alert(1)", "javascript&#58;x", "//[::1]/a[b]", "a.php?x", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := EscURLRaw(s)
		for i := 0; i < len(out); i++ {
			if out[i] <= ' ' || out[i] == '"' || out[i] == '<' || out[i] == '>' {
				t.Fatalf("%q gave %q", s, out)
			}
		}
	})
}
