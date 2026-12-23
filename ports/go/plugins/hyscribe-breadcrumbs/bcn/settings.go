// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	"encoding/json"
	"strings"
)

// Kind is the adminKit class of a setting, the first letter of its key.
type Kind byte

const (
	KindBool   Kind = 'b'
	KindHTML   Kind = 'H'
	KindHTMLe  Kind = 'h' // HTML that may be empty
	KindString Kind = 'S'
	KindAbsint Kind = 'a'
	KindEnum   Kind = 'E'
)

// Setting is one of breadcrumb_navxt::setup_setting_defaults()'s settings.
type Setting struct {
	Key        string // the option key: its kind's letter and its name
	Default    any    // bool, string or int64
	Title      string
	Deprecated bool
	Values     []string // an enum's allowed values
}

// Kind is the setting's class.
func (s Setting) Kind() Kind { return Kind(s.Key[0]) }

// PostType is what the settings read of a registered post type.
type PostType struct {
	Name, Singular, Label string
	HasArchive            bool
	Hierarchical          bool
	Public                bool
}

// Taxonomy is what the settings and the trail read of a registered taxonomy.
type Taxonomy struct {
	Name, Singular, Label string
	Public, Hierarchical  bool
	ObjectTypes           []string
	QueryVar              string
}

// PostTypes are the post types WordPress 7.2 registers, in its order; the
// host does not list a plugin's own.
var PostTypes = []PostType{
	{"post", "Post", "Posts", false, false, true},
	{"page", "Page", "Pages", false, true, true},
	{"attachment", "Media", "Media", false, false, true},
	{"revision", "Revision", "Revisions", false, false, false},
	{"nav_menu_item", "Navigation Menu Item", "Navigation Menu Items", false, false, false},
	{"custom_css", "Custom CSS", "Custom CSS", false, false, false},
	{"customize_changeset", "Changeset", "Changesets", false, false, false},
	{"oembed_cache", "oEmbed Response", "oEmbed Responses", false, false, false},
	{"user_request", "User Request", "User Requests", false, false, false},
	{"wp_block", "Pattern", "Patterns", false, false, false},
	{"wp_template", "Template", "Templates", false, false, false},
	{"wp_template_part", "Template Part", "Template Parts", false, false, false},
	{"wp_global_styles", "Global Styles", "Global Styles", false, false, false},
	{"wp_navigation", "Navigation Menu", "Navigation Menus", false, false, false},
	{"wp_font_family", "Font Family", "Font Families", false, false, false},
	{"wp_font_face", "Font Face", "Font Faces", false, false, false},
}

// Taxonomies are the taxonomies WordPress 7.2 registers, in its order.
var Taxonomies = []Taxonomy{
	{"category", "Category", "Categories", true, true, []string{"post"}, "category_name"},
	{"post_tag", "Tag", "Tags", true, false, []string{"post"}, "tag"},
	{"nav_menu", "Navigation Menu", "Navigation Menus", false, false, []string{"nav_menu_item"}, ""},
	{"link_category", "Link Category", "Link Categories", false, false, []string{"link"}, ""},
	{"post_format", "Format", "Formats", true, false, []string{"post"}, "post_format"},
	{"wp_theme", "Theme", "Themes", false, false, []string{"wp_template", "wp_template_part", "wp_global_styles"}, ""},
	{"wp_template_part_area", "Template Part Area", "Template Part Areas", false, false, []string{"wp_template_part"}, ""},
	{"wp_pattern_category", "Pattern Category", "Pattern Categories", false, false, []string{"wp_block"}, ""},
}

// TaxonomyOf is the registered taxonomy `name`, none for an unknown one.
func TaxonomyOf(name string) *Taxonomy {
	for i := range Taxonomies {
		if Taxonomies[i].Name == name {
			return &Taxonomies[i]
		}
	}
	return nil
}

// The templates bcn_breadcrumb and the settings start from.
const (
	DefaultTemplate         = `<span property="itemListElement" typeof="ListItem"><a property="item" typeof="WebPage" title="Go to %title%." href="%link%" class="%type%" bcn-aria-current><span property="name">%htitle%</span></a><meta property="position" content="%position%"></span>`
	DefaultTemplateNoAnchor = `<span property="itemListElement" typeof="ListItem"><span property="name" class="%type%">%htitle%</span><meta property="url" content="%link%"><meta property="position" content="%position%"></span>`
)

func linkedTemplate(title string) string {
	return `<span property="itemListElement" typeof="ListItem"><a property="item" typeof="WebPage" title="` + title + `" href="%link%" class="%type%" bcn-aria-current><span property="name">%htitle%</span></a><meta property="position" content="%position%"></span>`
}

// Settings is setup_setting_defaults() over the registered post types and
// taxonomies, with the site's front page and posts page.
func Settings(pageOnFront, pageForPosts int64) []Setting {
	s := []Setting{
		{Key: "bmainsite_display", Default: true, Title: "Main Site Breadcrumb"},
		{Key: "Hmainsite_template", Default: DefaultTemplate, Title: "Main Site Home Template"},
		{Key: "Hmainsite_template_no_anchor", Default: DefaultTemplateNoAnchor, Title: "Main Site Home Template (Unlinked)"},
		{Key: "bhome_display", Default: true, Title: "Home Breadcrumb"},
		{Key: "Hhome_template", Default: DefaultTemplate, Title: "Home Template"},
		{Key: "Hhome_template_no_anchor", Default: DefaultTemplateNoAnchor, Title: "Home Template (Unlinked)"},
		{Key: "bblog_display", Default: true, Title: "Blog Breadcrumb"},
		{Key: "hseparator", Default: " &gt; ", Title: "Breadcrumb Separator"},
		{Key: "hseparator_higher_dim", Default: ", ", Title: "Breadcrumb Separator (Higher Dimension)"},
		{Key: "bcurrent_item_linked", Default: false, Title: "Link Current Item"},
		{Key: "Hpaged_template", Default: `<span class="%type%">Page %htitle%</span>`, Title: "Paged Template"},
		{Key: "bpaged_display", Default: false, Title: "Paged Breadcrumb"},
	}
	for _, pt := range PostTypes {
		n := pt.Name
		root := int64(0)
		switch n {
		case "page":
			root = absint(pageOnFront)
		case "post":
			root = absint(pageForPosts)
		}
		parentFirst := n == "attachment"
		values := []string{"BCN_POST_PARENT"}
		hierarchyType := "BCN_POST_PARENT"
		display := true
		if n != "page" {
			values = append(values, "BCN_DATE")
			display = false
			for _, tax := range Taxonomies {
				if !tax.Public {
					continue
				}
				for _, ot := range tax.ObjectTypes {
					if ot == n {
						values = append(values, tax.Name)
						display = true
						if hierarchyType == "BCN_POST_PARENT" {
							hierarchyType = tax.Name
						}
						break
					}
				}
			}
			if pt.Hierarchical || n == "attachment" {
				display = true
				hierarchyType = "BCN_POST_PARENT"
			}
		}
		s = append(s,
			Setting{Key: "Hpost_" + n + "_template", Default: DefaultTemplate, Title: pt.Singular + " Template"},
			Setting{Key: "Hpost_" + n + "_template_no_anchor", Default: DefaultTemplateNoAnchor, Title: pt.Singular + " Template (Unlinked)"},
			Setting{Key: "apost_" + n + "_root", Default: root, Title: pt.Singular + " Root Page"},
			Setting{Key: "bpost_" + n + "_archive_display", Default: pt.HasArchive, Title: pt.Singular + " Archive Display"},
			Setting{Key: "bpost_" + n + "_taxonomy_referer", Default: false, Title: pt.Singular + " Hierarchy Referer Influence"},
			Setting{Key: "bpost_" + n + "_hierarchy_parent_first", Default: parentFirst, Title: pt.Singular + " Hierarchy Use Parent First"},
			Setting{Key: "bpost_" + n + "_hierarchy_display", Default: display, Title: pt.Singular + " Hierarchy Display"},
			Setting{Key: "Epost_" + n + "_hierarchy_type", Default: hierarchyType, Title: pt.Singular + " Hierarchy Referer Influence", Values: values},
		)
	}
	for _, tax := range Taxonomies {
		s = append(s,
			Setting{Key: "Htax_" + tax.Name + "_template", Default: linkedTemplate("Go to the %title% " + tax.Singular + " archives."), Title: tax.Singular + " Template"},
			Setting{Key: "Htax_" + tax.Name + "_template_no_anchor", Default: DefaultTemplateNoAnchor, Title: tax.Singular + " Template (Unlinked)"},
		)
	}
	s = append(s,
		Setting{Key: "H404_template", Default: DefaultTemplate, Title: "404 Template"},
		Setting{Key: "S404_title", Default: "404", Title: "404 Title"},
		Setting{Key: "Hsearch_template", Default: `<span property="itemListElement" typeof="ListItem"><span property="name">Search results for &#039;<a property="item" typeof="WebPage" title="Go to the first page of search results for %title%." href="%link%" class="%type%" bcn-aria-current>%htitle%</a>&#039;</span><meta property="position" content="%position%"></span>`, Title: "Search Template"},
		Setting{Key: "Hsearch_template_no_anchor", Default: `<span class="%type%">Search results for &#039;%htitle%&#039;</span>`, Title: "Search Template (Unlinked)"},
		Setting{Key: "Hdate_template", Default: linkedTemplate("Go to the %title% archives."), Title: "Date Template"},
		Setting{Key: "Hdate_template_no_anchor", Default: DefaultTemplateNoAnchor, Title: "Date Template (Unlinked)"},
		Setting{Key: "Hauthor_template", Default: `<span property="itemListElement" typeof="ListItem"><span property="name">Articles by: <a title="Go to the first page of posts by %title%." href="%link%" class="%type%" bcn-aria-current>%htitle%</a></span><meta property="position" content="%position%"></span>`, Title: "Author Template"},
		Setting{Key: "Hauthor_template_no_anchor", Default: `<span class="%type%">Articles by: %htitle%</span>`, Title: "Author Template (Unlinked)"},
		Setting{Key: "aauthor_root", Default: int64(0), Title: "Author Root Page"},
		Setting{Key: "Eauthor_name", Default: "display_name", Title: "Author Display Format", Values: []string{"display_name", "nickname", "first_name", "last_name"}},
		Setting{Key: "blimit_title", Default: false, Title: "Limit Title Length", Deprecated: true},
		Setting{Key: "amax_title_length", Default: int64(30), Title: "Maximum Title Length", Deprecated: true},
	)
	return s
}

func absint(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// Opts is the trail's settings array: keys in PHP's order, values as
// stored (bool, string, numbers, nil).
type Opts struct {
	keys []string
	vals map[string]any
}

// NewOpts is an empty settings array.
func NewOpts() *Opts { return &Opts{vals: map[string]any{}} }

// Set sets key, appended when new.
func (o *Opts) Set(key string, v any) {
	if _, ok := o.vals[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.vals[key] = v
}

// Get is the value of key and whether it is set.
func (o *Opts) Get(key string) (any, bool) {
	v, ok := o.vals[key]
	return v, ok
}

// Bool is the value as PHP's if() reads it.
func (o *Opts) Bool(key string) bool { return Truthy(o.vals[key]) }

// Str is the value as a PHP string.
func (o *Opts) Str(key string) string { return Str(o.vals[key]) }

// Keys are the keys in order.
func (o *Opts) Keys() []string { return o.keys }

// DefaultOpts is adminKit::settings_to_opts() of the settings.
func DefaultOpts(settings []Setting) *Opts {
	o := NewOpts()
	for _, s := range settings {
		o.Set(s.Key, s.Default)
	}
	return o
}

// Load is get_settings(): wp_parse_args() of the stored option over the
// defaults, then the page settings Breadcrumb NavXT always forces.
func Load(stored *Opts, defaults *Opts, pageOnFront, pageForPosts string) *Opts {
	o := NewOpts()
	for _, k := range defaults.keys {
		o.Set(k, defaults.vals[k])
	}
	if stored != nil {
		for _, k := range stored.keys {
			o.Set(k, stored.vals[k])
		}
	}
	o.Set("bpost_page_hierarchy_display", true)
	o.Set("bpost_page_hierarchy_parent_first", true)
	o.Set("Epost_page_hierarchy_type", "BCN_POST_PARENT")
	o.Set("apost_page_root", pageOnFront)
	o.Set("apost_post_root", pageForPosts)
	return o
}

// ParseOpts reads a stored option, a JSON object, in its order; none for
// anything else, as wp_parse_args() reads false.
func ParseOpts(raw string) *Opts {
	o, _ := DecodeJSON(raw).(*Opts)
	return o
}

// DecodeJSON is a JSON value as PHP's arrays hold it: an object as *Opts in
// its order, an array as []any, a number as json.Number; nil for bad JSON.
func DecodeJSON(raw string) any {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	v, err := decodeValue(dec)
	if err != nil || dec.More() {
		return nil
	}
	return v
}

func decodeValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch tok {
	case json.Delim('{'):
		o := NewOpts()
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			v, err := decodeValue(dec)
			if err != nil {
				return nil, err
			}
			o.Set(key.(string), v)
		}
		_, err = dec.Token()
		return o, err
	case json.Delim('['):
		list := []any{}
		for dec.More() {
			v, err := decodeValue(dec)
			if err != nil {
				return nil, err
			}
			list = append(list, v)
		}
		_, err = dec.Token()
		return list, err
	}
	return tok, nil
}

// MarshalJSON writes the options as a JSON object in their order, an empty
// one as [] as PHP's json_encode() writes array().
func (o *Opts) MarshalJSON() ([]byte, error) {
	if len(o.keys) == 0 {
		return []byte("[]"), nil
	}
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		key, _ := json.Marshal(k)
		b.Write(key)
		b.WriteByte(':')
		v, err := json.Marshal(o.vals[k])
		if err != nil {
			return nil, err
		}
		b.Write(v)
	}
	b.WriteByte('}')
	return []byte(b.String()), nil
}
