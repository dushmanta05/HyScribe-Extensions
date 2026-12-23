// SPDX-License-Identifier: AGPL-3.0-or-later

package biz

import (
	"errors"
	"strings"
)

// Files are the theme's PHP templates, which the host's hierarchy and part lookups pick from.
var Files = []string{
	"index.php",
	"header.php",
	"footer.php",
	"sidebar.php",
	"comments.php",
	"searchform.php",
	"template-parts/404.php",
	"template-parts/archive.php",
	"template-parts/footer.php",
	"template-parts/header.php",
	"template-parts/search.php",
	"template-parts/single.php",
}

// Render prints the template file the host picked, as PHP includes it.
func Render(h Host, file string) (string, error) {
	p := &page{h: h}
	switch file {
	case "index.php":
		p.index()
	case "header.php":
		p.header()
	case "footer.php":
		p.footer()
	case "sidebar.php":
	case "comments.php":
		p.comments()
	case "searchform.php":
		p.searchform()
	case "template-parts/header.php":
		p.headerPart()
	case "template-parts/footer.php":
		p.footerPart()
	case "template-parts/single.php":
		p.single()
	case "template-parts/archive.php":
		p.archive()
	case "template-parts/search.php":
		p.search()
	case "template-parts/404.php":
		p.notFound()
	default:
		return "", errors.New("no template " + file)
	}
	return p.b.String(), p.err
}

// page writes a template's output; the first failed call stops the rest.
type page struct {
	h   Host
	b   strings.Builder
	err error
}

func (p *page) s(parts ...string) {
	for _, s := range parts {
		p.b.WriteString(s)
	}
}

func (p *page) fail(err error) {
	if p.err == nil {
		p.err = err
	}
}

// tagError names the template tag a host refused, for the host's log.
type tagError struct {
	name string
	err  error
}

func (e tagError) Error() string { return e.name + ": " + e.err.Error() }
func (e tagError) Unwrap() error { return e.err }

func (p *page) failed(name string, err error) {
	if err != nil {
		p.fail(tagError{name, err})
	}
}

// tag is the output of a template tag, "" once a call has failed.
func (p *page) tag(name string, args ...Value) string {
	if p.err != nil {
		return ""
	}
	out, err := p.h.Print(name, args...)
	p.failed(name, err)
	return out
}

func (p *page) is(name string, args ...Value) bool {
	if p.err != nil {
		return false
	}
	yes, err := p.h.Is(name, args...)
	p.failed(name, err)
	return yes
}

func (p *page) get(name string, args ...Value) Value {
	if p.err != nil {
		return Value{}
	}
	v, err := p.h.Get(name, args...)
	p.failed(name, err)
	return v
}

func (p *page) setting(name string) bool {
	if p.err != nil {
		return false
	}
	on, err := settingOn(p.h, name)
	p.failed("get_option", err)
	return on
}

func (p *page) filterOn(hook string, v bool) bool {
	return p.err == nil && Truthy(p.h.Filter(hook, B(v)))
}

// render prints a file the host named, as PHP includes it.
func (p *page) render(file string) {
	if file == "" || p.err != nil {
		return
	}
	out, err := Render(p.h, file)
	p.fail(err)
	p.s(out)
}

func (p *page) part(slug string) { p.render(p.h.Part(TemplatePart, slug)) }

func (p *page) escURL(url string) string { return p.tag("esc_url", T(url)) }

func (p *page) homeURL() string { return p.escURL(p.tag("home_url", T("/"))) }

func (p *page) tr(text string) string { return p.h.Translate(text, "") }

func (p *page) index() {
	p.render(p.h.Part(Header, "header"))
	switch {
	case p.is("is_singular"):
		p.part("template-parts/single")
	case p.is("is_archive") || p.is("is_home"):
		p.part("template-parts/archive")
	case p.is("is_search"):
		p.part("template-parts/search")
	default:
		p.part("template-parts/404")
	}
	p.render(p.h.Part(Footer, "footer"))
}

func (p *page) header() {
	viewport := p.h.Filter("hello-plus-theme/viewport_content", T("width=device-width, initial-scale=1"))
	skip := p.filterOn("hello-plus-theme/enable_skip_link", !p.setting("skip_link"))
	url := p.h.Filter("hello-plus-theme/skip_link_url", T("#content"))
	p.s("<!doctype html>\n<html ", p.tag("language_attributes"), ">\n<head>\n\t<meta charset=\"",
		p.tag("bloginfo", T("charset")), "\">\n\t<meta name=\"viewport\" content=\"",
		EscHTML(PHPString(viewport)), "\">\n\t<link rel=\"profile\" href=\"https://gmpg.org/xfn/11\">\n\t",
		p.tag("wp_head"), "</head>\n<body ", p.tag("body_class"), ">\n\n", p.tag("wp_body_open"), "\n")
	if skip {
		p.s("<a class=\"skip-link screen-reader-text\" href=\"", p.escURL(PHPString(url)), "\">",
			EscHTMLTranslated(p.h, "Skip to content"), "</a>\n")
	}
	p.s("\n")
	if p.filterOn("hello-plus-theme/display-default-header", true) {
		p.part("template-parts/header")
	}
}

func (p *page) footer() {
	if p.filterOn("hello-plus-theme/display-default-footer", true) {
		p.part("template-parts/footer")
	}
	p.s("\n", p.tag("wp_footer"), "\n</body>\n</html>\n")
}

// menu is wp_nav_menu() of a location with echo false, "" for none.
func (p *page) menu(location string) string {
	return p.tag("wp_nav_menu", J(`{"theme_location":`+Quote(location)+`,"fallback_cb":false,"container":false,"echo":false}`))
}

func (p *page) headerPart() {
	name := p.tag("get_bloginfo", T("name"))
	tagline := p.tag("get_bloginfo", T("description"), T("display"))
	nav := p.menu("menu-1")
	p.s("\n<header id=\"site-header\" class=\"site-header\">\n\n\t<div class=\"site-branding\">\n\t\t")
	switch {
	case p.is("has_custom_logo"):
		p.s(p.tag("the_custom_logo"))
	case Truthy(T(name)):
		p.s("\t\t\t<div class=\"site-title\">\n\t\t\t\t<a href=\"", p.homeURL(), "\" title=\"",
			EscHTML(p.tr("Home")), "\" rel=\"home\">\n\t\t\t\t\t", EscHTML(name),
			"\t\t\t\t</a>\n\t\t\t</div>\n\t\t\t")
		if Truthy(T(tagline)) {
			p.s("\t\t\t<p class=\"site-description\">\n\t\t\t\t", EscHTML(tagline), "\t\t\t</p>\n\t\t\t")
		}
		p.s("\t\t")
	}
	p.s("\t</div>\n\n\t")
	if nav != "" {
		p.s("\t\t<nav class=\"site-navigation\" aria-label=\"", EscHTML(p.tr("Main menu")), "\">\n\t\t\t",
			nav, "\t\t</nav>\n\t")
	}
	p.s("</header>\n")
}

func (p *page) footerPart() {
	nav := p.menu("menu-2")
	p.s("<footer id=\"site-footer\" class=\"site-footer\">\n\t")
	if nav != "" {
		p.s("\t\t<nav class=\"site-navigation\" aria-label=\"", EscHTML(p.tr("Footer menu")), "\">\n\t\t\t",
			nav, "\t\t</nav>\n\t")
	}
	p.s("</footer>\n")
}

func (p *page) single() {
	for p.err == nil && p.h.HavePosts() {
		p.h.ThePost()
		p.s("\n<main id=\"content\" ", p.tag("post_class", T("site-main")), ">\n\n\t")
		if p.filterOn("hello-plus-theme/page_title", !p.setting("page_title")) {
			p.s("\t\t<div class=\"page-header\">\n\t\t\t",
				p.tag("the_title", T(`<h1 class="entry-title">`), T("</h1>")), "\t\t</div>\n\t")
		}
		p.s("\n\t<div class=\"page-content\">\n\t\t", p.tag("the_content"), "\n\t\t", p.tag("wp_link_pages"), "\n\t\t")
		if p.is("has_tag") {
			before := `<span class="tag-links">` + EscHTMLTranslated(p.h, "Tagged ")
			p.s("\t\t<div class=\"post-tags\">\n\t\t\t", p.tag("the_tags", T(before), T(", "), T("</span>")),
				"\t\t</div>\n\t\t")
		}
		p.s("\t</div>\n\n\t")
		if file := p.get("comments_template"); file.Kind == Text {
			p.render(file.S)
		}
		p.s("\n</main>\n\n\t")
	}
}

func (p *page) comments() {
	if !p.is("post_type_supports", p.get("get_post_type"), T("comments")) {
		return
	}
	have := p.is("have_comments")
	if !have && !p.is("comments_open") {
		return
	}
	if p.is("comments_open") {
		threaded, _, err := p.h.Option("thread_comments")
		p.failed("get_option", err)
		if Truthy(threaded) && p.err == nil {
			p.failed("wp_enqueue_script", p.h.EnqueueScript("comment-reply"))
		}
	}
	p.s("<section id=\"comments\" class=\"comments-area\">\n\n\t")
	if have {
		p.s("\t\t<h2 class=\"title-comments\">\n\t\t\t", p.commentsTitle(), "\t\t</h2>\n\n\t\t")
		nav := p.tag("the_comments_navigation")
		p.s(nav, "\n\t\t<ol class=\"comment-list\">\n\t\t\t",
			p.tag("wp_list_comments", J(`{"style":"ol","short_ping":true,"avatar_size":42}`)),
			"\t\t</ol>\n\n\t\t", p.tag("the_comments_navigation"), "\n\t")
	}
	p.s("\n\t", p.tag("comment_form", J(`{"title_reply_before":"<h2 id=\"reply-title\" class=\"comment-reply-title\">","title_reply_after":"</h2>"}`)),
		"\n</section>\n")
}

func (p *page) commentsTitle() string {
	number := p.get("get_comments_number")
	if number.Kind == Text && number.S == "1" {
		return EscHTML(p.h.Translate("One Response", "comments title"))
	}
	n := PHPInt(number)
	count := uint64(0)
	if n > 0 {
		count = uint64(n)
	}
	label := EscHTML(p.h.Plural("%s Response", "%s Responses", count, "comments title"))
	return sprintf(label, EscHTML(numberFormat(n)))
}

// searchForm is get_search_form(): the theme's searchform.php with the
// arguments the host answers, through the get_search_form filter.
func (p *page) searchForm() {
	args := p.get("get_search_form")
	if p.err != nil {
		return
	}
	if args.Kind != JSON {
		p.s(PHPString(args))
		return
	}
	form, err := Render(p.h, "searchform.php")
	if p.fail(err); err != nil {
		return
	}
	if out := p.h.Filter("get_search_form", T(form), args); out.Kind == Text {
		form = out.S
	}
	p.s(form)
}

func (p *page) searchform() {
	p.s("<form role=\"search\" method=\"get\" class=\"search-form\" action=\"", p.homeURL(), "\">\n\t<label>\n\t\t<span class=\"screen-reader-text\">",
		EscHTML(p.h.Translate("Search for:", "label")), "</span>\n\t\t<input type=\"search\" class=\"search-field\" placeholder=\"",
		EscHTML(p.h.Translate("Search\u2026", "placeholder")), "\" value=\"", p.tag("get_search_query"),
		"\" name=\"s\"/>\n\t</label>\n\t<button type=\"submit\" class=\"search-submit\"\n\t\t\taria-label=\"",
		EscHTML(p.h.Translate("Search", "submit button")), "\">\n"+
			"\t\t<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"20\" viewBox=\"0 0 24 24\" fill=\"none\" stroke=\"currentColor\" stroke-width=\"2\" stroke-linecap=\"round\" stroke-linejoin=\"round\">\n"+
			"\t\t\t<circle cx=\"11\" cy=\"11\" r=\"8\"></circle>\n"+
			"\t\t\t<line x1=\"21\" y1=\"21\" x2=\"16.65\" y2=\"16.65\"></line>\n"+
			"\t\t</svg>\n\t\t<span class=\"screen-reader-text\">",
		EscHTML(p.h.Translate("Search", "submit button")), "</span>\n\t</button>\n</form>\n")
}

func (p *page) pageTitle() bool { return p.filterOn("hello-plus-theme/page_title", true) }

func (p *page) archive() {
	p.s("<main id=\"content\" class=\"site-main\">\n\n\t")
	if p.pageTitle() {
		p.s("\t\t<div class=\"page-header\">\n\t\t\t",
			p.tag("the_archive_title", T(`<h1 class="entry-title">`), T("</h1>")),
			p.tag("the_archive_description", T(`<p class="archive-description">`), T("</p>")),
			"\t\t</div>\n\t")
	}
	p.s("\n\t<div class=\"page-content\">\n\t\t")
	for p.err == nil && p.h.HavePosts() {
		p.h.ThePost()
		link := p.tag("get_permalink")
		p.s("\t\t\t<article class=\"post\">\n\t\t\t\t<h2 class=\"entry-title\"><a href=\"", p.escURL(link), "\">",
			p.kses(p.tag("get_the_title")), "</a></h2>")
		if p.is("has_post_thumbnail") {
			p.s("<a href=\"", p.escURL(link), "\">", p.tag("get_the_post_thumbnail", Value{}, T("large")), "</a>")
		}
		p.s(p.tag("the_excerpt"), "\t\t\t</article>\n\t\t")
	}
	p.s("\t</div>\n\n\t")
	if PHPInt(p.get("max_num_pages")) > 1 {
		previous, next := "&larr;", "&rarr;"
		if p.is("is_rtl") {
			previous, next = next, previous
		}
		label := func(text, arrow string) string {
			return sprintf(EscHTMLTranslated(p.h, text), `<span class="meta-nav">`+arrow+`</span>`)
		}
		p.s("\t\t<nav class=\"pagination\">\n\t\t\t<div class=\"nav-previous\">",
			p.tag("previous_posts_link", T(label("%s Previous", previous))),
			"</div>\n\t\t\t<div class=\"nav-next\">",
			p.tag("next_posts_link", T(label("Next %s", next))), "</div>\n\t\t</nav>\n\t")
	}
	p.s("\n</main>\n")
}

func (p *page) kses(s string) string {
	if p.err != nil {
		return ""
	}
	v, err := p.h.Context("wp_kses_post", T(s))
	p.failed("wp_kses_post", err)
	return v.S
}

const (
	arrowRight = `<svg xmlns="http://www.w3.org/2000/svg" width="22" height="22" viewBox="0 0 22 22" fill="none"><path d="M8.89626 5.5L7.60376 6.7925L11.8021 11L7.60376 15.2075L8.89626 16.5L14.3963 11L8.89626 5.5Z" fill="#0C0D0E"/></svg>`
	arrowLeft  = `<svg xmlns="http://www.w3.org/2000/svg" width="22" height="22" viewBox="0 0 22 22" fill="none"><path d="M13.1037 5.5L14.3962 6.7925L10.1979 11L14.3962 15.2075L13.1037 16.5L7.6037 11L13.1037 5.5Z" fill="#0C0D0E"/></svg>`
)

// foundPosts is $wp_query->found_posts. A host that does not serve it still
// gives the count on a search of one page, by counting the loop.
func (p *page) foundPosts() int64 {
	if p.err != nil {
		return 0
	}
	v, err := p.h.Get("found_posts")
	if err == nil {
		return PHPInt(v)
	}
	if PHPInt(p.get("max_num_pages")) > 1 {
		p.failed("found_posts", err)
		return 0
	}
	var n int64
	for p.h.HavePosts() {
		p.h.ThePost()
		n++
	}
	p.h.RewindPosts()
	return n
}

func (p *page) search() {
	found := p.foundPosts()
	term := p.tag("get_search_query")
	p.s("<main id=\"content\" class=\"site-main\">\n\t")
	p.searchForm()
	p.s("\t<div class=\"page-content\">\n\t\t")
	if p.pageTitle() {
		count := sprintf(p.h.Plural("%d result", "%d results", uint64(max(found, 0)), ""), numberFormat(found))
		text := sprintf(p.tr("%1$s found for %2$s"), count, "<span>"+term+"</span>")
		p.s("\t\t\t<div class=\"page-header\">\n\t\t\t\t<h1 class=\"entry-title\">\n\t\t\t\t\t", p.kses(text),
			"\t\t\t\t</h1>\n\t\t\t</div>\n\n\t\t")
	}
	p.s("\t\t<div class=\"posts-container\">\n\t\t\t")
	if p.err == nil && p.h.HavePosts() {
		for p.err == nil && p.h.HavePosts() {
			p.h.ThePost()
			link := p.escURL(p.tag("get_permalink"))
			p.s("\t\t\t\t\t<article class=\"post\">\n\t\t\t\t\t\t<h2 class=\"entry-title\">\n\t\t\t\t\t\t\t<a href=\"", link,
				"\">\n\t\t\t\t\t\t\t\t", p.kses(p.tag("get_the_title")), "\t\t\t\t\t\t\t</a>\n\t\t\t\t\t\t</h2>\n\t\t\t\t\t\t")
			if p.is("has_post_thumbnail") {
				p.s("\t\t\t\t\t\t\t<a href=\"", link, "\">\n\t\t\t\t\t\t\t\t",
					p.tag("get_the_post_thumbnail", Value{}, T("large")), "\t\t\t\t\t\t\t</a>\n\t\t\t\t\t\t")
			}
			p.s("\t\t\t\t\t\t", p.tag("the_excerpt"), "\t\t\t\t\t</article>\n\t\t\t\t\t")
		}
	} else {
		p.s("\t\t\t\t<p>\n\t\t\t\t\t", EscHTMLTranslated(p.h, "It seems we can't find what you're looking for."),
			"\t\t\t\t</p>\n\t\t\t")
	}
	p.s("\t\t</div>\n\t\t")
	if PHPInt(p.get("max_num_pages")) > 1 {
		previous, next := arrowLeft, arrowRight
		if p.is("is_rtl") {
			previous, next = next, previous
		}
		text := func(arrow, label string) string {
			return sprintf("%1$s %2$s", `<span class="meta-nav">`+arrow+`</span>`,
				`<span class="screen-reader-text">`+p.tr(label)+`</span>`)
		}
		args := `{"mid_size":2,"prev_text":` + Quote(text(previous, "Previous")) + `,"next_text":` +
			Quote(text(next, "Next")) + `,"class":"ehp-pagination"}`
		p.s(p.tag("the_posts_pagination", J(args)))
	}
	p.s("\t</div>\n</main>\n")
}

func (p *page) notFound() {
	p.s("<main id=\"content\" class=\"site-main\">\n\n\t")
	if p.pageTitle() {
		p.s("\t\t<div class=\"page-header\">\n\t\t\t<p class=\"sub-heading\">\n\t\t\t\t", EscHTMLTranslated(p.h, "404"),
			"\t\t\t</p>\n\t\t\t<h1 class=\"entry-title\">\n\t\t\t\t", EscHTMLTranslated(p.h, "We can't find that page"),
			"\t\t\t</h1>\n\t\t</div>\n\t")
	}
	p.s("\n\t<div class=\"page-content\">\n\t\t<p>\n\t\t\t")
	link := ""
	if p.err == nil {
		v, err := p.h.Context("wp_kses", T(p.tr(`Try searching or <a href="%s">return to homepage</a>.`)), T(`{"a":{"href":[]}}`))
		p.failed("wp_kses", err)
		link = v.S
	}
	p.s(sprintf(link, p.homeURL()), "\t\t</p>\n\t\t")
	p.searchForm()
	p.s("\t</div>\n\n</main>\n")
}
