// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strconv"

const (
	buttons        = `button, .button, .wp-block-button__link, input[type="button"], input[type="reset"], input[type="submit"], .fl-button, .elementor-button-wrapper .elementor-button, .wc-block-components-checkout-place-order-button, .wc-block-cart__submit`
	buttonsHover   = `button:hover, button:focus, button:active, .button:hover, .button:focus, .button:active, .wp-block-button__link:hover, .wp-block-button__link:focus, .wp-block-button__link:active, input[type="button"]:hover, input[type="button"]:focus, input[type="button"]:active, input[type="reset"]:hover, input[type="reset"]:focus, input[type="reset"]:active, input[type="submit"]:hover, input[type="submit"]:focus, input[type="submit"]:active, .elementor-button-wrapper .elementor-button:hover, .elementor-button-wrapper .elementor-button:focus, .elementor-button-wrapper .elementor-button:active, .wc-block-cart__submit:hover`
	secondary      = `button.button-style-secondary, .button.button-style-secondary, .wp-block-button__link.button-style-secondary, input[type="button"].button-style-secondary, input[type="reset"].button-style-secondary, input[type="submit"].button-style-secondary, .fl-button.button-style-secondary, .elementor-button-wrapper .elementor-button.button-style-secondary, .wc-block-components-checkout-place-order-button.button-style-secondary, .wc-block-cart__submit.button-style-secondary`
	secondaryHover = `button.button-style-secondary:hover, button.button-style-secondary:focus, button.button-style-secondary:active, .button.button-style-secondary:hover, .button.button-style-secondary:focus, .button.button-style-secondary:active, .wp-block-button__link.button-style-secondary:hover, .wp-block-button__link.button-style-secondary:focus, .wp-block-button__link.button-style-secondary:active, input[type="button"].button-style-secondary:hover, input[type="button"].button-style-secondary:focus, input[type="button"].button-style-secondary:active, input[type="reset"].button-style-secondary:hover, input[type="reset"].button-style-secondary:focus, input[type="reset"].button-style-secondary:active, input[type="submit"].button-style-secondary:hover, input[type="submit"].button-style-secondary:focus, input[type="submit"].button-style-secondary:active, .elementor-button-wrapper .elementor-button.button-style-secondary:hover, .elementor-button-wrapper .elementor-button.button-style-secondary:focus, .elementor-button-wrapper .elementor-button.button-style-secondary:active, .wc-block-cart__submit.button-style-secondary:hover`
	outline        = ".button.button-style-outline, .wp-block-button.is-style-outline .wp-block-button__link, .wp-block-button.is-style-outline .wp-element-button, .button.kb-btn-global-outline:not(.has-text-color)"
	outlineHover   = ".button.button-style-outline:hover, .wp-block-button.is-style-outline .wp-block-button__link:hover, .wp-block-button.is-style-outline .wp-element-button:hover, .button.kb-btn-global-outline:not(.has-text-color):hover, .button.button-style-outline:active, .wp-block-button.is-style-outline .wp-block-button__link:active, .wp-block-button.is-style-outline .wp-element-button:active, .button.kb-btn-global-outline:not(.has-text-color):active, .button.button-style-outline:focus, .wp-block-button.is-style-outline .wp-block-button__link:focus, .wp-block-button.is-style-outline .wp-element-button:focus, .button.kb-btn-global-outline:not(.has-text-color):focus"
	kbOutline      = ".kb-button.kb-btn-global-outline.kb-btn-global-inherit"
	sidebarRight   = ".has-sidebar.has-left-sidebar:not(.rtl) .primary-sidebar.widget-area, .rtl.has-sidebar:not(.has-left-sidebar) .primary-sidebar.widget-area"
	sidebarLeft    = ".has-sidebar:not(.has-left-sidebar):not(.rtl) .primary-sidebar.widget-area, .rtl.has-sidebar.has-left-sidebar .primary-sidebar.widget-area"
	pill           = " .category-style-pill a"
)

var socialBrands = [][2]string{{"facebook", "#3b5998"}, {"instagram", "#517fa4"}, {"twitter", "#1DA1F2"}, {"youtube", "#FF3333"},
	{"facebook_group", "#3b5998"}, {"vimeo", "#4EBBFF"}, {"pinterest", "#C92228"}, {"linkedin", "#4875B4"}, {"medium", "#181818"},
	{"reddit", "#ff4500"}, {"patreon", "#052D49"}, {"github", "#4078c0"}, {"dribbble", "#EA4C89"}, {"behance", "#1769ff"},
	{"vk", "#45668e"}, {"xing", "#006567"}, {"rss", "#FF6200"}, {"email", "#181818"}, {"phone", "#181818"}, {"whatsapp", "#28cf54"},
	{"google_reviews", "#DB4437"}, {"telegram", "#0088cc"}, {"yelp", "#c41200"}, {"trip_advisor", "#00af87"}, {"imdb", "#F5C518"},
	{"soundcloud", "#ff7700"}, {"tumblr", "#32506d"}, {"tiktok", "#69C9D0"}, {"discord", "#7289DA"}, {"threads", "#000000"},
	{"bookbub", "#f44336"}, {"flickr", "#0063dc"}, {"flipboard", "#E12828"}, {"fstoppers", "#000000"}, {"goodreads", "#372213"},
	{"imgur", "#1BB76E"}, {"line", "#00C300"}, {"mastodon", "#6364ff"}, {"mewe", "#005dff"}, {"parler", "#c6002b"},
	{"quora", "#b92b27"}, {"ravelry", "#b11b2e"}, {"rumble", "#69d531"}, {"snapchat", "#fffc00"}, {"steam", "#171a21"},
	{"strava", "#fc4c02"}, {"twitch", "#9146ff"}, {"vero", "#00bcd4"}, {"amazon", "#ff9900"}, {"bluesky", "#1188ed"},
	{"wordpress", "#00749C"}}

// postTypesToIgnore is get_post_types_to_ignore().
func postTypesToIgnore() V {
	return once("post_types_to_ignore", func() V {
		list := NewArray()
		for _, t := range []string{"post", "page", "product", "kadence_element", "kadence_adv_page", "kadence_conversions",
			"kadence_cloud", "kadence_wootemplate", "elementor_library", "kt_size_chart", "kt_cart_notice", "kt_reviews",
			"kt_product_tabs", "ele-product-template", "ele-p-arch-template", "ele-p-loop-template", "ele-check-template",
			"shop_order", "jet-menu", "jet-popup", "jet-smart-filters", "jet-theme-core", "jet-woo-builder", "jet-engine",
			"course", "lesson", "llms_quiz", "llms_membership", "llms_certificate", "llms_my_certificate", "sfwd-quiz",
			"sfwd-certificates", "sfwd-lessons", "sfwd-topic", "sfwd-transactions", "sfwd-essays", "sfwd-assignment",
			"sfwd-courses", "tutor_quiz", "tutor_assignments", "courses", "groups", "forum", "topic", "reply", "tribe_events"} {
			list.Push(S(t))
		}
		return applyFilters("kadence_customizer_post_type_ignore_array", list)
	})
}

// publicPostTypes are the names of get_post_types_objects(): the public
// post types core does not register. Its kadence_public_post_type_objects
// filter, over post type objects, is left out.
func publicPostTypes() V {
	return once("public_post_types", func() V { return get("get_post_types", Map("public", true, "_builtin", false)) })
}

// bgs is the backgrounds of selector and option pairs on the desktop, then the tablet and the mobile.
func (c *CSS) bgs(q queries, pairs ...string) {
	at := func(d string) {
		for i := 0; i < len(pairs); i += 2 {
			c.sel(pairs[i])
			c.bg(SubOption(pairs[i+1], d))
		}
	}
	at("desktop")
	c.each(q, at)
}

// fontAll is a font on a selector, then its sizes on the tablet and the mobile.
func (c *CSS) fontAll(q queries, selector, key, inherit string) {
	c.sel(selector)
	c.font(Option(key), inherit)
	c.fontEach(q, selector, key, true)
}

// titled is a font and its colors on a part of a title, then its sizes.
func (c *CSS) titled(q queries, selector, fontKey, colorKey string) {
	c.sel(selector)
	c.font(Option(fontKey), "")
	c.prop("color", renderColor(SubOption(colorKey, "color")))
	c.sel(selector + " a:hover")
	c.prop("color", renderColor(SubOption(colorKey, "hover")))
	c.fontEach(q, selector, fontKey, true)
}

// categories is the categories of a title: the font on the list and its links.
func (c *CSS) categories(q queries, base, k string) {
	c.sel(base + ", " + base + " a")
	c.font(Option(k+"_font"), "")
	c.prop("color", renderColor(SubOption(k+"_color", "color")))
	c.sel(base + " a:hover")
	c.prop("color", renderColor(SubOption(k+"_color", "hover")))
	c.colors("background", k+"_color", base+pill, base+pill+":hover")
	c.fontEach(q, base, k+"_font", true)
}

// itemCategories is the categories of a loop item; pills is the pills' list.
func (c *CSS) itemCategories(q queries, base, pills, k string) {
	c.sel(base)
	c.font(Option(k+"_font"), "")
	c.sel(base + ", " + base + " a")
	c.prop("color", renderColor(SubOption(k+"_color", "color")))
	c.sel(pills + pill)
	c.prop("background", renderColor(SubOption(k+"_color", "color")))
	c.sel(base + " a:hover")
	c.prop("color", renderColor(SubOption(k+"_color", "hover")))
	c.sel(pills + pill + ":hover")
	c.prop("background", renderColor(SubOption(k+"_color", "hover")))
	c.fontEach(q, base, k+"_font", true)
}

// itemMeta is the meta of a loop item.
func (c *CSS) itemMeta(q queries, selector, k string) {
	c.sel(selector)
	c.font(Option(k+"_font"), "")
	c.colors("color", k+"_color", selector, selector+" a:hover")
	c.fontEach(q, selector, k+"_font", true)
}

// hero is a title area's section: k its options' prefix, overlay how its overlay color renders.
func (c *CSS) hero(q queries, section, k string, overlay func(V) V) {
	at := func(d string) {
		c.sel("." + section + "-hero-section .entry-hero-container-inner")
		c.bg(SubOption(k+"_background", d))
		c.prop("border-top", border(SubOption(k+"_top_border", d)))
		c.prop("border-bottom", border(SubOption(k+"_bottom_border", d)))
		c.sel(".entry-hero." + section + "-hero-section .entry-header")
		c.prop("min-height", renderRange(Option(k+"_height"), d))
	}
	at("desktop")
	c.sel("." + section + "-hero-section .hero-section-overlay")
	c.prop("background", overlay(SubOption(k+"_overlay_color", "color")))
	c.each(q, at)
}

// archiveTitle is the colors of an archive's title, breadcrumbs and description.
func (c *CSS) archiveTitle(title, k string) {
	c.sel(".wp-site-blocks ." + title + " h1")
	c.prop("color", renderColor(SubOption(k+"_color", "color")))
	c.colors("color", k+"_breadcrumb_color", "."+title+" .kadence-breadcrumbs", "."+title+" .kadence-breadcrumbs a:hover")
	c.colors("color", k+"_description_color", "."+title+" .archive-description", "."+title+" .archive-description a:hover")
}

// gradient is whether a color is a linear or radial gradient.
func gradient(v V) bool {
	s := v.String()
	return len(s) >= 6 && (s[:6] == "linear" || s[:6] == "radial")
}

// elementorGradient is the gradient of Elementor's buttons, the primary or the secondary.
func (c *CSS) elementorGradient(k, selector string) {
	if !gradient(SubOption(k, "color")) {
		return
	}
	c.sel(selector)
	c.p("background-image", "var(--global-palette-btn-bg)")
	c.sel(".elementor-button-wrapper .elementor-button:hover, .elementor-button-wrapper .elementor-button:focus")
	if gradient(SubOption(k, "hover")) {
		c.p("background-image", "var(--global-palette-btn-bg-hover)")
	} else {
		c.p("background", "var(--global-palette-btn-bg-hover)")
	}
}

// buttonOn is a button style's border, radius and padding on a device; padFirst puts the padding first, as the mobile has it.
func (c *CSS) buttonOn(k, d string, padFirst bool) {
	pad := func() { c.prop("padding", responsiveMeasure(Option(k+"_padding"), d, false)) }
	if padFirst {
		pad()
		c.prop("border-radius", renderRange(Option(k+"_border_radius"), d))
	}
	c.prop("border", responsiveBorder(Option(k+"_border"), d))
	c.prop("border-color", renderColor(SubOption(k+"_border_colors", "color")))
	if !padFirst {
		c.prop("border-radius", renderRange(Option(k+"_border_radius"), d))
		pad()
	}
}

// kbPadding is the padding of Kadence Blocks' outline buttons that inherit the global ones.
func (c *CSS) kbPadding(d string) {
	c.sel(kbOutline)
	padding := Option("buttons_padding")
	size := padding.At("size", d)
	if size.K == Null {
		return
	}
	unit := nonEmpty(padding.Get("unit"), d, S("px")).String()
	for i, side := range []string{"top", "right", "bottom", "left"} {
		if v := size.Get(strconv.Itoa(i)); v.K != Null {
			c.p("padding-"+side, "calc("+v.String()+unit+" - 2px)")
		}
	}
}

// heroPadding is render_hero_padding(): the header rows' heights a
// transparent header leaves above the title. On the tablet and the
// mobile the bottom row's height takes the main row's place, as in PHP.
func heroPadding(device string) string {
	height := func(row string) V {
		r := Option("header_" + row + "_height")
		if device == "desktop" {
			if !displayHeaderRow(row, "header_desktop_items") {
				return B(false)
			}
			return renderRange(r, device)
		}
		if !displayHeaderRow(row, "header_mobile_items") {
			return B(false)
		}
		if v := renderRange(r, device); Truthy(v) {
			return v
		}
		if device == "mobile" {
			if v := renderRange(r, "tablet"); Truthy(v) {
				return v
			}
		}
		return renderRange(r, "desktop")
	}
	top, main, bottom := height("top"), height("main"), B(false)
	if b := height("bottom"); device == "desktop" {
		bottom = b
	} else if Truthy(b) {
		main = b
	}
	t, m, b := Truthy(top), Truthy(main), Truthy(bottom)
	calc := t && m || t && b || b && m
	out := ""
	if calc {
		out = "calc("
	}
	if t {
		out += top.String()
		if b || m {
			out += " + "
		}
	}
	if m {
		out += main.String()
		if b {
			out += " + "
		}
	}
	if b {
		out += bottom.String()
	}
	if calc {
		out += ")"
	}
	return out
}

// baseCSS is generate_base_css(). Elementor's and Divi's editor rules and
// the Full Site Editing branches are left out.
func baseCSS() string {
	c := &CSS{}
	q := mediaQueries()
	root := applyFilters("kadence_root_css_selector", S(":root")).String()
	body := applyFilters("kadence_body_css_selector", S("body")).String()
	wide, narrow := wideWidths()
	unit, width := SubOption("content_width", "unit"), SubOption("content_width", "size")
	nUnit, nWidth := SubOption("content_narrow_width", "unit"), SubOption("content_narrow_width", "size")
	add, nAdd := wide.Get(unit.String()), narrow.Get(nUnit.String())
	q["alignwide"] = S("(min-width: " + F(num(width)+num(add)).String() + unit.String() + ")")
	q["alignwide_narrow"] = S("(min-width: " + F(num(nWidth)+num(nAdd)).String() + nUnit.String() + ")")

	c.sel(root)
	for i := 1; i <= 15; i++ {
		n := strconv.Itoa(i)
		c.prop("--global-palette"+n, PaletteOption("palette"+n))
	}
	c.p("--global-palette9rgb", hex2rgb(PaletteOption("palette9")))
	for _, h := range []string{"highlight", "highlight-alt", "highlight-alt2"} {
		c.prop("--global-palette-"+h, renderColor(SubOption("link_color", h)))
	}
	for _, b := range [][2]string{{"btn", "buttons"}, {"btn-sec", "buttons_secondary"}, {"btn-out", "buttons_outline"}} {
		c.prop("--global-palette-"+b[0]+"-bg", renderColorOrGradient(SubOption(b[1]+"_background", "color")))
		c.prop("--global-palette-"+b[0]+"-bg-hover", renderColorOrGradient(SubOption(b[1]+"_background", "hover")))
		c.prop("--global-palette-"+b[0], renderColor(SubOption(b[1]+"_color", "color")))
		c.prop("--global-palette-"+b[0]+"-hover", renderColor(SubOption(b[1]+"_color", "hover")))
	}
	c.prop("--global-body-font-family", renderFontFamily(Option("base_font"), ""))
	c.prop("--global-heading-font-family", renderFontFamily(Option("heading_font"), "headers"))
	c.prop("--global-primary-nav-font-family", renderFontFamily(Option("primary_navigation_typography"), ""))
	c.prop("--global-fallback-font", applyFilters("kadence_theme_global_typography_fallback", S("sans-serif")))
	c.prop("--global-display-fallback-font", applyFilters("kadence_theme_global_display_typography_fallback", S("sans-serif")))
	content := width.String() + unit.String()
	c.p("--global-content-width", content)
	c.p("--global-content-wide-width", "calc("+content+" + "+add.String()+unit.String()+")")
	c.p("--global-content-narrow-width", nWidth.String()+nUnit.String())
	c.prop("--global-content-edge-padding", renderRange(Option("content_edge_spacing"), "desktop"))
	c.prop("--global-content-boxed-padding", renderRange(Option("boxed_spacing"), "desktop"))
	c.p("--global-calc-content-width", "calc("+content+" - var(--global-content-edge-padding) - var(--global-content-edge-padding) )")
	c.p("--wp--style--global--content-size", "var(--global-calc-content-width)")
	c.sel(".wp-site-blocks")
	c.p("--global-vw", "calc( 100vw - ( 0.5 * var(--scrollbar-offset)))")
	c.sel(body)
	c.bg(SubOption("site_background", "desktop"))
	if On("font_rendering") {
		c.p("-webkit-font-smoothing", "antialiased")
		c.p("-moz-osx-font-smoothing", "grayscale")
	}
	c.sel(body + ", input, select, optgroup, textarea")
	c.font(Option("base_font"), "body")
	c.sel(".content-bg, body.content-style-unboxed .site")
	c.bg(SubOption("content_background", "desktop"))
	c.each(q, func(d string) {
		c.sel(body)
		c.bg(SubOption("site_background", d))
		c.fontAt("base_font", d, true)
		c.sel(".content-bg, body.content-style-unboxed .site")
		c.bg(SubOption("content_background", d))
	})
	c.sel("h1,h2,h3,h4,h5,h6")
	c.p("font-family", "var(--global-heading-font-family)")
	for i := 1; i <= 6; i++ {
		h := "h" + strconv.Itoa(i)
		c.sel(h)
		c.font(Option(h+"_font"), "")
	}
	c.sel(".entry-hero h1")
	c.font(Option("title_above_font"), "heading")
	c.sel(".entry-hero .kadence-breadcrumbs, .entry-hero .search-form")
	c.font(Option("title_above_breadcrumb_font"), "")
	c.each(q, func(d string) {
		for i := 1; i <= 6; i++ {
			h := "h" + strconv.Itoa(i)
			c.sel(h)
			c.fontAt(h+"_font", d, true)
		}
		c.sel(".wp-site-blocks .entry-hero h1")
		c.fontAt("title_above_font", d, true)
		c.sel(".entry-hero .kadence-breadcrumbs")
		c.fontAt("title_above_breadcrumb_font", d, true)
	})
	// PHP adds this to the breadcrumbs' last selector.
	c.p("max-width", content)
	c.sel(".site-container, .site-header-row-layout-contained, .site-footer-row-layout-contained, .entry-hero-layout-contained, .comments-area, .alignfull > .wp-block-cover__inner-container, .alignwide > .wp-block-cover__inner-container")
	c.p("max-width", "var(--global-content-width)")
	c.sel(".content-width-narrow .content-container.site-container, .content-width-narrow .hero-container.site-container")
	c.p("max-width", "var(--global-content-narrow-width)")
	for _, a := range []struct {
		query, selector, unit string
		add                   V
	}{
		{"alignwide", ".wp-site-blocks .content-container  .alignwide", unit.String(), add},
		{"alignwide_narrow", ".content-width-narrow .wp-site-blocks .content-container .alignwide", nUnit.String(), nAdd},
	} {
		c.startMedia(q[a.query])
		c.sel(a.selector)
		half := "-" + F(num(a.add)/2).String() + a.unit
		c.p("margin-left", half)
		c.p("margin-right", half)
		c.p("width", "unset")
		c.p("max-width", "unset")
		c.stop()
	}
	c.sel(".content-style-boxed .wp-site-blocks .entry-content .alignwide")
	c.p("margin-left", "calc( -1 * var( --global-content-boxed-padding ) )")
	c.p("margin-right", "calc( -1 * var( --global-content-boxed-padding ) )")
	spacing := func(d string) {
		c.sel(".content-area")
		c.prop("margin-top", renderRange(Option("content_spacing"), d))
		c.prop("margin-bottom", renderRange(Option("content_spacing"), d))
	}
	spacing("desktop")
	c.each(q, spacing)
	c.each(q, func(d string) {
		c.sel(root)
		c.prop("--global-content-edge-padding", renderRange(Option("content_edge_spacing"), d))
		c.prop("--global-content-boxed-padding", renderRange(Option("boxed_spacing"), d))
	})
	boxed := func(d string) {
		c.sel(".entry-content-wrap")
		c.prop("padding", renderRange(Option("boxed_spacing"), d))
	}
	boxed("desktop")
	c.each(q, boxed)
	c.sel(".entry.single-entry")
	c.prop("box-shadow", renderShadow(Option("boxed_shadow")))
	c.prop("border-radius", renderMeasure(Option("boxed_border_radius")))
	c.sel(".entry.loop-entry")
	c.prop("border-radius", renderMeasure(Option("boxed_grid_border_radius")))
	if r := SubOption("boxed_grid_border_radius", "size"); r.IsArray() &&
		(Truthy(r.Get("0")) || Truthy(r.Get("1")) || Truthy(r.Get("2")) || Truthy(r.Get("3"))) {
		c.p("overflow", "hidden")
	}
	shadow := renderShadow(Option("boxed_grid_shadow"))
	c.prop("box-shadow", shadow)
	if Truthy(SubOption("boxed_grid_shadow", "inset")) {
		c.sel(".entry.loop-entry .post-thumbnail:after")
		c.p("content", " ")
		c.p("position", "absolute")
		for _, side := range []string{"top", "left", "right"} {
			c.p(side, "0px")
		}
		c.p("bottom", "-60px")
		c.p("overflow", "hidden")
		c.p("border-radius", ".25rem")
		c.prop("border-radius", renderMeasure(Option("boxed_grid_border_radius")))
		c.prop("box-shadow", shadow)
	}
	grid := func(d string) {
		c.sel(".loop-entry .entry-content-wrap")
		c.prop("padding", renderRange(Option("boxed_grid_spacing"), d))
	}
	grid("desktop")
	c.each(q, grid)
	if w := SubOption("sidebar_width", "size"); Truthy(w) && w.IsNumeric() {
		size := renderSize(Option("sidebar_width")).String()
		c.sel(".has-sidebar:not(.has-left-sidebar) .content-container")
		c.p("grid-template-columns", "1fr "+size)
		c.sel(".has-sidebar.has-left-sidebar .content-container")
		c.p("grid-template-columns", size+" 1fr")
	}
	if HasSidebar() {
		sidebarCSS(c, q)
	}
	c.elementorGradient("buttons_background", ".elementor-button-wrapper .elementor-button")
	c.sel(buttons)
	c.font(Option("buttons_typography"), "")
	c.prop("border-radius", renderRange(Option("buttons_border_radius"), "desktop"))
	c.prop("padding", responsiveMeasure(Option("buttons_padding"), "desktop", false))
	c.prop("border", responsiveBorder(Option("buttons_border"), "desktop"))
	c.prop("border-color", renderColor(SubOption("buttons_border_colors", "color")))
	c.prop("box-shadow", renderShadow(Option("buttons_shadow")))
	c.sel(".wp-block-button.is-style-outline .wp-block-button__link")
	c.prop("padding", responsiveMeasure(Option("buttons_padding"), "desktop", false))
	c.sel(buttonsHover)
	c.prop("border-color", renderColor(SubOption("buttons_border_colors", "hover")))
	c.prop("box-shadow", renderShadow(Option("buttons_shadow_hover")))
	c.kbPadding("desktop")
	c.each(q, func(d string) {
		c.sel(buttons)
		c.buttonOn("buttons", d, d == "mobile")
		c.fontAt("buttons_typography", d, true)
		c.sel(".wp-block-button.is-style-outline .wp-block-button__link")
		c.prop("padding", responsiveMeasure(Option("buttons_padding"), d, false))
		c.kbPadding(d)
	})
	c.elementorGradient("buttons_secondary_background", ".elementor-button-wrapper .elementor-button.button-style-secondary")
	c.sel(secondary)
	c.font(Option("buttons_typography"), "")
	c.prop("border-radius", renderRange(Option("buttons_secondary_border_radius"), "desktop"))
	c.prop("padding", responsiveMeasure(Option("buttons_secondary_padding"), "desktop", false))
	c.prop("border", responsiveBorder(Option("buttons_secondary_border"), "desktop"))
	c.prop("border-color", renderColor(SubOption("buttons_secondary_border_colors", "color")))
	c.prop("box-shadow", renderShadow(Option("buttons_secondary_shadow")))
	c.sel(secondaryHover)
	c.prop("border-color", renderColor(SubOption("buttons_secondary_border_colors", "hover")))
	c.prop("box-shadow", renderShadow(Option("buttons_secondary_shadow_hover")))
	c.each(q, func(d string) {
		c.sel(secondary)
		c.buttonOn("buttons_secondary", d, d == "mobile")
		c.fontAt("buttons_secondary_typography", d, true)
	})
	c.sel(outline)
	c.font(Option("buttons_outline_typography"), "")
	c.prop("color", renderColor(SubOption("buttons_outline_color", "color")))
	c.prop("border-radius", renderRange(Option("buttons_outline_border_radius"), "desktop"))
	c.prop("padding", responsiveMeasure(Option("buttons_outline_padding"), "desktop", false))
	c.prop("border", responsiveBorder(Option("buttons_outline_border"), "desktop"))
	c.prop("border-color", renderColor(SubOption("buttons_outline_border_colors", "color")))
	c.prop("box-shadow", renderShadow(Option("buttons_outline_shadow")))
	c.sel(outlineHover)
	c.prop("color", renderColor(SubOption("buttons_outline_color", "hover")))
	c.prop("border", responsiveBorder(Option("buttons_outline_border"), "desktop"))
	c.prop("border-color", renderColor(SubOption("buttons_outline_border_colors", "hover")))
	c.prop("box-shadow", renderShadow(Option("buttons_outline_shadow_hover")))
	c.each(q, func(d string) {
		c.sel(outline)
		c.buttonOn("buttons_outline", d, d == "mobile")
		c.fontAt("buttons_outline_typography", d, true)
	})
	image := func(d string) {
		c.sel(".entry-content :where(.wp-block-image) img, .entry-content :where(.wp-block-kadence-image) img")
		c.prop("border-radius", renderRange(Option("image_border_radius"), d))
	}
	image("desktop")
	c.each(q, image)
	if HasHeaderStyles() {
		for _, d := range []string{"desktop", "tablet", "mobile"} {
			c.startMedia(q[d])
			if d == "desktop" {
				c.sel(".transparent-header .entry-hero .entry-hero-container-inner")
			} else {
				c.sel(".mobile-transparent-header .entry-hero .entry-hero-container-inner")
			}
			c.p("padding-top", heroPadding(d))
			c.stop()
		}
	}
	if ShowHeroTitle() {
		c.sel(".wp-site-blocks .entry-hero-container-inner")
		c.bg(SubOption("above_title_background", "desktop"))
		c.sel(".wp-site-blocks .hero-section-overlay")
		c.prop("background", renderColorOrGradient(SubOption("above_title_overlay_color", "color")))
		c.each(q, func(d string) {
			c.sel(".wp-site-blocks .entry-hero-container-inner")
			c.bg(SubOption("above_title_background", d))
		})
	}
	if On("scroll_up") {
		scrollUpCSS(c, q)
	}
	if is("is_page") {
		c.bgs(q, "body.page", "page_background", "body.page .content-bg, body.content-style-unboxed.page .site", "page_content_background")
		c.fontAll(q, ".wp-site-blocks .page-title h1", "page_title_font", "heading")
		c.titled(q, ".page-title .entry-meta", "page_title_meta_font", "page_title_meta_color")
		c.titled(q, ".page-title .kadence-breadcrumbs", "page_title_breadcrumb_font", "page_title_breadcrumb_color")
		c.hero(q, "page", "page_title", renderColorOrGradient)
	}
	if !Truthy(getOption("show_avatars")) {
		c.sel(".entry-author-style-center")
		c.p("padding-top", "var(--global-md-spacing)")
		c.p("border-top", "1px solid var(--global-gray-500)")
		c.sel(".entry-author-style-center .entry-author-avatar, .entry-meta .author-avatar")
		c.p("display", "none")
		c.sel(".entry-author-style-normal .entry-author-profile")
		c.p("padding-left", "0px")
		c.sel("#comments .comment-meta")
		c.p("margin-left", "0px")
	}
	if !On("post_comments_date") {
		c.sel(".comment-metadata a:not(.comment-edit-link), .comment-body .edit-link:before")
		c.p("display", "none")
	}
	if is("is_404") {
		c.bgs(q, "body.error404", "404_background", "body.error404 .content-bg, body.content-style-unboxed.error404 .site", "404_content_background")
	}
	if is("is_singular", S("post")) {
		c.bgs(q, "body.single", "post_background", "body.single .content-bg, body.content-style-unboxed.single .site", "post_content_background")
		c.bgs(q, "body.single .entry-related", "post_related_background")
		c.fontAll(q, ".wp-site-blocks .entry-related h2.entry-related-title", "post_related_title_font", "heading")
		c.fontAll(q, ".wp-site-blocks .post-title h1", "post_title_font", "heading")
		c.categories(q, ".post-title .entry-taxonomies", "post_title_category")
		c.titled(q, ".post-title .entry-meta", "post_title_meta_font", "post_title_meta_color")
		c.titled(q, ".post-title .kadence-breadcrumbs", "post_title_breadcrumb_font", "post_title_breadcrumb_color")
		c.titled(q, ".post-title .title-entry-excerpt", "post_title_excerpt_font", "post_title_excerpt_color")
		c.hero(q, "post", "post_title", renderColorOrGradient)
	}
	if is("is_archive") || is("is_home") {
		c.hero(q, "post-archive", "post_archive_title", renderColorOrGradient)
		c.archiveTitle("post-archive-title", "post_archive_title")
		c.bgs(q, "body.archive, body.blog", "post_archive_background",
			"body.archive .content-bg, body.content-style-unboxed.archive .site, body.blog .content-bg, body.content-style-unboxed.blog .site", "post_archive_content_background")
	}
	c.fontAll(q, ".loop-entry.type-post h2.entry-title", "post_archive_item_title_font", "heading")
	c.itemCategories(q, ".loop-entry.type-post .entry-taxonomies", ".loop-entry.type-post .entry-taxonomies", "post_archive_item_category")
	c.itemMeta(q, ".loop-entry.type-post .entry-meta", "post_archive_item_meta")
	if is("is_search") {
		c.hero(q, "search-archive", "search_archive_title", renderColorOrGradient)
		c.sel(".search-archive-title h1")
		c.prop("color", renderColor(SubOption("search_archive_title_color", "color")))
		c.bgs(q, "body.search-results", "search_archive_background",
			"body.search-results .content-bg, body.content-style-unboxed.search-results .site", "search_archive_content_background")
		c.fontAll(q, ".search-results .loop-entry h2.entry-title", "search_archive_item_title_font", "heading")
		c.itemCategories(q, ".search-results .loop-entry .entry-taxonomies", ".loop-entry .entry-taxonomies", "search_archive_item_category")
		c.itemMeta(q, ".search-results .loop-entry .entry-meta", "search_archive_item_meta")
	}
	if is("is_archive") || is("is_singular") && !is("is_singular", S("post")) && !is("is_singular", S("page")) && !is("is_singular", S("product")) {
		for _, name := range publicPostTypes().Values() {
			if !inValues(name, postTypesToIgnore()) {
				postTypeCSS(c, q, name.String())
			}
		}
	}
	brandColors(c)
	return c.out()
}

func sidebarCSS(c *CSS, q queries) {
	c.sel(".primary-sidebar.widget-area .widget")
	c.prop("margin-bottom", renderRange(Option("sidebar_widget_spacing"), "desktop"))
	c.font(Option("sidebar_widget_content"), "")
	c.sel(".primary-sidebar.widget-area .widget-title")
	c.font(Option("sidebar_widget_title"), "")
	c.colors("color", "sidebar_link_colors", ".primary-sidebar.widget-area .sidebar-inner-wrap a"+linkWhere,
		".primary-sidebar.widget-area .sidebar-inner-wrap a"+linkWhere+":hover")
	at := func(d string) {
		c.sel(".primary-sidebar.widget-area")
		c.bg(SubOption("sidebar_background", d))
		c.prop("padding", responsiveMeasure(Option("sidebar_padding"), d, false))
		inherit := none
		if d != "desktop" {
			inherit = SubOption("sidebar_divider_border", "desktop")
		}
		c.sel(sidebarRight)
		c.prop("border-right", renderBorder(SubOption("sidebar_divider_border", d), inherit))
		c.sel(sidebarLeft)
		c.prop("border-left", renderBorder(SubOption("sidebar_divider_border", d), inherit))
	}
	at("desktop")
	c.each(q, func(d string) {
		c.sel(".primary-sidebar.widget-area .widget")
		c.prop("margin-bottom", renderRange(Option("sidebar_widget_spacing"), d))
		c.fontAt("sidebar_widget_content", d, false)
		c.sel(".primary-sidebar.widget-area .widget-title")
		c.fontAt("sidebar_widget_title", d, false)
		at(d)
	})
}

func scrollUpCSS(c *CSS, q queries) {
	sides := func(d string) {
		if d != "desktop" {
			c.sel("#kt-scroll-up-reader, #kt-scroll-up")
		}
		c.prop("bottom", renderRange(Option("scroll_up_bottom_offset"), d))
		c.prop("font-size", renderRange(Option("scroll_up_icon_size"), d))
		c.prop("padding", responsiveMeasure(Option("scroll_up_padding"), d, false))
		c.sel("#kt-scroll-up-reader.scroll-up-side-right, #kt-scroll-up.scroll-up-side-right")
		c.prop("right", renderRange(Option("scroll_up_side_offset"), d))
		c.sel("#kt-scroll-up-reader.scroll-up-side-left, #kt-scroll-up.scroll-up-side-left")
		c.prop("left", renderRange(Option("scroll_up_side_offset"), d))
	}
	c.sel("#kt-scroll-up-reader, #kt-scroll-up")
	c.prop("border", border(Option("scroll_up_border")))
	c.prop("border-radius", measure(Option("scroll_up_radius")))
	c.prop("color", renderColor(SubOption("scroll_up_color", "color")))
	c.prop("background", renderColor(SubOption("scroll_up_background", "color")))
	c.prop("border-color", renderColor(SubOption("scroll_up_border_colors", "color")))
	sides("desktop")
	c.startMedia(S("(hover: hover)"))
	c.sel("#kt-scroll-up-reader:hover, #kt-scroll-up:hover")
	c.prop("color", renderColor(SubOption("scroll_up_color", "hover")))
	c.prop("background", renderColor(SubOption("scroll_up_background", "hover")))
	c.prop("border-color", renderColor(SubOption("scroll_up_border_colors", "hover")))
	c.stop()
	c.each(q, sides)
}

// postTypeCSS is a post type's single and archive rules.
func postTypeCSS(c *CSS, q queries, t string) {
	if is("is_singular", S(t)) {
		c.bgs(q, "body.single-"+t, t+"_background",
			"body.single-"+t+" .content-bg, body.content-style-unboxed.single-"+t+" .site", t+"_content_background")
		c.fontAll(q, ".wp-site-blocks ."+t+"-title h1", t+"_title_font", "heading")
		c.titled(q, "."+t+"-title .entry-meta", t+"_title_meta_font", t+"_title_meta_color")
		c.categories(q, "."+t+"-title .entry-taxonomies", t+"_title_category")
		c.titled(q, "."+t+"-title .kadence-breadcrumbs", t+"_title_breadcrumb_font", t+"_title_breadcrumb_color")
		c.titled(q, "."+t+"-title .title-entry-excerpt", t+"_title_excerpt_font", t+"_title_excerpt_color")
		c.hero(q, t, t+"_title", renderColorOrGradient)
	}
	if !is("is_archive") {
		return
	}
	c.hero(q, t+"-archive", t+"_archive_title", renderColor)
	c.archiveTitle(t+"-archive-title", t+"_archive_title")
	archive := "body.post-type-archive-" + t
	inner := archive + " .content-bg, body.content-style-unboxed.post-type-archive-" + t + " .site"
	c.sel(archive)
	c.bg(SubOption(t+"_archive_background", "desktop"))
	c.sel(inner + ", body.blog .content-bg, body.content-style-unboxed.blog .site")
	c.bg(SubOption(t+"_archive_content_background", "desktop"))
	c.each(q, func(d string) {
		c.sel(archive)
		c.bg(SubOption(t+"_archive_background", d))
		// The mobile's selector leaves the blog out, as in PHP.
		if d == "tablet" {
			c.sel(inner + ", body.blog .content-bg, body.content-style-unboxed.blog .site")
		} else {
			c.sel(inner)
		}
		c.bg(SubOption(t+"_archive_content_background", d))
	})
	c.fontAll(q, ".loop-entry.type-"+t+" h2.entry-title", t+"_archive_item_title_font", "heading")
	c.itemMeta(q, ".loop-entry.type-"+t+" .entry-meta", t+"_archive_item_meta")
}

// brandColors is the social links' brand colors of the enabled networks.
func brandColors(c *CSS) {
	brand := func(k string) bool { return !Same(Option(k+"_social_brand"), S("")) }
	if !brand("header") && !brand("header_mobile") && !brand("footer") {
		return
	}
	items := NewArray()
	for _, k := range []string{"footer", "header", "header_mobile"} {
		if list := SubOption(k+"_social_items", "items"); brand(k) && list.IsArray() {
			for _, item := range list.Values() {
				items.Push(item)
			}
		}
	}
	var seen []string
	for _, item := range items.Values() {
		if !item.Isset("enabled") || !Truthy(item.Get("enabled")) {
			continue
		}
		id := item.Get("id").String()
		for _, b := range socialBrands {
			if b[0] == id && !inStrings(id, seen) {
				seen = append(seen, id)
			}
		}
	}
	for _, name := range seen {
		for _, b := range socialBrands {
			if b[0] != name {
				continue
			}
			c.sel("body.social-brand-colors .social-show-brand-hover .social-link-" + name + ":not(.ignore-brand):not(.skip):not(.ignore):hover, body.social-brand-colors .social-show-brand-until .social-link-" + name + ":not(:hover):not(.skip):not(.ignore), body.social-brand-colors .social-show-brand-always .social-link-" + name + ":not(.ignore-brand):not(.skip):not(.ignore)")
			c.p("background", b[1])
			c.sel("body.social-brand-colors .social-show-brand-hover.social-style-outline .social-link-" + name + ":not(.ignore-brand):not(.skip):not(.ignore):hover, body.social-brand-colors .social-show-brand-until.social-style-outline .social-link-" + name + ":not(:hover):not(.skip):not(.ignore), body.social-brand-colors .social-show-brand-always.social-style-outline .social-link-" + name + ":not(.ignore-brand):not(.skip):not(.ignore)")
			c.p("color", b[1])
		}
	}
}
