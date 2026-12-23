// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

// Layout is Kadence\Layout\Component::check_conditionals(), filtered by kadence_post_layout.
type Layout struct {
	Layout, Boxed, Feature, FeaturePosition, Comments, Navigation, Title     string
	Transparent, Side, Sidebar, VPadding, SidebarID, Footer, Header, Content string
}

const primarySidebar = "sidebar-primary"

func init() {
	filter("body_class", 10, 1, func(args []V) V { return layoutBodyClasses(args[0]) })
	action("widgets_init", 10, 0, func([]V) { registerSidebars() })
}

// postMeta is get_post_meta( $id, $key, true ).
func postMeta(id V, key string) V { return get("get_post_meta", id, S(key), B(true)) }

// getOption is get_option( $name ), false when it does not exist.
func getOption(name string) V {
	v, ok := option(name)
	if !ok {
		return B(false)
	}
	return v
}

// CurrentLayout is the page's layout, computed once.
func CurrentLayout() *Layout {
	v := once("layout", func() V {
		l := checkConditionals()
		a := Map("layout", l.Layout, "boxed", l.Boxed, "feature", l.Feature, "feature_position", l.FeaturePosition,
			"comments", l.Comments, "navigation", l.Navigation, "title", l.Title, "transparent", l.Transparent,
			"side", l.Side, "sidebar", l.Sidebar, "vpadding", l.VPadding, "sidebar_id", l.SidebarID,
			"footer", l.Footer, "header", l.Header, "content", l.Content)
		return applyFilters("kadence_post_layout", a)
	})
	s := func(k string) string { return v.Get(k).String() }
	return &Layout{s("layout"), s("boxed"), s("feature"), s("feature_position"), s("comments"), s("navigation"), s("title"),
		s("transparent"), s("side"), s("sidebar"), s("vpadding"), s("sidebar_id"), s("footer"), s("header"), s("content")}
}

func oneOf(v V, values ...string) bool {
	for _, s := range values {
		if v.Is(s) {
			return true
		}
	}
	return false
}

func checkConditionals() Layout {
	l := Layout{Boxed: "boxed", Layout: "normal", Feature: "hide", FeaturePosition: "above", Comments: "hide",
		Navigation: "hide", Title: "normal", Sidebar: "disable", SidebarID: primarySidebar, Side: "right",
		VPadding: "show", Header: "enable", Footer: "enable", Content: "enable", Transparent: "disable"}
	if On("transparent_header_enable") {
		l.Transparent = "enable"
	}
	switch {
	case (is("is_singular") || is("is_front_page")) && !is("is_home"):
		var postID V
		var postType, transType string
		if is("is_front_page") {
			postID, postType, transType = getOption("page_on_front"), "page", "page"
		} else {
			postID = get("get_the_ID")
			postType = get("get_post_type").String()
			transType = postType
		}
		meta := func(k string) V { return postMeta(postID, k) }
		postlayout, postsidebar, postboxed := meta("_kad_post_layout"), meta("_kad_post_sidebar_id"), meta("_kad_post_content_style")
		postfeature, postfPosition, posttitle := meta("_kad_post_feature"), meta("_kad_post_feature_position"), meta("_kad_post_title")
		posttrans, postvpadding := meta("_kad_post_transparent"), meta("_kad_post_vertical_padding")
		if Loose(meta("_kad_post_header"), B(true)) {
			l.Header = "disable"
		}
		if Loose(meta("_kad_post_footer"), B(true)) {
			l.Footer = "disable"
		}
		if !Empty(postsidebar) && !postsidebar.Is("defualt") && !postsidebar.Is("default") {
			l.SidebarID = postsidebar.String()
		} else {
			l.SidebarID = Option(postType+"_sidebar_id", S(l.SidebarID)).String()
		}
		if oneOf(posttrans, "enable", "disable") {
			l.Transparent = posttrans.S
		} else if t := Option("transparent_header_"+transType, none); Same(t, B(true)) || t.K == Null {
			l.Transparent = "disable"
		}
		switch {
		case oneOf(posttitle, "above", "normal", "hide"):
			l.Title = posttitle.S
		case posttitle.Is("show"):
			if t := Option(postType + "_title_layout"); oneOf(t, "above", "normal") {
				l.Title = t.S
			}
		default:
			if Same(Option(postType+"_title"), B(false)) {
				l.Title = "hide"
			} else if t := Option(postType + "_title_layout"); oneOf(t, "above", "normal") {
				l.Title = t.S
			}
		}
		if oneOf(postvpadding, "show", "hide", "top", "bottom") {
			l.VPadding = postvpadding.S
		} else if p := Option(postType + "_vertical_padding"); oneOf(p, "show", "hide", "top", "bottom") {
			l.VPadding = p.S
		}
		if postType == "post" && On(postType+"_navigation") {
			l.Navigation = "show"
		}
		if On(postType+"_comments") || postType == "product" {
			l.Comments = "show"
		}
		if oneOf(postboxed, "unboxed", "boxed") {
			l.Boxed = postboxed.S
		} else if b := Option(postType + "_content_style"); oneOf(b, "unboxed", "boxed") {
			l.Boxed = b.S
		}
		if oneOf(postfeature, "show", "hide") {
			l.Feature = postfeature.S
		} else if On(postType + "_feature") {
			l.Feature = "show"
		}
		if oneOf(postfPosition, "above", "behind", "below") {
			l.FeaturePosition = postfPosition.S
		} else if p := Option(postType + "_feature_position"); oneOf(p, "above", "behind", "below") {
			l.FeaturePosition = p.S
		}
		defaultLayout := postlayout.Is("default") || Empty(postlayout)
		if oneOf(postlayout, "narrow", "fullwidth") {
			l.Layout = postlayout.S
		} else if defaultLayout {
			if o := Option(postType + "_layout"); oneOf(o, "narrow", "fullwidth") {
				l.Layout = o.S
			}
		}
		if oneOf(postlayout, "left", "right") {
			l.Side, l.Sidebar, l.Layout = postlayout.S, "enable", postlayout.S
		} else if defaultLayout {
			if o := Option(postType + "_layout"); oneOf(o, "left", "right") {
				l.Side, l.Sidebar = o.S, "enable"
			}
		}
	case is("is_archive") || is("is_search") || is("is_home") || is("is_404"):
		archive(&l)
	}
	return l
}

// archive is check_conditionals() for archives, searches, the posts page and the 404 page.
func archive(l *Layout) {
	var archiveType string
	var postID V
	pageMeta := false
	switch {
	case is("is_home") && is("is_front_page"):
		archiveType = "post_archive"
	case is("is_home"):
		postID, pageMeta, archiveType = getOption("page_for_posts"), true, "post_archive"
	case is("is_search"):
		archiveType = "search_archive"
	case is("is_404"):
		archiveType = "404"
	case is("is_category") || is("is_tag"):
		archiveType = "post_archive"
	default:
		archiveType = get("get_post_type").String() + "_archive"
	}
	meta := func(k string) V {
		if !pageMeta {
			return none
		}
		return postMeta(postID, k)
	}
	archivelayout, archiveboxed, archivesidebar := meta("_kad_post_layout"), meta("_kad_post_content_style"), meta("_kad_post_sidebar_id")
	archivefeature, archivetitle, archivetrans := meta("_kad_post_feature"), meta("_kad_post_title"), meta("_kad_post_transparent")
	archivevpadding, postfPosition := meta("_kad_post_vertical_padding"), meta("_kad_post_feature_position")
	if !Empty(archivesidebar) && !archivesidebar.Is("default") && !archivesidebar.Is("defualt") {
		l.SidebarID = archivesidebar.String()
	} else {
		l.SidebarID = Option(archiveType+"_sidebar_id", S(l.SidebarID)).String()
	}
	if oneOf(archivetrans, "enable", "disable") {
		l.Transparent = archivetrans.S
	} else if Same(Option("transparent_header_archive"), B(true)) {
		l.Transparent = "disable"
	}
	if oneOf(archivetitle, "above", "normal", "hide") {
		l.Title = archivetitle.S
	} else if Same(Option(archiveType+"_title"), B(false)) {
		l.Title = "hide"
	} else {
		t := Option(archiveType + "_title_layout")
		if Empty(t) {
			t = Option("post_archive_title_layout")
		}
		if oneOf(t, "above", "normal") {
			l.Title = t.S
		}
	}
	if is("is_home") && is("is_front_page") && !On("post_archive_home_title") {
		l.Title = "hide"
	}
	if is("is_404") {
		l.Title, l.Transparent = "normal", "disable"
	}
	if oneOf(archivefeature, "show", "hide") {
		l.Feature = archivefeature.S
	}
	if oneOf(postfPosition, "above", "behind", "below") {
		l.FeaturePosition = postfPosition.S
	}
	if oneOf(archiveboxed, "unboxed", "boxed") {
		l.Boxed = archiveboxed.S
	} else {
		b := Option(archiveType + "_content_style")
		if Empty(b) {
			b = Option("post_archive_content_style")
		}
		if oneOf(b, "unboxed", "boxed") {
			l.Boxed = b.S
		}
	}
	if oneOf(archivevpadding, "show", "hide", "top", "bottom") {
		l.VPadding = archivevpadding.S
	} else if p := Option(archiveType + "_vertical_padding"); Truthy(p) && oneOf(p, "show", "hide", "top", "bottom") {
		l.VPadding = p.S
	}
	layout := func() V {
		o := Option(archiveType + "_layout")
		if Empty(o) {
			o = Option("post_archive_layout")
		}
		return o
	}
	defaultLayout := archivelayout.Is("default") || Empty(archivelayout)
	if oneOf(archivelayout, "narrow", "fullwidth") {
		l.Layout = archivelayout.S
	} else if o := layout(); defaultLayout && oneOf(o, "narrow", "fullwidth") {
		l.Layout = o.S
	}
	if oneOf(archivelayout, "left", "right") {
		l.Side, l.Sidebar = archivelayout.S, "enable"
	} else if o := layout(); defaultLayout && oneOf(o, "left", "right") {
		l.Side, l.Sidebar = o.S, "enable"
	}
}

// The template tags of the layout component.

func ShowHeroTitle() bool      { return CurrentLayout().Title == "above" }
func ShowInContentTitle() bool { return CurrentLayout().Title == "normal" }
func HasContent() bool         { return CurrentLayout().Content != "disable" }
func HasHeader() bool          { return CurrentLayout().Header != "disable" }
func HasFooter() bool          { return CurrentLayout().Footer != "disable" }
func HasSidebar() bool         { return CurrentLayout().Sidebar == "enable" }
func ShowPostNavigation() bool { return CurrentLayout().Navigation == "show" }
func SidebarID() string        { return CurrentLayout().SidebarID }
func SidebarIDClass() string   { return "sidebar-slug-" + SidebarID() }
func SidebarSide() string      { return CurrentLayout().Side }
func ShowFeature() bool        { return CurrentLayout().Feature == "show" }
func FeaturePosition() string  { return CurrentLayout().FeaturePosition }

func HasHeaderStyles() bool { return !On("blocks_header") && HasHeader() }

func NoHeader() bool { return On("blocks_header") || !HasHeader() }

func ShowFeatureAbove() bool {
	p := FeaturePosition()
	return ShowFeature() && (p == "above" || p == "behind")
}

func ShowFeatureBelow() bool { return ShowFeature() && FeaturePosition() == "below" }

func transparentOn(device string) bool {
	return CurrentLayout().Transparent == "enable" && Truthy(SubOption("transparent_header_device", device))
}

func DeskTransparentHeader() bool   { return transparentOn("desktop") }
func MobileTransparentHeader() bool { return transparentOn("mobile") }

// ShowComments is kadence()->show_comments().
func ShowComments() bool {
	if CurrentLayout().Comments != "show" {
		return false
	}
	postType := get("get_post_type")
	return is("post_type_supports", postType, S("comments")) && (is("comments_open") || Truthy(get("get_comments_number")))
}

func layoutBodyClasses(classes V) V {
	classes = classes.Copy()
	if NoHeader() {
		classes.Push(S("no-header"))
	}
	if !HasFooter() {
		classes.Push(S("no-footer"))
	}
	if HasSidebar() {
		classes.Push(S("has-sidebar"))
		if SidebarSide() == "left" {
			classes.Push(S("has-left-sidebar"))
		}
		if On("sidebar_sticky") {
			if On("sidebar_sticky_last_widget") {
				classes.Push(S("has-sticky-sidebar-widget"))
			} else {
				classes.Push(S("has-sticky-sidebar"))
			}
		}
	}
	if c := postMeta(get("get_the_ID"), "_kad_post_classname"); !Empty(c) {
		classes.Push(c)
	}
	l := CurrentLayout()
	desk, mobile := "non-transparent-header", "mobile-non-transparent-header"
	if DeskTransparentHeader() {
		desk = "transparent-header"
	}
	if MobileTransparentHeader() {
		mobile = "mobile-transparent-header"
	}
	for _, c := range []string{"content-title-style-" + l.Title, "content-width-" + l.Layout, "content-style-" + l.Boxed,
		"content-vertical-padding-" + l.VPadding, desk, mobile} {
		classes.Push(S(EscHTML(c)))
	}
	return classes
}

// registerSidebars is action_register_sidebars() on widgets_init.
func registerSidebars() {
	for _, w := range [][2]string{{"sidebar-primary", "Sidebar 1"}, {"sidebar-secondary", "Sidebar 2"}, {"footer1", "Footer 1"},
		{"footer2", "Footer 2"}, {"footer3", "Footer 3"}, {"footer4", "Footer 4"}, {"footer5", "Footer 5"}, {"footer6", "Footer 6"}} {
		args := applyFilters("kadence_widget_area_args", Map("name", __(w[1]), "id", w[0],
			"description", EscHTML(__("Add widgets here.")),
			"before_widget", `<section id="%1$s" class="widget %2$s">`, "after_widget", "</section>",
			"before_title", `<h2 class="widget-title">`, "after_title", "</h2>"))
		_, err := site.h.RegisterSidebar(args)
		failed("register_sidebar", err)
	}
}

// DisplaySidebar is kadence()->display_sidebar().
func DisplaySidebar() {
	w(applyFilters("kadence_dynamic_sidebar_content", S(tag("dynamic_sidebar", S(SidebarID())))).String())
}
