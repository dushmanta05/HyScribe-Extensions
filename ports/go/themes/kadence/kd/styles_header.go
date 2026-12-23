// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

const (
	sticky      = "#masthead .kadence-sticky-header.item-is-fixed:not(.item-at-start)"
	stickyWrap  = "#masthead .kadence-sticky-header.item-is-fixed:not(.item-at-start):not(.site-header-row-container):not(.item-hidden-above):not(.site-main-header-wrap), #masthead .kadence-sticky-header.item-is-fixed:not(.item-at-start):not(.item-hidden-above) > .site-header-row-container-inner"
	masthead    = "#masthead, #masthead .kadence-sticky-header.item-is-fixed:not(.item-at-start):not(.site-header-row-container):not(.site-main-header-wrap), #masthead .kadence-sticky-header.item-is-fixed:not(.item-at-start) > .site-header-row-container-inner"
	drawerInner = "#mobile-drawer .drawer-inner, #mobile-drawer.popup-drawer-layout-fullwidth.popup-drawer-animation-slice .pop-portion-bg, #mobile-drawer.popup-drawer-layout-fullwidth.popup-drawer-animation-slice.pop-animated.show-drawer .drawer-inner"
	stuckRows   = ".site-main-header-wrap.site-header-row-container.site-header-focus-item.site-header-row-layout-standard.kadence-sticky-header.item-is-fixed.item-is-stuck, .site-header-upper-inner-wrap.kadence-sticky-header.item-is-fixed.item-is-stuck, .site-header-inner-wrap.kadence-sticky-header.item-is-fixed.item-is-stuck, .site-top-header-wrap.site-header-row-container.site-header-focus-item.site-header-row-layout-standard.kadence-sticky-header.item-is-fixed.item-is-stuck, .site-bottom-header-wrap.site-header-row-container.site-header-focus-item.site-header-row-layout-standard.kadence-sticky-header.item-is-fixed.item-is-stuck"
	// The primary navigation's parent active selectors, with the source's whitespace.
	parentAfter  = "\n\t\t\t\t\t.header-navigation[class*=\"header-navigation-style-underline\"] .header-menu-container.primary-menu-container>ul>li.current-menu-ancestor>a:after,\n\t\t\t\t\t.header-navigation[class*=\"header-navigation-style-underline\"] .header-menu-container.primary-menu-container>ul>li.current-page-parent>a:after,\n\t\t\t\t\t.header-navigation[class*=\"header-navigation-style-underline\"] .header-menu-container.primary-menu-container>ul>li.current-product-ancestor>a:after\n\t\t\t\t"
	parentActive = "\n\t\t\t\t\t.main-navigation .primary-menu-container > ul > li.menu-item.current-menu-item > a, \n\t\t\t\t\t.main-navigation .primary-menu-container > ul > li.menu-item.current-menu-ancestor > a, \n\t\t\t\t\t.main-navigation .primary-menu-container > ul > li.menu-item.current-page-parent > a,\n\t\t\t\t\t.main-navigation .primary-menu-container > ul > li.menu-item.current-product-ancestor > a\n\t\t\t\t"
	searchFields = "#search-drawer .drawer-inner .drawer-content form input.search-field, #search-drawer .drawer-inner .drawer-content form .kadence-search-icon-wrap, #search-drawer .drawer-header"
	searchFocus  = `#search-drawer .drawer-inner .drawer-content form input.search-field:focus, #search-drawer .drawer-inner .drawer-content form input.search-submit:hover ~ .kadence-search-icon-wrap, #search-drawer .drawer-inner .drawer-content form button[type="submit"]:hover ~ .kadence-search-icon-wrap`
)

// both joins a selector of the sticky header with the same in two places.
func both(prefix, a, b string) string { return prefix + " " + a + ", " + prefix + " " + b }

// headerCSS is generate_header_css(). Its WooCommerce cart items are left out.
func headerCSS() string {
	c := &CSS{}
	q := mediaQueries()
	switchAt := SubOption("header_mobile_switch", "size")
	if Truthy(switchAt) {
		q["tablet"] = S("(max-width: " + F(num(switchAt)-1).String() + "px)")
		q["desktop"] = S("(min-width: " + switchAt.String() + "px)")
	}
	wideWidths() // computed and unused, as in PHP
	desktop := Option("header_desktop_items")
	mobile := Option("header_mobile_items")
	if Truthy(switchAt) {
		c.sel(".wp-site-blocks #mobile-header")
		c.p("display", "block")
		c.sel(".wp-site-blocks #main-header")
		c.p("display", "none")
		c.startMedia(q["desktop"])
		c.sel(".wp-site-blocks #mobile-header")
		c.p("display", "none")
		c.sel(".wp-site-blocks #main-header")
		c.p("display", "block")
		c.stop()
	}
	c.startMedia(q["tablet"])
	c.sel(".mobile-transparent-header #masthead")
	c.p("position", "absolute")
	c.p("left", "0px")
	c.p("right", "0px")
	c.p("z-index", "100")
	c.sel(".kadence-scrollbar-fixer.mobile-transparent-header #masthead")
	c.p("right", "var(--scrollbar-offset,0)")
	c.sel(".mobile-transparent-header #masthead, .mobile-transparent-header .site-top-header-wrap .site-header-row-container-inner, .mobile-transparent-header .site-main-header-wrap .site-header-row-container-inner, .mobile-transparent-header .site-bottom-header-wrap .site-header-row-container-inner")
	c.p("background", "transparent")
	c.sel(".site-header-row-tablet-layout-fullwidth, .site-header-row-tablet-layout-standard")
	c.p("padding", "0px")
	c.stop()
	c.startMedia(q["desktop"])
	c.sel("body.elementor-editor-active.transparent-header #masthead, body.fl-builder-edit.transparent-header #masthead, body.vc_editor.transparent-header #masthead, body.brz-ed.transparent-header #masthead")
	c.p("z-index", "0")
	c.sel(".transparent-header #masthead")
	c.p("position", "absolute")
	c.p("left", "0px")
	c.p("right", "0px")
	c.p("z-index", "100")
	c.sel(".transparent-header.kadence-scrollbar-fixer #masthead")
	c.p("right", "var(--scrollbar-offset,0)")
	c.sel(".transparent-header #masthead, .transparent-header .site-top-header-wrap .site-header-row-container-inner, .transparent-header .site-main-header-wrap .site-header-row-container-inner, .transparent-header .site-bottom-header-wrap .site-header-row-container-inner")
	c.p("background", "transparent")
	c.stop()
	// The Customizer's preview, which also prints the logo rules, is left out.
	if On("custom_logo") {
		logoWidth(c, q, "logo_width", ".site-branding a.brand img", ".site-branding a.brand img.svg-logo-image")
	}
	if !On("custom_logo") && On("use_logo_icon") {
		logoWidth(c, q, "logo_icon_width", ".site-branding a.brand .logo-icon", "")
		c.sel(".site-branding a.brand .logo-icon")
		c.prop("color", renderColor(SubOption("logo_icon_color", "color")))
	}
	c.sel(".site-branding")
	c.prop("padding", responsiveMeasure(Option("header_logo_padding"), "desktop", true))
	c.each(q, func(d string) {
		c.sel(".site-branding")
		c.prop("padding", responsiveMeasure(Option("header_logo_padding"), d, true))
	})
	includes := brandIncludesCSS(Option("logo_layout"))
	if inStrings("title", includes) {
		c.sel(".site-branding .site-title")
		c.font(Option("brand_typography"), "")
		c.sel(".site-branding .site-title:hover")
		c.prop("color", renderColor(SubOption("brand_typography_color", "hover")))
		c.sel("body.home .site-branding .site-title")
		c.prop("color", renderColor(SubOption("brand_typography_color", "active")))
	}
	if inStrings("tagline", includes) {
		c.sel(".site-branding .site-description")
		c.font(Option("brand_tag_typography"), "")
	}
	c.each(q, func(d string) {
		c.sel(".site-branding .site-title")
		c.fontAt("brand_typography", d, true)
		c.sel(".site-branding .site-description")
		c.fontAt("brand_tag_typography", d, true)
	})
	c.bgEach(q, masthead, "header_wrap_background")
	for _, row := range []string{"main", "top", "bottom"} {
		if displayHeaderRow(row, "header_desktop_items") || displayHeaderRow(row, "header_mobile_items") {
			headerRowCSS(c, q, row)
		}
	}
	if !OptionIs("header_sticky", "no") || !OptionIs("mobile_header_sticky", "no") {
		stickyHeader(c, q)
	}
	if DeskTransparentHeader() || MobileTransparentHeader() {
		transparentHeader(c, q)
	}
	if searchForValue("navigation", desktop) {
		navigation(c, "primary", ".main-navigation .primary-menu-container", ".main-navigation .primary-menu-container", "primary_nav", parentAfter, parentActive)
	}
	if searchForValue("navigation-2", desktop) {
		navigation(c, "secondary", ".secondary-navigation .secondary-menu-container", ".secondary-navigation .primary-menu-container", "", "", "")
	}
	dropdown(c)
	mobileTrigger(c, q)
	mobileNavigationCSS(c, q)
	drawer(c, q)
	if searchForValue("button", desktop) {
		button(c, nil, "header_button", "#main-header .header-button", "#main-header .header-button.button-size-custom")
	}
	if searchForValue("html", desktop) {
		c.sel(".header-html")
		c.font(Option("header_html_typography"), "")
		c.prop("margin", measure(Option("header_html_margin")))
		c.colors("color", "header_html_link_color", ".header-html a", ".header-html a:hover")
	}
	if searchForValue("social", desktop) {
		social(c, "header_social", ".header-social-wrap", ".header-social-wrap .header-social-inner-wrap",
			".header-social-wrap .header-social-inner-wrap .social-button", ".header-social-wrap .social-button .social-label")
	}
	if searchForValue("mobile-social", mobile) {
		social(c, "header_mobile_social", ".header-mobile-social-wrap", ".header-mobile-social-wrap .header-mobile-social-inner-wrap",
			".header-mobile-social-wrap .header-mobile-social-inner-wrap .social-button", ".header-mobile-social-wrap .social-button .social-label")
	}
	if searchForValue("search", desktop) || searchForValue("search", mobile) {
		search(c, q)
	}
	if searchForValue("mobile-button", mobile) {
		button(c, q, "mobile_button", ".mobile-header-button-wrap .mobile-header-button-inner-wrap .mobile-header-button", "")
	}
	if searchForValue("mobile-html", mobile) {
		c.sel(".mobile-html")
		c.font(Option("mobile_html_typography"), "")
		c.prop("margin", measure(Option("mobile_html_margin")))
		c.fontEach(q, ".mobile-html", "mobile_html_typography", false)
		c.colors("color", "mobile_html_link_color", ".mobile-html a", ".mobile-html a:hover")
	}
	return c.out()
}

// logoWidth is a logo's max-width on each device where its width is set; svg also gets the width.
func logoWidth(c *CSS, q queries, key, selector, svg string) {
	width := Option(key)
	for _, d := range []string{"desktop", "tablet", "mobile"} {
		size := width.At("size", d)
		if !Truthy(size) {
			continue
		}
		unit := nonEmpty(width.Get("unit"), d, S("px")).String()
		if d != "desktop" {
			c.startMedia(q[d])
		}
		c.sel(selector)
		c.p("max-width", size.String()+unit)
		if svg != "" {
			c.sel(svg)
			c.p("width", size.String()+unit)
		}
		if d != "desktop" {
			c.stop()
		}
	}
}

// brandIncludesCSS are the parts of the logo layout's devices: logo, title and tagline.
func brandIncludesCSS(layout V) []string {
	var includes []string
	if !layout.IsArray() || !layout.Isset("include") {
		return nil
	}
	for _, d := range []string{"desktop", "tablet", "mobile"} {
		inc := layout.At("include", d)
		if !Truthy(inc) {
			continue
		}
		for _, part := range []string{"logo", "title", "tagline"} {
			if strings.Contains(inc.String(), part) && !inStrings(part, includes) {
				includes = append(includes, part)
			}
		}
	}
	return includes
}

// headerRowCSS is the CSS of a header row, main, top or bottom.
func headerRowCSS(c *CSS, q queries, row string) {
	key := func(k string) string { return "header_" + row + "_" + k }
	wrap := ".site-" + row + "-header-wrap .site-header-row-container-inner"
	inner := ".site-" + row + "-header-inner-wrap"
	c.sel(wrap)
	c.bg(SubOption(key("background"), "desktop"))
	c.prop("border-top", border(SubOption(key("top_border"), "desktop")))
	c.prop("border-bottom", border(SubOption(key("bottom_border"), "desktop")))
	c.sel(inner)
	c.prop("min-height", renderRange(Option(key("height")), "desktop"))
	c.each(q, func(d string) {
		c.sel(wrap)
		c.bg(SubOption(key("background"), d))
		c.prop("border-top", headerResponsiveBorder(Option(key("top_border")), d))
		c.prop("border-bottom", headerResponsiveBorder(Option(key("bottom_border")), d))
		c.sel(inner)
		c.prop("min-height", renderRange(Option(key("height")), d))
	})
	c.sel(wrap + ">.site-container")
	c.prop("padding", responsiveMeasure(Option(key("padding")), "desktop", false))
	c.each(q, func(d string) {
		c.sel(wrap + ">.site-container")
		c.prop("padding", responsiveMeasure(Option(key("padding")), d, false))
	})
	c.bgEach(q, ".transparent-header #masthead "+wrap, key("trans_background"))
}

// colorSet is color, background and border colors of a colors option for a state and its hover.
func (c *CSS) colorSet(key string, withBorder bool, selector, hover string) {
	c.sel(selector)
	c.prop("color", renderColor(SubOption(key, "color")))
	c.prop("background", renderColor(SubOption(key, "background")))
	if withBorder {
		c.prop("border-color", renderColor(SubOption(key, "border")))
	}
	c.sel(hover)
	c.prop("color", renderColor(SubOption(key, "hover")))
	c.prop("background", renderColor(SubOption(key, "backgroundHover")))
	if withBorder {
		c.prop("border-color", renderColor(SubOption(key, "borderHover")))
	}
}

// navColors is the color and background of a navigation's state.
func (c *CSS) navColors(prefix, state string) {
	c.prop("color", renderColor(SubOption(prefix+"_color", state)))
	c.prop("background", renderColor(SubOption(prefix+"_background", state)))
}

func stickyHeader(c *CSS, q queries) {
	c.sel(both(sticky, ".site-branding a.brand .logo-icon", ".site-branding a.brand .logo-icon"))
	c.prop("color", renderColor(SubOption("header_sticky_logo_icon_color", "color")))
	c.sel(stickyWrap)
	c.bg(SubOption("header_sticky_background", "desktop"))
	c.prop("border-bottom", border(SubOption("header_sticky_bottom_border", "desktop")))
	c.sel(stuckRows)
	c.prop("box-shadow", renderShadow(Option("header_sticky_box_shadow")))
	c.each(q, func(d string) {
		c.sel(stickyWrap)
		c.bg(SubOption("header_sticky_background", d))
		c.prop("border-bottom", border(SubOption("header_sticky_bottom_border", d)))
	})
	c.sel(both(sticky, ".site-branding .site-title", ".site-branding .site-description"))
	c.prop("color", renderColor(SubOption("header_sticky_site_title_color", "color")))
	c.sel(sticky + " .header-menu-container > ul > li > a")
	c.navColors("header_sticky_navigation", "color")
	c.sel(both(sticky, ".mobile-toggle-open-container .menu-toggle-open", ".search-toggle-open-container .search-toggle-open"))
	c.prop("color", renderColor(SubOption("header_sticky_navigation_color", "color")))
	c.sel(sticky + " .header-menu-container > ul > li > a:hover")
	c.navColors("header_sticky_navigation", "hover")
	c.sel(both(sticky, ".mobile-toggle-open-container .menu-toggle-open:hover", ".mobile-toggle-open-container .menu-toggle-open:focus") +
		", " + both(sticky, ".search-toggle-open-container .search-toggle-open:hover", ".search-toggle-open-container .search-toggle-open:focus"))
	c.prop("color", renderColor(SubOption("header_sticky_navigation_color", "hover")))
	c.sel(both(sticky, ".header-menu-container > ul > li.current-menu-item > a", ".header-menu-container > ul > li.current_page_item > a") +
		", " + both(sticky, ".header-menu-container > ul > li.current_page_parent > a", ".header-menu-container > ul > li.current_page_ancestor > a"))
	c.navColors("header_sticky_navigation", "active")
	c.colorSet("header_sticky_button_color", true, both(sticky, ".header-button", ".mobile-header-button-wrap .mobile-header-button"),
		both(sticky, ".header-button:hover", ".mobile-header-button-wrap .mobile-header-button:hover"))
	c.colorSet("header_sticky_social_color", true, both(sticky, ".header-social-wrap a.social-button", ".header-mobile-social-wrap a.social-button"),
		both(sticky, ".header-social-wrap a.social-button:hover", ".header-mobile-social-wrap a.social-button:hover"))
	c.colorSet("header_sticky_cart_color", false, both(sticky, ".header-cart-wrap .header-cart-button", ".header-mobile-cart-wrap .header-cart-button"),
		both(sticky, ".header-cart-wrap .header-cart-button:hover", ".header-mobile-cart-wrap .header-cart-button .header-cart-total:hover"))
	c.colorSet("header_sticky_cart_total_color", false,
		both(sticky, ".header-cart-wrap .header-cart-button .header-cart-total", ".header-mobile-cart-wrap .header-cart-button .header-cart-total"),
		both(sticky, ".header-cart-wrap .header-cart-button:hover .header-cart-total", ".header-mobile-cart-wrap .header-cart-button:hover .header-cart-total"))
	c.htmlColors("header_sticky_html_color", func(s string) string { return both(sticky, ".header-html"+s, ".mobile-html"+s) })
	if On("header_sticky_custom_logo") {
		c.sel(sticky + " .site-branding img")
		c.prop("max-width", renderRange(Option("header_sticky_logo_width"), "desktop"))
		c.each(q, func(d string) {
			c.sel(sticky + " .site-branding img")
			c.prop("max-width", renderRange(Option("header_sticky_logo_width"), d))
		})
	}
}

// htmlColors is the text, link and link hover colors of an HTML item, sel giving each selector from its suffix.
func (c *CSS) htmlColors(key string, sel func(suffix string) string) {
	for _, s := range [][2]string{{"color", ""}, {"link", " a"}, {"hover", " a:hover"}} {
		c.sel(sel(s[1]))
		c.prop("color", renderColor(SubOption(key, s[0])))
	}
}

func transparentHeader(c *CSS, q queries) {
	if On("transparent_header_custom_logo") {
		c.sel(".transparent-header #main-header .site-branding img")
		c.prop("max-width", renderRange(Option("transparent_header_logo_width"), "desktop"))
		c.each(q, func(d string) {
			c.sel(".transparent-header #main-header .site-branding img, .mobile-transparent-header #mobile-header .site-branding img")
			c.prop("max-width", renderRange(Option("transparent_header_logo_width"), d))
		})
	}
	c.sel(".transparent-header .site-branding a.brand .logo-icon")
	c.prop("color", renderColor(SubOption("transparent_logo_icon_color", "color")))
	c.sel(".transparent-header #wrapper #masthead")
	c.bg(SubOption("transparent_header_background", "desktop"))
	c.prop("border-bottom", border(SubOption("transparent_header_bottom_border", "desktop")))
	c.each(q, func(d string) {
		c.sel(".transparent-header #wrapper #masthead")
		c.bg(SubOption("transparent_header_background", d))
		c.prop("border-bottom", border(SubOption("transparent_header_bottom_border", d)))
	})
	c.sel(".transparent-header #main-header .site-title, .transparent-header #main-header .site-branding .site-description, .mobile-transparent-header #mobile-header .site-branding .site-title, .mobile-transparent-header #mobile-header .site-branding .site-description")
	c.prop("color", renderColor(SubOption("transparent_header_site_title_color", "color")))
	c.sel(".transparent-header .header-navigation .header-menu-container > ul > li.menu-item > a")
	c.navColors("transparent_header_navigation", "color")
	c.sel(".mobile-transparent-header .mobile-toggle-open-container .menu-toggle-open, .transparent-header .search-toggle-open-container .search-toggle-open")
	c.prop("color", renderColor(SubOption("transparent_header_navigation_color", "color")))
	c.sel(".transparent-header .header-navigation .header-menu-container > ul > li.menu-item > a:hover")
	c.navColors("transparent_header_navigation", "hover")
	c.sel(".mobile-transparent-header .mobile-toggle-open-container .menu-toggle-open:hover, .transparent-header .mobile-toggle-open-container .menu-toggle-open:focus, .transparent-header .search-toggle-open-container .search-toggle-open:hover, .transparent-header .search-toggle-open-container .search-toggle-open:focus")
	c.prop("color", renderColor(SubOption("transparent_header_navigation_color", "hover")))
	c.sel(".transparent-header .header-navigation .header-menu-container > ul > li.menu-item.current-menu-item > a, .transparent-header .header-menu-container > ul > li.menu-item.current_page_item > a")
	c.navColors("transparent_header_navigation", "active")
	c.colorSet("transparent_header_button_color", true,
		".transparent-header #main-header .header-button, .mobile-transparent-header .mobile-header-button-wrap .mobile-header-button",
		".transparent-header #main-header .header-button:hover, .mobile-transparent-header .mobile-header-button-wrap .mobile-header-button:hover")
	c.colorSet("transparent_header_social_color", true,
		".transparent-header .header-social-wrap a.social-button, .mobile-transparent-header #mobile-header .header-mobile-social-wrap a.social-button",
		".transparent-header .header-social-wrap a.social-button:hover, .mobile-transparent-header #mobile-header .header-mobile-social-wrap a.social-button:hover")
	c.colorSet("transparent_header_cart_color", false,
		".transparent-header #main-header .header-cart-wrap .header-cart-button, .mobile-transparent-header #mobile-header .header-mobile-cart-wrap .header-cart-button",
		".transparent-header #main-header .header-cart-wrap .header-cart-button:hover, .mobile-transparent-header #mobile-header .header-mobile-cart-wrap .header-cart-button:hover")
	c.colorSet("transparent_header_cart_total_color", false,
		".transparent-header #main-header .header-cart-wrap .header-cart-button .header-cart-total, .mobile-transparent-header #mobile-header .header-mobile-cart-wrap .header-cart-button .header-cart-total",
		".transparent-header #main-header .header-cart-wrap .header-cart-button:hover .header-cart-total, .mobile-transparent-header #mobile-header .header-mobile-cart-wrap .header-cart-button:hover .header-cart-total")
	c.htmlColors("transparent_header_html_color", func(s string) string {
		return ".transparent-header #main-header .header-html" + s + ", .mobile-transparent-header .mobile-html" + s
	})
}

// navigation is a header navigation's CSS: menu is its menu container,
// toggle the container of its dropdown toggle, inherit its font's, and the
// selectors of its parent's active state where the primary one has its own.
func navigation(c *CSS, name, menu, toggle, inherit, after, active string) {
	k := name + "_navigation"
	underline := `.header-navigation[class*="header-navigation-style-underline"] .header-menu-container.` + name + "-menu-container>ul>li"
	c.sel(underline + ">a:after")
	c.p("width", "calc( 100% - "+renderSize(Option(k+"_spacing")).String()+")")
	c.sel(menu + " > ul > li.menu-item > a")
	c.prop("padding-left", renderHalfSize(Option(k+"_spacing")))
	c.prop("padding-right", renderHalfSize(Option(k+"_spacing")))
	if style := Option(k + "_style"); style.Is("standard") || style.Is("underline") {
		v := SubOption(k+"_vertical_spacing", "size").String() + SubOption(k+"_vertical_spacing", "unit").String()
		c.p("padding-top", v)
		c.p("padding-bottom", v)
	}
	c.navColors(k, "color")
	c.sel(toggle + " > ul > li.menu-item .dropdown-nav-special-toggle")
	c.prop("right", renderHalfSize(Option(k+"_spacing")))
	c.sel(menu + " > ul li.menu-item > a")
	c.font(Option(k+"_typography"), inherit)
	c.sel(menu + " > ul > li.menu-item > a:hover")
	c.navColors(k, "hover")
	switch {
	case !On(k + "_parent_active"):
		c.sel(menu + " > ul > li.menu-item.current-menu-item > a")
	case after != "":
		c.sel(after)
		c.p("transform", "scale(1, 1) translate(50%, 0)")
		c.sel(active)
	default:
		c.sel(underline + ".current-menu-ancestor>a:after")
		c.p("transform", "scale(1, 1) translate(50%, 0)")
		c.sel(menu + " > ul > li.menu-item.current-menu-item > a, " + menu + " > ul > li.menu-item.current-menu-ancestor > a")
	}
	c.navColors(k, "active")
}

func dropdown(c *CSS) {
	c.sel(".header-navigation .header-menu-container ul ul.sub-menu, .header-navigation .header-menu-container ul ul.submenu")
	c.prop("background", renderColor(SubOption("dropdown_navigation_background", "color")))
	c.prop("box-shadow", renderShadow(Option("dropdown_navigation_shadow")))
	c.sel(".header-navigation .header-menu-container ul ul li.menu-item, .header-menu-container ul.menu > li.kadence-menu-mega-enabled > ul > li.menu-item > a")
	c.prop("border-bottom", border(Option("dropdown_navigation_divider")))
	c.prop("border-radius", renderMeasure(Option("dropdown_navigation_border_radius")))
	c.sel(".header-navigation .header-menu-container ul ul li.menu-item > a")
	c.p("width", SubOption("dropdown_navigation_width", "size").String()+SubOption("dropdown_navigation_width", "unit").String())
	c.prop("padding-top", renderSize(Option("dropdown_navigation_vertical_spacing")))
	c.prop("padding-bottom", renderSize(Option("dropdown_navigation_vertical_spacing")))
	c.prop("color", renderColor(SubOption("dropdown_navigation_color", "color")))
	c.font(Option("dropdown_navigation_typography"), "")
	for _, s := range [][2]string{{"hover", ":hover"}, {"active", ".current-menu-item"}} {
		if s[0] == "hover" {
			c.sel(".header-navigation .header-menu-container ul ul li.menu-item > a:hover")
		} else {
			c.sel(".header-navigation .header-menu-container ul ul li.menu-item.current-menu-item > a")
		}
		c.navColors("dropdown_navigation", s[0])
		c.prop("border-radius", renderMeasure(Option("dropdown_navigation_border_radius")))
	}
}

func mobileTrigger(c *CSS, q queries) {
	c.sel(".mobile-toggle-open-container .menu-toggle-open, .mobile-toggle-open-container .menu-toggle-open:focus")
	c.prop("background", renderColor(SubOption("mobile_trigger_background", "color")))
	c.prop("color", renderColor(SubOption("mobile_trigger_color", "color")))
	c.prop("padding", measure(Option("mobile_trigger_padding")))
	c.font(Option("mobile_trigger_typography"), "")
	c.fontEach(q, ".mobile-toggle-open-container .menu-toggle-open", "mobile_trigger_typography", false)
	c.sel(".mobile-toggle-open-container .menu-toggle-open.menu-toggle-style-bordered")
	c.prop("border", border(Option("mobile_trigger_border")))
	c.sel(".mobile-toggle-open-container .menu-toggle-open .menu-toggle-icon")
	c.p("font-size", SubOption("mobile_trigger_icon_size", "size").String()+SubOption("mobile_trigger_icon_size", "unit").String())
	c.sel(".mobile-toggle-open-container .menu-toggle-open:hover, .mobile-toggle-open-container .menu-toggle-open:focus-visible")
	c.prop("color", renderColor(SubOption("mobile_trigger_color", "hover")))
	c.prop("background", renderColor(SubOption("mobile_trigger_background", "hover")))
}

func mobileNavigationCSS(c *CSS, q queries) {
	c.sel(".mobile-navigation ul li")
	c.font(Option("mobile_navigation_typography"), "")
	c.fontEach(q, ".mobile-navigation ul li", "mobile_navigation_typography", true)
	c.sel(".mobile-navigation ul li a")
	v := SubOption("mobile_navigation_vertical_spacing", "size").String() + SubOption("mobile_navigation_vertical_spacing", "unit").String()
	c.p("padding-top", v)
	c.p("padding-bottom", v)
	for _, s := range [][2]string{
		{"color", ".mobile-navigation ul li > a, .mobile-navigation ul li.menu-item-has-children > .drawer-nav-drop-wrap"},
		{"hover", ".mobile-navigation ul li > a:hover, .mobile-navigation ul li.menu-item-has-children > .drawer-nav-drop-wrap:hover"},
		{"active", ".mobile-navigation ul li.current-menu-item > a, .mobile-navigation ul li.current-menu-item.menu-item-has-children > .drawer-nav-drop-wrap"},
	} {
		c.sel(s[1])
		c.prop("background", renderColor(SubOption("mobile_navigation_background", s[0])))
		c.prop("color", renderColor(SubOption("mobile_navigation_color", s[0])))
	}
	c.sel(".mobile-navigation ul li.menu-item-has-children .drawer-nav-drop-wrap, .mobile-navigation ul li:not(.menu-item-has-children) a")
	c.prop("border-bottom", border(Option("mobile_navigation_divider")))
	c.sel(".mobile-navigation:not(.drawer-navigation-parent-toggle-true) ul li.menu-item-has-children .drawer-nav-drop-wrap button")
	c.prop("border-left", border(Option("mobile_navigation_divider")))
}

// unitOf is `$w['unit'][ $device ] ?? ( $w['unit'] ?? 'px' )`.
func unitOf(width V, device string) string {
	unit := width.Get("unit")
	if u := unit.Get(device); u.K != Null {
		return u.String()
	}
	if unit.K != Null {
		return unit.String()
	}
	return "px"
}

// drawer is the mobile popout's CSS.
func drawer(c *CSS, q queries) {
	width := Option("header_popup_width")
	maxWidth := Option("header_popup_content_max_width")
	for _, d := range []string{"desktop", "tablet", "mobile"} {
		c.sel(drawerInner)
		if d != "desktop" {
			c.startMedia(q[d])
		}
		c.bg(SubOption("header_popup_background", d))
		if size := width.At("size", d); OptionIs("header_popup_layout", "sidepanel") && Truthy(size) {
			c.p("width", size.String()+unitOf(width, d))
		}
		c.sel("#mobile-drawer .drawer-content")
		if size := maxWidth.At("size", d); Truthy(size) {
			c.p("max-width", size.String()+unitOf(maxWidth, d))
			c.p("margin", "0 auto")
		}
		if d != "desktop" {
			c.stop()
		}
	}
	c.sel("#mobile-drawer .drawer-header .drawer-toggle")
	c.prop("padding", measure(Option("header_popup_close_padding")))
	c.p("font-size", SubOption("header_popup_close_icon_size", "size").String()+SubOption("header_popup_close_icon_size", "unit").String())
	c.sel("#mobile-drawer .drawer-header .drawer-toggle, #mobile-drawer .drawer-header .drawer-toggle:focus")
	c.prop("color", renderColor(SubOption("header_popup_close_color", "color")))
	c.prop("background", renderColor(SubOption("header_popup_close_background", "color")))
	c.sel("#mobile-drawer .drawer-header .drawer-toggle:hover, #mobile-drawer .drawer-header .drawer-toggle:focus:hover")
	c.prop("color", renderColor(SubOption("header_popup_close_color", "hover")))
	c.prop("background", renderColor(SubOption("header_popup_close_background", "hover")))
}

// button is the header's button or, with queries, the mobile header's.
func button(c *CSS, q queries, k, selector, custom string) {
	c.sel(selector)
	c.font(Option(k+"_typography"), "")
	c.prop("margin", measure(Option(k+"_margin")))
	c.prop("border-radius", measure(Option(k+"_radius")))
	c.prop("color", renderColor(SubOption(k+"_color", "color")))
	c.prop("background", renderColor(SubOption(k+"_background", "color")))
	c.prop("border", border(Option(k+"_border")))
	c.prop("border-color", renderColor(SubOption(k+"_border_colors", "color")))
	c.prop("box-shadow", renderShadow(Option(k+"_shadow")))
	if custom != "" {
		c.sel(custom)
		c.prop("padding", measure(Option(k+"_padding")))
	}
	if q != nil {
		c.fontEach(q, selector, k+"_typography", false)
	}
	c.sel(selector + ":hover")
	c.prop("color", renderColor(SubOption(k+"_color", "hover")))
	c.prop("background", renderColor(SubOption(k+"_background", "hover")))
	c.prop("border-color", renderColor(SubOption(k+"_border_colors", "hover")))
	c.prop("box-shadow", renderShadow(Option(k+"_shadow_hover")))
}

func search(c *CSS, q queries) {
	c.sel(".search-toggle-open-container .search-toggle-open")
	c.prop("background", renderColor(SubOption("header_search_background", "color")))
	c.prop("color", renderColor(SubOption("header_search_color", "color")))
	c.prop("padding", measure(Option("header_search_padding")))
	c.prop("margin", measure(Option("header_search_margin")))
	c.font(Option("header_search_typography"), "")
	c.fontEach(q, ".search-toggle-open-container .search-toggle-open", "header_search_typography", false)
	c.sel(".search-toggle-open-container .search-toggle-open.search-toggle-style-bordered")
	c.prop("border", border(Option("header_search_border")))
	if size := Option("header_search_icon_size"); Truthy(size) {
		logoWidthProp(c, q, size, ".search-toggle-open-container .search-toggle-open .search-toggle-icon", "font-size")
	}
	c.sel(".search-toggle-open-container .search-toggle-open:hover, .search-toggle-open-container .search-toggle-open:focus")
	c.prop("color", renderColor(SubOption("header_search_color", "hover")))
	c.prop("background", renderColor(SubOption("header_search_background", "hover")))
	c.sel(searchFields)
	c.prop("color", renderColor(SubOption("header_search_modal_color", "color")))
	c.sel(searchFocus)
	c.prop("color", renderColor(SubOption("header_search_modal_color", "hover")))
	c.bgEach(q, "#search-drawer .drawer-inner", "header_search_modal_background")
}

// logoWidthProp is a responsive size's property on each device where it is set.
func logoWidthProp(c *CSS, q queries, size V, selector, property string) {
	for _, d := range []string{"desktop", "tablet", "mobile"} {
		v := size.At("size", d)
		if !Truthy(v) {
			continue
		}
		unit := nonEmpty(size.Get("unit"), d, S("px")).String()
		if d != "desktop" {
			c.startMedia(q[d])
		}
		c.sel(selector)
		c.p(property, v.String()+unit)
		if d != "desktop" {
			c.stop()
		}
	}
}
