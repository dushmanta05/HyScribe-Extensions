// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import (
	"os"
	"sort"
	"strings"
	"testing"
)

// only limits a run to the golden lists named in INSP_ONLY, by commas.
func only(g golden) bool {
	names := os.Getenv("INSP_ONLY")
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
		if page := g.page; !pattern(out, h.holes).MatchString(page) {
			t.Errorf("%s: the page differs: %s", g, firstMiss(out, page))
			if dir := os.Getenv("INSP_DUMP"); dir != "" {
				name := strings.NewReplacer("/", "_", "?", "_", "=", "_", "&", "_").Replace(g.fixture + "-" + g.variant + "-" + g.url)
				os.WriteFile(dir+"/"+name+".port", []byte(strings.ReplaceAll(out, "\x00", "|")), 0o644)
				os.WriteFile(dir+"/"+name+".php", []byte(page), 0o644)
			}
		}
	}
}

// TestCSSMatchesPHP compares the dynamic CSS the theme adds to inspiro-style with PHP's.
func TestCSSMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("wp")
		OwnAction("wp_enqueue_scripts")
		got := strings.Join(h.inline["inspiro-style"], "\n")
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

// TestHeadMatchesPHP runs the theme's own wp_head callbacks: what they print
// is in PHP's head, in that order, and the fonts link is PHP's.
func TestHeadMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		Bind(newFake(t, &g))
		OwnAction("wp")
		at := 0
		var head []Hook
		for _, hook := range Hooks {
			if hook.Name == "wp_head" {
				head = append(head, hook)
			}
		}
		sort.SliceStable(head, func(i, j int) bool { return head[i].Priority < head[j].Priority })
		for _, hook := range head {
			out := hook.Fn(nil).String()
			if out == "" {
				continue
			}
			found := strings.Index(g.facts.Head[at:], out)
			if found < 0 {
				t.Errorf("%s: wp_head callback at %d: %s", g, hook.Priority, firstMiss(out, g.facts.Head[at:]))
				break
			}
			at += found + len(out)
		}
		if got := fontsURL(); got != g.facts.Fonts {
			t.Errorf("%s: fonts URL %q, PHP's %q", g, got, g.facts.Fonts)
		}
	}
}
