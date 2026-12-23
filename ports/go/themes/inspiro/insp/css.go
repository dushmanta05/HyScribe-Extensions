// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import "strings"

// headerVars are the settings of inspiro_header_style() whose variable has another name.
var headerVars = map[string]string{
	"color_menu_item":                "color_header_menu_color",
	"color_menu_item_hover":          "color_header_menu_color_hover",
	"color_menu_background_scroll":   "color-menu-background-scroll",
	"hero_color_only_hero_title":     "color_only_hero_title",
	"header_button_text_color":       "header_button_textcolor",
	"header_button_text_color_hover": "header_button_textcolor_hover",
	"header_button_bg_color_hover":   "header_button_bgcolor_hover",
}

// headerStyle is inspiro_header_style(), the custom header's wp-head-callback.
func headerStyle() {
	values := map[string]V{}
	for _, name := range []string{"color_general_h_tags", "color_general_h1_tag", "color_general_h2_tag", "color_general_h3_tag", "color_general_h4_tag", "color_general_h5_tag", "color_general_h6_tag", "color_general_page_title", "color_general_post_title", "color_general_entry_title", "color_general_link_content", "color_general_link_hover_content", "color_general_entry_excerpt_text", "color_general_entry_content_text", "color_header_custom_logo_text", "color_header_custom_logo_hover_text", "color_header_tagline", "color_menu_search_icon_btn", "color_menu_hamburger_btn", "color_menu_background", "hero_gradient_opacity_control", "color_scroll_to_content_arrow", "color_sidebar_widgets_background", "color_sidebar_widgets_title", "color_sidebar_widgets_text", "color_sidebar_widgets_link", "color_footer_background", "color_footer_text", "color_footer_copyright_text"} {
		values[name] = Mod(name)
	}
	for name, mod := range headerVars {
		values[name] = Mod(mod)
	}
	text := headerTextColor()
	if text == "" {
		text = "#fff"
	}
	values["header_text_color"] = S(text)
	v := func(name string) V { return values[name] }
	w("\t\t<style id=\"inspiro-custom-header-styles\">\n\t\t\t")
	if v("header_text_color").Is("blank") {
		w("\t\t\t.site-title,\n\t\t\t.site-description {\n\t\t\t\tposition: absolute;\n\t\t\t\tclip: rect(1px, 1px, 1px, 1px);\n\t\t\t}\n\n\t\t\t")
	} else {
		w("\t\t\t.site-title a,\n\t\t\t.colors-dark .site-title a,\n\t\t\t.site-title a,\n\t\t\tbody.has-header-image .site-title a,\n\t\t\tbody.has-header-video .site-title a,\n\t\t\tbody.has-header-image.colors-dark .site-title a,\n\t\t\tbody.has-header-video.colors-dark .site-title a,\n\t\t\tbody.has-header-image .site-title a,\n\t\t\tbody.has-header-video .site-title a,\n\t\t\t.site-description,\n\t\t\t.colors-dark .site-description,\n\t\t\t.site-description,\n\t\t\tbody.has-header-image .site-description,\n\t\t\tbody.has-header-video .site-description,\n\t\t\tbody.has-header-image.colors-dark .site-description,\n\t\t\tbody.has-header-video.colors-dark .site-description,\n\t\t\tbody.has-header-image .site-description,\n\t\t\tbody.has-header-video .site-description {\n\t\t\t\tcolor: ")
		w(hashHex(v("header_text_color")))
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("header_button_text_color").Is("blank") {
		w("\t\t\t.custom-header-button {\n\t\t\t\tcolor: ")
		w(hashHex(v("header_button_text_color")))
		w(";\n\t\t\t\tborder-color: ")
		w(hashHex(v("header_button_text_color")))
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("header_button_text_color_hover").Is("blank") {
		w("\t\t\t.custom-header-button:hover {\n\t\t\t\tcolor: ")
		w(hashHex(v("header_button_text_color_hover")))
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("header_button_bg_color_hover").Is("#0bb4aa") {
		w("\t\t\t.custom-header-button:hover {\n\t\t\t\tbackground-color: ")
		w(hashHex(v("header_button_bg_color_hover")))
		w(" !important;\n\t\t\t\tborder-color: ")
		w(hashHex(v("header_button_bg_color_hover")))
		w(" !important;\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("hero_color_only_hero_title").Is("") {
		w("\t\t\t.site-title a,\n\t\t\t.site-branding-text .site-title a,\n\t\t\tbody.has-header-image .site-title a {\n\t\t\t\tcolor: ")
		w(hashHex(v("hero_color_only_hero_title")))
		w("\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_menu_background").Is("#101010") {
		w("\t\t\t.navbar {\n\t\t\t\tbackground-color: ")
		w(hashHex(v("color_menu_background")))
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_menu_background_scroll").Is("blank") {
		w("\t\t\t.headroom--not-top .navbar,\n\t\t\t.has-header-image.home.blog .headroom--not-top .navbar,\n\t\t\t.has-header-image.inspiro-front-page .headroom--not-top .navbar,\n\t\t\t.has-header-video.home.blog .headroom--not-top .navbar,\n\t\t\t.has-header-video.inspiro-front-page .headroom--not-top .navbar {\n\t\t\t\tbackground-color: ")
		w(hashHex(v("color_menu_background_scroll")))
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_menu_search_icon_btn").Is("#ffffff") {
		w("\t\t\t.sb-search .sb-search-button-open .sb-icon-search .svg-icon,\n\t\t\t.sb-search .sb-search-button-close .sb-icon-search .svg-icon {\n\t\t\t\tfill: ")
		w(v("color_menu_search_icon_btn").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n            ")
	if !v("color_menu_item").Is("#ffffff") {
		w("            .navbar a {\n                color: ")
		w(v("color_menu_item").String())
		w(";\n            }\n            .navbar-nav .menu-item-has-children .svg-icon {\n                fill: ")
		w(v("color_menu_item").String())
		w(";\n            }\n\n            ")
	}
	w("\n            ")
	if !v("color_menu_item_hover").Is("#ffffff") {
		w("            .navbar-nav > li.current-menu-item > a, .navbar-nav > li.current_page_item > a, .navbar-nav > li.current-menu-parent > a {\n                border-bottom-color: ")
		w(v("color_menu_item_hover").String())
		w(";\n            }\n            .navbar-nav > li > a:hover {\n                color: ")
		w(v("color_menu_item_hover").String())
		w(";\n            }\n\n            ")
	}
	w("\n\t\t\t")
	if !v("color_menu_hamburger_btn").Is("#ffffff") {
		w("\t\t\t.navbar-toggle .icon-bar {\n\t\t\t\tbackground: ")
		w(v("color_menu_hamburger_btn").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_header_custom_logo_text").Is("#ffffff") && !Mod("custom_logo_text").Is("") {
		w("\t\t\ta.custom-logo-text {\n\t\t\t\tcolor: ")
		w(v("color_header_custom_logo_text").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_header_custom_logo_hover_text").Is("") {
		w("\t\t\ta.custom-logo-text:hover {\n\t\t\t\tcolor: ")
		w(v("color_header_custom_logo_hover_text").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_header_tagline").Is("") {
		w("\t\t\t.header-logo-wrapper .header-tagline {\n\t\t\t\tcolor: ")
		w(v("color_header_tagline").String())
		w(";\n\t\t\t\topacity: 1;\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	w("\n\n\t\t\t/* hero section */\n\t\t\t")
	if !v("color_scroll_to_content_arrow").Is("") {
		w("\t\t\t#scroll-to-content:before {\n\t\t\t\tborder-color: ")
		w(v("color_scroll_to_content_arrow").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("hero_gradient_opacity_control").Is("") {
		w("\t\t\t.has-header-image .custom-header-media:before {\n\t\t\t\tbackground-image: linear-gradient(to bottom,\n\t\t\t\trgba(0, 0, 0, ")
		w(v("hero_gradient_opacity_control").String())
		w(") 0%,\n\t\t\t\trgba(0, 0, 0, 0.5) 100%);\n\n\t\t\t\t/*background-image: linear-gradient(to bottom, rgba(0, 0, 0, .7) 0%, rgba(0, 0, 0, 0.5) 100%)*/\n\t\t\t}\n\n\n\t\t\t")
	}
	w("\n\n\t\t\t/* content */\n\t\t\t")
	if !v("color_general_link_content").Is("") {
		w("\t\t\t.entry-content a:not(.wp-element-button),\n\t\t\t.entry-summary a, .comment-content a, .posts-navigation a {\n\t\t\t\tcolor: ")
		w(v("color_general_link_content").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_link_hover_content").Is("") {
		w("\t\t\t.entry-content a:not(.wp-element-button):hover,\n\t\t\t.entry-summary a:hover, .comment-content a:hover, .posts-navigation a:hover {\n\t\t\t\tcolor: ")
		w(v("color_general_link_hover_content").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	w("\n\n\t\t\t/* sidebar */\n\t\t\t")
	if !v("color_sidebar_widgets_background").Is("#101010") {
		w("\t\t\t.side-nav__scrollable-container {\n\t\t\t\tbackground: ")
		w(v("color_sidebar_widgets_background").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_sidebar_widgets_text").Is("#78787f") {
		w("\t\t\t.side-nav__scrollable-container {\n\t\t\t\tcolor: ")
		w(v("color_sidebar_widgets_text").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_sidebar_widgets_title").Is("#ffffff") {
		w("\t\t\t.side-nav h2.wp-block-heading,\n\t\t\t.side-nav .widget .title {\n\t\t\t\tcolor: ")
		w(v("color_sidebar_widgets_title").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_sidebar_widgets_link").Is("#0bb4aa") {
		w("\t\t\t:root :where(.side-nav__wrap a:where(:not(.wp-element-button))) {\n\t\t\t\tcolor: ")
		w(v("color_sidebar_widgets_link").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\n\t\t\t/* footer */\n\t\t\t")
	if !v("color_footer_background").Is("#101010") {
		w("\t\t\t.site-footer {\n\t\t\t\tbackground-color: ")
		w(hashHex(v("color_footer_background")))
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_footer_text").Is("#78787f") {
		w("\t\t\t.site-footer {\n\t\t\t\tcolor: ")
		w(hashHex(v("color_footer_text")))
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_footer_copyright_text").Is("#ffffff") {
		w("\t\t\t.site-footer .copyright span:first-child {\n\t\t\t\tcolor: ")
		w(v("color_footer_copyright_text").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\n\t\t\t/* general */\n\t\t\t")
	if !v("color_general_h_tags").Is("") {
		w("\t\t\th1, h2, h3, h4, h5, h6 {\n\t\t\t\tcolor: ")
		w(v("color_general_h_tags").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_h1_tag").Is("") {
		w("\t\t\th1 {\n\t\t\t\tcolor: ")
		w(v("color_general_h1_tag").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_h2_tag").Is("") {
		w("\t\t\th2 {\n\t\t\t\tcolor: ")
		w(v("color_general_h2_tag").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_h3_tag").Is("") {
		w("\t\t\th3 {\n\t\t\t\tcolor: ")
		w(v("color_general_h3_tag").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_h4_tag").Is("") {
		w("\t\t\th4 {\n\t\t\t\tcolor: ")
		w(v("color_general_h4_tag").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_h5_tag").Is("") {
		w("\t\t\th5 {\n\t\t\t\tcolor: ")
		w(v("color_general_h5_tag").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_h6_tag").Is("") {
		w("\t\t\th6 {\n\t\t\t\tcolor: ")
		w(v("color_general_h6_tag").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_page_title").Is("") {
		w("\t\t\t.page .entry-title,\n\t\t\t.page.colors-dark .entry-title,\n\t\t\t.page.colors-custom .entry-title {\n\t\t\t\tcolor: ")
		w(v("color_general_page_title").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_post_title").Is("") {
		w("\t\t\t.single-post .entry-title,\n\t\t\t.single-post.colors-dark .entry-title,\n\t\t\t.single-post.colors-custom .entry-title {\n\t\t\t\tcolor: ")
		w(v("color_general_post_title").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_entry_excerpt_text").Is("") {
		w("\t\t\t.entry-summary > p {\n\t\t\t\tcolor: ")
		w(v("color_general_entry_excerpt_text").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\n\t\t\t")
	if !v("color_general_entry_content_text").Is("") {
		w("\t\t\t.entry-content {\n\t\t\t\tcolor: ")
		w(v("color_general_entry_content_text").String())
		w(";\n\t\t\t}\n\n\t\t\t")
	}
	w("\t\t</style>\n\t\t")
}

// palettes are inspiro_get_color_palettes(), after its filter.
func palettes() V {
	return once("palettes", func() V {
		p, _ := DecodeJSON(palettesJSON)
		return applyFilters("inspiro_color_palettes", p)
	})
}

// paletteColor is inspiro_get_palette_color( $key ).
func paletteColor(key string) string {
	id := themeMod("color_palette", S("default")).String()
	all := palettes()
	if !all.Isset(id) {
		id = "default"
	}
	if c := all.At(id, "colors", key); c.K != Null {
		return c.String()
	}
	return all.At("default", "colors", "primary").String()
}

// paletteCSS is inspiro_palette_colors_css().
func paletteCSS() string {
	var css string
	if ModIs("colorscheme", "custom") {
		hex := Mod("colorscheme_hex").String()
		css = "\n/**\n * Inspiro Lite: Custom Color Scheme\n */\n\n:root {\n    --inspiro-primary-color: " + hex +
			";\n    --inspiro-secondary-color: " + hex + ";\n    --inspiro-tertiary-color: " + hex +
			";\n    --inspiro-accent-color: " + hex + ";\n}\n\nbody {\n    --wp--preset--color--secondary: " + hex + ";\n}\n"
	} else {
		primary := paletteColor("primary")
		css = "\n/**\n * Inspiro Lite: Palette Color Scheme\n */\n\n:root {\n    --inspiro-primary-color: " + primary +
			";\n    --inspiro-secondary-color: " + paletteColor("secondary") + ";\n    --inspiro-tertiary-color: " + paletteColor("tertiary") +
			";\n    --inspiro-accent-color: " + paletteColor("accent") + ";\n}\n\nbody {\n    --wp--preset--color--secondary: " + primary + ";\n}\n"
	}
	return applyFilters("inspiro_palette_colors_css", S(css)).String()
}

// colorsCSSWrap is Inspiro_Enqueue_Scripts::colors_css_wrap().
func colorsCSSWrap() {
	w("\t\t\t<style type=\"text/css\" id=\"custom-theme-colors\" data-hex=\"", EscHTML(Mod("colorscheme_hex").String()),
		"\" data-palette=\"", EscHTML(themeMod("color_palette", S("default")).String()),
		"\" data-scheme=\"", EscHTML(Mod("colorscheme").String()), "\">\n\t\t\t\t", paletteCSS(), "\t\t\t</style>\n\t\t\t")
}

// systemFonts are Inspiro_Font_Family_Manager::get_system_fonts().
func systemFonts() V {
	return once("system_fonts", func() V {
		f, _ := DecodeJSON(systemFontsJSON)
		return f
	})
}

// fontStack is inspiro_get_font_stacks().
func fontStack(font V) V {
	fonts := systemFonts()
	if fonts.Exists(font.String()) && font.K != Arr && fonts.Get(font.String()).Isset("stack") {
		return fonts.Get(font.String()).Get("stack")
	}
	return font
}

// cssSelectors are what Inspiro adds to inspiro/dynamic_theme_css/selectors, in its files' order.
func cssSelectors(in V) V {
	s := in.Copy()
	if s.K != Arr {
		s = NewArray()
	}
	pairs := []string{
		"typo-body", "body, button, input, select, textarea",
		"body-font-size-media", desktop782,
		"typo-logo", "body:not(.wp-custom-logo) a.custom-logo-text",
		"logo-tablet-media", tablet, "logo-desktop-media", desktop1025,
		"typo-headings", "h1, h2, h3, h4, h5, h6, .home.blog .entry-title, .page .entry-title, .page-title, #comments>h3, #respond>h3, .wp-block-button a, .entry-footer",
		"typo-heading1", ".home.blog .entry-title, .single .entry-title, .single .entry-cover-image .entry-header .entry-title",
		"heading1-tablet-media", tablet, "heading1-desktop-media", desktop1025,
		"typo-page-title", ".page .entry-title, .page-title, .page .entry-cover-image .entry-header .entry-title",
		"page-title-tablet-media", tablet, "page-title-desktop-media", desktop1025,
		"typo-h1-content", ".entry-content h1, .widget-area h1, h1:not(.entry-title):not(.page-title):not(.site-title)",
		"h1-content-tablet-media", tablet, "h1-content-desktop-media", desktop1025,
	}
	for n := 2; n <= 6; n++ {
		h := "h" + itoa(int64(n))
		pairs = append(pairs, "typo-heading"+itoa(int64(n)), ".entry-content "+h+", .page-content "+h+", .comment-content "+h)
	}
	pairs = append(pairs,
		"typo-slider-title", ".site-title", "slider-title-font-size-media", desktop782,
		"typo-slider-text", ".site-description", "slider-text-font-size-media", desktop782,
		"typo-slider-button", ".custom-header-button", "slider-button-font-size-media", desktop782,
		"typo-mainmenu", ".navbar-nav a", "mainmenu-font-size-media", desktop782,
		"typo-mobilemenu-media", "@media screen and (max-width: 64em)", "typo-mobilemenu", ".navbar-nav li a",
	)
	for i := 0; i+1 < len(pairs); i += 2 {
		s.Set(pairs[i], S(pairs[i+1]))
	}
	return s
}

const (
	desktop782  = "@media screen and (min-width: 782px)"
	desktop1025 = "@media screen and (min-width: 1025px)"
	tablet      = "@media screen and (min-width: 641px) and (max-width: 1024px)"
)

// prop is inspiro_get_prop( $selectors, $key ).
func prop(a V, key string) V {
	v := a.Get(key)
	if v.K == Bool && v.I == 0 {
		return B(false)
	}
	return v
}

// css builds the dynamic CSS as Inspiro's files do.
type css struct{ b strings.Builder }

func (c *css) add(parts ...string) {
	for _, p := range parts {
		c.b.WriteString(p)
	}
}

// decl adds "name: value;" when value is set and not inherit.
func (c *css) decl(name string, v V) {
	if !Empty(v) && !v.Is("inherit") {
		c.add(name, ": ", v.String(), ";\n")
	}
}

// size adds "font-size: Npx;" when absint( value ) is within the range.
func (c *css) size(v V, lo, hi int64) {
	if n := absint(v); n >= lo && n <= hi {
		c.add("font-size: ", v.String(), "px;\n")
	}
}

// dynamicCSS is what Inspiro's callbacks add to inspiro/dynamic_theme_css, in order.
func dynamicCSS() string {
	sel := applyFilters("inspiro/dynamic_theme_css/selectors", NewArray())
	at := func(k string) string { return prop(sel, k).String() }
	c := &css{}
	m := func(name string) V { return Mod(name) }

	// body.php
	c.add(at("typo-body"), " {\n")
	c.decl("font-family", fontStack(m("body-font-family")))
	c.decl("font-weight", m("body-font-weight"))
	c.decl("text-transform", m("body-text-transform"))
	c.add("}\n", at("body-font-size-media"), " {\n", at("typo-body"), " {\n")
	c.size(m("body-font-size"), 12, 36)
	c.decl("line-height", m("body-line-height"))
	c.add("} }\n")

	// logo.php
	c.add(at("typo-logo"), " {\n")
	c.decl("font-family", fontStack(m("logo-font-family")))
	c.decl("font-weight", m("logo-font-weight"))
	c.decl("text-transform", m("logo-text-transform"))
	c.decl("line-height", m("logo-line-height"))
	c.size(m("logo-font-size-mobile"), 12, 42)
	c.add("}\n")
	responsive(c, sel, "typo-logo", "logo", m("logo-font-size-tablet"), m("logo-font-size"), 12, 42)
	if width := absint(themeMod("custom_logo_width", I(0))); width > 0 {
		n := itoa(width)
		c.add("body.wp-custom-logo .site-header .custom-logo-link { max-width: 100%; }\n",
			"body.wp-custom-logo .site-header .custom-logo-link img { width: ", n, "px; max-width: 100%; height: auto; max-height: none; object-fit: contain; }\n",
			"body.wp-custom-logo .site-header.headroom--not-top .custom-logo-link img { width: auto; max-width: min(", n, "px, 100%); max-height: 70px; }\n")
	}

	// headings.php
	c.add(at("typo-headings"), " {\n")
	c.decl("font-family", fontStack(m("headings-font-family")))
	c.decl("font-weight", m("headings-font-weight"))
	c.decl("text-transform", m("headings-text-transform"))
	c.decl("line-height", m("headings-line-height"))
	c.add("}\n")

	// h1.php, page-title.php and h1-content.php
	for _, g := range [][2]string{{"heading1", "typo-heading1"}, {"page-title", "typo-page-title"}, {"h1-content", "typo-h1-content"}} {
		c.add(at(g[1]), " {\n")
		c.size(m(g[0]+"-font-size-mobile"), 24, 80)
		c.decl("font-weight", m(g[0]+"-font-weight"))
		c.decl("text-transform", m(g[0]+"-text-transform"))
		c.decl("line-height", m(g[0]+"-line-height"))
		if g[0] == "page-title" {
			if align := m("page-title-text-align"); !Empty(align) {
				c.add("text-align: ", align.String(), ";\n")
			}
		}
		c.add("}\n")
		responsive(c, sel, g[1], g[0], m(g[0]+"-font-size-tablet"), m(g[0]+"-font-size"), 24, 80)
	}

	// content-headings.php
	for n, r := range [][2]int64{{14, 60}, {14, 50}, {12, 30}, {10, 24}, {10, 20}} {
		h := "heading" + itoa(int64(n+2))
		if s := prop(sel, "typo-"+h); Truthy(s) {
			c.add(s.String(), " {\n")
			c.size(m(h+"-font-size"), r[0], r[1])
			c.decl("font-weight", m(h+"-font-weight"))
			c.decl("text-transform", m(h+"-text-transform"))
			c.decl("line-height", m(h+"-line-height"))
			c.add("}\n")
		}
	}

	// hero-header-title.php, hero-header-desc.php, hero-header-button.php and main-menu.php
	for _, g := range []struct {
		group, typo, media string
		lo, hi             int64
	}{
		{"slider-title", "typo-slider-title", "slider-title-font-size-media", 56, 120},
		{"slider-text", "typo-slider-text", "slider-text-font-size-media", 16, 42},
		{"slider-button", "typo-slider-button", "slider-button-font-size-media", 12, 22},
		{"mainmenu", "typo-mainmenu", "mainmenu-font-size-media", 12, 32},
	} {
		c.add(at(g.typo), " {\n")
		c.decl("font-family", fontStack(m(g.group+"-font-family")))
		c.decl("font-weight", m(g.group+"-font-weight"))
		c.decl("text-transform", m(g.group+"-text-transform"))
		c.decl("line-height", m(g.group+"-line-height"))
		c.add("}\n", at(g.media), " {\n", at(g.typo), " {\n")
		c.size(m(g.group+"-font-size"), g.lo, g.hi)
		c.add("} }\n")
	}

	// mobile-menu.php
	c.add(at("typo-mobilemenu-media"), " {\n", at("typo-mobilemenu"), " {\n")
	c.decl("font-family", fontStack(m("mobilemenu-font-family")))
	c.size(m("mobilemenu-font-size"), 12, 22)
	c.decl("font-weight", m("mobilemenu-font-weight"))
	c.decl("text-transform", m("mobilemenu-text-transform"))
	c.decl("line-height", m("mobilemenu-line-height"))
	c.add("} }\n")

	// blog-text-align.php
	if align := Mod("blog_text_align"); !Empty(align) && !align.Is("center") {
		c.add(blogAlignSelector, " {\n", "text-align: ", align.String(), ";\n", "}\n")
	}
	if !Truthy(themeMod("blog_show_post_meta", B(true))) {
		c.add(".blog .site-main article .entry-meta,\n.archive .site-main article .entry-meta,\n.search .site-main article .entry-meta,\n.post-grid article .entry-meta {\ndisplay: none;\n}\n")
	}
	if !Truthy(themeMod("blog_show_excerpt", B(true))) {
		c.add(".post-grid article .entry-summary {\ndisplay: none;\n}\n")
	}
	return c.b.String()
}

const blogAlignSelector = `body:not(.page-layout-sidebar-right).blog .site-main article,
body:not(.page-layout-sidebar-right).archive .site-main article,
body:not(.page-layout-sidebar-right).search .site-main article,
body:not(.page-layout-sidebar-right).blog .site-main article .entry-title,
body:not(.page-layout-sidebar-right).archive .site-main article .entry-title,
body:not(.page-layout-sidebar-right).search .site-main article .entry-title,
.post-grid article .entry-header,
.post-grid article .entry-title,
body:not(.page-layout-sidebar-right).blog .site-main article .link-more,
body:not(.page-layout-sidebar-right).archive .site-main article .link-more,
body:not(.page-layout-sidebar-right).search .site-main article .link-more,
.post-grid article .link-more`

// responsive adds the tablet and desktop font sizes of a group.
func responsive(c *css, sel V, typo, group string, tabletSize, desktopSize V, lo, hi int64) {
	for _, r := range []struct {
		media string
		size  V
	}{{group + "-tablet-media", tabletSize}, {group + "-desktop-media", desktopSize}} {
		media := prop(sel, r.media)
		if n := absint(r.size); Truthy(media) && n >= lo && n <= hi {
			c.add(media.String(), " {\n", prop(sel, typo).String(), " {\n", "font-size: ", r.size.String(), "px;\n", "} }\n")
		}
	}
}

// containerWidthCSS is inspiro_add_container_width_css_variables().
func containerWidthCSS() {
	width := themeMod("container_width", I(1200))
	narrow := themeMod("container_width_narrow", I(950))
	cw, cn := width.String(), narrow.String()
	css := "\n\t\t:root {\n\t\t\t--container-width: " + cw + "px;\n\t\t\t--container-width-narrow: " + cn +
		"px;\n\t\t\t--container-padding: 30px;\n\t\t}\n\t\t\n\t\t/* Dynamic responsive padding media queries */\n\t\t@media (max-width: " +
		add(width, 60).String() + "px) {\n\t\t\t.wrap,\n\t\t\t.inner-wrap,\n\t\t\t.page .entry-content,\n\t\t\t.page:not(.inspiro-front-page) .entry-footer,\n\t\t\t.single .entry-wrapper,\n\t\t\t.single.has-sidebar.page-layout-sidebar-right .entry-header .inner-wrap,\n\t\t\t.wp-block-group > .wp-block-group__inner-container {\n\t\t\t\tpadding-left: 30px;\n\t\t\t\tpadding-right: 30px;\n\t\t\t}\n\t\t}\n\t\t\n\t\t@media (max-width: " +
		add(narrow, 60).String() + "px) {\n\t\t\t.single .entry-header .inner-wrap,\n\t\t\t.single .entry-content,\n\t\t\t.single .entry-footer,\n\t\t\t#comments {\n\t\t\t\tpadding-left: 30px;\n\t\t\t\tpadding-right: 30px;\n\t\t\t}\n\t\t}\n\t\t"
	if Truthy(themeMod("container_width_elementor", B(false))) {
		css += "\n\t\t\t.elementor-container {\n\t\t\t\tmax-width: " + cw + "px !important;\n\t\t\t}\n\t\t\t"
	}
	site.fail("wp_add_inline_style", site.h.AddInline(false, "inspiro-style", css, false))
}
