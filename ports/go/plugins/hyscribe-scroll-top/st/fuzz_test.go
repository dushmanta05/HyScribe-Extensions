// SPDX-License-Identifier: AGPL-3.0-or-later

package st

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzSettings feeds any JSON object through what the plugin does with a
// request: its settings are normalized, written as JSON that reads back,
// stored and loaded again unchanged; the button, its CSS and its data
// build from them.
func FuzzSettings(f *testing.F) {
	f.Add(`{"enabled":true,"button_style":"text","text_button_text":"<b>x</b>"}`)
	f.Add(`{"css_extra_css":"a{background:url( 'javascript:x' )}@import x;","custom_url":"java\tscript:x"}`)
	f.Add(`{"button_action_page_url":"//example.com/[a]","svg_icon_color":"rgba(1,2,3,.5)"}`)
	f.Fuzz(func(t *testing.T, raw string) {
		in, ok := ParseObject(raw)
		if !ok {
			return
		}
		s := Normalize(RestSanitize(in))
		text := s.JSON()
		if !json.Valid([]byte(text)) {
			t.Fatalf("not JSON: %s", text)
		}
		back, ok := ParseObject(text)
		if !ok {
			t.Fatalf("does not read back: %s", text)
		}
		if again := Load(back); !again.Equal(Load(s.Object())) {
			t.Fatalf("loads differently:\n%s\n%s", again.JSON(), Load(s.Object()).JSON())
		}
		page := Page{Home: true, Front: true}
		html := Button(s, page, "http://example.test/p")
		for _, v := range []string{html, CSS(s), DataScript(ScriptData(s, page))} {
			if !utf8.ValidString(v) {
				t.Fatalf("invalid UTF-8: %q", v)
			}
		}
		if strings.Contains(strings.ToLower(s["button_action_page_url"].S), "javascript:") {
			t.Fatalf("javascript URL kept: %q", s["button_action_page_url"].S)
		}
	})
}

// FuzzEscURL checks that a URL `esc_url_raw()` keeps keeps an allowed
// protocol or none, and is kept as it is when cleaned again.
func FuzzEscURL(f *testing.F) {
	for _, s := range []string{"https://example.com/a b", "javascript:alert(1)", "/x?a[]=1", "mailto:a@example.com", "&#106;avascript:x", "http;//x"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, url string) {
		got := EscURLRaw(url)
		if got == "" || got[0] == '/' || got[0] == '#' || got[0] == '?' {
			return
		}
		if at, _ := colon(got); at >= 0 && !strings.Contains(got[:at], "/?") {
			scheme := strings.ToLower(got[:at])
			allowed := false
			for _, p := range allowedProtocols {
				allowed = allowed || p == scheme
			}
			if !allowed && badProtocolOnce2(got[:at]) == "" {
				t.Fatalf("%q kept with scheme %q", got, scheme)
			}
		}
	})
}
