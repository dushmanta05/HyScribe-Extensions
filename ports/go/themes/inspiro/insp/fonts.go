// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import "strings"

// The typography settings whose fonts Inspiro_Fonts_Manager loads, in its order.
var fontSettings = []string{
	"body", "logo", "headings", "slider-title", "slider-text", "slider-button", "mainmenu", "mobilemenu",
}

// fonts are Inspiro_Fonts_Manager::$fonts after add_theme_fonts(): each family's variants.
func fonts() V {
	list := NewArray()
	used := map[string]bool{}
	for _, s := range fontSettings {
		family := Mod(s + "-font-family")
		used[family.String()] = family.K == Str
		addFont(list, family, Mod(s+"-font-variant"))
	}
	for _, d := range [][2]string{{"'Inter', sans-serif", "200,300,500,600"}, {"'Onest', sans-serif", "600"}} {
		if used[d[0]] {
			addFont(list, S(d[0]), S(d[1]))
		}
	}
	return list
}

// addFont is Inspiro_Fonts_Manager::add_font().
func addFont(list, name, variants V) {
	if Loose(S("inherit"), name) {
		return
	}
	if variants.K != Arr {
		variants = List(strings.Split(strings.ReplaceAll(variants.String(), "italic", "i"), ",")...)
	}
	for i, v := range variants.Values() {
		if Loose(S("inherit"), v) {
			variants = variants.Copy()
			variants.Unset(variants.A.Keys[i])
			found := false
			for _, x := range variants.Values() {
				found = found || Loose(I(400), x)
			}
			if !found {
				variants.Push(I(400))
			}
			break
		}
	}
	key := name.String()
	if name.K == Bool {
		key = itoa(name.Int())
	}
	if list.Exists(key) {
		have := list.Get(key).Get("variants")
		for _, v := range variants.Values() {
			found := false
			for _, x := range have.Values() {
				found = found || Loose(v, x)
			}
			if !found {
				have.Push(v)
			}
		}
		return
	}
	list.Set(key, Map("variants", variants.Copy()))
}

// fontsURL is the stylesheet render_fonts() queues as inspiro-google-fonts:
// the Google Fonts URL, which PHP also falls back to when it cannot keep the fonts locally.
func fontsURL() string {
	return once("fonts_url", func() V {
		do("inspiro/get_fonts")
		list := applyFilters("inspiro/render_fonts", applyFilters("inspiro/add_fonts", fonts()))
		google := NewArray()
		var subsets []string
		system := systemFonts()
		for i, name := range list.A.Keys {
			if name == "" || name == "0" || system.Isset(name) {
				continue
			}
			google.Set(name, list.A.Vals[i].Get("variants"))
			if subset := applyFilters("inspiro/font_subset", S(""), S(name)); Truthy(subset) {
				subsets = append(subsets, subset.String())
			}
		}
		return S(googleFontsURL(applyFilters("inspiro/google_fonts_selected", google), subsets))
	}).String()
}

// googleFontsURL is Inspiro_Fonts_Manager::google_fonts_url().
func googleFontsURL(fonts V, subsets []string) string {
	if fonts.K != Arr {
		return ""
	}
	var family []string
	for i, name := range fonts.A.Keys {
		name = strings.ReplaceAll(name, " ", "+")
		weight := fonts.A.Vals[i]
		if Empty(weight) {
			family = append(family, strings.TrimSpace(name))
			continue
		}
		weights := weight.String()
		if weight.K == Arr {
			parts := make([]string, 0, weight.Len())
			for _, v := range weight.Values() {
				parts = append(parts, v.String())
			}
			weights = strings.Join(parts, ",")
		}
		first, _, _ := strings.Cut(name, ",")
		first = strings.ReplaceAll(first, "'", "")
		family = append(family, strings.TrimSpace(first+":"+rawurlencode(strings.TrimSpace(weights))))
	}
	if len(family) == 0 {
		return ""
	}
	query := "family=" + strings.Join(family, "|")
	if len(subsets) > 0 {
		query += "&subset=" + rawurlencode(strings.TrimSpace(strings.Join(subsets, ",")))
	}
	return "https://fonts.googleapis.com/css?" + query + "&display=swap"
}

// fontsLink prints the stylesheet tag WordPress prints for inspiro-google-fonts.
func fontsLink() {
	u := fontsURL()
	if u == "" {
		return
	}
	href := escURLValue(u + "&ver=" + Version)
	w("<link rel='stylesheet' id='inspiro-google-fonts-css' href='", href, "' media='all' />\n")
}
