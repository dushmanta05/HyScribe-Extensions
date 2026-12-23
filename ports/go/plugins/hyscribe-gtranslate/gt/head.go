// SPDX-License-Identifier: AGPL-3.0-or-later

package gt

import "strings"

// Hooks is which of the plugin's conditional hooks its option turns on,
// as gtranslate.php decides when it loads.
type Hooks struct {
	Menu, Floating, InlineSelector, URLMeta, Hreflang bool
}

// WhichHooks reads the option as the plugin's load does.
func (s *Site) WhichHooks(admin bool) Hooks {
	d := s.Data()
	paid := get(d, "pro_version").Truthy() || get(d, "enterprise_version").Truthy()
	selector := get(d, "wrapper_selector")
	return Hooks{
		Menu:           get(d, "show_in_menu").Truthy(),
		Floating:       !EqS(get(d, "floating_language_selector"), "no") && !admin,
		InlineSelector: !EqS(selector, ".gtranslate_wrapper") && Str(strings.Trim(selector.String(), " \t\n\r\x00\x0B")).Truthy(),
		URLMeta:        get(d, "url_translation").Truthy() && paid,
		Hreflang:       get(d, "add_hreflang_tags").Truthy() && paid,
	}
}

// Footer is the plugin's wp_footer output: the floating selector, then the
// selector for a wrapper of the site's own, each through wp_kses_post().
func (s *Site) Footer(admin bool) Output {
	h := s.WhichHooks(admin)
	var out Output
	if h.Floating {
		o := s.WidgetCode(nil)
		out.HTML += s.KsesPost(o.HTML)
		out.Scripts += o.Scripts
	}
	if h.InlineSelector {
		atts := NewArray()
		atts.Set("position", Str("inline"))
		o := s.WidgetCode(atts)
		out.HTML += s.KsesPost(o.HTML)
		out.Scripts += o.Scripts
	}
	return out
}

// Head is the plugin's wp_head output at priority 1: the URL translation
// meta and the hreflang links of the paid plans. httpHost stands in for
// $_SERVER['HTTP_HOST'].
func (s *Site) Head(httpHost string) string {
	h := s.WhichHooks(false)
	out := ""
	if h.URLMeta {
		out += `<meta name="uri-translation" content="on" />`
	}
	if h.Hreflang {
		out += s.hreflang(httpHost)
	}
	return out
}

func hreflangCode(lang string) string {
	switch lang {
	case "iw":
		return "he"
	case "jw":
		return "jv"
	}
	return lang
}

// ireplace is str_ireplace() of one search over an ASCII subject.
func ireplace(subject, search, replace string) string {
	if search == "" {
		return subject
	}
	lower, find := strings.ToLower(subject), strings.ToLower(search)
	var b strings.Builder
	for {
		i := strings.Index(lower, find)
		if i < 0 {
			b.WriteString(subject)
			return b.String()
		}
		b.WriteString(subject[:i])
		b.WriteString(replace)
		subject, lower = subject[i+len(search):], lower[i+len(find):]
	}
}

func (s *Site) hreflang(httpHost string) string {
	scheme, host := urlScheme(s.HomeURL), urlHost(s.HomeURL)
	if scheme == "" || host == "" {
		return ""
	}
	d := s.Data()
	look := get(d, "widget_look")
	var enabled []Value
	switch {
	case InList(look, "flags", "float", "dropdown_with_flags", "flags_name", "flags_code", "popup", "popup_search"):
		enabled = get(d, "fincl_langs").A.Values()
	case EqS(look, "flags_dropdown"):
		seen := map[string]bool{}
		for _, list := range []Value{get(d, "fincl_langs"), get(d, "incl_langs")} {
			for _, lang := range list.A.Values() {
				if !seen[lang.String()] {
					seen[lang.String()] = true
					enabled = append(enabled, lang)
				}
			}
		}
	default:
		enabled = get(d, "incl_langs").A.Values()
	}
	current := scheme + "://" + host + "/" + strings.TrimLeft(s.AddQueryArg(s.RequestURI), "/")
	link := func(lang, href string) string {
		return `<link rel="alternate" hreflang="` + EscAttr(hreflangCode(lang)) + `" href="` + s.EscURL(href) + `" />` + "\n"
	}
	def := get(d, "default_language")
	out := link(def.String(), current)
	domain := strings.ReplaceAll(httpHost, "www.", "")
	var domains *Array
	if get(d, "custom_domains").Truthy() && get(d, "custom_domains_data").Truthy() {
		decoded, _ := DecodeJSON(Stripslashes(get(d, "custom_domains_data").String()), true)
		domains = decoded.A
	}
	for _, lang := range enabled {
		code := lang.String()
		href := ""
		switch {
		case get(d, "enterprise_version").Truthy():
			target := code + "." + domain
			if custom, ok := domains.Get(code); ok && custom.K != Null {
				target = custom.String()
			}
			href = ireplace(current, "://"+httpHost, "://"+target)
		case get(d, "pro_version").Truthy():
			href = ireplace(current, "://"+httpHost, "://"+httpHost+"/"+code)
		}
		if href != "" && !Eq(lang, def) {
			out += link(code, href)
		}
	}
	return out
}
