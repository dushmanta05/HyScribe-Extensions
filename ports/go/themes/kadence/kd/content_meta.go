// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

// The three meta templates, template-parts/content/entry_loop_meta.php,
// template-parts/title/meta.php and template-parts/content/entry_meta.php,
// which differ in a few lines.

type metaKind uint8

const (
	loopMeta metaKind = iota
	titleMeta
	entryMeta
)

// loopMetaDefaults are entry_loop_meta.php's $defaults.
func loopMetaDefaults() V {
	return Map("id", "meta", "enabled", false, "divider", "dot", "author", true, "authorLink", true, "authorImage", true,
		"authorImageSize", 25, "authorEnableLabel", true, "authorLabel", "", "date", true, "dateTime", false,
		"dateEnableLabel", false, "dateLabel", "", "dateUpdated", false, "dateUpdatedTime", false,
		"dateUpdatedDifferent", false, "dateUpdatedEnableLabel", false, "dateUpdatedLabel", "", "categories", false,
		"categoriesEnableLabel", false, "categoriesLabel", "", "comments", false, "commentsCondition", false)
}

// timeTag is a date's <time> markup with its arguments put in.
func timeTag(format string, args ...string) string {
	r := make([]string, 0, 2*len(args))
	for i, a := range args {
		r = append(r, "%"+string(rune('1'+i))+"$s", a)
	}
	return strings.NewReplacer(r...).Replace(format)
}

func meta(kind metaKind) {
	var elements V
	if kind == loopMeta {
		defaults := loopMetaDefaults()
		elements = Option(searchOrType()+"_archive_element_meta", defaults)
		if elements.IsArray() && elements.Isset("enabled") && Same(elements.Get("enabled"), B(false)) {
			return
		}
	} else {
		elements = Option(postType() + "_title_element_meta")
	}
	var items []string
	labels := map[string]string{}
	divider := "dot"
	authorImage, authorLink, imageSize := false, true, int64(25)
	on := func(k string) bool { return Truthy(elements.Get(k)) }
	label := func(name, on, text, fallback string) {
		if Truthy(elements.Get(on)) {
			labels[name] = orValue(elements.Get(text), __(fallback))
		}
	}
	if elements.IsArray() {
		if kind == loopMeta {
			elements = ParseArgs(elements, loopMetaDefaults())
		}
		if on("divider") {
			divider = elements.Get("divider").String()
		}
		if on("author") {
			items = append(items, "author")
			label("author", "authorEnableLabel", "authorLabel", "By")
			authorImage = on("authorImage")
			if elements.Isset("authorLink") && !on("authorLink") {
				authorLink = false
			}
			if on("authorImageSize") {
				imageSize = absint(elements.Get("authorImageSize"))
			}
		}
		if on("date") {
			if on("dateTime") {
				items = append(items, "dateTime")
			} else {
				items = append(items, "date")
			}
			label("date", "dateEnableLabel", "dateLabel", "Posted on")
		}
		if on("dateUpdated") {
			if on("dateUpdatedTime") {
				items = append(items, "dateUpdatedTime")
			} else {
				items = append(items, "dateUpdated")
			}
			label("dateUpdated", "dateUpdatedEnableLabel", "dateUpdatedLabel", "Updated on")
		}
		if on("categories") {
			items = append(items, "categories")
			label("categories", "categoriesEnableLabel", "categoriesLabel", "Posted in")
		}
		if on("comments") {
			items = append(items, "comments")
		}
	}
	if len(items) == 0 {
		return
	}
	hook := "entry_meta"
	if kind == loopMeta {
		hook = "loop_entry_meta"
	}
	icon := func(name string) {
		if divider == "customicon" {
			w(GetIcon(name, "", false, false))
		}
	}
	metaLabel := func(name string) {
		if l, ok := labels[name]; ok {
			w(`<span class="meta-label">`, EscHTML(l), `</span>`)
		}
	}
	// span prints a time item: its icon, label and markup, as the template's PHP block does.
	span := func(class, name, html string) {
		w("\t\t\t\t\t<span class=\"", class, "\">\n\t\t\t\t\t\t")
		icon("hoursAlt")
		metaLabel(name)
		w(html, "\t\t\t\t\t</span>\n\t\t\t\t\t")
	}
	date := func(args ...V) string { return tag("get_the_date", args...) }
	modified := func(args ...V) string { return tag("get_the_modified_date", args...) }
	c := S("c")
	w("<div class=\"entry-meta entry-meta-divider-", EscHTML(divider), "\">\n\t")
	do("kadence_before_" + hook)
	for _, item := range items {
		switch item {
		case "author":
			w(authorMeta(kind, authorLink, authorImage, imageSize, labels))
		case "date":
			t := `<time class="entry-date published updated" datetime="%1$s" itemprop="dateModified">%2$s</time>`
			if !Same(get("get_the_time", S("U")), get("get_the_modified_time", S("U"))) {
				t = `<time class="entry-date published" datetime="%1$s" itemprop="datePublished">%2$s</time><time class="updated" datetime="%3$s" itemprop="dateModified">%4$s</time>`
			}
			span("posted-on", "date", timeTag(t, EscHTML(date(c)), EscHTML(date()), EscHTML(modified(c)), EscHTML(modified())))
		case "dateTime":
			t := `<time class="entry-date published updated" datetime="%1$s" itemprop="dateModified">%2$s %3$s</time>`
			if !Same(get("get_the_time", S("U")), get("get_the_modified_time", S("U"))) {
				t = `<time class="entry-date published" datetime="%1$s" itemprop="datePublished">%2$s %3$s</time><time class="updated" datetime="%4$s" itemprop="dateModified">%5$s %6$s</time>`
			}
			span("posted-on", "date", timeTag(t, EscHTML(date(c)), EscHTML(date()), EscHTML(tag("get_the_time")),
				EscHTML(modified(c)), EscHTML(modified()), EscHTML(tag("get_the_modified_time"))))
		case "dateUpdated":
			if on("dateUpdatedDifferent") && Same(get("get_the_date"), get("get_the_modified_date")) {
				continue
			}
			span("updated-on", "dateUpdated", timeTag(`<time class="entry-date published updated" datetime="%1$s" itemprop="dateModified">%2$s</time>`,
				EscHTML(modified(c)), EscHTML(modified())))
		case "dateUpdatedTime":
			published := get("get_the_time", S("U")).Int() + 60*5
			if on("dateUpdatedDifferent") && published > get("get_the_modified_time", S("U")).Int() {
				continue
			}
			span("updated-on", "dateUpdated", timeTag(`<time class="entry-date published updated" datetime="%1$s" itemprop="dateModified">%2$s %3$s</time>`,
				EscHTML(modified(c)), EscHTML(modified()), EscHTML(tag("get_the_modified_time"))))
		case "categories":
			if kind == titleMeta && postType() != "post" || kind != titleMeta && !is("has_term", S(""), S("category")) {
				continue
			}
			sep := x(", ", "list item separator")
			w("\t\t\t\t\t<span class=\"category-links\">\n\t\t\t\t\t\t")
			icon("folder")
			metaLabel("categories")
			w(`<span class="category-link-items">`, tag("get_the_category_list", S(EscHTML(sep)), S(""), get("get_the_ID")), `</span>`)
			w("\t\t\t\t\t</span>\n\t\t\t\t\t")
		case "comments":
			number := get("get_comments_number")
			if on("commentsCondition") && Loose(I(0), number) || kind == titleMeta && !ShowComments() {
				continue
			}
			w(`<div class="meta-comments">`)
			icon("commentsAlt")
			href := "#comments"
			if kind == loopMeta {
				href = tag("esc_url", S(tag("get_the_permalink"))) + "#comments"
			}
			w(`<a class="meta-comments-link anchor-scroll" href="`, href, `">`)
			word := "Comments"
			if number.Is("1") {
				word = "Comment"
			}
			w(EscHTML(number.String()), " ", EscHTML(__(word)), `</a>`, `</div>`)
		}
	}
	do("kadence_after_" + hook)
	w("</div><!-- .entry-meta -->\n")
}

// absint is absint().
func absint(v V) int64 {
	n := v.Int()
	if n < 0 {
		return -n
	}
	return n
}

// authorMeta is the author item of the meta templates.
func authorMeta(kind metaKind, link, image bool, size int64, labels map[string]string) string {
	if !is("post_type_supports", S(postType()), S("author")) {
		return ""
	}
	id := get("get_post_field", S("post_author"))
	name := EscHTML(tag("get_the_author_meta", S("display_name"), id))
	profile := Truthy(get("get_the_author_meta", S("url"))) && Truthy(applyFilters("kadence_author_use_profile_link", B(true)))
	href := tag("esc_url", S(tag("get_author_posts_url", id)))
	if profile {
		href = tag("esc_url", S(tag("get_the_author_meta", S("url"), id)))
	}
	author := `<span class="author vcard"><a class="url fn n" href="` + href + `">` + name + `</a></span>`
	if !link {
		author = `<span class="author vcard"><span class="fn n">` + name + `</span></span>`
	}
	out := `<span class="posted-by">`
	if image {
		n := I(size)
		out += `<span class="author-avatar"`
		if size != 0 && size != 25 {
			out += ` style="width:` + n.String() + `px; height:` + n.String() + `px;"`
		}
		out += `>`
		double := I(2 * size)
		switch {
		case !link && kind == entryMeta:
			out += `<span class="author-image">` + tag("get_avatar", id, double) + `</span>`
		case !link:
			out += `<span class="author-image">` + tag("get_avatar", id, n) + `</span>`
		default:
			avatar := n
			if profile || kind == entryMeta {
				avatar = double
			}
			out += `<a class="author-image" href="` + href + `" aria-label="` + EscHTML(__("Author image")) + `">` + tag("get_avatar", id, avatar) + `</a>`
		}
		out += `<span class="image-size-ratio"></span></span>`
	}
	if l, ok := labels["author"]; ok {
		out += `<span class="meta-label">` + EscHTML(l) + `</span>`
	}
	return applyFilters("kadence_author_meta_output", S(out+author+`</span>`)).String()
}
