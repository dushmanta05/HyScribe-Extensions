// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestCSSHelpersMatchPHP compares Kadence_CSS's helpers with PHP's answers
// in tests/golden/css-helpers.tsv.
func TestCSSHelpersMatchPHP(t *testing.T) {
	data, err := os.ReadFile("../tests/golden/css-helpers.tsv")
	if err != nil {
		t.Fatal(err)
	}
	helpers := map[string]func(a []V) V{
		"add_property": func(a []V) V {
			c := &CSS{}
			c.sel("a")
			c.prop(a[0].String(), a[1])
			return S(c.out())
		},
		"hex2rgb":              func(a []V) V { return S(hex2rgb(a[0])) },
		"render_shadow":        func(a []V) V { return renderShadow(a[0]) },
		"render_measure":       func(a []V) V { return renderMeasure(a[0]) },
		"render_size":          func(a []V) V { return renderSize(a[0]) },
		"render_half_size":     func(a []V) V { return renderHalfSize(a[0]) },
		"render_range":         func(a []V) V { return renderRange(a[0], a[1].String()) },
		"generate_clamp_value": func(a []V) V { return S(clampValue(a[0])) },
		"calculate_preferred_value_with_viewports": func(a []V) V { return S(preferredValue(a[0])) },
	}
	rows := 0
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		c := strings.Split(line, "\t")
		fn := helpers[c[0]]
		if fn == nil {
			t.Fatalf("%s: no helper", c[0])
		}
		args := raw(json.RawMessage(c[1]))
		got, want := fn(args.Values()), raw(json.RawMessage(c[2]))
		if !Same(got, want) {
			t.Errorf("%s %s: %s, PHP's %s", c[0], c[1], EncodeJSON(got), c[2])
		}
		rows++
	}
	if rows == 0 {
		t.Fatal("no cases")
	}
}

// unit is a fake over facts given here, for hooks no golden reaches.
func cssUnit(t *testing.T, page map[string]string, filters map[string]string, mods string) *fake {
	g := &golden{list: "unit", fixture: "none", variant: "none", url: "/", facts: facts{
		Page: map[string]json.RawMessage{}, Filters: map[string]json.RawMessage{}, Mods: json.RawMessage(mods)}}
	for k, v := range page {
		g.facts.Page[k] = json.RawMessage(v)
	}
	for k, v := range filters {
		g.facts.Filters[k] = json.RawMessage(v)
	}
	h := newFake(t, g)
	Bind(h)
	return h
}

func TestAsyncTag(t *testing.T) {
	cssUnit(t, nil, nil, "{}")
	for _, c := range [][3]string{
		{"kadence-navigation", "<script src='a.js' id='x'></script>\n", "<script src='a.js' id='x' async></script>\n"},
		{"kadence-navigation", "<script src='a.js' async></script>", "<script src='a.js' async></script>"},
		{"kadence-navigation", "<script async='async' src='a.js'></script>", "<script async='async' src='a.js'></script>"},
		{"kadence-navigation", "<script\tasync src='a.js'></script>", "<script\tasync src='a.js'></script>"},
		{"kadence-navigation", "<script src='a.js'>", "<script src='a.js'>"},
		{"jquery", "<script src='a.js'></script>", "<script src='a.js'></script>"},
	} {
		if got := OwnFilter("script_loader_tag", S(c[1]), S(c[0])).String(); got != c[2] {
			t.Errorf("%s %q: %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestResourceHints(t *testing.T) {
	for _, queued := range []string{"true", "false"} {
		cssUnit(t, map[string]string{`is wp_style_is ["kadence-fonts","queue"]`: queued}, nil, "{}")
		urls := List("https://s.w.org")
		got := OwnFilter("wp_resource_hints", urls, S("preconnect"))
		want := `["https://s.w.org"]`
		if queued == "true" {
			want = `["https://s.w.org",{"href":"https://fonts.gstatic.com","0":"crossorigin"}]`
		}
		if EncodeJSON(got) != want || urls.Len() != 1 {
			t.Errorf("queued %s: %s", queued, EncodeJSON(got))
		}
		if got := OwnFilter("wp_resource_hints", urls, S("dns-prefetch")); EncodeJSON(got) != `["https://s.w.org"]` {
			t.Errorf("dns-prefetch: %s", EncodeJSON(got))
		}
	}
}

func TestPrintStyles(t *testing.T) {
	page := map[string]string{"is is_rtl ": "false", `print wp_print_styles [["kadence-header","kadence-footer"]]`: `"LINKS"`}
	cssUnit(t, page, nil, `{"enable_preload":true}`)
	got := capture(func() { printStyles("kadence-header", "kadence-global", "nothing", "kadence-footer") })
	if got != "LINKS" {
		t.Errorf("print_styles: %q", got)
	}
	if got := capture(func() { printStyles("kadence-global") }); got != "" {
		t.Errorf("print_styles of a global stylesheet: %q", got)
	}
	cssUnit(t, page, nil, `{"enable_preload":false}`)
	if got := capture(func() { printStyles("kadence-header") }); got != "" {
		t.Errorf("print_styles without preloading: %q", got)
	}
}

// TestCSSFilesFilter checks the kadence_css_files filter's entries: a
// string is a file, an empty file is skipped and media defaults to all.
func TestCSSFilesFilter(t *testing.T) {
	cssUnit(t, map[string]string{"is is_rtl ": "false"},
		map[string]string{"kadence_css_files": `{"kadence-global":"other.css","kadence-header":{"file":""},` +
			`"mine":{"file":"mine.css","media":"print","global":true}}`}, `{}`)
	got := EncodeJSON(cssFiles())
	want := `{"kadence-global":{"global":false,"media":"all","file":"other.css"},"mine":{"global":true,"media":"print","file":"mine.css"}}`
	if got != want {
		t.Errorf("css files %s, want %s", got, want)
	}
}

// FuzzHex2rgb checks hex2rgb() answers three numbers of 0 to 255, or nothing for nothing.
func FuzzHex2rgb(f *testing.F) {
	for _, s := range []string{"", "#fff", "#2B6CB0", "transparent", "#zz0011", "#12345", "##abc"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := hex2rgb(S(s))
		if Empty(S(s)) {
			if got != "" {
				t.Fatalf("%q: %q", s, got)
			}
			return
		}
		parts := strings.Split(got, ", ")
		if len(parts) != 3 {
			t.Fatalf("%q: %q", s, got)
		}
		for _, p := range parts {
			if n := S(p); !n.IsNumeric() || n.Int() < 0 || n.Int() > 255 {
				t.Fatalf("%q: %q", s, got)
			}
		}
	})
}

// FuzzAsyncTag checks the async filter only ever inserts " async" once, before "></script>".
func FuzzAsyncTag(f *testing.F) {
	for _, s := range []string{"<script src='a.js'></script>", "<script async src='a.js'></script>", "", "></script>"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := asyncTag(S(s), S("kadence-navigation")).String()
		if got != s && strings.Replace(got, " async></script>", "></script>", 1) != s {
			t.Fatalf("%q: %q", s, got)
		}
		if again := asyncTag(S(got), S("kadence-navigation")).String(); got != s && again != got {
			t.Fatalf("%q: twice %q", s, again)
		}
	})
}
