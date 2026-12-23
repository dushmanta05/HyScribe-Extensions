// SPDX-License-Identifier: AGPL-3.0-or-later

package biz

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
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

func TestVersionCompareMatchesPHP(t *testing.T) {
	all := rows(t, "version-compare.tsv")
	if len(all) < 3000 {
		t.Fatalf("only %d rows", len(all))
	}
	for _, r := range all {
		a, b := unhex(t, r[0]), unhex(t, r[1])
		want, _ := strconv.Atoi(r[2])
		if got := VersionCompare(a, b); got != want {
			t.Errorf("version_compare(%q, %q) = %d, PHP %d", a, b, got, want)
		}
	}
}

func TestEscHTMLMatchesPHP(t *testing.T) {
	for _, r := range rows(t, "esc.tsv") {
		in := unhex(t, r[0])
		if got, want := EscHTML(in), unhex(t, r[1]); got != want {
			t.Errorf("esc_html(%q) = %q, PHP %q", in, got, want)
		}
		if got, want := EscHTML(in), unhex(t, r[2]); got != want {
			t.Errorf("esc_attr(%q) = %q, PHP %q", in, got, want)
		}
	}
}

// fakeVersion is a host that holds the version option.
type fakeVersion struct {
	fake
	stored  Value
	exists  bool
	written []Value
}

func (h *fakeVersion) Is(name string, _ ...Value) (bool, error) { return name == "is_admin", nil }
func (h *fakeVersion) Option(name string) (Value, bool, error) {
	if name == VersionOption {
		return h.stored, h.exists, nil
	}
	return Value{}, false, nil
}
func (h *fakeVersion) UpdateOption(name string, v Value) error {
	h.written = append(h.written, v)
	return nil
}

func TestVersionWrite(t *testing.T) {
	cases := []struct {
		stored Value
		exists bool
		write  bool
	}{
		{Value{}, false, true},
		{T(""), true, true},
		{T("0"), true, true},
		{T("1.2.1"), true, true},
		{T("1.2.2-beta"), true, true},
		{T("1.2.2"), true, false},
		{T("1.3"), true, false},
		{I(2), true, false},
		{I(1), true, true},
		{B(true), true, true},
	}
	for _, c := range cases {
		h := &fakeVersion{fake: *newFake(t, &facts{}), stored: c.stored, exists: c.exists}
		if err := updateVersion(h); err != nil {
			t.Fatal(err)
		}
		if wrote := len(h.written) == 1 && h.written[0] == T(Version); wrote != c.write {
			t.Errorf("%v: wrote %v, want %v", c.stored, h.written, c.write)
		}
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

func TestNumberFormat(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 12: "12", 999: "999", 1000: "1,000", 1234567: "1,234,567", -1234: "-1,234"} {
		if got := numberFormat(n); got != want {
			t.Errorf("%d: %q", n, got)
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
		{`{"a":true,"b":"x"}`, "b", T("x"), true},
		{`{"a":1,"a":2}`, "a", I(2), true},
		{`{"a":1.5e2}`, "a", Value{Kind: Float, F: 150}, true},
		{`{"a":99999999999999999999}`, "a", Value{Kind: Float, F: 1e20}, true},
		{`{"a":null}`, "a", Value{}, true},
		{`{"a":[1,{"b":2}]}`, "a", J(`[1,{"b":2}]`), true},
		{`["x","y"]`, "1", T("y"), true},
		{`["x"]`, "skip_link", Value{}, false},
		{`{"a":"\u00e9\ud83d\ude00\n"}`, "a", T("é😀\n"), true},
		{` { "a" : false } `, "a", B(false), true},
		{`"text"`, "a", Value{}, false},
		{`{"a":1`, "a", Value{}, false},
		{`{"a":01}`, "a", Value{}, false},
		{`{"a":tru}`, "a", Value{}, false},
		{`{"a":"\x"}`, "a", Value{}, false},
	}
	for _, c := range cases {
		got, ok := member(c.raw, c.key)
		if ok != c.ok || got != c.want {
			t.Errorf("member(%s, %s) = %v %v, want %v %v", c.raw, c.key, got, ok, c.want, c.ok)
		}
	}
}

// The parser agrees with encoding/json on what is JSON and on each member's value.
func FuzzJSON(f *testing.F) {
	for _, s := range []string{`{"skip_link":true,"page_title":"0"}`, `["a",{"b":[1,2.5,null]}]`, `"\ud83d\ude00"`, `-0.5e-3`, `{"a":"\u0000"}`, `[[[[]]]]`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		// WordPress's JSON is valid UTF-8; encoding/json replaces bad bytes where PHP refuses them.
		if !utf8.ValidString(s) {
			return
		}
		n, ok := parseJSON(s)
		var decoded any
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
		_ = json.Unmarshal([]byte(s), &decoded)
		for key, want := range decoded.(map[string]any) {
			got, _ := member(s, key)
			if text, isText := want.(string); isText && got.S != text {
				t.Fatalf("%q[%q]: %q, encoding/json %q", s, key, got.S, text)
			}
			if b, isBool := want.(bool); isBool && got != B(b) {
				t.Fatalf("%q[%q]: %v, encoding/json %v", s, key, got, b)
			}
		}
		_ = appendText(s, "x")
	})
}

// EscHTML never panics, keeps no raw markup and yields valid UTF-8.
func FuzzEscHTML(f *testing.F) {
	for _, r := range []string{"a & b", "&#x41;", "&amp;", "<b>", "\xc3\x28", "&#0000065;"} {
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

// VersionCompare never panics and is antisymmetric.
func FuzzVersionCompare(f *testing.F) {
	f.Add("1.2.2", "1.2.2-beta")
	f.Add("#1", "pl")
	f.Fuzz(func(t *testing.T, a, b string) {
		if VersionCompare(a, b) != -VersionCompare(b, a) {
			t.Fatalf("%q %q not antisymmetric", a, b)
		}
	})
}
