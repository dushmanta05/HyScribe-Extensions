// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// enqueueAll runs the theme's setup and its wp_enqueue_scripts actions over a golden's facts.
func enqueueAll(t *testing.T, g *golden) *fake {
	h := newFake(t, g)
	Bind(h)
	OwnAction("wp")
	OwnAction("wp_enqueue_scripts")
	return h
}

// TestAssetsMatchPHP compares the theme's stylesheets and scripts with
// what PHP registered: files, dependencies, versions, placement, which
// ones are printed and the localized data.
func TestAssetsMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := enqueueAll(t, &g)
		preloading := preloadingStyles()
		seen := map[string]bool{}
		for _, a := range g.facts.Assets {
			// The fonts stylesheet is printed, not registered; other components register the rest.
			if !inStrings(a.Handle, asyncScripts) && !cssFiles().Isset(a.Handle) && a.Handle != "kadence-ie11" {
				continue
			}
			seen[a.Kind+" "+a.Handle] = true
			got, ok := h.byKind[a.Kind+" "+a.Handle]
			if !ok {
				t.Errorf("%s: %s %s not registered", g, a.Kind, a.Handle)
				continue
			}
			var extra map[string]any
			_ = json.Unmarshal(a.Extra, &extra)
			placement := a.Args
			if a.Kind == "script" {
				placement = ""
				if extra["group"] == float64(1) {
					placement = "1"
				}
			}
			src, _ := a.Src.(string)
			if got.Script != (a.Kind == "script") || !strings.HasSuffix(src, "/themes/kadence/"+got.Src) ||
				!slices.Equal(got.Deps, a.Deps) || got.Version != a.Ver || got.Placement != placement {
				t.Errorf("%s: %s %s is %+v, PHP's %+v", g, a.Kind, a.Handle, got, a)
			}
			enqueued := slices.Contains(h.enqueuedKind, a.Kind+" "+a.Handle)
			if enqueued && !a.Done || a.Kind == "style" && !preloading && a.Done && !enqueued {
				t.Errorf("%s: %s %s enqueued %v, PHP printed it %v", g, a.Kind, a.Handle, enqueued, a.Done)
			}
			want, _ := extra["data"].(string)
			gotData := ""
			for k, v := range h.l10n {
				if handle, name, _ := strings.Cut(k, " "); handle == a.Handle {
					gotData = "var " + name + " = " + EncodeJSON(v) + ";"
				}
			}
			if gotData != want {
				t.Errorf("%s: %s data %q, PHP's %q", g, a.Handle, gotData, want)
			}
		}
		for handle := range h.byKind {
			if !seen[handle] {
				t.Errorf("%s: %s registered, PHP has no such handle", g, handle)
			}
		}
	}
}

var fontsLink = regexp.MustCompile(`<link rel='stylesheet' id='kadence-fonts-gfonts-css'[^>]*>\n`)

// TestFontsMatchPHP compares the Google Fonts stylesheet wp_head prints with PHP's.
func TestFontsMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		enqueueAll(t, &g)
		got := fontsLink.FindString(OwnAction("wp_head"))
		if want := fontsLink.FindString(g.page); got != want {
			t.Errorf("%s: fonts %q, PHP's %q", g, got, want)
		}
	}
}

// TestPreloadMatchesPHP compares the preload links wp_head prints with PHP's.
func TestPreloadMatchesPHP(t *testing.T) {
	links := regexp.MustCompile(`<link rel="preload" id="[^"]*-preload"[^>]*>\n`)
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		enqueueAll(t, &g)
		got := strings.Join(links.FindAllString(OwnAction("wp_head"), -1), "")
		if want := strings.Join(links.FindAllString(g.page, -1), ""); got != want {
			t.Errorf("%s: preload %q, PHP's %q", g, got, want)
		}
	}
}

// TestEditorPaletteMatchesPHP compares the editor-color-palette theme support with PHP's.
func TestEditorPaletteMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("after_setup_theme")
		want := raw(g.facts.Features["editor-color-palette"])
		got := NewArray()
		for _, v := range h.supports["editor-color-palette"] {
			got.Push(v)
		}
		if !Same(got, want) {
			t.Errorf("%s: editor-color-palette %s, PHP's %s", g, EncodeJSON(got), EncodeJSON(want))
		}
	}
}

// TestCSSRandomMatchesPHP compares the CSS and the fonts and preload links
// with PHP's for each random case of tests/golden/css-random.tsv.gz.
func TestCSSRandomMatchesPHP(t *testing.T) {
	file, err := os.Open("../tests/golden/css-random.tsv.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	z, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewScanner(z)
	lines.Buffer(nil, 1<<24)
	rows := 0
	for lines.Scan() {
		c := strings.Split(lines.Text(), "\t")
		g := golden{list: "css-random", fixture: c[0], variant: "case " + c[1], url: unescape(c[2]), page: unescape(c[4])}
		if err := json.Unmarshal([]byte(unescape(c[3])), &g.facts); err != nil {
			t.Fatalf("%s: %v", g, err)
		}
		rows++
		h := enqueueAll(t, &g)
		if got, want := strings.Join(h.inline["kadence-global"], "\n"), strings.Join(g.facts.CSS, "\n"); got != want {
			t.Errorf("%s: the CSS differs: %s", g, firstMiss(got, want))
		}
		if got := capture(preloadStyles) + capture(frontendGfonts); got != g.page {
			t.Errorf("%s: links %q, PHP's %q", g, got, g.page)
		}
	}
	if rows == 0 {
		t.Fatal("no random cases")
	}
}
