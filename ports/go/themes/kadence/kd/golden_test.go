// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// leftOutIcon matches an icon this port does not ship, as PHP prints it.
var leftOutIcon = regexp.MustCompile(`(<span class="kadence-svg-iconset(?: svg-baseline)?">)<svg[^>]*class="kadence-svg-icon (?:` +
	strings.Join(leftOut, "|") + `)"[\s\S]*?</svg>(</span>)`)

// normalize is PHP's page with the icons this port leaves out printed as it prints them: empty.
func normalize(page string) string { return leftOutIcon.ReplaceAllString(page, "$1$2") }

// only limits a run to the golden lists named in KD_ONLY, by commas.
func only(g golden) bool {
	names := os.Getenv("KD_ONLY")
	return names == "" || strings.Contains(","+names+",", ","+g.list+",")
}

// TestPagesMatchPHP renders each golden page and matches PHP's.
func TestPagesMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("wp")
		var out string
		var err error
		if _, ok := templates[g.facts.Template]; ok || !partial {
			out, err = Render(g.facts.Template)
		} else {
			// The page's template is not in this tree: its header and footer
			// where they are here, the rest any text.
			out = h.hole("")
			for _, file := range []string{"header.php", "footer.php"} {
				if _, ok := templates[file]; ok {
					part, e := Render(file)
					out, err = out+part+h.hole(""), e
				}
			}
		}
		if err != nil {
			t.Errorf("%s: %v", g, err)
			continue
		}
		if page := normalize(g.page); !pattern(out, h.holes).MatchString(page) {
			t.Errorf("%s: the page differs: %s", g, firstMiss(out, page))
		}
	}
}

// TestCSSMatchesPHP compares the dynamic CSS the theme adds to kadence-global with PHP's.
func TestCSSMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("wp")
		OwnAction("wp_enqueue_scripts")
		got := strings.Join(h.inline["kadence-global"], "\n")
		want := strings.Join(g.facts.CSS, "\n")
		if got != want {
			t.Errorf("%s: the CSS differs: %s", g, firstMiss(got, want))
		}
	}
}

// TestBodyClassMatchesPHP runs the theme's body_class filter over core's classes.
func TestBodyClassMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		Bind(newFake(t, &g))
		OwnAction("wp")
		got := OwnFilter("body_class", List(g.facts.BodyCore...))
		if want := List(g.facts.Body...); !Same(got, want) {
			t.Errorf("%s: body classes %s, PHP's %s", g, EncodeJSON(got), EncodeJSON(want))
		}
	}
}
