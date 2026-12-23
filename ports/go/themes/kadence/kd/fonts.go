// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

func init() {
	action("wp_head", 89, 0, func([]V) { frontendGfonts() })
}

// googleFonts is Kadence_CSS::$google_fonts: family => fontfamily, fontvariants, fontsubsets.
func googleFonts() V { return once("google_fonts", NewArray) }

var headings = []string{"h1_font", "h2_font", "h3_font", "h4_font", "h5_font", "h6_font"}

// inValues is in_array( $needle, $haystack, true ).
func inValues(needle, haystack V) bool {
	for _, x := range haystack.Values() {
		if Same(x, needle) {
			return true
		}
	}
	return false
}

func listOf(values ...V) V {
	a := NewArray()
	for _, v := range values {
		a.Push(v)
	}
	return a
}

// addGoogleFont is Kadence_CSS::maybe_add_google_font( $font, $full ).
func addGoogleFont(font V, full string) {
	variant := font.Get("variant")
	headingInherit := SubOption("heading_font", "family").Is("inherit")
	var add V
	switch {
	case full == "headers":
		add = NewArray()
		if Truthy(variant) && variant.IsArray() {
			for _, h := range headings {
				v := SubOption(h, "variant")
				if inValues(v, variant) && !inValues(v, add) {
					add.Push(v)
				}
			}
		}
		if Empty(add) {
			add = variant
		}
	case full == "body" && headingInherit:
		add = listOf(variant)
		if Truthy(variant) && !variant.IsArray() {
			for _, h := range headings {
				if v := SubOption(h, "variant"); !inValues(v, listOf(variant)) && !inValues(v, add) {
					add.Push(v)
				}
			}
		}
	case full == "body":
		add = listOf(variant, S("700"))
	}
	if full == "body" && On("load_base_italic") {
		italic := NewArray()
		for _, v := range add.Values() {
			if v.Is("italic") {
				italic.Push(v)
				italic.Push(S("regular"))
			} else {
				base := strings.TrimRight(v.String(), "italc")
				italic.Push(S(base))
				italic.Push(S(base + "italic"))
			}
		}
		add = italic
	}
	fonts := googleFonts()
	family := font.Get("family").String()
	if !fonts.Exists(family) {
		variants := NewArray()
		switch {
		case full != "":
			if add.IsArray() {
				variants = add.Copy()
			}
		case Truthy(variant):
			variants = listOf(variant.Copy())
		}
		subsets := NewArray()
		if s := font.Get("subset"); Truthy(s) {
			subsets.Push(s.Copy())
		}
		fonts.Set(family, Map("fontfamily", font.Get("family"), "fontvariants", variants, "fontsubsets", subsets))
		return
	}
	have := fonts.At(family, "fontvariants")
	if full != "" {
		for _, v := range add.Values() {
			if !inValues(v, have) {
				have.Push(v)
			}
		}
	} else if !inValues(variant, have) {
		have.Push(variant)
	}
}

// addGoogleVariant is Kadence_CSS::maybe_add_google_variant() for a font
// that inherits its family: its variant joins the base font's.
func addGoogleVariant(font V) {
	variant := font.Get("variant")
	if Empty(variant) {
		return
	}
	parent := SubOption("base_font")
	if !Same(parent.Get("google"), B(true)) {
		return
	}
	// PHP stops on a fatal error where the base font is not listed yet.
	if have := googleFonts().At(parent.Get("family").String(), "fontvariants"); have.IsArray() && !inValues(variant, have) {
		have.Push(variant)
	}
}

var googleSubsets = []string{"latin-ext", "cyrillic", "cyrillic-ext", "greek", "greek-ext", "vietnamese", "arabic", "khmer",
	"chinese", "chinese-simplified", "tamil", "bengali", "devanagari", "hebrew", "korean", "thai", "telugu"}

// implode is implode( $glue, $values ).
func implode(glue string, values V) string {
	parts := make([]string, 0, values.Len())
	for _, v := range values.Values() {
		parts = append(parts, v.String())
	}
	return strings.Join(parts, glue)
}

// inLoose is in_array( $needle, $haystack ) without strict.
func inLoose(needle V, haystack V) bool {
	for _, x := range haystack.Values() {
		if Loose(needle, x) {
			return true
		}
	}
	return false
}

// googleFontsURL is get_google_fonts_url( $google_fonts, $font_set ).
func googleFontsURL(fonts V, set string) string {
	fonts = applyFilters("kadence_theme_google_fonts_array", fonts, S(set))
	if Empty(fonts) || !Truthy(applyFilters("kadence_print_google_fonts", B(true))) {
		return ""
	}
	link := ""
	add := NewArray()
	for _, f := range fonts.Values() {
		if Empty(f.Get("fontfamily")) {
			continue
		}
		if link != "" {
			link += "%7C"
		}
		link += f.Get("fontfamily").String()
		if v := f.Get("fontvariants"); Truthy(v) {
			link += ":" + implode(",", v)
		}
		if s := f.Get("fontsubsets"); Truthy(s) && s.IsArray() {
			for _, sub := range s.Values() {
				if Truthy(sub) && !inLoose(sub, add) {
					add.Push(sub)
				}
			}
		}
	}
	if link == "" {
		return ""
	}
	args := Map("family", link)
	if subsets := Option("google_subsets"); Truthy(subsets) {
		for i, k := range keysOf(subsets) {
			if Truthy(subsets.A.Vals[i]) && inStrings(k, googleSubsets) {
				if k == "chinese" {
					k = "chinese-traditional"
				}
				if !inLoose(S(k), add) {
					add.Push(S(k))
				}
			}
		}
		if Truthy(add) {
			args.Set("subset", S(implode(",", add)))
		}
	}
	if Truthy(applyFilters("kadence_display_swap_google_fonts", B(true))) {
		args.Set("display", S("swap"))
	}
	return addQueryArgs(applyFilters("kadence_theme_google_fonts_query_args", args), "https://fonts.googleapis.com/css")
}

// addQueryArgs is add_query_arg( $args, $url ) on a URL without a query: the
// values are not encoded, as build_query() leaves them.
func addQueryArgs(args V, url string) string {
	var parts []string
	for i, k := range keysOf(args) {
		v := args.A.Vals[i]
		if v.K == Null || Same(v, B(false)) {
			continue
		}
		parts = append(parts, k+"="+v.String())
	}
	if len(parts) == 0 {
		return url
	}
	return url + "?" + strings.Join(parts, "&")
}

// frontendGfonts is frontend_gfonts() on wp_head at 89 without Kadence
// Blocks: the fonts link as wp_print_styles() prints a remote stylesheet.
// The local fonts option, which downloads the fonts, is left out.
func frontendGfonts() {
	fonts := googleFonts()
	if Empty(fonts) {
		return
	}
	url := googleFontsURL(fonts, "gfonts")
	if url == "" || On("load_fonts_local") {
		return
	}
	handle := "kadence-fonts-gfonts"
	href := tag("esc_url", applyFilters("style_loader_src", S(url), S(handle)))
	link := "<link rel='stylesheet' id='" + handle + "-css' href='" + href + "' media='all' />\n"
	w(applyFilters("style_loader_tag", S(link), S(handle), S(href), S("all")).String())
}
