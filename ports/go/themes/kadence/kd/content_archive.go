// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

// The archive side of inc/template-hooks.php, inc/template-functions/archive-functions.php
// and the loop's template parts.

func init() {
	action("kadence_archive", 10, 1, func([]V) { templatePart("template-parts/content/archive", postType()) })
	action("kadence_loop_entry", 10, 1, func([]V) { templatePart("template-parts/content/entry", postType()) })
	action("kadence_loop_entry_thumbnail", 10, 1, func([]V) { templatePart("template-parts/content/entry_loop_thumbnail", postType()) })
	action("kadence_loop_entry_content", 10, 1, func([]V) { templatePart("template-parts/content/entry_loop_header", postType()) })
	action("kadence_loop_entry_content", 20, 1, func([]V) { templatePart("template-parts/content/entry_summary", postType()) })
	action("kadence_loop_entry_content", 30, 1, func([]V) { templatePart("template-parts/content/entry_loop_footer", postType()) })
	action("kadence_loop_entry_header", 10, 1, func([]V) { templatePart("template-parts/content/entry_loop_taxonomies", postType()) })
	action("kadence_loop_entry_header", 20, 1, func([]V) { templatePart("template-parts/content/entry_loop_title", postType()) })
	action("kadence_loop_entry_header", 30, 1, func([]V) { templatePart("template-parts/content/entry_loop_meta", postType()) })

	template("index.php", func() { page("kadence_archive") })
	template("template-parts/content/archive.php", archiveTemplate)
	template("template-parts/content/archive_header.php", archiveHeader)
	template("template-parts/content/archive_hero.php", archiveHero)
	template("template-parts/content/entry.php", func() {
		w("<li class=\"entry-list-item\">\n\t<article ", tag("post_class", S("entry content-bg loop-entry")), ">\n\t\t")
		do("kadence_loop_entry_thumbnail")
		w("\t\t<div class=\"entry-content-wrap\">\n\t\t\t")
		do("kadence_loop_entry_content")
		w("\t\t</div>\n\t</article>\n</li>\n")
	})
	template("template-parts/content/entry-related.php", func() {
		w("<article ", tag("post_class", S("entry content-bg loop-entry")), ">\n\t")
		do("kadence_loop_entry_thumbnail")
		w("\t<div class=\"entry-content-wrap\">\n\t\t")
		do("kadence_loop_entry_content")
		w("\t</div>\n</article>\n")
	})
	template("template-parts/content/entry-attachment.php", entryAttachment)
	template("template-parts/content/entry_loop_thumbnail.php", loopThumbnail)
	template("template-parts/content/entry_loop_header.php", func() {
		w("<header class=\"entry-header\">\n\n\t")
		do("kadence_loop_entry_header")
		w("</header><!-- .entry-header -->\n")
	})
	template("template-parts/content/entry_loop_title.php", loopTitle)
	template("template-parts/content/entry_loop_taxonomies.php", loopTaxonomies)
	template("template-parts/content/entry_loop_meta.php", func() { meta(loopMeta) })
	template("template-parts/content/entry_summary.php", entrySummary)
	template("template-parts/content/entry_loop_footer.php", func() {
		w("<footer class=\"entry-footer\">\n\t")
		templatePart("template-parts/content/entry_actions", postType())
		w("</footer><!-- .entry-footer -->\n")
	})
	template("template-parts/content/entry_actions.php", entryActions)
	template("template-parts/content/pagination.php", func() {
		w(tag("the_posts_pagination", applyFilters("kadence_pagination_args", Map(
			"mid_size", 2,
			"prev_text", `<span class="screen-reader-text">`+__("Previous Page")+`</span>`+GetIcon("arrow-left", x("Previous", "previous set of archive results"), true, false),
			"next_text", `<span class="screen-reader-text">`+__("Next Page")+`</span>`+GetIcon("arrow-right", x("Next", "next set of archive results"), true, false),
			"screen_reader_text", __("Page navigation")))))
	})
	template("template-parts/content/error.php", errorTemplate)
}

// page is index.php, single.php and the others: the header, a hook and the footer.
func page(hook string) {
	header()
	printStyles("kadence-content")
	do(hook)
	footer()
}

func postType() string { return get("get_post_type").String() }

// searchOrType is ( is_search() ? 'search' : get_post_type() ).
func searchOrType() string {
	if is("is_search") {
		return "search"
	}
	return postType()
}

// taxonomyType is the first post type of the queried term's taxonomy, the
// templates' fallback for an archive with no post type.
func taxonomyType() string {
	q := get("get_queried_object")
	if !q.Exists("taxonomy") {
		return ""
	}
	tax := get("get_taxonomy", q.Get("taxonomy"))
	if !tax.Exists("object_type") {
		return ""
	}
	return tax.Get("object_type").At("0").String()
}

// archiveTitleSlug is the $slug of archive_header.php and archive_hero.php.
func archiveTitleSlug() string {
	slug := ""
	if is("is_search") && !is("is_post_type_archive", S("product")) {
		slug = "search"
	} else {
		slug = postType()
	}
	if slug == "" {
		slug = taxonomyType()
	}
	return slug
}

// ArchivePostTypeSlug is get_archive_post_type_slug().
func ArchivePostTypeSlug() string {
	var slug string
	switch {
	case is("is_search") && is("is_post_type_archive", S("product")):
		slug = "product"
	case is("is_search"):
		slug = "search"
	default:
		slug = postType()
	}
	if slug == "" {
		slug = taxonomyType()
	}
	return applyFilters("kadence_archive_post_type_slug", S(slug)).String()
}

// classes is esc_attr( implode( ' ', $classes ) ).
func classes(v V) string {
	parts := make([]string, 0, v.Len())
	for _, c := range v.Values() {
		parts = append(parts, c.String())
	}
	return EscHTML(strings.Join(parts, " "))
}

func orValue(v V, fallback string) string {
	if Truthy(v) {
		return v.String()
	}
	return fallback
}

// ArchiveHeroClasses is get_archive_hero_classes().
func ArchiveHeroClasses() V {
	slug := ArchivePostTypeSlug()
	return applyFilters("kadence_archive_hero_classes", List("entry-hero", slug+"-archive-hero-section",
		"entry-hero-layout-"+orValue(Option(slug+"_archive_title_inner_layout"), "inherit")))
}

// alignClasses are the title-align classes of a title's sub option.
func alignClasses(key string) []string {
	return []string{"title-align-" + orValue(SubOption(key, "desktop"), "inherit"),
		"title-tablet-align-" + orValue(SubOption(key, "tablet"), "inherit"),
		"title-mobile-align-" + orValue(SubOption(key, "mobile"), "inherit")}
}

// ArchiveTitleClasses is get_archive_title_classes().
func ArchiveTitleClasses() V {
	slug := ArchivePostTypeSlug()
	c := List(append([]string{"entry-header", slug + "-archive-title"}, alignClasses(slug+"_archive_title_align")...)...)
	return applyFilters("kadence_archive_title_classes", c)
}

// columnClasses are the grid classes of an archive's columns option.
func columnClasses(columns V) []string {
	switch {
	case columns.Is("2"):
		return []string{"grid-sm-col-2", "grid-lg-col-2", "item-image-style-above"}
	case columns.Is("4"):
		return []string{"grid-sm-col-2", "grid-lg-col-4", "item-image-style-above"}
	}
	return []string{"grid-sm-col-2", "grid-lg-col-3", "item-image-style-above"}
}

// ArchiveContainerClasses is get_archive_container_classes().
func ArchiveContainerClasses() V {
	c := List("content-wrap", "kadence-posts-list", "grid-cols")
	add := func(s ...string) {
		for _, x := range s {
			c.Push(S(x))
		}
	}
	pt := postType()
	switch {
	case is("is_search"):
		add("search-archive")
		if cols := Option("search_archive_columns"); cols.Is("1") {
			add("grid-sm-col-1", "grid-lg-col-1", "item-image-style-"+Option("search_archive_item_image_placement").String())
		} else {
			add(columnClasses(cols)...)
		}
	case pt == "post":
		add("post-archive")
		if cols := Option("post_archive_columns"); cols.Is("1") {
			placement := Option("post_archive_item_image_placement").String()
			if placement == "beside" {
				add("item-content-vertical-align-" + Option("post_archive_item_vertical_alignment", S("top")).String())
				if feature := Option("post_archive_element_feature"); Empty(feature.Get("enabled")) {
					return applyFilters("kadence_archive_container_classes", c)
				}
			}
			add("grid-sm-col-1", "grid-lg-col-1", "item-image-style-"+placement)
		} else {
			add(columnClasses(cols)...)
		}
	case Truthy(Option(pt + "_archive_columns")):
		add(pt + "-archive")
		if cols := Option(pt + "_archive_columns"); cols.Is("1") {
			add("grid-sm-col-1", "grid-lg-col-1", "item-image-style-"+Option(pt+"_archive_item_image_placement", S("above")).String())
		} else {
			add(columnClasses(cols)...)
		}
	default:
		add("post-archive", "grid-sm-col-2", "grid-lg-col-3")
	}
	return applyFilters("kadence_archive_container_classes", c)
}

// ArchiveInfiniteAttributes is get_archive_infinite_attributes().
func ArchiveInfiniteAttributes() V {
	return applyFilters("kadence_archive_infinite_attributes", S(""))
}

// thePost is the_post(), counting $wp_query->current_post as PHP does.
func thePost() {
	site.h.ThePost()
	site.values["current_post"] = I(currentPost().I + 1)
}

// currentPost is $wp_query->current_post: -1 before the loop.
func currentPost() V {
	if v, ok := site.values["current_post"]; ok {
		return v
	}
	return I(-1)
}

func archiveTemplate() {
	do("kadence_hero_header")
	w("<div id=\"primary\" class=\"content-area\">\n\t<div class=\"content-container site-container\">\n\t\t<div id=\"main\" class=\"site-main\">\n\t\t\t")
	do("kadence_before_main_content")
	if ShowInContentTitle() {
		templatePart("template-parts/content/archive_header", "")
	}
	if site.h.HavePosts() {
		w("\t\t\t\t<ul id=\"archive-container\" class=\"", classes(ArchiveContainerClasses()), "\"")
		if attrs := ArchiveInfiniteAttributes(); Truthy(attrs) {
			w(" data-infinite-scroll='", EscHTML(attrs.String()), "'")
		}
		w(">\n\t\t\t\t\t")
		for site.h.HavePosts() {
			thePost()
			do("kadence_loop_entry")
		}
		w("\t\t\t\t</ul>\n\t\t\t\t")
		templatePart("template-parts/content/pagination", "")
	} else {
		templatePart("template-parts/content/error", "")
	}
	do("kadence_after_main_content")
	w("\t\t</div><!-- #main -->\n\t\t")
	sidebar()
	w("\t</div>\n</div><!-- #primary -->\n")
}

func archiveHeader() {
	slug := archiveTitleSlug()
	w("<header class=\"", classes(ArchiveTitleClasses()), "\">\n\t")
	do("kadence_archive_before_entry_header")
	do("kadence_entry_archive_header", S(slug+"_archive"), S("normal"))
	do("kadence_archive_after_entry_header")
	w("</header><!-- .entry-header -->\n")
}

func archiveHero() {
	slug := archiveTitleSlug()
	w("<section class=\"", classes(ArchiveHeroClasses()), "\">\n\t<div class=\"entry-hero-container-inner\">\n\t\t<div class=\"hero-section-overlay\"></div>\n\t\t<div class=\"hero-container site-container\">\n\t\t\t<header class=\"",
		classes(ArchiveTitleClasses()), "\">\n\t\t\t\t")
	do("kadence_entry_archive_hero", S(slug+"_archive"), S("above"))
	w("\t\t\t</header><!-- .entry-header -->\n\t\t</div>\n\t</div>\n</section><!-- .entry-hero -->\n")
}

// featureDefaults are the loop image's defaults.
func featureDefaults() V {
	return Map("enabled", true, "ratio", "2-3", "size", "medium_large", "imageLink", true)
}

// titleAlt is the alt the loop's images fall back to.
func titleAlt(alt V) V {
	if !Empty(alt) {
		return alt
	}
	return get("the_title_attribute", Map("echo", false))
}

func loopThumbnail() {
	if is("post_password_required") || !is("post_type_supports", S(postType()), S("thumbnail")) || !is("has_post_thumbnail") {
		return
	}
	defaults := featureDefaults()
	feature := Option(searchOrType()+"_archive_element_feature", defaults)
	if !feature.IsArray() || !Same(feature.Get("enabled"), B(true)) {
		return
	}
	feature = ParseArgs(feature, defaults)
	ratio := orValue(feature.Get("ratio"), "2-3")
	size := orValue(feature.Get("size"), "medium_large")
	alt := postMeta(get("get_post_thumbnail_id"), "_wp_attachment_image_alt")
	thumb := func() string { return tag("the_post_thumbnail", S(size), Map("alt", titleAlt(alt))) }
	if feature.Isset("imageLink") && Empty(feature.Get("imageLink")) {
		w("\t\t<div class=\"post-thumbnail kadence-thumbnail-ratio-", EscHTML(ratio), "\">\n\t\t\t<div class=\"post-thumbnail-inner\">\n\t\t\t\t",
			thumb(), "\t\t\t</div>\n\t\t</div><!-- .post-thumbnail -->\n\t\t")
		return
	}
	w("\t\t<a aria-hidden=\"true\" tabindex=\"-1\" role=\"presentation\" class=\"post-thumbnail kadence-thumbnail-ratio-", EscHTML(ratio),
		"\" aria-label=\"", tag("the_title_attribute"), "\" href=\"", tag("the_permalink"), "\">\n\t\t\t<div class=\"post-thumbnail-inner\">\n\t\t\t\t",
		thumb(), "\t\t\t</div>\n\t\t</a><!-- .post-thumbnail -->\n\t\t")
}

func loopTitle() {
	title := Option(searchOrType()+"_archive_element_title", Map("enabled", true))
	if !title.IsArray() || !Same(title.Get("enabled"), B(true)) {
		return
	}
	h := "h3"
	if is("is_search") || is("is_archive") || is("is_home") {
		h = "h2"
	}
	w(tag("the_title", S(`<`+h+` class="entry-title"><a href="`+tag("esc_url", get("get_permalink"))+`" rel="bookmark">`), S(`</a></`+h+`>`)))
}

// termSeparator is the separator of a taxonomy element's divider and style.
func termSeparator(divider, style string) string {
	if style == "pill" {
		return " "
	}
	switch divider {
	case "dot":
		return " &middot; "
	case "slash":
		return x(" / ", "list item separator")
	case "dash":
		return x(" - ", "list item separator")
	}
	return x(" | ", "list item separator")
}

// termElement is a taxonomy element's taxonomy, separator and style, ok
// when it is enabled and the post has terms in it.
func termElement(elements V) (tax, sep, style string, ok bool) {
	if !elements.IsArray() || !Same(elements.Get("enabled"), B(true)) {
		return
	}
	tax = orValue(elements.Get("taxonomy"), "category")
	if !is("has_term", S(""), S(tax)) {
		return
	}
	style = orValue(elements.Get("style"), "normal")
	return tax, termSeparator(orValue(elements.Get("divider"), "vline"), style), style, true
}

func loopTaxonomies() {
	tax, sep, style, ok := termElement(Option(searchOrType() + "_archive_element_categories"))
	if !ok {
		return
	}
	w("\t\t<div class=\"entry-taxonomies\">\n\t\t\t<span class=\"category-links term-links category-style-", EscHTML(style), "\">\n\t\t\t\t")
	if tax != "category" {
		w(tag("get_the_term_list", get("get_the_ID"), S(tax), S(""), S(EscHTML(sep)), S("")))
	} else if cats := get("get_the_terms", get("get_the_ID"), S(tax)); !Empty(cats) {
		var html strings.Builder
		prop := "color"
		if style == "pill" {
			prop = "background-color"
		}
		list := cats.Values()
		for i, cat := range list {
			id := cat.Get("term_id")
			color := get("get_term_meta", id, S("archive_category_color"), B(true))
			hover := get("get_term_meta", id, S("archive_category_hover_color"), B(true))
			slug := EscHTML(cat.Get("slug").String())
			if !Same(color, S("")) || !Same(hover, S("")) {
				html.WriteString("<style>")
				if !Same(color, S("")) {
					html.WriteString(".loop-entry.type-post .entry-taxonomies a.category-link-" + slug + " {\n\t\t\t\t\t\t\t\t\t\t\t" + prop + ": " + EscHTML(color.String()) + ";\n\t\t\t\t\t\t\t\t\t\t}")
				}
				if !Same(hover, S("")) {
					html.WriteString(".loop-entry.type-post .entry-taxonomies a.category-link-" + slug + ":hover {\n\t\t\t\t\t\t\t\t\t\t\t" + prop + ": " + EscHTML(hover.String()) + ";\n\t\t\t\t\t\t\t\t\t\t}")
				}
				html.WriteString("</style>")
			}
			html.WriteString(`<a href="` + tag("esc_url", S(tag("get_term_link", id))) + `" class="category-link-` + slug + `" rel="tag">` + EscHTML(cat.Get("name").String()) + `</a>`)
			if i < len(list)-1 {
				html.WriteString(EscHTML(sep))
			}
		}
		w(html.String())
	}
	w("\t\t\t</span>\n\t\t</div><!-- .entry-taxonomies -->\n\t\t")
}

func entrySummary() {
	slug := searchOrType()
	excerpt := Option(slug + "_archive_element_excerpt")
	if !excerpt.IsArray() || !Same(excerpt.Get("enabled"), B(true)) {
		return
	}
	w("\t<div class=\"entry-summary\">\n\t\t")
	if Same(SubOption(slug+"_archive_element_excerpt", "fullContent"), B(true)) {
		more := ctx("wp_kses", S(__(`Read More<span class="screen-reader-text"> "%s"</span>`)), Map("span", Map("class", NewArray()))).String()
		w(tag("the_content", S(strings.Replace(more, "%s", get("get_the_title").String(), 1))))
	} else {
		w(tag("the_excerpt"))
	}
	w("\t</div><!-- .entry-summary -->\n\t")
}

func entryActions() {
	more := Option(searchOrType()+"_archive_element_readmore", Map("enabled", true, "label", EscHTML(__("Read More"))))
	if !more.IsArray() || !Same(more.Get("enabled"), B(true)) {
		return
	}
	label := __("Read More")
	if more.Isset("label") && !Empty(more.Get("label")) {
		label = more.Get("label").String()
	}
	w("\t<div class=\"entry-actions\">\n\t\t<p class=\"more-link-wrap\">\n\t\t\t<a href=\"", tag("the_permalink"), "\" class=\"post-more-link\">\n\t\t\t\t",
		EscHTML(label),
		tag("wp_kses", S(`<span class="screen-reader-text"> `+get("get_the_title").String()+`</span>`), Map("span", Map("class", NewArray()))),
		GetIcon("arrow-right-alt", "", true, false),
		"\t\t\t</a>\n\t\t</p>\n\t</div><!-- .entry-actions -->\n\t")
}

func errorTemplate() {
	w("<section class=\"error\">\n\t<div class=\"page-content\">\n\t\t")
	switch {
	case is("is_home") && is("current_user_can", S("publish_posts")):
		text := ctx("wp_kses", S(__(`Ready to publish your first post? <a href="%1$s">Get started here</a>.`)), Map("a", Map("href", NewArray()))).String()
		w("\t\t\t<p>\n\t\t\t\t", strings.Replace(text, "%1$s", tag("esc_url", get("admin_url", S("post-new.php"))), 1), "\t\t\t</p>\n\t\t\t")
	case is("is_search"):
		w("\t\t\t<p>\n\t\t\t\t", EscHTML(__("Sorry, but nothing matched your search terms. Please try again with some different keywords.")), "\t\t\t</p>\n\t\t\t")
	default:
		w("\t\t\t<p>\n\t\t\t\t", EscHTML(__("It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help.")), "\t\t\t</p>\n\t\t\t")
	}
	w(tag("get_search_form"))
	w("\t</div><!-- .page-content -->\n</section><!-- .error -->\n")
}

// entryAttachment is template-parts/content/entry-attachment.php, the loop
// entry of an attachment.
func entryAttachment() {
	if !is("is_singular", S("attachment")) {
		w("\n<article ", tag("post_class", S("entry content-bg loop-entry")), ">\n\t")
		defaults := featureDefaults()
		feature := Option(searchOrType()+"_archive_element_feature", defaults)
		if feature.IsArray() && Same(feature.Get("enabled"), B(true)) {
			feature = ParseArgs(feature, defaults)
			ratio := orValue(feature.Get("ratio"), "2-3")
			image := func() string {
				return tag("wp_get_attachment_image", get("get_the_ID"), S(orValue(feature.Get("size"), "medium_large")), B(false),
					Map("alt", get("the_title_attribute", Map("echo", false))))
			}
			if feature.Isset("imageLink") && Empty(feature.Get("imageLink")) {
				w("\t\t\t\t<div class=\"post-thumbnail kadence-thumbnail-ratio-", EscHTML(ratio), "\">\n\t\t\t\t\t<div class=\"post-thumbnail-inner\">\n\t\t\t\t\t\t",
					image(), "\t\t\t\t\t</div>\n\t\t\t\t</div><!-- .post-thumbnail -->\n\t\t\t\t")
			} else {
				w("\t\t\t\t<a class=\"post-thumbnail kadence-thumbnail-ratio-", EscHTML(ratio), "\" href=\"", tag("the_permalink"), "\">\n\t\t\t\t\t<div class=\"post-thumbnail-inner\">\n\t\t\t\t\t\t",
					image(), "\t\t\t\t\t</div>\n\t\t\t\t</a><!-- .post-thumbnail -->\n\t\t\t\t")
			}
		}
		w("\t<div class=\"entry-content-wrap\">\n\t\t")
		do("kadence_loop_entry_content")
		w("\t</div>\n</article>\n\n\t")
	}
	if is("is_singular", S("attachment")) {
		w("\n<article id=\"post-", tag("the_ID"), "\" ", tag("post_class", S("entry")), ">\n\t")
		templatePart("template-parts/content/entry_header", postType())
		w("\n\t")
		templatePart("template-parts/content/entry_content", postType())
		w("\n\t")
		templatePart("template-parts/content/entry_footer", postType())
		w("</article><!-- #post-", tag("the_ID"), " -->\n\n\t")
	}
	if !is("is_singular", S(postType())) {
		return
	}
	if !Empty(get("get_post_field", S("post_parent"))) {
		var nav strings.Builder
		for _, link := range [][3]string{{"previous_image_link", "nav-previous", __("Previous:")}, {"next_image_link", "nav-next", __("Next:")}} {
			if html := tag(link[0], B(false)); html != "" {
				nav.WriteString(`<div class="` + link[1] + `"><div class="post-navigation-sub"><span>` + EscHTML(link[2]) + `</span></div>` + html + `</div>`)
			}
		}
		if nav.Len() > 0 {
			w(tag("_navigation_markup", S(nav.String()), S("post-navigation"), S(__("Post navigation"))))
		}
	}
	if is("post_type_supports", S(postType()), S("comments")) && (is("comments_open") || Truthy(get("get_comments_number"))) {
		commentsTemplate()
	}
}
