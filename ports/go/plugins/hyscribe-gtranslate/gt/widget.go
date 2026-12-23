// SPDX-License-Identifier: AGPL-3.0-or-later

package gt

import (
	"strconv"
	"strings"
)

const cdn = "https://cdn.gtranslate.net/"

// Output is markup and the widget scripts PHP would print for it in the
// footer: the inline settings and the script tag of each widget.
type Output struct {
	HTML    string
	Scripts string
}

// scriptPair is what WordPress prints for an enqueued widget script with its
// `before` inline script, after add_script_attributes() rewrote the tag.
func (s *Site) scriptPair(id int64, src string, settings *Array) string {
	handle := "gt_widget_script_" + strconv.FormatInt(id, 10)
	encoded, _ := EncodeJSON(ArrV(settings))
	inline := "window.gtranslateSettings = /* document.write */ window.gtranslateSettings || {};window.gtranslateSettings['" +
		strconv.FormatInt(id, 10) + "'] = " + encoded + ";"
	src += "?ver=" + Version
	return "<script id=\"" + handle + "-js-before\">\n" + escapeScript(inline) + "\n//# sourceURL=" + handle + "-js-before\n</script>" +
		"<script src=\"" + s.EscURL(src) + "\" data-no-optimize=\"1\" data-no-minify=\"1\" data-gt-orig-url=\"" +
		EscAttr(origURL(s.RequestURI)) + "\" data-gt-orig-domain=\"" + EscAttr(urlHost(s.SiteURL)) +
		"\" data-gt-widget-id=\"" + strconv.FormatInt(id, 10) + "\" defer></script>"
}

// split is list( $a, $b ) = explode( '_', $position ): null past the parts.
func split(position string) (Value, Value) {
	parts := strings.Split(position, "_")
	second := Value{}
	if len(parts) > 1 {
		second = Str(parts[1])
	}
	return Str(parts[0]), second
}

// WidgetCode is GTranslate::get_widget_code( $atts ), nil for false.
func (s *Site) WidgetCode(atts *Array) Output {
	id := s.Rand(10000000, 88888888)
	data := s.Data()
	if look, ok := atts.Get("widget_look"); ok && look.K != Null && InList(look, looks...) {
		data.Set("widget_look", look)
	}
	if selector, ok := atts.Get("wrapper_selector"); ok && selector.K != Null {
		data.Set("wrapper_selector", selector)
	}
	settings := LoadSettings(data)

	var position Value
	if p, ok := atts.Get("position"); ok && p.K != Null {
		position = p
	} else if EqS(get(data, "floating_language_selector"), "no") {
		position = Str("inline")
	} else {
		position = get(data, "floating_language_selector")
	}
	var vertical, horizontal Value
	if EqS(position, "inline") {
		horizontal, vertical = Str("inline"), Str("")
	} else {
		vertical, horizontal = split(position.String())
	}
	settings.Set("switcher_horizontal_position", horizontal)
	settings.Set("switcher_vertical_position", vertical)
	settings.Set("horizontal_position", horizontal)
	settings.Set("vertical_position", vertical)

	html := ""
	selector := get(settings, "wrapper_selector")
	if EqS(selector, ".gtranslate_wrapper") || !Str(strings.Trim(selector.String(), " \t\n\r\x00\x0B")).Truthy() {
		wrapper := "gt-wrapper-" + strconv.FormatInt(id, 10)
		settings.Set("wrapper_selector", Str("#"+wrapper))
		html = "<div class=\"gtranslate_wrapper\" id=\"" + wrapper + "\"></div>"
	}

	look := get(data, "widget_look")
	short := look.String()
	if strings.Contains(short, "_") {
		var b strings.Builder
		for _, segment := range strings.Split(short, "_") {
			if segment != "" {
				b.WriteByte(segment[0])
			}
		}
		short = b.String()
	}
	kept := keep(settings, keysFor(look, settings))

	var src string
	if get(data, "enable_cdn").Truthy() {
		src = cdn + "widgets/latest/" + short + ".js"
	} else {
		if !svgFlags(short, kept) {
			if get(data, "enterprise_version").Truthy() {
				kept.Set("flags_location", Str(s.PluginURL+"/flags/"))
			} else {
				kept.Set("flags_location", Str(makeLinkRelative(s.PluginURL)+"/flags/"))
			}
		}
		src = s.PluginURL + "/js/" + short + ".js"
	}
	return Output{html, s.scriptPair(id, src, kept)}
}

// svgFlags says whether a widget's script shows the SVG flags: the globe's
// always, the other flag looks' unless the style is 3d, as each script tests
// flag_style == '3d'. The SVG flags are not packaged (their notice forbids
// copying them), so for these the port leaves flags_location unset, as PHP
// does with "Enable CDN", and the script reads them from its default, the CDN.
func svgFlags(short string, kept *Array) bool {
	switch short {
	case "globe":
		return true
	case "dwf", "fc", "fd", "flags", "float", "fn", "popup", "ps":
		style, _ := kept.Get("flag_style")
		return style.K != String || style.S != "3d"
	}
	return false
}

// Shortcode is GTranslate::render_shortcode( $atts ): [gtranslate] and
// [GTranslate], always inline in the default wrapper.
func (s *Site) Shortcode(atts *Array) Output {
	a := atts.Copy()
	a.Set("position", Str("inline"))
	a.Set("wrapper_selector", Str(".gtranslate_wrapper"))
	return s.WidgetCode(a)
}

// langLabels is the English or native name of each language.
func langLabels(native bool) *Array {
	if native {
		v, _ := DecodeJSON(nativeNamesJSON, true)
		return v.A
	}
	a := NewArray()
	for _, pair := range langNames {
		a.Set(pair[0], Str(pair[1]))
	}
	return a
}

// SingleItem is GTranslate::render_single_item( $atts ), [gt-link]: one
// language's link, and the base script once a request.
func (s *Site) SingleItem(atts *Array) Output {
	if atts == nil || !atts.Isset("lang") {
		return Output{}
	}
	data := s.Data()
	lang := get(atts, "lang")
	label := get(atts, "label")
	if !atts.Isset("label") {
		label = get(langLabels(get(data, "native_language_names").Truthy()), lang.String())
	}
	look := get(data, "widget_look")
	if atts.Isset("widget_look") {
		look = get(atts, "widget_look")
	}
	if !InList(look, "flags", "flags_code", "flags_name", "lang_codes", "lang_names") {
		look = Str("flags_name")
	}
	size := EscAttr(get(data, "flag_size").String())
	src := s.FlagSrc(lang.String())
	current := Eq(lang, get(data, "default_language"))
	class := ` class="notranslate"`
	switch {
	case atts.Isset("current_wrapper") && current:
		class = ` class="gt-current-wrapper notranslate"`
	case !atts.Isset("current_wrapper") && current:
		class = ` class="gt-current-lang notranslate"`
	}
	code := EscAttr(lang.String())
	open := `<a href="#" data-gt-lang="` + code + `"` + class + `>`
	img := `<img src="` + s.EscURL(src) + `" width="` + size + `" height="` + size + `" alt="` + code + `" loading="lazy">`
	var html string
	switch {
	case EqS(look, "lang_names"):
		html = open + EscHTML(label.String()) + `</a>`
	case EqS(look, "lang_codes"):
		html = open + EscHTML(Upper(lang.String())) + `</a>`
	case EqS(look, "flags"):
		html = open + img + `</a>`
	case EqS(look, "flags_name"):
		html = open + img + ` <span>` + EscHTML(label.String()) + `</span></a>`
	default:
		html = open + img + ` <span>` + EscHTML(Upper(lang.String())) + `</span></a>`
	}

	if s.baseLoaded {
		return Output{HTML: html}
	}
	s.baseLoaded = true
	settings := LoadSettings(data)
	id := s.Rand(10000000, 88888888)
	kept := keep(settings, baseKeys)
	var base string
	if get(data, "enable_cdn").Truthy() {
		base = cdn + "widgets/latest/base.js"
	} else {
		if get(data, "enterprise_version").Truthy() {
			kept.Set("flags_location", Str(s.PluginURL+"/flags/"))
		} else {
			kept.Set("flags_location", Str(makeLinkRelative(s.PluginURL)+"/flags/"))
		}
		base = s.PluginURL + "/js/base.js"
	}
	return Output{html, s.scriptPair(id, base, kept)}
}

var altFlagFiles = [][3]string{{"us", "en", "en-us"}, {"ca", "en", "en-ca"}, {"br", "pt", "pt-br"},
	{"mx", "es", "es-mx"}, {"ar", "es", "es-ar"}, {"co", "es", "es-co"}, {"qc", "fr", "fr-qc"}}

// FlagSrc is GTranslate::get_flag_src( $lang ).
func (s *Site) FlagSrc(lang string) string {
	data := s.Data()
	style := get(data, "flag_style")
	base := s.PluginURL + "/flags/"
	// The 2d style's SVG flags are not packaged: they come from the CDN, as
	// with "Enable CDN".
	if get(data, "enable_cdn").Truthy() || EqS(style, "2d") {
		base = cdn + "flags/"
	}
	if EqS(style, "2d") {
		base += "svg/"
	} else {
		base += get(data, "flag_size").String() + "/"
	}
	ext := ".svg"
	if EqS(style, "3d") {
		ext = ".png"
	}
	alt := map[string]string{}
	if raw := get(data, "alt_flags"); raw.K == Arr {
		for _, country := range raw.A.Values() {
			for _, m := range altFlagFiles {
				if EqS(country, m[0]) {
					alt[m[1]] = m[2]
					break
				}
			}
		}
	}
	flag := lang
	if f, ok := alt[lang]; ok {
		flag = f
	}
	return base + flag + ext
}

// escapeScript is how WordPress 7 serializes an inline script: the `s` of
// each `<script` or `</script` that a tag name could end, as `\u0073`.
func escapeScript(code string) string {
	var b strings.Builder
	at := 0
	for {
		lt := strings.IndexByte(code[at:], '<')
		if lt < 0 {
			break
		}
		name := at + lt + 1
		if name < len(code) && code[name] == '/' {
			name++
		}
		if name+7 > len(code) || !strings.EqualFold(code[name:name+6], "script") ||
			strings.IndexByte(" \t\f\r\n/>", code[name+6]) < 0 {
			at += lt + 1
			continue
		}
		b.WriteString(code[:name])
		if code[name] == 's' {
			b.WriteString(`\u0073`)
		} else {
			b.WriteString(`\u0053`)
		}
		code, at = code[name+1:], 6
	}
	b.WriteString(code)
	return b.String()
}
