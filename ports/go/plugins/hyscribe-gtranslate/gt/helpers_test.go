// SPDX-License-Identifier: AGPL-3.0-or-later

package gt

import (
	"bufio"
	"encoding/base64"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

// tagged reads a value as reference/helpers.php writes it.
func tagged(t *testing.T, v Value) Value {
	t.Helper()
	if v.K != Arr || v.A.Len() != 1 {
		return v
	}
	k, inner := v.A.At(0)
	switch k.S {
	case "s":
		b, err := base64.StdEncoding.DecodeString(inner.S)
		if err != nil {
			t.Fatal(err)
		}
		return Str(string(b))
	case "i":
		n, _ := strconv.ParseInt(inner.S, 10, 64)
		return IntV(n)
	case "f":
		bits, err := strconv.ParseUint(inner.S, 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		return Value{K: Float, F: math.Float64frombits(bits)}
	case "a":
		a := NewArray()
		for i := 0; i < inner.A.Len(); i++ {
			_, pair := inner.A.At(i)
			_, key := pair.A.At(0)
			_, item := pair.A.At(1)
			kv := tagged(t, key)
			if kv.K == Int {
				a.SetKey(Key{I: kv.I, IsInt: true}, tagged(t, item))
			} else {
				a.SetKey(Key{S: kv.S}, tagged(t, item))
			}
		}
		return ArrV(a)
	}
	return v
}

func equal(a, b Value) bool {
	if a.K != b.K {
		return false
	}
	switch a.K {
	case Bool:
		return a.B == b.B
	case Int:
		return a.I == b.I
	case Float:
		return a.F == b.F || math.IsNaN(a.F) && math.IsNaN(b.F)
	case String:
		return a.S == b.S
	case Arr:
		if a.A.Len() != b.A.Len() {
			return false
		}
		for i := 0; i < a.A.Len(); i++ {
			ka, va := a.A.At(i)
			kb, vb := b.A.At(i)
			if ka != kb || !equal(va, vb) {
				return false
			}
		}
	}
	return true
}

func show(v Value) string {
	s, ok := EncodeJSON(v)
	if !ok || v.K == String {
		return strconv.Quote(v.String())
	}
	return s
}

func orFalse(s string, ok bool) Value {
	if !ok {
		return Value{K: Bool}
	}
	return Str(s)
}

// TestHelpers compares the PHP helpers the port reimplements with what
// PHP and WordPress answered for each case of reference/helpers.php.
func TestHelpers(t *testing.T) {
	f, err := os.Open("../tests/golden/helpers.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	rows := 0
	for lines.Scan() {
		row := strings.Split(lines.Text(), "\t")
		rawArgs, _ := DecodeJSON(row[1], false)
		rawWant, _ := DecodeJSON(row[2], false)
		args, want := tagged(t, rawArgs).A.Values(), tagged(t, rawWant)
		arg := args[0]
		var got Value
		switch row[0] {
		case "esc_html":
			got = Str(EscHTML(arg.S))
		case "esc_js":
			got = Str(EscJS(arg.S))
		case "esc_textarea":
			got = Str(EscTextarea(arg.S))
		case "stripslashes":
			got = Str(Stripslashes(arg.S))
		case "stripcslashes":
			got = Str(Stripcslashes(arg.S))
		case "strtoupper":
			got = Str(Upper(arg.S))
		case "intval":
			got = IntV(Intval(arg))
		case "strval":
			got = Str(arg.String())
		case "json_encode":
			got = orFalse(EncodeJSON(arg))
		case "eq":
			got = Value{K: Bool, B: Eq(arg, args[1])}
		case "sanitize_hex_color":
			got = SanitizeHexColor(arg)
		case "wp_make_link_relative":
			got = Str(makeLinkRelative(arg.S))
		case "host", "scheme":
			part := urlHost(arg.S)
			if row[0] == "scheme" {
				part = urlScheme(arg.S)
			}
			// wp_parse_url() answers null for no part, false for no URL.
			if want.K == Null || want.K == Bool {
				want = Str("")
			}
			got = Str(part)
		case "strtok":
			if want.K == Bool {
				want = Str("")
			}
			got = Str(origURL(arg.S))
		case "json_decode":
			v, ok := DecodeJSON(arg.S, true)
			status := "error"
			if ok {
				status = "ok"
			}
			got = ArrV(List(status))
			if out, ok := EncodeJSON(v); ok {
				got.A.Append(Str(out))
			} else {
				got.A.Append(Value{K: Bool})
			}
		case "shortcode_parse_atts":
			got = ArrV(ParseShortcodeAtts(arg.S))
		default:
			t.Fatalf("unknown helper %s", row[0])
		}
		rows++
		if !equal(got, want) {
			t.Errorf("%s %s: got %s, want %s", row[0], show(tagged(t, rawArgs)), show(got), show(want))
		}
	}
	if rows != 1251 {
		t.Errorf("%d rows, want 1251", rows)
	}
}
