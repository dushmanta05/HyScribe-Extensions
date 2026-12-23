// SPDX-License-Identifier: AGPL-3.0-or-later

package gt

import (
	"strconv"
	"strings"
)

// MenuItems is gtranslate_menu_item(), on wp_nav_menu_items: the switcher
// appended to the menu at the chosen theme location.
func (s *Site) MenuItems(items string, location Value) Output {
	data := s.Data()
	if !Eq(location, get(data, "show_in_menu")) {
		return Output{HTML: items}
	}
	look := get(data, "widget_look")
	var out Output
	add := func(o Output) {
		out.HTML += o.HTML
		out.Scripts += o.Scripts
	}
	out.HTML = items
	switch {
	case InList(look, "dropdown_with_flags", "float"):
		wrapper := "gtranslate_menu_wrapper_" + strconv.FormatInt(s.Rand(10000, 88888), 10)
		out.HTML += `<li style="position:relative;" class="menu-item menu-item-gtranslate">`
		out.HTML += `<div style="position:absolute;white-space:nowrap;" id="` + wrapper + `">`
		atts := NewArray()
		atts.Set("wrapper_selector", Str("#"+wrapper))
		atts.Set("position", Str("inline"))
		add(s.WidgetCode(atts))
		out.HTML += `</div></li>`
	case InList(look, "flags", "flags_code", "flags_name", "lang_codes", "lang_names"):
		labels := langLabels(get(data, "native_language_names").Truthy())
		def := get(data, "default_language")
		out.HTML += `<li class="menu-item menu-item-gtranslate menu-item-has-children notranslate">`
		atts := NewArray()
		atts.Set("lang", def)
		atts.Set("widget_look", look)
		atts.Set("label", get(labels, def.String()))
		atts.Set("current_wrapper", IntV(1))
		add(s.SingleItem(atts))
		languages := get(data, "fincl_langs")
		if InList(look, "lang_names", "lang_codes") {
			languages = get(data, "incl_langs")
		}
		out.HTML += `<ul class="dropdown-menu sub-menu">`
		if languages.K == Arr {
			for _, lang := range languages.A.Values() {
				out.HTML += `<li class="menu-item menu-item-gtranslate-child">`
				atts := NewArray()
				atts.Set("lang", lang)
				atts.Set("widget_look", look)
				atts.Set("label", get(labels, lang.String()))
				add(s.SingleItem(atts))
				out.HTML += `</li>`
			}
		}
		out.HTML += `</ul></li>`
	default:
		class := "gt-menu-" + strconv.FormatInt(s.Rand(10000, 88888), 10)
		out.HTML += `<li style="position:relative;" class="menu-item menu-item-gtranslate ` + class + `">`
		atts := NewArray()
		atts.Set("wrapper_selector", Str("li.menu-item-gtranslate."+class))
		atts.Set("position", Str("inline"))
		add(s.WidgetCode(atts))
		out.HTML += `</li>`
	}
	return out
}

// StartEl is GTranslate::render_menu_items(), on walker_nav_menu_start_el:
// a menu item whose title holds [gtranslate], or whose description holds
// [gt-link], becomes the switcher or the link.
func (s *Site) StartEl(itemOutput, title, description string) Output {
	if Str(title).Truthy() && strings.Contains(title, "[gtranslate") {
		return s.DoShortcode(title)
	}
	if !Str(description).Truthy() || !strings.Contains(description, "[gt-link") {
		return Output{HTML: itemOutput}
	}
	out := s.DoShortcode(description)
	if Str(out.HTML).Truthy() {
		return out
	}
	return Output{HTML: itemOutput, Scripts: out.Scripts}
}

// shortcodeTags is the plugin's shortcodes in the order it adds them.
var shortcodeTags = []string{"GTranslate", "gtranslate", "gt-link"}

// DoShortcode is do_shortcode() over the plugin's own shortcodes, which
// are the only ones a menu item's text reaches here.
func (s *Site) DoShortcode(content string) Output {
	if !strings.Contains(content, "[") {
		return Output{HTML: content}
	}
	var out Output
	var b strings.Builder
	i := 0
	for i < len(content) {
		m, ok := matchShortcode(content, i)
		if !ok {
			b.WriteByte(content[i])
			i++
			continue
		}
		whole := content[i:m.end]
		switch {
		case m.open == "[" && m.close == "]":
			b.WriteString(whole[1 : len(whole)-1])
		default:
			atts := ParseShortcodeAtts(m.atts)
			var o Output
			if m.tag == "gt-link" {
				o = s.SingleItem(atts)
			} else {
				o = s.Shortcode(atts)
			}
			b.WriteString(m.open + o.HTML + m.close)
			out.Scripts += o.Scripts
		}
		i = m.end
	}
	out.HTML = b.String()
	return out
}

type shortcodeMatch struct {
	open, tag, atts, close string
	end                    int
}

func isWordByte(c byte) bool {
	return c == '_' || c == '-' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// matchShortcode is get_shortcode_regex() for the plugin's tags at i.
func matchShortcode(s string, i int) (shortcodeMatch, bool) {
	if s[i] != '[' {
		return shortcodeMatch{}, false
	}
	for _, open := range []string{"[", ""} {
		at := i + 1 + len(open)
		if open == "[" && (at > len(s) || s[i+1] != '[') {
			continue
		}
		for _, tag := range shortcodeTags {
			if !strings.HasPrefix(s[at:], tag) {
				continue
			}
			p := at + len(tag)
			if p < len(s) && isWordByte(s[p]) {
				continue
			}
			m := shortcodeMatch{open: open, tag: tag}
			start := p
			closed := false
			for p < len(s) {
				if s[p] == ']' {
					m.atts = s[start:p]
					p++
					closed = true
					break
				}
				if s[p] == '/' && p+1 < len(s) && s[p+1] == ']' {
					m.atts = s[start:p]
					p += 2
					closed = true
					m.end = -1
					break
				}
				p++
			}
			if !closed {
				continue
			}
			if m.end != -1 {
				if end := strings.Index(s[p:], "[/"+tag+"]"); end >= 0 {
					p += end + len(tag) + 3
				}
			}
			if p < len(s) && s[p] == ']' {
				m.close = "]"
				p++
			}
			m.end = p
			return m, true
		}
	}
	return shortcodeMatch{}, false
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

// ParseShortcodeAtts is shortcode_parse_atts() of WordPress 7.2.
func ParseShortcodeAtts(text string) *Array {
	text = strings.NewReplacer("\u00a0", " ", "\u200b", " ").Replace(text)
	atts := NewArray()
	for i := 0; i < len(text); {
		name, value, kind, next := attAt(text, i)
		if kind == 0 {
			i++
			continue
		}
		i = next
		switch {
		case kind == 1 && name != "0":
			atts.Set(strings.ToLower(name), Str(decodeAtt(value)))
		case kind == 2 && value != "", kind == 3:
			atts.Append(Str(decodeAtt(value)))
		}
	}
	for n := 0; n < atts.Len(); n++ {
		k, v := atts.At(n)
		if strings.Contains(v.S, "<") && !closedTags(v.S) {
			atts.SetKey(k, Str(""))
		}
	}
	return atts
}

// decodeAtt is stripcslashes() of each escape, where a hex or octal one
// that decodes to `<`, `>`, `"` or `'` gives its entity instead.
func decodeAtt(v string) string {
	if !strings.Contains(v, `\`) {
		return v
	}
	var b strings.Builder
	for i := 0; i < len(v); i++ {
		if v[i] != '\\' || i+1 >= len(v) {
			b.WriteByte(v[i])
			continue
		}
		end := i + 2
		switch c := v[i+1]; {
		case c == 'x' && end < len(v) && isHex(v[end]):
			end++
			if end < len(v) && isHex(v[end]) {
				end++
			}
		case c >= '0' && c <= '7':
			for end < len(v) && end < i+4 && v[end] >= '0' && v[end] <= '7' {
				end++
			}
		}
		decoded := Stripcslashes(v[i:end])
		if end-i > 2 {
			switch decoded {
			case "<":
				decoded = "&lt;"
			case ">":
				decoded = "&gt;"
			case `"`:
				decoded = "&quot;"
			case "'":
				decoded = "&#039;"
			}
		}
		b.WriteString(decoded)
		i = end - 1
	}
	return b.String()
}

// closedTags is /^[^<]*+(?:<[^>]*+>[^<]*+)*+$/: every `<` has its `>`.
func closedTags(v string) bool {
	for {
		lt := strings.IndexByte(v, '<')
		if lt < 0 {
			return true
		}
		gt := strings.IndexByte(v[lt:], '>')
		if gt < 0 {
			return false
		}
		v = v[lt+gt+1:]
	}
}

// attAt tries the attribute pattern's alternatives at i: kind 1 for a
// named value, 2 for a quoted one, 3 for a bare word, 0 for none.
func attAt(s string, i int) (name, value string, kind, next int) {
	end := func(p int) (int, bool) {
		if p == len(s) {
			return p, true
		}
		if isSpace(s[p]) {
			return p + 1, true
		}
		return 0, false
	}
	n := i
	for n < len(s) && isWordByte(s[n]) {
		n++
	}
	if n > i {
		p := n
		for p < len(s) && isSpace(s[p]) {
			p++
		}
		if p < len(s) && s[p] == '=' {
			p++
			for p < len(s) && isSpace(s[p]) {
				p++
			}
			if p < len(s) && (s[p] == '"' || s[p] == '\'') {
				q := s[p]
				if close := strings.IndexByte(s[p+1:], q); close >= 0 {
					if after, ok := end(p + 1 + close + 1); ok {
						return s[i:n], s[p+1 : p+1+close], 1, after
					}
				}
			} else {
				v := p
				for v < len(s) && !isSpace(s[v]) && s[v] != '\'' && s[v] != '"' {
					v++
				}
				if v > p {
					if after, ok := end(v); ok {
						return s[i:n], s[p:v], 1, after
					}
				}
			}
		}
	}
	if s[i] == '"' || s[i] == '\'' {
		if close := strings.IndexByte(s[i+1:], s[i]); close >= 0 {
			if after, ok := end(i + 1 + close + 1); ok {
				return "", s[i+1 : i+1+close], 2, after
			}
		}
	}
	if !isSpace(s[i]) {
		v := i
		for v < len(s) && !isSpace(s[v]) {
			v++
		}
		after, _ := end(v)
		return "", s[i:v], 3, after
	}
	return "", "", 0, 0
}
