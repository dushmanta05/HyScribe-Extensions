// SPDX-License-Identifier: AGPL-3.0-or-later

package st

import (
	"strings"
)

// OptionName is the option the settings are stored in, as in PHP.
const OptionName = "wpfront-scroll-top-options"

// key is a setting and its default.
type key struct {
	name string
	def  Value
}

// keys are the settings and their defaults, in the plugin's order.
var keys = []key{
	{"enabled", BoolV(false)},
	{"javascript_async", BoolV(false)},
	{"scroll_offset", IntV(100)},
	{"button_width", IntV(0)},
	{"button_height", IntV(0)},
	{"button_opacity", IntV(80)},
	{"button_fade_duration", IntV(0)},
	{"scroll_duration", IntV(400)},
	{"auto_hide", BoolV(false)},
	{"auto_hide_after", IntV(2)},
	{"hide_small_window", BoolV(false)},
	{"small_window_width", IntV(640)},
	{"hide_wpadmin", BoolV(false)},
	{"hide_iframe", BoolV(false)},
	{"button_style", StrV("svg")},
	{"button_action", StrV("top")},
	{"button_action_element_selector", StrV("")},
	{"button_action_container_selector", StrV("html, body")},
	{"button_action_element_offset", IntV(0)},
	{"button_action_page_url", StrV("")},
	{"location", IntV(1)},
	{"margin_x", IntV(20)},
	{"margin_y", IntV(20)},
	{"display_pages", IntV(1)},
	{"include_pages", StrV("")},
	{"exclude_pages", StrV("")},
	{"image", StrV("1.png")},
	{"image_alt", StrV("")},
	{"image_title", StrV("")},
	{"custom_url", StrV("")},
	{"text_button_text", StrV("")},
	{"text_button_text_color", StrV("#FFFFFF")},
	{"text_button_background_color", StrV("#000000")},
	{"text_button_hover_color", StrV("#000000")},
	{"text_button_css", StrV("")},
	{"fa_button_class", StrV("")},
	{"fa_button_url", StrV("")},
	{"fa_button_exclude_url", BoolV(false)},
	{"fa_button_text_color", StrV("#000000")},
	{"fa_button_css", StrV("")},
	{"svg_icon", StrV("circle-chevron-up-filled")},
	{"svg_icon_color", StrV("#000000")},
	{"svg_icon_hover_color", StrV("#000000")},
	{"svg_icon_css", StrV("")},
	{"accessibility_aria_label", StrV("")},
	{"accessibility_title", StrV("")},
	{"accessibility_screen_reader_text", StrV("")},
	{"css_enqueue_file", BoolV(false)},
	{"css_extra_css", StrV("")},
	{"last_updated", IntV(0)},
}

// Settings are every setting, by name.
type Settings map[string]Value

// Defaults are the settings of a site that saved none.
func Defaults() Settings {
	s := Settings{}
	for _, k := range keys {
		s[k.name] = k.def
	}
	return s
}

// JSON is the settings as a JSON object, in the plugin's order.
func (s Settings) JSON() string {
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(JSONString(k.name) + ":" + s[k.name].JSON())
	}
	b.WriteByte('}')
	return b.String()
}

// Equal is whether two settings hold the same values, as PHP's `===`
// compares two arrays of them.
func (s Settings) Equal(o Settings) bool {
	for _, k := range keys {
		if s[k.name] != o[k.name] {
			return false
		}
	}
	return true
}

// Normalize is the plugin's `normalize()`: each setting given, sanitized
// for its kind; the defaults for the rest. Other keys are dropped.
func Normalize(in Object) Settings {
	s := Defaults()
	for _, k := range keys {
		v, ok := in[k.name]
		if !ok {
			continue
		}
		s[k.name] = sanitize(k.name, v, k.def)
	}
	return s
}

// Load is the settings a stored option holds, as the plugin's `all()` reads
// them: the names of its 3.x settings read as the new ones, then
// normalized. Anything but an array is no settings.
func Load(stored Object) Settings {
	legacy := Object{}
	for name, v := range stored {
		legacy[name] = v
	}
	for old, name := range map[string]string{
		"marginX": "margin_x", "marginY": "margin_y",
		"fa_button_URL": "fa_button_url", "fa_button_exclude_URL": "fa_button_exclude_url",
	} {
		v, has := legacy[old]
		_, already := legacy[name]
		// isset(): present and not null.
		if has && v.K != Null && (!already || legacy[name].K == Null) {
			legacy[name] = v
		}
	}
	return Normalize(legacy)
}

// Object is the settings as an Object, for Normalize and Load.
func (s Settings) Object() Object {
	o := Object{}
	for name, v := range s {
		o[name] = v
	}
	return o
}

func clamp(n, lo, hi int64) int64 { return min(hi, max(lo, n)) }

func absint(v Value) int64 {
	n := v.scalar().IntOf()
	if n < 0 {
		return -n
	}
	return n
}

var buttonStyles = []string{"image", "text", "font-awesome", "svg"}
var buttonActions = []string{"top", "element", "url"}

func sanitize(name string, in, def Value) Value {
	if def.K == Bool {
		return BoolV(!in.IsEmpty())
	}
	text := func() string { return in.scalar().Str() }
	switch name {
	case "scroll_offset", "button_width", "button_height", "button_fade_duration",
		"scroll_duration", "auto_hide_after", "small_window_width":
		return IntV(max(0, absint(in)))
	case "button_opacity":
		return IntV(clamp(absint(in), 0, 100))
	case "location":
		return IntV(clamp(absint(in), 1, 4))
	case "display_pages":
		return IntV(clamp(absint(in), 1, 3))
	case "button_action_element_offset", "margin_x", "margin_y":
		return IntV(in.scalar().IntOf())
	case "button_style":
		return StrV(oneOf(SanitizeTextField(text()), buttonStyles, def.S))
	case "svg_icon":
		if v := SanitizeTextField(text()); IconExists(v) {
			return StrV(v)
		}
		if def.S != "" {
			return def
		}
		return StrV("circle-chevron-up-filled")
	case "button_action":
		return StrV(oneOf(SanitizeTextField(text()), buttonActions, def.S))
	case "button_action_container_selector":
		if v := SanitizeTextField(text()); v != "" {
			return StrV(v)
		}
		return StrV("html, body")
	case "button_action_page_url", "custom_url", "fa_button_url":
		return StrV(EscURLRaw(text()))
	case "text_button_text_color", "text_button_background_color", "text_button_hover_color",
		"fa_button_text_color", "svg_icon_color", "svg_icon_hover_color":
		return StrV(sanitizeColor(text(), def.S))
	case "text_button_css", "fa_button_css", "svg_icon_css", "css_extra_css":
		return StrV(SanitizeCSS(text()))
	}
	return StrV(SanitizeTextField(text()))
}

func oneOf(v string, list []string, def string) string {
	for _, x := range list {
		if v == x {
			return v
		}
	}
	return def
}

// sanitizeColor is the plugin's `sanitize_color_value()`: a hex colour of
// 3, 4, 6 or 8 digits, or `rgba()` with bytes and an alpha from 0 to 1;
// fallback for anything else.
func sanitizeColor(in, fallback string) string {
	v := phpTrim(SanitizeTextField(in))
	if hex, ok := SanitizeHexColor(v); ok && hex != "" {
		return hex
	}
	if hexColor(v, 4) || hexColor(v, 8) {
		return v
	}
	if rgba(v) {
		return v
	}
	return fallback
}

// rgba is `/^rgba\(\s*B\s*,\s*B\s*,\s*B\s*,\s*A\s*\)$/i` with B a byte and
// A `0`, `.5`, `0.5`, `1` or `1.0`.
func rgba(v string) bool {
	if !hasPrefixFold(v, "rgba(") {
		return false
	}
	s := v[5:]
	// PHP's `$` also matches before one final line break.
	s = strings.TrimSuffix(s, "\n")
	if !strings.HasSuffix(s, ")") {
		return false
	}
	parts := strings.Split(s[:len(s)-1], ",")
	if len(parts) != 4 {
		return false
	}
	ws := " \t\n\r\v\f"
	for i, part := range parts {
		p := strings.Trim(part, ws)
		if i < 3 {
			if !byteText(p) {
				return false
			}
		} else if !alphaText(p) {
			return false
		}
	}
	return true
}

// byteText is `25[0-5]|2[0-4]\d|1?\d?\d`.
func byteText(p string) bool {
	if p == "" || len(p) > 3 {
		return false
	}
	for i := 0; i < len(p); i++ {
		if p[i] < '0' || p[i] > '9' {
			return false
		}
	}
	switch len(p) {
	case 3:
		if p[0] == '1' {
			return true
		}
		if p[0] != '2' {
			return false
		}
		return p[1] < '5' || p[1] == '5' && p[2] <= '5'
	}
	return true
}

// alphaText is `0|0?\.\d+|1(?:\.0+)?`.
func alphaText(p string) bool {
	if p == "0" || p == "1" {
		return true
	}
	if rest, ok := strings.CutPrefix(p, "1."); ok {
		return rest != "" && strings.Trim(rest, "0") == ""
	}
	rest := strings.TrimPrefix(p, "0")
	if frac, ok := strings.CutPrefix(rest, "."); ok && frac != "" {
		for i := 0; i < len(frac); i++ {
			if frac[i] < '0' || frac[i] > '9' {
				return false
			}
		}
		return true
	}
	return false
}

// SanitizeCSS is the plugin's `sanitize_css()`: `sanitize_textarea_field()`,
// then `@import`, `@charset` and `@font-face` rules, `expression()` and
// `behavior: url()` removed, and a `url()` naming javascript, data or
// vbscript emptied.
func SanitizeCSS(css string) string {
	css = SanitizeTextareaField(css)
	css = removeAtRule(css, "@import")
	css = removeAtRule(css, "@charset")
	css = removeFontFace(css)
	css = removeExpressions(css)
	css = removeBehavior(css)
	return emptyBadURLs(css)
}

func isSpace(c byte) bool { return strings.IndexByte(" \t\n\r\v\f", c) >= 0 }

// removeAtRule is `preg_replace( '/@name\s[^;]+;/i', ” )`.
func removeAtRule(css, name string) string {
	var b strings.Builder
	lower := strings.ToLower(css)
	for i := 0; i < len(css); {
		if strings.HasPrefix(lower[i:], name) {
			j := i + len(name)
			if j < len(css) && isSpace(css[j]) {
				if end := strings.IndexByte(css[j+1:], ';'); end > 0 {
					i = j + 1 + end + 1
					continue
				}
			}
		}
		b.WriteByte(css[i])
		i++
	}
	return b.String()
}

// removeFontFace is `preg_replace( '/@font-face[^}]+}/i', ” )`.
func removeFontFace(css string) string {
	var b strings.Builder
	lower := strings.ToLower(css)
	for i := 0; i < len(css); {
		if strings.HasPrefix(lower[i:], "@font-face") {
			j := i + len("@font-face")
			if end := strings.IndexByte(css[j:], '}'); end > 0 {
				i = j + end + 1
				continue
			}
		}
		b.WriteByte(css[i])
		i++
	}
	return b.String()
}

// removeExpressions removes `expression( ... )`, one level of parentheses
// inside, case aside:
// `/expression\s*\(\s*((?:[^()]|\([^()]*\))*)\s*\)/i`.
func removeExpressions(css string) string {
	var b strings.Builder
	lower := strings.ToLower(css)
	for i := 0; i < len(css); {
		if strings.HasPrefix(lower[i:], "expression") {
			j := i + len("expression")
			for j < len(css) && isSpace(css[j]) {
				j++
			}
			if j < len(css) && css[j] == '(' {
				if end, ok := closeParen(css, j+1); ok {
					i = end + 1
					continue
				}
			}
		}
		b.WriteByte(css[i])
		i++
	}
	return b.String()
}

// closeParen is where the `)` closing a group that starts at from is, with
// groups one level deep inside and no deeper.
func closeParen(s string, from int) (int, bool) {
	for i := from; i < len(s); i++ {
		switch s[i] {
		case ')':
			return i, true
		case '(':
			end := strings.IndexAny(s[i+1:], "()")
			if end < 0 || s[i+1+end] != ')' {
				return 0, false
			}
			i += 1 + end
		}
	}
	return 0, false
}

// removeBehavior is `preg_replace( '/behavior\s*:\s*url\s*\([^)]*\)\s*;?/i', ” )`.
func removeBehavior(css string) string {
	var b strings.Builder
	lower := strings.ToLower(css)
	for i := 0; i < len(css); {
		if strings.HasPrefix(lower[i:], "behavior") {
			j := i + len("behavior")
			for j < len(css) && isSpace(css[j]) {
				j++
			}
			if j < len(css) && css[j] == ':' {
				j++
				for j < len(css) && isSpace(css[j]) {
					j++
				}
				if strings.HasPrefix(lower[j:], "url") {
					j += 3
					for j < len(css) && isSpace(css[j]) {
						j++
					}
					if j < len(css) && css[j] == '(' {
						if end := strings.IndexByte(css[j:], ')'); end >= 0 {
							j += end + 1
							for j < len(css) && isSpace(css[j]) {
								j++
							}
							if j < len(css) && css[j] == ';' {
								j++
							}
							i = j
							continue
						}
					}
				}
			}
		}
		b.WriteByte(css[i])
		i++
	}
	return b.String()
}

// emptyBadURLs makes a `url( ... )` whose content names javascript, data or
// vbscript `url()`: `~url\(\s*(["']?)((?:[^()]|\((?-1)\))*)\1\s*\)~i`.
func emptyBadURLs(css string) string {
	var b strings.Builder
	lower := strings.ToLower(css)
	for i := 0; i < len(css); {
		if strings.HasPrefix(lower[i:], "url(") {
			if end, content, ok := urlCall(css, i+4); ok {
				l := strings.ToLower(content)
				if strings.Contains(l, "javascript") || strings.Contains(l, "data") || strings.Contains(l, "vbscript") {
					b.WriteString("url()")
				} else {
					b.WriteString(css[i : end+1])
				}
				i = end + 1
				continue
			}
		}
		b.WriteByte(css[i])
		i++
	}
	return b.String()
}

// urlCall reads what follows `url(` at from: white space, an optional
// quote, the content with balanced parentheses, the same quote, white
// space and `)`. It answers where that `)` is and the content.
func urlCall(s string, from int) (int, string, bool) {
	j := from
	for j < len(s) && isSpace(s[j]) {
		j++
	}
	if j < len(s) && (s[j] == '"' || s[j] == '\'') {
		if end, content, ok := urlContent(s, j+1, s[j]); ok {
			return end, content, true
		}
	}
	// The quote is optional: without one, it is part of the content.
	return urlContent(s, j, 0)
}

// urlContent is urlCall's content from j, ended by quote (0 for none).
func urlContent(s string, j int, quote byte) (int, string, bool) {
	start := j
	// The content is as long as it can be while a valid ending follows.
	best := -1
	bestEnd := 0
	depth := 0
	for k := j; k <= len(s); k++ {
		if depth == 0 {
			// Try to end here.
			e := k
			if quote != 0 {
				if e < len(s) && s[e] == quote {
					e++
				} else {
					e = -1
				}
			}
			if e >= 0 {
				for e < len(s) && isSpace(s[e]) {
					e++
				}
				if e < len(s) && s[e] == ')' {
					best, bestEnd = k, e
				}
			}
		}
		if k == len(s) {
			break
		}
		switch s[k] {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				k = len(s)
				continue
			}
			depth--
		}
	}
	if best < 0 {
		return 0, "", false
	}
	return bestEnd, s[start:best], true
}

// RestSanitize is what WordPress's REST server does to each setting a
// request sends before the plugin reads it: SanitizeArg of each.
func RestSanitize(in Object) Object {
	out := Object{}
	for name, v := range in {
		out[name] = SanitizeArg(name, v)
	}
	return out
}

// SanitizeArg is `rest_sanitize_request_arg()` of a setting a request
// sends, with the type the plugin declares for it after its default: a
// boolean, a number or a string. Other parameters are left as they are.
func SanitizeArg(name string, v Value) Value {
	for _, k := range keys {
		if k.name != name {
			continue
		}
		switch k.def.K {
		case Bool:
			if v.K == String {
				l := strings.ToLower(v.S)
				return BoolV(!(l == "false" || l == "0" || l == ""))
			}
			return BoolV(!v.IsEmpty())
		case Int:
			return FloatV(v.FloatOf())
		}
		return StrV(v.Str())
	}
	return v
}
