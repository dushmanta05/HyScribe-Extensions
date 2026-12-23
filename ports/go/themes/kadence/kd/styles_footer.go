// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

const (
	linkWhere = ":where(:not(.button):not(.wp-block-button__link):not(.wp-element-button))"
	linkNot   = ":not(.button):not(.wp-block-button__link):not(.wp-element-button)"
)

// footerCSS is generate_footer_css().
func footerCSS() string {
	c := &CSS{}
	q := mediaQueries()
	elements := Option("footer_items")
	c.bgEach(q, "#colophon", "footer_wrap_background")
	if displayFooterRow("middle") {
		footerRowCSS(c, q, "middle", linkWhere, true)
	}
	if displayFooterRow("top") {
		footerRowCSS(c, q, "top", linkNot, true)
	}
	if displayFooterRow("bottom") {
		footerRowCSS(c, q, "bottom", linkWhere, false)
	}
	if searchForValue("footer-social", elements) {
		social(c, "footer_social", ".footer-social-wrap", ".footer-social-wrap .footer-social-inner-wrap",
			".site-footer .site-footer-wrap .site-footer-section .footer-social-wrap .footer-social-inner-wrap .social-button",
			".footer-social-wrap .social-button .social-label")
	}
	if searchForValue("footer-html", elements) {
		c.sel("#colophon .footer-html")
		c.font(Option("footer_html_typography"), "")
		c.prop("margin", measure(Option("footer_html_margin")))
		c.fontEach(q, "#colophon .footer-html", "footer_html_typography", false)
		c.colors("color", "footer_html_link_color", "#colophon .site-footer-row-container .site-footer-row .footer-html a",
			"#colophon .site-footer-row-container .site-footer-row .footer-html a:hover")
	}
	if searchForValue("footer-navigation", elements) {
		c.sel("#colophon .footer-navigation .footer-menu-container > ul > li > a")
		c.prop("padding-left", renderHalfSize(Option("footer_navigation_spacing")))
		c.prop("padding-right", renderHalfSize(Option("footer_navigation_spacing")))
		c.prop("padding-top", renderHalfSize(Option("footer_navigation_vertical_spacing")))
		c.prop("padding-bottom", renderHalfSize(Option("footer_navigation_vertical_spacing")))
		c.prop("color", renderColor(SubOption("footer_navigation_color", "color")))
		c.prop("background", renderColor(SubOption("footer_navigation_background", "color")))
		c.sel("#colophon .footer-navigation .footer-menu-container > ul li a")
		c.font(Option("footer_navigation_typography"), "")
		for _, s := range [][2]string{{"hover", "li a:hover"}, {"active", "li.current-menu-item > a"}} {
			c.sel("#colophon .footer-navigation .footer-menu-container > ul " + s[1])
			c.prop("color", renderColor(SubOption("footer_navigation_color", s[0])))
			c.prop("background", renderColor(SubOption("footer_navigation_background", s[0])))
		}
		c.fontEach(q, "#colophon .footer-navigation .footer-menu-container > ul li a", "footer_navigation_typography", true)
	}
	return c.out()
}

// footerRowCSS is the CSS of a footer row: link is its links' selector
// after `a`, rowGap whether it sets grid-row-gap, as the bottom row does not.
func footerRowCSS(c *CSS, q queries, row, link string, rowGap bool) {
	key := func(k string) string { return "footer_" + row + "_" + k }
	wrap := ".site-" + row + "-footer-wrap .site-footer-row-container-inner"
	inner := ".site-" + row + "-footer-inner-wrap"
	spacing := func(d string) {
		c.sel(inner)
		c.prop("min-height", renderRange(Option(key("height")), d))
		c.prop("padding-top", renderRange(Option(key("top_spacing")), d))
		c.prop("padding-bottom", renderRange(Option(key("bottom_spacing")), d))
		c.prop("grid-column-gap", renderRange(Option(key("column_spacing")), d))
		if rowGap {
			c.prop("grid-row-gap", renderRange(Option(key("column_spacing")), d))
		}
		c.sel(inner + " .widget")
		c.prop("margin-bottom", renderRange(Option(key("widget_spacing")), d))
	}
	divider := func(d string) {
		c.sel(inner + " .site-footer-section:not(:last-child):after")
		c.prop("border-right", border(SubOption(key("column_border"), d)))
		if gap := renderRange(Option(key("column_spacing")), d); Truthy(gap) {
			c.p("right", "calc(-"+gap.String()+" / 2)")
		}
	}
	c.sel(wrap)
	c.bg(SubOption(key("background"), "desktop"))
	c.font(Option(key("widget_content")), "")
	c.prop("border-top", border(SubOption(key("top_border"), "desktop")))
	c.prop("border-bottom", border(SubOption(key("bottom_border"), "desktop")))
	c.colors("color", key("link_colors"), ".site-footer .site-"+row+"-footer-wrap a"+link,
		".site-footer .site-"+row+"-footer-wrap a"+link+":hover")
	spacing("desktop")
	c.sel(inner + " .widget-area .widget-title")
	c.font(Option(key("widget_title")), "")
	divider("desktop")
	c.each(q, func(d string) {
		c.sel(wrap)
		c.bg(SubOption(key("background"), d))
		c.prop("border-top", border(SubOption(key("top_border"), d)))
		c.prop("border-bottom", border(SubOption(key("bottom_border"), d)))
		c.fontAt(key("widget_content"), d, false)
		c.sel(inner + " .widget-area .widget-title")
		c.fontAt(key("widget_title"), d, false)
		spacing(d)
		divider(d)
	})
}

// social is the CSS of a social item, the header's, the mobile header's or the footer's.
func social(c *CSS, k, wrap, inner, button, label string) {
	c.sel(wrap)
	c.prop("margin", measure(Option(k+"_margin")))
	c.sel(inner)
	c.prop("font-size", renderSize(Option(k+"_icon_size")))
	c.prop("gap", renderSize(Option(k+"_item_spacing")))
	brand := Option(k + "_brand")
	c.sel(button)
	if !brand.Is("always") && !brand.Is("untilhover") {
		c.prop("color", renderColor(SubOption(k+"_color", "color")))
		c.prop("background", renderColor(SubOption(k+"_background", "color")))
	}
	c.prop("border", border(Option(k+"_border")))
	c.prop("border-color", renderColor(SubOption(k+"_border_colors", "color")))
	c.prop("border-radius", renderSize(Option(k+"_border_radius")))
	c.sel(button + ":hover")
	if !brand.Is("always") && !brand.Is("onhover") {
		c.prop("color", renderColor(SubOption(k+"_color", "hover")))
		c.prop("background", renderColor(SubOption(k+"_background", "hover")))
	}
	c.prop("border-color", renderColor(SubOption(k+"_border_colors", "hover")))
	c.sel(label)
	c.font(Option(k+"_typography"), "")
}
