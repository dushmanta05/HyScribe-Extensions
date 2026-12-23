// SPDX-License-Identifier: AGPL-3.0-or-later

package bcn

import (
	"encoding/json"
	"regexp"
	"strings"
)

// BlockName is the block Breadcrumb NavXT registers.
const BlockName = "bcn/breadcrumb-trail"

// BlockAttrs are the block's attributes after block.json's defaults.
type BlockAttrs struct {
	Pretext      string
	Format       string
	Link         bool
	ReverseOrder bool
	HideOnHome   bool
	IgnoreCache  bool
	raw          map[string]any
}

var formats = map[string]bool{"list": true, "breadcrumblist_rdfa": true,
	"breadcrumblist_rdfa_wai_aria": true, "breadcrumblist_microdata": true, "plain": true}

// ParseBlockAttrs reads a parsed block's `attrs` JSON as
// WP_Block_Type::prepare_attributes_for_render() leaves them: a value of
// the wrong type is the default.
func ParseBlockAttrs(raw string) BlockAttrs {
	var m map[string]any
	if json.Unmarshal([]byte(raw), &m) != nil || m == nil {
		m = map[string]any{}
	}
	for key, def := range map[string]string{"pretext": "", "className": "", "textColor": "",
		"backgroundColor": "", "align": "", "typography": "", "fontSize": ""} {
		if _, ok := m[key].(string); !ok {
			m[key] = def
		}
	}
	if f, ok := m["format"].(string); !ok || !formats[f] {
		m["format"] = "breadcrumblist_rdfa"
	}
	for key, def := range map[string]bool{"link": true, "reverseOrder": false, "hideonHome": false, "ignoreCache": true} {
		if _, ok := m[key].(bool); !ok {
			m[key] = def
		}
	}
	if _, ok := m["style"].(map[string]any); !ok {
		m["style"] = map[string]any{}
	}
	return BlockAttrs{
		Pretext:      m["pretext"].(string),
		Format:       m["format"].(string),
		Link:         m["link"].(bool),
		ReverseOrder: m["reverseOrder"].(bool),
		HideOnHome:   m["hideonHome"].(bool),
		IgnoreCache:  m["ignoreCache"].(bool),
		raw:          m,
	}
}

func (a BlockAttrs) str(key string) (string, bool) {
	v, ok := a.raw[key].(string)
	return v, ok
}

// styleValue is $attributes['style'][group][key] when a string or number.
func (a BlockAttrs) styleValue(group, key string) (string, bool) {
	style, _ := a.raw["style"].(map[string]any)
	g, _ := style[group].(map[string]any)
	switch v := g[key].(type) {
	case string:
		return v, true
	case float64, json.Number:
		return Str(v), true
	}
	return "", false
}

// presetSlug is the slug of a `var:preset|<kind>|<slug>` value, kebab cased.
func presetSlug(value, kind string) string {
	if !strings.Contains(value, "var:preset|"+kind+"|") {
		return ""
	}
	return KebabCase(value[strings.LastIndex(value, "|")+1:])
}

// supports is apply_block_supports() for the block's supports WordPress
// serializes on the server: align, its class name and generated class
// name, colors and typography. Its classes and style, in their order.
func (a BlockAttrs) supports() (classes []string, style string) {
	var styles []string
	align, _ := a.str("align")
	classes = append(classes, "align"+align)
	if c, _ := a.str("className"); c != "" {
		classes = append(classes, c)
	}
	classes = append(classes, "wp-block-bcn-breadcrumb-trail")
	// Colors: the preset attributes always exist, with block.json's ""
	// defaults, so a custom text or background color is never written.
	text, _ := a.str("textColor")
	background, _ := a.str("backgroundColor")
	classes = append(classes, "has-text-color")
	if slug := presetSlug("var:preset|color|"+text, "color"); slug != "" {
		classes = append(classes, "has-"+slug+"-color")
	}
	classes = append(classes, "has-background")
	if slug := presetSlug("var:preset|color|"+background, "color"); slug != "" {
		classes = append(classes, "has-"+slug+"-background-color")
	}
	gradient, hasPreset := a.str("gradient")
	if hasPreset {
		gradient = "var:preset|gradient|" + gradient
	} else {
		gradient, _ = a.styleValue("color", "gradient")
	}
	switch {
	case gradient == "0":
		styles = append(styles, "background:0")
	case gradient != "":
		classes = append(classes, "has-background")
		if slug := presetSlug(gradient, "gradient"); slug != "" {
			classes = append(classes, "has-"+slug+"-gradient-background")
		} else if !strings.Contains(gradient, "var:") {
			styles = append(styles, "background:"+gradient)
		}
	}
	// Typography: the font size preset, the line height and the alignment.
	size, _ := a.str("fontSize")
	if slug := presetSlug("var:preset|font-size|"+size, "font-size"); slug != "" {
		classes = append(classes, "has-"+slug+"-font-size")
	}
	if lh, ok := a.styleValue("typography", "lineHeight"); ok && lh != "" {
		styles = append(styles, "line-height:"+lh)
	}
	if ta, ok := a.styleValue("typography", "textAlign"); ok {
		classes = append(classes, "has-text-align-"+ta)
	}
	return classes, safeCSS(strings.Join(styles, ";"))
}

var (
	cssGradient = regexp.MustCompile(`(?i)(repeating-)?(linear|radial|conic)-gradient\(([^()]|\([^()]*\))*\)`)
	cssFunction = regexp.MustCompile(`(?i)(var|calc|min|max|minmax|clamp|repeat)\(([^()]|\([^()]*\))*\)`)
	cssUnsafe   = regexp.MustCompile(`[\\(&=}]|/\*`)
)

// safeCSS is safecss_filter_attr() for the declarations the supports
// write: one with markup or a character CSS injection needs, outside an
// allowed function, is dropped.
func safeCSS(css string) string {
	var out []string
	for _, decl := range strings.Split(css, ";") {
		decl = strings.TrimSpace(decl)
		if decl == "" || strings.ContainsAny(decl, "<>") {
			continue
		}
		prop, value, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		test := value
		if strings.HasPrefix(strings.TrimSpace(prop), "background") {
			test = cssGradient.ReplaceAllString(test, "")
		}
		test = cssFunction.ReplaceAllString(test, "")
		if cssUnsafe.MatchString(test) {
			continue
		}
		out = append(out, decl)
	}
	return strings.Join(out, ";")
}

// wrapperAttributes is get_block_wrapper_attributes( $extra ): extra is
// the attributes render.php adds, `class` first.
func (a BlockAttrs) wrapperAttributes(extra []Pair) string {
	classes, style := a.supports()
	var out []string
	if style != "" {
		out = append(out, `style="`+EscAttr(style)+`"`)
	}
	seen := map[string]bool{}
	var merged []string
	extraClass := ""
	for _, p := range extra {
		if p.Key == "class" {
			extraClass = p.Value
		}
	}
	for _, c := range append(strings.Fields(extraClass), strings.Fields(strings.Join(classes, " "))...) {
		if !seen[c] {
			seen[c] = true
			merged = append(merged, c)
		}
	}
	out = append(out, `class="`+EscAttr(strings.Join(merged, " "))+`"`)
	for _, p := range extra {
		if p.Key == "aria-label" {
			out = append(out, `aria-label="`+EscAttr(p.Value)+`"`)
		}
	}
	for _, p := range extra {
		if p.Key != "class" && p.Key != "aria-label" {
			out = append(out, p.Key+`="`+EscAttr(p.Value)+`"`)
		}
	}
	return strings.Join(out, " ")
}

// RenderBlock is the block's render.php: the trail, filled again unless
// the block asks for the one already filled, in the block's markup.
// pagedDisplay is the bpaged_display setting as adminKit validated it.
func (t *Trail) RenderBlock(a BlockAttrs, pagedDisplay bool) string {
	s := t.site
	if a.HideOnHome && s.Is("is_front_page") && !(s.Is("is_paged") && pagedDisplay) {
		return ""
	}
	template := TemplatePlain
	if a.Format == "list" {
		template = TemplateList
	}
	if a.IgnoreCache {
		t.Breadcrumbs = nil
	}
	t.Fill(a.IgnoreCache)
	trail := t.Display(a.Link, a.ReverseOrder, template)
	pretext := "<span>" + s.KsesPost(a.Pretext) + "</span>"
	switch a.Format {
	case "list":
		return pretext + "\n<ol " + a.wrapperAttributes([]Pair{{"class", "breadcrumbs"}}) + ">\n\t" + trail + "</ol>\n"
	case "breadcrumblist_rdfa_wai_aria":
		return "<nav " + a.wrapperAttributes([]Pair{{"class", "breadcrumbs"}, {"aria-label", "Breadcrumb"},
			{"vocab", "https://schema.org/"}, {"typeof", "BreadcrumbList"}}) + ">\n\t" + pretext + "\n\t" + trail + "</nav>\n"
	case "breadcrumblist_rdfa":
		return "<div " + a.wrapperAttributes([]Pair{{"class", "breadcrumbs"}, {"vocab", "https://schema.org/"},
			{"typeof", "BreadcrumbList"}}) + ">\n\t" + pretext + "\n\t" + trail + "</div>\n"
	case "breadcrumblist_microdata":
		return "<div itemscope " + a.wrapperAttributes([]Pair{{"class", "breadcrumbs"},
			{"itemtype", "https://schema.org/BreadcrumbList"}}) + ">\n\t" + pretext + "\n\t" + trail + "</div>\n"
	}
	return "<div " + a.wrapperAttributes([]Pair{{"class", "breadcrumbs"}}) + ">\n\t" + pretext + "\n\t" + trail + "</div>\n"
}
