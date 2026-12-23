// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import (
	"strings"
	"time"
)

// svg is inspiro_get_theme_svg( $name ): the icon as wp_kses() leaves it,
// recorded from PHP, with the filters of Inspiro_SVG_Icons::get_svg() applied.
func svg(name string) string {
	recorded := once("icons", func() V {
		v, _ := DecodeJSON(iconsJSON)
		return v
	})
	icons := applyFilters("inspiro_svg_icons_ui", recorded)
	color := applyFilters("inspiro_svg_icon_color", S(""), S(name), S("ui"))
	if !icons.Exists(name) {
		return ""
	}
	if color.Is("") && Same(icons.Get(name), recorded.Get(name)) {
		printed := once("printed_icons", func() V {
			v, _ := DecodeJSON(printedIconsJSON)
			return v
		})
		return printed.Get(name).String()
	}
	return keptSVG(name, icons.Get(name).String(), color.String())
}

// keptSVG is Inspiro_SVG_Icons::get_svg() of an icon not recorded, through the host's wp_kses().
func keptSVG(name, icon, color string) string {
	icon = strings.TrimSpace(icon)
	if strings.HasPrefix(icon, "<svg ") {
		icon = `<svg class="svg-icon svg-icon-` + EscHTML(name) + `" aria-hidden="true" role="img" focusable="false" ` + icon[len("<svg "):]
	}
	icon = strings.ReplaceAll(icon, "#1A1A1B", color)
	icon = strings.ReplaceAll(icon, "#", "%23")
	var b strings.Builder
	space := false
	for _, r := range icon {
		if r == '\n' || r == '\t' {
			space = true
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteRune(r)
	}
	if space {
		b.WriteByte(' ')
	}
	icon = collapseTags(b.String())
	allowed := `{"svg":{"class":true,"xmlns":true,"width":true,"height":true,"viewbox":true,"aria-hidden":true,"role":true,"focusable":true},` +
		`"path":{"fill":true,"fill-rule":true,"d":true,"transform":true},"polygon":{"fill":true,"fill-rule":true,"points":true,"transform":true,"focusable":true}}`
	return ctx("wp_kses", S(icon), S(allowed)).String()
}

// collapseTags is preg_replace( '/>\s*</', '><', $svg ).
func collapseTags(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		b.WriteByte(s[i])
		if s[i] != '>' {
			continue
		}
		j := i + 1
		for j < len(s) && strings.IndexByte(" \t\n\r\f\v", s[j]) >= 0 {
			j++
		}
		if j < len(s) && s[j] == '<' {
			i = j - 1
		}
	}
	return b.String()
}

// customLogo is inspiro_custom_logo().
func customLogo() {
	if is("has_custom_logo") {
		echo("the_custom_logo")
	} else {
		w(`<a href="`, escURLValue(get("home_url").String()), `" title="`, EscHTML(get("get_bloginfo", S("description")).String()),
			`" class="custom-logo-text">`, EscHTML(Mod("custom_logo_text").String()), `</a>`)
	}
	if On("show_tagline") {
		if tagline := get("get_bloginfo", S("description"), S("display")); Truthy(tagline) {
			w(`<p class="header-tagline">`, EscHTML(tagline.String()), `</p>`)
		}
	}
}

// readMoreLink is inspiro_get_read_more_link().
func readMoreLink() string {
	return `<p class="link-more"><a href="` + escURLValue(get("get_permalink").String()) + `" class="more-link">` +
		sprintf(__(`Read more<span class="screen-reader-text"> "%s"</span>`), get("get_the_title").String()) + `</a></p>`
}

// categorized is inspiro_categorized_blog(), counted on each request instead of kept in a transient.
func categorized() bool {
	count := once("categories", func() V {
		ids := ctx("get_terms", Map("taxonomy", S("category"), "hide_empty", I(1), "number", I(2), "fields", S("ids")))
		return I(int64(ids.Len()))
	})
	return is("is_preview") || count.Int() > 1
}

// metaKses are the tags and attributes inspiro_entry_meta() lets through wp_kses().
const metaKses = `{"a":{"href":[],"title":[],"class":[]},"time":{"datetime":[],"class":[]},"span":{"class":[]}}`

func authorLink() string {
	return `<span class="entry-author">` + __("by") + ` <a class="url fn n" href="` +
		escURLValue(get("get_author_posts_url", get("get_the_author_meta", S("ID"))).String()) + `">` + get("get_the_author").String() + `</a></span>`
}

// timeLink is inspiro_time_link(): the post's dates as the host answers them.
func timeLink() string {
	format := `<time class="entry-date published updated" datetime="%1$s">%2$s</time>`
	if get("get_the_time", S("U")).String() != get("get_the_modified_time", S("U")).String() {
		format = `<time class="entry-date published" datetime="%1$s">%2$s</time><time class="updated" datetime="%3$s">%4$s</time>`
	}
	text := sprintf(format, get("get_the_date", S(dateW3C)).String(), get("get_the_date").String(),
		get("get_the_modified_date", S(dateW3C)).String(), get("get_the_modified_date").String())
	return sprintf(__(`<span class="screen-reader-text">Posted on</span> %s`), text)
}

// dateW3C is PHP's DATE_W3C.
const dateW3C = `Y-m-d\TH:i:sP`

func categoryLinks(format string) string {
	list := get("get_the_category_list", S(__(", "))).String()
	if categorized() && list != "" {
		return sprintf(format, list)
	}
	return ""
}

// singleEntryMeta is inspiro_single_entry_meta().
func singleEntryMeta() {
	cats := categoryLinks(`<span class="entry-categories cat-links">` + __("in") + ` %s</span>`)
	date := `<span class="entry-date">` + __("on") + ` ` + timeLink() + `</span>`
	w(ctx("wp_kses", S(authorLink()+cats+date), S(metaKses)).String())
}

// entryMeta is inspiro_entry_meta().
func entryMeta() {
	cats := categoryLinks(`<span class="entry-categories cat-links">%s</span>`)
	date := `<span class="entry-date">` + timeLink() + `</span>`
	w(ctx("wp_kses", S(authorLink()+cats+date), S(metaKses)).String())
	w(`<span class="entry-comments">`)
	echo("comments_popup_link", S(__("No Comments")), S(__("One Comment")), S(__("% Comments")), S(""), S(__("Comments are Disabled")))
	w(`</span>`)
	editLink()
}

// editLink is inspiro_edit_link().
func editLink() {
	echo("edit_post_link", S(sprintf(__(`Edit<span class="screen-reader-text"> "%s"</span>`), get("get_the_title").String())),
		S(`<span class="edit-link">`), S(`</span>`))
}

// entryFooter is inspiro_entry_footer().
func entryFooter() {
	w(`<footer class="entry-footer">`)
	if get("get_post_type").Is("post") {
		echo("the_tags", S(`<div class="tags-links"><span class="section-title">`+__("Tags")+`</span>`), S(`<span class="separator">,</span>`), S(`</div>`))
		bio := ""
		if On("display_author_bio") {
			bio = strings.TrimSpace(get("get_the_author_meta", S("description")).String())
		}
		if bio != "" {
			bio = `<p class="post-author__bio">` + ctx("wp_kses_post", S(bio)).String() + `</p>`
		}
		w(`<div class="post-author"><span class="section-title">`, EscHTML(__("Post author")), `</span>`,
			tag("get_avatar", get("get_the_author_meta", S("ID")), I(65)), `<span>`, EscHTML(__("Written by")), `</span>`,
			ctx("wp_kses_post", S(tag("get_the_author_posts_link"))).String(), bio, `</div>`)
	}
	w(`</footer> <!-- .entry-footer -->`)
}

// footerClasses is inspiro_get_footer_class( ” ).
func footerClasses() V {
	classes := List("site-footer")
	columns := Mod("footer-widget-areas")
	if columns.Num().Float() > 0 {
		has := false
		for i := int64(0); i <= columns.Int(); i++ {
			if has {
				classes.Push(S("has-footer-widgets"))
				break
			}
			has = is("is_active_sidebar", S("footer_"+itoa(i)))
		}
	}
	classes = applyFilters("inspiro_footer_class", classes, NewArray())
	out := NewArray()
	seen := map[string]bool{}
	for i, v := range classes.Values() {
		if !seen[v.String()] {
			seen[v.String()] = true
			out.Set(classes.A.Keys[i], v)
		}
	}
	return out
}

func footerClass() {
	parts := make([]string, 0)
	for _, v := range footerClasses().Values() {
		parts = append(parts, v.String())
	}
	w(`class="`, EscHTML(strings.Join(parts, " ")), `"`)
}

// copyrightText is get_footer_copyright_text().
func copyrightText(text string) string {
	year := yearOf(site.h.Time())
	return strings.NewReplacer("{copyright}", "&copy;", "{current-year}", year, "{site-title}", get("get_bloginfo", S("name")).String()).Replace(text)
}

// yearOf is date( 'Y', $t ) in UTC.
func yearOf(t int64) string { return time.Unix(t, 0).UTC().Format("2006") }

func copyrightSetting() string {
	return themeMod("footer_copyright_text_setting", S(__("Copyright {copyright} {current-year} {site-title}"))).String()
}

// postFormat is get_post_format() of the current post: the slug after "post-format-".
func postFormat() string {
	terms := ctx("get_the_terms", get("get_the_ID"), S("post_format"))
	if terms.K != Arr || terms.Len() == 0 {
		return ""
	}
	slug := terms.Values()[0].Get("slug").String()
	return strings.TrimPrefix(slug, "post-format-")
}

// gridClasses is inspiro_get_post_grid_classes().
func gridClasses() string {
	columns := Mod("blog_grid_columns")
	if columns.K == Arr || (columns.String() != "2" && columns.String() != "3") {
		return "post-grid post-grid-columns-2"
	}
	return "post-grid post-grid-columns-" + columns.String()
}
