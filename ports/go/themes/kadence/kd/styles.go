// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

// The styles component: Kadence\Styles\Component's front end.

func init() {
	action("wp_enqueue_scripts", 10, 0, func([]V) { enqueueStyles() })
	action("wp_head", 10, 0, func([]V) { preloadStyles() })
	filter("wp_resource_hints", 10, 2, func(a []V) V { return resourceHints(a[0], a[1]) })
	filter("kadence_dynamic_css", 10, 1, func(a []V) V { return S(dynamicCSS(a[0].String())) })
}

// cssPreload are the preload callbacks of the theme's stylesheets.
var cssPreload = map[string]func() bool{
	"kadence-header":  HasHeaderStyles,
	"kadence-content": HasContent,
	"kadence-comments": func() bool {
		return Truthy(applyFilters("kadence_theme_enable_comment_css", B(ShowComments())))
	},
	"kadence-sidebar": HasSidebar,
	"kadence-author-box": func() bool {
		return Truthy(applyFilters("kadence_theme_enable_author_box_css", B(is("is_single") && On("post_author_box"))))
	},
	"kadence-related-posts": relatedPosts,
	"kad-splide":            relatedPosts,
	"kadence-footer":        HasFooter,
}

// preload is a stylesheet's preload callback, false where it has none.
func preload(handle string) bool {
	fn := cssPreload[handle]
	return fn != nil && fn()
}

// cssFiles is get_css_files(): handle => file, global and media, after
// the kadence_css_files filter. The preload callbacks stay the theme's own,
// by handle: a filter cannot add one.
func cssFiles() V {
	return once("css_files", func() V {
		files := Map("kadence-global", Map("file", "global.min.css", "global", true),
			"kadence-rtl", Map("file", "rtl.min.css", "global", is("is_rtl")),
			"kadence-simplelightbox-css", Map("file", "simplelightbox.min.css", "global", On("lightbox")))
		for _, f := range [][2]string{{"kadence-header", "header.min.css"}, {"kadence-content", "content.min.css"},
			{"kadence-comments", "comments.min.css"}, {"kadence-sidebar", "sidebar.min.css"},
			{"kadence-author-box", "author-box.min.css"}, {"kadence-related-posts", "related-posts.min.css"},
			{"kad-splide", "kadence-splide.min.css"},
			// WooCommerce and Heroic Knowledge Base are integrations this port leaves out.
			{"kadence-woocommerce", "woocommerce.min.css"}, {"kadence-account-woocommerce", "woocommerce-account.min.css"},
			{"kadence-heroic", "heroic-knowledge-base.min.css"}, {"kadence-footer", "footer.min.css"}} {
			files.Set(f[0], Map("file", f[1], "global", false))
		}
		files = applyFilters("kadence_css_files", files)
		out := NewArray()
		for i, handle := range keysOf(files) {
			data := files.A.Vals[i]
			if data.K == Str {
				data = Map("file", data)
			}
			if !Empty(data.Get("file")) {
				out.Set(handle, Merge(Map("global", false, "media", "all"), data))
			}
		}
		return out
	})
}

func relatedPosts() bool { return is("is_single") && On("post_related") }

// preloadingStyles is preloading_styles_enabled(); AMP is left out.
func preloadingStyles() bool {
	return Truthy(applyFilters("kadence_preloading_styles_enabled", Option("enable_preload")))
}

// enqueueStyles is action_enqueue_styles(): the stylesheets, from the
// package's public/assets/css, and the dynamic CSS after kadence-global.
// Their precache data, for service workers, is left out.
func enqueueStyles() {
	preloading := preloadingStyles()
	files := cssFiles()
	for i, handle := range keysOf(files) {
		data := files.A.Vals[i]
		failed("register", site.h.Register(Asset{Handle: handle, Src: "assets/css/" + data.Get("file").String(), Version: Version,
			Placement: data.Get("media").String()}))
		if Truthy(data.Get("global")) || !preloading && preload(handle) {
			failed("enqueue", site.h.Enqueue(false, handle))
		}
	}
	css := applyFilters("kadence_dynamic_css", S("")).String()
	failed("add_inline", site.h.AddInline(false, "kadence-global", strings.Trim(css, " \t\n\r\x00\x0b"), false))
}

// preloadStyles is action_preload_styles() on wp_head.
func preloadStyles() {
	if !preloadingStyles() {
		return
	}
	files := cssFiles()
	for i, handle := range keysOf(files) {
		if !preload(handle) {
			continue
		}
		uri := get("get_template_directory_uri").String() + "/assets/css/" + files.A.Vals[i].Get("file").String() + "?ver=" + Version
		w(`<link rel="preload" id="`+EscHTML(handle)+`-preload" href="`+tag("esc_url", S(uri))+`" as="style">`, "\n")
	}
}

// printStyles is kadence()->print_styles( ...$handles ): the link tags of
// stylesheets that are not global, where preloading styles is on.
func printStyles(handles ...string) {
	if !preloadingStyles() {
		return
	}
	files := cssFiles()
	valid := NewArray()
	for _, h := range handles {
		if f := files.Get(h); f.IsArray() && !Truthy(f.Get("global")) {
			valid.Push(S(h))
		}
	}
	if !Empty(valid) {
		w(tag("wp_print_styles", valid))
	}
}

// resourceHints is filter_resource_hints(): a preconnect to Google's fonts
// while a kadence-fonts stylesheet is queued.
func resourceHints(urls, relation V) V {
	if relation.Is("preconnect") && is("wp_style_is", S("kadence-fonts"), S("queue")) {
		urls = urls.Copy()
		urls.Push(Map("href", "https://fonts.gstatic.com", "0", "crossorigin"))
	}
	return urls
}

// dynamicCSS is dynamic_css(): the base, header, footer and page CSS.
func dynamicCSS(css string) string {
	if out := baseCSS(); out != "" {
		css += "\n/* Kadence Base CSS */\n" + out
	}
	if HasHeaderStyles() {
		if out := headerCSS(); out != "" {
			css += "\n/* Kadence Header CSS */\n" + out
		}
	}
	if HasFooter() {
		if out := footerCSS(); out != "" {
			css += "\n/* Kadence Footer CSS */\n" + out
		}
	}
	if out := pageCSS(); out != "" {
		css += "\n/* Kadence Dynamic CSS */\n" + out
	}
	return css
}

// queries are the media queries by device, and alignwide and alignwide_narrow where the base CSS adds them.
type queries map[string]V

func mediaQueries() queries {
	return queries{
		"mobile":  applyFilters("kadence_mobile_media_query", S("(max-width: 767px)")),
		"tablet":  applyFilters("kadence_tablet_media_query", S("(max-width: 1024px)")),
		"desktop": applyFilters("kadence_desktop_media_query", S("(min-width: 1025px)")),
	}
}

// wideWidths are the kadence_align_wide_array and kadence_narrow_width_align_wide_array widths.
func wideWidths() (wide, narrow V) {
	wide = applyFilters("kadence_align_wide_array", Map("px", "230", "em", "10", "rem", "10", "vw", "10"))
	narrow = applyFilters("kadence_narrow_width_align_wide_array", Map("px", "260", "em", "10", "rem", "10", "vw", "10"))
	return wide, narrow
}

// each runs fn inside the tablet query, then the mobile one.
func (c *CSS) each(q queries, fn func(device string)) {
	for _, d := range []string{"tablet", "mobile"} {
		c.startMedia(q[d])
		fn(d)
		c.stop()
	}
}

// fontAt is a font option's size, line height and, with spacing, letter spacing on a device.
func (c *CSS) fontAt(key, device string, spacing bool) {
	f := Option(key)
	c.prop("font-size", renderFontSize(f, device))
	c.prop("line-height", fontHeight(f, device))
	if spacing {
		c.prop("letter-spacing", renderFontSpacing(f, device))
	}
}

// fontEach is fontAt for selector on the tablet and the mobile.
func (c *CSS) fontEach(q queries, selector, key string, spacing bool) {
	c.each(q, func(d string) {
		c.sel(selector)
		c.fontAt(key, d, spacing)
	})
}

// bgEach is the desktop, tablet and mobile backgrounds of a responsive background option.
func (c *CSS) bgEach(q queries, selector, key string) {
	c.sel(selector)
	c.bg(SubOption(key, "desktop"))
	c.each(q, func(d string) {
		c.sel(selector)
		c.bg(SubOption(key, d))
	})
}

// colors is color, and hover where it is not "", of a colors option on two selectors.
func (c *CSS) colors(property, key, selector, hover string) {
	c.sel(selector)
	c.prop(property, renderColor(SubOption(key, "color")))
	c.sel(hover)
	c.prop(property, renderColor(SubOption(key, "hover")))
}

// searchForValue is search_for_value(): a value anywhere in nested arrays.
func searchForValue(value string, a V) bool {
	for _, item := range a.Values() {
		if item.IsArray() && searchForValue(value, item) || item.Is(value) {
			return true
		}
	}
	return false
}

// pageCSS is generate_dynamic_css(): the featured image behind the title
// above the content. Its WooCommerce branches are left out.
func pageCSS() string {
	c := &CSS{}
	if !is("is_singular") || !ShowHeroTitle() || !is("has_post_thumbnail") {
		return c.out()
	}
	postType := get("get_post_type").String()
	if !On(postType + "_title_featured_image") {
		return c.out()
	}
	// wp_get_attachment_image_src( get_post_thumbnail_id(), 'full' )[0].
	image := get("get_the_post_thumbnail_url", none, S("full"))
	if !Truthy(image) {
		return c.out()
	}
	c.sel(".content-title-style-above ." + postType + "-hero-section .entry-hero-container-inner")
	c.prop("background-image", image)
	bg := SubOption(postType+"_title_background", "desktop")
	if !Truthy(bg) || !bg.Isset("image") {
		c.p("background-repeat", "no-repeat")
		c.p("background-position", "center center")
		c.p("background-size", "cover")
		c.p("background-attachment", "scroll")
		return c.out()
	}
	img := bg.Get("image")
	position := S("center")
	pos := img.Get("position")
	if x, y := pos.Get("x"), pos.Get("y"); pos.IsArray() && Truthy(x) && Truthy(y) {
		position = S(F(num(x)*100).String() + "% " + F(num(y)*100).String() + "%")
	}
	c.prop("background-repeat", nonEmpty(img, "repeat", S("no-repeat")))
	c.prop("background-position", position)
	c.prop("background-size", nonEmpty(img, "size", S("cover")))
	c.prop("background-attachment", nonEmpty(img, "attachment", S("scroll")))
	return c.out()
}
