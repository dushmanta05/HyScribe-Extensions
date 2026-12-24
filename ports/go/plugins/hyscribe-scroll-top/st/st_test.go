// SPDX-License-Identifier: AGPL-3.0-or-later

package st

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRouteArgs(t *testing.T) {
	var args map[string]map[string]any
	if err := json.Unmarshal([]byte(RouteArgs(7)), &args); err != nil {
		t.Fatal(err)
	}
	if len(args) != len(keys) {
		t.Fatalf("%d arguments, want %d", len(args), len(keys))
	}
	for name, want := range map[string]string{"enabled": "boolean", "location": "number", "image": "string", "last_updated": "number"} {
		if args[name]["type"] != want || args[name]["sanitize_callback"] != float64(7) {
			t.Errorf("%s: %v", name, args[name])
		}
	}
}

func TestSettingsPage(t *testing.T) {
	s := Defaults()
	s["enabled"] = BoolV(true)
	s["location"] = IntV(3)
	s["css_extra_css"] = StrV("a{}</textarea><script>")
	page := SettingsPage(s, "http://example.test/wp-json/wpfront-scroll-top/v1/settings", "n\"once")
	for _, want := range []string{
		`name="enabled" data-kind="boolean" checked`,
		`<option value="3" selected>Top right</option>`,
		`name="location" data-kind="number"`,
		`a{}&lt;/textarea&gt;&lt;script&gt;</textarea>`,
		`"X-WP-Nonce":"n\"once"`,
		`<option value="circle-chevron-up-filled" selected>`,
		`<option value="1.png" selected>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	if strings.Count(page, "<tr>") != fieldCount() {
		t.Errorf("rows: %d, want %d", strings.Count(page, "<tr>"), fieldCount())
	}
}

func fieldCount() int {
	n := 0
	for _, s := range sections {
		n += len(s.fields)
	}
	return n
}

// TestPageFields checks that every control of the page names a setting.
func TestPageFields(t *testing.T) {
	d := Defaults()
	for _, sec := range sections {
		for _, f := range sec.fields {
			if _, ok := d[f.name]; !ok {
				t.Errorf("%s is no setting", f.name)
			}
		}
	}
}

func TestSaveUnchanged(t *testing.T) {
	stored := Defaults()
	stored["enabled"] = BoolV(true)
	status, body, write := SaveAnswer(Object{"enabled": BoolV(true)}, stored.Object(), 99)
	if status != 200 || write != nil {
		t.Fatalf("status %d, write %v", status, write)
	}
	if !strings.Contains(body, `"last_updated":"99"`) {
		t.Errorf("body: %s", body)
	}
}

func TestStyleTag(t *testing.T) {
	for url, want := range map[string]string{
		"https://cdn.example.com/fa.css":     "href='https://cdn.example.com/fa.css?ver=4.0.0-RC.1128917'",
		"https://cdn.example.com/fa.css?a=1": "href='https://cdn.example.com/fa.css?a=1&#038;ver=4.0.0-RC.1128917'",
	} {
		if got := StyleTag(FontAwesomeHandle, url); !strings.Contains(got, want) ||
			!strings.Contains(got, "id='wpfront-scroll-top-font-awesome-css'") {
			t.Errorf("%s: %s", url, got)
		}
	}
}

func TestL10n(t *testing.T) {
	got := L10n([]Datum{{"a", "1"}, {"b", "x/é"}})
	if got != `{"a":"1","b":"x/é"}` {
		t.Errorf("%s", got)
	}
}

func TestParams(t *testing.T) {
	req, ok := ParseObject(`{"method":"POST","params":{"enabled":true,"n":[1,{"x":2}]},"body":"{}"}`)
	if !ok {
		t.Fatal("request")
	}
	p := Params(req)
	if p["enabled"] != BoolV(true) || p["n"].K != Array || p["n"].Raw != `[1,{"x":2}]` {
		t.Errorf("%v", p)
	}
	if Params(Object{}) != nil {
		t.Error("params of nothing")
	}
}
