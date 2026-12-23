// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// TestFooterHooksMatchPHP renders the header and footer of each golden
// page, then each of the theme's wp_footer callbacks alone: what one
// prints must be in PHP's page (wp_footer() is WordPress's, a placeholder
// in TestPagesMatchPHP).
func TestFooterHooksMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) || g.list != "header" {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("wp")
		for _, file := range []string{"header.php", "footer.php"} {
			if _, err := Render(file); err != nil {
				t.Fatalf("%s: %v", g, err)
			}
		}
		page := normalize(g.page)
		for i, hook := range Hooks {
			if hook.Name != "wp_footer" {
				continue
			}
			out := hook.Fn(nil).String()
			if out == "" {
				continue
			}
			re := pattern(out, h.holes).String()
			if !regexp.MustCompile(re[1 : len(re)-1]).MatchString(page) {
				t.Errorf("%s: wp_footer callback %d differs: %s", g, i, firstMiss(out, page))
			}
		}
	}
}

// TestSetupMatchesPHP compares the menu locations and the custom logo
// support the theme registers with those PHP registered.
func TestCustomLogoMatchesPHP(t *testing.T) {
	g := goldens(t)[0]
	h := newFake(t, &g)
	Bind(h)
	OwnAction("after_setup_theme")
	// WordPress adds its own defaults to the arguments the theme passes.
	want, got1 := raw(g.facts.Features["custom-logo"]).Get("0"), h.supports["custom-logo"]
	if len(got1) != 1 || got1[0].Len() != 4 {
		t.Fatalf("custom-logo: %v", got1)
	}
	for i, k := range got1[0].A.Keys {
		if !Same(got1[0].A.Vals[i], want.Get(k)) {
			t.Errorf("custom-logo %s: %s, PHP's %s", k, EncodeJSON(got1[0].A.Vals[i]), EncodeJSON(want.Get(k)))
		}
	}
}

// probe is a host whose answers a test sets, recording what is printed.
type probe struct {
	*fake
	answers map[string]V
	printed []string
}

func newProbe(t *testing.T, mods map[string]any) *probe {
	b, _ := json.Marshal(mods)
	g := &golden{list: "unit", fixture: "unit", variant: "unit", url: "/"}
	g.facts.Mods = b
	p := &probe{fake: newFake(t, g), answers: map[string]V{}}
	Bind(p)
	return p
}

func (p *probe) Is(name string, args ...V) (bool, error) {
	return Truthy(p.answers[key("is", name, args)]), nil
}

func (p *probe) Get(name string, args ...V) (V, error) { return p.answers[key("get", name, args)], nil }

func (p *probe) Print(name string, args ...V) (string, error) {
	p.printed = append(p.printed, key("print", name, args))
	if v, ok := p.answers[key("print", name, args)]; ok {
		return v.String(), nil
	}
	return "<" + name + ">", nil
}

func (p *probe) Option(name string) (V, bool, error) {
	if name == ModsOption {
		return p.fake.Option(name)
	}
	v, ok := p.answers["option "+name]
	return v, ok, nil
}

func TestNavMenuFilters(t *testing.T) {
	newProbe(t, nil)
	parent := Map("ID", 7, "classes", List("menu-item", "menu-item-has-children"))
	leaf := Map("ID", 8, "classes", List("menu-item"))
	arrows := Map("sub_arrows", true)
	if got := OwnFilter("nav_menu_item_title", S("T"), parent, arrows, I(0)).String(); !strings.HasPrefix(got,
		`<span class="nav-drop-title-wrap">T<span class="dropdown-nav-toggle"><span class="kadence-svg-iconset svg-baseline">`) {
		t.Errorf("dropdown title: %s", got)
	}
	for _, c := range [][2]V{{leaf, arrows}, {parent, NewArray()}} {
		if got := OwnFilter("nav_menu_item_title", S("T"), c[0], c[1], I(0)).String(); got != "T" {
			t.Errorf("title without a dropdown: %s", got)
		}
	}
	toggles := Map("show_toggles", true, "menu_id", "mobile-menu")
	got := OwnFilter("walker_nav_menu_start_el", S("<a>"), parent, I(0), toggles).String()
	if !strings.HasPrefix(got, `<div class="drawer-nav-drop-wrap"><a><button class="drawer-sub-toggle" data-toggle-duration="10" data-toggle-target="#mobile-menu .menu-item-7 &gt; .sub-menu" aria-expanded="false"><span class="screen-reader-text">Toggle child menu</span>`) {
		t.Errorf("mobile toggle: %s", got)
	}
	if got := OwnFilter("walker_nav_menu_start_el", S("<a>"), parent, I(0), Map("show_toggles", true)).String(); !strings.Contains(got, `data-toggle-target=".menu .menu-item-7`) {
		t.Errorf("mobile toggle without a menu id: %s", got)
	}
	for _, c := range [][2]V{{leaf, toggles}, {parent, NewArray()}} {
		if got := OwnFilter("walker_nav_menu_start_el", S("<a>"), c[0], I(0), c[1]).String(); got != "<a>" {
			t.Errorf("item without a toggle: %s", got)
		}
	}
}

func TestNavWidgetArgs(t *testing.T) {
	newProbe(t, nil)
	in := Map("menu", 3)
	if got := OwnFilter("widget_nav_menu_args", in, NewArray(), Map("widget_id", "nav_menu-2"), Map("collapse", 0)); !Same(got, in) {
		t.Errorf("no collapse: %s", EncodeJSON(got))
	}
	got := OwnFilter("widget_nav_menu_args", in, NewArray(), Map("widget_id", "nav_menu-2"), Map("collapse", 1))
	want := `{"menu":3,"show_toggles":true,"container_class":"collapse-sub-navigation","menu_class":"menu has-collapse-sub-nav","menu_id":"menu-nav_menu-2"}`
	if EncodeJSON(got) != want {
		t.Errorf("collapse: %s", EncodeJSON(got))
	}
	got = OwnFilter("widget_nav_menu_args", Map("menu_id", "x"), NewArray(), NewArray(), Map("collapse", true))
	if got.Get("menu_id").String() != "x" {
		t.Errorf("menu id kept: %s", EncodeJSON(got))
	}
}

func TestAriaCurrent(t *testing.T) {
	p := newProbe(t, nil)
	p.answers[key("get", "get_the_ID", nil)] = I(5)
	for _, c := range []struct {
		item V
		want bool
	}{
		{Map("current", true), true},
		{Map("current", false, "ID", 5), false},
		{Map("ID", 5), true},
		{Map("ID", "5"), true},
		{Map("ID", 6), false},
		{NewArray(), false},
	} {
		for _, hook := range []string{"nav_menu_link_attributes", "page_menu_link_attributes"} {
			got := OwnFilter(hook, Map("href", "/"), c.item)
			if got.Isset("aria-current") != c.want {
				t.Errorf("%s %s: %s", hook, EncodeJSON(c.item), EncodeJSON(got))
			}
		}
	}
	p.answers[key("get", "get_the_ID", nil)] = I(0)
	if got := OwnFilter("nav_menu_link_attributes", Map("href", "/"), Map("ID", 0)); got.Isset("aria-current") {
		t.Errorf("no post: %s", EncodeJSON(got))
	}
}

func TestMicrodata(t *testing.T) {
	p := newProbe(t, nil)
	for context, want := range map[string]string{
		"header":         `itemtype="https://schema.org/WPHeader" itemscope`,
		"navigation":     `itemtype="https://schema.org/SiteNavigationElement" itemscope`,
		"article":        `itemtype="https://schema.org/CreativeWork" itemscope`,
		"post-author":    `itemprop="author" itemtype="https://schema.org/Person" itemscope`,
		"comment-author": `itemprop="author" itemtype="https://schema.org/Person" itemscope`,
		"comment-body":   `itemtype="https://schema.org/Comment" itemscope`,
		"sidebar":        `itemtype="https://schema.org/WPSideBar" itemscope`,
		"footer":         `itemtype="https://schema.org/WPFooter" itemscope`,
		"video":          `itemprop="video" itemtype="http://schema.org/VideoObject" itemscope`,
		"other":          ``,
		"html":           `itemtype="https://schema.org/WebPage" itemscope`,
	} {
		if got := GetMicrodata(context); got != want {
			t.Errorf("%s: %q", context, got)
		}
	}
	p.answers[key("is", "is_author", nil)] = B(true)
	if got := GetMicrodata("html"); got != `itemtype="https://schema.org/ProfilePage" itemscope` {
		t.Errorf("author: %q", got)
	}
	p.answers[key("is", "is_tax", nil)] = B(true)
	if got := GetMicrodata("html"); got != `itemtype="https://schema.org/Blog" itemscope` {
		t.Errorf("taxonomy: %q", got)
	}
}

func TestSitemapsFilter(t *testing.T) {
	newProbe(t, nil)
	if got := OwnFilter("wp_sitemaps_enabled", B(true)); !Same(got, B(true)) {
		t.Errorf("sitemaps on: %s", EncodeJSON(got))
	}
	newProbe(t, map[string]any{"disable_sitemap": true})
	if got := OwnFilter("wp_sitemaps_enabled", B(true)); !Same(got, B(false)) {
		t.Errorf("sitemaps off: %s", EncodeJSON(got))
	}
}

// TestNavMenuArgs checks the arguments each location's menu is printed with.
func TestNavMenuArgs(t *testing.T) {
	for _, c := range []struct {
		mods     map[string]any
		location string
		args     V
		want     string
	}{
		{nil, "primary", Map("menu_id", "primary-menu"), `{"menu_id":"primary-menu","container":"ul","sub_arrows":true,"mega_support":true,"addon_support":true,"theme_location":"primary"}`},
		{nil, "footer", Map("menu_id", "footer-menu"), `{"menu_id":"footer-menu","container":"ul","depth":1,"addon_support":true,"theme_location":"footer"}`},
		{nil, "mobile", Map("menu_id", "mobile-menu"), `{"menu_id":"mobile-menu","container":"ul","addon_support":true,"mega_support":true,"show_toggles":true,"theme_location":"mobile"}`},
		{map[string]any{"mobile_navigation_collapse": false}, "mobile", Map("mega_support", false), `{"mega_support":false,"container":"ul","addon_support":true,"show_toggles":false,"theme_location":"mobile"}`},
	} {
		p := newProbe(t, c.mods)
		displayNavMenu(c.location, c.args)
		if want := key("print", "wp_nav_menu", []V{mustJSON(c.want)}); len(p.printed) != 1 || p.printed[0] != want {
			t.Errorf("%s: %v, want %s", c.location, p.printed, want)
		}
	}
}

func mustJSON(s string) V {
	v, _ := DecodeJSON(s)
	return v
}

func TestFallbackMenu(t *testing.T) {
	p := newProbe(t, nil)
	p.answers[key("get", "get_posts", []V{Map("post_type", "page", "orderby", "menu_order title", "order", "ASC", "posts_per_page", 5, "fields", "ids")})] = mustJSON(`[2,9]`)
	menu := Map("depth", -1, "include", "2,9", "show_home", false, "before", "", "after", "", "menu_id", "primary-menu", "menu_class", "menu", "container", "ul")
	p.answers[key("print", "wp_page_menu", []V{menu})] = S(`<ul><li class="page_item page-item-2">`)
	if got := capture(displayFallbackMenu); got != `<ul><li class="menu-item page-item-2">` {
		t.Errorf("fallback: %s", got)
	}
}

// TestHeaderBranches covers settings the goldens do not reach.
func TestHeaderBranches(t *testing.T) {
	cases := []struct {
		name string
		mods map[string]any
		fn   func()
		has  []string
	}{
		{"logo icon", map[string]any{"use_logo_icon": true, "logo_icon": "moon"}, logoIcon, []string{`<span class="logo-icon"><span class="kadence-svg-iconset"><svg aria-hidden="true" class="kadence-svg-icon kadence-moon-svg"`}},
		{"no header html", map[string]any{"header_html_content": "0"}, func() { headerHTML("header") }, nil},
		{"mobile html with wpautop", map[string]any{"mobile_html_content": "x"}, func() { headerHTML("mobile") }, []string{`<div class="mobile-html inner-link-style-normal"><div class="mobile-html-inner"></div></div>`}},
		{"button for members", map[string]any{"header_button_visibility": "loggedin"}, headerButton, nil},
		{"mobile button for members", map[string]any{"mobile_button_visibility": "loggedin"}, mobileButton, nil},
		{"mobile button for visitors", map[string]any{"mobile_button_visibility": "loggedout", "mobile_button_sponsored": true},
			mobileButton, []string{`<div class="mobile-header-button-wrap vs-logged-in-false">`, ` rel="sponsored"`}},
		{"no mobile button", map[string]any{"mobile_button_label": "0"}, mobileButton, nil},
		{"no footer html", map[string]any{"footer_html_content": "0"}, footerHTML, nil},
		{"branding with no layout", map[string]any{"logo_layout": "x"}, siteBranding, []string{`<div class="site-branding branding-layout-standard site-brand-logo-only"><a class="brand" href="`}},
		{"vertical reverse", map[string]any{"logo_layout": map[string]any{"include": map[string]any{"desktop": "logo_title"}, "layout": map[string]any{"desktop": "top_title_logo", "tablet": "top_logo_title_tag", "mobile": "title_logo"}}},
			func() { siteBranding(); mobileSiteBranding() }, []string{`branding-layout-vertical-reverse"`, `branding-tablet-layout-vertical branding-mobile-layout-standard-reverse"`}},
		{"tablet standard and others", map[string]any{"logo_layout": map[string]any{"include": map[string]any{"desktop": "logo_title", "tablet": "logo_title"}, "layout": map[string]any{"tablet": "standard", "mobile": "standard"}}},
			mobileSiteBranding, []string{`branding-tablet-layout-standard branding-mobile-layout-standard"`}},
		{"tablet other", map[string]any{"logo_layout": map[string]any{"include": map[string]any{"desktop": "logo"}, "layout": map[string]any{"tablet": "other", "mobile": "other"}}},
			mobileSiteBranding, []string{`branding-tablet-layout-inherit site-brand-logo-only branding-mobile-layout-inherit"`}},
		{"tablet other with title", map[string]any{"logo_layout": map[string]any{"include": map[string]any{"desktop": "title"}, "layout": map[string]any{"tablet": "other", "mobile": "top_title_logo_tag"}}},
			mobileSiteBranding, []string{`branding-tablet-layout-inherit branding-mobile-layout-vertical site-title-top"`}},
		{"mobile logo icon", map[string]any{"use_logo_icon": true, "logo_icon": "sun"}, mobileSiteBranding, []string{`<span class="logo-icon">`}},
		{"sticky mobile logo from the desktop's", map[string]any{"mobile_header_sticky": "main", "header_sticky_custom_logo": true, "header_sticky_logo": 9},
			mobileSiteBranding, []string{` has-sticky-logo"`}},
		{"transparent mobile logo from the desktop's", map[string]any{"transparent_header_enable": true, "transparent_header_custom_logo": true, "transparent_header_logo": 9},
			mobileSiteBranding, []string{`<wp_get_attachment_image>`}},
		{"blocks header without Kadence Blocks", map[string]any{"blocks_header": true}, headerMarkup, []string{`<header id="masthead" class="site-header" role="banner"`}},
		{"footer row of negative columns", map[string]any{"footer_top_columns": "-2"}, func() { getTemplate("template-parts/footer/footer", "row", "row", "top") }, []string{`site-footer-row-columns--2`}},
	}
	for _, c := range cases {
		p := newProbe(t, c.mods)
		p.answers[key("is", "is_user_logged_in", nil)] = B(false)
		got := capture(c.fn)
		if c.has == nil && got != "" {
			t.Errorf("%s: printed %q", c.name, got)
		}
		for _, want := range c.has {
			if !strings.Contains(got, want) {
				t.Errorf("%s: %q lacks %q", c.name, got, want)
			}
		}
	}
	p := newProbe(t, map[string]any{"header_button_visibility": "loggedout"})
	p.answers[key("is", "is_user_logged_in", nil)] = B(true)
	if got := capture(headerButton); got != "" {
		t.Errorf("button for visitors to a member: %q", got)
	}
	p = newProbe(t, map[string]any{"header_button_visibility": "loggedin"})
	p.answers[key("is", "is_user_logged_in", nil)] = B(true)
	if got := capture(headerButton); !strings.HasPrefix(got, `<div class="header-button-wrap vs-logged-out-false">`) {
		t.Errorf("button for members to a member: %q", got)
	}
	if arg(nil, 0) != "" {
		t.Error("a missing argument is not empty")
	}
}

func TestLogoImage(t *testing.T) {
	p := newProbe(t, nil)
	p.answers[key("get", "get_post_mime_type", []V{I(4)})] = S("image/svg+xml")
	p.answers[key("get", "get_post_meta", []V{I(4), S("_wp_attachment_image_alt"), B(true)})] = S("Alt")
	logoImage(I(4), "custom-logo")
	if want := key("print", "wp_get_attachment_image", []V{I(4), S("full"), B(false), Map("class", "custom-logo svg-logo-image")}); p.printed[0] != want {
		t.Errorf("svg logo: %s", p.printed[0])
	}
}
