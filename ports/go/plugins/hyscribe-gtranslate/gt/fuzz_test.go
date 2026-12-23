// SPDX-License-Identifier: AGPL-3.0-or-later

package gt

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzDecodeJSON: the option and the custom domains are parsed here. A
// parse never panics, refuses text that is not UTF-8, and what it accepts
// encodes to JSON that parses and encodes again unchanged. The first encoding
// may differ, as PHP's does: -0.0 encodes as -0, which decodes as the int 0.
func FuzzDecodeJSON(f *testing.F) {
	for _, seed := range []string{`{"a":[1,2.5,"x",null,true]}`, `"\ud83d\ude00"`, `[`, `{"es":"x.es"}`, `-0`, `-0.0`, `1e400`, ``} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, assoc := range []bool{true, false} {
			v, ok := DecodeJSON(s, assoc)
			if !ok {
				continue
			}
			if !utf8.ValidString(s) {
				t.Fatalf("accepted text that is not UTF-8: %q", s)
			}
			once, ok := EncodeJSON(v)
			if !ok {
				continue
			}
			again, ok := DecodeJSON(once, assoc)
			if !ok {
				t.Fatalf("%q encodes to %q, which does not parse", s, once)
			}
			twice, _ := EncodeJSON(again)
			third, _ := DecodeJSON(twice, assoc)
			if thrice, _ := EncodeJSON(third); thrice != twice {
				t.Fatalf("%q: %q then %q then %q", s, once, twice, thrice)
			}
		}
	})
}

// FuzzShortcodes: a menu item's text goes through the plugin's shortcodes.
// Nothing panics, and text with no `[` comes back unchanged.
func FuzzShortcodes(f *testing.F) {
	for _, seed := range []string{`[gtranslate]`, `[[gt-link lang="de"]]`, `a [gt-link lang=es label="\x3c"] b`, `[gtranslate /][/gtranslate]`, ` a='1' "b" c`} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		ParseShortcodeAtts(s)
		out := oracle(Value{}).DoShortcode(s)
		if !strings.Contains(s, "[") && out.HTML != s {
			t.Fatalf("%q became %q", s, out.HTML)
		}
	})
}

// FuzzEscHTML: escaped text holds no markup and no bare quote.
func FuzzEscHTML(f *testing.F) {
	for _, seed := range []string{`<b>"x"</b>`, `&amp;&#39;&#x110000;`, `&apos;`, "\xff"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := EscHTML(s)
		if strings.ContainsAny(out, `<>"'`) {
			t.Fatalf("%q escaped to %q", s, out)
		}
		if js := EscJS(s); strings.ContainsAny(js, "\r\n<>") {
			t.Fatalf("%q escaped for JavaScript to %q", s, js)
		}
	})
}
