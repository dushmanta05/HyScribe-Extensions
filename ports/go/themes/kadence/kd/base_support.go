// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strings"

// The base_support component without its admin notices, plugin installs,
// the Kadence Blocks header and the script tag attributes WooCommerce's
// scripts ask for; then the editor's supports, clean_frontend and
// third_party, as components.php orders them.

func init() {
	action("after_setup_theme", 10, 1, func([]V) { essentialSupport() })
	action("wp_head", 10, 1, func([]V) {
		if is("is_singular") && is("pings_open") {
			w(`<link rel="pingback" href="`, tag("esc_url", get("get_bloginfo", S("pingback_url"))), `">`)
		}
	})
	action("wp_head", 2, 1, func([]V) { w("\t\t\t<script>document.documentElement.classList.remove( 'no-js' );</script>\n\t\t\t") })
	action("wp_footer", 2, 1, func([]V) {
		w("\t\t\t<script>document.documentElement.style.setProperty('--scrollbar-offset', window.innerWidth - document.documentElement.clientWidth + 'px' );</script>\n\t\t\t")
	})
	filter("body_class", 10, 1, func(args []V) V {
		if !On("microdata") || !Truthy(applyFilters("kadence_microdata", B(true), S("body-class"))) || is("is_singular") {
			return args[0]
		}
		c := args[0].Copy()
		c.Push(S("hfeed"))
		return c
	})
	filter("embed_defaults", 10, 1, func(args []V) V {
		d := args[0].Copy()
		d.Set("width", I(720))
		return d
	})
	filter("body_class", 10, 1, func(args []V) V { return linkStyleClasses(args[0]) })
	filter("get_search_form", 99, 1, func(args []V) V { return addSearchIcon(args[0]) })
	filter("embed_oembed_html", 90, 4, func(args []V) V { return classicEmbedWrap(args) })
	filter("excerpt_length", 10, 1, func(args []V) V { return excerptLength(args[0]) })
	filter("the_author_description", 10, 1, func(args []V) V { return ctx("wpautop", args[0]) })
	action("admin_init", 10, 1, func([]V) { setThemeInitialVersion() })
	// action_essential_theme_support() adds these when post_comments_date is off.
	filter("get_comment_date", 20, 3, func(args []V) V { return commentDate(args[0]) })
	filter("get_comment_time", 20, 5, func(args []V) V { return commentDate(args[0]) })

	action("after_setup_theme", 10, 1, func([]V) {
		for _, f := range []string{"post-thumbnails", "editor-styles", "align-wide", "custom-spacing"} {
			addSupport(f)
		}
		if Truthy(applyFilters("kadence-theme-block-templates-support", B(true))) {
			addSupport("block-templates")
		}
	})

	filter("excerpt_more", 10, 1, func(args []V) V {
		if is("is_admin") {
			return args[0]
		}
		return S("...")
	})
}

func addSupport(feature string, args ...V) {
	failed("add_theme_support", site.h.AddSupport(feature, args...))
}

// essentialSupport is action_essential_theme_support(): the content width and the theme's supports.
func essentialSupport() {
	size := SubOption("content_width", "size")
	width := size.Int()
	if unit := SubOption("content_width", "unit"); unit.Is("em") || unit.Is("rem") {
		width = F(size.Float() * 17).Int()
	}
	failed("content_width", site.h.SetContentWidth(uint32(width)))
	addSupport("automatic-feed-links")
	addSupport("title-tag")
	addSupport("html5", List("search-form", "comment-form", "comment-list", "gallery", "caption", "script", "style"))
	for _, f := range []string{"custom-units", "custom-line-height", "customize-selective-refresh-widgets", "responsive-embeds"} {
		addSupport(f)
	}
}

func commentDate(date V) V {
	if On("post_comments_date") || is("is_admin") {
		return date
	}
	return S("")
}

func linkStyleClasses(classes V) V {
	c := classes.Copy()
	if !On("enable_scroll_to_id") {
		c.Push(S("no-anchor-scroll"))
	}
	if On("enable_footer_on_bottom") {
		c.Push(S("footer-on-bottom"))
	}
	if On("enable_popup_body_animate") {
		c.Push(S("animate-body-popup"))
	}
	if !Same(Option("header_social_brand"), S("")) || !Same(Option("header_mobile_social_brand"), S("")) || !Same(Option("footer_social_brand"), S("")) {
		c.Push(S("social-brand-colors"))
	}
	c.Push(S("hide-focus-outline"))
	c.Push(S("link-style-" + SubOption("link_color", "style").String()))
	return c
}

func addSearchIcon(markup V) V {
	return S(strings.ReplaceAll(markup.String(), "</form>", `<div class="kadence-search-icon-wrap">`+GetIcon("search", "", false, false)+`</div></form>`))
}

func excerptLength(length V) V {
	if is("is_admin") {
		return length
	}
	key := postType() + "_archive_element_excerpt"
	switch {
	case is("is_search"):
		key = "search_archive_element_excerpt"
	case postType() == "post":
		key = "post_archive_element_excerpt"
	}
	if words := SubOption(key, "words"); Truthy(words) {
		return I(words.Int())
	}
	return length
}

// embedPattern is one of classic_embed_wrap()'s patterns, matched case
// blind anywhere in the URL as preg_match() does: a scheme, an optional
// subdomain (any run ending in a dot when anySub), then body, where '?'
// stands for PCRE's '.'.
type embedPattern struct {
	schemes, subs []string
	anySub        bool
	body          string
}

var (
	embedHTTP, embedHTTPS, embedEither = []string{"http://"}, []string{"https://"}, []string{"http://", "https://"}
	embedMWWW, embedWWW, embedBare     = []string{"", "m.", "www."}, []string{"", "www."}, []string{""}
)

// embedPatterns are classic_embed_wrap()'s video providers.
var embedPatterns = []embedPattern{
	{embedHTTP, embedMWWW, false, "youtube.com/watch"}, {embedHTTPS, embedMWWW, false, "youtube.com/watch"},
	{embedHTTP, embedMWWW, false, "youtube.com/playlist"}, {embedHTTPS, embedMWWW, false, "youtube.com/playlist"},
	{embedHTTP, embedBare, false, "youtu.be/"}, {embedHTTPS, embedBare, false, "youtu.be/"},
	{embedEither, embedBare, true, "vimeo.com/"}, {embedEither, embedWWW, false, "dailymotion.com/"}, {embedEither, embedBare, false, "dai?ly"},
	{embedEither, embedWWW, false, "hulu.com/watch/"}, {embedEither, embedBare, false, "wordpress?tv/"}, {embedEither, embedWWW, false, "funnyordie.com/videos/"},
	{embedEither, embedBare, false, "vine?co/v/"}, {embedEither, embedWWW, false, "collegehumor.com/video/"}, {embedEither, []string{"", "www.", "embed."}, false, "ted.com/talks/"},
}

// at is whether body matches at the start of s.
func (p embedPattern) at(s string) bool {
	if len(s) < len(p.body) {
		return false
	}
	for i := 0; i < len(p.body); i++ {
		if p.body[i] != s[i] && (p.body[i] != '?' || s[i] == '\n') {
			return false
		}
	}
	return true
}

func (p embedPattern) match(u string) bool {
	for i := range u {
		for _, scheme := range p.schemes {
			rest, ok := strings.CutPrefix(u[i:], scheme)
			if !ok {
				continue
			}
			for _, sub := range p.subs {
				if strings.HasPrefix(rest, sub) && p.at(rest[len(sub):]) {
					return true
				}
			}
			for j := 1; p.anySub && j < len(rest) && rest[j-1] != '\n'; j++ {
				if rest[j] == '.' && p.at(rest[j+1:]) {
					return true
				}
			}
		}
	}
	return false
}

// classicEmbedWrap is classic_embed_wrap(): the video embeds of classic
// content wrapped. kadence_maybe_wrap_embed_patterns is not applied: its
// value is a list of PCRE patterns, which this port does not run.
func classicEmbedWrap(args []V) V {
	cache, url := args[0], ""
	if len(args) > 1 {
		url = args[1].String()
	}
	if !is("doing_filter", S("the_content")) || is("has_blocks") || Empty(cache) || url == "" {
		return cache
	}
	lower := strings.ToLower(url)
	for _, p := range embedPatterns {
		if p.match(lower) {
			return S(`<div class="entry-content-asset videofit">` + cache.String() + `</div>`)
		}
	}
	return cache
}

// setThemeInitialVersion is set_theme_initial_version(): set_theme_mod() of
// the version the site started on, when none is kept.
func setThemeInitialVersion() {
	current := themeMod("initial_version")
	if current.IsNull() {
		current = B(false)
	}
	if Truthy(applyFilters("theme_mod_initial_version", current)) {
		return
	}
	mods, _ := option(ModsOption)
	if !mods.IsArray() {
		mods = NewArray()
	} else {
		mods = mods.Copy()
	}
	old := mods.Get("initial_version")
	if old.IsNull() {
		old = B(false)
	}
	mods.Set("initial_version", applyFilters("pre_set_theme_mod_initial_version", S(Version), old))
	failed("update_option", site.h.UpdateOption(ModsOption, mods))
	site.mods = mods
}
