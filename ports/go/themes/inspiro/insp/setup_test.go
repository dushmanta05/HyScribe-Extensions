// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import (
	"encoding/json"
	"slices"
	"testing"
)

// The features WordPress adds itself for what the theme does, and
// Inspiro's flag for the Elementor add-on, left out with its Elementor parts.
var coreFeatures = []string{"widgets-block-editor", "block-templates", "menus", "widgets", "editor-style", "wpzoom-elementor-header-footer"}

// TestSetupMatchesPHP compares what the theme hands WordPress on setup,
// widgets_init and template_redirect with PHP's, on each fixture's front page.
func TestSetupMatchesPHP(t *testing.T) {
	seen := map[string]bool{}
	for _, g := range goldens(t) {
		if seen[g.fixture] || g.url != "/" || g.variant != "default" {
			continue
		}
		seen[g.fixture] = true
		h := newFake(t, &g)
		Bind(h)
		OwnAction("after_setup_theme")
		OwnAction("widgets_init")
		OwnAction("template_redirect")
		f := g.facts

		features := map[string]json.RawMessage{}
		for k, v := range f.Features {
			features[k] = v
		}
		for name, args := range h.supports {
			php, ok := features[name]
			if !ok {
				t.Errorf("%s: PHP lacks the feature %s", g, name)
				continue
			}
			delete(features, name)
			if len(args) == 0 {
				// Core fills in the defaults of some.
				if string(php) != "true" && raw(php).K != Arr {
					t.Errorf("%s: %s is %s in PHP", g, name, php)
				}
				continue
			}
			want := raw(php).Get("0")
			if args[0].K == Arr && isList(args[0]) || want.K == Arr && isList(want) {
				if !Same(args[0], want) {
					t.Errorf("%s: %s %s, PHP %s", g, name, EncodeJSON(args[0]), EncodeJSON(want))
				}
				continue
			}
			for _, k := range keys(args[0]) {
				if !Same(args[0].Get(k), want.Get(k)) {
					t.Errorf("%s: %s[%s] %s, PHP %s", g, name, k, EncodeJSON(args[0].Get(k)), EncodeJSON(want.Get(k)))
				}
			}
		}
		for name := range features {
			if !slices.Contains(coreFeatures, name) {
				t.Errorf("%s: the theme does not add %s", g, name)
			}
		}

		menus := map[string]string{}
		for _, m := range h.menus {
			menus[m[0]] = m[1]
		}
		if len(menus) != len(f.Menus) {
			t.Errorf("%s: menus %v, PHP %v", g, menus, f.Menus)
		}
		for k, v := range f.Menus {
			if menus[k] != v {
				t.Errorf("%s: menu %s %q, PHP %q", g, k, menus[k], v)
			}
		}

		if len(h.sidebars) != len(f.Sidebars) {
			t.Fatalf("%s: %d sidebars, PHP %d", g, len(h.sidebars), len(f.Sidebars))
		}
		for i, s := range h.sidebars {
			b, _ := json.Marshal(f.Sidebars[i])
			want := raw(b)
			for _, k := range keys(s) {
				if !Same(s.Get(k), want.Get(k)) {
					t.Errorf("%s: sidebar %d %s %s, PHP %s", g, i, k, EncodeJSON(s.Get(k)), EncodeJSON(want.Get(k)))
				}
			}
		}

		sizes := raw(f.Sizes)
		for name, s := range h.sizes {
			want := sizes.Get(name)
			if !Same(s[0], want.Get("width")) || !Same(s[1], want.Get("height")) || Truthy(s[2]) != Truthy(want.Get("crop")) {
				t.Errorf("%s: size %s %v, PHP %s", g, name, s, EncodeJSON(want))
			}
		}
		if got, want := I(int64(h.width)), raw(f.Width); !Loose(got, want) {
			t.Errorf("%s: content width %d, PHP %s", g, h.width, EncodeJSON(want))
		}
		if !slices.Equal(h.editor, []string{"assets/css/minified/editor-style.min.css"}) {
			t.Errorf("%s: editor styles %q", g, h.editor)
		}
	}
	if len(seen) == 0 {
		t.Fatal("no front page golden")
	}
}

// TestAssetsMatchPHP compares the theme's styles and scripts with PHP's.
func TestAssetsMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("wp")
		OwnAction("wp_enqueue_scripts")
		OwnAction("wp_footer")
		root := raw(h.need("get", "get_template_directory_uri", nil)).String() + "/"
		theirs := 0
		for _, a := range g.facts.Assets {
			if a.Handle == "inspiro-google-fonts" {
				continue
			}
			theirs++
			mine, ok := h.assets[a.Handle]
			if !ok {
				t.Errorf("%s: the theme does not add %s %s", g, a.Kind, a.Handle)
				continue
			}
			if src, _ := a.Src.(string); root+mine.Src != src {
				t.Errorf("%s: %s from %s, PHP %s", g, a.Handle, mine.Src, src)
			}
			if mine.Script != (a.Kind == "script") || !slices.Equal(mine.Deps, a.Deps) || mine.Version != a.Ver {
				t.Errorf("%s: %s %+v, PHP %+v", g, a.Handle, mine, a)
			}
		}
		if len(h.assets) != theirs {
			t.Errorf("%s: the theme adds %d assets, PHP %d", g, len(h.assets), theirs)
		}
	}
}

func keys(v V) []string {
	if v.K != Arr {
		return nil
	}
	return v.A.Keys
}

// TestContentWidthMatchesPHP compares $content_width after template_redirect.
func TestContentWidthMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		h := newFake(t, &g)
		Bind(h)
		OwnAction("after_setup_theme")
		OwnAction("template_redirect")
		if want := raw(g.facts.Width); !Loose(I(int64(h.width)), want) {
			t.Errorf("%s: content width %d, PHP %s", g, h.width, EncodeJSON(want))
		}
	}
}
