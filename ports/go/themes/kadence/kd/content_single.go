// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

// The single side of inc/template-hooks.php, inc/template-functions/single-functions.php
// and title-functions.php, and the templates of singles, the 404 page and comments.

func init() {
	action("kadence_hero_header", 10, 1, func([]V) { heroTitle() })
	action("kadence_entry_hero", 10, 2, func(args []V) { entryHeader(args) })
	action("kadence_entry_header", 10, 2, func(args []V) { entryHeader(args) })
	action("kadence_entry_archive_hero", 10, 2, func(args []V) { entryArchiveHeader(args) })
	action("kadence_entry_archive_header", 10, 2, func(args []V) { entryArchiveHeader(args) })
	action("kadence_single", 10, 1, func([]V) { templatePart("template-parts/content/single", postType()) })
	action("kadence_single_content", 10, 1, func([]V) { templatePart("template-parts/content/single-entry", postType()) })
	action("kadence_404_content", 10, 1, func([]V) { templatePart("template-parts/content/error", "404") })
	action("kadence_comments", 10, 1, func([]V) { templatePart("template-parts/content/comments-list", "") })
	// check_comments_form_order() adds comments_form at 5 or 15 from the
	// action at 1; both are here, each running when the option picks it.
	action("kadence_comments", 5, 1, func([]V) {
		if On("comment_form_before_list") {
			w(tag("comment_form"))
		}
	})
	action("kadence_comments", 15, 1, func([]V) {
		if !On("comment_form_before_list") {
			w(tag("comment_form"))
		}
	})

	template("single.php", func() { page("kadence_single") })
	template("page.php", func() { page("kadence_single") })
	template("404.php", func() { page("kadence_single") })
	template("sidebar.php", sidebarTemplate)
	template("comments.php", commentsFile)
	template("template-parts/content/single.php", singleTemplate)
	template("template-parts/content/single-entry.php", singleEntry)
	template("template-parts/content/entry_hero.php", func() {
		pt := postType()
		w("<section class=\"entry-hero ", EscHTML(pt), "-hero-section ", EscHTML("entry-hero-layout-"+Option(pt+"_title_inner_layout").String()),
			"\">\n\t<div class=\"entry-hero-container-inner\">\n\t\t<div class=\"hero-section-overlay\"></div>\n\t\t<div class=\"hero-container site-container\">\n\t\t\t<header class=\"",
			entryHeaderClasses(pt), "\">\n\t\t\t\t")
		do("kadence_entry_hero", S(pt), S("above"))
		w("\t\t\t</header><!-- .entry-header -->\n\t\t</div>\n\t</div>\n</section><!-- .entry-hero -->\n")
	})
	template("template-parts/content/entry_header.php", func() {
		pt := postType()
		w("<header class=\"", entryHeaderClasses(pt), "\">\n\t")
		do("kadence_single_before_entry_header")
		do("kadence_entry_header", S(pt), S("normal"))
		do("kadence_single_after_entry_header")
		w("</header><!-- .entry-header -->\n")
	})
	template("template-parts/content/entry_title.php", entryTitle)
	template("template-parts/content/entry_thumbnail.php", entryThumbnail)
	template("template-parts/content/entry_content.php", entryContent)
	template("template-parts/content/entry_footer.php", func() {
		w("<footer class=\"entry-footer\">\n\t")
		if postType() == "post" && On("post_tags") {
			templatePart("template-parts/content/entry_tags", postType())
		}
		w("</footer><!-- .entry-footer -->\n")
	})
	template("template-parts/content/entry_tags.php", entryTags)
	template("template-parts/content/entry_taxonomies.php", titleTaxonomies)
	template("template-parts/content/entry_meta.php", func() { meta(entryMeta) })
	template("template-parts/content/entry_author.php", entryAuthor)
	template("template-parts/content/comments-list.php", commentsList)
	template("template-parts/content/error-404.php", func() {
		w("<section class=\"error\">\n\n\t<div class=\"page-content entry content-bg\">\n\n\t\t<div class=\"entry-content-wrap\">\n\n\t\t\t")
		do("kadence_404_before_inner_content")
		templatePart("template-parts/content/page_header", "")
		w("\t\t\t<p>\n\t\t\t\t", EscHTML(__("It looks like nothing was found at this location. Maybe try a search?")), "\t\t\t</p>\n\n\t\t\t")
		w(tag("get_search_form"))
		do("kadence_404_after_inner_content")
		w("\t\t</div>\n\t</div><!-- .page-content -->\n</section><!-- .error -->\n")
	})
	template("template-parts/content/page_header.php", pageHeader)
}

// heroTitle is hero_title().
func heroTitle() {
	if !ShowHeroTitle() {
		return
	}
	if is("is_singular", S(postType())) {
		templatePart("template-parts/content/entry_hero", "")
	} else {
		templatePart("template-parts/content/archive_hero", "")
	}
}

// hookArgs are an action's arguments with PHP's defaults for those not given.
func hookArgs(args []V, defaults ...string) []string {
	out := make([]string, len(defaults))
	for i, d := range defaults {
		out[i] = d
		if i < len(args) {
			out[i] = args[i].String()
		}
	}
	return out
}

// entryHeader is kadence_entry_header(), kadence()->render_title().
func entryHeader(args []V) {
	a := hookArgs(args, "post", "normal")
	renderTitle(a[0], a[1], "template-parts/title/")
}

// entryArchiveHeader is kadence_entry_archive_header(), kadence()->render_archive_title().
func entryArchiveHeader(args []V) {
	a := hookArgs(args, "post_archive", "normal")
	renderTitle(a[0], a[1], "template-parts/archive-title/")
}

// renderTitle is render_title() and render_archive_title(): the parts of
// the title elements enabled, in their order.
func renderTitle(itemType, area, folder string) {
	elements := Option(itemType + "_title_elements")
	if !elements.IsArray() || Empty(elements) {
		templatePart(folder+"title", "")
		return
	}
	for _, item := range elements.Values() {
		if Truthy(SubOption(itemType+"_title_element_"+item.String(), "enabled")) {
			templatePart(applyFilters("kadence_title_elements_template_path", S(folder+item.String()), item, S(area)).String(), "")
		}
	}
}

func entryHeaderClasses(pt string) string {
	c := List("entry-header")
	if is("is_singular", S(pt)) {
		c.Push(S(pt + "-title"))
		for _, a := range alignClasses(pt + "_title_align") {
			c.Push(S(a))
		}
	}
	return classes(c)
}

func singleTemplate() {
	do("kadence_hero_header")
	w("<div id=\"primary\" class=\"content-area\">\n\t<div class=\"content-container site-container\">\n\t\t<div id=\"main\" class=\"site-main\">\n\t\t\t")
	do("kadence_before_main_content")
	w("\t\t\t<div class=\"content-wrap\">\n\t\t\t\t")
	switch {
	case is("is_404"):
		do("kadence_404_content")
	case site.h.HavePosts():
		for site.h.HavePosts() {
			thePost()
			do("kadence_single_content")
		}
	default:
		templatePart("template-parts/content/error", "")
	}
	w("\t\t\t</div>\n\t\t\t")
	do("kadence_after_main_content")
	w("\t\t</div><!-- #main -->\n\t\t")
	sidebar()
	w("\t</div>\n</div><!-- #primary -->\n")
}

func singleEntry() {
	pt := postType()
	if ShowFeatureAbove() {
		templatePart("template-parts/content/entry_thumbnail", pt)
	}
	boxed := ""
	if On("post_footer_area_boxed") {
		boxed = " post-footer-area-boxed"
	}
	w("<article id=\"post-", tag("the_ID"), "\" ", tag("post_class", S("entry content-bg single-entry"+boxed)), ">\n\t<div class=\"entry-content-wrap\">\n\t\t")
	do("kadence_single_before_inner_content")
	if ShowInContentTitle() {
		templatePart("template-parts/content/entry_header", pt)
	}
	if ShowFeatureBelow() {
		templatePart("template-parts/content/entry_thumbnail", pt)
	}
	templatePart("template-parts/content/entry_content", pt)
	if pt == "post" && On("post_tags") {
		templatePart("template-parts/content/entry_footer", pt)
	}
	do("kadence_single_after_inner_content")
	w("\t</div>\n</article><!-- #post-", tag("the_ID"), " -->\n\n")
	do("kadence_single_after_content")
	if !is("is_singular", S(pt)) {
		return
	}
	if pt == "post" && On("post_author_box") {
		templatePart("template-parts/content/entry_author", pt)
	}
	if (pt == "post" || Truthy(get("get_post_type_object", S(pt)).Get("has_archive"))) && ShowPostNavigation() {
		if On("post_footer_area_boxed") {
			w(`<div class="post-navigation-wrap content-bg entry-content-wrap entry">`)
		}
		w(tag("the_post_navigation", applyFilters("kadence_post_navigation_args", Map(
			"prev_text", `<div class="post-navigation-sub"><small>`+GetIcon("arrow-left-alt", "", true, false)+EscHTML(__("Previous"))+`</small></div>%title`,
			"next_text", `<div class="post-navigation-sub"><small>`+EscHTML(__("Next"))+GetIcon("arrow-right-alt", "", true, false)+`</small></div>%title`))))
		if On("post_footer_area_boxed") {
			w(`</div>`)
		}
	}
	if pt == "post" && On("post_related") {
		templatePart("template-parts/content/entry_related", pt)
	}
	if ShowComments() {
		commentsTemplate()
	}
}

// commentsTemplate is comments_template(): the file the host names, rendered.
func commentsTemplate() { include(get("comments_template").String()) }

func entryTitle() {
	do("kadence_single_before_entry_title")
	w(tag("the_title", S(`<h1 class="entry-title">`), S(`</h1>`)))
	do("kadence_single_after_entry_title")
}

func entryThumbnail() {
	pt := postType()
	support := pt
	if pt == "attachment" {
		if is("wp_attachment_is", S("audio")) {
			support += ":audio"
		} else if is("wp_attachment_is", S("video")) {
			support += ":video"
		}
	}
	if is("post_password_required") || !is("post_type_supports", S(support), S("thumbnail")) || !is("has_post_thumbnail") {
		return
	}
	if !is("is_singular", S(pt)) {
		alt := titleAlt(postMeta(get("get_post_thumbnail_id"), "_wp_attachment_image_alt"))
		attr := Map("alt", alt)
		if currentPost().I == 0 {
			attr = Map("class", "post-top-featured", "alt", alt)
		}
		w("\t<a class=\"post-thumbnail\" href=\"", tag("the_permalink"), "\" aria-hidden=\"true\">\n\t\t<div class=\"post-thumbnail-inner\">\n\t\t\t",
			tag("the_post_thumbnail", S("post-thumbnail"), attr), "\t\t</div>\n\t</a><!-- .post-thumbnail -->\n\t")
		do("kadence_loop_after_featured_image")
		w("\t")
		return
	}
	position := FeaturePosition()
	align := ""
	if position == "behind" {
		align = " align" + EscHTML(Option("post_feature_width", S("wide")).String())
	}
	w("\t<div class=\"post-thumbnail article-post-thumbnail kadence-thumbnail-position-", EscHTML(position), align,
		" kadence-thumbnail-ratio-", EscHTML(Option(support+"_feature_ratio", S("2-3")).String()), "\">\n\t\t<div class=\"post-thumbnail-inner\">\n\t\t\t",
		tag("the_post_thumbnail", applyFilters("kadence_single_featured_image_size", S("full")), Map("class", "post-top-featured")),
		"\t\t</div>\n\t</div><!-- .post-thumbnail -->\n\t")
	if position != "behind" && On(support+"_feature_caption") {
		if caption := get("get_the_post_thumbnail_caption"); !Empty(caption) {
			w(`<div class="article-post-thumbnail-caption content-bg">`, ctx("wp_kses_post", caption).String(), `</div>`)
		}
	}
	w("\t")
	do("kadence_single_after_featured_image")
	w("\t")
}

func entryContent() {
	w("\n<div class=\"", EscHTML(applyFilters("kadence_entry_content_class", S("entry-content single-content")).String()), "\">\n\t")
	do("kadence_single_before_entry_content")
	more := ctx("wp_kses", S(__(`Continue reading<span class="screen-reader-text"> "%s"</span>`)), Map("span", Map("class", NewArray()))).String()
	w(tag("the_content", S(strings.Replace(more, "%s", get("get_the_title").String(), 1))))
	w(tag("wp_link_pages", Map("before", `<div class="page-links">`+EscHTML(__("Pages:")), "after", `</div>`)))
	do("kadence_single_after_entry_content")
	w("</div><!-- .entry-content -->\n")
}

func entryTags() {
	tags := get("get_the_tags")
	if !tags.IsArray() {
		return
	}
	w("<div class=\"entry-tags\">\n\t<span class=\"tags-links\">\n\t\t<span class=\"tags-label screen-reader-text\">\n\t\t\t", EscHTML(__("Post Tags:")), "\t\t</span>\n\t\t")
	for _, t := range tags.Values() {
		name := t.Get("name").String()
		w(`<a href=` + tag("esc_url", S(tag("get_tag_link", t.Get("term_id")))) + ` title="` + EscHTML(name) + `" class="tag-link tag-item-` + EscHTML(t.Get("slug").String()) +
			`" rel="tag"><span class="tag-hash">#</span>` + EscHTML(name) + `</a>`)
	}
	w("\t</span>\n</div><!-- .entry-tags -->\n")
}

// titleTaxonomies is template-parts/title/categories.php and content/entry_taxonomies.php.
func titleTaxonomies() {
	tax, sep, style, ok := termElement(Option(postType() + "_title_element_categories"))
	if !ok {
		return
	}
	w("\t\t<div class=\"entry-taxonomies\">\n\t\t\t<span class=\"category-links term-links category-style-", EscHTML(style), "\">\n\t\t\t\t",
		tag("get_the_term_list", get("get_the_ID"), S(tax), S(""), S(EscHTML(sep)), S("")),
		"\t\t\t</span>\n\t\t</div><!-- .entry-taxonomies -->\n\t\t")
}

// authorSocials are the profile fields the author box links, in its order.
var authorSocials = []string{"facebook", "twitter", "instagram", "threads", "youtube", "flickr", "vimeo", "linkedin", "pinterest",
	"dribbble", "amazon", "medium", "goodreads", "bookbub"}

func entryAuthor() {
	printStyles("kadence-author-box")
	newTab := On("social_links_open_new_tab")
	boxed := ""
	if On("post_footer_area_boxed") {
		boxed = " content-bg entry-content-wrap entry"
	}
	name := tag("get_the_author")
	if On("post_author_box_link") {
		name = tag("get_the_author_posts_link")
	}
	w("<div class=\"entry-author entry-author-style-", EscHTML(Option("post_author_box_style").String()), boxed,
		"\">\n\t<div class=\"entry-author-profile author-profile vcard\">\n\t\t<div class=\"entry-author-avatar\">\n\t\t\t",
		tag("get_avatar", get("get_the_author_meta", S("ID")), I(80)),
		"\t\t</div>\n\t\t<b class=\"entry-author-name author-name fn\">", ctx("wp_kses_post", S(name)).String(), "</b>\n\t\t")
	if Truthy(get("get_the_author_meta", S("occupation"))) {
		w("\t\t\t<p class=\"entry-author-occupation author-occupation\">", tag("the_author_meta", S("occupation")), "</p>\n\t\t")
	}
	w("\t\t<div class=\"entry-author-description author-bio\">\n\t\t\t", tag("the_author_meta", S("description")),
		"\t\t</div>\n\t\t<div class=\"entry-author-follow author-follow\">\n\t\t\t")
	target := "_self"
	if newTab {
		target = "_blank"
	}
	for _, social := range authorSocials {
		url := get("get_the_author_meta", S(social))
		if !Truthy(url) {
			continue
		}
		label, icon := social, social
		switch social {
		case "twitter":
			label, icon = "x formerly Twitter", "twitterAlt2"
		case "instagram":
			icon = "instagramAlt"
		}
		title := strings.NewReplacer("%1$s", EscHTML(get("get_the_author_meta", S("display_name")).String()), "%2$s", EscHTML(strings.ToUpper(label[:1])+label[1:])).
			Replace(EscHTML(__("Follow %1$s on %2$s")))
		w("\t\t\t\t\t<a href=\"", tag("esc_url", url), "\" class=\"", EscHTML(social), "-link social-button\" target=\"", target, "\" rel=\"noopener\" title=\"", title,
			"\">\n\t\t\t\t\t\t", GetIcon(icon, "", false, false), "\t\t\t\t\t</a>\n\t\t\t\t\t")
	}
	w("\t\t</div><!--.author-follow-->\n\t</div>\n</div><!-- .entry-author -->\n")
}

func sidebarTemplate() {
	if !HasSidebar() {
		return
	}
	printStyles("kadence-sidebar")
	w("<aside id=\"secondary\" role=\"complementary\" class=\"primary-sidebar widget-area ", EscHTML(SidebarIDClass()), " sidebar-link-style-",
		EscHTML(Option("sidebar_link_style").String()), "\">\n\t<div class=\"sidebar-inner-wrap\">\n\t\t")
	do("kadence_before_sidebar")
	DisplaySidebar()
	do("kadence_after_sidebar")
	w("\t</div>\n</aside><!-- #secondary -->\n")
}

func commentsFile() {
	if is("post_password_required") {
		return
	}
	printStyles("kadence-comments")
	boxed := ""
	if On("post_footer_area_boxed") {
		boxed = " content-bg entry-content-wrap entry"
	}
	w("<div id=\"comments\" class=\"comments-area", boxed, "\">\n\t")
	do("kadence_before_comments")
	do("kadence_comments")
	do("kadence_after_comments")
	w("</div><!-- #comments -->\n")
}

func commentsList() {
	if !is("have_comments") {
		return
	}
	do("kadence_before_comments_list")
	title := `<h2 class="comments-title">`
	count := get("get_comments_number").Int()
	if count == 1 {
		title += EscHTML(__("One Comment"))
	} else {
		title += strings.Replace(EscHTML(site.h.Plural("%1$s Comment", "%1$s Comments", count, "comments title")), "%1$s",
			ctx("number_format_i18n", I(count)).String(), 1)
	}
	title += `</h2><!-- .comments-title -->`
	w(ctx("wp_kses_post", applyFilters("kadence_single_post_comments_title", S(title))).String())
	w(tag("the_comments_navigation"))
	TheComments()
	if !is("comments_open") {
		w("\t\t<p class=\"no-comments\">", EscHTML(__("Comments are closed.")), "</p>\n\t\t")
	}
	do("kadence_after_comments_list")
}

// searchTitle is the search results heading of page_header.php and archive-title/title.php.
func searchTitle() string {
	return strings.Replace(EscHTML(__("Search Results for: %s")), "%s", "<span>"+tag("get_search_query")+"</span>", 1)
}

func pageHeader() {
	open := "\t<header class=\"page-header\">\n\t\t<h1 class=\"page-title\">\n\t\t\t"
	end := "\t\t</h1>\n\t</header><!-- .page-header -->\n\t"
	switch {
	case is("is_404"):
		w(open, EscHTML(__("Oops! That page can&rsquo;t be found.")), end)
	case is("is_home") && !site.h.HavePosts():
		w(open, EscHTML(__("Nothing Found")), end)
	case is("is_home") && !is("is_front_page"):
		w(open, tag("single_post_title"), end)
	case is("is_search"):
		w(open, searchTitle(), end)
	case is("is_archive"):
		w("\t<header class=\"page-header\">\n\t\t", tag("the_archive_title", S(`<h1 class="page-title">`), S(`</h1>`)),
			tag("the_archive_description", S(`<div class="archive-description">`), S(`</div>`)), "\t</header><!-- .page-header -->\n\t")
	}
}
