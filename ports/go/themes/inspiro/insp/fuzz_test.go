// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import (
	"strings"
	"testing"
)

// mediaIn answers pieces of the content, in order, each a whole tag.
func FuzzMediaIn(f *testing.F) {
	for _, s := range []string{`<video src="a"></video>`, `<embed src="x" />`, `<iframe><iframe></iframe>`, `<audio`, `<video/>`, "<object\n/>"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		at := 0
		for _, m := range mediaIn(s, "audio", "video", "object", "embed", "iframe") {
			i := strings.Index(s[at:], m)
			if i < 0 || m[0] != '<' || !strings.HasSuffix(m, ">") {
				t.Fatalf("%q: %q is not a tag after %d", s, m, at)
			}
			at += i + len(m)
		}
	})
}

// The builders read any stored setting and keep only their components.
func FuzzBuilderLayout(f *testing.F) {
	for _, s := range []string{`{"desktop":{"left":["logo"]}}`, `{"desktop":{"bottom":{"center":["menu"]}}}`, `[]`, `"x"`, `{"mobile":[1,{"a":null}]}`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		Bind(newStub(Map("inspiro_header_builder_header_main_header_row", s, "inspiro_footer_builder_settings", s)))
		_ = headerLayout()
		data := footerLayout()
		for _, d := range devices {
			for _, r := range rows {
				for _, z := range zones {
					for _, id := range data.At(d, r, z).Values() {
						if id.K == Str && !footerIDs[id.S] {
							t.Fatalf("%q: %s keeps %q", s, d+" "+r+" "+z, id.S)
						}
					}
				}
			}
		}
	})
}

// sprintf never panics over any format.
func FuzzSprintf(f *testing.F) {
	for _, s := range []string{"%s", "%1$s %2$d", "%%", "%", "%9$s", "%d%"} {
		f.Add(s, "12px")
	}
	f.Fuzz(func(t *testing.T, format, arg string) {
		_ = sprintf(format, arg, arg)
	})
}

// The colour and class helpers answer only what they let through.
func FuzzSanitizers(f *testing.F) {
	for _, s := range []string{"#abc", "a%20b", "fff", "#12345g", "Ü"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if c := sanitizeHTMLClass(s); strings.Trim(c, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_") != "" {
			t.Fatalf("%q: class %q", s, c)
		}
		if c := hexColor(s); c != "" && c != s {
			t.Fatalf("%q: colour %q", s, c)
		}
		_ = hashHex(S(s))
		_ = rawurlencode(s)
		_ = autop(s)
	})
}
