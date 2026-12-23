// SPDX-License-Identifier: AGPL-3.0-or-later

// Package bcn is Breadcrumb NavXT 7.5.2's logic over what the host answers:
// the trail for the page being served, its HTML and JSON-LD, the block's
// markup, the settings and their defaults. It calls the host only through
// Site, so it builds and is tested natively.
package bcn

import "strings"

// Post is what the trail reads of a WP_Post.
type Post struct {
	ID     int64
	Type   string
	Status string
	Parent int64
	Date   string // post_date, Y-m-d H:i:s in the site's zone
	Title  string // get_the_title()
}

// Term is what the trail reads of a WP_Term.
type Term struct {
	ID       int64
	Name     string
	Taxonomy string
	Parent   int64
}

// Queried is get_queried_object()'s identity: Kind is "post", "term",
// "user" or "" for none; Type a post's type or a term's taxonomy.
type Queried struct {
	Kind string
	ID   int64
	Type string
}

// Site is what the trail asks WordPress, by the names of its functions.
type Site interface {
	// Option is get_option() of a core option as a string.
	Option(name string) string
	// Is is a conditional tag of the page being served.
	Is(tag string) bool
	// QueryVar is get_query_var(), "" when not set.
	QueryVar(name string) string
	Queried() Queried
	// CurrentPost is get_post() with no argument: the global post.
	CurrentPost() *Post
	Post(id int64) *Post
	Permalink(id int64) string
	// Terms is get_the_terms(), none for false.
	Terms(post int64, taxonomy string) []Term
	Term(id int64, taxonomy string) *Term
	TermLink(id int64, taxonomy string) string
	AuthorMeta(field string, user int64) string
	AuthorLink(user int64) string
	SearchLink(search string) string
	// HomeURL is get_home_url(): no trailing slash.
	HomeURL() string
	// Kses is wp_kses() with Breadcrumb NavXT's allowed HTML.
	Kses(html string) string
	KsesPost(html string) string
	EscURL(url string) string
	StripAllTags(text string) string
	// Filter is apply_filters() of one of the plugin's own hooks, for the
	// other extensions attached to it: value as it was when none is.
	Filter(hook string, value any, args ...any) any
}

// TitleFrom is get_the_title() from what the host serves: the post's raw
// title and the_title_attribute(), which is esc_attr( strip_tags(
// get_the_title() ) ), so its escaping is undone. A raw title with markup
// is taken as it is, since the attribute has lost its tags.
func TitleFrom(raw string, attribute *string) string {
	if attribute == nil {
		return ""
	}
	if strings.Contains(raw, "<") {
		return raw
	}
	return strings.NewReplacer("&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#039;", "'").Replace(*attribute)
}
