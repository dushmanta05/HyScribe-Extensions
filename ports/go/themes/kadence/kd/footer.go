// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import (
	"strconv"
	"strings"
)

// footer.php, the footer's template parts, inc/template-functions/footer-functions.php
// and the custom_footer component.

func init() {
	template("footer.php", footerTemplate)
	template("template-parts/footer/base.php", footerBase)
	template("template-parts/footer/footer-row.php", footerRow)
	template("template-parts/footer/footer-html.php", func() {
		w("\n")
		footerItem("footer_html", "site-info site-footer-focus-item", "kadence_customizer_footer_html", "site-info-inner", "")
		do("kadence_footer_html")
		w("\t</div>\n</div><!-- .site-info -->\n")
	})
	template("template-parts/footer/footer-navigation.php", func() {
		footerItem("footer_navigation", "widget-area site-footer-focus-item footer-navigation-wrap", "kadence_customizer_footer_navigation", "footer-navigation-inner",
			" footer-navigation-layout-stretch-"+yes(On("footer_navigation_stretch")))
		do("kadence_footer_navigation")
		w("\t</div>\n</div><!-- data-section=\"footer_navigation\" -->\n")
	})
	template("template-parts/footer/footer-social.php", func() {
		failed("enqueue", site.h.Enqueue(false, "kadence-header"))
		footerItem("footer_social", "widget-area site-footer-focus-item footer-social", "kadence_customizer_footer_social", "footer-social-inner", "")
		do("kadence_footer_social")
		w("\t</div>\n</div><!-- data-section=\"footer_social\" -->\n")
	})
	for i := 1; i <= 6; i++ {
		n := strconv.Itoa(i)
		template("template-parts/footer/footer-widget"+n+".php", func() {
			footerItem("footer_widget"+n, "widget-area site-footer-focus-item footer-widget"+n, "sidebar-widgets-footer"+n, "site-info-inner", "")
			w(tag("dynamic_sidebar", S("footer"+n)), "\t</div>\n</div><!-- .footer-widget", n, " -->\n")
		})
	}

	action("kadence_footer", 10, 1, func([]V) {
		if HasFooter() {
			templatePart("template-parts/footer/base", "")
		}
	})
	for _, row := range []string{"top", "middle", "bottom"} {
		row := row
		action("kadence_"+row+"_footer", 10, 1, func([]V) {
			if displayFooterRow(row) {
				getTemplate("template-parts/footer/footer", "row", "row", row)
			}
		})
	}
	action("kadence_render_footer_column", 10, 2, func(a []V) { renderFooter(arg(a, 0), arg(a, 1)) })
	action("kadence_footer_html", 10, 1, func([]V) { footerHTML() })
	action("kadence_footer_navigation", 10, 1, func([]V) { footerNavigation() })
	action("kadence_footer_social", 10, 1, func([]V) { socialItems("footer_social", "footer-social", "footer-social-item", true) })

	// scroll_up() at 10, then what the header added to wp_footer as it
	// printed: navigation_popup() at 10 and search_modal() at 20.
	action("wp_footer", 10, 1, func([]V) { scrollUp() })
	action("wp_footer", 10, 1, func([]V) {
		if Truthy(site.values["footer navigation_popup"]) {
			navigationPopup()
		}
	})
	action("wp_footer", 20, 1, func([]V) {
		if Truthy(site.values["footer search_modal"]) {
			searchModal()
		}
	})
}

func footerTemplate() {
	do("kadence_after_content")
	w("\t</main><!-- #inner-wrap -->\n\t")
	do("kadence_before_footer")
	do("kadence_footer")
	do("kadence_after_footer")
	w("</div><!-- #wrapper -->\n")
	do("kadence_after_wrapper")
	w("\n", tag("wp_footer"), "</body>\n</html>\n")
}

func footerBase() {
	if HasContent() {
		printStyles("kadence-content")
	}
	printStyles("kadence-footer")
	w("<footer id=\"colophon\" class=\"site-footer\" role=\"contentinfo\">\n\t<div class=\"site-footer-wrap\">\n\t\t")
	do("kadence_top_footer")
	do("kadence_middle_footer")
	do("kadence_bottom_footer")
	w("\t</div>\n</footer><!-- #colophon -->\n\n")
}

// footerItem opens a footer item's two divs, aligned by the item's
// options; extra ends the outer div's classes.
func footerItem(key, class, section, inner, extra string) {
	align := func(k, device string) string { return EscHTML(orDefault(SubOption(key+"_"+k, device))) }
	w(`<div class="footer-widget-area `, class, ` content-align-`, align("align", "desktop"),
		` content-tablet-align-`, align("align", "tablet"), ` content-mobile-align-`, align("align", "mobile"),
		` content-valign-`, align("vertical_align", "desktop"), ` content-tablet-valign-`, align("vertical_align", "tablet"),
		` content-mobile-valign-`, align("vertical_align", "mobile"), extra,
		`" data-section="`, section, "\">\n\t<div class=\"footer-widget-area-inner ", inner, "\">\n\t\t")
}

func footerRow() {
	row := queryVar("row")
	e := EscHTML(row)
	sub := func(k, device string) V { return SubOption("footer_"+row+"_"+k, device) }
	opt := func(k string) string { return EscHTML(Option("footer_" + row + "_" + k).String()) }
	columns := Option("footer_" + row + "_columns").Int()
	if columns < 0 {
		columns = -columns
	}
	w(`<div class="site-`, e, `-footer-wrap site-footer-row-container site-footer-focus-item site-footer-row-layout-`,
		EscHTML(sub("contain", "desktop").String()), ` site-footer-row-tablet-layout-`, EscHTML(orDefault(sub("contain", "tablet"))),
		` site-footer-row-mobile-layout-`, EscHTML(orDefault(sub("contain", "mobile"))), `" data-section="kadence_customizer_footer_`, e,
		"\">\n\t<div class=\"site-footer-row-container-inner\">\n\t\t\t\t<div class=\"site-container\">\n\t\t\t<div class=\"site-", e,
		`-footer-inner-wrap site-footer-row site-footer-row-columns-`, opt("columns"),
		` site-footer-row-column-layout-`, EscHTML(sub("layout", "desktop").String()),
		` site-footer-row-tablet-column-layout-`, EscHTML(orDefault(sub("layout", "tablet"))),
		` site-footer-row-mobile-column-layout-`, EscHTML(sub("layout", "mobile").String()),
		` ft-ro-dir-`, EscHTML(sub("direction", "desktop").String()), ` ft-ro-collapse-`, opt("collapse"),
		` ft-ro-t-dir-`, EscHTML(orDefault(sub("direction", "tablet"))), ` ft-ro-m-dir-`, EscHTML(orDefault(sub("direction", "mobile"))),
		` ft-ro-lstyle-`, opt("link_style"), "\">\n\t\t\t\t")
	for i := int64(1); i <= columns; i++ {
		column := strconv.FormatInt(i, 10)
		w("\t\t\t\t\t<div class=\"site-footer-", e, "-section-", column, " site-footer-section footer-section-inner-items-",
			strconv.Itoa(len(footerItems(row, column))), "\">\n\t\t\t\t\t\t")
		do("kadence_render_footer_column", S(row), I(i))
		w("\t\t\t\t\t</div>\n\t\t\t\t\t")
	}
	w("\t\t\t</div>\n\t\t</div>\n\t</div>\n</div>\n")
}

// footerItems are the items of a footer column, nil when it has none.
func footerItems(row, column string) []V { return columnItems("footer_items", row, column) }

// displayFooterRow is display_footer_row().
func displayFooterRow(row string) bool {
	for _, column := range []string{"1", "2", "3", "4", "5"} {
		if footerItems(row, column) != nil {
			return true
		}
	}
	return false
}

// renderFooter is kadence()->render_footer( $row, $column ).
func renderFooter(row, column string) {
	for _, item := range footerItems(row, column) {
		path := applyFilters("kadence_footer_elements_template_path", S("template-parts/footer/"+item.String()), item, S(row), S(column))
		templatePart(path.String(), "")
	}
}

// footerHTML is footer_html() with its placeholders.
func footerHTML() {
	content := Option("footer_html_content")
	if Empty(content) {
		return
	}
	w(`<div class="footer-html inner-link-style-`, EscHTML(Option("footer_html_link_style").String()), `">`, `<div class="footer-html-inner">`)
	text := strings.ReplaceAll(content.String(), "{copyright}", "&copy;")
	text = strings.ReplaceAll(text, "{year}", get("date_i18n", S("Y")).String())
	text = strings.ReplaceAll(text, "{site-title}", get("get_bloginfo", S("name")).String())
	credit := strings.Replace(__("- WordPress Theme by %s"), "%s", `<a href="https://www.kadencewp.com/" rel="nofollow noopener">Kadence WP</a>`, 1)
	text = strings.ReplaceAll(text, "{theme-credit}", credit)
	w(get("do_shortcode", get("wpautop", S(text))).String(), `</div>`, `</div>`)
}

// footerNavigation is footer_navigation().
func footerNavigation() {
	w("\t<nav id=\"footer-navigation\" class=\"footer-navigation\" role=\"navigation\" aria-label=\"", EscHTML(__("Footer")),
		"\">\n\t\t\t\t<div class=\"footer-menu-container\">\n\t\t\t")
	if navMenuActive("footer") {
		displayNavMenu("footer", Map("menu_id", "footer-menu"))
	} else {
		displayFallbackMenu()
	}
	w("\t\t</div>\n\t</nav><!-- #footer-navigation -->\n\t")
}

// scrollUp is scroll_up().
func scrollUp() {
	if !On("scroll_up") {
		return
	}
	label := EscHTML(__("Scroll to top"))
	vis := func(device string) string { return yes(Truthy(SubOption("scroll_up_visiblity", device))) }
	classes := `class="kadence-scroll-to-top scroll-up-wrap scroll-ignore scroll-up-side-` + EscHTML(Option("scroll_up_side").String()) +
		` scroll-up-style-` + EscHTML(Option("scroll_up_style").String()) + ` vs-lg-` + vis("desktop") + ` vs-md-` + vis("tablet") +
		` vs-sm-` + vis("mobile") + `">`
	icon := func() string { return GetIcon(Option("scroll_up_icon").String(), label, false, false) }
	w(`<a id="kt-scroll-up" tabindex="-1" aria-hidden="true" aria-label="`, label, `" href="#wrapper" `, classes, icon(), `</a>`)
	w(`<button id="kt-scroll-up-reader" href="#wrapper" aria-label="`, label, `" `, classes, icon(), `</button>`)
}
