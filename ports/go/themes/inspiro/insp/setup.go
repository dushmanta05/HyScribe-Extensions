// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import "strings"

// The theme's callbacks in the order its files add them, so that two of
// the same hook and priority run as in PHP.
func init() {
	action("after_setup_theme", 10, 0, func([]V) { themeSetup() })
	action("after_setup_theme", 10, 0, func([]V) { customHeaderSetup() })
	action("widgets_init", 10, 0, func([]V) { widgetsInit() })
	action("template_redirect", 0, 0, func([]V) { themeContentWidth() })
	filter("theme_mod_display_content", 10, 1, func(a []V) V { return normalizeDisplayContent(a[0]) })
	filter("excerpt_more", 10, 1, func([]V) V { return S(" &hellip; " + readMoreLink()) })
	filter("get_header_image_tag", 10, 3, headerImageTag)
	filter("wp_get_attachment_image_attributes", 10, 1, thumbnailSizes)
	filter("widget_tag_cloud_args", 10, 1, tagCloudArgs)
	action("wp_body_open", 10, 0, func([]V) { sidebar() })
	filter("wp_theme_json_data_theme", 10, 1, func(a []V) V { return themeJSONSecondary(a[0]) })
	filter("body_class", 10, 1, func(a []V) V { return hideTitleClass(a[0]) })
	action("wp_head", 0, 0, func([]V) {
		w("<script>(function(html){html.className = html.className.replace(/\\bno-js\\b/,'js')})(document.documentElement);</script>\n")
	})
	action("wp_head", 10, 0, func([]V) {
		if pingback() {
			w("<link rel=\"pingback\" href=\"", escURLValue(get("get_bloginfo", S("pingback_url")).String()), "\">\n")
		}
	})
	action("wp_head", 10, 0, func([]V) { colorsCSSWrap() })
	action("wp_enqueue_scripts", 10, 0, func([]V) { enqueueScripts() })
	filter("header_video_settings", 10, 1, func(a []V) V { return videoControls(a[0]) })
	action("wp_footer", 10, 0, func([]V) { vimeoHandler() })
	filter("body_class", 10, 1, func(a []V) V { return bodyClasses(a[0]) })
	action("wp_head", 10, 0, func([]V) {
		if pingback() {
			w("<link rel=\"pingback\" href=\"", escURLValue(get("get_bloginfo", S("pingback_url")).String()), "\">")
		}
	})
	filter("inspiro/dynamic_theme_css/selectors", 10, 1, func(a []V) V { return cssSelectors(a[0]) })
	filter("inspiro/dynamic_theme_css", 10, 1, func(a []V) V { return S(a[0].String() + dynamicCSS()) })
	filter("nav_menu_item_title", 10, 4, dropdownIcon)
	action("inspiro_before_footer", 10, 0, func([]V) { templatePart("template-parts/pre-footer/base", "") })
	action("inspiro_masthead_start", 10, 0, func([]V) { templatePart("template-parts/topbar/topbar", "") })
	action("wp_footer", 5, 0, func([]V) { templatePart("template-parts/misc/back-to-top", "") })
	action("inspiro_after_body_open", 10, 0, func([]V) { templatePart("template-parts/preloader/preloader", "") })
	action("wp_enqueue_scripts", 10, 0, func([]V) { miscEnqueue() })
	filter("wp_theme_json_data_user", 10, 1, func(a []V) V { return themeJSONWidths(a[0]) })
	filter("wp_theme_json_data_theme", 10, 1, func(a []V) V { return themeJSONWidths(a[0]) })
	action("wp_enqueue_scripts", 10, 0, func([]V) { containerWidthCSS() })
	// Added on init in PHP, so after every other callback of the same priority.
	action("wp_enqueue_scripts", 20, 0, func([]V) { builderStyle("header") })
	action("wp_enqueue_scripts", 20, 0, func([]V) { builderStyle("footer") })
	action("wp_head", 10, 0, func([]V) { headerStyle() })
	// The Google Fonts stylesheet, which the host cannot queue (a URL of another site).
	action("wp_head", 7, 0, func([]V) { fontsLink() })
}

func themeSetup() {
	do("inspiro_lite_theme_setup")
	for _, f := range []string{"automatic-feed-links", "title-tag", "post-thumbnails", "custom-background"} {
		site.fail("add_theme_support", site.h.AddSupport(f))
	}
	site.h.RemoveSupport("core-block-patterns")
	site.fail("add_image_size", site.h.AddImageSize("inspiro-featured-image", 2000, 0, B(false)))
	site.fail("add_image_size", site.h.AddImageSize("inspiro-loop", 950, 320, B(true)))
	site.fail("add_image_size", site.h.AddImageSize("inspiro-loop@2x", 1900, 640, B(true)))
	site.fail("content_width", site.h.SetContentWidth(950))
	site.fail("register_nav_menus", site.h.RegisterNavMenus([][2]string{{"primary", __("Main Menu")}, {"footer", __("Footer Menu")}}))
	site.fail("add_theme_support", site.h.AddSupport("html5", List("comment-form", "comment-list", "gallery", "caption", "script", "style")))
	site.fail("add_theme_support", site.h.AddSupport("post-formats", List("aside", "image", "video", "quote", "link", "gallery", "audio")))
	site.fail("add_theme_support", site.h.AddSupport("custom-logo", Map("height", I(100), "width", I(400), "flex-height", B(true), "flex-width", B(true))))
	site.fail("add_theme_support", site.h.AddSupport("customize-selective-refresh-widgets"))
	// The Google Fonts URL is still empty here in PHP: only the editor style counts.
	site.fail("add_editor_style", site.h.AddEditorStyle("assets/css/minified/editor-style.min.css"))
	for _, f := range []string{"editor-styles", "wp-block-styles", "align-wide", "responsive-embeds"} {
		site.fail("add_theme_support", site.h.AddSupport(f))
	}
}

// customHeaderSetup is inspiro_custom_header_setup(); WordPress prints the
// wp-head-callback, inspiro_header_style(), which the port hooks itself.
func customHeaderSetup() {
	// Outside a page the host has no theme URI yet: WordPress puts it for %s.
	uri, err := site.h.Get("get_template_directory_uri")
	if err != nil {
		uri = S("%s")
	}
	args := applyFilters("inspiro_custom_header_args", Map(
		"default-image", S(uri.String()+"/assets/images/StockSnap_M6D1GS9PSL.jpg"),
		"width", I(2000), "height", I(1200), "flex-height", B(true), "video", B(true),
	))
	site.fail("add_theme_support", site.h.AddSupport("custom-header", args))
}

// The sidebars of inspiro_widgets_init(): id, name, description key and wrappers.
var sidebars = [][7]string{
	{"sidebar", "Sidebar", "Main sidebar that is displayed on the right and can be toggled by clicking on the menu icon.", `<div id="%1$s" class="widget %2$s">`, `<div class="clear"></div></div>`, `<h3 class="title">`, `</h3>`},
	{"blog-sidebar", "Blog Sidebar", "Add widgets here to appear in your sidebar on blog posts and archive pages.", `<section id="%1$s" class="widget %2$s">`, `</section>`, `<h2 class="title">`, `</h2>`},
	{"footer_1", "Footer 1", "Add widgets here to appear in your footer.", `<section id="%1$s" class="widget %2$s">`, `</section>`, `<h2 class="title">`, `</h2>`},
	{"footer_2", "Footer 2", "Add widgets here to appear in your footer.", `<section id="%1$s" class="widget %2$s">`, `</section>`, `<h2 class="title">`, `</h2>`},
	{"footer_3", "Footer 3", "Add widgets here to appear in your footer.", `<section id="%1$s" class="widget %2$s">`, `</section>`, `<h2 class="title">`, `</h2>`},
	{"footer_4", "Footer 4", "Add widgets here to appear in your footer.", `<section id="%1$s" class="widget %2$s">`, `</section>`, `<h2 class="title">`, `</h2>`},
	{"header_social", "Header Social Icons", `Widget area in the header. Install the "Social Icons Widget by WPZOOM" plugin and add the widget here.`, `<div id="%1$s" class="widget %2$s">`, `</div>`, `<h3 class="title"><span>`, `</span></h3>`},
	{"footer_instagram_section", "Footer Instagram Bar", `Widget area for "Instagram widget by WPZOOM".`, `<section class="widget %2$s" id="%1$s">`, `<div class="clear"></div></section>`, `<h3 class="title">`, `</h3>`},
}

func widgetsInit() {
	for _, s := range sidebars {
		_, err := site.h.RegisterSidebar(Map("name", S(__(s[1])), "id", S(s[0]), "description", S(__(s[2])),
			"before_widget", S(s[3]), "after_widget", S(s[4]), "before_title", S(s[5]), "after_title", S(s[6])))
		site.fail("register_sidebar", err)
	}
}

// themeContentWidth is Inspiro_After_Setup_Theme::theme_content_width().
func themeContentWidth() {
	width := int64(950)
	if ModIs("layout_blog_page", "full") {
		if frontpage() && !is("is_active_sidebar", S("blog-sidebar")) {
			width = 1200
		} else if is("is_page") {
			width = 950
		}
	}
	if is("is_single") && !is("is_active_sidebar", S("blog-sidebar")) {
		width = 950
	}
	w := applyFilters("inspiro_content_width", I(width)).Int()
	if w > 0 {
		site.fail("content_width", site.h.SetContentWidth(uint32(w)))
	}
}

func normalizeDisplayContent(v V) V {
	switch {
	case v.Is("Excerpt"):
		return S("excerpt")
	case v.Is("Full Content"):
		return S("full-content")
	case v.Is("None"):
		return S("none")
	}
	return v
}

func headerImageTag(a []V) V {
	html := a[0]
	if len(a) > 2 && a[2].Isset("sizes") {
		html = S(strings.ReplaceAll(html.String(), a[2].Get("sizes").String(), "100vw"))
	}
	return html
}

func thumbnailSizes(a []V) V {
	attr := a[0].Copy()
	if attr.K != Arr {
		attr = NewArray()
	}
	if is("is_archive") || is("is_search") || is("is_home") {
		attr.Set("sizes", S("(max-width: 767px) 89vw, (max-width: 1000px) 54vw, (max-width: 1071px) 543px, 580px"))
	} else {
		attr.Set("sizes", S("100vw"))
	}
	return attr
}

func tagCloudArgs(a []V) V {
	args := a[0].Copy()
	if args.K != Arr {
		args = NewArray()
	}
	args.Set("largest", I(1))
	args.Set("smallest", I(1))
	args.Set("unit", S("em"))
	args.Set("format", S("list"))
	return args
}

func pingback() bool { return is("is_singular") && is("pings_open") }

// frontpage is inspiro_is_frontpage().
func frontpage() bool { return is("is_front_page") && !is("is_home") }

func meta(id int64, key string) V {
	v, err := site.h.Meta(id, key)
	site.fail("get_post_meta", err)
	return v
}

// pageFeaturedHeader is inspiro_page_featured_header_enabled().
func pageFeaturedHeader(id int64) bool {
	if !On("display_page_featured_image") {
		return false
	}
	if id < 0 {
		id = get("get_queried_object_id").Int()
	}
	return !(id > 0 && Truthy(meta(id, "inspiro_hide_featured_image")))
}

// coverTemplate is inspiro_page_uses_featured_cover_template().
func coverTemplate() bool {
	if !is("is_page") || frontpage() {
		return false
	}
	return !is("is_page_template") || is("is_page_template", S("page-templates/full-width-builder-bb.php"))
}

func hideTitleClass(classes V) V {
	if is("is_page") && Truthy(meta(get("get_the_ID").Int(), "inspiro_hide_title")) {
		classes = classes.Copy()
		classes.Push(S("inspiro-hide-page-title"))
	}
	return classes
}

// colorscheme is inspiro_sanitize_colorscheme( inspiro_get_theme_mod( 'colorscheme' ) ).
func colorscheme() string {
	c := Mod("colorscheme")
	for _, valid := range []string{"light", "dark", "custom"} {
		if c.Is(valid) {
			return valid
		}
	}
	return "light"
}

// blogGrid is inspiro_is_blog_layout_grid().
func blogGrid() bool { return themeMod("blog_layout", S("list")).Is("grid") }

// headerTextColor is get_header_textcolor(): the custom header's default text colour is "".
func headerTextColor() string { return themeMod("header_textcolor", S("")).String() }

// bodyClasses is inspiro_body_classes().
func bodyClasses(in V) V {
	c := in.Copy()
	add := func(s string) { c.Push(S(s)) }
	if is("is_multi_author") {
		add("group-blog")
	}
	if !is("is_singular") {
		add("hfeed")
	}
	if is("is_front_page") && !optionValue("show_on_front").Is("posts") {
		add("inspiro-front-page")
	}
	if !is("is_paged") {
		hero := On("hero_enable")
		switch {
		case is("is_front_page") && is("is_home") && hero:
			add("has-header-image")
		case is("is_front_page") && hero:
			add("has-header-image")
		case is("is_page") && frontpage() && hero:
			add("has-header-image")
		}
		if is("is_page_template", S("page-templates/full-width-transparent.php")) {
			add("has-header-image")
		}
		if is("is_page_template", S("page-templates/homepage-builder-bb.php")) {
			add("has-header-image")
		}
	}
	featured := On("display_featured_image")
	asCover := !ModIs("featured_image_position", "above_title")
	if coverTemplate() && is("has_post_thumbnail") && asCover && pageFeaturedHeader(-1) {
		add("has-header-image")
	}
	if is("is_single") && (get("get_post_type").Is("post") || get("get_post_type").Is("portfolio_item")) && is("has_post_thumbnail") && featured && asCover {
		add("has-header-image")
	}
	if is("is_active_sidebar", S("blog-sidebar")) && !is("is_page") {
		add("has-sidebar")
	}
	if is("is_active_sidebar", S("sidebar")) {
		add("inspiro--with-page-nav")
	}
	if is("is_front_page") || is("is_home") {
		if ModIs("layout_blog_page", "full") {
			add("page-layout-full-width")
		} else if ModIs("layout_blog_page", "side-right") && is("is_active_sidebar", S("blog-sidebar")) {
			add("page-layout-sidebar-right")
		}
	}
	if is("is_single") {
		if ModIs("layout_single_post", "full") {
			add("page-layout-full-width")
		} else if ModIs("layout_single_post", "side-right") && is("is_active_sidebar", S("blog-sidebar")) {
			add("page-layout-sidebar-right")
		}
	}
	if display := Mod("display_content"); Truthy(display) {
		add("post-display-content-" + EscHTML(display.String()))
	}
	if headerTextColor() == "blank" {
		add("title-tagline-hidden")
	}
	if Truthy(get("get_the_archive_description")) {
		add("has-archive-description")
	}
	if externalVideo() && On("external_header_video_full_height") {
		add("full-height-iframe-video")
	}
	if !On("header_search_show") {
		add("header-search-hidden")
	}
	add("colors-" + colorscheme())
	if layout := optionValue("inspiro_demo_layout"); Truthy(layout) {
		add("layout-" + sanitizeHTMLClass(layout.String()))
	}
	if (is("is_home") || is("is_archive") || is("is_search")) && blogGrid() {
		add("blog-layout-grid")
	}
	return c
}

// externalVideo is inspiro_is_external_video_active().
func externalVideo() bool {
	if !is("is_header_video_active") {
		return false
	}
	return !get("get_header_video_settings").Get("mimeType").Is("video/mp4")
}

func videoControls(settings V) V {
	s := settings.Copy()
	if s.K != Arr {
		return settings
	}
	l10n := s.Get("l10n").Copy()
	if l10n.K != Arr {
		l10n = NewArray()
	}
	l10n.Set("play", S(`<span class="screen-reader-text">`+__("Play background video")+`</span>`+svg("play")))
	l10n.Set("pause", S(`<span class="screen-reader-text">`+__("Pause background video")+`</span>`+svg("pause")))
	s.Set("l10n", l10n)
	s.Set("minWidth", I(100))
	s.Set("minHeight", I(100))
	if vimeo(s.Get("videoUrl").String()) {
		s.Set("mimeType", S("video/x-vimeo"))
	}
	return s
}

// vimeo is preg_match( '#^https?://(.+\.)?vimeo\.com/.*#', $url ).
func vimeo(u string) bool {
	rest, ok := strings.CutPrefix(u, "https://")
	if !ok {
		rest, ok = strings.CutPrefix(u, "http://")
	}
	if !ok {
		return false
	}
	host, _, found := strings.Cut(rest, "/")
	return found && (host == "vimeo.com" || strings.HasSuffix(host, ".vimeo.com") && len(host) > len(".vimeo.com"))
}

func vimeoHandler() {
	if site.h.Queued(true, "wp-custom-header") {
		register(true, "wp-custom-header-vimeo", "assets/js/minified/custom-header-vimeo.min.js", []string{"wp-custom-header"}, "true")
	}
}

// register is wp_enqueue_script() or wp_enqueue_style() of one of the theme's files.
func register(script bool, handle, src string, deps []string, placement string) {
	if site.fail("wp_register", site.h.Register(Asset{Script: script, Handle: handle, Src: src, Deps: deps, Version: Version, Placement: placement})) {
		return
	}
	site.fail("wp_enqueue", site.h.Enqueue(script, handle))
}

func enqueueScripts() {
	register(false, "inspiro-style", "assets/css/minified/style.min.css", nil, "all")
	if ModIs("colorscheme", "dark") {
		register(false, "inspiro-colors-dark", "assets/css/minified/colors-dark.min.css", []string{"inspiro-style"}, "all")
	}
	register(true, "inspiro-lite-js-plugins", "assets/js/minified/plugins.min.js", []string{"jquery"}, "true")
	register(true, "inspiro-lite-script", "assets/js/minified/scripts.min.js", []string{"inspiro-lite-js-plugins", "jquery"}, "true")
	if is("is_singular") && is("comments_open") && Truthy(optionValue("thread_comments")) {
		site.fail("wp_enqueue_script", site.h.Enqueue(true, "comment-reply"))
	}
	css := applyFilters("inspiro/dynamic_theme_css", S("")).String()
	site.fail("wp_add_inline_style", site.h.AddInline(false, "inspiro-style", css, false))
}

func miscEnqueue() {
	if On("back_to_top_enable") || On("preloader_enable") {
		register(true, "inspiro-misc", "assets/js/inspiro-misc.js", nil, "true")
	}
}

func builderStyle(kind string) {
	if Truthy(themeMod("inspiro_"+kind+"_builder_enable", B(false))) {
		register(false, "inspiro-lite-"+kind+"-builder-frontend", "inc/customizer/"+kind+"-builder/assets/css/"+kind+"-builder-frontend.css", nil, "all")
	}
}

// dropdownIcon is inspiro_dropdown_icon_to_menu_link(): the menu item crosses as its fields.
func dropdownIcon(a []V) V {
	title := a[0]
	if len(a) < 3 || !a[2].Get("theme_location").Is("primary") {
		return title
	}
	for _, c := range a[1].Get("classes").Values() {
		if c.Is("menu-item-has-children") || c.Is("page_item_has_children") {
			title = S(title.String() + svg("angle-down"))
		}
	}
	return title
}

// themeJSONWidths is inspiro_filter_theme_json_data() over the theme.json data as an array.
func themeJSONWidths(data V) V {
	if data.K != Arr {
		return data
	}
	size := themeMod("container_width", I(1200))
	if is("is_single") || is("is_home") || is("is_archive") || is("is_category") || is("is_tag") || is("is_author") || is("is_date") {
		size = themeMod("container_width_narrow", I(950))
	}
	out := data.Copy()
	layout := out.At("settings", "layout")
	if layout.K != Arr {
		return out
	}
	layout = layout.Copy()
	if layout.Isset("contentSize") {
		layout.Set("contentSize", S(size.String()+"px"))
	}
	if layout.Isset("wideSize") {
		layout.Set("wideSize", S(add(size, 250).String()+"px"))
	}
	settings := out.Get("settings").Copy()
	settings.Set("layout", layout)
	out.Set("settings", settings)
	return out
}

// add is $value + $n as PHP's arithmetic.
func add(v V, n int64) V {
	switch x := v.Num(); x.K {
	case Float:
		return F(x.F + float64(n))
	default:
		return I(x.Int() + n)
	}
}

// accentPalette is the palette inspiro_filter_theme_json_secondary_color() writes.
var accentPalette = [][3]string{
	{"#101010", "Primary", "primary"}, {"", "Secondary", "secondary"}, {"#101010", "Header & Footer", "header-footer"},
	{"#6C6C77", "Tertiary", "tertiary"}, {"#D9D9D9", "LightGrey", "lightgrey"}, {"#000", "Foreground", "foreground"},
	{"#f9fafd", "Background", "background"}, {"#ffffff", "White", "white"}, {"#ffffff", "Light Background", "light-background"},
}

func themeJSONSecondary(data V) V {
	if data.K != Arr {
		return data
	}
	accent := themeMod("colorscheme_hex", S("#0bb4aa")).String()
	if hexColor(accent) == "" {
		accent = "#0bb4aa"
	}
	palette := NewArray()
	for _, p := range accentPalette {
		color := p[0]
		if color == "" {
			color = accent
		}
		palette.Push(Map("color", S(color), "name", S(p[1]), "slug", S(p[2])))
	}
	out := data.Copy()
	settings := out.Get("settings").Copy()
	if settings.K != Arr {
		settings = NewArray()
	}
	color := settings.Get("color").Copy()
	if color.K != Arr {
		color = NewArray()
	}
	color.Set("palette", palette)
	settings.Set("color", color)
	out.Set("settings", settings)
	return out
}
