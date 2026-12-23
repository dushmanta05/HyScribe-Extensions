// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

// The breadcrumbs component: the theme's own trail. The engines of Rank
// Math, Yoast, SEOPress and bbPress print nothing here, as PHP does without
// those plugins; the WooCommerce, Dokan, The Events Calendar, LifterLMS and
// Heroic Knowledge Base crumbs and the SEO plugins' term titles are left out.

type crumbs struct {
	args, settings, types V
}

// PrintBreadcrumb is kadence()->print_breadcrumb( $args ).
func PrintBreadcrumb(args V) {
	switch Option("breadcrumb_engine").String() {
	case "rankmath", "yoast", "seopress":
		return
	}
	w(GetBreadcrumb(args))
}

// GetBreadcrumb is kadence()->get_breadcrumb( $args ).
func GetBreadcrumb(args V) string {
	b := &crumbs{}
	b.args = applyFilters("kadence_local_breadcrumb_args", ParseArgs(args, Map(
		"home_title", __("Home"), "404_title", __("Error 404"), "search_title", __("Search results for"), "page", __("Page"),
		"show_shop", true, "show_title", true, "color_style", "", "blog_id", "", "portfolio_id", "", "staff_id", "",
		"testimonial_id", "", "gallery_id", "none")))
	style := ""
	if Truthy(b.args.Get("color_style")) {
		style = ` style="` + EscHTML(b.args.Get("color_style").String()) + `"`
	}
	b.settings = ParseArgs(applyFilters("kadence_breadcrumb_args", NewArray()), Map(
		"home", true, "home_icon", Option("breadcrumb_home_icon"),
		"before", `<span class="kadence-bread-current">`, "after", `</span>`, "home_link", get("home_url", S("/")),
		"wrap_before", `<nav id="kadence-breadcrumbs" aria-label="`+EscHTML(__("Breadcrumbs"))+`"  class="kadence-breadcrumbs"><div class="kadence-breadcrumb-container"`+style+`>`,
		"wrap_after", `</div></nav>`, "delimiter", applyFilters("kadence_breadcrumb_delimiter", S("/")),
		"delimiter_before", `<span class="bc-delimiter">`, "delimiter_after", `</span>`,
		"link_before", `<span>`, "link_after", `</span>`, "link_in_before", `<span>`, "link_in_after", `</span>`))
	types := NewArray()
	for _, t := range [][3]string{{"portfolio", "portfolio-type", "portfolio_id"}, {"post", "category", "blog_id"}, {"staff", "staff-group", "staff_id"},
		{"testimonial", "testimonial-group", "testimonial_id"}, {"kt_gallery", "kt_album", "gallery_id"}, {"event", "event-category", ""}, {"podcast", "series", ""}} {
		page := S("")
		if t[2] != "" {
			page = b.args.Get(t[2])
		}
		types.Set(t[0], Map("post_type", t[0], "taxonomy", t[1], "archive_page", page, "archive_label", ""))
	}
	b.types = ParseArgs(applyFilters("kadence_breadcrumb_post_types", NewArray()), types)
	html := ""
	if !is("is_front_page") {
		html = b.s("wrap_before")
		if Truthy(b.settings.Get("home")) {
			html += b.home() + b.sep()
		}
		html = applyFilters("kadence_breadcrumbs_after_home", S(html)).String()
		html += b.trail()
		if paged := get("get_query_var", S("paged")); Truthy(paged) {
			html += " - " + b.args.Get("page").String() + " " + EscHTML(paged.String())
		}
		html += b.s("wrap_after")
	}
	return applyFilters("kadence_breadcrumb_html", S(html)).String()
}

func (b *crumbs) s(k string) string { return b.settings.Get(k).String() }

func (b *crumbs) sep() string {
	return " " + b.s("delimiter_before") + b.s("delimiter") + b.s("delimiter_after") + " "
}

func (b *crumbs) style() string {
	if Truthy(b.args.Get("color_style")) {
		return `style="` + EscHTML(b.args.Get("color_style").String()) + `"`
	}
	return ""
}

// link is sprintf( get_link(), $url, $title ).
func (b *crumbs) link(url, title string) string {
	return b.s("link_before") + `<a href="` + url + `" itemprop="url" ` + b.style() + `>` + b.s("link_in_before") + title + b.s("link_in_after") + `</a>` + b.s("link_after")
}

// current is a crumb of the page itself.
func (b *crumbs) current(title string) string { return b.s("before") + title + b.s("after") }

// titled is the current crumb when show_title is on.
func (b *crumbs) titled(title string) string {
	if Truthy(b.args.Get("show_title")) {
		return b.current(title)
	}
	return ""
}

func (b *crumbs) home() string {
	home := tag("esc_url", b.settings.Get("home_link"))
	if Truthy(b.settings.Get("home_icon")) {
		return b.s("link_before") + `<a href="` + home + `" title="` + EscHTML(b.args.Get("home_title").String()) + `" itemprop="url" class="kadence-bc-home kadence-bc-home-icon" ` + b.style() + `>` +
			b.s("link_in_before") + GetIcon("home", "", true, false) + b.s("link_in_after") + `</a>` + b.s("link_after")
	}
	return b.s("link_before") + `<a href="` + home + `" itemprop="url" class="kadence-bc-home" ` + b.style() + `>` +
		b.s("link_in_before") + EscHTML(b.args.Get("home_title").String()) + b.s("link_in_after") + `</a>` + b.s("link_after")
}

func (b *crumbs) trail() string {
	switch {
	case is("is_home"):
		return b.current(tag("get_the_title", getOption("page_for_posts")))
	case is("is_404"):
		return b.current(b.args.Get("404_title").String())
	case is("is_search"):
		return b.current(b.args.Get("search_title").String() + ` "` + tag("get_search_query") + `"`)
	case is("is_attachment"):
		return b.parents() + b.current(tag("get_the_title"))
	case is("is_single"):
		return b.single()
	case is("is_page"):
		return b.parents() + b.titled(tag("get_the_title"))
	case is("is_singular"):
		return b.single()
	case is("is_category"):
		html := b.postArchive()
		for _, a := range b.ancestors(get("get_queried_object_id"), "category") {
			html += b.link(tag("get_term_link", a, S("category")), tag("get_term_field", S("name"), a, S("category"))) + b.sep()
		}
		return html + b.titled(get("get_queried_object").Get("name").String())
	case is("is_tag"):
		return b.postArchive() + b.titled(get("get_queried_object").Get("name").String())
	case is("is_tax"):
		return b.tax()
	case is("is_date"):
		return b.date()
	case is("is_author"):
		return b.postArchive() + b.titled(get("get_queried_object").At("data", "display_name").String())
	case is("is_archive"):
		return b.titled(tag("get_the_archive_title"))
	}
	return b.current(tag("get_the_title"))
}

// parents are the crumbs of the post's ancestors, farthest first.
func (b *crumbs) parents() string {
	ids := get("get_post_ancestors", get("get_queried_object_id")).Values()
	html := ""
	for i := len(ids) - 1; i >= 0; i-- {
		html += b.link(tag("get_permalink", ids[i]), tag("get_the_title", ids[i])) + b.sep()
	}
	return html
}

// ancestors are get_ancestors( $id, $taxonomy ) reversed.
func (b *crumbs) ancestors(id V, taxonomy string) []V {
	list := get("get_ancestors", id, S(taxonomy)).Values()
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list
}

func (b *crumbs) postArchive() string {
	if t := b.types.Get("post"); Truthy(t.Get("archive_page")) {
		return b.archive(t.Get("archive_page"), t.Get("archive_label").String())
	}
	return ""
}

// archive is get_archive_crumb().
func (b *crumbs) archive(page V, label string) string {
	if label == "" {
		label = "Archive"
	}
	switch {
	case page.IsNumeric():
		if link := tag("get_page_link", page); link != "" {
			return b.link(link, tag("get_the_title", page)) + b.sep()
		}
	case page.Is("none"):
	case page.Is("archive"):
		return b.link(tag("get_post_type_archive_link", S(postType())), label) + b.sep()
	case validURL(page.String()):
		return b.link(page.String(), label) + b.sep()
	case InArray(postType(), get("get_post_types", Map("has_archive", true, "_builtin", false), S("names"))):
		pt := postType()
		name := applyFilters("post_type_archive_title", get("get_post_type_object", S(pt)).At("labels", "name"), S(pt))
		return b.link(tag("get_post_type_archive_link", S(pt)), name.String()) + b.sep()
	}
	return ""
}

// validURL approximates filter_var( $url, FILTER_VALIDATE_URL ): a scheme and a host.
func validURL(u string) bool {
	scheme, rest, ok := strings.Cut(u, "://")
	if !ok || scheme == "" || rest == "" || strings.ContainsAny(u, " \t\n") {
		return false
	}
	for _, c := range scheme {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.') {
			return false
		}
	}
	return rest[0] != '/'
}

func (b *crumbs) single() string {
	html := ""
	if t := b.types.Get(postType()); t.IsArray() {
		html += b.archive(t.Get("archive_page"), t.Get("archive_label").String()) + b.taxonomy(t.Get("taxonomy").String())
	} else {
		html += b.archive(S(""), "")
	}
	return html + b.titled(tag("get_the_title"))
}

// taxonomy is get_taxonomy_crumb(): the post's main term and its ancestors.
func (b *crumbs) taxonomy(taxonomy string) string {
	terms := get("wp_get_post_terms", get("get_queried_object_id"), S(taxonomy), Map("orderby", "parent", "order", "DESC"))
	if !terms.IsArray() || terms.Len() == 0 {
		return ""
	}
	main := terms.At("0")
	html := ""
	for _, a := range b.ancestors(main.Get("term_id"), taxonomy) {
		html += b.link(tag("get_term_link", a, S(taxonomy)), tag("get_term_field", S("name"), a, S(taxonomy))) + b.sep()
	}
	if link := tag("get_term_link", main.Get("term_id"), S(taxonomy)); link != "" {
		html += b.link(link, main.Get("name").String()) + b.sep()
	}
	return html
}

func (b *crumbs) tax() string {
	html := ""
	for _, t := range [][2]string{{"portfolio", "portfolio-type"}, {"portfolio", "portfolio-tag"}, {"staff", "staff-group"},
		{"testimonial", "testimonial-group"}, {"event", "event-category"}, {"podcast", "series"}} {
		entry := b.types.Get(t[0])
		if Truthy(entry.Get("archive_page")) && is("is_tax", S(t[1])) {
			html = b.archive(entry.Get("archive_page"), entry.Get("archive_label").String())
			break
		}
	}
	return html + b.titled(get("get_queried_object").Get("name").String())
}

func (b *crumbs) date() string {
	html := b.postArchive()
	year := get("get_the_time", S("Y"))
	var title string
	switch {
	case is("is_day"):
		html += b.link(tag("get_year_link", year), year.String()) + b.sep()
		html += b.link(tag("get_month_link", year, get("get_the_time", S("m"))), tag("get_the_time", S("F"))) + b.sep()
		title = tag("get_the_time", S("d"))
	case is("is_month"):
		html += b.link(tag("get_year_link", year), year.String()) + b.sep()
		title = tag("get_the_time", S("F"))
	default:
		title = year.String()
	}
	return html + b.titled(title)
}
