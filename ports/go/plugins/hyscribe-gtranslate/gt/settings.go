// SPDX-License-Identifier: AGPL-3.0-or-later

package gt

import "strings"

// AllCodes is the language order load_defaults() gives a missing list.
const AllCodes = "af,sq,am,ar,hy,az,eu,be,bn,bs,bg,ca,ceb,ny,zh-CN,zh-TW,co,hr,cs,da,nl,en,eo,et,tl,fi,fr,fy,gl,ka,de,el,gu,ht,ha,haw,iw,hi,hmn,hu,is,ig,id,ga,it,ja,jw,kn,kk,km,ko,ku,ky,lo,la,lv,lt,lb,mk,mg,ms,ml,mt,mi,mr,mn,my,ne,no,ps,fa,pl,pt,pa,ro,ru,sm,gd,sr,st,sn,sd,si,sk,sl,so,es,su,sw,sv,tg,ta,te,th,tr,uk,ur,uz,vi,cy,xh,yi,yo,zu"

// savedCodes is the order the settings save gives an empty flag list.
const savedCodes = "af,sq,ar,hy,az,eu,be,bg,ca,zh-CN,zh-TW,hr,cs,da,nl,en,et,tl,fi,fr,gl,ka,de,el,ht,iw,hi,hu,is,id,ga,it,ja,ko,lv,lt,mk,ms,mt,no,fa,pl,pt,ro,ru,sr,sk,sl,es,sw,sv,th,tr,uk,ur,vi,cy,yi"

var defaultLangs = []string{"en", "es", "it", "pt", "de", "fr", "ru", "nl", "ar", "zh-CN"}

// looks is every widget look a shortcode may ask for.
var looks = []string{"float", "dropdown_with_flags", "dropdown", "flags_dropdown", "popup", "popup_search", "flags", "globe", "flags_code", "flags_name", "lang_names", "lang_codes"}

// LoadDefaults is GTranslate::load_defaults( $data ) over the stored
// option, with get_locale() for a missing default language.
func LoadDefaults(option Value, locale string) *Array {
	d := NewArray()
	if option.K == Arr {
		d = option.A.Copy()
	}
	or := func(key string, def Value) {
		if !d.Isset(key) {
			d.Set(key, def)
		}
	}
	for _, k := range []string{"pro_version", "enterprise_version"} {
		or(k, Str(""))
	}
	or("wrapper_selector", Str(".gtranslate_wrapper"))
	for _, k := range []string{"custom_domains", "custom_domains_data", "url_translation", "add_hreflang_tags", "email_translation", "email_translation_debug"} {
		or(k, Str(""))
	}
	if !d.Isset("show_in_menu") {
		primary, _ := d.Get("show_in_primary_menu")
		menu := ""
		if d.Isset("show_in_primary_menu") && Eq(primary, IntV(1)) {
			menu = "primary"
		}
		d.Set("show_in_menu", Str(menu))
	}
	or("floating_language_selector", Str("no"))
	if v, _ := d.Get("floating_language_selector"); v.K != Arr {
		d.Set("floating_language_selector", Str(strings.ReplaceAll(v.String(), "_sticky", "")))
	}
	for _, k := range []string{"native_language_names", "enable_cdn", "detect_browser_language"} {
		or(k, Str(""))
	}
	or("add_new_line", IntV(1))
	or("select_language_label", Str("Select Language"))
	or("custom_css", Str(""))
	if !d.Isset("default_language") {
		lang, ok := localeLanguages[locale]
		if !ok {
			lang = "en"
		}
		d.Set("default_language", Str(lang))
	}
	or("widget_look", Str("float"))
	or("flag_size", IntV(24))
	or("flag_style", Str("2d"))
	if v, _ := d.Get("globe_size"); d.Isset("globe_size") {
		d.Set("globe_size", IntV(Intval(v)))
	} else {
		d.Set("globe_size", IntV(60))
	}
	if v, _ := d.Get("globe_color"); d.Isset("globe_color") {
		d.Set("globe_color", SanitizeHexColor(v))
	} else {
		d.Set("globe_color", Str("#66aaff"))
	}
	or("incl_langs", ArrV(List(defaultLangs...)))
	or("fincl_langs", ArrV(List(defaultLangs...)))
	or("alt_flags", ArrV(NewArray()))
	for _, c := range [][2]string{
		{"switcher_text_color", "#666"}, {"switcher_arrow_color", "#666"}, {"switcher_border_color", "#ccc"},
		{"switcher_background_color", "#fff"}, {"switcher_background_shadow_color", "#efefef"},
		{"switcher_background_hover_color", "#fff"}, {"dropdown_text_color", "#000"},
		{"dropdown_hover_color", "#fff"}, {"dropdown_background_color", "#eee"},
		{"float_switcher_open_direction", "top"}, {"switcher_open_direction", "top"},
	} {
		or(c[0], Str(c[1]))
	}
	for _, k := range []string{"language_codes", "language_codes2"} {
		if v, _ := d.Get(k); d.Isset(k) && v.Truthy() {
			d.Set(k, v)
		} else {
			d.Set(k, Str(AllCodes))
		}
	}
	codes, _ := d.Get("language_codes")
	codes2, _ := d.Get("language_codes2")
	if len(codes.String()) < len(codes2.String()) {
		d.Set("language_codes", codes2)
	}
	return d
}

func get(d *Array, key string) Value {
	v, _ := d.Get(key)
	return v
}

// LoadSettings is GTranslate::load_settings( $data ): the settings the
// front end script reads, before the plugin trims them for a widget look.
func LoadSettings(d *Array) *Array {
	languages := get(d, "fincl_langs")
	dropdown := get(d, "incl_langs")
	if InList(get(d, "widget_look"), "dropdown", "globe", "lang_names", "lang_codes") {
		languages = dropdown
	}
	structure := "none"
	if get(d, "pro_version").Truthy() {
		structure = "sub_directory"
	} else if get(d, "enterprise_version").Truthy() {
		structure = "sub_domain"
	}
	domains := Value{}
	if get(d, "custom_domains").Truthy() {
		domains = get(d, "custom_domains_data")
	}
	g := NewArray()
	g.Set("default_language", get(d, "default_language"))
	g.Set("languages", languages)
	g.Set("dropdown_languages", dropdown)
	g.Set("url_structure", Str(structure))
	for _, k := range []string{"wrapper_selector", "globe_size", "globe_color", "flag_size", "flag_style"} {
		g.Set(k, get(d, k))
	}
	g.Set("custom_domains", domains)
	for _, k := range []string{"float_switcher_open_direction", "switcher_open_direction", "native_language_names",
		"add_new_line", "select_language_label", "detect_browser_language", "custom_css", "switcher_text_color",
		"switcher_arrow_color", "switcher_border_color", "switcher_background_color", "switcher_background_shadow_color",
		"switcher_background_hover_color", "dropdown_text_color", "dropdown_hover_color", "dropdown_background_color"} {
		g.Set(k, get(d, k))
	}
	alt := NewArray()
	if raw := get(d, "alt_flags"); raw.K == Arr {
		for _, country := range raw.A.Values() {
			for _, m := range [][3]string{{"us", "en", "usa"}, {"ca", "en", "canada"}, {"br", "pt", "brazil"},
				{"mx", "es", "mexico"}, {"ar", "es", "argentina"}, {"co", "es", "colombia"}, {"qc", "fr", "quebec"}} {
				if EqS(country, m[0]) {
					alt.Set(m[1], Str(m[2]))
					break
				}
			}
		}
	}
	g.Set("alt_flags", ArrV(alt))
	if domains.Truthy() {
		decoded, _ := DecodeJSON(Stripslashes(domains.String()), false)
		g.Set("custom_domains", decoded)
	}
	return g
}

// widgetKeys is the settings each look keeps, in the order printed.
var widgetKeys = map[string][]string{
	"float":               {"default_language", "languages", "url_structure", "native_language_names", "detect_browser_language", "flag_style", "wrapper_selector", "alt_flags", "custom_domains", "float_switcher_open_direction", "switcher_horizontal_position", "switcher_vertical_position", "custom_css"},
	"dropdown_with_flags": {"default_language", "languages", "url_structure", "native_language_names", "detect_browser_language", "flag_style", "flag_size", "wrapper_selector", "alt_flags", "custom_domains", "switcher_open_direction", "switcher_horizontal_position", "switcher_vertical_position", "switcher_text_color", "switcher_arrow_color", "switcher_border_color", "switcher_background_color", "switcher_background_shadow_color", "switcher_background_hover_color", "dropdown_text_color", "dropdown_hover_color", "dropdown_background_color", "custom_css"},
	"dropdown":            {"default_language", "languages", "url_structure", "native_language_names", "detect_browser_language", "wrapper_selector", "custom_domains", "select_language_label", "custom_css", "horizontal_position", "vertical_position"},
	"flags_dropdown":      {"default_language", "languages", "dropdown_languages", "url_structure", "native_language_names", "detect_browser_language", "add_new_line", "flag_style", "flag_size", "wrapper_selector", "alt_flags", "custom_domains", "custom_css", "horizontal_position", "vertical_position"},
	"flags":               {"default_language", "languages", "url_structure", "native_language_names", "detect_browser_language", "flag_style", "flag_size", "wrapper_selector", "alt_flags", "custom_domains", "custom_css", "horizontal_position", "vertical_position"},
	"globe":               {"default_language", "languages", "url_structure", "native_language_names", "detect_browser_language", "wrapper_selector", "flag_size", "globe_size", "alt_flags", "globe_color", "custom_domains", "custom_css", "horizontal_position", "vertical_position"},
	"lang_names":          {"default_language", "languages", "url_structure", "native_language_names", "detect_browser_language", "wrapper_selector", "custom_domains", "custom_css", "horizontal_position", "vertical_position"},
}

// baseKeys is what [gt-link]'s base script keeps.
var baseKeys = []string{"default_language", "languages", "url_structure", "native_language_names", "detect_browser_language", "flag_style", "flag_size", "alt_flags", "custom_domains", "custom_css"}

// keysFor is the switch over the widget look, loose as PHP's switch is.
func keysFor(look Value, all *Array) []string {
	for _, alias := range [][2]string{{"float", "float"}, {"dropdown_with_flags", "dropdown_with_flags"},
		{"dropdown", "dropdown"}, {"flags_dropdown", "flags_dropdown"}, {"popup", "flags"},
		{"popup_search", "flags"}, {"flags", "flags"}, {"flags_name", "flags"}, {"flags_code", "flags"},
		{"globe", "globe"}, {"lang_codes", "lang_names"}, {"lang_names", "lang_names"}} {
		if EqS(look, alias[0]) {
			return widgetKeys[alias[1]]
		}
	}
	keys := make([]string, all.Len())
	for i := range keys {
		k, _ := all.At(i)
		keys[i] = k.String()
	}
	return keys
}

// keep is the settings of keys that are set and not "", in that order.
func keep(from *Array, keys []string) *Array {
	out := NewArray()
	for _, k := range keys {
		if v, ok := from.Get(k); ok && v.K != Null && !(v.K == String && v.S == "") {
			out.Set(k, v)
		}
	}
	return out
}
