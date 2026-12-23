// SPDX-License-Identifier: AGPL-3.0-or-later

package gt

import (
	_ "embed"
	"strings"
)

// PageSlug is the settings page's slug under Settings.
const PageSlug = "gtranslate_options"

// SettingsLink is the link GTranslate::settings_link() adds to its row on
// the Plugins screen.
func (s *Site) SettingsLink() string {
	return `<a href="` + s.EscURL(s.AdminURL("options-general.php?page="+PageSlug)) + `">Settings</a>`
}

// Activated is the option GTranslate::activate() adds when there is none.
func (s *Site) Activated() *Array { return s.Data() }

// addslashes is addslashes(), as wp_magic_quotes() leaves $_POST.
func addslashes(v string) string {
	if !strings.ContainsAny(v, "'\"\\\x00") {
		return v
	}
	return strings.NewReplacer(`\`, `\\`, `'`, `\'`, `"`, `\"`, "\x00", `\0`).Replace(v)
}

// slashed is $_POST[ $key ] as PHP holds it: absent, or a value with its
// strings slashed.
func slashed(post *Array, key string) (Value, bool) {
	v, ok := post.Get(key)
	if !ok || v.K == Null {
		return Value{}, false
	}
	if v.K == String {
		return Str(addslashes(v.S)), true
	}
	if v.K == Arr {
		a := &Array{Object: v.A.Object}
		for i := 0; i < v.A.Len(); i++ {
			k, item := v.A.At(i)
			if item.K == String {
				item = Str(addslashes(item.S))
			}
			a.SetKey(k, item)
		}
		return ArrV(a), true
	}
	return v, true
}

// sanitizeText is sanitize_text_field(), "" for an array.
func (s *Site) sanitizeText(v Value) Value {
	if v.K == Arr {
		return Str("")
	}
	return Str(s.SanitizeText(v.String()))
}

func langKnown(v Value) bool {
	for _, pair := range langNames {
		if EqS(v, pair[0]) {
			return true
		}
	}
	return false
}

// allKnown is empty( array_diff( $list, $known ) ): array_diff compares as strings.
func allKnown(list []Value, known func(string) bool) bool {
	for _, v := range list {
		if !known(v.String()) {
			return false
		}
	}
	return true
}

func isLang(code string) bool { return langKnown(Str(code)) }

// Save is GTranslate::control_options() over the posted form, unslashed as
// the host hands it: what it prints and the option it stores. The nonce
// is the caller's to check first.
func (s *Site) Save(post *Array) (string, *Array) {
	data := NewArray()
	if s.Option.K == Arr {
		data = s.Option.A.Copy()
	} else {
		data = s.Data()
	}
	field := func(key string) (Value, bool) { return slashed(post, key) }
	raw := func(key string) (Value, bool) {
		v, ok := post.Get(key)
		return v, ok && v.K != Null
	}
	for _, key := range []string{"pro_version", "enterprise_version", "custom_domains", "url_translation",
		"add_hreflang_tags", "email_translation", "email_translation_debug", "enable_cdn",
		"native_language_names", "detect_browser_language", "add_new_line"} {
		if v, ok := field(key); ok {
			data.Set(key, IntV(Intval(v)))
		} else {
			data.Set(key, Str(""))
		}
	}
	for _, d := range []struct {
		key string
		def int64
	}{{"flag_size", 24}, {"globe_size", 60}} {
		if v, ok := field(d.key); ok {
			data.Set(d.key, IntV(Intval(v)))
		} else {
			data.Set(d.key, IntV(d.def))
		}
	}
	for _, c := range [][2]string{{"globe_color", "#66aaff"}, {"switcher_text_color", "#666"},
		{"switcher_arrow_color", "#666"}, {"switcher_border_color", "#ccc"}, {"switcher_background_color", "#fff"},
		{"switcher_background_shadow_color", "#efefef"}, {"switcher_background_hover_color", "#f0f0f0"},
		{"dropdown_text_color", "#000"}, {"dropdown_hover_color", "#fff"}, {"dropdown_background_color", "#eee"}} {
		// The hover color is saved when the background color is posted.
		guard := c[0]
		if guard == "switcher_background_hover_color" {
			guard = "switcher_background_color"
		}
		if _, ok := field(guard); ok {
			v, _ := field(c[0])
			data.Set(c[0], SanitizeHexColor(v))
		} else {
			data.Set(c[0], Str(c[1]))
		}
	}
	if v, ok := raw("custom_css"); ok {
		data.Set("custom_css", Str(s.KsesPost(v.String())))
	} else {
		data.Set("custom_css", Str(""))
	}
	text := func(key, def string, unslash bool) Value {
		var v Value
		var ok bool
		if unslash {
			v, ok = raw(key)
		} else {
			v, ok = field(key)
		}
		if !ok {
			return Str(def)
		}
		return s.sanitizeText(v)
	}
	data.Set("wrapper_selector", text("wrapper_selector", ".gtranslate_wrapper", true))
	data.Set("custom_domains_data", text("custom_domains_data", "", false))
	data.Set("select_language_label", text("select_language_label", "Select Language", true))

	menu := text("show_in_menu", "", false)
	registered := false
	for i := 0; i < s.NavMenus.Len(); i++ {
		k, _ := s.NavMenus.At(i)
		key := Str(k.S)
		if k.IsInt {
			key = IntV(k.I)
		}
		if Eq(menu, key) {
			registered = true
		}
	}
	if !registered {
		menu = Str("")
	}
	data.Set("show_in_menu", menu)

	choose := func(key, def string, allowed ...string) {
		v := text(key, def, false)
		if !InList(v, allowed...) {
			v = Str(def)
		}
		data.Set(key, v)
	}
	choose("floating_language_selector", "no", "no", "bottom_left", "bottom_right", "top_left", "top_right")
	def := text("default_language", "en", false)
	if !langKnown(def) {
		def = Str("en")
	}
	data.Set("default_language", def)
	choose("widget_look", "float", "float", "dropdown_with_flags", "popup", "popup_search", "dropdown", "flags",
		"flags_dropdown", "flags_name", "flags_code", "lang_names", "lang_codes", "globe")
	choose("flag_style", "2d", "2d", "3d")
	choose("float_switcher_open_direction", "top", "left", "right", "top", "bottom")
	choose("switcher_open_direction", "top", "top", "bottom")

	for _, c := range [][2]string{{"language_codes", savedCodes}, {"language_codes2", AllCodes}} {
		codes := Str(c[1])
		if v, ok := field(c[0]); ok && v.Truthy() {
			codes = s.sanitizeText(v)
		}
		var parts []Value
		for _, code := range strings.Split(codes.String(), ",") {
			parts = append(parts, Str(code))
		}
		if !allKnown(parts, isLang) {
			codes = Str(c[1])
		}
		data.Set(c[0], codes)
	}

	list := func(key string, known func(string) bool, fallback func() *Array) {
		out := fallback()
		if v, ok := field(key); ok && v.K == Arr {
			out = NewArray()
			for i := 0; i < v.A.Len(); i++ {
				k, item := v.A.At(i)
				out.SetKey(k, s.sanitizeText(item))
			}
			if !allKnown(out.Values(), known) {
				out = fallback()
			}
		}
		data.Set(key, ArrV(out))
	}
	single := func() *Array { a := NewArray(); a.Append(def); return a }
	list("incl_langs", isLang, single)
	list("fincl_langs", isLang, single)
	list("alt_flags", func(c string) bool {
		return c == "us" || c == "ca" || c == "br" || c == "mx" || c == "ar" || c == "co" || c == "qc"
	}, NewArray)

	return `<p style="color:red;">Changes Saved</p>`, data
}

//go:embed page.html
var pageTemplate string

// NonceField is wp_nonce_field( 'gtranslate-save' ) with the user's nonce.
func (s *Site) NonceField(nonce string) string {
	return `<input type="hidden" id="_wpnonce" name="_wpnonce" value="` + nonce +
		`" /><input type="hidden" name="_wp_http_referer" value="` + EscAttr(s.RequestURI) + `" />`
}

const (
	sp24 = "                        "
	sp28 = "                            "
	sp32 = "                                "
)

// langColumns is a language list of the settings page: four columns of
// 26 checkboxes, in the order of the stored codes.
func langColumns(codes []string, name, sortable string, names *Array) string {
	var b strings.Builder
	b.WriteString(sp24 + sp24)
	for i := 0; i*26 < len(langNames); i++ {
		b.WriteString(sp24 + `<ul style="list-style-type:none;width:25%;float:left;" class="` + sortable + "\">\n" + sp28)
		for j := i * 26; j < 26*(i+1); j++ {
			b.WriteString(sp28)
			if j < len(codes) {
				code := EscAttr(codes[j])
				b.WriteString(sp28 + `<li><input type="checkbox" onclick="RefreshDoWidgetCode()" onchange="RefreshDoWidgetCode()" id="` +
					name + code + `" name="` + name + `[]" value="` + code + `"><label for="` + name + code +
					`"><span class="en_names">` + EscHTML(get(names, codes[j]).String()) + "</span></label></li>\n" + sp28)
			}
			b.WriteString(sp28)
		}
		b.WriteString(sp24 + "</ul>\n" + sp24)
	}
	return b.String()
}

func boolJS(v Value) string {
	if v.Truthy() {
		return "true"
	}
	return "false"
}

// OptionsPage is GTranslate::options(): the settings page, after what a
// save printed, with the nonce field of the current user.
func (s *Site) OptionsPage(printed, nonceField string) string {
	d := s.Data()
	v := func(key string) Value { return get(d, key) }
	names := langLabels(false)
	codes := strings.Split(v("language_codes").String(), ",")
	codes2 := strings.Split(v("language_codes2").String(), ",")

	var options strings.Builder
	for _, code := range sortedCodes {
		selected := ""
		if EqS(v("default_language"), code) {
			selected = ` selected="selected"`
		}
		options.WriteString(`<option value="` + EscAttr(code) + `"` + selected + `>` + EscHTML(get(names, code).String()) + `</option>`)
	}

	menus := sp32 + sp32
	for i := 0; i < s.NavMenus.Len(); i++ {
		k, description := s.NavMenus.At(i)
		menus += sp32 + `<option value="` + EscAttr(k.String()) + `">` + EscHTML(description.String()) + "</option>\n" + sp32
	}
	menus += sp28

	domains := ""
	if data := v("custom_domains_data"); data.Truthy() {
		if decoded, ok := DecodeJSON(Stripslashes(data.String()), true); ok && decoded.K == Arr {
			for i := 0; i < decoded.A.Len(); i++ {
				k, domain := decoded.A.At(i)
				domains += `<tr class="lang_domain_row"><td>` + EscHTML(k.String()) + `</td><td>` + EscHTML(domain.String()) + `</td></tr>`
			}
		}
	}

	jsCodes := func(list []string) string {
		encoded, _ := EncodeJSON(ArrV(List(list...)))
		return encoded
	}
	jsCodes2 := "[]"
	if v("language_codes2").Truthy() {
		jsCodes2 = jsCodes(codes2)
	}

	var values strings.Builder
	values.WriteString("var gt_widget_look = '" + EscJS(v("widget_look").String()) + "';\n\n")
	for _, key := range []string{"pro_version", "enterprise_version", "custom_domains", "url_translation",
		"add_hreflang_tags", "email_translation", "email_translation_debug", "enable_cdn"} {
		values.WriteString("jQuery('#" + key + "').attr('checked', " + boolJS(v(key)) + ");\n")
	}
	for _, key := range []string{"select_language_label", "wrapper_selector", "show_in_menu",
		"floating_language_selector", "float_switcher_open_direction", "switcher_open_direction"} {
		values.WriteString("jQuery('#" + key + "').val('" + EscJS(v(key).String()) + "');\n")
	}
	for _, key := range []string{"native_language_names", "detect_browser_language", "add_new_line"} {
		values.WriteString("jQuery('#" + key + "').attr('checked', " + boolJS(v(key)) + ");\n")
	}
	keys := []string{"default_language", "widget_look", "flag_size", "flag_style", "switcher_text_color",
		"switcher_arrow_color", "switcher_border_color", "switcher_background_color",
		"switcher_background_shadow_color", "switcher_background_hover_color", "dropdown_text_color",
		"dropdown_hover_color", "dropdown_background_color", "globe_size", "globe_color"}
	for i, key := range keys {
		values.WriteString("jQuery('#" + key + "').val('" + EscJS(v(key).String()) + "');")
		if i < len(keys)-1 {
			values.WriteString("\n")
		}
	}

	var selected strings.Builder
	fincl, incl := v("fincl_langs").A.Values(), v("incl_langs").A.Values()
	if len(fincl) > 0 {
		selected.WriteString("jQuery.each(languages, function(i, val) {jQuery('#fincl_langs'+language_codes[i]).attr('checked', false);});")
	}
	if len(incl) > 0 {
		selected.WriteString("jQuery.each(languages, function(i, val) {jQuery('#incl_langs'+language_codes2[i]).attr('checked', false);});")
	}
	for _, lang := range fincl {
		selected.WriteString("jQuery('#fincl_langs" + EscJS(lang.String()) + "').attr('checked', true);")
	}
	for _, lang := range incl {
		selected.WriteString("jQuery('#incl_langs" + EscJS(lang.String()) + "').attr('checked', true);")
	}

	alts := ""
	altFlags := v("alt_flags")
	for _, flag := range altFlags.A.Values() {
		alts += "jQuery('#alt_" + EscJS(flag.String()) + "').attr('checked', true);"
	}

	plain := func(key string) string {
		if v(key).Truthy() {
			return "1"
		}
		return "0"
	}
	scheme := s.PluginURL
	if i := strings.Index(scheme, ":"); i >= 0 && (strings.EqualFold(scheme[:i], "http") || strings.EqualFold(scheme[:i], "https")) {
		scheme = scheme[i+1:]
	}

	fill := map[string]string{
		"logo":             s.EscURL(s.PluginURL + "/gt_logo.svg"),
		"saved":            printed,
		"action":           s.EscURL(s.AdminURL("options-general.php?page=" + PageSlug)),
		"default_language": options.String(),
		"menus":            menus,
		"fincl":            langColumns(codes, "fincl_langs", "connectedSortable1", names),
		"incl":             langColumns(codes2, "incl_langs", "connectedSortable2", names),
		"custom_css":       EscTextarea(v("custom_css").String()),
		"codes":            EscAttr(v("language_codes").String()),
		"codes2":           EscAttr(v("language_codes2").String()),
		"nonce":            nonceField,
		"domains":          domains,
		"domains_data":     EscAttr(Stripslashes(v("custom_domains_data").String())),
		"js_codes":         jsCodes(codes2),
		"js_codes2":        jsCodes2,
		"widgets_location": EscJS(scheme + "/js/"),
		"values":           values.String(),
		"selected":         selected.String(),
		"alts":             alts,
		"intercom":         EscJS(v("default_language").String()) + "', 'is_sub_directory': " + plain("pro_version") + ", 'is_sub_domain': " + plain("enterprise_version"),
	}
	for _, c := range []string{"switcher_text_color", "switcher_arrow_color", "switcher_border_color",
		"switcher_background_color", "switcher_background_shadow_color", "switcher_background_hover_color",
		"dropdown_text_color", "dropdown_hover_color", "dropdown_background_color", "globe_color"} {
		fill["h_"+c] = EscAttr(v(c).String())
	}
	for _, f := range []string{"us", "ca", "br", "mx", "ar", "co", "qc"} {
		fill["alt_"+f] = ""
		if altFlags.K == Arr && InList(Str(f), stringsOf(altFlags.A)...) {
			fill["alt_"+f] = "checked"
		}
	}

	var b strings.Builder
	rest := pageTemplate
	for {
		i := strings.Index(rest, "@@")
		if i < 0 {
			b.WriteString(rest)
			break
		}
		j := strings.Index(rest[i+2:], "@@")
		b.WriteString(rest[:i])
		b.WriteString(fill[rest[i+2:i+2+j]])
		rest = rest[i+2+j+2:]
	}
	return b.String()
}

func stringsOf(a *Array) []string {
	var out []string
	for _, v := range a.Values() {
		out = append(out, v.String())
	}
	return out
}
