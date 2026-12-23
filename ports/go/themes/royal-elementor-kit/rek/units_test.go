// SPDX-License-Identifier: AGPL-3.0-or-later

package rek

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

func rows(t *testing.T, file string) [][]string {
	f, err := os.Open("../tests/golden/" + file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var all [][]string
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		all = append(all, strings.Split(lines.Text(), "\t"))
	}
	return all
}

func unhex(t *testing.T, s string) string {
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestEscHTMLMatchesPHP(t *testing.T) {
	all := rows(t, "esc.tsv")
	if len(all) < 25 {
		t.Fatalf("only %d rows", len(all))
	}
	for _, r := range all {
		in := unhex(t, r[0])
		if got, want := EscHTML(in), unhex(t, r[1]); got != want {
			t.Errorf("esc_html(%q) = %q, PHP %q", in, got, want)
		}
		if got, want := EscHTML(in), unhex(t, r[2]); got != want {
			t.Errorf("esc_attr(%q) = %q, PHP %q", in, got, want)
		}
	}
}

// The option is added once, with the request's time, as PHP adds it.
func TestActivation(t *testing.T) {
	h := newFake(t, &facts{})
	if err := Activation(h); err != nil {
		t.Fatal(err)
	}
	if got := h.added[ActivationOption]; got != I(1766491200) {
		t.Fatalf("added %v", got)
	}
	if err := Activation(h); err != nil || len(h.added) != 1 {
		t.Fatalf("added again: %v %v", h.added, err)
	}
	kept := newFake(t, &facts{Activation: true})
	if err := Activation(kept); err != nil || len(kept.added) != 0 {
		t.Fatalf("an existing option was written: %v %v", kept.added, err)
	}
}

// A child theme's footer stops: the host gives its name but not its Author.
func TestChildThemeFooter(t *testing.T) {
	f := &facts{}
	f.Theme.Name, f.Theme.Stylesheet = "Kit Child", "kit-child"
	_, err := Render(newFake(t, f), "footer.php")
	if !errors.Is(err, errChildAuthor) || !strings.HasPrefix(err.Error(), "wp_get_theme: ") {
		t.Fatalf("got %v", err)
	}
}

// A host that does not serve wp_get_theme() gets the parent theme's credit
// when the stylesheet option names it, and a child theme's footer still stops.
func TestThemeFallback(t *testing.T) {
	f := &facts{}
	f.Theme.Stylesheet = Slug
	h := newFake(t, f)
	h.refused["wp_get_theme"] = true
	out, err := Render(h, "footer.php")
	if err != nil || !strings.Contains(out, "\t\t\t\t\tRoyal Elementor Kit Theme by <a href=\"https://royal-elementor-addons.com/\">"+AuthorLink+".</a>\t\t\t\t</div>") {
		t.Fatalf("%q %v", out, err)
	}
	f.Theme.Stylesheet = "kit-child"
	if _, err := Render(h, "footer.php"); !errors.Is(err, errChildAuthor) {
		t.Fatalf("child theme: %v", err)
	}
}

func TestRenderFiles(t *testing.T) {
	if _, err := Render(newFake(t, &facts{}), "archive.php"); err == nil {
		t.Fatal("an unknown file rendered")
	}
	if out, err := Render(newFake(t, &facts{}), "sidebar.php"); out != "" || err != nil {
		t.Fatalf("sidebar.php: %q %v", out, err)
	}
	if len(Files) != 8 {
		t.Fatalf("%d files", len(Files))
	}
}

// On a singular page whose comments_template() names no file, the area stays empty.
func TestCommentsAreaWithoutFile(t *testing.T) {
	f := &facts{Open: true, Number: json.RawMessage(`"0"`)}
	p := &page{h: newFake(t, f)}
	p.commentsArea()
	if got := p.b.String(); got != `<div class="comments-area" id="comments"></div>` || p.err != nil {
		t.Fatalf("%q %v", got, p.err)
	}
}

func TestSprintf(t *testing.T) {
	cases := [][]string{
		{"%s Previous", "<b>", "<b> Previous"},
		{"%1$s found for %2$s", "a", "b", "a found for b"},
		{"%2$s then %1$s", "a", "b", "b then a"},
		{"%d results", "1,234", "1 results"},
		{"100%% %s", "x", "100% x"},
		{"%x %s", "y", "%x y"},
		{"%s %s", "only", "only "},
		{"end %", "end %"},
		{"%3$s", "a", ""},
	}
	for _, c := range cases {
		format, want, args := c[0], c[len(c)-1], c[1:len(c)-1]
		if got := sprintf(format, args...); got != want {
			t.Errorf("sprintf(%q, %q) = %q, want %q", format, args, got, want)
		}
	}
}

func TestPHPConversions(t *testing.T) {
	cases := []struct {
		v      Value
		s      string
		truthy bool
		n      int64
	}{
		{Value{}, "", false, 0},
		{B(true), "1", true, 1},
		{B(false), "", false, 0},
		{I(0), "0", false, 0},
		{I(-3), "-3", true, -3},
		{Value{Kind: Float, F: 1.5}, "1.5", true, 1},
		{Value{Kind: Float, F: 0}, "0", false, 0},
		{Value{Kind: Float, F: 1e25}, "1.0E+25", true, 0},
		{T("0"), "0", false, 0},
		{T(" 12ab"), " 12ab", true, 12},
		{T("-7"), "-7", true, -7},
		{T("+8"), "+8", true, 8},
		{T("99999999999999999999"), "99999999999999999999", true, 999999999999999999},
		{T(""), "", false, 0},
		{J("[]"), "Array", false, 0},
		{J(`{"a":1}`), "Array", true, 0},
	}
	for _, c := range cases {
		if got := PHPString(c.v); got != c.s {
			t.Errorf("%v: string %q, want %q", c.v, got, c.s)
		}
		if got := Truthy(c.v); got != c.truthy {
			t.Errorf("%v: truthy %v", c.v, got)
		}
		if c.v.Kind != Float || c.v.F < 1e18 {
			if got := PHPInt(c.v); got != c.n {
				t.Errorf("%v: int %d, want %d", c.v, got, c.n)
			}
		}
	}
}

func TestQuoteIsJSON(t *testing.T) {
	for _, s := range []string{"plain", `q"b\s`, "\n\r\t\x01\x1f", "é 日本 /", "<svg>"} {
		var back string
		if err := json.Unmarshal([]byte(Quote(s)), &back); err != nil || back != s {
			t.Errorf("%q: %q (%v)", s, back, err)
		}
	}
}

func TestMember(t *testing.T) {
	cases := []struct {
		raw, key string
		want     Value
		ok       bool
	}{
		{`{"Name":"Royal Elementor Kit","Stylesheet":"royal-elementor-kit"}`, "Stylesheet", T("royal-elementor-kit"), true},
		{`{"a":1,"a":2}`, "a", I(2), true},
		{`{"a":1.5e2}`, "a", Value{Kind: Float, F: 150}, true},
		{`{"a":99999999999999999999}`, "a", Value{Kind: Float, F: 1e20}, true},
		{`{"a":null}`, "a", Value{}, true},
		{`{"a":[1,{"b":2}]}`, "a", J(`[1,{"b":2}]`), true},
		{`["x","y"]`, "1", T("y"), true},
		{`["x"]`, "Name", Value{}, false},
		{`{"a":"\u00e9\ud83d\ude00\n"}`, "a", T("é😀\n"), true},
		{` { "a" : false } `, "a", B(false), true},
		{`{"a":true}`, "a", B(true), true},
		{`"text"`, "a", Value{}, false},
		{`{"a":1`, "a", Value{}, false},
		{`{"a":01}`, "a", Value{}, false},
		{`{"a":tru}`, "a", Value{}, false},
		{`{"a":"\x"}`, "a", Value{}, false},
		{`{"a":"\u12"}`, "a", Value{}, false},
		{`{"a":"x`, "a", Value{}, false},
		{"{\"a\":\"\x01\"}", "a", Value{}, false},
		{`{"a":-}`, "a", Value{}, false},
		{`{"a":1.}`, "a", Value{}, false},
		{`{"a":1e}`, "a", Value{}, false},
		{`{1:2}`, "1", Value{}, false},
		{`{"a" 1}`, "a", Value{}, false},
		{`{"a":1,}`, "a", Value{}, false},
		{`[1 2]`, "0", Value{}, false},
		{`{"a":1} x`, "a", Value{}, false},
		{"", "a", Value{}, false},
	}
	for _, c := range cases {
		got, ok := member(c.raw, c.key)
		if ok != c.ok || got != c.want {
			t.Errorf("member(%s, %s) = %v %v, want %v %v", c.raw, c.key, got, ok, c.want, c.ok)
		}
	}
	deep := strings.Repeat("[", maxDepth+1) + strings.Repeat("]", maxDepth+1)
	if _, ok := parseJSON(deep); ok {
		t.Error("nesting past maxDepth parsed")
	}
}

// The parser agrees with encoding/json on what is JSON and on each member's value.
func FuzzJSON(f *testing.F) {
	for _, s := range []string{`{"Name":"Royal Elementor Kit","Stylesheet":"royal-elementor-kit"}`, `["a",{"b":[1,2.5,null]}]`, `"\ud83d\ude00"`, `-0.5e-3`, `{"a":"\u0000"}`, `[[[[]]]]`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		// WordPress's JSON is valid UTF-8; encoding/json replaces bad bytes where PHP refuses them.
		if !utf8.ValidString(s) {
			return
		}
		n, ok := parseJSON(s)
		valid := json.Valid([]byte(s))
		if ok != valid {
			if strings.Count(s, "[")+strings.Count(s, "{") > maxDepth {
				return
			}
			t.Fatalf("%q: parsed %v, encoding/json %v", s, ok, valid)
		}
		if !ok || !n.object {
			return
		}
		var decoded map[string]any
		_ = json.Unmarshal([]byte(s), &decoded)
		for key, want := range decoded {
			got, _ := member(s, key)
			if text, isText := want.(string); isText && got.S != text {
				t.Fatalf("%q[%q]: %q, encoding/json %q", s, key, got.S, text)
			}
			if b, isBool := want.(bool); isBool && got != B(b) {
				t.Fatalf("%q[%q]: %v, encoding/json %v", s, key, got, b)
			}
		}
	})
}

// EscHTML never panics, keeps no raw markup and is stable.
func FuzzEscHTML(f *testing.F) {
	for _, r := range []string{"a & b", "&#x41;", "&amp;", "<b>", "\xc3\x28", "&#0000065;", "can&rsquo;t"} {
		f.Add(r)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := EscHTML(s)
		if strings.ContainsAny(out, `<>"'`) {
			t.Fatalf("%q: %q keeps markup", s, out)
		}
		if EscHTML(out) != out {
			t.Fatalf("%q: %q is not stable", s, out)
		}
	})
}

// sprintf never panics, and a format with no % is itself.
func FuzzSprintf(f *testing.F) {
	f.Add(`%1$s Theme by <a href="%2$s">%3$s.</a>`, "a")
	f.Add("%99$d %% %", "1")
	f.Fuzz(func(t *testing.T, format, arg string) {
		out := sprintf(format, arg, arg, arg)
		if !strings.Contains(format, "%") && out != format {
			t.Fatalf("%q: %q", format, out)
		}
	})
}

// page.php prints the featured image only when there is one, and no header for an empty title.
func TestPageParts(t *testing.T) {
	f := &facts{Template: "page.php", Number: json.RawMessage(`"0"`)}
	f.Is = map[string]bool{"has_custom_logo": true, "has_nav_menu": false}
	f.Theme.Name, f.Theme.Stylesheet = "Royal Elementor Kit", Slug
	f.Posts = append(f.Posts, struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
		Thumb bool   `json:"thumb"`
		Tags  bool   `json:"tags"`
	}{ID: 7, Thumb: true})
	out, err := Render(newFake(t, f), "page.php")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `<article id="page-7" `) || !strings.Contains(out, `<div class="post-media">`) || strings.Contains(out, `page-title`) {
		t.Fatalf("%q", out)
	}
}
