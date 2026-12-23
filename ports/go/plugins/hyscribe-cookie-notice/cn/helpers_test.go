// SPDX-License-Identifier: AGPL-3.0-or-later

package cn

import (
	"strconv"
	"testing"
)

// TestHelpers checks the port's copies of PHP and WordPress functions
// against helpers.tsv, recorded by reference/helpers-golden.php.
func TestHelpers(t *testing.T) {
	seen := map[string]int{}
	for _, r := range rows(t, "helpers.tsv") {
		kind := decode(t, r[0]).S
		// strval, intval and truthy rows give their input as JSON text.
		in, want := decode(t, r[1]), decode(t, r[2])
		what := kind + " " + strconv.Quote(in.String())
		seen[kind]++
		switch kind {
		case "esc_url_raw":
			same(t, what, EscURLRaw(in.S), want.S)
		case "json":
			got := "false"
			if v, ok := DecodeJSON(in.S, true); ok {
				if s, ok := EncodeJSON(v); ok {
					got = s
				}
			}
			if want.K == String {
				same(t, what, got, want.S)
			} else {
				same(t, what, got, "false")
			}
		case "strval":
			same(t, what, decode(t, in.S).String(), want.S)
		case "intval":
			if got := Intval(decode(t, in.S)); got != want.I {
				t.Errorf("%s: %d, PHP %d", what, got, want.I)
			}
		case "truthy":
			if got := decode(t, in.S).Truthy(); got != want.B {
				t.Errorf("%s: %v, PHP %v", what, got, want.B)
			}
		case "stripcslashes":
			same(t, what, Stripcslashes(in.S), want.S)
		case "sanitize_html_class":
			same(t, what, SanitizeHTMLClass(in.S), want.S)
		case "esc_textarea":
			same(t, what, EscTextarea(in.S), want.S)
		case "esc_attr":
			same(t, what, EscAttr(in.S), want.S)
		case "shortcode_parse_atts":
			same(t, what, jsonOf(ArrV(ParseAtts(in.S))), jsonOf(want))
		default:
			t.Errorf("unknown kind %s", kind)
		}
	}
	if len(seen) != 10 {
		t.Errorf("kinds %v", seen)
	}
}

// unserialize is PHP's unserialize() of the scalars and arrays states.tsv holds.
func unserialize(t *testing.T, s string) Value {
	t.Helper()
	at := 0
	var val func() Value
	upto := func(end byte) string {
		i := at
		for s[at] != end {
			at++
		}
		at++
		return s[i : at-1]
	}
	val = func() Value {
		kind := s[at]
		at += 2
		switch kind {
		case 'N':
			return Value{}
		case 'b':
			return Value{K: Bool, B: upto(';') == "1"}
		case 'i':
			n, _ := strconv.ParseInt(upto(';'), 10, 64)
			return IntV(n)
		case 'd':
			f, _ := strconv.ParseFloat(upto(';'), 64)
			return Value{K: Float, F: f}
		case 's':
			n, _ := strconv.Atoi(upto(':'))
			v := s[at+1 : at+1+n]
			at += n + 3
			return Str(v)
		case 'a':
			n, _ := strconv.Atoi(upto(':'))
			at++
			a := NewArray()
			for i := 0; i < n; i++ {
				k := val()
				a.Set(k.String(), val())
			}
			at++
			return ArrV(a)
		}
		t.Fatalf("unserialize: %q at %d", kind, at)
		return Value{}
	}
	return val()
}

// TestStatus reads each state's stored status as the pages PHP served saw it.
func TestStatus(t *testing.T) {
	stored := map[string]Value{}
	for _, r := range rows(t, "states.tsv") {
		stored[r[0]] = unserialize(t, decode(t, r[2]).S)
	}
	for _, r := range rows(t, "pages.tsv") {
		want := Text(Get(decode(t, r[5]).A, "golden").A, "status")
		same(t, "status "+r[0], Status(stored[r[0]], true), want)
	}
	same(t, "status none", Status(Value{}, false), "")
	same(t, "status text", Status(Str("active"), true), "")
}

// TestFormInput fills the fields the port's form leaves out as PHP's form
// posted them in the save rows.
func TestFormInput(t *testing.T) {
	base := merged(t)["base"]
	left := []string{"app_id", "app_key", "app_blocking_rendered", "app_blocking_engine_rendered", "excluded_handles", "conditional_display",
		"app_blocking", "app_blocking_engine", "conditional_active", "bot_detection", "caching_compatibility", "wp_consent_api", "debug_mode", "amp_support"}
	checked := 0
	for _, r := range rows(t, "oracle.tsv") {
		if decode(t, r[0]).S != "save" || decode(t, r[2]).S == "none" {
			continue
		}
		posted := decode(t, r[3]).A
		input := posted.Copy()
		for _, k := range left {
			input.Delete(k)
		}
		FormInput(input, base)
		same(t, "form input "+decode(t, r[1]).S, sorted(ArrV(input)), sorted(ArrV(posted)))
		checked++
	}
	if checked == 0 {
		t.Fatal("no save rows")
	}
}

// TestConnectedConsent reads the hu-consent cookie of a connected site as
// cookies_accepted() does: json_decode(), then (bool) of an isset consent.
func TestConnectedConsent(t *testing.T) {
	for cookie, want := range map[string]bool{
		`{"consent":true}`: true, `{"consent":"1"}`: true, `{"consent":0}`: false, `{"consent":null}`: false,
		`{}`: false, `[1]`: false, `"consent"`: false, `{"consent":true`: false,
	} {
		c := cookie
		if got := CookiesAccepted(&Request{Status: "active", HuConsent: &c}); got != want {
			t.Errorf("hu-consent %s: %v, PHP %v", cookie, got, want)
		}
	}
	if CookiesAccepted(&Request{Status: "active"}) {
		t.Error("no hu-consent cookie accepted")
	}
}
