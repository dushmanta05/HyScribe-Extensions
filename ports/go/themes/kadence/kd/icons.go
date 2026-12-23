// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

type svgIcon struct{ plain, aria, title string }

// GetIcon is kadence()->get_icon( $icon, $icon_title, $base, $aria ).
func GetIcon(name, title string, base, aria bool) string {
	var b strings.Builder
	b.WriteString(`<span class="kadence-svg-iconset`)
	if base {
		b.WriteString(` svg-baseline`)
	}
	b.WriteString(`">`)
	if ic, ok := icons[name]; ok {
		body := ic.plain
		if aria {
			body = ic.aria
		}
		if !Truthy(applyFilters("kadence_svg_icons_have_title", B(true))) {
			body = strings.Replace(body, "<title>\x01</title>", "", 1)
		}
		shown := title
		if Empty(S(shown)) {
			shown = EscHTML(__(ic.title))
		}
		b.WriteString(strings.Replace(body, "\x01", shown, 1))
	}
	b.WriteString(`</span>`)
	return applyFilters("kadence_svg_icon", S(b.String()), S(name), S(title), B(base)).String()
}
