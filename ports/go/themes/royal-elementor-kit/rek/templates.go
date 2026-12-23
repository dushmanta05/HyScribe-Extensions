// SPDX-License-Identifier: AGPL-3.0-or-later

package rek

import (
	"errors"
	"strings"
)

// Files are the theme's PHP templates, which the host's hierarchy and part lookups pick from.
var Files = []string{
	"index.php",
	"single.php",
	"page.php",
	"404.php",
	"header.php",
	"footer.php",
	"comments.php",
	"sidebar.php",
}

// Render prints the template file the host picked, as PHP includes it.
func Render(h Host, file string) (string, error) {
	p := &page{h: h}
	switch file {
	case "index.php":
		p.index()
	case "single.php":
		p.single()
	case "page.php":
		p.page()
	case "404.php":
		p.notFound()
	case "header.php":
		p.header()
	case "footer.php":
		p.footer()
	case "comments.php":
		p.comments()
	case "sidebar.php":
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

// s writes PHP's inline text: the theme's files end their lines with CRLF,
// which PHP prints as they are.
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

func (p *page) option(name string) Value {
	if p.err != nil {
		return Value{}
	}
	v, ok, err := p.h.Option(name)
	p.failed("get_option", err)
	if !ok {
		return B(false)
	}
	return v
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

func (p *page) getHeader() { p.render(p.h.Part(Header, "header")) }
func (p *page) getFooter() { p.render(p.h.Part(Footer, "footer")) }

func (p *page) esc(text string) string { return escTr(p.h, text) }

// theID is the_ID(), which prints get_the_ID().
func (p *page) theID() string { return PHPString(p.get("get_the_ID")) }

func (p *page) header() {
	p.s("<!DOCTYPE html>\r\n<html ", p.tag("language_attributes"), ">\r\n<head>\r\n\t<meta charset=\"",
		p.tag("bloginfo", T("charset")), "\">\r\n\t<meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" />\r\n",
		"\t<link rel=\"profile\" href=\"https://gmpg.org/xfn/11\">\r\n\r\n", p.tag("wp_head"), "</head>\r\n\r\n<body ",
		p.tag("body_class"), ">\r\n\t", p.tag("wp_body_open"),
		"\r\n\r\n\t<!-- Page Wrapper -->\r\n\t<div id=\"page-wrap\">\r\n\r\n\t<a class=\"skip-link screen-reader-text\" href=\"#skip-link-target\">",
		tr(p.h, "Skip to content"), "</a>\r\n\r\n\t<header id=\"site-header\" class=\"site-header\" role=\"banner\">\r\n\r\n\t\t<div class=\"site-logo\">\r\n\t\t\t")
	if p.is("has_custom_logo") {
		p.s(p.tag("the_custom_logo"))
	} else if name := p.tag("get_bloginfo", T("name")); Truthy(T(name)) {
		p.s("\r\n\t\t\t\t<h1 class=\"site-title\">\r\n\t\t\t\t\t<a href=\"", p.tag("esc_url", T(p.tag("home_url", T("/")))),
			"\" title=\"", p.esc("Home"), "\" rel=\"home\">\r\n\t\t\t\t\t\t", EscHTML(name),
			"\t\t\t\t\t</a>\r\n\t\t\t\t</h1>\r\n\r\n\t\t\t\t")
		if tagline := p.tag("get_bloginfo", T("description"), T("display")); Truthy(T(tagline)) {
			p.s("\t\t\t\t<p class=\"site-description\">\r\n\t\t\t\t\t", EscHTML(tagline), "\t\t\t\t</p>\r\n\t\t\t\t")
		}
		p.s("\r\n\t\t\t")
	}
	p.s("\t\t</div>\r\n\r\n\t\t")
	if p.is("has_nav_menu", T("main")) {
		p.s("\t\t<nav class=\"main-navigation\" role=\"navigation\">\r\n\t\t\t",
			p.tag("wp_nav_menu", J(`{"theme_location":"main","menu_class":"rek-menu"}`)), "\t\t</nav>\r\n\t\t")
	}
	p.s("\r\n\t</header>")
}

// ThemeName is the parent theme's Name header.
const ThemeName = "Royal Elementor Kit"

// AuthorLink is the parent theme's Author header as WP_Theme displays it.
const AuthorLink = `<a href="https://royal-elementor-addons.com/">WP Royal</a>`

// errChildAuthor stops a child theme's footer: the host gives no theme's Author.
var errChildAuthor = errors.New("failed: wp_get_theme()->Author of a child theme is not served by this host")

// theme is wp_get_theme()'s Name, for this theme only. A host that does not
// serve wp_get_theme() tells it by the stylesheet option.
func (p *page) theme() string {
	v, err := p.h.Context("wp_get_theme")
	name, _ := member(v.S, "Name")
	stylesheet, _ := member(v.S, "Stylesheet")
	if err != nil && strings.Contains(err.Error(), "not served") {
		err, name = nil, T(ThemeName)
		stylesheet = p.option("stylesheet")
	}
	p.failed("wp_get_theme", err)
	if p.err == nil && PHPString(stylesheet) != Slug {
		p.failed("wp_get_theme", errChildAuthor)
	}
	return PHPString(name)
}

func (p *page) footer() {
	p.s("\t\t<!-- Page Footer -->\r\n\t\t<footer id=\"page-footer\">\r\n\r\n\t\t\t<div class=\"footer-copyright\">\r\n\t\t\t\t\r\n\t\t\t\t<div class=\"credit\">\r\n\t\t\t\t\t")
	if p.err == nil {
		name := p.theme()
		p.s(sprintf(tr(p.h, `%1$s Theme by <a href="%2$s">%3$s.</a>`), EscHTML(name),
			p.tag("esc_url", T("https://royal-elementor-addons.com/")), AuthorLink))
	}
	p.s("\t\t\t\t</div>\r\n\r\n\t\t\t</div>\r\n\t\t\t\r\n\t\t</footer><!-- #page-footer -->\r\n\r\n\t</div><!-- #page-wrap -->\r\n\r\n",
		p.tag("wp_footer"), "\r\n</body>\r\n</html>")
}

// time is the_time( get_option( 'date_format' ) ).
func (p *page) time() string { return p.tag("the_time", p.option("date_format")) }

// popup is the theme's comments_popup_link() call.
func (p *page) popup() string {
	return p.tag("comments_popup_link", T(p.esc("0 Comments")), T(p.esc("1 Comment")),
		T("% "+p.esc("Comments")), T("post-comments"))
}

// categories is the post-categories line of index.php and single.php.
func (p *page) categories() string {
	return `<div class="post-categories">` + PHPString(p.get("get_the_category_list", T(",&nbsp;&nbsp;"))) + ` </div>`
}

func (p *page) index() {
	p.getHeader()
	p.s("\r\n<!-- Main Container -->\r\n<div class=\"main-container\" id=\"skip-link-target\">\r\n\t\r\n\t")
	if p.err == nil && p.h.HavePosts() {
		for p.err == nil && p.h.HavePosts() {
			p.h.ThePost()
			link := p.tag("esc_url", T(p.tag("get_permalink")))
			p.s("\t\t\t<article id=\"post-", p.theID(), "\" ", p.tag("post_class", T("re-theme-post")), ">\r\n\t\t\t\t\r\n",
				"\t\t\t\t<div class=\"post-media\">\r\n\t\t\t\t\t<a href=\"", link, "\"></a>\r\n\t\t\t\t\t", p.tag("the_post_thumbnail"),
				"\t\t\t\t</div>\r\n\r\n\t\t\t\t<header class=\"post-header\">\r\n\r\n\t\t\t\t\t<h2 class=\"post-title\">\r\n",
				// esc_url( get_the_permalink() ) is not echoed: the link is empty, as in PHP.
				"\t\t\t\t\t\t<a href=\"\">", p.tag("the_title"), "</a>\r\n\t\t\t\t\t</h2>\r\n\r\n\t\t\t \t\t", p.categories(),
				"\r\n\t\t\t\t</header>\r\n\r\n\t\t\t\t<div class=\"post-content\">\r\n\t\t\t\t\t", p.tag("the_excerpt"),
				"\t\t\t\t</div>\r\n\r\n\t\t\t\t<footer class=\"post-footer\">\r\n\t\t\t\t\t<div class=\"post-meta\">\r\n",
				"\t\t\t\t\t\t<span class=\"post-date\">", p.time(), "</span>\r\n\t\t\t\t\t\t<span class=\"meta-sep\">/</span>\r\n\t\t\t\t\t\t",
				p.popup(), "\r\n\t\t\t\t\t</div>\r\n\r\n\t\t\t\t\t<div class=\"read-more\">\r\n\t\t\t\t\t\t<a href=\"", link, "\">",
				p.esc("read more"), "</a>\r\n\t\t\t\t\t</div>\r\n\r\n\t\t\t\t</footer>\r\n\r\n\t\t\t</article>\r\n\t\t\r\n\t\t\t")
		}
	} else {
		p.s("\r\n\t<div class=\"no-result-found\">\r\n\t\t<h3>", p.esc("Nothing Found!"), "</h3>\r\n\t\t<p>",
			p.esc("Sorry, but nothing matched your search terms. Please try again with some different keywords."),
			"</p>\r\n\t\t<div class=\"ashe-widget widget_search\">\r\n\t\t\t", p.tag("get_search_form"),
			"\t\t</div>\r\n\t</div>\r\n\r\n\t")
	}
	p.s(p.tag("the_posts_pagination"), "\r\n</div><!-- .main-container -->\r\n\r\n")
	p.getFooter()
}

// linkPages is the theme's wp_link_pages() call. A host that does not serve
// the arguments is asked without them: PHP prints nothing for a post of one
// page either way, and anything else still fails.
func (p *page) linkPages() string {
	if p.err != nil {
		return ""
	}
	args := J(`{"before":` + Quote(`<p class="single-pagination">`+p.esc("Pages:")) + `,"after":"</p>"}`)
	out, err := p.h.Print("wp_link_pages", args)
	if err == nil || !strings.Contains(err.Error(), "not served") {
		p.failed("wp_link_pages", err)
		return out
	}
	if plain, again := p.h.Print("wp_link_pages"); again == nil && plain == "" {
		return ""
	}
	p.failed("wp_link_pages", err)
	return ""
}

// commentsArea is single.php's and page.php's comments block. The theme
// passes comments_template() an empty file and true, which change nothing
// here: an empty file is the default one, and separate comments matter
// only to a wp_list_comments() of one comment type.
func (p *page) commentsArea() {
	if !p.is("comments_open") && !Truthy(p.get("get_comments_number")) {
		return
	}
	p.s(`<div class="comments-area" id="comments">`)
	if file := p.get("comments_template"); file.Kind == Text {
		p.render(file.S)
	}
	p.s(`</div>`)
}

func (p *page) single() {
	p.getHeader()
	p.s("\r\n<!-- Main Container -->\r\n<div class=\"main-container\">\r\n\r\n\t<article id=\"post-", p.theID(), "\" ",
		p.tag("post_class", T("re-theme-post")), ">\r\n\r\n\t")
	for p.err == nil && p.h.HavePosts() {
		p.h.ThePost()
		p.s("\t\r\n\r\n\r\n\r\n\t\t<div class=\"post-media\">\r\n\t\t\t", p.tag("the_post_thumbnail"),
			"\t\t</div>\r\n\r\n\t\t<header class=\"post-header\">\r\n\r\n\t\t\t<h1 class=\"post-title\">", p.tag("the_title"),
			"</h1>\r\n\r\n\t\t\t", p.categories(), "\r\n\t\t\t<div class=\"post-meta\">\r\n\r\n\t\t\t\t<span class=\"post-date\">",
			p.time(), "</span>\r\n\t\t\t\t\r\n\t\t\t\t<span class=\"meta-sep\">/</span>\r\n\t\t\t\t\r\n\t\t\t\t", p.popup(),
			"\r\n\t\t\t</div>\r\n\r\n\t\t</header>\r\n\r\n\t\t<div class=\"post-content\">\r\n\r\n\t\t\t",
			// the_content( '' ): its more link text is never shown on a post's own page.
			p.tag("the_content"), p.linkPages(), "\t\t</div>\r\n\r\n\t\t<footer class=\"post-footer\">\r\n\r\n\t\t\t")
		if tags := p.get("get_the_tag_list", T(`<div class="post-tags">`), T(""), T("</div>")); Truthy(tags) {
			p.s(PHPString(tags))
		}
		p.s("\r\n\t\t\t<span class=\"post-author\">", p.esc("By"), "&nbsp;", p.tag("the_author_posts_link"),
			"</span>\r\n\t\t\t\r\n\t\t</footer>\r\n\r\n\t</article>\r\n\r\n\t")
	}
	p.commentsArea()
	p.s("\r\n</div><!-- .main-container -->\r\n\r\n")
	p.getFooter()
}

func (p *page) page() {
	p.getHeader()
	p.s("\r\n\t<!-- Main Container -->\r\n\t<div class=\"main-container\">\r\n\t\t\r\n\t\t<article id=\"page-", p.theID(), "\" ",
		p.tag("post_class"), ">\r\n\r\n\t\t\t")
	for p.err == nil && p.h.HavePosts() {
		p.h.ThePost()
		if p.is("has_post_thumbnail") {
			p.s(`<div class="post-media">`, p.tag("the_post_thumbnail"), `</div>`)
		}
		if title := PHPString(p.get("get_the_title")); title != "" {
			p.s(`<header class="post-header">`, `<h1 class="page-title">`, title, `</h1>`, `</header>`)
		}
		p.s(`<div class="post-content">`, p.tag("the_content"), p.linkPages(), `</div>`)
	}
	p.s("\r\n\t\t</article>\r\n\r\n\t\t")
	p.commentsArea()
	p.s("\r\n\t</div><!-- .main-container -->\r\n\r\n")
	p.getFooter()
}

func (p *page) notFound() {
	p.getHeader()
	p.s("\r\n\t<div class=\"page-404\">\r\n\t\r\n\t\t<h2>", p.esc("Page not found!"), "</h2>\r\n\r\n\t\t<p>\r\n\t\t\t",
		p.esc("It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help."),
		"\t\t</p>\r\n\r\n\t</div>\r\n\r\n")
	p.getFooter()
}

func (p *page) comments() {
	if p.is("post_password_required") {
		return
	}
	if p.is("have_comments") {
		p.s("\r\n\t<h2  class=\"comment-title\">\r\n\t\t",
			p.tag("comments_number", T(p.esc("0 Comments")), T(p.esc("One Comment")), T(p.esc("% Comments"))),
			"\t</h2>\r\n\t\r\n\t<ul class=\"commentslist\" >\r\n\t\t", p.tag("wp_list_comments"), "\t</ul>\r\n\r\n\t")
		if PHPInt(p.get("get_comment_pages_count")) > 1 && Truthy(p.option("page_comments")) {
			p.s("\t<div class=\"comments-nav-section\">\t\t\t\t\t\r\n\t\t<p class=\"fl\"></p>\r\n\t\t<p class=\"fr\"></p>\r\n\r\n",
				"\t\t<div>\t\t\t\t\r\n\t\t\t<div class=\"default-previous\">\r\n\t\t\t",
				p.tag("previous_comments_link", T("&#8592;&nbsp;"+p.esc("Older Comments"))),
				"\t\t\t</div>\r\n\r\n\t\t\t<div class=\"default-next\">\r\n\t\t\t\t",
				p.tag("next_comments_link", T(p.esc("Newer Comments")+"&nbsp;&#8594;")),
				"\t\t\t</div>\r\n\t\t</div>\r\n\t</div>\r\n")
		}
	}
	field := `<p class="comment-form-comment"><label for="comment">` + p.esc("Comment") +
		`</label><textarea name="comment" id="comment" cols="45" rows="8"  maxlength="65525" required="required" spellcheck="false"></textarea></p>`
	p.s(p.tag("comment_form", J(`{"title_reply":`+Quote(p.esc("Leave a Reply"))+`,"comment_field":`+Quote(field)+
		`,"label_submit":`+Quote(p.esc("Post Comment"))+`}`)))
}
