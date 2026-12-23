// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

// The nav_menus component with its navigation widget setting, the
// accessibility, custom_logo and microdata components.

func init() {
	action("after_setup_theme", 10, 1, func([]V) {
		failed("register_nav_menus", site.h.RegisterNavMenus([][2]string{{"primary", EscHTML(__("Primary"))}, {"secondary", EscHTML(__("Secondary"))},
			{"mobile", EscHTML(__("Mobile"))}, {"footer", EscHTML(__("Footer"))}}))
	})
	filter("nav_menu_item_title", 10, 4, func(a []V) V { return dropdownSymbol(a[0], a[1], a[2]) })
	filter("walker_nav_menu_start_el", 10, 4, func(a []V) V { return mobileDropdownSymbol(a[0], a[1], a[3]) })
	filter("widget_nav_menu_args", 10, 4, func(a []V) V { return navWidgetArgs(a[0], a[2], a[3]) })
	filter("nav_menu_link_attributes", 10, 2, func(a []V) V { return ariaCurrent(a[0], a[1]) })
	filter("page_menu_link_attributes", 10, 2, func(a []V) V { return ariaCurrent(a[0], a[1]) })
	action("kadence_before_header", 2, 1, func([]V) {
		w("\t\t<a class=\"skip-link screen-reader-text scroll-ignore\" href=\"#main\">", EscHTML(__("Skip to content")), "</a>\n\t\t")
	})
	action("after_setup_theme", 10, 1, func([]V) {
		failed("add_theme_support", site.h.AddSupport("custom-logo", applyFilters("kadence_custom_logo_args",
			Map("height", 80, "width", 200, "flex-width", true, "flex-height", true))))
	})
	// disable_sitemap_filter() on init adds __return_false when the option is on.
	filter("wp_sitemaps_enabled", 10, 1, func(a []V) V {
		if On("disable_sitemap") {
			return B(false)
		}
		return a[0]
	})
}

// navMenuActive is is_primary_nav_menu_active() and the others.
func navMenuActive(location string) bool { return is("has_nav_menu", S(location)) }

// setIfMissing is `if ( ! isset( $args[ $k ] ) ) $args[ $k ] = $v`.
func setIfMissing(args V, k string, v V) {
	if !args.Isset(k) {
		args.Set(k, v)
	}
}

// displayNavMenu is display_primary_nav_menu() and the others of a location.
func displayNavMenu(location string, args V) {
	setIfMissing(args, "container", S("ul"))
	switch location {
	case "mobile":
		setIfMissing(args, "addon_support", B(true))
		if !args.Isset("mega_support") && Truthy(applyFilters("kadence_mobile_allow_mega_support", B(true))) {
			args.Set("mega_support", B(true))
		}
		args.Set("show_toggles", B(On("mobile_navigation_collapse")))
	case "footer":
		setIfMissing(args, "depth", I(1))
		setIfMissing(args, "addon_support", B(true))
	default:
		setIfMissing(args, "sub_arrows", B(true))
		setIfMissing(args, "mega_support", B(true))
		setIfMissing(args, "addon_support", B(true))
	}
	args.Set("theme_location", S(location))
	w(tag("wp_nav_menu", args))
}

// displayFallbackMenu is display_fallback_menu(): the first five pages in
// wp_page_menu(), with change_page_menu_classes() over it.
func displayFallbackMenu() {
	var ids []string
	for _, id := range get("get_posts", Map("post_type", "page", "orderby", "menu_order title", "order", "ASC", "posts_per_page", 5,
		"fields", "ids")).Values() {
		ids = append(ids, id.String())
	}
	menu := tag("wp_page_menu", Map("depth", -1, "include", strings.Join(ids, ","), "show_home", false, "before", "", "after", "",
		"menu_id", "primary-menu", "menu_class", "menu", "container", "ul"))
	w(strings.ReplaceAll(menu, "page_item", "menu-item"))
}

func hasChildren(item V) bool {
	classes := item.Get("classes")
	return !Empty(classes) && InArray("menu-item-has-children", classes)
}

// dropdownSymbol is filter_primary_nav_menu_dropdown_symbol().
func dropdownSymbol(title, item, args V) V {
	if Empty(args.Get("sub_arrows")) || !hasChildren(item) {
		return title
	}
	return S(`<span class="nav-drop-title-wrap">` + title.String() + `<span class="dropdown-nav-toggle">` +
		GetIcon("arrow-down", "", true, false) + `</span></span>`)
}

// mobileDropdownSymbol is filter_mobile_nav_menu_dropdown_symbol(), AMP left out.
func mobileDropdownSymbol(output, item, args V) V {
	if Empty(args.Get("show_toggles")) || !hasChildren(item) {
		return output
	}
	menuID := ".menu"
	if id := args.Get("menu_id"); !Empty(id) {
		menuID = "#" + id.String()
	}
	target := menuID + " .menu-item-" + item.Get("ID").String() + " > .sub-menu"
	return S(`<div class="drawer-nav-drop-wrap">` + output.String() + `<button class="drawer-sub-toggle" data-toggle-duration="10" data-toggle-target="` +
		EscHTML(target) + `" aria-expanded="false"><span class="screen-reader-text">` + EscHTML(__("Toggle child menu")) + `</span>` +
		GetIcon("arrow-down", "", false, false) + `</button></div>`)
}

// navWidgetArgs is Nav_Widget_Settings::frontend_settings(); its widget form and save are the admin's.
func navWidgetArgs(navArgs, args, instance V) V {
	if !Truthy(instance.Get("collapse")) {
		return navArgs
	}
	navArgs = navArgs.Copy()
	navArgs.Set("show_toggles", B(true))
	navArgs.Set("container_class", S("collapse-sub-navigation"))
	navArgs.Set("menu_class", S("menu has-collapse-sub-nav"))
	if !navArgs.Isset("menu_id") && args.Isset("widget_id") {
		navArgs.Set("menu_id", S("menu-"+args.Get("widget_id").String()))
	}
	return navArgs
}

// ariaCurrent is filter_nav_menu_link_attributes_aria_current().
func ariaCurrent(atts, item V) V {
	current := false
	if item.Isset("current") {
		current = Truthy(item.Get("current"))
	} else if id := item.Get("ID"); !Empty(id) {
		post := get("get_the_ID")
		current = !Empty(post) && post.Int() == id.Int()
	}
	if current {
		atts = atts.Copy()
		atts.Set("aria-current", S("page"))
	}
	return atts
}

// printMicrodata is kadence()->print_microdata( $context ).
func printMicrodata(context string) {
	if !On("microdata") || !Truthy(applyFilters("kadence_microdata", B(true), S(context))) {
		return
	}
	w(GetMicrodata(context))
}

// GetMicrodata is the microdata component's get_microdata(); WooCommerce's product type is left out.
func GetMicrodata(context string) string {
	itemtype := func(t string) string { return `itemtype="https://schema.org/` + EscHTML(t) + `" itemscope` }
	data := ""
	switch context {
	case "html":
		t := "WebPage"
		if is("is_home") || is("is_archive") || is("is_attachment") || is("is_tax") || is("is_single") {
			t = "Blog"
		} else if is("is_author") {
			t = "ProfilePage"
		}
		if is("is_search") {
			t = "SearchResultsPage"
		}
		data = itemtype(applyFilters("kadence_html_itemtype", S(t)).String())
	case "header":
		data = itemtype("WPHeader")
	case "navigation":
		data = itemtype("SiteNavigationElement")
	case "article":
		data = itemtype(applyFilters("kadence_article_itemtype", S("CreativeWork")).String())
	case "post-author", "comment-author":
		data = `itemprop="author" ` + itemtype("Person")
	case "comment-body":
		data = itemtype("Comment")
	case "sidebar":
		data = itemtype("WPSideBar")
	case "footer":
		data = itemtype("WPFooter")
	case "video":
		data = `itemprop="video" itemtype="http://schema.org/VideoObject" itemscope`
	default:
		return ""
	}
	return applyFilters("kadence_"+context+"_schema", S(data)).String()
}
