// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

// header.php, the header's template parts, inc/template-functions/header-functions.php
// and the custom_header component.

func init() {
	template("header.php", headerTemplate)
	template("template-parts/header/base.php", headerBase)
	template("template-parts/header/header-row.php", headerRow)
	template("template-parts/header/mobile.php", mobileHeaderBase)
	template("template-parts/header/mobile-header-row.php", mobileHeaderRow)
	// The items' files: each wraps its action in a div for the Customizer's section.
	for _, item := range []struct{ file, section, hook, comment string }{
		{"button", "kadence_customizer_header_button", "kadence_header_button", "header_button"},
		{"cart", "kadence_customizer_cart", "kadence_header_cart", "cart"},
		{"html", "kadence_customizer_header_html", "kadence_header_html", "header_html"},
		{"logo", "title_tagline", "kadence_site_branding", "title_tagline"},
		{"mobile-button", "kadence_customizer_mobile_button", "kadence_mobile_button", "mobile_button"},
		{"mobile-cart", "kadence_customizer_mobile_cart", "kadence_mobile_cart", "mobile_cart"},
		{"mobile-html", "kadence_customizer_mobile_html", "kadence_mobile_html", "mobile_html"},
		{"mobile-logo", "title_tagline", "kadence_mobile_site_branding", "title_tagline"},
		{"mobile-social", "kadence_customizer_mobile_social", "kadence_mobile_social", "mobile_social"},
		{"popup-toggle", "kadence_customizer_mobile_trigger", "kadence_navigation_popup_toggle", "mobile_trigger"},
		{"search", "kadence_customizer_header_search", "kadence_header_search", "header_search"},
		{"social", "kadence_customizer_header_social", "kadence_header_social", "header_social"},
	} {
		item := item
		class := "site-header-item site-header-focus-item"
		if item.file == "popup-toggle" {
			class += " site-header-item-navgation-popup-toggle"
		}
		template("template-parts/header/"+item.file+".php", func() {
			w(`<div class="`, class, `" data-section="`, item.section, "\">\n\t")
			do(item.hook)
			w(`</div><!-- data-section="`, item.comment, "\" -->\n")
		})
	}
	template("template-parts/header/navigation.php", func() { navigationItem("primary") })
	template("template-parts/header/navigation-2.php", func() { navigationItem("secondary") })
	template("template-parts/header/mobile-navigation.php", func() {
		w(`<div class="site-header-item site-header-focus-item site-header-item-mobile-navigation mobile-navigation-layout-stretch-`,
			yes(On("mobile_navigation_stretch")), "\" data-section=\"kadence_customizer_mobile_navigation\">\n\t")
		do("kadence_mobile_navigation")
		w("</div><!-- data-section=\"mobile_navigation\" -->\n")
	})

	action("kadence_header", 10, 1, func([]V) { headerMarkup() })
	for _, row := range []string{"top", "main", "bottom"} {
		row := row
		action("kadence_"+row+"_header", 10, 1, func([]V) {
			if displayHeaderRow(row, "header_desktop_items") {
				getTemplate("template-parts/header/header", "row", "row", row)
			}
		})
	}
	action("kadence_render_header_column", 10, 2, func(a []V) { renderHeader(arg(a, 0), arg(a, 1), "desktop") })
	action("kadence_mobile_header", 10, 1, func([]V) { templatePart("template-parts/header/mobile", "") })
	for _, row := range []string{"top", "main", "bottom"} {
		row := row
		action("kadence_mobile_"+row+"_header", 10, 1, func([]V) {
			if displayHeaderRow(row, "header_mobile_items") {
				getTemplate("template-parts/header/mobile-header", "row", "mobile_row", row)
			}
		})
	}
	action("kadence_render_mobile_header_column", 10, 2, func(a []V) { renderHeader(arg(a, 0), arg(a, 1), "mobile") })
	action("kadence_site_branding", 10, 1, func([]V) { siteBranding() })
	action("kadence_primary_navigation", 10, 1, func([]V) { headerNavigation("primary") })
	action("kadence_secondary_navigation", 10, 1, func([]V) { headerNavigation("secondary") })
	action("kadence_header_html", 10, 1, func([]V) { headerHTML("header") })
	action("kadence_header_button", 10, 1, func([]V) { headerButton() })
	action("kadence_header_social", 10, 1, func([]V) { socialItems("header_social", "header-social", "header-social-item", false) })
	action("kadence_header_search", 10, 1, func([]V) { headerSearch() })
	action("kadence_mobile_site_branding", 10, 1, func([]V) { mobileSiteBranding() })
	action("kadence_navigation_popup_toggle", 10, 1, func([]V) { navigationPopupToggle() })
	action("kadence_mobile_navigation", 10, 1, func([]V) { mobileNavigation() })
	action("kadence_mobile_html", 10, 1, func([]V) { headerHTML("mobile") })
	action("kadence_mobile_button", 10, 1, func([]V) { mobileButton() })
	action("kadence_mobile_social", 10, 1, func([]V) {
		socialItems("header_mobile_social", "header-mobile-social", "header-social-item", false)
	})
}

// arg is a callback's argument as the string PHP concatenates.
func arg(a []V, i int) string {
	if i < len(a) {
		return a[i].String()
	}
	return ""
}

// yes is a PHP `? 'true' : 'false'`.
func yes(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// pick is a PHP ternary of two strings.
func pick(b bool, then, otherwise string) string {
	if b {
		return then
	}
	return otherwise
}

// getTemplate is kadence()->get_template( $slug, $name, [ $key => $value ] ):
// set_query_var() then get_template_part().
func getTemplate(slug, name, key, value string) {
	site.values["query_var "+key] = S(value)
	templatePart(slug, name)
}

// queryVar is get_query_var() of a variable get_template set.
func queryVar(key string) string { return site.values["query_var "+key].String() }

// orDefault is `( $x ? $x : 'default' )` of a sub option.
func orDefault(v V) string { return pick(Truthy(v), v.String(), "default") }

// stickyData is the data attributes of a sticky header wrap.
func stickyData(prefix string, mobile bool) string {
	var b strings.Builder
	if !mobile {
		b.WriteString(` data-reveal-scroll-up="` + yes(On(prefix+"_reveal_scroll_up")) + `"`)
	}
	b.WriteString(` data-shrink="` + yes(On(prefix+"_sticky_shrink")) + `"`)
	if mobile {
		b.WriteString(` data-reveal-scroll-up="` + yes(On(prefix+"_reveal_scroll_up")) + `"`)
	}
	if On(prefix + "_sticky_shrink") {
		b.WriteString(` data-shrink-height="` + EscHTML(SubOption(prefix+"_sticky_main_shrink", "size").String()) + `"`)
	}
	return b.String()
}

func headerTemplate() {
	w("<!doctype html>\n<html ", tag("language_attributes"), ` class="no-js" `)
	printMicrodata("html")
	w(">\n<head>\n\t<meta charset=\"", tag("bloginfo", S("charset")),
		"\">\n\t<meta name=\"viewport\" content=\"width=device-width, initial-scale=1, minimum-scale=1\">\n\t",
		tag("wp_head"), "</head>\n\n<body ", tag("body_class"), ">\n", tag("wp_body_open"))
	do("kadence_before_wrapper")
	w("<div id=\"wrapper\" class=\"site wp-site-blocks\">\n\t")
	do("kadence_before_header")
	do("kadence_header")
	do("kadence_after_header")
	w("\n\t<main id=\"inner-wrap\" class=\"wrap kt-clear\" role=\"main\">\n\t\t")
	do("kadence_before_content")
}

// headerMarkup is header_markup(); the header block of Kadence Blocks, a plugin, is left out.
func headerMarkup() {
	if HasHeader() {
		templatePart("template-parts/header/base", "")
	}
}

func headerBase() {
	printStyles("kadence-header")
	w(`<header id="masthead" class="site-header" role="banner" `)
	printMicrodata("header")
	sticky := Option("header_sticky")
	w(">\n\t<div id=\"main-header\" class=\"site-header-wrap\">\n\t\t<div class=\"site-header-inner-wrap",
		pick(sticky.Is("top_main_bottom"), " kadence-sticky-header", ""), "\"\n\t\t")
	if sticky.Is("top_main_bottom") {
		w(stickyData("header", false))
	}
	w("\t\t>\n\t\t\t<div class=\"site-header-upper-wrap\">\n\t\t\t\t<div class=\"site-header-upper-inner-wrap",
		pick(sticky.Is("top_main"), " kadence-sticky-header", ""), "\"\n\t\t\t\t")
	if sticky.Is("top_main") {
		w(stickyData("header", false))
	}
	w("\t\t\t\t>\n\t\t\t\t\t")
	do("kadence_top_header")
	do("kadence_main_header")
	w("\t\t\t\t</div>\n\t\t\t</div>\n\t\t\t")
	do("kadence_bottom_header")
	w("\t\t</div>\n\t</div>\n\t")
	do("kadence_mobile_header")
	w("</header><!-- #masthead -->\n")
}

// headerRowClass is header_row_class().
func headerRowClass(row string) string {
	classes := "site-" + EscHTML(row) + "-header-wrap site-header-row-container site-header-focus-item site-header-row-layout-" +
		EscHTML(SubOption("header_"+row+"_layout", "desktop").String()) + pick(OptionIs("header_sticky", row), " kadence-sticky-header", "")
	return applyFilters("kadence-header-row-class-string", S(classes)).String()
}

func headerRow() {
	row := queryVar("row")
	w(`<div class="`, EscHTML(headerRowClass(row)), `" data-section="kadence_customizer_header_`, EscHTML(row), "\"\n")
	if row == "main" && OptionIs("header_sticky", "main") {
		w(` data-shrink="`, yes(On("header_sticky_shrink")), `"`)
		if On("header_sticky_shrink") {
			w(` data-shrink-height="`, EscHTML(SubOption("header_sticky_main_shrink", "size").String()), `"`)
		}
	}
	if row != "" && row != "0" && OptionIs("header_sticky", row) {
		w(` data-reveal-scroll-up="`, yes(On("header_reveal_scroll_up")), `"`)
	}
	w(">\n\t<div class=\"site-header-row-container-inner\">\n\t\t")
	headerColumns(row, "header_desktop_items", "kadence_render_header_column", true)
}

// headerColumns prints a row's columns, from the site container on, as
// header-row.php and mobile-header-row.php do; desktop wraps the center
// side columns in their own sections.
func headerColumns(row, items, hook string, desktop bool) {
	e := EscHTML(row)
	sides, center := hasSideColumns(row, items), hasCenterColumn(row, items)
	w("\t\t<div class=\"site-container\">\n\t\t\t<div class=\"site-", e, "-header-inner-wrap site-header-row ",
		pick(sides, "site-header-row-has-sides", "site-header-row-only-center-column"), " ",
		pick(center, "site-header-row-center-column", "site-header-row-no-center"), "\">\n\t\t\t\t")
	if sides {
		w("\t\t\t\t\t<div class=\"site-header-", e, "-section-left site-header-section site-header-section-left\">\n\t\t\t\t\t\t")
		do(hook, S(row), S("left"))
		if center {
			sideCenter(row, hook, "left", desktop)
		}
		w("\t\t\t\t\t</div>\n\t\t\t\t")
	}
	w("\t\t\t\t")
	if center {
		w("\t\t\t\t\t<div class=\"site-header-", e, "-section-center site-header-section site-header-section-center\">\n\t\t\t\t\t\t")
		do(hook, S(row), S("center"))
		w("\t\t\t\t\t</div>\n\t\t\t\t")
	}
	w("\t\t\t\t")
	if sides {
		w("\t\t\t\t\t<div class=\"site-header-", e, "-section-right site-header-section site-header-section-right\">\n\t\t\t\t\t\t")
		if center {
			sideCenter(row, hook, "right", desktop)
		}
		do(hook, S(row), S("right"))
		w("\t\t\t\t\t</div>\n\t\t\t\t")
	}
	w("\t\t\t</div>\n\t\t</div>\n\t</div>\n</div>\n")
}

func sideCenter(row, hook, side string, desktop bool) {
	if !desktop {
		do(hook, S(row), S(side+"_center"))
		return
	}
	w("\t\t\t\t\t\t\t<div class=\"site-header-", EscHTML(row), "-section-", side, "-center site-header-section site-header-section-", side,
		"-center\">\n\t\t\t\t\t\t\t\t")
	do(hook, S(row), S(side+"_center"))
	w("\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t\t")
}

func mobileHeaderBase() {
	sticky := Option("mobile_header_sticky")
	w("\n<div id=\"mobile-header\" class=\"site-mobile-header-wrap\">\n\t<div class=\"site-header-inner-wrap",
		pick(sticky.Is("top_main_bottom"), " kadence-sticky-header", ""), "\"\n\t")
	if sticky.Is("top_main_bottom") {
		w(stickyData("mobile_header", true))
	}
	w("\t>\n\t\t<div class=\"site-header-upper-wrap\">\n\t\t\t<div class=\"site-header-upper-inner-wrap",
		pick(sticky.Is("top_main"), " kadence-sticky-header", ""), "\"\n\t\t\t")
	if sticky.Is("top_main") {
		w(stickyData("mobile_header", true))
	}
	w("\t\t\t>\n\t\t\t")
	do("kadence_mobile_top_header")
	do("kadence_mobile_main_header")
	w("\t\t\t</div>\n\t\t</div>\n\t\t")
	do("kadence_mobile_bottom_header")
	w("\t</div>\n</div>\n")
}

func mobileHeaderRow() {
	row := queryVar("mobile_row")
	layout := func(device string) V { return SubOption("header_"+row+"_layout", device) }
	w(`<div class="site-`, EscHTML(row), `-header-wrap site-header-focus-item site-header-row-layout-`, EscHTML(layout("desktop").String()),
		` site-header-row-tablet-layout-`, EscHTML(orDefault(layout("tablet"))), ` site-header-row-mobile-layout-`, EscHTML(orDefault(layout("mobile"))),
		" ", pick(OptionIs("mobile_header_sticky", row), " kadence-sticky-header", ""), "\"\n")
	if row == "main" && OptionIs("mobile_header_sticky", "main") {
		w(stickyData("mobile_header", true))
	}
	w("\t>\n\t<div class=\"site-header-row-container-inner\">\n")
	headerColumns(row, "header_mobile_items", "kadence_render_mobile_header_column", false)
}

// columnItems are the items of a builder column, nil when it has none.
func columnItems(items, row, column string) []V {
	c := Option(items).At(row, row+"_"+column)
	if !c.IsArray() || c.Len() == 0 {
		return nil
	}
	return c.Values()
}

// displayHeaderRow is display_header_row() and display_mobile_header_row().
func displayHeaderRow(row, items string) bool {
	for _, column := range []string{"left", "center", "right"} {
		if columnItems(items, row, column) != nil {
			return true
		}
	}
	return false
}

// hasSideColumns is has_side_columns() and has_mobile_side_columns(), cached per row.
func hasSideColumns(row, items string) bool {
	return Truthy(once("sides "+items+" "+row, func() V {
		for _, column := range []string{"left", "left_center", "right_center", "right"} {
			if columnItems(items, row, column) != nil {
				return B(true)
			}
		}
		return B(false)
	}))
}

// hasCenterColumn is has_center_column() and has_mobile_center_column(), cached per row.
func hasCenterColumn(row, items string) bool {
	return Truthy(once("center "+items+" "+row, func() V { return B(columnItems(items, row, "center") != nil) }))
}

// renderHeader is kadence()->render_header( $row, $column, $header ).
func renderHeader(row, column, header string) {
	for _, item := range columnItems("header_"+header+"_items", row, column) {
		path := applyFilters("kadence_header_elements_template_path", S("template-parts/header/"+item.String()), item, S(row), S(column))
		templatePart(path.String(), "")
	}
}

func navigationItem(which string) {
	section := which + "_navigation"
	w(`<div class="site-header-item site-header-focus-item site-header-item-main-navigation header-navigation-layout-stretch-`,
		yes(On(section+"_stretch")), ` header-navigation-layout-fill-stretch-`, yes(On(section+"_fill_stretch")),
		`" data-section="kadence_customizer_`, section, "\">\n\t")
	do("kadence_" + section)
	w(`</div><!-- data-section="`, section, "\" -->\n")
}

// brandLayout is the class of a branding layout, "" for none of the named ones.
func brandLayout(slug string) string {
	switch slug {
	case "title_logo", "title_tag_logo":
		return "standard-reverse"
	case "top_logo_title", "top_logo_title_tag":
		return "vertical"
	case "top_title_logo", "top_title_tag_logo":
		return "vertical-reverse"
	case "top_title_logo_tag":
		return "vertical site-title-top"
	}
	return ""
}

// brandIncludes adds the parts an include string names, once each, in order.
func brandIncludes(includes []string, include V) []string {
	if Empty(include) {
		return includes
	}
	for _, part := range []string{"logo", "title", "tagline"} {
		if strings.Contains(include.String(), part) && !hasString(includes, part) {
			includes = append(includes, part)
		}
	}
	return includes
}

func hasString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// hasLogoImage is the brand link's has-logo-image test.
func hasLogoImage(includes []string) bool {
	return hasString(includes, "logo") && (On("custom_logo") || (On("use_logo_icon") && On("logo_icon")))
}

func logoURL() string {
	return tag("esc_url", applyFilters("kadence_logo_url", S(tag("home_url", S("/")))))
}

func siteBranding() {
	layout := Option("logo_layout")
	var includes []string
	desktop := ""
	if layout.IsArray() && layout.Isset("include") {
		if d := layout.At("layout", "desktop"); !Empty(d) {
			desktop = d.String()
		}
		includes = brandIncludes(includes, layout.At("include", "desktop"))
	}
	slug := desktop
	if slug == "" {
		slug = "standard"
	}
	class := brandLayout(slug)
	if class == "" {
		class = pick(slug == "standard" && !hasString(includes, "title"), "standard site-brand-logo-only", "standard")
	}
	w(`<div class="site-branding branding-layout-`, EscHTML(class), `">`)
	taglineInTitle := hasString(includes, "tagline") && desktop != "top_title_logo_tag"
	stickyLogo := !OptionIs("header_sticky", "no") && On("header_sticky_custom_logo") && On("header_sticky_logo")
	w(`<a class="brand`, pick(hasLogoImage(includes), " has-logo-image", ""),
		pick(hasString(includes, "logo") && stickyLogo, " has-sticky-logo", ""), `" href="`, logoURL(), `" rel="home">`)
	for _, include := range includes {
		switch include {
		case "logo":
			do("before_kadence_logo_output")
			switch {
			case DeskTransparentHeader() && On("transparent_header_custom_logo") && On("transparent_header_logo"):
				renderCustomLogo("transparent_header_logo", "kadence-transparent-logo")
			case !On("custom_logo") && On("use_logo_icon") && On("logo_icon"):
				logoIcon()
			default:
				customLogo()
			}
			if stickyLogo {
				renderCustomLogo("header_sticky_logo", "kadence-sticky-logo")
			}
		case "title":
			w(`<div class="site-title-wrap">`, `<p class="site-title">`, get("get_bloginfo", S("name")).String(), `</p>`)
			if taglineInTitle {
				w(`<p class="site-description">`, get("get_bloginfo", S("description")).String(), `</p>`)
			}
			w(`</div>`)
		case "tagline":
			if desktop == "top_title_logo_tag" {
				w(`<p class="site-description">`, get("get_bloginfo", S("description")).String(), `</p>`)
			}
		}
	}
	w(`</a>`, `</div>`)
}

// logoIcon is logo_icon().
func logoIcon() {
	w(`<span class="logo-icon">`)
	if icon := Option("logo_icon"); icon.Is("custom") {
		w(Option("logo_icon_custom").String())
	} else {
		w(GetIcon(icon.String(), "", false, false))
	}
	w(`</span>`)
}

// logoImage is the image of a logo option, as render_custom_logo() and custom_logo() make it.
func logoImage(id V, class string) string {
	attr := Map("class", class)
	if Empty(postMeta(id, "_wp_attachment_image_alt")) {
		attr.Set("alt", get("get_bloginfo", S("name"), S("display")))
	}
	if get("get_post_mime_type", id).Is("image/svg+xml") {
		attr.Set("class", S(class+" svg-logo-image"))
	}
	return tag("wp_get_attachment_image", id, S("full"), B(false), attr)
}

// renderCustomLogo is render_custom_logo( $option_string, $custom_class ).
func renderCustomLogo(optionString, customClass string) {
	html := ""
	if id := Option(optionString); Truthy(id) {
		html = logoImage(id, "custom-logo "+customClass)
	}
	w(applyFilters("kadence_extra_custom_logo", S(html), S(optionString)).String())
}

// customLogo is custom_logo() of the current site.
func customLogo() {
	html := ""
	if id := Option("custom_logo"); Truthy(id) {
		html = logoImage(id, "custom-logo")
	}
	w(applyFilters("kadence_custom_logo", S(html), I(0)).String())
}

// mobileBrandLayout is a tablet or mobile branding class, as mobile_site_branding() picks it.
func mobileBrandLayout(layouts map[string]string, device string, includes []string, inheritLogoOnly bool) string {
	slug, ok := layouts[device]
	noTitle := !hasString(includes, "title")
	if ok {
		if c := brandLayout(slug); c != "" {
			return c
		}
		if slug == "standard" {
			return pick(noTitle, "standard site-brand-logo-only", "standard")
		}
	}
	return pick(inheritLogoOnly && noTitle, "inherit site-brand-logo-only", "inherit")
}

// hidden is a visibility class: suffix when the include string lacks part.
func hidden(include V, part, suffix string) string {
	return pick(!strings.Contains(include.String(), part), suffix, "")
}

func mobileSiteBranding() {
	layout := Option("logo_layout")
	var includes []string
	layouts := map[string]string{}
	if layout.IsArray() && layout.Isset("include") {
		for _, device := range []string{"mobile", "tablet", "desktop"} {
			if d := layout.At("layout", device); !Empty(d) {
				layouts[device] = d.String()
			}
			includes = brandIncludes(includes, layout.At("include", device))
		}
	}
	tabClass := mobileBrandLayout(layouts, "tablet", includes, true)
	mobileClass := mobileBrandLayout(layouts, "mobile", includes, false)
	mobileSlug, hasMobile := layouts["mobile"]
	taglineInTitle := hasString(includes, "tagline") && (!hasMobile || mobileSlug != "top_title_logo_tag")
	desktop, ok := layouts["desktop"]
	if !ok {
		desktop = "standard"
	}
	w(`<div class="site-branding mobile-site-branding branding-layout-`, EscHTML(desktop), ` branding-tablet-layout-`, EscHTML(tabClass),
		` branding-mobile-layout-`, EscHTML(mobileClass), `">`)
	sticky := !OptionIs("mobile_header_sticky", "no")
	stickyMobile := On("header_sticky_custom_mobile_logo") && On("header_sticky_mobile_logo")
	stickyDesk := On("header_sticky_custom_logo") && On("header_sticky_logo")
	w(`<a class="brand`, pick(hasLogoImage(includes), " has-logo-image", ""),
		pick(hasString(includes, "logo") && sticky && (stickyMobile || stickyDesk), " has-sticky-logo", ""), `" href="`, logoURL(), `" rel="home">`)
	inc := func(device string) V { return layout.At("include", device) }
	description := func() {
		w(`<div class="site-description`, hidden(inc("mobile"), "tagline", " vs-sm-false"), hidden(inc("tablet"), "tagline", " vs-md-false"), `">`,
			get("get_bloginfo", S("description")).String(), `</div>`)
	}
	for _, include := range includes {
		switch include {
		case "logo":
			do("before_kadence_mobile_logo_output")
			switch {
			case MobileTransparentHeader() && On("transparent_header_custom_mobile_logo") && On("transparent_header_mobile_logo"):
				renderCustomLogo("transparent_header_mobile_logo", "kadence-transparent-logo")
			case MobileTransparentHeader() && On("transparent_header_custom_logo") && On("transparent_header_logo"):
				renderCustomLogo("transparent_header_logo", "kadence-transparent-logo")
			case !On("use_mobile_logo") && !On("custom_logo") && On("use_logo_icon") && On("logo_icon"):
				logoIcon()
			case On("use_mobile_logo") && On("mobile_logo"):
				renderCustomLogo("mobile_logo", "extra-custom-logo")
			default:
				customLogo()
			}
			if sticky && stickyMobile {
				renderCustomLogo("header_sticky_mobile_logo", "kadence-sticky-logo")
			} else if sticky && stickyDesk {
				renderCustomLogo("header_sticky_logo", "kadence-sticky-logo")
			}
		case "title":
			w(`<div class="site-title-wrap">`, `<div class="site-title`, pick(!Empty(inc("mobile")), hidden(inc("mobile"), "title", " vs-sm-false"), ""),
				hidden(inc("tablet"), "title", " vs-md-false"), `">`, get("get_bloginfo", S("name")).String(), `</div>`)
			if taglineInTitle {
				description()
			}
			w(`</div>`)
		case "tagline":
			if desktop == "top_title_logo_tag" && ok {
				description()
			}
		}
	}
	w(`</a>`, `</div>`)
}

// headerNavigation is primary_navigation() and secondary_navigation().
func headerNavigation(which string) {
	id, label, tabs := "site-navigation", __("Primary"), "\t"
	class := "main-navigation"
	if which == "secondary" {
		id, label, tabs, class = "secondary-navigation", __("Secondary"), "\t\t", "secondary-navigation"
	}
	openType := themeMod(which + "_navigation_open_type")
	w("\t<nav id=\"", id, "\" class=\"", class, " header-navigation ", pick(Loose(openType, S("click")), "click-to-open", "hover-to-open"),
		" nav--toggle-sub header-navigation-style-", EscHTML(Option(which+"_navigation_style").String()),
		" header-navigation-dropdown-animation-", EscHTML(Option("dropdown_navigation_reveal").String()),
		"\" role=\"navigation\" aria-label=\"", EscHTML(label), "\">\n", tabs)
	w("\t\t", tabs[1:], "<div class=\"", which, "-menu-container header-menu-container\">\n", tabs)
	if navMenuActive(which) {
		displayNavMenu(which, Map("menu_id", which+"-menu"))
	} else {
		displayFallbackMenu()
	}
	w("\t\t", tabs[1:], "</div>\n\t</nav><!-- #", id, " -->\n\t")
}

// navigationPopupToggle is navigation_popup_toggle(); the drawer it adds to wp_footer prints there.
func navigationPopupToggle() {
	site.values["footer navigation_popup"] = B(true)
	w("\t<div class=\"mobile-toggle-open-container\">\n\t\t\t\t\t\t<button id=\"mobile-toggle\" class=\"menu-toggle-open drawer-toggle menu-toggle-style-",
		EscHTML(Option("mobile_trigger_style").String()), "\" aria-label=\"", EscHTML(__("Open menu")),
		"\" data-toggle-target=\"#mobile-drawer\" data-toggle-body-class=\"showing-popup-drawer-from-", EscHTML(drawerSide()),
		"\" aria-expanded=\"false\" data-set-focus=\".menu-toggle-close\"\n\t\t\t\t\t>\n\t\t\t")
	if label := Option("mobile_trigger_label"); !Empty(label) {
		w("\t\t\t\t<span class=\"menu-toggle-label\">", EscHTML(label.String()), "</span>\n\t\t\t\t")
	}
	w("\t\t\t<span class=\"menu-toggle-icon\">", GetIcon(Option("mobile_trigger_icon").String(), "", false, false),
		"</span>\n\t\t</button>\n\t</div>\n\t")
}

// drawerSide is the side a drawer opens from: the popup's side, or full.
func drawerSide() string {
	if OptionIs("header_popup_layout", "sidepanel") {
		return Option("header_popup_side").String()
	}
	return "full"
}

// navigationPopup is navigation_popup().
func navigationPopup() {
	layout := Option("header_popup_layout").String()
	w("\t<div id=\"mobile-drawer\" class=\"popup-drawer popup-drawer-layout-", EscHTML(layout),
		" popup-drawer-animation-", EscHTML(Option("header_popup_animation").String()),
		" popup-drawer-side-", EscHTML(Option("header_popup_side").String()),
		"\" data-drawer-target-string=\"#mobile-drawer\"\n\t\t\t>\n\t\t<div class=\"drawer-overlay\" data-drawer-target-string=\"#mobile-drawer\"></div>\n\t\t<div class=\"drawer-inner\">\n\t\t\t")
	if layout == "fullwidth" && OptionIs("header_popup_animation", "slice") {
		w(`<div class="pop-slice-background"><div class="pop-portion-bg"></div><div class="pop-portion-bg"></div><div class="pop-portion-bg"></div></div>`)
	}
	w("\t\t\t<div class=\"drawer-header\">\n\t\t\t\t<button class=\"menu-toggle-close drawer-toggle\" aria-label=\"", EscHTML(__("Close menu")),
		"\"  data-toggle-target=\"#mobile-drawer\" data-toggle-body-class=\"showing-popup-drawer-from-", EscHTML(drawerSide()),
		"\" aria-expanded=\"false\" data-set-focus=\".menu-toggle-open\"\n\t\t\t\t\t\t\t>\n\t\t\t\t\t<span class=\"toggle-close-bar\"></span>\n\t\t\t\t\t<span class=\"toggle-close-bar\"></span>\n\t\t\t\t</button>\n\t\t\t</div>\n\t\t\t<div class=\"drawer-content mobile-drawer-content content-align-",
		EscHTML(Option("header_popup_content_align").String()), " content-valign-", EscHTML(Option("header_popup_vertical_align").String()), "\">\n\t\t\t\t")
	do("kadence_before_mobile_navigation_popup")
	w("\t\t\t\t")
	renderHeader("popup", "content", "mobile")
	w("\t\t\t\t")
	do("kadence_after_mobile_navigation_popup")
	w("\t\t\t</div>\n\t\t</div>\n\t</div>\n\t")
}

// mobileNavigation is mobile_navigation().
func mobileNavigation() {
	collapse := On("mobile_navigation_collapse")
	menuClass := pick(collapse, "menu has-collapse-sub-nav", "menu")
	w("\t<nav id=\"mobile-site-navigation\" class=\"mobile-navigation drawer-navigation drawer-navigation-parent-toggle-",
		yes(On("mobile_navigation_parent_toggle")), "\" role=\"navigation\" aria-label=\"", EscHTML(__("Primary Mobile")),
		"\">\n\t\t\t\t<div class=\"mobile-menu-container drawer-menu-container\">\n\t\t\t")
	switch {
	case navMenuActive("mobile"):
		displayNavMenu("mobile", Map("menu_id", "mobile-menu", "menu_class", menuClass))
	case navMenuActive("primary"):
		displayNavMenu("primary", Map("menu_id", "mobile-menu", "menu_class", menuClass, "show_toggles", collapse,
			"sub_arrows", false, "mega_support", applyFilters("kadence_mobile_allow_mega_support", B(true))))
	default:
		displayFallbackMenu()
	}
	w("\t\t</div>\n\t</nav><!-- #site-navigation -->\n\t")
}

// headerHTML is header_html() and mobile_html().
func headerHTML(prefix string) {
	content := Option(prefix + "_html_content")
	if Empty(content) {
		return
	}
	w(`<div class="`, prefix, `-html inner-link-style-`, EscHTML(Option(prefix+"_html_link_style").String()), `">`)
	w(`<div class="`, prefix, `-html-inner">`)
	if On(prefix + "_html_wpautop") {
		w(get("do_shortcode", get("wpautop", content)).String())
	} else {
		text := content.String()
		if prefix == "header" {
			text = strings.NewReplacer("<p>[", "[", "]</p>", "]", "<p></p>", "", "]<br />", "]", "<br />[", "[").Replace(text)
		}
		w(get("do_shortcode", S(text)).String())
	}
	w(`</div>`, `</div>`)
}

// buttonShown is the visibility test of header_button() and mobile_button(), and its wrap classes.
func buttonShown(prefix, wrap string) (bool, []string) {
	visibility := Option(prefix + "_button_visibility")
	if visibility.Is("loggedin") && !is("is_user_logged_in") || visibility.Is("loggedout") && is("is_user_logged_in") {
		return false, nil
	}
	classes := []string{wrap}
	if visibility.Is("loggedin") {
		classes = append(classes, "vs-logged-out-false")
	}
	if visibility.Is("loggedout") {
		classes = append(classes, "vs-logged-in-false")
	}
	return true, classes
}

// buttonLink is the opening of a header button's link up to its class.
func buttonLink(prefix string) string {
	var rel []string
	if On(prefix + "_button_target") {
		rel = append(rel, "noopener", "noreferrer")
	}
	if On(prefix + "_button_nofollow") {
		rel = append(rel, "nofollow")
	}
	if On(prefix + "_button_sponsored") {
		rel = append(rel, "sponsored")
	}
	out := `<a href="` + EscHTML(get("do_shortcode", Option(prefix+"_button_link")).String()) + `" target="` +
		pick(On(prefix+"_button_target"), "_blank", "_self") + `"`
	if len(rel) > 0 {
		out += ` rel="` + EscHTML(strings.Join(rel, " ")) + `"`
	}
	return out
}

func headerButton() {
	shown, wrap := buttonShown("header", "header-button-wrap")
	label := Option("header_button_label")
	if !shown || Empty(label) {
		return
	}
	w(`<div class="`, EscHTML(strings.Join(wrap, " ")), `">`, `<div class="header-button-inner-wrap">`, buttonLink("header"))
	if On("header_button_download") {
		w(" download")
	}
	w(` class="button header-button button-size-`, EscHTML(Option("header_button_size").String()), ` button-style-`,
		EscHTML(Option("header_button_style").String()), `">`, EscHTML(get("do_shortcode", label).String()), `</a>`, `</div>`, `</div>`)
}

func mobileButton() {
	shown, wrap := buttonShown("mobile", "mobile-header-button-wrap")
	label := Option("mobile_button_label")
	if !shown || Empty(label) {
		return
	}
	classes := "button mobile-header-button button-size-" + EscHTML(Option("mobile_button_size").String()) +
		" button-style-" + EscHTML(Option("mobile_button_style").String())
	w(`<div class="`, EscHTML(strings.Join(wrap, " ")), `">`, `<div class="mobile-header-button-inner-wrap">`, buttonLink("mobile"),
		` class="`, EscHTML(classes), `">`, EscHTML(get("do_shortcode", label).String()), `</a>`, `</div>`, `</div>`)
}

// socialItems is header_social(), mobile_social() and footer_social():
// prefix names their options, wrap their classes, item each link's.
func socialItems(prefix, wrap, itemClass string, footer bool) {
	items := SubOption(prefix+"_items", "items")
	showLabel := On(prefix + "_show_label")
	newTab := On("social_links_open_new_tab")
	brand := ""
	switch Option(prefix + "_brand").String() {
	case "onhover":
		brand = " social-show-brand-hover"
	case "untilhover":
		brand = " social-show-brand-until"
	case "always":
		brand = " social-show-brand-always"
	}
	w(`<div class="`, wrap, `-wrap">`)
	if footer {
		if title := Option("footer_social_title"); !Empty(title) {
			w(`<h2 class="widget-title">`, ctx("wp_kses_post", title).String(), `</h2>`)
		}
	}
	w(`<div class="`, wrap, `-inner-wrap element-social-inner-wrap social-show-label-`, yes(showLabel), ` social-style-`,
		EscHTML(Option(prefix+"_style").String()), EscHTML(brand), `">`)
	for _, item := range items.Values() {
		if !Truthy(item.Get("enabled")) {
			continue
		}
		id := item.Get("id").String()
		link := Option(id + "_link").String()
		switch id {
		case "phone":
			link = "tel:" + strings.ReplaceAll(link, "tel:", "")
		case "email":
			link = strings.ReplaceAll(link, "mailto:", "")
			if Truthy(get("is_email", S(link))) {
				link = "mailto:" + link
			}
		}
		href := EscHTML(link)
		if footer {
			href = tag("esc_url", S(link))
		}
		label := EscHTML(item.Get("label").String())
		w(`<a href="`, href, `"`, pick(showLabel, "", ` aria-label="`+label+`"`), " ")
		if !(id == "phone" || id == "email" || Truthy(applyFilters("kadence_social_link_target", B(false), item))) {
			w(`target="`, pick(newTab, "_blank", "_self"), `" rel="noopener noreferrer"  `)
		}
		source := item.Get("source")
		width := EscHTML(item.Get("width").String())
		w(`class="social-button `, itemClass, ` social-link-`, EscHTML(id), pick(source.Is("image"), " has-custom-image", ""), `">`)
		switch {
		case source.Is("image"):
			imageID := item.Get("imageid")
			if Truthy(imageID) && Truthy(get("wp_get_attachment_image", imageID, S("full"), B(true))) {
				w(tag("wp_get_attachment_image", imageID, S("full"), B(true),
					Map("class", "social-icon-image", "style", "max-width:"+width+"px")))
			} else if url := item.Get("url"); !Empty(url) {
				w(`<img src="`, EscHTML(url.String()), `" alt="`, label, `" class="social-icon-image" style="max-width:`, width, `px"/>`)
			}
		case source.Is("svg"):
			if svg := item.Get("svg"); !Empty(svg) {
				w(`<span class="social-icon-custom-svg" style="max-width:`, width, `px">`, svg.String(), `</span>`)
			}
		default:
			w(GetIcon(item.Get("icon").String(), "", false, false))
		}
		if showLabel {
			w(`<span class="social-label">`, label, `</span>`)
		}
		w(`</a>`)
	}
	w(`</div>`, `</div>`)
}

// headerSearch is header_search(); the modal it adds to wp_footer prints there.
func headerSearch() {
	site.values["footer search_modal"] = B(true)
	style := EscHTML(Option("header_search_style").String())
	w("\t<div class=\"search-toggle-open-container\">\n\t\t\t\t\t\t<button class=\"search-toggle-open drawer-toggle search-toggle-style-", style,
		"\" aria-label=\"", EscHTML(__("View Search Form")),
		"\" aria-haspopup=\"dialog\" aria-controls=\"search-drawer\" data-toggle-target=\"#search-drawer\" data-toggle-body-class=\"showing-popup-drawer-from-full\" aria-expanded=\"false\" data-set-focus=\"#search-drawer .search-field\"\n\t\t\t\t\t>\n\t\t\t")
	if label := Option("header_search_label"); !Empty(label) {
		vis := func(device string) string { return yes(Truthy(SubOption("header_search_label_visiblity", device))) }
		w("\t\t\t\t<span class=\"search-toggle-label vs-lg-", vis("desktop"), " vs-md-", vis("tablet"), " vs-sm-", vis("mobile"), "\">",
			EscHTML(label.String()), "</span>\n\t\t\t\t")
	}
	w("\t\t\t<span class=\"search-toggle-icon\">", GetIcon(Option("header_search_icon").String(), "", false, false),
		"</span>\n\t\t</button>\n\t</div>\n\t")
}

// searchModal is search_modal(); the product search of WooCommerce is left out.
func searchModal() {
	w("\t<div id=\"search-drawer\" aria-modal=\"true\" role=\"dialog\" aria-label=\"", EscHTML(__("Search")),
		"\" class=\"popup-drawer popup-drawer-layout-fullwidth\" data-drawer-target-string=\"#search-drawer\"\n\t\t\t>\n\t\t<div class=\"drawer-overlay\" data-drawer-target-string=\"#search-drawer\"></div>\n\t\t<div class=\"drawer-inner\">\n\t\t\t<div class=\"drawer-header\">\n\t\t\t\t<button class=\"search-toggle-close drawer-toggle\" aria-label=\"",
		EscHTML(__("Close search")),
		"\"  data-toggle-target=\"#search-drawer\" data-toggle-body-class=\"showing-popup-drawer-from-full\" data-set-focus=\".search-toggle-open\"\n\t\t\t\t\t\t\t>\n\t\t\t\t\t",
		GetIcon("close", "", false, false), "\t\t\t\t</button>\n\t\t\t</div>\n\t\t\t<div class=\"drawer-content\">\n\t\t\t\t",
		tag("get_search_form"), "\t\t\t</div>\n\t\t</div>\n\t</div>\n\t")
}
