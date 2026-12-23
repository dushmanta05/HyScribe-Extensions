// SPDX-License-Identifier: AGPL-3.0-or-later

package gt

import (
	"strings"
	"testing"
)

// TestCDNFlags: the SVG flags, which the package does not ship, come from
// the CDN; the PNG flags of the 3d style and every other URL stay local.
func TestCDNFlags(t *testing.T) {
	option := func(look, style string) Value {
		a := NewArray()
		a.Set("widget_look", Str(look))
		a.Set("flag_style", Str(style))
		return ArrV(a)
	}
	for _, c := range []struct {
		look, style, location string
	}{
		{"float", "2d", ""},
		{"flags", "2d", ""},
		{"popup_search", "2d", ""},
		{"globe", "3d", ""},
		{"float", "3d", `"flags_location":"\/wp-content\/plugins\/gtranslate\/flags\/"`},
		{"flags_name", "3d", `"flags_location":"\/wp-content\/plugins\/gtranslate\/flags\/"`},
		{"dropdown", "2d", `"flags_location":"\/wp-content\/plugins\/gtranslate\/flags\/"`},
		{"lang_names", "2d", `"flags_location":"\/wp-content\/plugins\/gtranslate\/flags\/"`},
	} {
		out := oracle(option(c.look, c.style)).Shortcode(nil)
		has := strings.Contains(out.Scripts, `"flags_location"`)
		if c.location == "" && has || c.location != "" && !strings.Contains(out.Scripts, c.location) {
			t.Errorf("%s %s: %s", c.look, c.style, out.Scripts)
		}
		if !strings.Contains(out.Scripts, oraclePlugins+"/js/") {
			t.Errorf("%s %s: the widget script is not the package's", c.look, c.style)
		}
	}
	for style, want := range map[string]string{
		"2d": cdn + "flags/svg/de.svg",
		"3d": oraclePlugins + "/flags/24/de.png",
	} {
		o := option("flags", style)
		o.A.Set("flag_size", IntV(24))
		if got := oracle(o).FlagSrc("de"); got != want {
			t.Errorf("flag %s: %s, want %s", style, got, want)
		}
	}
}
