// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// TestSetupMatchesPHP compares what the theme's setup hands WordPress with
// what PHP registered: the supports of the components ported here, the
// content width, the sidebars, the image sizes and the menus.
func TestSetupMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("after_setup_theme")
		OwnAction("widgets_init")
		if want := raw(g.facts.Width).Int(); int64(h.width) != want {
			t.Errorf("%s: content width %d, PHP's %d", g, h.width, want)
		}
		if len(h.supports) == 0 {
			t.Errorf("%s: no supports", g)
		}
		for feature, args := range h.supports {
			if feature == "custom-logo" {
				continue // TestCustomLogoMatchesPHP, as WordPress adds its defaults
			}
			got := B(true)
			if len(args) > 0 {
				got = NewArray()
				for _, a := range args {
					got.Push(a)
				}
			}
			want, ok := g.facts.Features[feature]
			if !ok || !Same(got, raw(want)) {
				t.Errorf("%s: support %s %s, PHP's %s", g, feature, EncodeJSON(got), want)
			}
		}
		var sidebars []V
		for _, s := range g.facts.Sidebars {
			b, _ := json.Marshal(s)
			sidebars = append(sidebars, raw(b))
		}
		if len(h.sidebars) != len(sidebars) {
			t.Errorf("%s: %d sidebars, PHP's %d", g, len(h.sidebars), len(sidebars))
		}
		for i := 0; i < len(h.sidebars) && i < len(sidebars); i++ {
			for _, k := range sidebars[i].A.Keys {
				if got, want := h.sidebars[i].Get(k).String(), sidebars[i].Get(k).String(); h.sidebars[i].Exists(k) && got != want {
					t.Errorf("%s: sidebar %d %s %q, PHP's %q", g, i, k, got, want)
				}
			}
		}
		sizes := raw(g.facts.Sizes)
		for name, s := range h.sizes {
			want := sizes.Get(name)
			if !Loose(s[0], want.Get("width")) || !Loose(s[1], want.Get("height")) || !Loose(s[2], want.Get("crop")) {
				t.Errorf("%s: image size %s %v, PHP's %s", g, name, s, EncodeJSON(want))
			}
		}
		if len(h.menus) != len(g.facts.Menus) {
			t.Errorf("%s: %d menus, PHP's %d", g, len(h.menus), len(g.facts.Menus))
		}
		for _, m := range h.menus {
			if g.facts.Menus[m[0]] != m[1] {
				t.Errorf("%s: menu %s %q, PHP's %q", g, m[0], m[1], g.facts.Menus[m[0]])
			}
		}
	}
}

// TestCommentFormMatchesPHP runs the theme's comment form filters and finds
// their fields in PHP's page, where comment_form() printed them.
func TestCommentFormMatchesPHP(t *testing.T) {
	seen := 0
	for _, g := range goldens(t) {
		if !only(g) || !strings.Contains(g.page, `id="commentform"`) {
			continue
		}
		seen++
		Bind(newFake(t, &g))
		OwnAction("wp")
		fields := OwnFilter("comment_form_default_fields", Map("author", "", "email", "", "url", "", "cookies", ""))
		defaults := OwnFilter("comment_form_defaults", Map("comment_field", ""))
		for _, f := range []V{fields.Get("author"), fields.Get("email"), fields.Get("url"), defaults.Get("comment_field")} {
			if !strings.Contains(g.page, f.String()) {
				t.Errorf("%s: PHP's form lacks %s", g, f)
			}
		}
	}
	if seen == 0 {
		t.Skip("no comment forms in these goldens")
	}
}

// formRE is a search form as get_search_form() prints it, not the search block's.
var formRE = regexp.MustCompile(`(?s)<form role="search" method="get" class="search-form".*?</form>`)

// TestSearchIconMatchesPHP adds the search icon to each search form of PHP's
// pages without it, and finds the result.
func TestSearchIconMatchesPHP(t *testing.T) {
	wrap := regexp.MustCompile(`(?s)<div class="kadence-search-icon-wrap">.*?</div></form>`)
	seen := 0
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		page := normalize(g.page)
		for _, form := range formRE.FindAllString(page, -1) {
			bare := wrap.ReplaceAllString(form, "</form>")
			if bare == form {
				t.Errorf("%s: a form without the icon: %s", g, form)
				continue
			}
			seen++
			Bind(newFake(t, &g))
			if got := OwnFilter("get_search_form", S(bare)).String(); got != form {
				t.Errorf("%s: search form %q, PHP's %q", g, got, form)
			}
		}
	}
	if seen == 0 {
		t.Skip("no search forms in these goldens")
	}
}

// lenient answers what a test gives it and nothing for the rest, prints
// each tag as [name], and keeps what the theme writes.
type lenient struct {
	*fake
	updated map[string]V
}

func (l *lenient) Is(name string, args ...V) (bool, error) {
	r, _ := l.fact("is", name, args)
	return Truthy(raw(r)), nil
}

func (l *lenient) Get(name string, args ...V) (V, error) {
	r, _ := l.fact("get", name, args)
	return raw(r), nil
}

func (l *lenient) Print(name string, args ...V) (string, error) {
	if r, ok := l.fact("print", name, args); ok {
		return raw(r).String(), nil
	}
	if name == "esc_url" {
		return escURL(args[0].String()), nil
	}
	return "[" + name + "]", nil
}

func (l *lenient) Option(name string) (V, bool, error) {
	if name == ModsOption {
		v := raw(l.g.facts.Mods)
		return v, v.K != Null, nil
	}
	r, ok := l.fact("option", name, nil)
	return raw(r), ok, nil
}

func (l *lenient) UpdateOption(name string, v V) error {
	l.updated[name] = v
	return nil
}

// unit binds a lenient host over mods and the page's answers, given as
// pairs of a key ("is is_home", `get get_query_var ["paged"]`) and its JSON.
func unit(t *testing.T, mods string, answers ...string) *lenient {
	g := &golden{list: "unit", fixture: "unit", variant: "unit", url: "/"}
	g.facts.Mods = json.RawMessage(mods)
	g.facts.Page = map[string]json.RawMessage{}
	for i := 0; i+1 < len(answers); i += 2 {
		g.facts.Page[answers[i]] = json.RawMessage(answers[i+1])
	}
	g.facts.Filters = map[string]json.RawMessage{}
	l := &lenient{fake: newFake(t, g), updated: map[string]V{}}
	Bind(l)
	return l
}

func has(t *testing.T, out string, want ...string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(out, s) {
			t.Errorf("%q lacks %q", out, s)
		}
	}
}

func TestBaseSupportHooks(t *testing.T) {
	unit(t, `{"content_width":{"size":40,"unit":"rem"}}`, "is is_singular ", "true", "is pings_open ", "true",
		`get get_bloginfo ["pingback_url"]`, `"http://x.test/xmlrpc.php?a=1&b=2"`)
	has(t, OwnAction("wp_head"), `<link rel="pingback" href="http://x.test/xmlrpc.php?a=1&#038;b=2">`, "classList.remove( 'no-js' )")
	has(t, OwnAction("wp_footer"), "--scrollbar-offset")
	OwnAction("after_setup_theme")
	if w := site.h.(*lenient).width; w != 680 {
		t.Errorf("content width %d", w)
	}
	if got := OwnFilter("embed_defaults", Map("width", 500, "height", 300)); got.Get("width").Int() != 720 || got.Get("height").Int() != 300 {
		t.Errorf("embed_defaults %s", EncodeJSON(got))
	}
	if got := OwnFilter("excerpt_more", S(" [&hellip;]")); got.String() != "..." {
		t.Errorf("excerpt_more %s", got)
	}
	if got := OwnFilter("the_author_description", S("bio")); got.String() != "bio" {
		t.Errorf("the_author_description %s", got)
	}
	if got := OwnFilter("get_comment_date", S("May 1"), S(""), I(1)); got.String() != "May 1" {
		t.Errorf("get_comment_date %s", got)
	}

	l := unit(t, `{"post_comments_date":false}`, "is is_admin ", "true")
	if got := OwnFilter("excerpt_more", S("x")); got.String() != "x" {
		t.Errorf("excerpt_more in the admin %s", got)
	}
	if got := OwnFilter("excerpt_length", I(55)); got.Int() != 55 {
		t.Errorf("excerpt_length in the admin %s", got)
	}
	if got := OwnFilter("get_comment_time", S("10:00")); got.String() != "10:00" {
		t.Errorf("get_comment_time in the admin %s", got)
	}
	l.g.facts.Filters["kadence-theme-block-templates-support"] = json.RawMessage("false")
	OwnAction("after_setup_theme")
	if _, ok := l.supports["block-templates"]; ok {
		t.Error("block-templates despite the filter")
	}
	OwnAction("wp_head")

	unit(t, `{"post_comments_date":false}`)
	if got := OwnFilter("get_comment_time", S("10:00")); got.String() != "" {
		t.Errorf("get_comment_time %s", got)
	}
}

func TestExcerptLength(t *testing.T) {
	mods := `{"post_archive_element_excerpt":{"words":20},"search_archive_element_excerpt":{"words":12},"page_archive_element_excerpt":{"words":0}}`
	for _, c := range []struct {
		answers []string
		want    int64
	}{
		{[]string{"get get_post_type ", `"post"`}, 20},
		{[]string{"get get_post_type ", `"post"`, "is is_search ", "true"}, 12},
		{[]string{"get get_post_type ", `"page"`}, 55},
	} {
		unit(t, mods, c.answers...)
		if got := OwnFilter("excerpt_length", I(55)); got.Int() != c.want {
			t.Errorf("%v: excerpt_length %s", c.answers, got)
		}
	}
}

func TestClassicEmbedWrap(t *testing.T) {
	unit(t, `{}`, `is doing_filter ["the_content"]`, "true")
	for url, wrapped := range map[string]bool{
		"https://www.youtube.com/watch?v=1": true, "http://m.youtube.com/playlist?list=1": true, "https://youtu.be/x": true,
		"https://player.vimeo.com/video/1": true, "http://vimeo.com/1": true, "https://dai.ly/x": true, "https://wordpress.tv/1/": true,
		"https://embed.ted.com/talks/x": true, "HTTPS://WWW.HULU.COM/watch/1": true, "https://vimeo.com\n.vimeo.com/": false,
		"https://example.com/": false, "https://vine.co/v/1": true, "ftp://youtu.be/": false, "https://x.test/?u=http://youtu.be/1": true,
		"https://vimeo.co": false, "https://daily": false, "https://da\nly": false,
	} {
		got := OwnFilter("embed_oembed_html", S("<iframe>"), S(url), NewArray(), I(1)).String()
		if (got != "<iframe>") != wrapped {
			t.Errorf("%q: %q", url, got)
		}
	}
	if got := OwnFilter("embed_oembed_html", S(""), S("https://youtu.be/x")).String(); got != "" {
		t.Errorf("empty cache %q", got)
	}
	if got := OwnFilter("embed_oembed_html", S("<iframe>")).String(); got != "<iframe>" {
		t.Errorf("no url %q", got)
	}
	unit(t, `{}`, `is doing_filter ["the_content"]`, "true", "is has_blocks ", "true")
	if got := OwnFilter("embed_oembed_html", S("<iframe>"), S("https://youtu.be/x")).String(); got != "<iframe>" {
		t.Errorf("block content %q", got)
	}
}

func TestSetThemeInitialVersion(t *testing.T) {
	l := unit(t, `{"a":1}`)
	OwnAction("admin_init")
	if got := l.updated[ModsOption]; got.Get("initial_version").String() != Version || got.Get("a").Int() != 1 {
		t.Errorf("mods %s", EncodeJSON(got))
	}
	l = unit(t, `null`)
	OwnAction("admin_init")
	if got := l.updated[ModsOption]; got.Get("initial_version").String() != Version {
		t.Errorf("mods %s", EncodeJSON(got))
	}
	l = unit(t, `{"initial_version":"1.0.0"}`)
	OwnAction("admin_init")
	if len(l.updated) != 0 {
		t.Errorf("wrote %v", l.updated)
	}
}

func TestCommentReplyScript(t *testing.T) {
	l := unit(t, `{}`, "is is_singular ", "true", "is comments_open ", "true", "option thread_comments ", `"1"`)
	OwnAction("wp_enqueue_scripts")
	found := false
	for _, h := range l.enqueued {
		found = found || h == "comment-reply"
	}
	if !found {
		t.Errorf("enqueued %v", l.enqueued)
	}
	l = unit(t, `{"comment_form_remove_web":true}`, "get wp_get_current_commenter ", `{"comment_author":"A<b>","comment_author_email":"a@x.test","comment_author_url":""}`)
	fields := OwnFilter("comment_form_default_fields", NewArray())
	has(t, fields.Get("author").String(), `value="A&lt;b&gt;"`, "no-url-field")
	if fields.Get("url").String() != "</div>" {
		t.Errorf("url %s", fields.Get("url"))
	}
}

func TestFilterArchiveTitle(t *testing.T) {
	for _, c := range []struct {
		answers []string
		want    string
	}{
		{[]string{"is is_home ", "true", "is is_front_page ", "true", `get get_bloginfo ["name"]`, `"Site"`}, "Site"},
		{[]string{"is is_category ", "true", `get single_cat_title ["",false]`, `"Cat"`}, "Cat"},
		{[]string{"is is_tag ", "true", `get single_tag_title ["",false]`, `"Tag"`}, "Tag"},
		{[]string{"is is_author ", "true", "get get_the_author ", `"Ann"`}, "Author: Ann"},
		{[]string{"is is_day ", "true", "get get_the_date ", `"May 1"`}, "Day: May 1"},
		{[]string{"is is_month ", "true", `get get_the_date ["F Y"]`, `"May 2020"`}, "Month: May 2020"},
		{[]string{"is is_year ", "true", `get get_the_date ["Y"]`, `"2020"`}, "Year: 2020"},
		{[]string{`is is_tax [["product_cat","product_tag"]]`, "true", `get single_term_title ["",false]`, `"Shoes"`}, "Shoes"},
		{[]string{`get get_query_var ["term"]`, `"t"`, `get get_query_var ["taxonomy"]`, `"x"`, `get get_term_by ["slug","t","x"]`, `{"name":"Term"}`}, "Term"},
		{[]string{"is is_post_type_archive ", "true", `get post_type_archive_title ["",false]`, `"Books"`}, "Books"},
		{nil, "Archives"},
	} {
		unit(t, `{}`, c.answers...)
		if got := OwnFilter("get_the_archive_title", S("Archives")).String(); got != c.want {
			t.Errorf("%v: %q", c.answers, got)
		}
	}
}

func TestErrorAndHeaders(t *testing.T) {
	unit(t, `{}`, "is is_home ", "true", `is current_user_can ["publish_posts"]`, "true", `get admin_url ["post-new.php"]`, `"http://x.test/wp-admin/post-new.php"`)
	has(t, capture(errorTemplate), `<a href="http://x.test/wp-admin/post-new.php">Get started here</a>`)
	has(t, capture(pageHeader), "Nothing Found")
	has(t, capture(archiveTitle), "Nothing Found")
	unit(t, `{}`, "is is_search ", "true")
	has(t, capture(errorTemplate), "nothing matched your search")
	has(t, capture(pageHeader), "Search Results for: <span>[get_search_query]</span>")
	unit(t, `{}`, "is is_404 ", "true")
	has(t, capture(pageHeader), "Oops!")
	has(t, capture(archiveTitle), "404-page-title")
	unit(t, `{}`, "is is_archive ", "true")
	has(t, capture(pageHeader), "[the_archive_title][the_archive_description]")
	l := unit(t, `{}`, "is is_home ", "true")
	if err := json.Unmarshal([]byte(`[{"id":1}]`), &l.g.facts.Posts); err != nil {
		t.Fatal(err)
	}
	has(t, capture(pageHeader), "[single_post_title]")
	has(t, capture(archiveTitle), "post-home-title archive-title\">\n\t\t[single_post_title]")
}

func TestTaxonomyType(t *testing.T) {
	unit(t, `{}`, "get get_queried_object ", `{"taxonomy":"genre"}`, `get get_taxonomy ["genre"]`, `{"object_type":["book"]}`)
	if got := ArchivePostTypeSlug(); got != "book" {
		t.Errorf("slug %q", got)
	}
	if got := archiveTitleSlug(); got != "book" {
		t.Errorf("title slug %q", got)
	}
	unit(t, `{}`, "get get_queried_object ", `{"taxonomy":"genre"}`)
	if got := taxonomyType(); got != "" {
		t.Errorf("no object type %q", got)
	}
	unit(t, `{}`, "is is_search ", "true", `is is_post_type_archive ["product"]`, "true")
	if got := ArchivePostTypeSlug(); got != "product" {
		t.Errorf("product search %q", got)
	}
}

func TestEntryAttachment(t *testing.T) {
	unit(t, `{"search_archive_element_feature":{"enabled":true,"imageLink":false,"ratio":"","size":""}}`, "is is_search ", "true", "get get_post_type ", `"attachment"`)
	out := capture(entryAttachment)
	has(t, out, "kadence-thumbnail-ratio-2-3", "</div><!-- .post-thumbnail -->", "[wp_get_attachment_image]")
	unit(t, `{}`, "get get_post_type ", `"attachment"`)
	has(t, capture(entryAttachment), `</a><!-- .post-thumbnail -->`)
	unit(t, `{}`, "get get_post_type ", `"attachment"`, `is is_singular ["attachment"]`, "true", `get get_post_field ["post_parent"]`, "7",
		`is post_type_supports ["attachment","comments"]`, "true", "is comments_open ", "true")
	has(t, capture(entryAttachment), `<article id="post-[the_ID]"`, "[_navigation_markup]")
	unit(t, `{}`, "get get_post_type ", `"attachment"`, `is is_singular ["attachment"]`, "true", `get get_post_field ["post_parent"]`, "7",
		`print previous_image_link [false]`, `""`, `print next_image_link [false]`, `""`)
	if out := capture(entryAttachment); strings.Contains(out, "_navigation_markup") {
		t.Errorf("navigation without links: %q", out)
	}
}

func TestEntryParts(t *testing.T) {
	unit(t, `{"social_links_open_new_tab":true,"post_footer_area_boxed":true,"post_author_box_link":true}`,
		`get get_the_author_meta ["occupation"]`, `"Writer"`, `get get_the_author_meta ["facebook"]`, `"https://fb.test/a"`)
	has(t, capture(entryAuthor), "content-bg entry-content-wrap entry", "[get_the_author_posts_link]", "entry-author-occupation", `target="_blank"`, "fb.test")
	unit(t, `{"attachment_feature_ratio":"1-1"}`, "get get_post_type ", `"attachment"`, `is wp_attachment_is ["audio"]`, "true",
		`is post_type_supports ["attachment:audio","thumbnail"]`, "true", "is has_post_thumbnail ", "true")
	has(t, capture(entryThumbnail), `class="post-thumbnail"`)
	unit(t, `{}`, "get get_post_type ", `"attachment"`, `is wp_attachment_is ["video"]`, "true")
	if out := capture(entryThumbnail); out != "" {
		t.Errorf("video without support %q", out)
	}
}

func TestBreadcrumbs(t *testing.T) {
	type c struct {
		mods    string
		answers []string
		want    []string
	}
	for _, c := range []c{
		{`{"breadcrumb_engine":"yoast"}`, nil, nil},
		{`{"breadcrumb_home_icon":true}`, []string{"is is_404 ", "true", `get get_query_var ["paged"]`, "2"}, []string{"kadence-bc-home-icon", "Error 404", " - Page 2"}},
		{`{}`, []string{"is is_home ", "true", "option page_for_posts ", `"5"`}, []string{"[get_the_title]"}},
		{`{}`, []string{"is is_attachment ", "true", "get get_queried_object_id ", "9", `get get_post_ancestors [9]`, "[3,4]"}, []string{"[get_permalink]"}},
		{`{}`, []string{"is is_day ", "true", "is is_date ", "true", `get get_the_time ["Y"]`, `"2020"`}, []string{"[get_year_link]", "[get_month_link]"}},
		{`{}`, []string{"is is_month ", "true", "is is_date ", "true", `get get_the_time ["Y"]`, `"2020"`}, []string{"[get_year_link]"}},
		{`{}`, []string{"is is_tag ", "true", "get get_queried_object ", `{"name":"Tagged"}`}, []string{"Tagged"}},
		{`{}`, []string{"is is_author ", "true", "get get_queried_object ", `{"data":{"display_name":"Ann"}}`}, []string{"Ann"}},
		{`{}`, []string{"is is_tax ", "true", "get get_queried_object ", `{"name":"Genre"}`}, []string{"Genre"}},
		{`{}`, []string{"is is_archive ", "true"}, []string{"[get_the_archive_title]"}},
		{`{}`, []string{"is is_singular ", "true", "get get_post_type ", `"book"`, `get get_post_types [{"has_archive":true,"_builtin":false},"names"]`, `["book"]`,
			`get get_post_type_object ["book"]`, `{"labels":{"name":"Books"}}`}, []string{"Books"}},
		{`{}`, []string{"is is_singular ", "true", "get get_post_type ", `"page"`}, []string{"[get_the_title]"}},
		{`{}`, []string{"is is_front_page ", "true"}, nil},
	} {
		unit(t, c.mods, c.answers...)
		out := capture(func() { PrintBreadcrumb(Map("show_title", true, "color_style", "color:red")) })
		if c.want == nil && out != "" {
			t.Errorf("%v: %q", c.answers, out)
		}
		has(t, out, c.want...)
	}

	unit(t, `{}`, "is is_category ", "true", "get get_queried_object_id ", "3", `get get_ancestors [3,"category"]`, "[1,2]",
		"get get_queried_object ", `{"name":"Cat"}`)
	for _, page := range []V{I(5), S("archive"), S("https://x.test/blog/"), S("none"), S("nope")} {
		has(t, GetBreadcrumb(Map("blog_id", page)), "Cat")
	}
	unit(t, `{}`, "is is_tax ", "true", `is is_tax ["staff-group"]`, "true", "get get_queried_object ", `{"name":"Team"}`, "print get_page_link [5]", `""`)
	has(t, GetBreadcrumb(Map("staff_id", 5)), "Team")
	for u, ok := range map[string]bool{"https://x.test/": true, "x.test": false, "://x": false, "h_t://x": false, "https:///x": false, "https://a b": false} {
		if validURL(u) != ok {
			t.Errorf("validURL(%q)", u)
		}
	}
}

func TestTermSeparators(t *testing.T) {
	for _, c := range [][3]string{{"dot", "pill", " "}, {"dot", "normal", " &middot; "}, {"slash", "", " / "}, {"dash", "", " - "}, {"vline", "", " | "}} {
		if got := termSeparator(c[0], c[1]); got != c[2] {
			t.Errorf("%v: %q", c, got)
		}
	}
	unit(t, `{"post_archive_element_categories":{"enabled":true,"taxonomy":"post_tag"}}`, "get get_post_type ", `"post"`, `is has_term ["","post_tag"]`, "true")
	has(t, capture(loopTaxonomies), "[get_the_term_list]", "category-style-normal")
}

func TestMetaItems(t *testing.T) {
	all := `{"enabled":true,"divider":"dash","author":true,"authorLink":false,"authorImage":true,"authorImageSize":30,"date":true,` +
		`"dateTime":true,"dateUpdated":true,"dateUpdatedTime":true,"dateUpdatedDifferent":true,"categories":true,"comments":false}`
	page := []string{"get get_post_type ", `"page"`, `is post_type_supports ["page","author"]`, "true",
		`get get_the_time ["U"]`, "100", `get get_the_modified_time ["U"]`, "1000"}
	unit(t, `{"page_archive_element_meta":`+all+`}`, page...)
	has(t, capture(func() { meta(loopMeta) }), "itemprop=\"datePublished\">", `<span class="updated-on">`, `<span class="author-image">[get_avatar]</span>`)
	unit(t, `{"page_title_element_meta":`+all+`}`, page...)
	has(t, capture(func() { meta(titleMeta) }), `<span class="author-image">[get_avatar]</span>`)
	unit(t, `{"page_archive_element_meta":{"enabled":true,"author":false,"date":false}}`, page...)
	if out := capture(func() { meta(loopMeta) }); out != "" {
		t.Errorf("no items %q", out)
	}
	if absint(I(-3)) != 3 || absint(I(4)) != 4 {
		t.Error("absint")
	}
}

func TestTitleParts(t *testing.T) {
	unit(t, `{"product_content_element_title":{"enabled":false}}`, `is is_singular ["product"]`, "true")
	if out, _ := Render("template-parts/title/above_title.php"); out != "[the_title]" {
		t.Errorf("above title %q", out)
	}
	for _, file := range []string{"title/description", "title/excerpt", "title/info", "title/search", "archive-title/search", "content/entry_meta"} {
		Render("template-parts/" + file + ".php")
	}
	unit(t, `{}`, "is is_tag ", "true")
	if out, _ := Render("template-parts/archive-title/description.php"); out != "[the_archive_description]" {
		t.Errorf("archive description %q", out)
	}
	unit(t, `{}`, `get get_post_thumbnail_id `, "4", "is has_post_thumbnail ", "true", "get get_post_type ", `"post"`,
		`is post_type_supports ["post","thumbnail"]`, "true")
	if got := titleAlt(S("")); !got.IsNull() {
		t.Errorf("alt %s", got)
	}
	site.values["current_post"] = I(0)
	has(t, capture(entryThumbnail), `class="post-thumbnail"`)
}

func TestSocialLinks(t *testing.T) {
	answers := []string{}
	for _, s := range authorSocials {
		answers = append(answers, `get get_the_author_meta ["`+s+`"]`, `"https://`+s+`.test/a"`)
	}
	unit(t, `{}`, answers...)
	has(t, capture(entryAuthor), "X formerly Twitter", "instagram.test", `target="_self"`)
}

func TestArchiveParts(t *testing.T) {
	for cols, want := range map[string]string{"1": "item-image-style-beside", "3": "grid-lg-col-3"} {
		unit(t, `{"book_archive_columns":"`+cols+`","book_archive_item_image_placement":"beside"}`, "get get_post_type ", `"book"`)
		if got := classes(ArchiveContainerClasses()); !strings.Contains(got, "book-archive") || !strings.Contains(got, want) {
			t.Errorf("columns %s: %q", cols, got)
		}
	}
	unit(t, `{"post_archive_element_feature":{"enabled":false}}`, "get get_post_type ", `"post"`, `is post_type_supports ["post","thumbnail"]`, "true",
		"is has_post_thumbnail ", "true", "get get_queried_object ", `{"taxonomy":"genre"}`, `get get_taxonomy ["genre"]`, `{"object_type":[]}`)
	if out := capture(loopThumbnail); out != "" {
		t.Errorf("thumbnail off %q", out)
	}
	if got := titleAlt(S("Alt")); got.String() != "Alt" {
		t.Errorf("alt %s", got)
	}
	if got := taxonomyType(); got != "" {
		t.Errorf("no object type %q", got)
	}
	related, _ := Render("template-parts/content/entry-related.php")
	has(t, related, "entry-content-wrap")
	unit(t, `{}`, "is have_posts ", "false")
	Render("single.php")
}
