// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

// The parts of template-parts/title/ and template-parts/archive-title/,
// and the archive_title and entry_title components.

func init() {
	filter("get_the_archive_title", 10, 1, func(args []V) V { return filterArchiveTitle(args[0]) })

	template("template-parts/title/above_title.php", func() {
		html := "span"
		if is("is_singular", S("product")) {
			if t := Option("product_content_element_title"); t.IsArray() && Same(t.Get("enabled"), B(false)) {
				html = "h1"
			}
		}
		w(tag("the_title", S(`<`+html+` class="extra-title">`), S(`</`+html+`>`)))
	})
	template("template-parts/title/breadcrumb.php", func() { breadcrumbPart(postType() + "_title_element_breadcrumb") })
	template("template-parts/title/categories.php", titleTaxonomies)
	template("template-parts/title/description.php", func() {
		w(`<div class="title-entry-excerpt">`, tag("the_excerpt"), `</div><!-- .title-entry-excerpt -->`)
	})
	template("template-parts/title/excerpt.php", func() {
		w("<div class=\"title-entry-excerpt\">\n\t", tag("the_excerpt"), "</div><!-- .title-entry-excerpt -->\n")
	})
	template("template-parts/title/info.php", func() { do("kadence_single_title_info_area") })
	template("template-parts/title/meta.php", func() { meta(titleMeta) })
	template("template-parts/title/search.php", func() { w(tag("get_search_form")) })
	template("template-parts/title/title.php", entryTitle)

	template("template-parts/archive-title/breadcrumb.php", func() { breadcrumbPart(postType() + "_archive_title_element_breadcrumb") })
	template("template-parts/archive-title/description.php", func() {
		show := is("is_tax") || is("is_category") || is("is_tag") || (is("is_archive") && !is("is_search") && !is("is_post_type_archive", S("product")))
		if Truthy(applyFilters("kadence_show_archive_description", B(show))) {
			w(tag("the_archive_description", S(`<div class="archive-description">`), S(`</div>`)))
		}
	})
	template("template-parts/archive-title/search.php", func() { w(tag("get_search_form")) })
	template("template-parts/archive-title/title.php", archiveTitle)
}

// breadcrumbPart is the breadcrumb element of a title: its show_title setting.
func breadcrumbPart(key string) {
	args := Map("show_title", true)
	if e := Option(key); e.IsArray() && e.Isset("show_title") && Empty(e.Get("show_title")) {
		args.Set("show_title", B(false))
	}
	PrintBreadcrumb(args)
}

func archiveTitle() {
	h1 := func(class, text string) { w("\t<h1 class=\"", class, "\">\n\t\t", text, "\t</h1>\n\t") }
	switch {
	case is("is_404"):
		h1("page-title 404-page-title", EscHTML(__("Oops! That page can&rsquo;t be found.")))
	case is("is_home") && !site.h.HavePosts():
		h1("page-title post-home-title archive-title", EscHTML(__("Nothing Found")))
	case is("is_home") && !is("is_front_page"):
		h1("page-title post-home-title archive-title", tag("single_post_title"))
	case is("is_search"):
		h1("page-title search-title", searchTitle())
	case is("is_archive") || is("is_home"):
		w(tag("the_archive_title", S(`<h1 class="page-title archive-title">`), S(`</h1>`)))
	}
}

// filterArchiveTitle is filter_archive_title() on get_the_archive_title,
// without the branches of plugins (WooCommerce, bbPress, The Events
// Calendar, LifterLMS, Heroic Knowledge Base).
func filterArchiveTitle(title V) V {
	switch {
	case is("is_home") && is("is_front_page"):
		return get("get_bloginfo", S("name"))
	case is("is_category"):
		return get("single_cat_title", S(""), B(false))
	case is("is_tag"):
		return get("single_tag_title", S(""), B(false))
	case is("is_author"):
		return S(strings.Replace(EscHTML(__("Author: %s")), "%s", get("get_the_author").String(), 1))
	case is("is_day"):
		return S(strings.Replace(EscHTML(__("Day: %s")), "%s", get("get_the_date").String(), 1))
	case is("is_month"):
		return S(strings.Replace(EscHTML(__("Month: %s")), "%s", get("get_the_date", S("F Y")).String(), 1))
	case is("is_year"):
		return S(strings.Replace(EscHTML(__("Year: %s")), "%s", get("get_the_date", S("Y")).String(), 1))
	case is("is_tax", List("product_cat", "product_tag")):
		return get("single_term_title", S(""), B(false))
	}
	if term := get("get_term_by", S("slug"), get("get_query_var", S("term")), get("get_query_var", S("taxonomy"))); Truthy(term) {
		return term.Get("name")
	}
	if is("is_post_type_archive") {
		return get("post_type_archive_title", S(""), B(false))
	}
	return title
}
