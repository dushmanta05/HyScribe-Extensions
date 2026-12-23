// SPDX-License-Identifier: AGPL-3.0-or-later

package cn

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Tags are the plugin's shortcodes, in the order it registers them.
var Tags = []string{"cookies_accepted", "cookies_revoke", "cookies_policy_link"}

// shortcode is one match of get_shortcode_regex() over the plugin's tags.
type shortcode struct {
	start, end  int
	open, close string // the escaping brackets, `[` and `]` or empty
	tag, attrs  string
	content     string
	hasContent  bool
	selfClosing bool
}

// nextShortcode is the first match of get_shortcode_regex() at or after from.
func nextShortcode(s string, from int) (shortcode, bool) {
	for i := strings.IndexByte(s[from:], '['); i >= 0; {
		i += from
		if m, ok := shortcodeAt(s, i); ok {
			return m, true
		}
		from = i + 1
		i = strings.IndexByte(s[from:], '[')
	}
	return shortcode{}, false
}

func shortcodeAt(s string, i int) (shortcode, bool) {
	m := shortcode{start: i}
	j := i + 1
	if j < len(s) && s[j] == '[' {
		m.open, j = "[", j+1
	}
	for _, t := range Tags {
		if strings.HasPrefix(s[j:], t) {
			m.tag = t
			break
		}
	}
	if m.tag == "" {
		return m, false
	}
	j += len(m.tag)
	if j < len(s) && (isWord(s[j]) || s[j] == '-') {
		return m, false
	}
	q := j
	for q < len(s) && s[q] != ']' && !(s[q] == '/' && q+1 < len(s) && s[q+1] == ']') {
		q++
	}
	if q >= len(s) {
		return m, false
	}
	m.attrs = s[j:q]
	if s[q] == '/' {
		m.selfClosing, m.end = true, q+2
	} else {
		m.end = q + 1
		closing := "[/" + m.tag + "]"
		if k := strings.Index(s[m.end:], closing); k >= 0 {
			m.content, m.hasContent = s[m.end:m.end+k], true
			m.end += k + len(closing)
		}
	}
	if m.end < len(s) && s[m.end] == ']' {
		m.close = "]"
		m.end++
	}
	return m, true
}

func isWord(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}

// HasShortcode is has_shortcode( $content, $tag ) for one of the plugin's tags.
func HasShortcode(content, tag string) bool {
	for from := 0; ; {
		m, ok := nextShortcode(content, from)
		if !ok {
			return false
		}
		if m.tag == tag || m.content != "" && HasShortcode(m.content, tag) {
			return true
		}
		from = m.end
	}
}

// hasAny is whether do_shortcode() finds one of the plugin's tags named.
func hasAny(content string) bool {
	for i := strings.IndexByte(content, '['); i >= 0; {
		j := i + 1
		for j < len(content) && strings.IndexByte("<>&/[]=", content[j]) < 0 && content[j] > 0x20 {
			j++
		}
		for _, t := range Tags {
			if content[i+1:j] == t {
				return true
			}
		}
		next := strings.IndexByte(content[i+1:], '[')
		if next < 0 {
			return false
		}
		i += 1 + next
	}
	return false
}

// DoShortcode is do_shortcode() with the plugin's own shortcodes, which
// are the only ones the port can run; any other is left as it is.
func DoShortcode(content string, o *Array, r *Request, h Host) string {
	if !strings.Contains(content, "[") || !hasAny(content) {
		return content
	}
	var b strings.Builder
	from := 0
	for {
		m, ok := nextShortcode(content, from)
		if !ok {
			break
		}
		b.WriteString(content[from:m.start])
		if m.open == "[" && m.close == "]" {
			b.WriteString(content[m.start+1 : m.end-1])
		} else {
			b.WriteString(m.open + Run(m.tag, ParseAtts(m.attrs), m.content, o, r, h) + m.close)
		}
		from = m.end
	}
	b.WriteString(content[from:])
	return strings.NewReplacer("&#91;", "[", "&#93;", "]").Replace(b.String())
}

// Run is the callback of one of the plugin's shortcodes.
func Run(tag string, atts *Array, content string, o *Array, r *Request, h Host) string {
	switch tag {
	case "cookies_accepted":
		return Accepted(content, o, r, h)
	case "cookies_revoke":
		return Revoke(atts, o, r)
	}
	return PolicyLink(atts, o, h)
}

var attsPattern = regexp.MustCompile(`([\w-]+)[\t\n\v\f\r ]*=[\t\n\v\f\r ]*"([^"]*)"(?:[\t\n\v\f\r ]|$)|([\w-]+)[\t\n\v\f\r ]*=[\t\n\v\f\r ]*'([^']*)'(?:[\t\n\v\f\r ]|$)|([\w-]+)[\t\n\v\f\r ]*=[\t\n\v\f\r ]*([^\t\n\v\f\r '"]+)(?:[\t\n\v\f\r ]|$)|"([^"]*)"(?:[\t\n\v\f\r ]|$)|'([^']*)'(?:[\t\n\v\f\r ]|$)|([^\t\n\v\f\r ]+)(?:[\t\n\v\f\r ]|$)`)

// ParseAtts is shortcode_parse_atts(), as the array shortcode_atts() casts
// it to: named values under their lower case names, the others in a list.
func ParseAtts(text string) *Array {
	atts := NewArray()
	if !utf8.ValidString(text) {
		atts.Append(Str(""))
		return atts
	}
	text = strings.NewReplacer("\u00a0", " ", "\u200b", " ").Replace(text)
	matches := attsPattern.FindAllStringSubmatchIndex(text, -1)
	if matches == nil {
		if rest := strings.TrimLeft(text, " \t\n\r\x00\x0B"); rest != "" {
			atts.Append(Str(rest))
		}
		return atts
	}
	group := func(m []int, n int) (string, bool) {
		if m[2*n] < 0 {
			return "", false
		}
		return text[m[2*n]:m[2*n+1]], true
	}
	for _, m := range matches {
		for _, n := range []int{1, 3, 5} {
			if name, _ := group(m, n); name != "" && name != "0" {
				value, _ := group(m, n+1)
				atts.Set(strings.ToLower(name), Str(Stripcslashes(value)))
				goto next
			}
		}
		for _, n := range []int{7, 8} {
			if v, ok := group(m, n); ok && v != "" {
				atts.Append(Str(Stripcslashes(v)))
				goto next
			}
		}
		if v, ok := group(m, 9); ok {
			atts.Append(Str(Stripcslashes(v)))
		}
	next:
	}
	for i := 0; i < atts.Len(); i++ {
		k, v := atts.At(i)
		if !closedTags(v.S) {
			atts.SetKey(k, Str(""))
		}
	}
	return atts
}

// closedTags is whether each `<` of s has a `>` after it, as
// /^[^<]*+(?:<[^>]*+>[^<]*+)*+$/ asks.
func closedTags(s string) bool {
	for i := strings.IndexByte(s, '<'); i >= 0; {
		j := strings.IndexByte(s[i:], '>')
		if j < 0 {
			return false
		}
		next := strings.IndexByte(s[i+j:], '<')
		if next < 0 {
			return true
		}
		i += j + next
	}
	return true
}

// att is shortcode_atts()'s value of one name.
func att(atts *Array, name string, def Value) Value {
	if v, ok := atts.Get(name); ok {
		return v
	}
	return def
}

// Accepted is [cookies_accepted]: its content, for a visitor who accepted.
func Accepted(content string, o *Array, r *Request, h Host) string {
	if !CookiesAccepted(r) {
		return ""
	}
	scripts := Trim(h.Kses(content, "body"))
	if scripts == "" || scripts == "0" {
		return ""
	}
	if _, ok := nextShortcode(content, 0); ok {
		scripts = DoShortcode(scripts, o, r, h)
	}
	return scripts
}

// Revoke is [cookies_revoke].
func Revoke(atts *Array, o *Array, r *Request) string {
	title := att(atts, "title", Get(o, "revoke_text")).String()
	class := att(atts, "class", Get(o, "css_class"))
	action := ""
	if r.Status == "active" {
		action = ` data-hu-action="cookies-notice-revoke"`
	}
	return `<a href="#" class="cn-revoke-cookie cn-button-inline cn-revoke-inline` + EscAttr(spaced(class)) + `" title="` + EscAttr(title) + `"` + action + `>` + EscHTML(title) + `</a>`
}

func spaced(class Value) string {
	if class.K == String && class.S == "" {
		return ""
	}
	return " " + class.String()
}

// PolicyLink is [cookies_policy_link].
func PolicyLink(atts *Array, o *Array, h Host) string {
	more := Get(o, "see_more_opt")
	opt := func(k string) Value {
		if more.K == Arr {
			return Get(more.A, k)
		}
		return Value{}
	}
	link := Value{}
	switch t := opt("link_type"); {
	case t.K == String && t.S == "page":
		link = Str(h.Permalink(Intval(opt("id"))))
	case t.K == String && t.S == "custom":
		link = opt("link")
	}
	title := opt("text")
	if title.K == String && title.S == "" {
		title = Str("&#x279c;")
	}
	href := h.EscURL(att(atts, "link", link).String())
	target := EscAttr(Text(o, "link_target"))
	return `<a href="` + href + `" target="` + target + `" id="cn-more-info" class="cn-privacy-policy-link cn-link` + EscAttr(spaced(att(atts, "class", Get(o, "css_class")))) + `" data-link-url="` + href + `" data-link-target="` + target + `">` + EscHTML(att(atts, "title", title).String()) + `</a>`
}
